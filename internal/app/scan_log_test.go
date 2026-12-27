package app

import (
	"bytes"
	"encoding/json"
	"github.com/aki-colt/lightstack/internal/wire"
	"log/slog"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

func TestScanLog(t *testing.T) {
	ctx := t.Context()
	var buffer bytes.Buffer
	root := t.TempDir()
	if e := os.WriteFile(filepath.Join(root, "Private-title.txt"), []byte("hello"), 0600); e != nil {
		t.Fatal(e)
	}
	a, e := Open(ctx, t.TempDir(), "sqlite", filepath.Join(t.TempDir(), "db"))
	if e != nil {
		t.Fatal(e)
	}
	defer a.Close()
	e = a.ConfigureManaged(ctx, FolderGrants{Trees: []string{"PrivateMount=" + root}, ReadOnly: []string{"PrivateMount"}, Managers: []string{"tester"}, Initial: []wire.ScanRoot{{Path: "PrivateMount"}}, ScanLogger: slog.New(slog.NewJSONHandler(&buffer, nil))})
	if e != nil {
		t.Fatal(e)
	}
	for i := 1; i <= 3; i++ {
		buffer.Reset()
		if e = a.refresh(ctx, time.Now().Add(time.Duration(i)*time.Minute), true); e != nil {
			t.Fatal(e)
		}
		if strings.Contains(buffer.String(), "Private") || strings.Contains(buffer.String(), root) {
			t.Fatal("private paths in logs")
		}
		var messages []string
		for _, b := range bytes.Split(bytes.TrimSpace(buffer.Bytes()), []byte{10}) {
			var row map[string]any
			if e = json.Unmarshal(b, &row); e != nil {
				t.Fatal(e)
			}
			msg := row["msg"].(string)
			messages = append(messages, msg)
			if row["elapsed_ms"] == nil || row["scan_id"] == nil {
				t.Fatal(row)
			}
			if msg == "scan.root" {
				if i == 2 && (row["read_bytes"] != float64(5) || row["db_rows"] != float64(1)) {
					t.Fatal(row)
				}
				if i == 3 && (row["read_bytes"] != float64(0) || row["reused"] != float64(1) || row["db_rows"] != float64(0)) {
					t.Fatal(row)
				}
			}
		}
		if strings.Join(messages, ",") != "scan.start,scan.root,scan.finish" {
			t.Fatal(messages)
		}
	}
}
