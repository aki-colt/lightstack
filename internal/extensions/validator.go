package extensions

import (
	"context"
	"encoding/json/v2"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"slices"
	"strings"

	"github.com/tetratelabs/wazero"
	"github.com/tetratelabs/wazero/api"
)

// ValidateDirectory checks a static snapshot against the embedded releases.
// It never activates a contribution, starts a worker or calls guest code.
func ValidateDirectory(dir string) (string, error) {
	if dir == "" || strings.HasPrefix(filepath.VolumeName(dir), `\\`) {
		return "", errors.New("provide a local extension directory")
	}
	dir = filepath.Clean(dir)
	info, err := os.Lstat(dir)
	if err != nil || !info.IsDir() {
		return "", errors.New("expected an existing directory, not a file or symbolic link")
	}
	root, err := os.OpenRoot(dir)
	if err != nil {
		return "", errors.New("cannot open extension directory")
	}
	defer root.Close()
	opened, err := root.Stat(".")
	if err != nil || !os.SameFile(info, opened) {
		return "", errors.New("extension directory changed during validation")
	}

	files := make(map[string][]byte)
	for _, name := range []string{"manifest.json", "logic.wasm", "discovery.json", "theme.json"} {
		st, err := root.Lstat(name)
		if errors.Is(err, os.ErrNotExist) {
			continue
		}
		if err != nil || !st.Mode().IsRegular() {
			return "", fmt.Errorf("%s: expected a readable regular file without links", name)
		}
		limit := maxManifest
		if name == "logic.wasm" {
			limit = maxLogic
		}
		if st.Size() < 1 || st.Size() > int64(limit) {
			return "", fmt.Errorf("%s: size must be 1 to %d bytes", name, limit)
		}
		files[name], err = readFile(root, name, int64(limit))
		if err != nil {
			return "", fmt.Errorf("%s: cannot read a stable package file", name)
		}
	}
	if len(files) == 0 {
		return "", errors.New("no package found, expected manifest.json, discovery.json or theme.json")
	}
	var report strings.Builder
	if data, logic := files["manifest.json"], files["logic.wasm"]; data != nil || logic != nil {
		if err := checkCollection(&report, data, logic); err != nil {
			return "", err
		}
	}
	if data := files["discovery.json"]; data != nil {
		page, err := parseDiscovery(data)
		if err != nil {
			return "", errors.New("discovery.json: invalid catalog declaration, check title, widget, host API and permissions")
		}
		base := builtinDiscovery()
		if page != base && slices.Compare(page.number[:], base.number[:]) <= 0 {
			return "", errors.New("discovery.json: changed catalog must have a newer version than the embedded release")
		}
		fmt.Fprintf(&report, "discovery.json: org.lightstack.catalog %d.%d.%d [page.catalog]\n", page.number[0], page.number[1], page.number[2])
	}
	if data := files["theme.json"]; data != nil {
		theme, err := parseTheme(data)
		if err != nil {
			return "", errors.New("theme.json: invalid palette, check version, host API, permissions, colors and contrast")
		}
		fmt.Fprintf(&report, "theme.json: org.lightstack.palette %s [theme.palette]\n", theme.view.Version)
	}
	// Presence is meaningful even if the marker is a directory or link.
	if _, err := root.Lstat("rollback"); err == nil {
		report.WriteString("rollback: present, activation is pinned to built-in profiles.\n")
	} else if !errors.Is(err, os.ErrNotExist) {
		return "", errors.New("rollback: cannot check marker presence")
	}
	report.WriteString("Static checks passed. No plugin was installed or executed.\n")
	return report.String(), nil
}

func checkCollection(report *strings.Builder, data, logic []byte) error {
	if data == nil {
		return errors.New("logic.wasm: orphan module requires manifest.json")
	}
	r, err := parse(data, logic)
	if err != nil {
		// The host rejects a package as a unit. Identify pairing failures for authors.
		var m manifest
		if json.Unmarshal(data, &m, json.RejectUnknownMembers(true)) != nil {
			return errors.New("manifest.json: invalid JSON, duplicate or unsupported field")
		}
		switch {
		case !m.supported() || !versionPattern.MatchString(m.Version):
			return errors.New("manifest.json: invalid collection version, host API, permissions, settings or contributions")
		case logic == nil:
			return errors.New("logic.wasm: missing module declared by manifest.json")
		case m.LogicABI != 1 || m.LogicHash == "":
			return errors.New("logic.wasm: manifest.json must declare ABI 1 and logicSHA256")
		default:
			return errors.New("logic.wasm: SHA-256 does not match manifest.json")
		}
	}
	if r.view.HasLogic {
		if !validSections(r.logic) {
			return errors.New("logic.wasm: expected ABI 1 with only score(i32) -> i32")
		}
		if err := checkInstructions(r.logic); err != nil {
			return err
		}
	}
	base, err := parse(builtin, nil)
	if err != nil {
		return errors.New("manifest.json: invalid embedded baseline")
	}
	if r.digest != base.digest && slices.Compare(r.number[:], base.number[:]) <= 0 {
		return errors.New("manifest.json: changed collection must have a newer version than the embedded release")
	}
	fmt.Fprintf(report, "manifest.json: %s %s [page.list, menu.membership, command.unlinkWork]\n", r.view.ID, r.view.Version)
	if r.view.HasLogic {
		report.WriteString("logic.wasm: ABI 1 score(i32) -> i32, SHA-256 verified\n")
	}
	return nil
}

// Compile only after the size and ABI checks. Compilation type-checks the
// instructions without creating an instance or invoking the score function.
func checkInstructions(code []byte) error {
	ctx := context.Background()
	cfg := wazero.NewRuntimeConfigInterpreter().WithCoreFeatures(api.CoreFeaturesV1).
		WithMemoryLimitPages(1).WithDebugInfoEnabled(false)
	runtime := wazero.NewRuntimeWithConfig(ctx, cfg)
	defer runtime.Close(ctx)
	compiled, err := runtime.CompileModule(ctx, code)
	if err != nil {
		return errors.New("logic.wasm: invalid WebAssembly instructions or encoding")
	}
	return compiled.Close(ctx)
}
