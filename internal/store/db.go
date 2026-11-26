// Package store is the pure-Go SQLite persistence layer for legado-nsgo.
package store

import (
	"database/sql"
	"errors"
	"fmt"
	"strings"
	"time"

	_ "modernc.org/sqlite"
)

// Store wraps the SQLite connection.
type Store struct {
	db *sql.DB
}

// Open opens (and migrates) the database at dsn. Use ":memory:" for tests.
func Open(dsn string) (*Store, error) {
	db, err := sql.Open("sqlite", dsn)
	if err != nil {
		return nil, fmt.Errorf("open sqlite %q: %w", dsn, err)
	}
	if dsn != ":memory:" && !strings.Contains(dsn, "mode=memory") {
		if _, err := db.Exec(`PRAGMA journal_mode=WAL;`); err != nil {
			_ = db.Close()
			return nil, fmt.Errorf("enable WAL: %w", err)
		}
	}
	if _, err := db.Exec(`PRAGMA busy_timeout=5000;`); err != nil {
		_ = db.Close()
		return nil, fmt.Errorf("set busy_timeout: %w", err)
	}
	if _, err := db.Exec(`PRAGMA foreign_keys=ON;`); err != nil {
		_ = db.Close()
		return nil, fmt.Errorf("enable foreign keys: %w", err)
	}
	db.SetMaxOpenConns(1)
	s := &Store{db: db}
	if err := s.migrate(); err != nil {
		_ = db.Close()
		return nil, err
	}
	return s, nil
}

// Close closes the database.
func (s *Store) Close() error {
	if s == nil || s.db == nil {
		return nil
	}
	return s.db.Close()
}

// DB exposes the raw handle for advanced callers (tests, backup).
func (s *Store) DB() *sql.DB { return s.db }

const schemaVersion = 1

