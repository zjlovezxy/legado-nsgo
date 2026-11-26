package book

import (
	"fmt"
	"os"
	"path/filepath"
	"regexp"
	"sort"
	"strings"
	"time"

	"legado-nsgo/internal/model"
	"legado-nsgo/internal/netx"
)

// LocalScheme prefixes local file book URLs.
const LocalScheme = "file://"

// defaultTxtToc matches common Chinese chapter headings.
var defaultTxtToc = []*regexp.Regexp{
	regexp.MustCompile(`(?m)^[\s　]*(?:第[0-9０-９零一二三四五六七八九十百千万两]+[章节卷回集篇部]|卷[0-9零一二三四五六七八九十百]+)[^\n]{0,50}$`),
	regexp.MustCompile(`(?m)^[\s　]*Chapter\s+\d+[^\n]{0,50}$`),
	regexp.MustCompile(`(?m)^[\s　]*[0-9]{1,4}[、.．][^\n]{1,40}$`),
}

// ImportTxt registers a local TXT file as a book with a generated TOC.
// Offset are byte positions inside the decoded UTF-8 text, which is what
// LocalContent slices.
func (s *Service) ImportTxt(path, charset string) (*model.Book, []model.BookChapter, error) {
	info, err := os.Stat(path)
	if err != nil {
		return nil, nil, err
	}
	raw, err := os.ReadFile(path)
	if err != nil {
		return nil, nil, err
	}
	text := netx.Decode(raw, "", charset)
	if strings.TrimSpace(text) == "" {
		return nil, nil, fmt.Errorf("文件为空: %s", path)
	}
	name := strings.TrimSuffix(filepath.Base(path), filepath.Ext(path))
	abs, _ := filepath.Abs(path)
	book := &model.Book{
		BookUrl:       LocalScheme + abs,
		Name:          name,
		Author:        "本地",
		Type:          model.BookTypeText,
		Origin:        "loc_book",
		OriginName:    "本地文件",
		Charset:       charset,
		Group:         0,
		CanUpdate:     false,
		Intro:         fmt.Sprintf("本地 TXT · %.1f KB", float64(info.Size())/1024),
		LastCheckTime: time.Now().UnixMilli(),
	}
	chapters := splitTxtChapters(text, book.BookUrl, s.txtTocPatterns())
	book.TotalChapterNum = len(chapters)
	if n := len(chapters); n > 0 {
		book.LatestChapterTitle = chapters[n-1].Title
	}
	return book, chapters, nil
}

func (s *Service) txtTocPatterns() []*regexp.Regexp {
	rules, err := s.Store.TxtTocRules()
	if err != nil || len(rules) == 0 {
		return defaultTxtToc
	}
	out := make([]*regexp.Regexp, 0, len(rules))
	for _, r := range rules {
		if !r.Enabled || strings.TrimSpace(r.Rule) == "" {
			continue
		}
		pat := r.Rule
		if i := strings.Index(pat, "##"); i > 0 {
			pat = pat[:i]
		}
		if re, err := regexp.Compile(pat); err == nil {
			out = append(out, re)
		}
	}
	if len(out) == 0 {
		return defaultTxtToc
	}
	return out
}

// splitTxtChapters finds chapter headings and builds offset ranges.
func splitTxtChapters(text, bookURL string, patterns []*regexp.Regexp) []model.BookChapter {
	type heading struct {
		title string
		start int
	}
	var heads []heading
	for _, re := range patterns {
		for _, loc := range re.FindAllStringIndex(text, -1) {
			title := strings.TrimSpace(text[loc[0]:loc[1]])
			if len([]rune(title)) > 60 {
				continue
			}
			heads = append(heads, heading{title: title, start: loc[0]})
		}
	}
	if len(heads) == 0 {
		return []model.BookChapter{{Title: "全文", Url: bookURL, Index: 0, Start: 0, End: int64(len(text)), BookUrl: bookURL}}
	}
	sort.SliceStable(heads, func(i, j int) bool { return heads[i].start < heads[j].start })
	// Drop duplicates produced by overlapping patterns.
	uniq := heads[:0]
	for i, h := range heads {
		if i > 0 && h.start == uniq[len(uniq)-1].start {
			continue
		}
		uniq = append(uniq, h)
	}
	heads = uniq

	chapters := make([]model.BookChapter, 0, len(heads))
	if heads[0].start > 0 {
		preface := strings.TrimSpace(text[:heads[0].start])
		if preface != "" {
			chapters = append(chapters, model.BookChapter{
				Title: "前言", Url: bookURL, BookUrl: bookURL, Start: 0, End: int64(heads[0].start),
			})
		}
	}
	for i, h := range heads {
		end := len(text)
		if i+1 < len(heads) {
			end = heads[i+1].start
		}
		chapters = append(chapters, model.BookChapter{
			Title:   h.title,
			Url:     bookURL,
			BookUrl: bookURL,
			Start:   int64(h.start),
			End:     int64(end),
		})
	}
	for i := range chapters {
		chapters[i].Index = i
	}
	return chapters
}

// LocalContent returns the text of a local chapter.
func (s *Service) LocalContent(b *model.Book, ch *model.BookChapter) (string, error) {
	path := strings.TrimPrefix(b.BookUrl, LocalScheme)
	if path == b.BookUrl && b.Origin != "loc_book" {
		return "", fmt.Errorf("不是本地书籍: %s", b.BookUrl)
	}
	raw, err := os.ReadFile(path)
	if err != nil {
		return "", err
	}
	text := netx.Decode(raw, "", b.Charset)
	start, end := int(ch.Start), int(ch.End)
	if start < 0 || start > len(text) {
		return "", fmt.Errorf("章节偏移越界: %s", ch.Title)
	}
	if end <= start || end > len(text) {
		end = len(text)
	}
	body := text[start:end]
	// Strip the heading line itself from the body when present.
	if i := strings.IndexByte(body, '\n'); i >= 0 && strings.Contains(body[:i], ch.Title) {
		body = body[i+1:]
	}
	return CleanContent(body), nil
}
