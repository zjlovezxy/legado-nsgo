package main

import (
	"context"
	"strings"
	"time"

	"github.com/nsgo-dev/nsgo/core"

	"legado-nsgo/internal/book"
	"legado-nsgo/internal/model"
	"legado-nsgo/internal/rss"
	"legado-nsgo/internal/store"
)

const (
	tabShelf      = "shelf"
	tabSources    = "sources"
	tabRss        = "rss"
	tabSettings   = "settings"
	groupAllBooks = int64(-1)
)

// AppState holds the reactive state of the whole app.
type AppState struct {
	cx     *core.Scope
	store  *store.Store
	books  *book.Service
	feeds  *rss.Service
	config model.ReadConfig

	tab    *core.Signal[string]
	status *core.Signal[string]
	busy   *core.Signal[string]

	shelf      *core.Signal[[]model.Book]
	groups     *core.Signal[[]model.BookGroup]
	shelfGroup *core.Signal[int64]
	searchKey  *core.Signal[string]
	// searchText holds what the user typed: text inputs read and write plain
	// fields, so rebuilding the tree never fights the caret.
	searchText   string
	searchResult *core.Signal[[]model.SearchBook]
	searching    *core.Signal[bool]

	sources      *core.Signal[[]model.BookSource]
	sourceGroups *core.Signal[[]store.SourceGroup]
	sourceFilter *core.Signal[string]
	importText   *core.Signal[string]
	importDraft  string
	sourceDetail *core.Signal[*model.BookSource]
	debugOutput  *core.Signal[string]

	rssSources *core.Signal[[]model.RssSource]
	articles   *core.Signal[[]model.RssArticle]
	rssFilter  *core.Signal[string]

	reading  *core.Signal[bool]
	book     *core.Signal[*model.Book]
	chapters *core.Signal[[]model.BookChapter]
	index    *core.Signal[int]
	content  *core.Signal[string]
	loadText *core.Signal[bool]
	tocOpen  *core.Signal[bool]

	settings    *core.Signal[model.AppSettings]
	readConfig  *core.Signal[model.ReadConfig]
	syncMessage *core.Signal[string]
	backupText  *core.Signal[string]

	articleOpen  *core.Signal[bool]
	articleTitle *core.Signal[string]
	articleBody  *core.Signal[string]
	articleSrc   *core.Signal[string]

	rssUrl          *core.Signal[string]
	rssName         *core.Signal[string]
	rssUrlDraft     string
	rssNameDraft    string
	txtPath         *core.Signal[string]
	webdavURLDraft  string
	webdavUserDraft string
	webdavPassDraft string
	themeMode       *core.Signal[int]
}

func newApp(cx *core.Scope, st *store.Store) *AppState {
	bs := book.New(st)
	a := &AppState{
		cx:    cx,
		store: st,
		books: bs,
		feeds: rss.New(bs),

		tab:    core.NewSignal(cx, tabShelf),
		status: core.NewSignal(cx, ""),
		busy:   core.NewSignal(cx, ""),

		shelf:        core.NewSignalFunc(cx, []model.Book(nil), nil),
		groups:       core.NewSignalFunc(cx, []model.BookGroup(nil), nil),
		shelfGroup:   core.NewSignal(cx, groupAllBooks),
		searchKey:    core.NewSignal(cx, ""),
		searchResult: core.NewSignalFunc(cx, []model.SearchBook(nil), nil),
		searching:    core.NewSignal(cx, false),

		sources:      core.NewSignalFunc(cx, []model.BookSource(nil), nil),
		sourceGroups: core.NewSignalFunc(cx, []store.SourceGroup(nil), nil),
		sourceFilter: core.NewSignal(cx, ""),
		importText:   core.NewSignal(cx, ""),
		sourceDetail: core.NewSignalFunc[*model.BookSource](cx, nil, nil),
		debugOutput:  core.NewSignal(cx, ""),

		rssSources: core.NewSignalFunc(cx, []model.RssSource(nil), nil),
		articles:   core.NewSignalFunc(cx, []model.RssArticle(nil), nil),
		rssFilter:  core.NewSignal(cx, ""),

		reading:  core.NewSignal(cx, false),
		book:     core.NewSignalFunc[*model.Book](cx, nil, nil),
		chapters: core.NewSignalFunc(cx, []model.BookChapter(nil), nil),
		index:    core.NewSignal(cx, 0),
		content:  core.NewSignal(cx, ""),
		loadText: core.NewSignal(cx, false),
		tocOpen:  core.NewSignal(cx, false),

		settings:    core.NewSignalFunc(cx, model.DefaultAppSettings(), nil),
		readConfig:  core.NewSignalFunc(cx, model.DefaultReadConfig(), nil),
		syncMessage: core.NewSignal(cx, ""),
		backupText:  core.NewSignal(cx, ""),

		articleOpen:  core.NewSignal(cx, false),
		articleTitle: core.NewSignal(cx, ""),
		articleBody:  core.NewSignal(cx, ""),
		articleSrc:   core.NewSignal(cx, ""),

		rssUrl:    core.NewSignal(cx, ""),
		rssName:   core.NewSignal(cx, ""),
		txtPath:   core.NewSignal(cx, ""),
		themeMode: core.NewSignal(cx, 0),
	}
	a.loadSettings()
	cx.SetTheme(paperTheme())
	a.applyStoredTheme()
	a.webdavURLDraft = st.Value("webdavUrl", "")
	a.webdavUserDraft = st.Value("webdavUser", "")
	a.webdavPassDraft = st.Value("webdavPassword", "")
	a.reloadShelf()
	a.reloadSources()
	a.reloadRss()
	return a
}

