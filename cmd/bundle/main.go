// Command bundle builds a clean, self-contained application directory.
// Run from the repository root with the same Go toolchain used for the WASM loader.
package main

import (
	"errors"
	"flag"
	"fmt"
	"io"
	"log"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
)

func main() {
	target := flag.String("os", runtime.GOOS, "target OS")
	arch := flag.String("arch", runtime.GOARCH, "target architecture")
	flag.Parse()
	if *target != "windows" && *target != "linux" && *target != "darwin" || *arch != "amd64" && *arch != "arm64" {
		log.Fatal("unsupported target")
	}
	if e := bundle(*target, *arch); e != nil {
		log.Fatal(e)
	}
}
func bundle(target, arch string) error {
	dir := filepath.Join("out", "lightstack-"+target+"-"+arch)
	if err := os.MkdirAll("out", 0755); err != nil {
		return err
	}
	if err := os.Mkdir(dir, 0755); err != nil {
		return fmt.Errorf("choose a clean output directory: %w", err)
	}
	if err := os.Mkdir(filepath.Join(dir, "web"), 0755); err != nil {
		return err
	}
	suffix := ""
	if target == "windows" {
		suffix = ".exe"
	}
	build := func(goos, goarch, name, pkg string) error {
		c := exec.Command("go", "build", "-buildvcs=false", "-trimpath", "-tags", "mygo_noinspector", "-ldflags=-s -w", "-o", filepath.Join(dir, name), pkg)
		c.Env = append(os.Environ(), "GOOS="+goos, "GOARCH="+goarch, "CGO_ENABLED=0")
		c.Stderr = os.Stderr
		return c.Run()
	}
	if err := build(target, arch, "server"+suffix, "./cmd/server"); err != nil {
		return err
	}
	if err := build(target, arch, "desktop"+suffix, "./cmd/desktop"); err != nil {
		return err
	}
	if err := build("js", "wasm", "web/app.wasm", "./cmd/desktop"); err != nil {
		return err
	}
	for _, name := range []string{"LICENSE", "README.md", "README.zh-CN.md", "docs/PRD.md", "openspec/changes/native-desktop-server/proposal.md", "openspec/changes/portable-library/tasks.md", "openspec/changes/movie-formats/proposal.md", "NOTICE.md", "web/index.html", "web/lightstack.svg", "third_party/notices/THIRD-PARTY.txt", "internal/extensions/README.md", "internal/extensions/manifest.json", "internal/extensions/discovery.json", "internal/extensions/theme.json"} {
		if err := copyFile(name, filepath.Join(dir, name)); err != nil {
			return err
		}
	}
	if err := copyFile("third_party/notices/THIRD-PARTY.txt", filepath.Join(dir, "web", "THIRD-PARTY.txt")); err != nil {
		return err
	}
	if err := copyFile(filepath.Join(runtime.GOROOT(), "lib", "wasm", "wasm_exec.js"), filepath.Join(dir, "web", "wasm_exec.js")); err != nil {
		return err
	}
	fmt.Println(dir)
	return nil
}
func copyFile(src, dst string) error {
	f, e := os.Open(src)
	if e != nil {
		return e
	}
	defer f.Close()
	if e = os.MkdirAll(filepath.Dir(dst), 0755); e != nil {
		return e
	}
	out, e := os.OpenFile(dst, os.O_CREATE|os.O_WRONLY|os.O_EXCL, 0644)
	if e != nil {
		return e
	}
	_, e = io.Copy(out, f)
	return errors.Join(e, out.Close())
}
