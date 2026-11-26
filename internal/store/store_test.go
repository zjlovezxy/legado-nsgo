package store

import (
	"encoding/json"
	"testing"

	"legado-nsgo/internal/model"
)

const sampleSource = `{"bookSourceName":"顶点小说","bookSourceUrl":"https://www.23us.la","bookSourceGroup":"玄幻小说",` +
	`"bookSourceType":0,"bookSourceComment":"测试源","customOrder":1,"enabled":true,"enabledExplore":true,` +
	`"concurrentRate":"1/1000","header":"{\"User-Agent\":\"Mozilla/5.0\"}","loginUrl":"",` +
	`"bookUrlPattern":"https://www.23us.la/book/\\d+","searchUrl":"/search.php?q={{key}}",` +
	`"exploreUrl":"/sort/{{page}}.html","lastUpdateTime":1700000000000,"respondTime":180000,"weight":0,` +
	`"ruleSearch":{"checkKeyWord":"","bookList":".result-list li","name":"h3 a@text","author":".author@text",` +
	`"kind":"","wordCount":"","lastChapter":"","intro":"","coverUrl":"img@src","bookUrl":"h3 a@href"},` +
	`"ruleBookInfo":{"init":"","name":"h1@text","author":"","kind":"","wordCount":"","lastChapter":"",` +
	`"intro":"#intro@text","coverUrl":"","tocUrl":"","canReName":""},` +
	`"ruleToc":{"chapterList":"#list dd","chapterName":"a@text","chapterUrl":"a@href","formatJs":"","isVolume":"","nextTocUrl":""},` +
	`"ruleContent":{"content":"#content@html","title":"","nextContentUrl":"","webJs":"","sourceRegex":"","replaceRegex":""},` +
	`"variableComment":"冷门字段保留检查","jsLib":"","loginUi":null,"coverDecodeJs":""}`

func openTestStore(t *testing.T) *Store {
	t.Helper()
	st, err := Open(":memory:")
	if err != nil {
		t.Fatalf("open store: %v", err)
	}
	t.Cleanup(func() { _ = st.Close() })
	return st
}

func TestSourceRoundTripKeepsRawJSON(t *testing.T) {
	st := openTestStore(t)
	var src model.BookSource
	if err := json.Unmarshal([]byte(sampleSource), &src); err != nil {
		t.Fatalf("unmarshal sample: %v", err)
	}
	src.RawJSON = sampleSource
	if err := st.SaveSource(src); err != nil {
		t.Fatalf("save source: %v", err)
	}
	got, err := st.Source(src.BookSourceUrl)
	if err != nil {
		t.Fatalf("load source: %v", err)
	}
	if got.BookSourceName != "顶点小说" || got.RuleSearch == nil || got.RuleSearch.BookUrl != "h3 a@href" {
		t.Fatalf("unexpected source: %+v", got)
	}
	var a, b map[string]any
	if err := json.Unmarshal([]byte(sampleSource), &a); err != nil {
		t.Fatal(err)
	}
	if err := json.Unmarshal([]byte(got.RawJSON), &b); err != nil {
		t.Fatal(err)
	}
	for _, key := range []string{"loginUi", "coverDecodeJs", "variableComment", "concurrentRate", "header"} {
		if _, ok := b[key]; !ok {
			t.Fatalf("raw json lost field %q", key)
		}
	}
	if len(a) != len(b) {
		t.Fatalf("field count changed: %d -> %d", len(a), len(b))
	}
}

