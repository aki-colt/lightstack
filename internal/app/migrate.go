package app

import (
	"context"
	"crypto/sha256"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"slices"
	"strings"

	"github.com/aki-colt/lightstack/internal/legacy"
	"github.com/aki-colt/lightstack/internal/media"
	"github.com/aki-colt/lightstack/internal/paths"
	"github.com/aki-colt/lightstack/internal/store"
	"github.com/aki-colt/lightstack/internal/wire"
)

type Migration struct {
	Media, Legacy, Inventory, Account, State, Apply string
	AllowPartial                                    bool
}

var ErrPlan = errors.New("migration requires a fresh destination and matching reviewed plan")

const inputLimit = 64 << 20

func readSnapshot(root, file string) ([]byte, error) {
	p, e := paths.Private(root, file)
	if e != nil {
		return nil, e
	}
	f, e := os.Open(p)
	if e != nil {
		return nil, e
	}
	defer f.Close()
	raw, e := io.ReadAll(io.LimitReader(f, inputLimit+1))
	if e != nil || len(raw) > inputLimit {
		return nil, legacy.ErrInput
	}
	return raw, nil
}

func (a *App) restoreEditorial(ctx context.Context) error {
	data, e := a.db.Editorial(ctx, a.principal(""))
	if e != nil {
		return e
	}
	items := map[string]wire.Item{}
	for id, raw := range data {
		var it wire.Item
		if json.Unmarshal([]byte(raw), &it) != nil || it.ID != id {
			return store.ErrInvalid
		}
		items[id] = it
	}
	a.editorial = items
	a.editorialRaw = data
	a.Media.Annotate(items)
	return nil
}

func Inventory(ctx context.Context, root, prefix, out string) error {
	if _, e := os.Lstat(out); !os.IsNotExist(e) {
		return ErrPlan
	}
	target, e := paths.State(root, out)
	if e != nil || target == ":memory:" {
		return ErrPlan
	}
	lib, e := media.Open(root)
	if e != nil {
		return e
	}
	defer lib.Close()
	data, e := legacy.Export(ctx, lib, prefix)
	if e != nil {
		return e
	}
	if len(data) > inputLimit {
		return legacy.ErrInput
	}
	return publish(ctx, target, func(tmp string) error {
		return os.WriteFile(tmp, data, 0600)
	})
}

// The old profile is never opened by a SQL driver. A candidate is built
// privately and published with an exclusive filesystem operation in its own directory.
func publish(ctx context.Context, target string, build func(string) error) error {
	staging, e := os.MkdirTemp(filepath.Dir(target), ".lightstack-copy-")
	if e != nil {
		return e
	}
	defer os.RemoveAll(staging)
	tmp := filepath.Join(staging, "candidate")
	if e = build(tmp); e != nil {
		return e
	}
	f, e := os.OpenFile(tmp, os.O_RDWR, 0)
	if e != nil {
		return e
	}
	if err := errors.Join(f.Sync(), f.Close()); err != nil {
		return err
	}
	if e = os.Chmod(tmp, 0600); e != nil {
		return e
	}
	files, e := paths.StateFiles(target)
	if e != nil || len(files) != 0 {
		return ErrPlan
	}
	if e = ctx.Err(); e != nil {
		return e
	}
	if e = publishExclusive(tmp, target); e != nil {
		return e
	}
	d, e := os.OpenRoot(filepath.Dir(target))
	if e != nil {
		return e
	}
	defer d.Close()
	return syncDirectory(d)
}

func Migrate(ctx context.Context, m Migration) (legacy.Report, error) {
	var empty legacy.Report
	if e := ctx.Err(); e != nil {
		return empty, e
	}
	if strings.TrimSpace(m.Account) == "" || len(m.Account) > 64 || m.Media == "" || strings.ContainsRune(m.Account, 0) {
		return empty, legacy.ErrInput
	}
	if _, e := os.Lstat(m.State); !os.IsNotExist(e) {
		return empty, ErrPlan
	}
	target, e := paths.State(m.Media, m.State)
	if e != nil || target == ":memory:" {
		return empty, ErrPlan
	}
	if files, e := paths.StateFiles(target); e != nil || len(files) > 0 {
		return empty, ErrPlan
	}
	inv, e := readSnapshot(m.Media, m.Inventory)
	if e != nil {
		return empty, e
	}
	raw, e := readSnapshot(m.Media, m.Legacy)
	if e != nil {
		return empty, e
	}
	a, e := Open(ctx, m.Media, "sqlite", ":memory:", m.Legacy, m.Inventory)
	if e != nil {
		return empty, e
	}
	defer a.Close()
	plan, e := legacy.Build(ctx, a.Media, inv, raw)
	if e != nil {
		return empty, e
	}
	ids := []string{}
	for _, it := range a.Media.Snapshot() {
		ids = append(ids, it.ID)
	}
	slices.Sort(ids)
	stamp, e := json.Marshal([]any{"copy-v1", a.root, target, m.Account, sha256.Sum256(inv), sha256.Sum256(raw), ids, plan})
	if e != nil {
		return empty, e
	}
	plan.Fingerprint = fmt.Sprintf("%x", sha256.Sum256(stamp))
	if m.Apply == "" {
		return plan.Report, nil
	}
	if plan.Items == 0 || plan.Fingerprint != m.Apply || plan.Skipped > 0 && !m.AllowPartial {
		return plan.Report, ErrPlan
	}
	e = publish(ctx, target, func(tmp string) error {
		db, err := store.Open(ctx, "sqlite", tmp)
		if err != nil {
			return err
		}
		err = errors.Join(a.writePlan(ctx, db, m.Account, plan), db.Close())
		if err != nil {
			return err
		}
		// Recheck identity after writing the candidate, before exposing it.
		for _, it := range a.Media.Snapshot() {
			if _, err = a.Media.Source(it.ID); err != nil {
				return err
			}
		}
		for file, original := range map[string][]byte{m.Inventory: inv, m.Legacy: raw} {
			b, err := readSnapshot(m.Media, file)
			if err != nil || sha256.Sum256(b) != sha256.Sum256(original) {
				return ErrPlan
			}
		}
		return nil
	})
	plan.Applied = e == nil
	return plan.Report, e
}

func (a *App) writePlan(ctx context.Context, db *store.Store, account string, plan legacy.Plan) error {
	user := a.principal(account)
	keys := make([]string, 0, len(plan.Works))
	for id := range plan.Works {
		keys = append(keys, id)
	}
	slices.Sort(keys)
	for _, key := range keys {
		w := plan.Works[key]
		if w.Info != nil {
			b, e := json.Marshal(w.Info)
			if e != nil {
				return e
			}
			if e = db.PutEditorial(ctx, a.principal(""), w.ID, string(b)); e != nil {
				return e
			}
		}
		for _, folder := range w.Folders {
			if _, e := db.Add(ctx, user, folder, w.ID); e != nil {
				return e
			}
		}
		if w.Position != nil {
			p, e := db.Claim(ctx, user, w.ID)
			if e != nil {
				return e
			}
			if _, e = db.Save(ctx, user, w.ID, p.Epoch, 1, *w.Position); e != nil {
				return e
			}
		}
		for _, mark := range w.Marks {
			if _, e := db.PutBookmark(ctx, user, w.ID, store.Bookmark(mark)); e != nil {
				return e
			}
		}
	}
	return nil
}
