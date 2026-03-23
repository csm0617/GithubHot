package repository

import (
	"context"
	"database/sql"
	"fmt"
	"os"
	"path/filepath"

	_ "modernc.org/sqlite"
)

func Open(dbPath string) (*sql.DB, error) {
	dir := filepath.Dir(dbPath)
	if err := os.MkdirAll(dir, 0755); err != nil {
		return nil, fmt.Errorf("create db directory: %w", err)
	}

	db, err := sql.Open("sqlite", dbPath)
	if err != nil {
		return nil, fmt.Errorf("open sqlite: %w", err)
	}

	if _, err := db.Exec("PRAGMA journal_mode=WAL"); err != nil {
		return nil, fmt.Errorf("set WAL mode: %w", err)
	}
	if _, err := db.Exec("PRAGMA foreign_keys=ON"); err != nil {
		return nil, fmt.Errorf("enable foreign keys: %w", err)
	}

	return db, nil
}

func Migrate(ctx context.Context, db *sql.DB) error {
	rebuild, err := shouldRebuildReposTable(ctx, db)
	if err != nil {
		return err
	}

	if rebuild {
		dropQueries := []string{
			`DROP TABLE IF EXISTS bookmarks`,
			`DROP TABLE IF EXISTS repos`,
		}

		for _, q := range dropQueries {
			if _, err := db.ExecContext(ctx, q); err != nil {
				return fmt.Errorf("drop legacy schema: %w", err)
			}
		}
	}

	queries := []string{
		`CREATE TABLE IF NOT EXISTS repos (
			id TEXT NOT NULL,
			name TEXT NOT NULL,
			owner TEXT NOT NULL,
			description TEXT,
			stars INTEGER DEFAULT 0,
			forks INTEGER DEFAULT 0,
			language TEXT,
			url TEXT NOT NULL,
			period TEXT NOT NULL,
			star_velocity INTEGER DEFAULT 0,
			scraped_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
			PRIMARY KEY (id, period)
		)`,
		`CREATE TABLE IF NOT EXISTS bookmarks (
			id INTEGER PRIMARY KEY AUTOINCREMENT,
			repo_id TEXT NOT NULL,
			created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP
		)`,
		`CREATE INDEX IF NOT EXISTS idx_repos_period_language ON repos(period, language)`,
		`CREATE INDEX IF NOT EXISTS idx_repos_period_scraped ON repos(period, scraped_at DESC)`,
		`CREATE INDEX IF NOT EXISTS idx_repos_id_scraped ON repos(id, scraped_at DESC)`,
	}

	for _, q := range queries {
		if _, err := db.ExecContext(ctx, q); err != nil {
			return fmt.Errorf("migration: %w", err)
		}
	}

	return nil
}

func shouldRebuildReposTable(ctx context.Context, db *sql.DB) (bool, error) {
	rows, err := db.QueryContext(ctx, `PRAGMA table_info(repos)`)
	if err != nil {
		return false, fmt.Errorf("inspect schema: %w", err)
	}
	defer rows.Close()

	hasRows := false
	hasPeriod := false

	for rows.Next() {
		hasRows = true

		var (
			cid        int
			name       string
			dataType   string
			notNull    int
			defaultV   sql.NullString
			primaryKey int
		)

		if err := rows.Scan(&cid, &name, &dataType, &notNull, &defaultV, &primaryKey); err != nil {
			return false, fmt.Errorf("scan schema: %w", err)
		}

		if name == "period" {
			hasPeriod = true
		}
	}

	if err := rows.Err(); err != nil {
		return false, fmt.Errorf("iterate schema: %w", err)
	}

	if !hasRows {
		return false, nil
	}

	return !hasPeriod, nil
}
