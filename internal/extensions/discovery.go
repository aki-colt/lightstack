package extensions

import (
	_ "embed"
	"encoding/json/v2"
	"errors"
	"os"
	"slices"
	"strconv"
	"strings"
	"unicode/utf8"
)

//go:embed discovery.json
var discovery []byte

type catalogPage struct {
	title  string
	number [3]int
}

func parseDiscovery(data []byte) (catalogPage, error) {
	var m manifest
	if len(data) > maxManifest || json.Unmarshal(data, &m, json.RejectUnknownMembers(true)) != nil || m.SchemaVersion != 1 || m.ID != "org.lightstack.catalog" || m.HostAPI != ">=1.0.0 <2.0.0" || !versionPattern.MatchString(m.Version) ||
		!slices.Equal(m.Required, []string{"page.catalog"}) || !slices.Equal(m.Permissions, []string{"catalog.searchSelected"}) ||
		m.SettingsVersion != 0 || len(m.Settings) > 0 || m.LogicABI != 0 || m.LogicHash != "" {
		return catalogPage{}, ErrManifest
	}
	c := m.Contributes
	if len(c.Pages) != 1 || len(c.Menus)+len(c.Events)+len(c.Actions) != 0 {
		return catalogPage{}, ErrManifest
	}
	p := c.Pages[0]
	if p.ID != "discovery" || p.Slot != "navigation" || p.Widget != "catalog.results" || p.Query != "sources.search" || p.SortSetting != "" || p.DensitySetting != "" ||
		!display(p.Title) || strings.TrimSpace(p.Title) != p.Title || utf8.RuneCountInString(p.Title) > 16 || slices.Contains([]string{"设置", "收藏夹", "资源库", "上传", "刷新", "退出", "下载任务"}, p.Title) {
		return catalogPage{}, ErrManifest
	}
	page := catalogPage{title: p.Title}
	for i, s := range strings.Split(m.Version, ".") {
		page.number[i], _ = strconv.Atoi(s)
	}
	return page, nil
}
func builtinDiscovery() catalogPage {
	p, err := parseDiscovery(discovery)
	if err != nil {
		panic(err)
	}
	return p
}

// The discovery contribution never edits provider permissions or account state.
func (h *Host) Discovery() string {
	h.mu.RLock()
	defer h.mu.RUnlock()
	if h.disabled {
		return ""
	}
	return h.catalog.title
}
func (h *Host) installDiscovery(data []byte) error {
	p, e := parseDiscovery(data)
	if e != nil {
		return e
	}
	h.mu.Lock()
	defer h.mu.Unlock()
	if h.pinned {
		return ErrStale
	}
	if h.catalog == p {
		return nil
	}
	if slices.Compare(p.number[:], h.catalog.number[:]) <= 0 {
		return ErrVersion
	}
	h.catalog = p
	return nil
}
func (h *Host) pollDiscovery(root *os.Root) error {
	if _, err := root.Lstat("discovery.json"); errors.Is(err, os.ErrNotExist) {
		return nil
	}
	data, err := readFile(root, "discovery.json", maxManifest)
	if err != nil {
		return err
	}
	return h.installDiscovery(data)
}