// notify sets a transient status line.
func (a *AppState) notify(msg string) {
	a.cx.Post(func() {
		a.setStatus(msg)
		a.clearStatusLater(msg)
	})
}

// setStatus shows msg in the header and fades it out later.
func (a *AppState) setStatus(msg string) {
	a.status.Set(msg)
	a.clearStatusLater(msg)
}

// clearStatusLater hides msg again after a moment, so the header does not keep
// an old report forever. A newer message keeps its own timer.
func (a *AppState) clearStatusLater(msg string) {
	if strings.TrimSpace(msg) == "" {
		return
	}
	time.AfterFunc(5*time.Second, func() {
		a.cx.Post(func() {
			if a.status.GetUntracked() == msg {
				a.setStatus("")
			}
		})
	})
}

func (a *AppState) step(msg string) {
	a.cx.Post(func() {
		a.busy.Set(msg)
		if msg == "" {
			a.setStatus("")
		} else {
			a.setStatus(msg)
		}
	})
}

// run executes fn off the UI thread and posts its completion back.
func (a *AppState) run(label string, fn func() (string, error)) {
	if label != "" {
		a.step(label)
	}
	go func() {
		msg, err := fn()
		a.cx.Post(func() {
			a.busy.Set("")
			if err != nil {
				a.setStatus("失败: " + err.Error())
			} else {
				a.setStatus(msg)
			}
		})
	}()
}

// ---------------------------------------------------------------------------
// shelf

func (a *AppState) reloadShelf() {
	group := a.shelfGroup.GetUntracked()
	books, err := a.store.Books(group)
	if err != nil {
		a.notify("读取书架失败: " + err.Error())
		return
	}
	a.shelf.Set(books)
	if groups, err := a.store.Groups(); err == nil {
		a.groups.Set(groups)
	}
}

func (a *AppState) switchTab(t string) {
	a.tab.Set(t)
	switch t {
	case tabShelf:
		a.reloadShelf()
	case tabSources:
		a.reloadSources()
	case tabRss:
		a.reloadRss()
	}
}

func (a *AppState) selectGroup(id int64) {
	a.shelfGroup.Set(id)
	a.reloadShelf()
}

// search runs a keyword search across every enabled source.
func (a *AppState) search(keyword string) {
	keyword = strings.TrimSpace(keyword)
	a.searchKey.Set(keyword)
	if keyword == "" {
		a.searchResult.Set(nil)
		return
	}
	a.searching.Set(true)
	a.searchResult.Set(nil)
	go func() {
		ctx, cancel := context.WithTimeout(context.Background(), 60*time.Second)
		defer cancel()
		results, err := a.books.SearchAll(ctx, keyword, 1, func(name string, books []model.SearchBook, err error) {
			if len(books) == 0 {
				return
			}
			batch := books
			a.cx.Post(func() {
				cur := a.searchResult.GetUntracked()
				a.searchResult.Set(append(cur, batch...))
			})
		})
		a.cx.Post(func() {
			a.searching.Set(false)
			if err != nil && len(results) == 0 {
				a.setStatus("搜索失败: " + err.Error())
			} else if len(results) == 0 {
				a.setStatus("没有找到「" + keyword + "」")
			} else {
				a.setStatus("找到 " + itoa(len(results)) + " 条结果")
			}
		})
	}()
}

