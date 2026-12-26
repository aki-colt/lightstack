package accounts

import (
	"bytes"
	"encoding/json"
	"testing"
)

func TestProtectedRecord(t *testing.T) {
	const name = "reader"
	for _, pw := range []string{"x", " 密 "} {
		raw, err := Create(name, []byte(pw))
		if err != nil {
			t.Fatal(err)
		}
		entries, err := Parse(raw)
		if err != nil {
			t.Fatal(err)
		}
		entry := entries[name]
		if entry.plain != "" || !entry.Verify(pw) || entry.Verify("") || entry.Verify(pw+" ") {
			t.Fatal("password mismatch")
		}
		again, err := Create(name, []byte(pw))
		if err != nil {
			t.Fatal(err)
		}
		fresh, err := Parse(again)
		if err != nil {
			t.Fatal(err)
		}
		if len(entry.SigningKey()) != 32 || bytes.Equal(entry.SigningKey(), fresh[name].SigningKey()) || bytes.Equal(entry.protected.Salt, fresh[name].protected.Salt) || bytes.Equal(entry.protected.Verifier, fresh[name].protected.Verifier) {
			t.Fatal("missing record separation")
		}
		for _, field := range []string{"Version", "Verifier", "Salt", "SigningKey"} {
			var m map[string]map[string]any
			if err := json.Unmarshal(raw, &m); err != nil {
				t.Fatal(err)
			}
			delete(m[name], field)
			corrupt, _ := json.Marshal(m)
			if _, err := Parse(corrupt); err == nil {
				t.Fatal("accepted record without", field)
			}
		}
	}
	if _, err := Create(name, nil); err == nil {
		t.Fatal("empty password")
	}
}
