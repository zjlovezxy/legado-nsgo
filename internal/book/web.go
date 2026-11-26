package book

import (
	"context"
	"fmt"
	"strings"
	"time"

	"legado-nsgo/internal/model"
	"legado-nsgo/internal/rule"
)

// Search runs a source's search rule for one page.
func (s *Service) Search(ctx context.Context, src *model.BookSource, key string, page int) ([]model.SearchBook, error) {
	if src == nil {
		return nil, errNoSource
	}
	if strings.TrimSpace(src.SearchUrl) == "" {
		return nil, fmt.Errorf("源「%s」没有搜索规则", src.BookSourceName)
	}
	if page <= 0 {
		page = 1
	}
	cx := s.ContextFor(ctx, src)
	cx.Key = key
	cx.Page = page

	doc, err := s.fetchWithRetry(ctx, src, cx, src.SearchUrl)
	if err != nil {
		return nil, err
	}
	var sr model.SearchRule
	if src.RuleSearch != nil {
		sr = *src.RuleSearch
	}
	items := s.items(cx, doc, sr.BookList)
	out := make([]model.SearchBook, 0, len(items))
	seen := map[string]bool{}
	for _, item := range items {
		sb := model.SearchBook{Origin: src.BookSourceUrl, OriginName: src.BookSourceName}
		sb.Name = stripTags(s.text(cx, item, sr.Name))
		if sb.Name == "" {
			continue
		}
		sb.Author = stripTags(s.text(cx, item, sr.Author))
		sb.Kind = stripTags(s.text(cx, item, sr.Kind))
		sb.WordCount = stripTags(s.text(cx, item, sr.WordCount))
		sb.LatestChapterTitle = stripTags(s.text(cx, item, sr.LastChapter))
		sb.Intro = stripTags(s.text(cx, item, sr.Intro))
		sb.CoverUrl = s.text(cx, item, sr.CoverUrl)
		bookURL := s.text(cx, item, sr.BookUrl)
		if bookURL == "" {
			bookURL = item.String()
		}
		if bookURL == "" || strings.HasPrefix(bookURL, "javascript:") {
			continue
		}
		if seen[bookURL] {
			continue
		}
		seen[bookURL] = true
		sb.BookUrl = bookURL
		out = append(out, sb)
	}
	return out, nil
}

// SearchAll queries every enabled source concurrently and merges results.
func (s *Service) SearchAll(ctx context.Context, keyword string, page int, onSource func(name string, results []model.SearchBook, err error)) ([]model.SearchBook, error) {
	sources, err := s.Store.EnabledSources()
	if err != nil {
		return nil, err
	}
	type result struct {
		books []model.SearchBook
		err   error
	}
	ch := make(chan result, len(sources))
	sem := make(chan struct{}, 6)
	for i := range sources {
		src := &sources[i]
		if strings.TrimSpace(src.SearchUrl) == "" {
			continue
		}
		go func() {
			sem <- struct{}{}
			defer func() { <-sem }()
			sctx, cancel := context.WithTimeout(ctx, 25*time.Second)
			defer cancel()
			books, err := s.Search(sctx, src, keyword, page)
			if onSource != nil {
				onSource(src.BookSourceName, books, err)
			}
			ch <- result{books: books, err: err}
		}()
	}
	var all []model.SearchBook
	var firstErr error
	for i := 0; i < len(sources); i++ {
		select {
		case <-ctx.Done():
			return all, ctx.Err()
		case r := <-ch:
			if r.err != nil && firstErr == nil {
				firstErr = r.err
			}
			all = append(all, r.books...)
		}
	}
	if len(all) == 0 && firstErr != nil {
		return nil, firstErr
	}
	return all, nil
}

// Explore loads one explore category page.
func (s *Service) Explore(ctx context.Context, src *model.BookSource, urlRule string, page int) ([]model.SearchBook, error) {
	if src == nil {
		return nil, errNoSource
	}
	if page <= 0 {
		page = 1
	}
	cx := s.ContextFor(ctx, src)
	cx.Page = page
	doc, err := s.fetchWithRetry(ctx, src, cx, urlRule)
	if err != nil {
		return nil, err
	}
	var er model.ExploreRule
	if src.RuleExplore != nil {
		er = *src.RuleExplore
	}
	items := s.items(cx, doc, er.BookList)
	out := make([]model.SearchBook, 0, len(items))
	seen := map[string]bool{}
	for _, item := range items {
		sb := model.SearchBook{Origin: src.BookSourceUrl, OriginName: src.BookSourceName}
		sb.Name = stripTags(s.text(cx, item, er.Name))
		if sb.Name == "" {
			continue
		}
		sb.Author = stripTags(s.text(cx, item, er.Author))
		sb.Kind = stripTags(s.text(cx, item, er.Kind))
		sb.WordCount = stripTags(s.text(cx, item, er.WordCount))
		sb.LatestChapterTitle = stripTags(s.text(cx, item, er.LastChapter))
		sb.Intro = stripTags(s.text(cx, item, er.Intro))
		sb.CoverUrl = s.text(cx, item, er.CoverUrl)
		bookURL := s.text(cx, item, er.BookUrl)
		if bookURL == "" {
			bookURL = item.String()
		}
		if bookURL == "" || seen[bookURL] {
			continue
		}
		seen[bookURL] = true
		sb.BookUrl = bookURL
		out = append(out, sb)
	}
	return out, nil
}

