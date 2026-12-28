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
	"regexp"
	"runtime"
	"slices"
)

func main() {
	target := flag.String("os", runtime.GOOS, "target OS")
	arch := flag.String("arch", runtime.GOARCH, "target architecture")
	component := flag.String("component", "both", "client, server, or both")
	version := flag.String("version", "dev", "CLI build identifier")
	output := flag.String("out", "out", "build parent directory")
	flag.Parse()
	if flag.NArg() != 0 || programs(*component) == nil || !regexp.MustCompile("^[a-zA-Z0-9][a-zA-Z0-9.+_-]{0,79}$").MatchString(*version) {
		log.Fatal("invalid component, version or arguments")
	}
	if *target != "windows" && *target != "linux" && *target != "darwin" || *arch != "amd64" && *arch != "arm64" {
		log.Fatal("unsupported target")
	}
	if e := bundle(*target, *arch, *component, *version, *output); e != nil {
		log.Fatal(e)
	}
}
func programs(component string) []string {
	switch component {
	case "server":
		return []string{"server"}
	case "client":
		return []string{"desktop", "lightstack"}
	case "both":
		return []string{"server", "desktop", "lightstack"}
	}
	return nil
}

func bundle(target, arch, component, version, output string) error {
	dir := filepath.Join(output, "lightstack-"+target+"-"+arch)
	if component != "both" {
		dir += "-" + component
	}
	if err := os.MkdirAll(output, 0755); err != nil {
		return err
	}
	if err := os.Mkdir(dir, 0755); err != nil {
		return fmt.Errorf("choose a clean output directory: %w", err)
	}
	server := slices.Contains(programs(component), "server")
	if err := os.Mkdir(filepath.Join(dir, "web"), 0755); err != nil {
		return err
	}
	suffix := ""
	if target == "windows" {
		suffix = ".exe"
	}
	build := func(goos, goarch, name, pkg string) error {
		c := exec.Command("go", "build", "-buildvcs=false", "-trimpath", "-tags", "mygo_noinspector", "-ldflags=-s -w -X main.version="+version, "-o", filepath.Join(dir, name), pkg)
		c.Env = append(os.Environ(), "GOOS="+goos, "GOARCH="+goarch, "CGO_ENABLED=0")
		c.Stderr = os.Stderr
		return c.Run()
	}
	for _, name := range programs(component) {
		if err := build(target, arch, name+suffix, "./cmd/"+name); err != nil {
			return err
		}
	}
	if server {
		if err := build("js", "wasm", "web/app.wasm", "./cmd/desktop"); err != nil {
			return err
		}
	}
	files := []string{"LICENSE", "CHANGELOG.md", "README.md", "README.zh-CN.md", "NOTICE.md", "web/lightstack.svg", "third_party/notices/THIRD-PARTY.txt", "internal/extensions/README.md", "internal/extensions/manifest.json", "internal/extensions/discovery.json", "internal/extensions/theme.json"}
	if server {
		files = append(files, "web/index.html")
	}
	for _, name := range files {
		if err := copyFile(name, filepath.Join(dir, name)); err != nil {
			return err
		}
	}
	for _, root := range []string{"docs", "openspec"} {
		err := filepath.WalkDir(root, func(name string, d os.DirEntry, err error) error {
			if err != nil {
				return err
			}
			if d.Type().IsRegular() && filepath.Ext(name) == ".md" {
				return copyFile(name, filepath.Join(dir, name))
			}
			return nil
		})
		if err != nil {
			return err
		}
	}
	if !server {
		fmt.Println(dir)
		return nil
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