func TestSourceGroupingAndToggle(t *testing.T) {
	st := openTestStore(t)
	var src model.BookSource
	_ = json.Unmarshal([]byte(sampleSource), &src)
	if err := st.SaveSource(src); err != nil {
		t.Fatal(err)
	}
	second := src
	second.BookSourceUrl = "https://example.com"
	second.BookSourceGroup = "都市言情"
	if err := st.SaveSource(second); err != nil {
		t.Fatal(err)
	}
	groups, err := st.SourceGroups()
	if err != nil {
		t.Fatal(err)
	}
	if len(groups) != 2 {
		t.Fatalf("want 2 groups, got %+v", groups)
	}
	if err := st.SetSourceEnabled(src.BookSourceUrl, false); err != nil {
		t.Fatal(err)
	}
	enabled, err := st.EnabledSources()
	if err != nil {
		t.Fatal(err)
	}
	if len(enabled) != 1 || enabled[0].BookSourceUrl != "https://example.com" {
		t.Fatalf("unexpected enabled sources: %+v", enabled)
	}
}

func TestBookAndChapterPersistence(t *testing.T) {
	st := openTestStore(t)
	if err := st.DefaultGroups(); err != nil {
		t.Fatal(err)
	}
	book := model.Book{
		BookUrl:    "https://www.23us.la/book/1",
		TocUrl:     "https://www.23us.la/book/1/list",
		Origin:     "https://www.23us.la",
		OriginName: "顶点小说",
		Name:       "剑来",
		Author:     "烽火戏诸侯",
		Type:       model.BookTypeText,
		Group:      0,
		CanUpdate:  true,
	}
	if err := st.SaveBook(book); err != nil {
		t.Fatalf("save book: %v", err)
	}
	chapters := []model.BookChapter{
		{Index: 0, Title: "第一章 惊蛰", Url: "https://www.23us.la/book/1/1.html", Start: -1, End: -1},
		{Index: 1, Title: "第二章 开门", Url: "https://www.23us.la/book/1/2.html", Start: -1, End: -1},
	}
	if err := st.ReplaceChapters(book.BookUrl, chapters); err != nil {
		t.Fatalf("save chapters: %v", err)
	}
	got, err := st.Book(book.BookUrl)
	if err != nil || got.Name != "剑来" || !got.CanUpdate {
		t.Fatalf("load book: %+v %v", got, err)
	}
	chs, err := st.Chapters(book.BookUrl)
	if err != nil || len(chs) != 2 || chs[1].Title != "第二章 开门" {
		t.Fatalf("chapters: %+v %v", chs, err)
	}
	if err := st.SaveProgress(book.BookUrl, 1, 42, chs[1].Title); err != nil {
		t.Fatal(err)
	}
	got, _ = st.Book(book.BookUrl)
	if got.DurChapterIndex != 1 || got.DurChapterPos != 42 {
		t.Fatalf("progress not saved: %+v", got)
	}
	books, err := st.Books(-1)
	if err != nil || len(books) != 1 {
		t.Fatalf("books: %+v %v", books, err)
	}
	if err := st.SaveChapterCache(book.BookUrl, 1, "正文内容"); err != nil {
		t.Fatal(err)
	}
	if content, ok := st.ChapterCache(book.BookUrl, 1); !ok || content != "正文内容" {
		t.Fatalf("chapter cache: %q %v", content, ok)
	}
	if err := st.DeleteBook(book.BookUrl); err != nil {
		t.Fatal(err)
	}
	if st.ChapterCount(book.BookUrl) != 0 {
		t.Fatal("chapters not deleted")
	}
	if _, err := st.Book(book.BookUrl); err == nil {
		t.Fatal("book should be gone")
	}
}

