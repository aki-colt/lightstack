package store

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"time"
)

const schemaVersion = 19

// MariaDB DDL may commit independently. Keep each version additive and
// replayable, and advance its marker only after all of its statements succeed.
func (s *Store) migrate(ctx context.Context) error {
	const versions = "CREATE TABLE IF NOT EXISTS ls_schema (singleton INTEGER PRIMARY KEY, version_num INTEGER NOT NULL)"
	if _, err := s.db.ExecContext(ctx, versions); err != nil {
		return err
	}
	var version int
	err := s.db.QueryRowContext(ctx, "SELECT version_num FROM ls_schema WHERE singleton=1").Scan(&version)
	switch {
	case errors.Is(err, sql.ErrNoRows):
		version = 0
	case err != nil:
		return err
	case version < 1 || version > schemaVersion:
		return ErrSchema
	}
	for ; version < schemaVersion; version++ {
		apply := func(db schemaExecutor) error {
			for _, stmt := range s.migration(version + 1) {
				if _, err := db.ExecContext(ctx, stmt); err != nil {
					return err
				}
			}
			if version == 0 {
				_, err := db.ExecContext(ctx, "INSERT INTO ls_schema(singleton,version_num) VALUES (1,1)")
				return err
			}
			return changed(db.ExecContext(ctx, s.bind("UPDATE ls_schema SET version_num=? WHERE singleton=1 AND version_num=?"), version+1, version))
		}
		if s.dialect == "mariadb" {
			err = apply(s.db)
		} else {
			err = s.atomic(ctx, func(tx *sql.Tx) error { return apply(tx) })
		}
		if err != nil {
			return err
		}
	}
	return nil
}

type schemaExecutor interface {
	ExecContext(context.Context, string, ...any) (sql.Result, error)
}