// addToShelf stores a search result as a bookshelf book and opens it.
func (a *AppState) addToShelf(sb model.SearchBook) {
	a.run("正在加入书架…", func() (string, error) {
		b := &model.Book{
			BookUrl:    sb.BookUrl,
			Origin:     sb.Origin,
			OriginName: sb.OriginName,
			Name:       sb.Name,
			Author:     sb.Author,
			Kind:       sb.Kind,
			Intro:      sb.Intro,
			CoverUrl:   sb.CoverUrl,
			WordCount:  sb.WordCount,
			Type:       model.BookTypeText,
			Group:      0,
			CanUpdate:  true,
		}
		ctx, cancel := context.WithTimeout(context.Background(), 40*time.Second)
		defer cancel()
		_ = a.books.Detail(ctx, b)
		if err := a.store.SaveBook(*b); err != nil {
			return "", err
		}
		chapters, err := a.books.Toc(ctx, b)
		if err != nil {
			a.cx.Post(func() { a.reloadShelf() })
			return "已加入书架，目录稍后重试: " + err.Error(), nil
		}
		if err := a.store.ReplaceChapters(b.BookUrl, chapters); err != nil {
			return "", err
		}
		_ = a.store.SaveBook(*b)
		a.cx.Post(func() {
			a.reloadShelf()
			a.openBook(b)
		})
		return "已加入书架", nil
	})
}

// hasBook reports whether url is already on the shelf.
func (a *AppState) hasBook(url string) bool {
	for _, b := range a.shelf.Get() {
		if b.BookUrl == url {
			return true
		}
	}
	return false
}

func (a *AppState) removeBook(b model.Book) {
	if err := a.store.DeleteBook(b.BookUrl); err != nil {
		a.notify("删除失败: " + err.Error())
		return
	}
	a.reloadShelf()
	a.notify("已删除《" + b.Name + "》")
}

// importTxt registers a local TXT file.
func (a *AppState) importTxt(path string) {
	a.run("正在导入本地书籍…", func() (string, error) {
		b, chapters, err := a.books.ImportTxt(path, "")
		if err != nil {
			return "", err
		}
		if err := a.store.SaveBook(*b); err != nil {
			return "", err
		}
		if err := a.store.ReplaceChapters(b.BookUrl, chapters); err != nil {
			return "", err
		}
		a.cx.Post(a.reloadShelf)
		return "已导入《" + b.Name + "》", nil
	})
}

// ---------------------------------------------------------------------------
// reader

func (a *AppState) openBook(b *model.Book) {
	if b == nil {
		return
	}
	a.book.Set(b)
	a.reading.Set(true)
	a.tocOpen.Set(false)
	chapters, err := a.store.Chapters(b.BookUrl)
	if err != nil || len(chapters) == 0 {
		a.loadToc(b)
		return
	}
	a.chapters.Set(chapters)
	idx := b.DurChapterIndex
	if idx < 0 || idx >= len(chapters) {
		idx = 0
	}
	a.index.Set(idx)
	a.loadContent(idx)
}

func (a *AppState) loadToc(b *model.Book) {
	a.run("正在加载目录…", func() (string, error) {
		ctx, cancel := context.WithTimeout(context.Background(), 60*time.Second)
		defer cancel()
		chapters, err := a.books.Toc(ctx, b)
		if err != nil {
			return "", err
		}
		if err := a.store.ReplaceChapters(b.BookUrl, chapters); err != nil {
			return "", err
		}
		_ = a.store.SaveBook(*b)
		a.cx.Post(func() {
			a.chapters.Set(chapters)
			idx := b.DurChapterIndex
			if idx < 0 || idx >= len(chapters) {
				idx = 0
			}
			a.index.Set(idx)
			a.loadContent(idx)
			a.reloadShelf()
		})
		return "目录已更新 (" + itoa(len(chapters)) + " 章)", nil
	})
}

