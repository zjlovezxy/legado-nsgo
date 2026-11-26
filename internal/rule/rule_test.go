package rule

import (
	"os"
	"strings"
	"testing"
)

func loadDoc(t *testing.T, name, pageURL string) *Document {
	t.Helper()
	raw, err := os.ReadFile("../../testdata/" + name)
	if err != nil {
		t.Fatalf("read %s: %v", name, err)
	}
	return NewHTML(string(raw), pageURL)
}

func mustString(t *testing.T, a *Analyzer, cx *Context, doc *Document, rule string) string {
	t.Helper()
	got, err := a.String(cx, doc, rule)
	if err != nil {
		t.Fatalf("rule %q: %v", rule, err)
	}
	return got
}

func TestSearchPageExtraction(t *testing.T) {
	a := NewAnalyzer()
	cx := NewContext()
	cx.Key = "剑来"
	doc := loadDoc(t, "search.html", "https://www.23us.la/search.php?q=剑来")

	items, err := a.Analyze(cx, doc, "#result li")
	if err != nil {
		t.Fatal(err)
	}
	if len(items) != 2 {
		t.Fatalf("want 2 search items, got %d", len(items))
	}

	name, err := a.StringWithin(cx, doc, items[0:1], ".book-name@text")
	if err != nil || name != "剑来" {
		t.Fatalf("name: %q %v", name, err)
	}
	author := mustString(t, a, cx, doc, "#result li.0 .author@text")
	if author != "烽火戏诸侯" {
		t.Fatalf("author: %q", author)
	}
	bookURL := mustString(t, a, cx, doc, "#result li.0 .book-name@href")
	if bookURL != "https://www.23us.la/book/1/" {
		t.Fatalf("relative href not resolved: %q", bookURL)
	}
	cover := mustString(t, a, cx, doc, "#result li.0 img@data-src")
	if cover != "https://www.23us.la/covers/1.jpg" {
		t.Fatalf("cover: %q", cover)
	}
	next := mustString(t, a, cx, doc, ".pager .next@href")
	if !strings.Contains(next, "page=2") {
		t.Fatalf("next page: %q", next)
	}
}

func TestIndexAndExclusionSugar(t *testing.T) {
	a := NewAnalyzer()
	cx := NewContext()
	doc := loadDoc(t, "search.html", "https://www.23us.la/")

	if got := mustString(t, a, cx, doc, "#result li.1 .book-name@text"); got != "雪中悍刀行" {
		t.Fatalf("index .1: %q", got)
	}
	if got := mustString(t, a, cx, doc, "#result li.-1 .book-name@text"); got != "雪中悍刀行" {
		t.Fatalf("index .-1: %q", got)
	}
	if got := mustString(t, a, cx, doc, "#result li!0 .book-name@text"); got != "雪中悍刀行" {
		t.Fatalf("exclusion !0: %q", got)
	}
	names, err := a.StringList(cx, doc, "#result li .book-name@text")
	if err != nil || len(names) != 2 {
		t.Fatalf("list: %+v %v", names, err)
	}
}

func TestCombinators(t *testing.T) {
	a := NewAnalyzer()
	cx := NewContext()
	doc := loadDoc(t, "detail.html", "https://www.23us.la/book/1/")

	// || falls through to the second alternative.
	got := mustString(t, a, cx, doc, ".missing@text || .book-name@text")
	if got != "剑来" {
		t.Fatalf("|| fallback: %q", got)
	}
	// && concatenates both rules on the same root.
	got = mustString(t, a, cx, doc, ".book-name@text && .kind@text")
	if got != "剑来\n分类：玄幻" {
		t.Fatalf("&& concat: %q", got)
	}
	// ## regex replacement.
	got = mustString(t, a, cx, doc, ".kind@text##分类：##")
	if got != "玄幻" {
		t.Fatalf("## replace: %q", got)
	}
}