func (s *Store) migration(version int) []string {
	key, engine := "TEXT COLLATE BINARY", ""
	switch s.dialect {
	case "postgres":
		key = `TEXT COLLATE "C"`
	case "mariadb":
		key = "VARBINARY(512)"
		engine = " ENGINE=InnoDB"
	}
	switch version {
	case 1:
		return []string{
			fmt.Sprintf(`CREATE TABLE IF NOT EXISTS ls_progress (
    account_id %[1]s NOT NULL, item_id %[1]s NOT NULL,
    epoch BIGINT NOT NULL, write_seq BIGINT NOT NULL, location_value BIGINT NOT NULL,
    PRIMARY KEY (account_id,item_id))%[2]s`, key, engine),
			fmt.Sprintf(`CREATE TABLE IF NOT EXISTS ls_memberships (
    edge_id %[1]s PRIMARY KEY, account_id %[1]s NOT NULL,
    folder_id %[1]s NOT NULL, item_id %[1]s NOT NULL,
    UNIQUE (account_id,folder_id,item_id))%[2]s`, key, engine),
		}
	case 2:
		return []string{
			fmt.Sprintf(`CREATE TABLE IF NOT EXISTS ls_settings (
    account_id %[1]s PRIMARY KEY, enabled BOOLEAN NOT NULL, sort_order VARCHAR(16) NOT NULL)%[2]s`, key, engine),
		}
	case 3:
		// Old edges predate insertion tracking. The zero default keeps those
		// edges in a deterministic order behind newly created memberships.
		add := "ALTER TABLE ls_memberships ADD COLUMN "
		if s.dialect == "mariadb" {
			add += "IF NOT EXISTS "
		}
		return []string{
			fmt.Sprintf(`CREATE TABLE IF NOT EXISTS ls_membership_clock (
 account_id %[1]s PRIMARY KEY, ticks BIGINT NOT NULL)%[2]s`, key, engine),
			add + "created_order BIGINT NOT NULL DEFAULT 0",
			"CREATE INDEX IF NOT EXISTS ls_recent ON ls_memberships(account_id,created_order)",
		}
	case 4:
		name, note := "TEXT", "TEXT"
		if s.dialect == "mariadb" {
			// Preserve UTF-8 bytes even on databases using a legacy default charset.
			name, note = "VARBINARY(320)", "VARBINARY(2000)"
		}
		return []string{
			fmt.Sprintf(`CREATE TABLE IF NOT EXISTS ls_bookmark_limits (
 account_id %[1]s NOT NULL, item_id %[1]s NOT NULL, used_count INTEGER NOT NULL,
 PRIMARY KEY (account_id,item_id))%[2]s`, key, engine),
			fmt.Sprintf(`CREATE TABLE IF NOT EXISTS ls_bookmarks (
 account_id %[1]s NOT NULL, item_id %[1]s NOT NULL, bookmark_id %[1]s NOT NULL,
 display_name %[3]s NOT NULL, note_text %[4]s NOT NULL,
 location_value BIGINT NOT NULL, revision BIGINT NOT NULL,
 PRIMARY KEY (account_id,item_id,bookmark_id))%[2]s`, key, engine, name, note),
		}
	case 5:
		// Receipts outlive deletion but retain no user annotations.
		return []string{
			fmt.Sprintf(`CREATE TABLE IF NOT EXISTS ls_bookmark_receipts (
 account_id %[1]s NOT NULL, item_id %[1]s NOT NULL, operation_id %[1]s NOT NULL,
 bookmark_id %[1]s NOT NULL, PRIMARY KEY (account_id,item_id,operation_id))%[2]s`, key, engine),
		}
	case 6:
		payload := "TEXT"
		if s.dialect == "mariadb" {
			payload = "BLOB"
		}
		return []string{
			fmt.Sprintf(`CREATE TABLE IF NOT EXISTS ls_imports (
 library_id %[1]s NOT NULL, account_id %[1]s NOT NULL, operation_id %[1]s NOT NULL,
 fingerprint %[1]s NOT NULL, item_id %[1]s NOT NULL, relative_path %[1]s NOT NULL,
 metadata_json %[3]s NOT NULL, attempt_id %[1]s NOT NULL,
 PRIMARY KEY (library_id,account_id,operation_id))%[2]s`, key, engine, payload),
		}
	case 7:
		return []string{
			fmt.Sprintf(`CREATE TABLE IF NOT EXISTS ls_devices (
 scope_id %[1]s NOT NULL, device_id %[1]s NOT NULL, account_id %[1]s NOT NULL,
 device_name %[1]s NOT NULL, token_digest %[1]s NOT NULL, view_digest %[1]s NOT NULL,
 created_at BIGINT NOT NULL, last_used BIGINT NOT NULL, expires_at BIGINT NOT NULL,
 PRIMARY KEY (scope_id,device_id))%[2]s`, key, engine),
			"CREATE INDEX IF NOT EXISTS ls_device_account ON ls_devices(scope_id,account_id,expires_at)",
		}
	case 8:
		return legacySchema(key, engine)
	case 9:
		return []string{fmt.Sprintf(`CREATE TABLE IF NOT EXISTS ls_source_grants (
 account_id %[1]s PRIMARY KEY, selection_json TEXT NOT NULL, revision_id %[1]s NOT NULL)%[2]s`, key, engine)}
	case 10:
		payload := "TEXT"
		if s.dialect == "mariadb" {
			// A BLOB is one byte short of the 64 KiB configuration limit.
			payload = "MEDIUMBLOB"
		}
		return []string{fmt.Sprintf(`CREATE TABLE IF NOT EXISTS ls_scan_roots (
 library_id %[1]s PRIMARY KEY, config_json %[3]s NOT NULL, revision_id %[1]s NOT NULL)%[2]s`, key, engine, payload)}
	case 11:
		return []string{fmt.Sprintf(`CREATE TABLE IF NOT EXISTS ls_instances (
 scope_id %[1]s PRIMARY KEY, instance_id %[1]s NOT NULL)%[2]s`, key, engine)}
	case 12:
		payload := "TEXT"
		if s.dialect == "mariadb" {
			payload = "VARBINARY(4096)"
		}
		return []string{
			fmt.Sprintf(`CREATE TABLE IF NOT EXISTS ls_links (
 account_id %[1]s NOT NULL, item_id %[1]s NOT NULL, metadata_json %[3]s NOT NULL,
 PRIMARY KEY (account_id,item_id))%[2]s`, key, engine, payload),
			"CREATE INDEX IF NOT EXISTS ls_membership_item ON ls_memberships(account_id,item_id)",
		}
	case 13:
		// Every folder has at least one parent. Existing flat names keep their
		// exact bytes and become children of the virtual root (empty parent_id).
		seed := "INSERT INTO ls_collection_parents(account_id,folder_id,parent_id) SELECT DISTINCT account_id,folder_id,'' FROM ls_memberships"
		if s.dialect == "mariadb" {
			seed += " ON DUPLICATE KEY UPDATE parent_id=parent_id"
		}
		return []string{
			fmt.Sprintf(`CREATE TABLE IF NOT EXISTS ls_collection_parents (
 account_id %[1]s NOT NULL, folder_id %[1]s NOT NULL, parent_id %[1]s NOT NULL,
 PRIMARY KEY (account_id,folder_id,parent_id))%[2]s`, key, engine),
			seed,
		}
	case 14:
		return []string{fmt.Sprintf(`CREATE TABLE IF NOT EXISTS ls_disk_versions (
 library_id %[1]s NOT NULL,version_id %[1]s NOT NULL,item_id %[1]s NOT NULL,
 PRIMARY KEY(library_id,version_id))%[2]s`, key, engine)}
	case 15:
		// Retain original keys in place. Old labels were the folder IDs.
		seed := "INSERT INTO ls_collection_labels(account_id,folder_id,label) SELECT DISTINCT account_id,folder_id,folder_id FROM ls_collection_parents"
		if s.dialect == "mariadb" {
			seed += " ON DUPLICATE KEY UPDATE label=VALUES(label)"
		}
		return []string{fmt.Sprintf("CREATE TABLE IF NOT EXISTS ls_collection_labels (account_id %[1]s NOT NULL,folder_id %[1]s NOT NULL,label %[1]s NOT NULL,PRIMARY KEY(account_id,folder_id))%[2]s", key, engine), seed}
	case 16:
		// Only pre-existing libraries need a one-time legacy video ID check.
		seed := fmt.Sprintf("INSERT INTO ls_scan_upgrade(library_id,cutoff_ns) SELECT library_id,%d FROM ls_scan_roots WHERE NOT EXISTS (SELECT 1 FROM ls_scan_upgrade u WHERE u.library_id=ls_scan_roots.library_id)", time.Now().UnixNano())
		payload := "TEXT"
		if s.dialect == "mariadb" {
			payload = "MEDIUMBLOB"
		}
		return []string{
			fmt.Sprintf("CREATE TABLE IF NOT EXISTS ls_scan_upgrade (library_id %[1]s PRIMARY KEY,cutoff_ns BIGINT NOT NULL)%[2]s", key, engine), seed,
			fmt.Sprintf("CREATE TABLE IF NOT EXISTS ls_file_index (root_id %[1]s NOT NULL,slot_id %[1]s NOT NULL,record_json %[3]s NOT NULL,PRIMARY KEY(root_id,slot_id))%[2]s", key, engine, payload),
		}
	case 17:
		payload := "TEXT"
		if s.dialect == "mariadb" {
			payload = "MEDIUMBLOB"
		}
		return []string{fmt.Sprintf("CREATE TABLE IF NOT EXISTS ls_families (library_id %[1]s PRIMARY KEY, payload %[3]s NOT NULL, revision_id %[1]s NOT NULL)%[2]s", key, engine, payload)}
	case 18:
		return []string{fmt.Sprintf("CREATE TABLE IF NOT EXISTS ls_subtitles (account_id %[1]s NOT NULL, item_id %[1]s NOT NULL, choice %[1]s NOT NULL, PRIMARY KEY(account_id,item_id))%[2]s", key, engine)}
	case 19:
		payload := "TEXT"
		if s.dialect == "mariadb" {
			payload = "MEDIUMBLOB"
		}
		return []string{fmt.Sprintf("CREATE TABLE IF NOT EXISTS ls_web_themes (account_id %[1]s PRIMARY KEY, payload %[3]s NOT NULL, revision_id %[1]s NOT NULL)%[2]s", key, engine, payload)}
	default:
		panic("missing schema migration")
	}
}
