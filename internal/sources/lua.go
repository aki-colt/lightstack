package sources

import (
	"context"
	"encoding/json"
	"slices"
	"strconv"
	"strings"
	"unicode"
	"unicode/utf8"

	"github.com/aki-colt/lightstack/internal/cataloglink"
	"github.com/aki-colt/lightstack/internal/wire"
	lua "github.com/yuin/gopher-lua"
)

// Only embedded programs run here. JSON containers are opaque handles, not
// mutable Lua tables. No standard library, module loader or I/O is installed.
func parse(ctx context.Context, script string, data []byte, out *wire.SourceResult) error {
	var root map[string]any
	if json.Unmarshal(data, &root) != nil || root == nil {
		return unavailable
	}
	l := lua.NewState(lua.Options{SkipOpenLibs: true, CallStackSize: 32, RegistrySize: 256})
	defer l.Close()
	l.SetContext(ctx)
	l.SetGlobal("get", l.NewFunction(get))
	l.SetGlobal("size", l.NewFunction(size))
	l.SetGlobal("emit", l.NewFunction(func(l *lua.LState) int {
		if len(out.Hits) >= pageSize {
			return 0
		}
		title := field(l.Get(1), 256)
		if title == "" {
			return 0
		}
		hit := wire.Hit{Title: title, Author: field(l.Get(2), 192), Publisher: field(l.Get(3), 128)}
		if year, ok := l.Get(4).(lua.LNumber); ok && year > 0 && year <= 9999 && lua.LNumber(int(year)) == year {
			hit.Year = int(year)
		}
		if out.ID == "artic" {
			id, numeric := l.Get(5).(lua.LNumber)
			imageID, textual := l.Get(6).(lua.LString)
			if !numeric || !textual || !imageKey.MatchString(string(imageID)) {
				return 0
			}
			hit.URL = cataloglink.Details("artic", strconv.FormatFloat(float64(id), 'f', -1, 64))
			if hit.URL == "" {
				return 0
			}
			hit.ImageID = string(imageID)
		} else if id, ok := l.Get(5).(lua.LString); ok {
			hit.URL = cataloglink.Details(out.ID, string(id))
		}
		hit.Tags = subjectLabels(l.Get(7), l.Get(8))
		out.Hits = append(out.Hits, hit)
		return 0
	}))
	fn, err := l.LoadString(script)
	if err != nil {
		return unavailable
	}
	l.Push(fn)
	l.Push(value(l, root))
	l.Push(lua.LNumber(out.Page))
	l.Push(lua.LNumber(pageSize))
	if l.PCall(3, 1, nil) != nil {
		return unavailable
	}
	more, ok := l.Get(-1).(lua.LBool)
	if !ok {
		return unavailable
	}
	out.More = bool(more) && out.Page < pageLimit
	return nil
}

func value(l *lua.LState, v any) lua.LValue {
	switch x := v.(type) {
	case bool:
		return lua.LBool(x)
	case string:
		return lua.LString(x)
	case float64:
		return lua.LNumber(x)
	case map[string]any, []any:
		ud := l.NewUserData()
		ud.Value = x
		return ud
	}
	return lua.LNil
}

func get(l *lua.LState) int {
	var result any
	if ud, ok := l.Get(1).(*lua.LUserData); ok {
		switch obj := ud.Value.(type) {
		case map[string]any:
			if key, ok := l.Get(2).(lua.LString); ok {
				result = obj[string(key)]
			}
		case []any:
			if index, ok := l.Get(2).(lua.LNumber); ok && index >= 1 && index <= lua.LNumber(len(obj)) {
				result = obj[int(index)-1]
			}
		}
	}
	l.Push(value(l, result))
	return 1
}

func size(l *lua.LState) int {
	if ud, ok := l.Get(1).(*lua.LUserData); ok {
		if a, ok := ud.Value.([]any); ok {
			l.Push(lua.LNumber(len(a)))
			return 1
		}
	}
	l.Push(lua.LNil)
	return 1
}

// Keep arrays as opaque JSON handles. Never recurse into an unexpected
// container, truncate a subject or turn one label into multiple tags.
func subjectLabels(primary, secondary lua.LValue) string {
	const maxLabels = 12
	const separator = ", "
	var labels []string
	budget := 768
	for _, source := range []lua.LValue{primary, secondary} {
		ud, ok := source.(*lua.LUserData)
		if !ok {
			continue
		}
		values, _ := ud.Value.([]any)
		for _, value := range values[:min(32, len(values))] {
			raw, ok := value.(string)
			if !ok || len(raw) > 256 || strings.ContainsAny(raw, ",，;；、") || strings.IndexFunc(raw, invalidSubjectRune) >= 0 {
				continue
			}
			label := strings.Join(strings.Fields(raw), " ")
			if label == "" || utf8.RuneCountInString(label) > 64 || len(label) > budget {
				continue
			}
			if slices.ContainsFunc(labels, func(other string) bool { return strings.EqualFold(label, other) }) {
				continue
			}
			labels = append(labels, label)
			budget -= len(label) + len(separator)
			if len(labels) == maxLabels {
				return strings.Join(labels, separator)
			}
		}
	}
	return strings.Join(labels, separator)
}

func invalidSubjectRune(r rune) bool {
	return r == utf8.RuneError || unicode.IsControl(r) || unicode.Is(unicode.Bidi_Control, r)
}

func field(v lua.LValue, limit int) string {
	text, ok := v.(lua.LString)
	if !ok {
		return ""
	}
	var out strings.Builder
	gap := false
	for _, r := range string(text) {
		if unicode.IsSpace(r) || unicode.IsControl(r) {
			gap = out.Len() > 0
			continue
		}
		if unicode.Is(unicode.Bidi_Control, r) {
			continue
		}
		if gap {
			out.WriteByte(' ')
			gap = false
		}
		out.WriteRune(r)
		limit--
		if limit == 0 {
			break
		}
	}
	return out.String()
}