func (s *Store) migrate() error {
	stmts := []string{
		`CREATE TABLE IF NOT EXISTS schema_meta (
			key TEXT PRIMARY KEY,
			value TEXT NOT NULL
		)`,
		`CREATE TABLE IF NOT EXISTS books (
			book_url TEXT PRIMARY KEY,
			toc_url TEXT NOT NULL DEFAULT '',
			origin TEXT NOT NULL DEFAULT '',
			origin_name TEXT NOT NULL DEFAULT '',
			name TEXT NOT NULL DEFAULT '',
			author TEXT NOT NULL DEFAULT '',
			kind TEXT NOT NULL DEFAULT '',
			custom_tag TEXT NOT NULL DEFAULT '',
			cover_url TEXT NOT NULL DEFAULT '',
			intro TEXT NOT NULL DEFAULT '',
			charset TEXT NOT NULL DEFAULT '',
			latest_chapter_title TEXT NOT NULL DEFAULT '',
			latest_chapter_time INTEGER NOT NULL DEFAULT 0,
			last_check_time INTEGER NOT NULL DEFAULT 0,
			total_chapter_num INTEGER NOT NULL DEFAULT 0,
			type INTEGER NOT NULL DEFAULT 0,
			group_id INTEGER NOT NULL DEFAULT 0,
			dur_chapter_title TEXT NOT NULL DEFAULT '',
			dur_chapter_index INTEGER NOT NULL DEFAULT 0,
			dur_chapter_pos INTEGER NOT NULL DEFAULT 0,
			dur_chapter_time INTEGER NOT NULL DEFAULT 0,
			order_idx INTEGER NOT NULL DEFAULT 0,
			origin_order INTEGER NOT NULL DEFAULT 0,
			can_update INTEGER NOT NULL DEFAULT 1,
			variable TEXT NOT NULL DEFAULT '',
			read_config TEXT NOT NULL DEFAULT '',
			word_count TEXT NOT NULL DEFAULT '',
			latest_chapter_count INTEGER NOT NULL DEFAULT 0,
			sync_time INTEGER NOT NULL DEFAULT 0
		)`,
		`CREATE TABLE IF NOT EXISTS book_chapters (
			book_url TEXT NOT NULL,
			chapter_index INTEGER NOT NULL,
			url TEXT NOT NULL DEFAULT '',
			title TEXT NOT NULL DEFAULT '',
			start_offset INTEGER NOT NULL DEFAULT -1,
			end_offset INTEGER NOT NULL DEFAULT -1,
			resource_url TEXT NOT NULL DEFAULT '',
			tag TEXT NOT NULL DEFAULT '',
			is_volume INTEGER NOT NULL DEFAULT 0,
			base_url TEXT NOT NULL DEFAULT '',
			start_fragment TEXT NOT NULL DEFAULT '',
			end_fragment TEXT NOT NULL DEFAULT '',
			variable TEXT NOT NULL DEFAULT '',
			PRIMARY KEY (book_url, chapter_index)
		)`,
		`CREATE TABLE IF NOT EXISTS book_groups (
			group_id INTEGER PRIMARY KEY,
			group_name TEXT NOT NULL DEFAULT '',
			order_idx INTEGER NOT NULL DEFAULT 0,
			show INTEGER NOT NULL DEFAULT 1
		)`,
		`CREATE TABLE IF NOT EXISTS bookmarks (
			id INTEGER PRIMARY KEY AUTOINCREMENT,
			book_url TEXT NOT NULL DEFAULT '',
			book_name TEXT NOT NULL DEFAULT '',
			book_author TEXT NOT NULL DEFAULT '',
			chapter_index INTEGER NOT NULL DEFAULT 0,
			chapter_name TEXT NOT NULL DEFAULT '',
			book_text TEXT NOT NULL DEFAULT '',
			content TEXT NOT NULL DEFAULT '',
			created_at INTEGER NOT NULL DEFAULT 0
		)`,
		`CREATE INDEX IF NOT EXISTS idx_bookmarks_book ON bookmarks(book_url, chapter_index)`,
		`CREATE TABLE IF NOT EXISTS read_records (
			date TEXT NOT NULL,
			book_name TEXT NOT NULL DEFAULT '',
			read_seconds INTEGER NOT NULL DEFAULT 0,
			PRIMARY KEY (date, book_name)
		)`,
		`CREATE TABLE IF NOT EXISTS book_sources (
			book_source_url TEXT PRIMARY KEY,
			book_source_name TEXT NOT NULL DEFAULT '',
			book_source_group TEXT NOT NULL DEFAULT '',
			book_source_type INTEGER NOT NULL DEFAULT 0,
			enabled INTEGER NOT NULL DEFAULT 1,
			enabled_explore INTEGER NOT NULL DEFAULT 1,
			custom_order INTEGER NOT NULL DEFAULT 0,
			respond_time INTEGER NOT NULL DEFAULT 0,
			weight INTEGER NOT NULL DEFAULT 0,
			last_update_time INTEGER NOT NULL DEFAULT 0,
			usable INTEGER NOT NULL DEFAULT 1,
			raw_json TEXT NOT NULL DEFAULT ''
		)`,
		`CREATE TABLE IF NOT EXISTS rss_sources (
			source_url TEXT PRIMARY KEY,
			source_name TEXT NOT NULL DEFAULT '',
			source_group TEXT NOT NULL DEFAULT '',
			enabled INTEGER NOT NULL DEFAULT 1,
			custom_order INTEGER NOT NULL DEFAULT 0,
			sort_url TEXT NOT NULL DEFAULT '',
			last_update_time INTEGER NOT NULL DEFAULT 0,
			raw_json TEXT NOT NULL DEFAULT ''
		)`,
		`CREATE TABLE IF NOT EXISTS rss_articles (
			origin TEXT NOT NULL,
			link TEXT NOT NULL,
			sort TEXT NOT NULL DEFAULT '',
			title TEXT NOT NULL DEFAULT '',
			pub_date INTEGER NOT NULL DEFAULT 0,
			description TEXT NOT NULL DEFAULT '',
			content TEXT NOT NULL DEFAULT '',
			image TEXT NOT NULL DEFAULT '',
			author TEXT NOT NULL DEFAULT '',
			category TEXT NOT NULL DEFAULT '',
			read INTEGER NOT NULL DEFAULT 0,
			star INTEGER NOT NULL DEFAULT 0,
			variable TEXT NOT NULL DEFAULT '',
			PRIMARY KEY (origin, link)
		)`,
		`CREATE INDEX IF NOT EXISTS idx_rss_articles_origin ON rss_articles(origin, pub_date DESC)`,
		`CREATE TABLE IF NOT EXISTS replace_rules (
			id INTEGER PRIMARY KEY AUTOINCREMENT,
			name TEXT NOT NULL DEFAULT '',
			rule_group TEXT NOT NULL DEFAULT '',
			pattern TEXT NOT NULL DEFAULT '',
			replacement TEXT NOT NULL DEFAULT '',
			scope INTEGER NOT NULL DEFAULT 0,
			is_regex INTEGER NOT NULL DEFAULT 1,
			is_enabled INTEGER NOT NULL DEFAULT 1,
			order_idx INTEGER NOT NULL DEFAULT 0
		)`,
		`CREATE TABLE IF NOT EXISTS txt_toc_rules (
			id INTEGER PRIMARY KEY AUTOINCREMENT,
			name TEXT NOT NULL DEFAULT '',
			rule TEXT NOT NULL DEFAULT '',
			example TEXT NOT NULL DEFAULT '',
			enabled INTEGER NOT NULL DEFAULT 1,
			serial INTEGER NOT NULL DEFAULT 0
		)`,
		`CREATE TABLE IF NOT EXISTS http_tts (
			id INTEGER PRIMARY KEY AUTOINCREMENT,
			name TEXT NOT NULL DEFAULT '',
			url TEXT NOT NULL DEFAULT '',
			content_type TEXT NOT NULL DEFAULT '',
			concurrent_rate TEXT NOT NULL DEFAULT '',
			login_url TEXT NOT NULL DEFAULT '',
			header TEXT NOT NULL DEFAULT '',
			charset TEXT NOT NULL DEFAULT ''
		)`,
		`CREATE TABLE IF NOT EXISTS cookies (
			url TEXT PRIMARY KEY,
			cookie TEXT NOT NULL DEFAULT '',
			updated_at INTEGER NOT NULL DEFAULT 0
		)`,
		`CREATE TABLE IF NOT EXISTS settings (
			key TEXT PRIMARY KEY,
			value TEXT NOT NULL DEFAULT ''
		)`,
		`CREATE TABLE IF NOT EXISTS chapter_cache (
			book_url TEXT NOT NULL,
			chapter_index INTEGER NOT NULL,
			content TEXT NOT NULL DEFAULT '',
			updated_at INTEGER NOT NULL DEFAULT 0,
			PRIMARY KEY (book_url, chapter_index)
		)`,
	}
	tx, err := s.db.Begin()
	if err != nil {
		return err
	}
	defer func() { _ = tx.Rollback() }()
	for _, stmt := range stmts {
		if _, err := tx.Exec(stmt); err != nil {
			return fmt.Errorf("migrate: %w (statement: %.60s)", err, stmt)
		}
	}
	// Columns added after the first release: ALTER on databases that predate them.
	for _, add := range []string{
		`ALTER TABLE rss_sources ADD COLUMN custom_order INTEGER NOT NULL DEFAULT 0`,
	} {
		if _, err := tx.Exec(add); err != nil && !strings.Contains(err.Error(), "duplicate column") {
			return fmt.Errorf("migrate: %w", err)
		}
	}
	if _, err := tx.Exec(`INSERT INTO schema_meta(key, value) VALUES('version', ?)
		ON CONFLICT(key) DO UPDATE SET value=excluded.value`, fmt.Sprint(schemaVersion)); err != nil {
		return fmt.Errorf("migrate version: %w", err)
	}
	return tx.Commit()
}

