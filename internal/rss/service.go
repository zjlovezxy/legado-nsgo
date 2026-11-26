// Package rss implements subscription sources: rule based feeds plus plain
// RSS/Atom parsing.
package rss

import (
	"context"
	"encoding/xml"
	"fmt"
	"strconv"
	"strings"
	"time"

	"legado-nsgo/internal/book"
	"legado-nsgo/internal/model"
	"legado-nsgo/internal/netx"
	"legado-nsgo/internal/rule"
	"legado-nsgo/internal/store"
)

// Service fetches and stores subscription articles.
type Service struct {
	Store    *store.Store
	Books    *book.Service
	Analyzer *rule.Analyzer
}

// New wires the RSS service to the shared book service (for HTTP + rules).
func New(b *book.Service) *Service {
	return &Service{Store: b.Store, Books: b, Analyzer: b.Analyzer}
}

// Refresh pulls a source's first page and stores new articles.
func (s *Service) Refresh(ctx context.Context, src model.RssSource) (int, error) {
	url := strings.TrimSpace(src.SortUrl)
	if url == "" {
		url = src.SourceUrl
	}
	spec := netx.Spec{SourceKey: src.SourceUrl, Base: src.SourceUrl, HeaderJSON: src.Header, CookieJar: true}
	if src.ConcurrentRate != "" {
		s.Books.Client.SetRate(src.SourceUrl, src.ConcurrentRate)
	}
	cx := rule.NewContext()
	cx.Ctx = ctx
	cx.BaseURL = src.SourceUrl
	cx.Key = url

	doc, articles, err := s.fetch(ctx, src, cx, url, spec)
	if err != nil {
		return 0, err
	}
	if doc != nil {
		articles = s.parseArticles(src, cx, doc, url)
	}

	// Follow pagination for at most 5 pages.
	next := ""
	if src.RuleNextPage != "" {
		next, _ = s.analyzerText(src, cx, doc, src.RuleNextPage)
	}
	for page := 0; next != "" && page < 5; page++ {
		nd, _, err := s.fetch(ctx, src, cx, next, spec)
		if err != nil || nd == nil {
			break
		}
		more := s.parseArticles(src, cx, nd, next)
		if len(more) == 0 {
			break
		}
		articles = append(articles, more...)
		next, _ = s.analyzerText(src, cx, nd, src.RuleNextPage)
	}
	if len(articles) == 0 {
		return 0, fmt.Errorf("订阅源「%s」没有解析到文章", src.SourceName)
	}
	n, err := s.Store.SaveArticles(articles)
	if err != nil {
		return 0, err
	}
	_ = s.Store.UpdateRssSourceTime(src.SourceUrl, time.Now().UnixMilli())
	return n, nil
}

// RefreshAll refreshes every enabled source, reporting per-source results.
func (s *Service) RefreshAll(ctx context.Context, onDone func(src model.RssSource, added int, err error)) int {
	sources, err := s.Store.RssSources()
	if err != nil {
		return 0
	}
	total := 0
	for _, src := range sources {
		if !src.Enabled {
			continue
		}
		sctx, cancel := context.WithTimeout(ctx, 30*time.Second)
		added, err := s.Refresh(sctx, src)
		cancel()
		if onDone != nil {
			onDone(src, added, err)
		}
		if err == nil {
			total += added
		}
	}
	return total
}

// ParseContent downloads the full text of one article when the rules allow.
func (s *Service) ParseContent(ctx context.Context, article *model.RssArticle) (string, error) {
	if strings.TrimSpace(article.Content) != "" {
		return rule.HTMLToText(article.Content), nil
	}
	src, err := s.Store.RssSource(article.Origin)
	if err != nil {
		return "", err
	}
	if strings.TrimSpace(src.RuleContent) == "" || strings.TrimSpace(article.Link) == "" {
		return rule.HTMLToText(article.Description), nil
	}
	spec := netx.Spec{SourceKey: src.SourceUrl, Base: src.SourceUrl, HeaderJSON: src.Header, CookieJar: true}
	cx := rule.NewContext()
	cx.Ctx = ctx
	cx.BaseURL = article.Link
	cx.Key = article.Link
	doc, _, err := s.fetch(ctx, src, cx, article.Link, spec)
	if err != nil {
		return "", err
	}
	if doc == nil {
		return rule.HTMLToText(article.Description), nil
	}
	text, _ := s.analyzerText(src, cx, doc, src.RuleContent)
	text = book.CleanContent(text)
	if text == "" {
		return rule.HTMLToText(article.Description), nil
	}
	article.Content = text
	_, _ = s.Store.SaveArticles([]model.RssArticle{*article})
	return text, nil
}

// fetch returns either a parsed document (rule sources) or the articles of a
// plain RSS/Atom feed when the source has no article rule.
func (s *Service) fetch(ctx context.Context, src model.RssSource, cx *rule.Context, url string, spec netx.Spec) (*rule.Document, []model.RssArticle, error) {
	req, err := s.Books.Client.AnalyzeURL(s.Analyzer, cx, url, spec)
	if err != nil {
		return nil, nil, err
	}
	resp, err := s.Books.Client.Do(ctx, req)
	if err != nil {
		return nil, nil, err
	}
	if resp.Status >= 400 {
		return nil, nil, fmt.Errorf("HTTP %d", resp.Status)
	}
	if strings.TrimSpace(src.RuleArticles) == "" {
		if arts := ParseFeed(resp.Body, src.SourceUrl, src.SourceName, url); len(arts) > 0 {
			return nil, arts, nil
		}
	}
	return s.Books.DocumentFor(resp.Body, resp.URL), nil, nil
}

