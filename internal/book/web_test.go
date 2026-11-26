package book

import (
	"context"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"legado-nsgo/internal/model"
)

func newTestService(t *testing.T) *Service {
	t.Helper()
	st, err := OpenTestStore(t)
	if err != nil {
		t.Fatalf("store: %v", err)
	}
	t.Cleanup(func() { _ = st.Close() })
	return New(st)
}

func serveTestData(t *testing.T) *httptest.Server {
	t.Helper()
	files := map[string]string{
		"/search.php":      "search.html",
		"/book/1/":         "detail.html",
		"/book/1/toc.html": "toc.html",
		"/book/1/ch1.html": "content.html",
	}
	return httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		name, ok := files[r.URL.Path]
		if !ok {
			http.NotFound(w, r)
			return
		}
		body, err := os.ReadFile(filepath.Join("..", "..", "testdata", name))
		if err != nil {
			http.Error(w, err.Error(), 500)
			return
		}
		w.Header().Set("Content-Type", "text/html; charset=utf-8")
		_, _ = w.Write(body)
	}))
}

func testSource(base string) *model.BookSource {
	return &model.BookSource{
		BookSourceName: "测试源",
		BookSourceUrl:  base,
		Enabled:        true,
		SearchUrl:      base + "/search.php?q={{key}}&page={{page}}",
		RuleSearch: &model.SearchRule{
			BookList:    ".result-item",
			Name:        ".book-name@text",
			Author:      ".author@text",
			Kind:        ".kind@text",
			Intro:       ".intro@text",
			CoverUrl:    "img.lazy@data-src",
			BookUrl:     ".book-name@href",
			LastChapter: ".last-chapter@text",
			WordCount:   ".word-count@text",
		},
		RuleBookInfo: &model.BookInfoRule{
			Name:     ".book-name@text",
			Author:   ".author span@text",
			Kind:     ".kind@text",
			Intro:    "#intro@text",
			CoverUrl: "#cover@src",
			TocUrl:   "@js:baseUrl + 'toc.html'",
		},
		RuleToc: &model.TocRule{
			ChapterList: "dd",
			ChapterName: "a@text",
			ChapterUrl:  "a@href",
		},
		RuleContent: &model.ContentRule{
			Content: "#content p@text",
		},
	}
}

func TestWebBookPipeline(t *testing.T) {
	svc := newTestService(t)
	srv := serveTestData(t)
	defer srv.Close()
	src := testSource(srv.URL)
	if err := svc.Store.SaveSource(*src); err != nil {
		t.Fatalf("save source: %v", err)
	}

	ctx := context.Background()
	books, err := svc.Search(ctx, src, "剑来", 1)
	if err != nil {
		t.Fatalf("search: %v", err)
	}
	if len(books) != 2 {
		t.Fatalf("want 2 results, got %d: %+v", len(books), books)
	}
	first := books[0]
	if first.Name != "剑来" || first.Author != "烽火戏诸侯" {
		t.Fatalf("bad result: %+v", first)
	}
	if want := srv.URL + "/book/1/"; first.BookUrl != want {
		t.Fatalf("book url = %q, want %q", first.BookUrl, want)
	}
	if want := srv.URL + "/covers/1.jpg"; first.CoverUrl != want {
		t.Fatalf("cover = %q, want %q", first.CoverUrl, want)
	}

	b := &model.Book{BookUrl: first.BookUrl, Origin: srv.URL, Name: first.Name, Type: model.BookTypeText}
	if err := svc.Detail(ctx, b); err != nil {
		t.Fatalf("detail: %v", err)
	}
	if b.Author != "烽火戏诸侯" {
		t.Fatalf("detail author = %q", b.Author)
	}
	if !strings.Contains(b.Intro, "大千世界") {
		t.Fatalf("detail intro = %q", b.Intro)
	}
	if want := srv.URL + "/book/1/toc.html"; b.TocUrl != want {
		t.Fatalf("toc url = %q, want %q", b.TocUrl, want)
	}

	chapters, err := svc.Toc(ctx, b)
	if err != nil {
		t.Fatalf("toc: %v", err)
	}
	if len(chapters) != 3 {
		t.Fatalf("want 3 chapters, got %d: %+v", len(chapters), chapters)
	}
	if chapters[0].Title != "第一章 惊蛰" || chapters[2].Index != 2 {
		t.Fatalf("bad chapters: %+v", chapters)
	}

	text, err := svc.Content(ctx, b, &chapters[0], true)
	if err != nil {
		t.Fatalf("content: %v", err)
	}
	if !strings.Contains(text, "雪停了") {
		t.Fatalf("content missing body: %q", text)
	}
	if strings.Contains(text, "23us.la") {
		t.Fatalf("ad line was not cleaned: %q", text)
	}
	cached, err := svc.Content(ctx, b, &chapters[0], false)
	if err != nil || cached != text {
		t.Fatalf("cache miss: %v %q", err, cached)
	}
}

func TestImportTxt(t *testing.T) {
	svc := newTestService(t)
	dir := t.TempDir()
	path := filepath.Join(dir, "测试.txt")
	body := "第一章 开端\n\n内容一。\n\n第二章 继续\n\n内容二。\n"
	if err := os.WriteFile(path, []byte(body), 0o644); err != nil {
		t.Fatal(err)
	}
	b, chapters, err := svc.ImportTxt(path, "")
	if err != nil {
		t.Fatalf("import: %v", err)
	}
	if b.Name != "测试" {
		t.Fatalf("book name = %q", b.Name)
	}
	if len(chapters) != 2 {
		t.Fatalf("want 2 chapters, got %d", len(chapters))
	}
	text, err := svc.LocalContent(b, &chapters[0])
	if err != nil {
		t.Fatalf("local content: %v", err)
	}
	if !strings.Contains(text, "内容一") || strings.Contains(text, "内容二") {
		t.Fatalf("bad slice: %q", text)
	}
}
