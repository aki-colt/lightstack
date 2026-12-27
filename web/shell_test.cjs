// Run from the repository with node --test web/shell_test.cjs.
const {test} = require("node:test")
const assert = require("node:assert/strict")
const fs = require("node:fs")
const vm = require("node:vm")

const html = fs.readFileSync(__dirname + "/index.html", "utf8")
const script = html.match(/<script>([\s\S]*?)<\/script>/)[1]

test("the loading screen and favicon share a mount-relative mark", () => {
  assert.ok(html.includes("<title>LightStack</title>"))
  assert.doesNotMatch(html, /光栈|Lightstack/)
  assert.match(html, /<link rel="icon"[^>]+href="\.\/lightstack\.svg"/)
  assert.match(html, /<img [^>]*src="\.\/lightstack\.svg"/)
})

async function boot(options = {}) {
  const elements = new Map()
  for (const match of html.matchAll(/<[^>]*\bid="([^"]+)"[^>]*>/g)) {
    elements.set(match[1], {hidden: match[0].includes("hidden"), textContent: "", addEventListener(name, fn) { this[name] = fn }})
  }
  let mode, reloads = 0, request
  const getElementById = id => elements.get(id)
  const env = {
    document: {getElementById, createElement: () => ({ getContext: type => !(options.blocked || []).includes(type) ? {} : null })},
    location: {reload() {reloads++}},
    window: {localStorage:{getItem:()=>options.language},lightStackMessages:{"zh-CN":require("../internal/locale/messages/zh-CN.json"),en:require("../internal/locale/messages/en.json")}},
    Go: class {
      async run() {
        for (const id of ["reader-position", "reader-text", "media-time"]) {
          const field = getElementById(id)
          field.textContent = "previous document"
          field.hidden = false
        }
        if (options.crash) throw Error("process stopped")
      }
    },
    WebAssembly: {
      instantiateStreaming: async () => {mode = "stream"; return {}},
      instantiate: async () => {mode = "buffer"; return {}}
    },
    fetch: async (url, opts) => {
      request = {url,...opts}
      return {ok: !options.failure, headers: {get: () => options.type || "application/wasm"}, arrayBuffer: async () => new ArrayBuffer(8)}
    }
  }
  await vm.runInNewContext(script, env)
  return {mode,request,get:getElementById,reloads:()=>reloads}
}

test("either renderer can start the app and losing both offers recovery", async () => {
  for (const context of ["2d", "webgl2"]) {
    assert.equal((await boot({blocked:[context]})).mode, "stream")
  }
  const app = await boot({blocked:["2d", "webgl2"]})
  assert.equal(app.request, undefined)
  assert.equal(app.get("retry").hidden, false)
  assert.match(app.get("message").textContent, /Canvas/)
})

test("failed resource offers a same-page retry", async () => {
  const app = await boot({failure:true})
  assert.equal(app.request.url, "./app.wasm")
  assert.equal(app.request.redirect, "error")
  assert.equal(app.mode, undefined)
  assert.equal(app.get("status").hidden, false)
  app.get("retry").click()
  assert.equal(app.reloads(), 1)
})
test("select streaming or ordinary instantiation according to the response", async () => {
  assert.equal((await boot()).mode, "stream")
  for (const type of ["application/octet-stream", "application/wasm; charset=binary", "Application/Wasm"]) {
    assert.equal((await boot({type})).mode, "buffer")
  }
})
test("a failed runtime exposes recovery and clears reading data", async () => {
  for (const crash of [false, true]) {
    const app = await boot({crash})
    assert.equal(app.get("retry").hidden, false)
    assert.equal(app.get("mygo").hidden, true)
    assert.equal(app.get("status").hidden, false)
    for (const id of ["reader-position", "reader-text", "media-time"]) {
      assert.equal(app.get(id).textContent, "")
      assert.equal(app.get(id).hidden, true)
    }
  }
})

test("the shell uses the saved language before starting WebAssembly", async () => {
  const app = await boot({language:"en",failure:true})
  assert.equal(app.get("retry").textContent,"Reload")
  assert.match(app.get("message").textContent,/connection/)
})