func (a *AppState) loadContent(idx int) {
	b := a.book.GetUntracked()
	chapters := a.chapters.GetUntracked()
	if b == nil || idx < 0 || idx >= len(chapters) {
		return
	}
	ch := chapters[idx]
	a.index.Set(idx)
	a.loadText.Set(true)
	a.content.Set("")

	go func() {
		cached, ok := a.store.ChapterCache(b.BookUrl, ch.Index)
		if ok && strings.TrimSpace(cached) != "" {
			a.cx.Post(func() {
				a.content.Set(cached)
				a.loadText.Set(false)
			})
			return
		}
		ctx, cancel := context.WithTimeout(context.Background(), 45*time.Second)
		defer cancel()
		text, err := a.books.Content(ctx, b, &ch, false)
		a.cx.Post(func() {
			a.loadText.Set(false)
			if err != nil {
				a.content.Set("")
				a.setStatus("正文加载失败: " + err.Error())
				return
			}
			a.content.Set(text)
			a.saveProgress(idx, 0)
		})
	}()
}

func (a *AppState) saveProgress(idx, pos int) {
	b := a.book.GetUntracked()
	chapters := a.chapters.GetUntracked()
	if b == nil || idx < 0 || idx >= len(chapters) {
		return
	}
	ch := chapters[idx]
	b.DurChapterIndex = idx
	b.DurChapterPos = pos
	b.DurChapterTime = time.Now().UnixMilli()
	b.DurChapterTitle = ch.Title
	_ = a.store.SaveProgress(b.BookUrl, idx, pos, ch.Title)
}

func (a *AppState) chapter(delta int) {
	idx := a.index.GetUntracked() + delta
	chapters := a.chapters.GetUntracked()
	if idx < 0 || idx >= len(chapters) {
		return
	}
	a.loadContent(idx)
}

func (a *AppState) jumpTo(idx int) {
	a.tocOpen.Set(false)
	a.loadContent(idx)
}

func (a *AppState) closeReader() {
	idx := a.index.GetUntracked()
	a.saveProgress(idx, 0)
	a.reading.Set(false)
	a.reloadShelf()
}

func (a *AppState) refreshCurrentBook() {
	b := a.book.GetUntracked()
	if b == nil {
		return
	}
	a.loadToc(b)
}

// ---------------------------------------------------------------------------
// sources

func (a *AppState) reloadSources() {
	sources, err := a.store.Sources()
	if err != nil {
		a.notify("读取书源失败: " + err.Error())
		return
	}
	a.sources.Set(sources)
	if groups, err := a.store.SourceGroups(); err == nil {
		a.sourceGroups.Set(groups)
	}
}

func (a *AppState) toggleSource(src model.BookSource) {
	if err := a.store.SetSourceEnabled(src.BookSourceUrl, !src.Enabled); err != nil {
		a.notify("操作失败: " + err.Error())
		return
	}
	a.reloadSources()
}

func (a *AppState) deleteSource(src model.BookSource) {
	if err := a.store.DeleteSource(src.BookSourceUrl); err != nil {
		a.notify("删除失败: " + err.Error())
		return
	}
	a.reloadSources()
	a.notify("已删除书源「" + src.BookSourceName + "」")
}

// importSources accepts a JSON array of sources, a single object, or a URL
// that returns one of those.
func (a *AppState) importSources(input string) {
	input = strings.TrimSpace(input)
	if input == "" {
		a.notify("请粘贴书源 JSON 或订阅链接")
		return
	}
	a.run("正在导入书源…", func() (string, error) {
		body := input
		if strings.HasPrefix(input, "http://") || strings.HasPrefix(input, "https://") {
			ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
			defer cancel()
			text, err := a.books.Client.Get(ctx, input)
			if err != nil {
				return "", err
			}
			body = text
		}
		list, err := store.ParseSources(body)
		if err != nil {
			return "", err
		}
		n, err := a.store.ImportSources(list)
		if err != nil {
			return "", err
		}
		a.cx.Post(func() {
			a.importText.Set("")
			a.reloadSources()
		})
		return "已导入 " + itoa(n) + " 个书源", nil
	})
}