// ExploreCategories decodes a source's exploreUrl into menu entries.
func (s *Service) ExploreCategories(src *model.BookSource) []model.ExploreCategory {
	if src == nil || strings.TrimSpace(src.ExploreUrl) == "" {
		return nil
	}
	cx := s.ContextFor(context.Background(), src)
	raw := s.Analyzer.InterpolateString(cx, src.ExploreUrl)
	raw = strings.TrimSpace(raw)
	if !strings.HasPrefix(raw, "[") {
		return []model.ExploreCategory{{Title: "发现", Url: raw}}
	}
	return rule.ParseExploreCategories(raw)
}

// Detail fills a book from its detail page.
func (s *Service) Detail(ctx context.Context, b *model.Book) error {
	src, err := s.Source(b.Origin)
	if err != nil {
		return fmt.Errorf("源不存在: %w", err)
	}
	cx := s.ContextFor(ctx, src)
	cx.SetBook(b)
	cx.BaseURL = b.BookUrl
	if src.RuleBookInfo != nil && strings.TrimSpace(src.RuleBookInfo.Init) != "" {
		_ = s.Analyzer.InterpolateString(cx, src.RuleBookInfo.Init)
	}
	doc, err := s.fetchWithRetry(ctx, src, cx, b.BookUrl)
	if err != nil {
		return err
	}
	r := model.BookInfoRule{}
	if src.RuleBookInfo != nil {
		r = *src.RuleBookInfo
	}
	setIf := func(dst *string, ruleStr string) {
		if v := stripTags(s.text(cx, doc.Root(), ruleStr)); v != "" {
			*dst = v
		}
	}
	setIf(&b.Name, r.Name)
	setIf(&b.Author, r.Author)
	setIf(&b.Kind, r.Kind)
	setIf(&b.WordCount, r.WordCount)
	setIf(&b.LatestChapterTitle, r.LastChapter)
	setIf(&b.Intro, r.Intro)
	if v := s.text(cx, doc.Root(), r.CoverUrl); v != "" {
		b.CoverUrl = v
	}
	if v := s.text(cx, doc.Root(), r.TocUrl); v != "" {
		b.TocUrl = resolveAgainst(b.BookUrl, v)
	}
	if b.TocUrl == "" {
		b.TocUrl = b.BookUrl
	}
	b.OriginName = src.BookSourceName
	b.LastCheckTime = time.Now().UnixMilli()
	b.CanUpdate = true
	return nil
}

// Toc downloads and parses the table of contents.
func (s *Service) Toc(ctx context.Context, b *model.Book) ([]model.BookChapter, error) {
	src, err := s.Source(b.Origin)
	if err != nil {
		return nil, fmt.Errorf("源不存在: %w", err)
	}
	tocURL := b.TocUrl
	if tocURL == "" {
		tocURL = b.BookUrl
	}
	var tr model.TocRule
	if src.RuleToc != nil {
		tr = *src.RuleToc
	}
	cx := s.ContextFor(ctx, src)
	cx.SetBook(b)
	cx.BaseURL = tocURL
	if tr.PreUpdateJs != "" {
		_, _ = s.Analyzer.EvalJSString(cx, tr.PreUpdateJs)
	}
	doc, err := s.fetchWithRetry(ctx, src, cx, tocURL)
	if err != nil {
		return nil, err
	}
	if tr.BaseUrl != "" {
		if v := s.text(cx, doc.Root(), tr.BaseUrl); v != "" {
			cx.BaseURL = v
		}
	}
	chapters := s.parseChapters(cx, doc, tr, b.BookUrl)

	// Paginated TOCs: follow nextTocUrl for at most 50 pages.
	next := ""
	if tr.NextTocUrl != "" {
		next = s.text(cx, doc.Root(), tr.NextTocUrl)
	}
	for page := 0; next != "" && page < 50; page++ {
		nd, err := s.FetchURL(ctx, src, cx, next)
		if err != nil {
			break
		}
		more := s.parseChapters(cx, nd, tr, b.BookUrl)
		if len(more) == 0 {
			break
		}
		chapters = append(chapters, more...)
		next = s.text(cx, nd.Root(), tr.NextTocUrl)
	}
	for i := range chapters {
		chapters[i].Index = i
	}
	if len(chapters) == 0 {
		return nil, fmt.Errorf("目录解析为空: %s", src.BookSourceName)
	}
	b.TotalChapterNum = len(chapters)
	if last := chapters[len(chapters)-1]; last.Title != "" {
		b.LatestChapterTitle = last.Title
	}
	return chapters, nil
}

