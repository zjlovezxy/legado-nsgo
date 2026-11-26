package store

import (
	"database/sql"
	"encoding/json"
	"errors"
	"time"

	"legado-nsgo/internal/model"
)

// ErrNotFound is returned when a row is absent.
var ErrNotFound = errors.New("not found")

const bookCols = `book_url, toc_url, origin, origin_name, name, author, kind, custom_tag,
	cover_url, intro, charset, latest_chapter_title, latest_chapter_time, last_check_time,
	total_chapter_num, type, group_id, dur_chapter_title, dur_chapter_index, dur_chapter_pos,
	dur_chapter_time, order_idx, origin_order, can_update, variable, read_config, word_count,
	latest_chapter_count, sync_time`

func scanBook(sc interface{ Scan(...any) error }) (model.Book, error) {
	var b model.Book
	var canUpdate int
	var readConfig string
	err := sc.Scan(&b.BookUrl, &b.TocUrl, &b.Origin, &b.OriginName, &b.Name, &b.Author, &b.Kind,
		&b.CustomTag, &b.CoverUrl, &b.Intro, &b.Charset, &b.LatestChapterTitle,
		&b.LatestChapterTime, &b.LastCheckTime, &b.TotalChapterNum, &b.Type, &b.Group,
		&b.DurChapterTitle, &b.DurChapterIndex, &b.DurChapterPos, &b.DurChapterTime,
		&b.Order, &b.OriginOrder, &canUpdate, &b.Variable, &readConfig, &b.WordCount,
		&b.LatestChapterCount, &b.SyncTime)
	if err != nil {
		return b, err
	}
	b.CanUpdate = canUpdate != 0
	if readConfig != "" {
		var rc model.ReadConfig
		if json.Unmarshal([]byte(readConfig), &rc) == nil {
			b.ReadConfig = &rc
		}
	}
	return b, nil
}

// SaveBook inserts or replaces a bookshelf entry.
func (s *Store) SaveBook(b model.Book) error {
	readConfig := ""
	if b.ReadConfig != nil {
		if raw, err := json.Marshal(b.ReadConfig); err == nil {
			readConfig = string(raw)
		}
	}
	canUpdate := 0
	if b.CanUpdate {
		canUpdate = 1
	}
	_, err := s.db.Exec(`INSERT INTO books(`+bookCols+`) VALUES
		(?,?,?,?,?,?,?,?,?,?,?,?,?,?,?,?,?,?,?,?,?,?,?,?,?,?,?,?,?)
		ON CONFLICT(book_url) DO UPDATE SET
			toc_url=excluded.toc_url, origin=excluded.origin, origin_name=excluded.origin_name,
			name=excluded.name, author=excluded.author, kind=excluded.kind, custom_tag=excluded.custom_tag,
			cover_url=excluded.cover_url, intro=excluded.intro, charset=excluded.charset,
			latest_chapter_title=excluded.latest_chapter_title, latest_chapter_time=excluded.latest_chapter_time,
			last_check_time=excluded.last_check_time, total_chapter_num=excluded.total_chapter_num,
			type=excluded.type, group_id=excluded.group_id, dur_chapter_title=excluded.dur_chapter_title,
			dur_chapter_index=excluded.dur_chapter_index, dur_chapter_pos=excluded.dur_chapter_pos,
			dur_chapter_time=excluded.dur_chapter_time, order_idx=excluded.order_idx,
			origin_order=excluded.origin_order, can_update=excluded.can_update, variable=excluded.variable,
			read_config=excluded.read_config, word_count=excluded.word_count,
			latest_chapter_count=excluded.latest_chapter_count, sync_time=excluded.sync_time`,
		b.BookUrl, b.TocUrl, b.Origin, b.OriginName, b.Name, b.Author, b.Kind, b.CustomTag,
		b.CoverUrl, b.Intro, b.Charset, b.LatestChapterTitle, b.LatestChapterTime, b.LastCheckTime,
		b.TotalChapterNum, b.Type, b.Group, b.DurChapterTitle, b.DurChapterIndex, b.DurChapterPos,
		b.DurChapterTime, b.Order, b.OriginOrder, canUpdate, b.Variable, readConfig, b.WordCount,
		b.LatestChapterCount, b.SyncTime)
	return err
}

