// Package accounts validates server configuration and verifies login passwords.
package accounts

import (
	"bytes"
	"crypto/rand"
	"crypto/subtle"
	"encoding/json"
	"errors"
	"unicode/utf8"

	"golang.org/x/crypto/argon2"
)

var errInvalid = errors.New("invalid account configuration")

type record struct {
	Version                    int
	Salt, Verifier, SigningKey []byte
}

type Entry struct {
	plain     string
	protected *record
}

// Version 1 fixes the Argon2id parameters. File contents cannot raise the cost.
func derive(password, salt []byte) []byte {
	return argon2.IDKey(password, salt, 3, 64*1024, 4, 32)
}

func validName(name string) bool { return len(name) > 0 && len(name) <= 64 && utf8.ValidString(name) }

// Create returns a private server configuration, never a client credential.
func Create(name string, password []byte) ([]byte, error) {
	if !validName(name) || len(password) == 0 || !utf8.Valid(password) {
		return nil, errInvalid
	}
	r := record{Version: 1, Salt: make([]byte, 16), SigningKey: make([]byte, 32)}
	rand.Read(r.Salt)
	rand.Read(r.SigningKey)
	r.Verifier = derive(password, r.Salt)
	return json.Marshal(map[string]record{name: r})
}

func Parse(raw []byte) (map[string]Entry, error) {
	var entries map[string]json.RawMessage
	if !utf8.Valid(raw) || json.Unmarshal(raw, &entries) != nil || len(entries) == 0 {
		return nil, errInvalid
	}
	out := make(map[string]Entry, len(entries))
	for name, value := range entries {
		if !validName(name) {
			return nil, errInvalid
		}
		if value[0] == '"' {
			var password string
			if json.Unmarshal(value, &password) != nil || password == "" {
				return nil, errInvalid
			}
			out[name] = Password(password)
			continue
		}
		var r record
		d := json.NewDecoder(bytes.NewReader(value))
		d.DisallowUnknownFields()
		if d.Decode(&r) != nil || r.Version != 1 || len(r.Salt) != 16 || len(r.SigningKey) != 32 || len(r.Verifier) != 32 {
			return nil, errInvalid
		}
		out[name] = Entry{protected: &r}
	}
	return out, nil
}

// Password retains the original string configuration and its v1 device signatures.
func Password(value string) Entry { return Entry{plain: value} }

func (e Entry) Verify(input string) bool {
	if input == "" {
		return false
	}
	if r := e.protected; r != nil {
		return subtle.ConstantTimeCompare(derive([]byte(input), r.Salt), r.Verifier) == 1
	}
	return subtle.ConstantTimeCompare([]byte(e.plain), []byte(input)) == 1
}

func (e Entry) SigningKey() []byte {
	if e.protected != nil {
		return e.protected.SigningKey
	}
	return []byte(e.plain)
}