func (s *Service) parseChapters(cx *rule.Context, doc *rule.Document, tr model.TocRule, bookURL string) []model.BookChapter {
	items := s.items(cx, doc, tr.ChapterList)
	out := make([]model.BookChapter, 0, len(items))
	for _, item := range items {
		ch := model.BookChapter{BookUrl: bookURL, BaseUrl: cx.BaseURL}
		ch.Title = stripTags(s.text(cx, item, tr.ChapterName))
		ch.Url = s.text(cx, item, tr.ChapterUrl)
		if tr.FormatJs != "" {
			ch.Title = strings.TrimSpace(s.Analyzer.InterpolateString(cx, tr.FormatJs))
		}
		if tr.IsVolume != "" {
			if v := s.text(cx, item, tr.IsVolume); strings.Contains(strings.ToLower(v), "true") {
				ch.IsVolume = true
			}
		}
		if ch.Title == "" && ch.Url == "" {
			continue
		}
		if ch.Url == "" {
			ch.Url = cx.BaseURL
		}
		out = append(out, ch)
	}
	return out
}

// Content loads one chapter's text, using the cache when available.
func (s *Service) Content(ctx context.Context, b *model.Book, ch *model.BookChapter, forceRefresh bool) (string, error) {
	if b.Type != model.BookTypeText || strings.HasPrefix(b.Origin, "local") {
		return s.LocalContent(b, ch)
	}
	if !forceRefresh {
		if cached, ok := s.Store.ChapterCache(b.BookUrl, ch.Index); ok && strings.TrimSpace(cached) != "" {
			return cached, nil
		}
	}
	src, err := s.Source(b.Origin)
	if err != nil {
		return "", fmt.Errorf("源不存在: %w", err)
	}
	var cr model.ContentRule
	if src.RuleContent != nil {
		cr = *src.RuleContent
	}
	cx := s.ContextFor(ctx, src)
	cx.SetBook(b)
	cx.SetChapter(ch)
	cx.BaseURL = firstNonEmpty(ch.BaseUrl, ch.Url)
	url := firstNonEmpty(ch.Url, b.BookUrl)
	doc, err := s.fetchWithRetry(ctx, src, cx, url)
	if err != nil {
		return "", err
	}
	if cr.WebJs != "" {
		_, _ = s.Analyzer.EvalJSString(cx, cr.WebJs)
	}
	text, _ := s.Analyzer.String(cx, doc, cr.Content)
	for i := 0; i < 5 && cr.NextContentUrl != ""; i++ {
		next := s.text(cx, doc.Root(), cr.NextContentUrl)
		if next == "" || next == url {
			break
		}
		nd, err := s.FetchURL(ctx, src, cx, next)
		if err != nil {
			break
		}
		more, _ := s.Analyzer.String(cx, nd, cr.Content)
		if strings.TrimSpace(more) == "" {
			break
		}
		text += "\n" + more
		doc, url = nd, next
	}
	if cr.ReplaceRegex != "" {
		text = rule.ReplaceText(text, cr.ReplaceRegex)
	}
	text = CleanContent(text)
	text = ApplyReplace(s.ReplaceRules(), 0, text)
	if strings.TrimSpace(text) == "" {
		return "", fmt.Errorf("正文为空: %s", ch.Title)
	}
	_ = s.Store.SaveChapterCache(b.BookUrl, ch.Index, text)
	return text, nil
}

// items splits a listing rule into per-item documents.
func (s *Service) items(cx *rule.Context, doc *rule.Document, listRule string) []rule.Value {
	if strings.TrimSpace(listRule) == "" {
		return []rule.Value{doc.Root()}
	}
	vals, err := s.Analyzer.AnalyzeWithin(cx, doc, nil, listRule)
	if err != nil {
		return nil
	}
	return vals
}

// text evaluates one field rule relative to an item (or the document).
func (s *Service) text(cx *rule.Context, item rule.Value, ruleStr string) string {
	if strings.TrimSpace(ruleStr) == "" {
		return ""
	}
	vals, err := s.Analyzer.AnalyzeValue(cx, item, ruleStr)
	if err != nil || len(vals) == 0 {
		return ""
	}
	parts := make([]string, 0, len(vals))
	for _, v := range vals {
		if sv := strings.TrimSpace(v.String()); sv != "" {
			parts = append(parts, sv)
		}
	}
	return strings.Join(parts, "\n")
}

// ResolveSearchURL turns a source's search URL rule into a concrete request URL
// for the given context, without fetching it. Used by the source debugger.
func (s *Service) ResolveSearchURL(ctx context.Context, src *model.BookSource, cx *rule.Context) (string, error) {
	if src == nil {
		return "", errNoSource
	}
	req, err := s.Client.AnalyzeURL(s.Analyzer, cx, src.SearchUrl, s.specFor(src))
	if err != nil {
		return "", err
	}
	return req.URL, nil
}