func TestReadStatsAndBookmarks(t *testing.T) {
	st := openTestStore(t)
	if err := st.AddReadSeconds("2026-11-26", "剑来", 120); err != nil {
		t.Fatal(err)
	}
	if err := st.AddReadSeconds("2026-11-26", "剑来", 60); err != nil {
		t.Fatal(err)
	}
	if got := st.TodayReadSeconds("2026-11-26"); got != 180 {
		t.Fatalf("want 180 seconds, got %d", got)
	}
	if err := st.AddReadSeconds("2026-11-25", "剑来", 30); err != nil {
		t.Fatal(err)
	}
	if got := st.ReadStreak("2026-11-26"); got != 2 {
		t.Fatalf("want streak 2, got %d", got)
	}
	bm := model.Bookmark{BookUrl: "u1", BookName: "剑来", ChapterIndex: 1024, ChapterName: "第一千零二十四章", BookText: "雪停了。", Content: "好句"}
	id, err := st.SaveBookmark(bm)
	if err != nil || id == 0 {
		t.Fatalf("save bookmark: %d %v", id, err)
	}
	list, err := st.BookmarksFor("u1")
	if err != nil || len(list) != 1 || list[0].BookText != "雪停了。" {
		t.Fatalf("bookmarks: %+v %v", list, err)
	}
	if err := st.DeleteBookmark(id); err != nil {
		t.Fatal(err)
	}
	if list, _ := st.BookmarksFor("u1"); len(list) != 0 {
		t.Fatal("bookmark not deleted")
	}
}

func TestRssPersistence(t *testing.T) {
	st := openTestStore(t)
	src := model.RssSource{SourceUrl: "https://sspai.com/feed", SourceName: "少数派", Enabled: true}
	if err := st.SaveRssSource(src); err != nil {
		t.Fatal(err)
	}
	articles := []model.RssArticle{
		{Origin: src.SourceUrl, Link: "https://sspai.com/post/1", Title: "第一篇", PubDate: 1000},
		{Origin: src.SourceUrl, Link: "https://sspai.com/post/2", Title: "第二篇", PubDate: 2000},
	}
	if n, err := st.SaveArticles(articles); err != nil || n != 2 {
		t.Fatalf("save articles: %d %v", n, err)
	}
	if got := st.UnreadCount(src.SourceUrl); got != 2 {
		t.Fatalf("want 2 unread, got %d", got)
	}
	list, err := st.Articles(src.SourceUrl, 10)
	if err != nil || len(list) != 2 || list[0].Title != "第二篇" {
		t.Fatalf("articles: %+v %v", list, err)
	}
	if err := st.MarkArticleRead(src.SourceUrl, "https://sspai.com/post/1", true); err != nil {
		t.Fatal(err)
	}
	if got := st.UnreadCount(src.SourceUrl); got != 1 {
		t.Fatalf("want 1 unread, got %d", got)
	}
	// Re-saving the feed must not clear the read flag.
	if _, err := st.SaveArticles(articles); err != nil {
		t.Fatal(err)
	}
	if a, _ := st.Article(src.SourceUrl, "https://sspai.com/post/1"); !a.Read {
		t.Fatal("read flag lost after refresh")
	}
	if err := st.DeleteRssSource(src.SourceUrl); err != nil {
		t.Fatal(err)
	}
	if got := st.ArticleCount(src.SourceUrl); got != 0 {
		t.Fatal("articles not cascaded")
	}
}

func TestSettingsAndRules(t *testing.T) {
	st := openTestStore(t)
	if got := st.Value("missing", "def"); got != "def" {
		t.Fatalf("want default, got %q", got)
	}
	if err := st.SetValue("theme", "dark"); err != nil {
		t.Fatal(err)
	}
	if got := st.Value("theme", "light"); got != "dark" {
		t.Fatalf("want dark, got %q", got)
	}
	id, err := st.SaveReplaceRule(model.ReplaceRule{Name: "去广告", Pattern: "广告", Replacement: "", Scope: 0, IsRegex: true, IsEnabled: true})
	if err != nil || id == 0 {
		t.Fatalf("save rule: %d %v", id, err)
	}
	rules, err := st.ReplaceRules()
	if err != nil || len(rules) != 1 || !rules[0].IsEnabled || !rules[0].IsRegex {
		t.Fatalf("rules: %+v %v", rules, err)
	}
	if err := st.SaveCookie("https://a.com", "k=v"); err != nil {
		t.Fatal(err)
	}
	if got := st.LoadCookie("https://a.com"); got != "k=v" {
		t.Fatalf("cookie: %q", got)
	}
}