func TestXPathAndJSONRules(t *testing.T) {
	a := NewAnalyzer()
	cx := NewContext()

	doc := loadDoc(t, "toc.html", "https://www.23us.la/book/1/")
	got := mustString(t, a, cx, doc, "@XPath://div[@id='list']//dd[1]/a/text()")
	if got != "第一章 惊蛰" {
		t.Fatalf("xpath: %q", got)
	}
	got = mustString(t, a, cx, doc, "//dl/dt[2]/text()")
	if got != "第二卷 远行" {
		t.Fatalf("implicit xpath: %q", got)
	}
	chs, err := a.Analyze(cx, doc, "//dd")
	if err != nil || len(chs) != 3 {
		t.Fatalf("xpath elements: %d %v", len(chs), err)
	}

	raw, err := os.ReadFile("../../testdata/api.json")
	if err != nil {
		t.Fatal(err)
	}
	jdoc := NewJSON(string(raw), "https://api.example.com/search")
	items, err := a.Analyze(cx, jdoc, "$.data.list[*]")
	if err != nil || len(items) != 2 {
		t.Fatalf("json list: %d %v", len(items), err)
	}
	name, err := a.StringWithin(cx, jdoc, items[0:1], "$.name")
	if err != nil || name != "剑来" {
		t.Fatalf("json name: %q %v", name, err)
	}
	if got := mustString(t, a, cx, jdoc, "$.data.list[1].author"); got != "爱潜水的乌贼" {
		t.Fatalf("json path: %q", got)
	}
	if got := mustString(t, a, cx, jdoc, "@Json:$.data.total"); got != "2" {
		t.Fatalf("json @Json: %q", got)
	}
}

func TestRegexRulesAndJS(t *testing.T) {
	a := NewAnalyzer()
	cx := NewContext()
	doc := loadDoc(t, "content.html", "https://www.23us.la/book/1/ch1.html")

	got := mustString(t, a, cx, doc, `#content@html`)
	if !strings.Contains(got, "雪停了") {
		t.Fatalf("html content: %q", got)
	}
	got = mustString(t, a, cx, doc, `:href="(\/book\/1\/ch\d\.html)"`)
	if got != "/book/1/ch2.html" {
		t.Fatalf("regex rule: %q", got)
	}
	got = mustString(t, a, cx, doc, `@regex:第(.+?)章`)
	if got != "一" {
		t.Fatalf("regex @regex: %q", got)
	}
	// JS rule with java helpers.
	cx.Result = "剑来"
	got = mustString(t, a, cx, doc, `@js:return java.md5Encode16("legado")`)
	if len(got) != 16 {
		t.Fatalf("js md5: %q", got)
	}
	got = mustString(t, a, cx, doc, `@js:return javax="";`)
	_ = got
	got = mustString(t, a, cx, doc, `h1.title<js>return result + "!"</js>`)
	if got != "第一章 惊蛰!" {
		t.Fatalf("inline js: %q", got)
	}
}

func TestInterpolationAndPutGet(t *testing.T) {
	a := NewAnalyzer()
	cx := NewContext()
	cx.Key = "剑来"
	cx.Page = 3
	doc := loadDoc(t, "search.html", "https://www.23us.la/")

	got := mustString(t, a, cx, doc, `@js:return key + "-" + page`)
	if got != "剑来-3" {
		t.Fatalf("js globals: %q", got)
	}
	got = mustString(t, a, cx, doc, `@js:return java.base64Decode("5YmR5p2l")`)
	if got != "剑来" {
		t.Fatalf("js base64: %q", got)
	}
}

func TestRegexReplacementKeepsGroups(t *testing.T) {
	doc := NewText("第1024章 夜航 作者:烽火戏诸侯", "https://x/")
	a := NewAnalyzer()
	cx := NewContext()
	got := mustString(t, a, cx, doc, `$##第(\d+)章##第$1回`)
	if got != "第1024回 夜航 作者:烽火戏诸侯" {
		t.Fatalf("$1 replacement: %q", got)
	}
}

func TestSplitTopRespectsQuotesAndBrackets(t *testing.T) {
	parts := splitTop(`a[b||c] || d("||")`, "||")
	if len(parts) != 2 {
		t.Fatalf("splitTop: %#v", parts)
	}
	if strings.TrimSpace(parts[0]) != "a[b||c]" {
		t.Fatalf("bracketed separator should not split, got %q", parts[0])
	}
	parts = splitTop(`x && y`, "&&")
	if len(parts) != 2 || strings.TrimSpace(parts[1]) != "y" {
		t.Fatalf("simple split: %#v", parts)
	}
}