// debugSource fetches a source's search page and shows the raw result.
func (a *AppState) debugSource(src model.BookSource) {
	a.sourceDetail.Set(&src)
	a.debugOutput.Set("")
	a.run("正在调试书源…", func() (string, error) {
		ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
		defer cancel()
		cx := a.books.ContextFor(ctx, &src)
		cx.Key = "剑来"
		cx.Page = 1
		url, err := a.books.ResolveSearchURL(ctx, &src, cx)
		if err != nil {
			return "", err
		}
		body, err := a.books.Client.Get(ctx, url)
		if err != nil {
			return "", err
		}
		snippet := body
		if len([]rune(snippet)) > 4000 {
			snippet = string([]rune(snippet)[:4000])
		}
		a.cx.Post(func() { a.debugOutput.Set("GET " + url + "\n\n" + snippet) })
		return "调试完成", nil
	})
}

// ---------------------------------------------------------------------------
// rss

func (a *AppState) reloadRss() {
	sources, err := a.store.RssSources()
	if err != nil {
		a.notify("读取订阅失败: " + err.Error())
		return
	}
	a.rssSources.Set(sources)
	origin := a.rssFilter.GetUntracked()
	var articles []model.RssArticle
	if origin == "" {
		articles, _ = a.store.AllArticles(200)
	} else {
		articles, _ = a.store.Articles(origin, 200)
	}
	a.articles.Set(articles)
}

func (a *AppState) refreshRss() {
	sources := a.rssSources.GetUntracked()
	if len(sources) == 0 {
		a.notify("还没有订阅源")
		return
	}
	a.run("正在刷新订阅…", func() (string, error) {
		ctx, cancel := context.WithTimeout(context.Background(), 120*time.Second)
		defer cancel()
		total := 0
		failures := 0
		for _, src := range sources {
			if !src.Enabled {
				continue
			}
			added, err := a.feeds.Refresh(ctx, src)
			if err != nil {
				failures++
				continue
			}
			total += added
		}
		a.cx.Post(a.reloadRss)
		if failures > 0 {
			return "新增 " + itoa(total) + " 篇，" + itoa(failures) + " 个源失败", nil
		}
		return "新增 " + itoa(total) + " 篇文章", nil
	})
}

func (a *AppState) addRssSource(url, name string) {
	url = strings.TrimSpace(url)
	if url == "" {
		a.notify("请填写订阅源地址")
		return
	}
	if name == "" {
		name = url
	}
	src := model.RssSource{SourceUrl: url, SourceName: name, Enabled: true}
	if err := a.store.SaveRssSource(src); err != nil {
		a.notify("保存失败: " + err.Error())
		return
	}
	a.reloadRss()
}

func (a *AppState) openArticle(art model.RssArticle) {
	a.articleTitle.Set(art.Title)
	a.articleBody.Set("")
	a.articleSrc.Set(art.Link)
	a.articleOpen.Set(true)
	if strings.TrimSpace(art.Content) != "" {
		a.articleBody.Set(art.Content)
	}
	go func() {
		ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
		defer cancel()
		text, err := a.feeds.ParseContent(ctx, &art)
		_ = a.store.MarkArticleRead(art.Origin, art.Link, true)
		a.cx.Post(func() {
			if err == nil && strings.TrimSpace(text) != "" {
				a.articleBody.Set(text)
			}
			a.reloadRss()
		})
	}()
}

// ---------------------------------------------------------------------------
// settings

func (a *AppState) loadSettings() {
	if a.store == nil {
		return
	}
	raw := a.store.Value("appSettings", "")
	if raw != "" {
		if s, err := model.ParseAppSettings(raw); err == nil {
			a.settings.Set(s)
		}
	}
	if raw := a.store.Value("readConfig", ""); raw != "" {
		if cfg, err := model.ParseReadConfig(raw); err == nil {
			a.readConfig.Set(cfg)
		}
	}
}

func (a *AppState) saveSettings(s model.AppSettings) {
	a.settings.Set(s)
	if raw, err := s.JSON(); err == nil {
		_ = a.store.SetValue("appSettings", raw)
	}
}

func (a *AppState) saveReadConfig(cfg model.ReadConfig) {
	a.readConfig.Set(cfg)
	if raw, err := cfg.JSON(); err == nil {
		_ = a.store.SetValue("readConfig", raw)
	}
}

func itoa(n int) string {
	if n == 0 {
		return "0"
	}
	neg := n < 0
	if neg {
		n = -n
	}
	var buf [20]byte
	i := len(buf)
	for n > 0 {
		i--
		buf[i] = byte('0' + n%10)
		n /= 10
	}
	if neg {
		i--
		buf[i] = '-'
	}
	return string(buf[i:])
}
