package storage

import (
	"context"
	"database/sql"
	"fmt"
)

// Initialize migrates a caller-owned SQLite connection pool.
// The caller must register a SQLite driver and open a private local database.
func Initialize(ctx context.Context, db *sql.DB) error {
	db.SetMaxOpenConns(1)
	tx, err := db.BeginTx(ctx, nil)
	if err != nil {
		return err
	}
	defer tx.Rollback()
	var version int
	if err := tx.QueryRowContext(ctx, "PRAGMA user_version").Scan(&version); err != nil {
		return err
	}
	switch version {
	case 0:
		if _, err := tx.ExecContext(ctx, `CREATE TABLE asset_manifests (
			id TEXT PRIMARY KEY NOT NULL,
			manifest TEXT NOT NULL CHECK(json_valid(manifest))
		)`); err != nil {
			return err
		}
		if _, err := tx.ExecContext(ctx, "PRAGMA user_version = 1"); err != nil {
			return err
		}
		fallthrough
	case 1:
		if _, err := tx.ExecContext(ctx, `CREATE TABLE brand_profiles (
			id TEXT PRIMARY KEY NOT NULL,
			profile TEXT NOT NULL CHECK(json_valid(profile))
		)`); err != nil {
			return err
		}
		if _, err := tx.ExecContext(ctx, "PRAGMA user_version = 2"); err != nil {
			return err
		}
		fallthrough
	case 2:
		if _, err := tx.ExecContext(ctx, `CREATE TABLE rights_reviews (
			sequence INTEGER PRIMARY KEY,
			id TEXT UNIQUE NOT NULL,
			asset_id TEXT NOT NULL,
			version_id TEXT NOT NULL,
			sha256 TEXT NOT NULL,
			use_case TEXT NOT NULL,
			destination TEXT NOT NULL,
			territory TEXT NOT NULL,
			review TEXT NOT NULL CHECK(json_valid(review))
		)`); err != nil {
			return err
		}
		if _, err := tx.ExecContext(ctx, "CREATE INDEX rights_scope ON rights_reviews (asset_id, version_id, sha256, use_case, destination, territory, sequence)"); err != nil {
			return err
		}
		if _, err := tx.ExecContext(ctx, "PRAGMA user_version = 3"); err != nil {
			return err
		}
		fallthrough
	case 3:
		if _, err := tx.ExecContext(ctx, `CREATE TABLE rights_evidence (
			id TEXT PRIMARY KEY NOT NULL,
			record TEXT NOT NULL CHECK(json_valid(record))
		)`); err != nil {
			return err
		}
		if _, err := tx.ExecContext(ctx, "PRAGMA user_version = 4"); err != nil {
			return err
		}
		fallthrough
	case 4:
		if _, err := tx.ExecContext(ctx, `CREATE TABLE prompt_revisions (
			id TEXT NOT NULL,
			revision INTEGER NOT NULL,
			record TEXT NOT NULL CHECK(json_valid(record)),
			PRIMARY KEY (id, revision)
		)`); err != nil {
			return err
		}
		if _, err := tx.ExecContext(ctx, "PRAGMA user_version = 5"); err != nil {
			return err
		}
		fallthrough
	case 5:
		if _, err := tx.ExecContext(ctx, `CREATE TABLE listing_revisions (
			id TEXT NOT NULL,
			revision INTEGER NOT NULL,
			record TEXT NOT NULL CHECK(json_valid(record)),
			PRIMARY KEY (id, revision)
		)`); err != nil {
			return err
		}
		if _, err := tx.ExecContext(ctx, "PRAGMA user_version = 6"); err != nil {
			return err
		}
		fallthrough
	case 6:
		if _, err := tx.ExecContext(ctx, `CREATE TABLE channel_profiles (
			id TEXT NOT NULL,
			revision INTEGER NOT NULL,
			record TEXT NOT NULL CHECK(json_valid(record)),
			PRIMARY KEY (id, revision)
		)`); err != nil {
			return err
		}
		if _, err := tx.ExecContext(ctx, "PRAGMA user_version = 7"); err != nil {
			return err
		}
		fallthrough
	case 7:
		if _, err := tx.ExecContext(ctx, `CREATE TABLE listing_reviews (
			sequence INTEGER PRIMARY KEY,
			id TEXT UNIQUE NOT NULL,
			listing_id TEXT NOT NULL,
			review TEXT NOT NULL CHECK(json_valid(review))
		)`); err != nil {
			return err
		}
		if _, err := tx.ExecContext(ctx, "CREATE INDEX listing_review_scope ON listing_reviews (listing_id, sequence)"); err != nil {
			return err
		}
		if _, err := tx.ExecContext(ctx, "PRAGMA user_version = 8"); err != nil {
			return err
		}
	case 8:
	default:
		return fmt.Errorf("unsupported database schema version %d", version)
	}
	return tx.Commit()
}