// Book loads one book.
func (s *Store) Book(bookUrl string) (model.Book, error) {
	row := s.db.QueryRow(`SELECT `+bookCols+` FROM books WHERE book_url=?`, bookUrl)
	b, err := scanBook(row)
	if errors.Is(err, sql.ErrNoRows) {
		return b, ErrNotFound
	}
	return b, err
}

// Books lists the shelf, honouring group (-1 = all) and ordering.
func (s *Store) Books(groupId int64) ([]model.Book, error) {
	q := `SELECT ` + bookCols + ` FROM books`
	args := []any{}
	if groupId != -1 {
		q += ` WHERE group_id=?`
		args = append(args, groupId)
	}
	q += ` ORDER BY order_idx ASC, dur_chapter_time DESC`
	rows, err := s.db.Query(q, args...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []model.Book
	for rows.Next() {
		b, err := scanBook(rows)
		if err != nil {
			return nil, err
		}
		out = append(out, b)
	}
	return out, rows.Err()
}

// DeleteBook removes a book, its chapters and its cache.
func (s *Store) DeleteBook(bookUrl string) error {
	tx, err := s.db.Begin()
	if err != nil {
		return err
	}
	defer func() { _ = tx.Rollback() }()
	for _, q := range []string{
		`DELETE FROM book_chapters WHERE book_url=?`,
		`DELETE FROM chapter_cache WHERE book_url=?`,
		`DELETE FROM bookmarks WHERE book_url=?`,
		`DELETE FROM books WHERE book_url=?`,
	} {
		if _, err := tx.Exec(q, bookUrl); err != nil {
			return err
		}
	}
	return tx.Commit()
}

// SaveProgress persists reading progress for a book.
func (s *Store) SaveProgress(bookUrl string, chapterIndex, pos int, title string) error {
	_, err := s.db.Exec(`UPDATE books SET dur_chapter_index=?, dur_chapter_pos=?,
		dur_chapter_title=?, dur_chapter_time=? WHERE book_url=?`,
		chapterIndex, pos, title, time.Now().UnixMilli(), bookUrl)
	return err
}

// ReplaceChapters rewrites a book's whole table of contents in one transaction.
func (s *Store) ReplaceChapters(bookUrl string, chapters []model.BookChapter) error {
	tx, err := s.db.Begin()
	if err != nil {
		return err
	}
	defer func() { _ = tx.Rollback() }()
	if _, err := tx.Exec(`DELETE FROM book_chapters WHERE book_url=?`, bookUrl); err != nil {
		return err
	}
	stmt, err := tx.Prepare(`INSERT INTO book_chapters(book_url, chapter_index, url, title,
		start_offset, end_offset, resource_url, tag, is_volume, base_url, start_fragment, end_fragment, variable)
		VALUES(?,?,?,?,?,?,?,?,?,?,?,?,?)`)
	if err != nil {
		return err
	}
	defer stmt.Close()
	for i, ch := range chapters {
		idx := ch.Index
		if idx == 0 && i != 0 {
			idx = i
		}
		isVolume := 0
		if ch.IsVolume {
			isVolume = 1
		}
		if _, err := stmt.Exec(bookUrl, idx, ch.Url, ch.Title, ch.Start, ch.End,
			ch.ResourceUrl, ch.Tag, isVolume, ch.BaseUrl, ch.StartFragmentId, ch.EndFragmentId,
			ch.Variable); err != nil {
			return err
		}
	}
	return tx.Commit()
}

// Chapters loads a book's table of contents ordered by index.
func (s *Store) Chapters(bookUrl string) ([]model.BookChapter, error) {
	rows, err := s.db.Query(`SELECT url, title, book_url, chapter_index, resource_url, tag,
		start_offset, end_offset, is_volume, base_url, start_fragment, end_fragment, variable
		FROM book_chapters WHERE book_url=? ORDER BY chapter_index ASC`, bookUrl)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []model.BookChapter
	for rows.Next() {
		var ch model.BookChapter
		var isVolume int
		if err := rows.Scan(&ch.Url, &ch.Title, &ch.BookUrl, &ch.Index, &ch.ResourceUrl, &ch.Tag,
			&ch.Start, &ch.End, &isVolume, &ch.BaseUrl, &ch.StartFragmentId, &ch.EndFragmentId,
			&ch.Variable); err != nil {
			return nil, err
		}
		ch.IsVolume = isVolume != 0
		out = append(out, ch)
	}
	return out, rows.Err()
}

// ChapterCount counts a book's chapters.
func (s *Store) ChapterCount(bookUrl string) int {
	var n int
	_ = s.db.QueryRow(`SELECT COUNT(*) FROM book_chapters WHERE book_url=?`, bookUrl).Scan(&n)
	return n
}

// Groups lists shelf groups.
func (s *Store) Groups() ([]model.BookGroup, error) {
	rows, err := s.db.Query(`SELECT group_id, group_name, order_idx, show FROM book_groups ORDER BY order_idx ASC`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []model.BookGroup
	for rows.Next() {
		var g model.BookGroup
		var show int
		if err := rows.Scan(&g.GroupId, &g.GroupName, &g.Order, &show); err != nil {
			return nil, err
		}
		g.Show = show != 0
		out = append(out, g)
	}
	return out, rows.Err()
}

// SaveGroup inserts or updates a shelf group.
func (s *Store) SaveGroup(g model.BookGroup) error {
	show := 0
	if g.Show {
		show = 1
	}
	_, err := s.db.Exec(`INSERT INTO book_groups(group_id, group_name, order_idx, show) VALUES(?,?,?,?)
		ON CONFLICT(group_id) DO UPDATE SET group_name=excluded.group_name,
		order_idx=excluded.order_idx, show=excluded.show`,
		g.GroupId, g.GroupName, g.Order, show)
	return err
}

// NextGroupId returns a fresh positive group id.
func (s *Store) NextGroupId() int64 {
	var id int64
	_ = s.db.QueryRow(`SELECT COALESCE(MAX(group_id),0)+1 FROM book_groups WHERE group_id>0`).Scan(&id)
	if id < 1 {
		id = 1
	}
	return id
}

// DeleteGroup removes a group and resets its books to the default group.
func (s *Store) DeleteGroup(groupId int64) error {
	if groupId <= 0 {
		return nil
	}
	tx, err := s.db.Begin()
	if err != nil {
		return err
	}
	defer func() { _ = tx.Rollback() }()
	if _, err := tx.Exec(`UPDATE books SET group_id=0 WHERE group_id=?`, groupId); err != nil {
		return err
	}
	if _, err := tx.Exec(`DELETE FROM book_groups WHERE group_id=?`, groupId); err != nil {
		return err
	}
	return tx.Commit()
}

// SaveBookmark inserts a bookmark and returns its id.
func (s *Store) SaveBookmark(bm model.Bookmark) (int64, error) {
	if bm.Time == 0 {
		bm.Time = time.Now().UnixMilli()
	}
	res, err := s.db.Exec(`INSERT INTO bookmarks(book_url, book_name, book_author, chapter_index,
		chapter_name, book_text, content, created_at) VALUES(?,?,?,?,?,?,?,?)`,
		bm.BookUrl, bm.BookName, bm.BookAuthor, bm.ChapterIndex, bm.ChapterName, bm.BookText,
		bm.Content, bm.Time)
	if err != nil {
		return 0, err
	}
	return res.LastInsertId()
}

// BookmarksFor lists bookmarks of a book.
func (s *Store) BookmarksFor(bookUrl string) ([]model.Bookmark, error) {
	rows, err := s.db.Query(`SELECT id, book_url, book_name, book_author, chapter_index,
		chapter_name, book_text, content, created_at FROM bookmarks WHERE book_url=?
		ORDER BY chapter_index ASC, id ASC`, bookUrl)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []model.Bookmark
	for rows.Next() {
		var bm model.Bookmark
		if err := rows.Scan(&bm.Id, &bm.BookUrl, &bm.BookName, &bm.BookAuthor, &bm.ChapterIndex,
			&bm.ChapterName, &bm.BookText, &bm.Content, &bm.Time); err != nil {
			return nil, err
		}
		out = append(out, bm)
	}
	return out, rows.Err()
}

// DeleteBookmark removes a bookmark by id.
func (s *Store) DeleteBookmark(id int64) error {
	_, err := s.db.Exec(`DELETE FROM bookmarks WHERE id=?`, id)
	return err
}

// AddReadSeconds accumulates reading time for a book on a date.
func (s *Store) AddReadSeconds(date, bookName string, seconds int) error {
	_, err := s.db.Exec(`INSERT INTO read_records(date, book_name, read_seconds) VALUES(?,?,?)
		ON CONFLICT(date, book_name) DO UPDATE SET read_seconds=read_seconds+excluded.read_seconds`,
		date, bookName, seconds)
	return err
}

// TodayReadSeconds sums today's reading time.
func (s *Store) TodayReadSeconds(date string) int {
	var n int
	_ = s.db.QueryRow(`SELECT COALESCE(SUM(read_seconds),0) FROM read_records WHERE date=?`, date).Scan(&n)
	return n
}

// ReadStreak counts consecutive days with reading time up to date.
func (s *Store) ReadStreak(date string) int {
	day, err := time.Parse("2006-01-02", date)
	if err != nil {
		return 0
	}
	streak := 0
	for i := 0; i < 3650; i++ {
		d := day.AddDate(0, 0, -i).Format("2006-01-02")
		if s.TodayReadSeconds(d) <= 0 {
			if i == 0 {
				continue // today may not have started yet
			}
			break
		}
		streak++
	}
	return streak
}

// SaveChapterCache stores processed chapter text.
func (s *Store) SaveChapterCache(bookUrl string, index int, content string) error {
	_, err := s.db.Exec(`INSERT INTO chapter_cache(book_url, chapter_index, content, updated_at)
		VALUES(?,?,?,?) ON CONFLICT(book_url, chapter_index) DO UPDATE SET
		content=excluded.content, updated_at=excluded.updated_at`,
		bookUrl, index, content, time.Now().UnixMilli())
	return err
}

// ChapterCache reads processed chapter text.
func (s *Store) ChapterCache(bookUrl string, index int) (string, bool) {
	var content string
	err := s.db.QueryRow(`SELECT content FROM chapter_cache WHERE book_url=? AND chapter_index=?`,
		bookUrl, index).Scan(&content)
	if err != nil || content == "" {
		return "", false
	}
	return content, true
}

// ClearChapterCache drops cached text for one book and returns rows removed.
func (s *Store) ClearChapterCache(bookUrl string) (int64, error) {
	res, err := s.db.Exec(`DELETE FROM chapter_cache WHERE book_url=?`, bookUrl)
	if err != nil {
		return 0, err
	}
	return res.RowsAffected()
}

// BookCountInGroup counts books in one group (-1 counts every group).
func (s *Store) BookCountInGroup(groupId int64) int {
	q := "SELECT COUNT(*) FROM books"
	args := []any{}
	if groupId != -1 {
		q += " WHERE \"group\" = ?"
		args = append(args, groupId)
	}
	var n int
	if err := s.db.QueryRow(q, args...).Scan(&n); err != nil {
		return 0
	}
	return n
}