func (s *Service) parseArticles(src model.RssSource, cx *rule.Context, doc *rule.Document, pageURL string) []model.RssArticle {
	if strings.TrimSpace(src.RuleArticles) == "" {
		// Plain feed: handled in fetch; refetch lazily here for pagination.
		return nil
	}
	roots, err := s.Analyzer.AnalyzeWithin(cx, doc, nil, src.RuleArticles)
	if err != nil {
		return nil
	}
	out := make([]model.RssArticle, 0, len(roots))
	for _, root := range roots {
		a := model.RssArticle{Origin: src.SourceUrl, Sort: pageURL}
		get := func(ruleStr string) string {
			if strings.TrimSpace(ruleStr) == "" {
				return ""
			}
			return strings.TrimSpace(s.Analyzer.StringValue(cx, root, ruleStr))
		}
		a.Title = get(src.RuleTitle)
		if a.Title == "" {
			continue
		}
		a.Link = get(src.RuleLink)
		if a.Link == "" {
			a.Link = root.String()
		}
		a.Description = get(src.RuleDescription)
		a.Image = get(src.RuleImage)
		a.Author = get(src.RuleAuthor)
		a.Category = get(src.RuleCategory)
		a.Content = ""
		if pub := get(src.RulePubDate); pub != "" {
			a.PubDate = parseDate(pub)
		}
		out = append(out, a)
	}
	return out
}

func (s *Service) analyzerText(src model.RssSource, cx *rule.Context, doc *rule.Document, ruleStr string) (string, error) {
	vals, err := s.Analyzer.AnalyzeWithin(cx, doc, nil, ruleStr)
	if err != nil || len(vals) == 0 {
		return "", err
	}
	return strings.TrimSpace(vals[0].String()), nil
}

// ---------------------------------------------------------------------------
// plain RSS / Atom

type feedXML struct {
	XMLName xml.Name
	Channel struct {
		Title string     `xml:"title"`
		Items []feedItem `xml:"item"`
	} `xml:"channel"`
	Entries []feedItem `xml:"entry"`
}

type feedItem struct {
	Title   string `xml:"title"`
	Link    string `xml:"link"`
	Href    string `xml:"href,attr"`
	Desc    string `xml:"description"`
	Summary string `xml:"summary"`
	Content string `xml:"content"`
	PubDate string `xml:"pubDate"`
	Updated string `xml:"updated"`
	Pub     string `xml:"published"`
	GUID    string `xml:"guid"`
	Author  string `xml:"author>name"`
	Cat     string `xml:"category"`
	Encl    struct {
		URL string `xml:"url,attr"`
	} `xml:"enclosure"`
}

// ParseFeed decodes an RSS 2.0 or Atom document.
func ParseFeed(body, origin, originName, sort string) []model.RssArticle {
	var f feedXML
	if err := xml.Unmarshal([]byte(strings.TrimSpace(body)), &f); err != nil {
		return nil
	}
	items := f.Channel.Items
	if len(items) == 0 {
		items = f.Entries
	}
	out := make([]model.RssArticle, 0, len(items))
	for _, it := range items {
		link := strings.TrimSpace(it.Link)
		if link == "" {
			link = strings.TrimSpace(it.Href)
		}
		if link == "" {
			link = strings.TrimSpace(it.GUID)
		}
		title := strings.TrimSpace(it.Title)
		if title == "" && link == "" {
			continue
		}
		a := model.RssArticle{
			Origin:      origin,
			Sort:        sort,
			Title:       title,
			Link:        link,
			Description: firstNonEmpty(it.Desc, it.Summary, it.Content),
			Author:      strings.TrimSpace(it.Author),
			Category:    strings.TrimSpace(it.Cat),
			Image:       strings.TrimSpace(it.Encl.URL),
		}
		a.PubDate = parseDate(firstNonEmpty(it.PubDate, it.Pub, it.Updated))
		out = append(out, a)
	}
	return out
}

var dateLayouts = []string{
	time.RFC1123Z, time.RFC1123, time.RFC822Z, time.RFC822,
	"Mon, 2 Jan 2006 15:04:05 -0700", "2006-01-02 15:04:05",
	"2006-01-02T15:04:05Z07:00", "2006-01-02", "2006/01/02 15:04",
	"2006年01月02日 15:04", "2006年01月02日", "01-02 15:04",
}

func parseDate(s string) int64 {
	s = strings.TrimSpace(s)
	if s == "" {
		return 0
	}
	if n, err := strconv.ParseInt(s, 10, 64); err == nil {
		if n > 1e12 {
			return n
		}
		if n > 1e9 {
			return n * 1000
		}
	}
	for _, layout := range dateLayouts {
		if t, err := time.Parse(layout, s); err == nil {
			if t.Year() < 1971 {
				t = t.AddDate(time.Now().Year()-t.Year(), 0, 0)
			}
			return t.UnixMilli()
		}
	}
	return 0
}

func firstNonEmpty(vals ...string) string {
	for _, v := range vals {
		if strings.TrimSpace(v) != "" {
			return v
		}
	}
	return ""
}