// DefaultGroups seeds the "全部"/"本地" groups exactly like legado-E.
func (s *Store) DefaultGroups() error {
	var n int
	if err := s.db.QueryRow(`SELECT COUNT(*) FROM book_groups`).Scan(&n); err != nil {
		return err
	}
	if n > 0 {
		return nil
	}
	_, err := s.db.Exec(`INSERT INTO book_groups(group_id, group_name, order_idx, show) VALUES
		(-1, '全部', 0, 1), (0, '本地', 1, 1)`)
	return err
}

// Value reads a settings row.
func (s *Store) Value(key, def string) string {
	var v string
	err := s.db.QueryRow(`SELECT value FROM settings WHERE key=?`, key).Scan(&v)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return def
		}
		return def
	}
	return v
}

// SetValue writes a settings row.
func (s *Store) SetValue(key, value string) error {
	_, err := s.db.Exec(`INSERT INTO settings(key, value) VALUES(?, ?)
		ON CONFLICT(key) DO UPDATE SET value=excluded.value`, key, value)
	return err
}

// SaveCookie persists a cookie string for a source URL.
func (s *Store) SaveCookie(url, cookie string) error {
	_, err := s.db.Exec(`INSERT INTO cookies(url, cookie, updated_at) VALUES(?,?,?)
		ON CONFLICT(url) DO UPDATE SET cookie=excluded.cookie, updated_at=excluded.updated_at`,
		url, cookie, time.Now().UnixMilli())
	return err
}

// LoadCookie reads a cookie string for a source URL.
func (s *Store) LoadCookie(url string) string {
	var c string
	_ = s.db.QueryRow(`SELECT cookie FROM cookies WHERE url=?`, url).Scan(&c)
	return c
}
