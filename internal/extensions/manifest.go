// Package extensions owns reviewed collection-tool contributions. It never
// executes UI code or grants a module access to the library.
package extensions

import (
	"bytes"
	"crypto/sha256"
	_ "embed"
	"encoding/json/v2"
	"errors"
	"fmt"
	"regexp"
	"slices"
	"strconv"
	"strings"
	"unicode"

	"github.com/aki-colt/lightstack/internal/extensions/settings"
)

//go:embed manifest.json
var builtin []byte

const (
	maxManifest = 16 << 10
	maxLogic    = 16 << 10
)

var (
	ErrManifest = errors.New("invalid or unsupported collection extension")
	ErrStale    = errors.New("collection extension disabled or changed")
	ErrVersion  = errors.New("upgrade requires a newer release")
	ErrLogic    = errors.New("extension logic unavailable")
)

type View = settings.View
type release struct {
	view   View
	digest [sha256.Size]byte
	number [3]int
	logic  []byte
}

type manifest struct {
	SchemaVersion   int      `json:"schemaVersion"`
	ID              string   `json:"id"`
	Version         string   `json:"version"`
	HostAPI         string   `json:"hostApi"`
	SettingsVersion int      `json:"settingsVersion"`
	LogicABI        int      `json:"logicAbi"`
	LogicHash       string   `json:"logicSHA256"`
	Required        []string `json:"required"`
	Permissions     []string `json:"permissions"`
	Settings        []struct {
		ID      string   `json:"id"`
		Scope   string   `json:"scope"`
		Type    string   `json:"type"`
		Values  []string `json:"values"`
		Default string   `json:"default"`
	} `json:"settings"`
	Contributes struct {
		Pages []struct {
			ID             string `json:"id"`
			Title          string `json:"title"`
			Slot           string `json:"slot"`
			Widget         string `json:"widget"`
			Query          string `json:"query"`
			SortSetting    string `json:"sortSetting"`
			DensitySetting string `json:"densitySetting"`
		} `json:"pages"`
		Menus []struct {
			ID        string `json:"id"`
			Slot      string `json:"slot"`
			Label     string `json:"label"`
			Selection string `json:"selection"`
			Action    string `json:"action"`
		} `json:"menus"`
		Actions []struct {
			ID           string `json:"id"`
			Command      string `json:"command"`
			Target       string `json:"target"`
			Confirmation string `json:"confirmation"`
		} `json:"actions"`
		Events []struct {
			Name   string `json:"name"`
			Effect string `json:"effect"`
			Page   string `json:"page"`
		} `json:"events"`
	} `json:"contributes"`
}

var idPattern = regexp.MustCompile("^[a-zA-Z][a-zA-Z0-9_-]{0,31}$")
var versionPattern = regexp.MustCompile(`^(0|[1-9][0-9]{0,5})\.(0|[1-9][0-9]{0,5})\.(0|[1-9][0-9]{0,5})$`)

func display(s string) bool {
	if strings.TrimSpace(s) == "" || len(s) > 128 {
		return false
	}
	for _, r := range s {
		if !unicode.IsPrint(r) {
			return false
		}
	}
	return true
}

func parse(data, logic []byte) (release, error) {
	var m manifest
	if len(data) > maxManifest || len(logic) > maxLogic ||
		json.Unmarshal(data, &m, json.RejectUnknownMembers(true)) != nil ||
		!versionPattern.MatchString(m.Version) || !m.supported() {
		return release{}, ErrManifest
	}
	if len(logic) == 0 {
		if m.LogicABI != 0 || m.LogicHash != "" {
			return release{}, ErrManifest
		}
	} else if m.LogicABI != 1 || m.LogicHash != fmt.Sprintf("%x", sha256.Sum256(logic)) {
		return release{}, ErrManifest
	}
	normalized, err := json.Marshal(m)
	if err != nil {
		return release{}, ErrManifest
	}
	r := release{digest: sha256.Sum256(normalized), view: View{
		ID: m.ID, Version: m.Version, Title: m.Contributes.Pages[0].Title, Label: m.Contributes.Menus[0].Label, HasLogic: len(logic) > 0,
	}, logic: bytes.Clone(logic)}
	for i, part := range strings.Split(m.Version, ".") {
		r.number[i], _ = strconv.Atoi(part)
	}
	return r, nil
}

// The first profile allows one linked page, menu, action, and invalidation.
// Extra capabilities require an explicit host change, never an implicit grant.
func (m manifest) supported() bool {
	if m.SchemaVersion != 1 || m.SettingsVersion != 1 || m.HostAPI != ">=1.0.0 <2.0.0" || m.ID != settings.ID ||
		!slices.Equal(m.Required, []string{"page.list", "menu.membership", "command.unlinkWork"}) ||
		!slices.Equal(m.Permissions, []string{"memberships.readOwn", "memberships.unlinkSelectedWork"}) ||
		len(m.Settings) != 2 {
		return false
	}
	order, density := m.Settings[0], m.Settings[1]
	if order.ID != "sort" || order.Type != "enum" || order.Scope != "account" || order.Default != "recent" ||
		!slices.Equal(order.Values, []string{"recent", "title"}) ||
		density.ID != "density" || density.Type != "enum" || density.Scope != "device" || density.Default != "comfortable" ||
		!slices.Equal(density.Values, []string{"compact", "comfortable"}) {
		return false
	}
	c := m.Contributes
	if len(c.Pages) != 1 || len(c.Menus) != 1 || len(c.Actions) != 1 || len(c.Events) != 1 {
		return false
	}
	p, menu, a, event := c.Pages[0], c.Menus[0], c.Actions[0], c.Events[0]
	if !idPattern.MatchString(p.ID) || !idPattern.MatchString(menu.ID) || !idPattern.MatchString(a.ID) || p.ID == menu.ID || p.ID == a.ID || menu.ID == a.ID {
		return false
	}
	return display(p.Title) && p.Slot == "navigation" && p.Widget == "list" &&
		p.Query == "memberships.mine" && p.SortSetting == order.ID && p.DensitySetting == density.ID &&
		menu.Slot == "membership.context" && display(menu.Label) &&
		menu.Selection == "oneWorkMembership" && menu.Action == a.ID &&
		a.Command == "memberships.unlinkSelectedWork" && a.Target == "host.selection" && a.Confirmation == "host.preview" &&
		event.Name == "membership.changed" && event.Effect == "invalidate" && event.Page == p.ID
}
