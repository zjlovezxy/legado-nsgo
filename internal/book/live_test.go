package book_test

import (
	"context"
	"encoding/json"
	"net"
	"os"
	"testing"
	"time"

	"legado-nsgo/internal/book"
	"legado-nsgo/internal/model"
)

// TestDemoSourcePipeline walks search → detail → toc → content against the demo
// site started from testdata/demo_site.py; it skips when the site is down.
func TestDemoSourcePipeline(t *testing.T) {
	conn, err := net.DialTimeout("tcp", "127.0.0.1:8099", 300*time.Millisecond)
	if err != nil {
		t.Skip("demo site not running on 127.0.0.1:8099")
	}
	_ = conn.Close()

	raw, err := os.ReadFile("../../testdata/demo_source.json")
	if err != nil {
		t.Fatal(err)
	}
	var src model.BookSource
	if err := json.Unmarshal(raw, &src); err != nil {
		t.Fatal(err)
	}

	st, err := book.OpenTestStore(t)
	if err != nil {
		t.Fatal(err)
	}
	src.RawJSON = string(raw)
	if err := st.SaveSource(src); err != nil {
		t.Fatal(err)
	}
	svc := book.New(st)
	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()

	results, err := svc.Search(ctx, &src, "剑来", 1)
	if err != nil {
		t.Fatalf("search: %v", err)
	}
	t.Logf("search returned %d results", len(results))
	for _, r := range results {
		t.Logf("  %q author=%q kind=%q cover=%q url=%q", r.Name, r.Author, r.Kind, r.CoverUrl, r.BookUrl)
	}
	if len(results) != 2 {
		t.Fatalf("want 2 results, got %d", len(results))
	}
	if results[0].BookUrl != "http://127.0.0.1:8099/book/1/" {
		t.Fatalf("book url not absolute: %q", results[0].BookUrl)
	}

	b := &model.Book{BookUrl: results[0].BookUrl, Origin: src.BookSourceUrl, Name: results[0].Name}
	if err := svc.Detail(ctx, b); err != nil {
		t.Fatalf("detail: %v", err)
	}
	t.Logf("detail: name=%q author=%q toc=%q intro=%q", b.Name, b.Author, b.TocUrl, b.Intro)

	chapters, err := svc.Toc(ctx, b)
	if err != nil {
		t.Fatalf("toc: %v", err)
	}
	t.Logf("toc returned %d chapters", len(chapters))
	if len(chapters) != 3 {
		t.Fatalf("want 3 chapters, got %d", len(chapters))
	}

	text, err := svc.Content(ctx, b, &chapters[0], true)
	if err != nil {
		t.Fatalf("content: %v", err)
	}
	t.Logf("content: %q", text)
	if text == "" {
		t.Fatal("empty content")
	}
}
