package store

import (
	"database/sql"
	"encoding/json"
	"errors"

	"legado-nsgo/internal/model"
)

// SaveRssSource upserts a subscription source.
func (s *Store) SaveRssSource(src model.RssSource) error {
	raw := src.RawJSON
	if raw == "" {
		cp := src
		cp.RawJSON = ""
		if b, err := json.Marshal(cp); err == nil {
			raw = string(b)
		}
	}
	enabled := 0
	if src.Enabled {
		enabled = 1
	}
	_, err := s.db.Exec(`INSERT INTO rss_sources(source_url, source_name, source_group, enabled,
		sort_url, last_update_time, raw_json) VALUES(?,?,?,?,?,?,?)
		ON CONFLICT(source_url) DO UPDATE SET source_name=excluded.source_name,
		source_group=excluded.source_group, enabled=excluded.enabled, sort_url=excluded.sort_url,
		last_update_time=excluded.last_update_time, raw_json=excluded.raw_json`,
		src.SourceUrl, src.SourceName, src.SourceGroup, enabled, src.SortUrl, src.LastUpdateTime, raw)
	return err
}

// RssSources lists subscription sources.
func (s *Store) RssSources() ([]model.RssSource, error) {
	rows, err := s.db.Query(`SELECT raw_json, enabled, last_update_time FROM rss_sources
		ORDER BY source_group ASC, custom_order ASC, source_name ASC`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []model.RssSource
	for rows.Next() {
		var raw string
		var enabled int
		var lastUpdate int64
		if err := rows.Scan(&raw, &enabled, &lastUpdate); err != nil {
			return nil, err
		}
		var src model.RssSource
		if err := json.Unmarshal([]byte(raw), &src); err != nil {
			continue
		}
		src.RawJSON = raw
		src.Enabled = enabled != 0
		if lastUpdate != 0 {
			src.LastUpdateTime = lastUpdate
		}
		out = append(out, src)
	}
	return out, rows.Err()
}

// RssSource loads one subscription source.
func (s *Store) RssSource(url string) (model.RssSource, error) {
	var raw string
	err := s.db.QueryRow(`SELECT raw_json FROM rss_sources WHERE source_url=?`, url).Scan(&raw)
	if errors.Is(err, sql.ErrNoRows) {
		return model.RssSource{}, ErrNotFound
	}
	if err != nil {
		return model.RssSource{}, err
	}
	var src model.RssSource
	if err := json.Unmarshal([]byte(raw), &src); err != nil {
		return src, err
	}
	src.RawJSON = raw
	return src, nil
}

// DeleteRssSource removes a source and its articles.
func (s *Store) DeleteRssSource(url string) error {
	tx, err := s.db.Begin()
	if err != nil {
		return err
	}
	defer func() { _ = tx.Rollback() }()
	if _, err := tx.Exec(`DELETE FROM rss_articles WHERE origin=?`, url); err != nil {
		return err
	}
	if _, err := tx.Exec(`DELETE FROM rss_sources WHERE source_url=?`, url); err != nil {
		return err
	}
	return tx.Commit()
}

// SaveArticles upserts a batch of articles; existing read flags are kept.
func (s *Store) SaveArticles(articles []model.RssArticle) (int, error) {
	tx, err := s.db.Begin()
	if err != nil {
		return 0, err
	}
	defer func() { _ = tx.Rollback() }()
	stmt, err := tx.Prepare(`INSERT INTO rss_articles(origin, link, sort, title, pub_date,
		description, content, image, author, category, read, star, variable)
		VALUES(?,?,?,?,?,?,?,?,?,?,?,?,?)
		ON CONFLICT(origin, link) DO UPDATE SET
			title=excluded.title, pub_date=excluded.pub_date, description=excluded.description,
			content=CASE WHEN excluded.content='' THEN rss_articles.content ELSE excluded.content END,
			image=excluded.image, author=excluded.author, category=excluded.category,
			variable=CASE WHEN excluded.variable='' THEN rss_articles.variable ELSE excluded.variable END`)
	if err != nil {
		return 0, err
	}
	defer stmt.Close()
	n := 0
	for _, a := range articles {
		if a.Link == "" {
			continue
		}
		read, star := 0, 0
		if a.Read {
			read = 1
		}
		if a.Star {
			star = 1
		}
		if _, err := stmt.Exec(a.Origin, a.Link, a.Sort, a.Title, a.PubDate, a.Description,
			a.Content, a.Image, a.Author, a.Category, read, star, a.Variable); err != nil {
			return n, err
		}
		n++
	}
	return n, tx.Commit()
}

// Articles lists articles of a source, newest first.
func (s *Store) Articles(origin string, limit int) ([]model.RssArticle, error) {
	if limit <= 0 {
		limit = 200
	}
	rows, err := s.db.Query(`SELECT origin, sort, title, link, pub_date, description, content,
		image, author, category, read, star, variable FROM rss_articles
		WHERE origin=? ORDER BY pub_date DESC LIMIT ?`, origin, limit)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	return scanArticles(rows)
}

// AllArticles lists articles across sources, newest first.
func (s *Store) AllArticles(limit int) ([]model.RssArticle, error) {
	if limit <= 0 {
		limit = 200
	}
	rows, err := s.db.Query(`SELECT origin, sort, title, link, pub_date, description, content,
		image, author, category, read, star, variable FROM rss_articles
		ORDER BY pub_date DESC LIMIT ?`, limit)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	return scanArticles(rows)
}

func scanArticles(rows *sql.Rows) ([]model.RssArticle, error) {
	var out []model.RssArticle
	for rows.Next() {
		var a model.RssArticle
		var read, star int
		if err := rows.Scan(&a.Origin, &a.Sort, &a.Title, &a.Link, &a.PubDate, &a.Description,
			&a.Content, &a.Image, &a.Author, &a.Category, &read, &star, &a.Variable); err != nil {
			return nil, err
		}
		a.Read = read != 0
		a.Star = star != 0
		out = append(out, a)
	}
	return out, rows.Err()
}

// Article loads a single article.
func (s *Store) Article(origin, link string) (model.RssArticle, error) {
	row := s.db.QueryRow(`SELECT origin, sort, title, link, pub_date, description, content,
		image, author, category, read, star, variable FROM rss_articles WHERE origin=? AND link=?`,
		origin, link)
	var a model.RssArticle
	var read, star int
	err := row.Scan(&a.Origin, &a.Sort, &a.Title, &a.Link, &a.PubDate, &a.Description,
		&a.Content, &a.Image, &a.Author, &a.Category, &read, &star, &a.Variable)
	if errors.Is(err, sql.ErrNoRows) {
		return a, ErrNotFound
	}
	a.Read = read != 0
	a.Star = star != 0
	return a, err
}

// MarkArticleRead sets an article's read flag.
func (s *Store) MarkArticleRead(origin, link string, read bool) error {
	v := 0
	if read {
		v = 1
	}
	_, err := s.db.Exec(`UPDATE rss_articles SET read=? WHERE origin=? AND link=?`, v, origin, link)
	return err
}

// MarkAllArticlesRead marks every article of a source read.
func (s *Store) MarkAllArticlesRead(origin string) error {
	_, err := s.db.Exec(`UPDATE rss_articles SET read=1 WHERE origin=?`, origin)
	return err
}

// UnreadCount counts unread articles of a source.
func (s *Store) UnreadCount(origin string) int {
	var n int
	_ = s.db.QueryRow(`SELECT COUNT(*) FROM rss_articles WHERE origin=? AND read=0`, origin).Scan(&n)
	return n
}

// ArticleCount counts all articles of a source.
func (s *Store) ArticleCount(origin string) int {
	var n int
	_ = s.db.QueryRow(`SELECT COUNT(*) FROM rss_articles WHERE origin=?`, origin).Scan(&n)
	return n
}

// RecentArticleCount counts articles of a source published since ts.
func (s *Store) RecentArticleCount(origin string, since int64) int {
	var n int
	_ = s.db.QueryRow(`SELECT COUNT(*) FROM rss_articles WHERE origin=? AND pub_date>=?`, origin, since).Scan(&n)
	return n
}

// UpdateRssSourceTime stamps a source's refresh time.
func (s *Store) UpdateRssSourceTime(url string, ts int64) error {
	_, err := s.db.Exec(`UPDATE rss_sources SET last_update_time=? WHERE source_url=?`, ts, url)
	return err
}
