package store

import (
	"database/sql"
	"encoding/json"
	"errors"
	"fmt"
	"strings"

	"legado-nsgo/internal/model"
)

// SaveSource upserts a book source, keeping the raw JSON for lossless export.
func (s *Store) SaveSource(src model.BookSource) error {
	raw := src.RawJSON
	if raw == "" {
		cp := src
		cp.RawJSON = ""
		if b, err := json.Marshal(cp); err == nil {
			raw = string(b)
		}
	}
	enabled, explore := 0, 0
	if src.Enabled {
		enabled = 1
	}
	if src.EnabledExplore {
		explore = 1
	}
	_, err := s.db.Exec(`INSERT INTO book_sources(book_source_url, book_source_name, book_source_group,
		book_source_type, enabled, enabled_explore, custom_order, respond_time, weight,
		last_update_time, raw_json) VALUES(?,?,?,?,?,?,?,?,?,?,?)
		ON CONFLICT(book_source_url) DO UPDATE SET
			book_source_name=excluded.book_source_name, book_source_group=excluded.book_source_group,
			book_source_type=excluded.book_source_type, enabled=excluded.enabled,
			enabled_explore=excluded.enabled_explore, custom_order=excluded.custom_order,
			respond_time=excluded.respond_time, weight=excluded.weight,
			last_update_time=excluded.last_update_time, raw_json=excluded.raw_json`,
		src.BookSourceUrl, src.BookSourceName, src.BookSourceGroup, src.BookSourceType,
		enabled, explore, src.CustomOrder, src.RespondTime, src.Weight, src.LastUpdateTime, raw)
	return err
}

func decodeSource(raw string) (model.BookSource, error) {
	var src model.BookSource
	if err := json.Unmarshal([]byte(raw), &src); err != nil {
		return src, err
	}
	src.RawJSON = raw
	return src, nil
}

// Sources lists every book source ordered like legado-E.
func (s *Store) Sources() ([]model.BookSource, error) {
	rows, err := s.db.Query(`SELECT raw_json, enabled, enabled_explore, usable, respond_time
		FROM book_sources
		ORDER BY book_source_group ASC, custom_order ASC, weight DESC, book_source_name ASC`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []model.BookSource
	for rows.Next() {
		var raw string
		var enabled, explore, usable int
		var respondTime int64
		if err := rows.Scan(&raw, &enabled, &explore, &usable, &respondTime); err != nil {
			return nil, err
		}
		src, err := decodeSource(raw)
		if err != nil {
			continue
		}
		src.Enabled = enabled != 0
		src.EnabledExplore = explore != 0
		if src.RespondTime == 0 {
			src.RespondTime = respondTime
		}
		out = append(out, src)
	}
	return out, rows.Err()
}

// EnabledSources lists only enabled sources (search pool).
func (s *Store) EnabledSources() ([]model.BookSource, error) {
	all, err := s.Sources()
	if err != nil {
		return nil, err
	}
	out := make([]model.BookSource, 0, len(all))
	for _, src := range all {
		if src.Enabled {
			out = append(out, src)
		}
	}
	return out, nil
}

// Source loads one book source.
func (s *Store) Source(url string) (model.BookSource, error) {
	var raw string
	err := s.db.QueryRow(`SELECT raw_json FROM book_sources WHERE book_source_url=?`, url).Scan(&raw)
	if errors.Is(err, sql.ErrNoRows) {
		return model.BookSource{}, ErrNotFound
	}
	if err != nil {
		return model.BookSource{}, err
	}
	return decodeSource(raw)
}

// DeleteSource removes a book source.
func (s *Store) DeleteSource(url string) error {
	_, err := s.db.Exec(`DELETE FROM book_sources WHERE book_source_url=?`, url)
	return err
}

// SetSourceEnabled toggles a source's enabled flag.
func (s *Store) SetSourceEnabled(url string, enabled bool) error {
	v := 0
	if enabled {
		v = 1
	}
	_, err := s.db.Exec(`UPDATE book_sources SET enabled=? WHERE book_source_url=?`, v, url)
	return err
}

// SetSourceUsable records the outcome of a CheckSource probe.
func (s *Store) SetSourceUsable(url string, usable bool, respondTime int64) error {
	v := 0
	if usable {
		v = 1
	}
	_, err := s.db.Exec(`UPDATE book_sources SET usable=?, respond_time=? WHERE book_source_url=?`,
		v, respondTime, url)
	return err
}

// SourceUsable reports the last probe outcome (true when never probed).
func (s *Store) SourceUsable(url string) bool {
	var v int
	if err := s.db.QueryRow(`SELECT usable FROM book_sources WHERE book_source_url=?`, url).Scan(&v); err != nil {
		return true
	}
	return v != 0
}

// SourceGroup is a group with its source count.
type SourceGroup struct {
	Name  string
	Count int
}

// SourceGroups aggregates sources by group, keeping legado-E's ordering.
func (s *Store) SourceGroups() ([]SourceGroup, error) {
	rows, err := s.db.Query(`SELECT book_source_group, COUNT(*) FROM book_sources
		GROUP BY book_source_group ORDER BY book_source_group ASC`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []SourceGroup
	for rows.Next() {
		var g SourceGroup
		if err := rows.Scan(&g.Name, &g.Count); err != nil {
			return nil, err
		}
		out = append(out, g)
	}
	return out, rows.Err()
}

// ImportSources upserts a batch and returns how many were written.
func (s *Store) ImportSources(list []model.BookSource) (int, error) {
	n := 0
	for _, src := range list {
		if src.BookSourceUrl == "" {
			continue
		}
		if err := s.SaveSource(src); err != nil {
			return n, err
		}
		n++
	}
	return n, nil
}

// ParseSources decodes a Legado source payload: a bare array, a single object,
// or an object wrapping the array under "sources"/"data".
func ParseSources(raw string) ([]model.BookSource, error) {
	body := strings.TrimSpace(raw)
	if body == "" {
		return nil, fmt.Errorf("书源内容为空")
	}
	if strings.HasPrefix(body, "[") {
		var list []model.BookSource
		if err := json.Unmarshal([]byte(body), &list); err != nil {
			return nil, err
		}
		return list, nil
	}
	if strings.HasPrefix(body, "{") {
		var one model.BookSource
		if err := json.Unmarshal([]byte(body), &one); err == nil && one.BookSourceUrl != "" {
			return []model.BookSource{one}, nil
		}
		var wrapper struct {
			Sources []model.BookSource `json:"sources"`
			Data    []model.BookSource `json:"data"`
		}
		if err := json.Unmarshal([]byte(body), &wrapper); err != nil {
			return nil, fmt.Errorf("无法识别的书源格式: %w", err)
		}
		if len(wrapper.Sources) > 0 {
			return wrapper.Sources, nil
		}
		return wrapper.Data, nil
	}
	return nil, fmt.Errorf("无法识别的书源格式")
}

// ExportSources returns every source with its original JSON payload.
func (s *Store) ExportSources() ([]json.RawMessage, error) {
	srcs, err := s.Sources()
	if err != nil {
		return nil, err
	}
	out := make([]json.RawMessage, 0, len(srcs))
	for _, src := range srcs {
		raw := src.RawJSON
		if raw == "" {
			if b, err := json.Marshal(src); err == nil {
				raw = string(b)
			}
		}
		if raw != "" {
			out = append(out, json.RawMessage(raw))
		}
	}
	return out, nil
}
