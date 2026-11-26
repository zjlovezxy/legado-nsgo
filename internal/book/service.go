// Package book implements the reading pipeline: search, detail, table of
// contents, chapter text, local TXT books, and source debugging.
package book

import (
	"context"
	"errors"
	"fmt"
	neturl "net/url"
	"regexp"
	"strings"
	"sync"
	"time"

	"legado-nsgo/internal/model"
	"legado-nsgo/internal/netx"
	"legado-nsgo/internal/rule"
	"legado-nsgo/internal/store"
)

// Service is the single entry point the UI talks to.
type Service struct {
	Store    *store.Store
	Client   *netx.Client
	Analyzer *rule.Analyzer

	mu    sync.Mutex
	rates map[string]string
}

type cookieAdapter struct{ st *store.Store }

func (c cookieAdapter) LoadCookie(host string) string { return c.st.LoadCookie(host) }

func (c cookieAdapter) SaveCookie(host, cookie string) { _ = c.st.SaveCookie(host, cookie) }

// New wires the service against a store.
func New(st *store.Store) *Service {
	svc := &Service{
		Store:    st,
		Client:   netx.NewClient(cookieAdapter{st: st}),
		Analyzer: rule.NewAnalyzer(),
		rates:    map[string]string{},
	}
	svc.Analyzer.Ajax = svc.ajax
	return svc
}

// ajax backs java.ajax inside scripts (used by source URL rules).
func (s *Service) ajax(ctx context.Context, req rule.JSRequest) (string, error) {
	if ctx == nil {
		ctx = context.Background()
	}
	spec := netx.Spec{SourceKey: req.URL, Base: req.URL, CookieJar: true}
	resp, err := s.Client.Do(ctx, netx.Request{
		URL:           req.URL,
		Method:        req.Method,
		Body:          req.Body,
		Headers:       req.Headers,
		Charset:       req.Charset,
		SourceKey:     spec.SourceKey,
		DisableCookie: !spec.CookieJar,
	})
	if err != nil {
		return "", err
	}
	return resp.Body, nil
}

// Source returns a source by its URL.
func (s *Service) Source(url string) (*model.BookSource, error) {
	src, err := s.Store.Source(url)
	if err != nil {
		return nil, err
	}
	return &src, nil
}

func (s *Service) specFor(src *model.BookSource) netx.Spec {
	spec := netx.Spec{
		SourceKey:      src.BookSourceUrl,
		Base:           src.BookSourceUrl,
		HeaderJSON:     src.Header,
		ConcurrentRate: src.ConcurrentRate,
		CookieJar:      src.CookieJarEnabled(),
	}
	if src.ConcurrentRate != "" {
		s.mu.Lock()
		prev, seen := s.rates[src.BookSourceUrl]
		if !seen || prev != src.ConcurrentRate {
			s.rates[src.BookSourceUrl] = src.ConcurrentRate
		}
		s.mu.Unlock()
		if !seen || prev != src.ConcurrentRate {
			s.Client.SetRate(src.BookSourceUrl, src.ConcurrentRate)
		}
	}
	return spec
}

// ContextFor builds a rule context bound to a source.
func (s *Service) ContextFor(ctx context.Context, src *model.BookSource) *rule.Context {
	cx := rule.NewContext()
	cx.Ctx = ctx
	cx.SetSource(src)
	return cx
}

// FetchURL analyses a URL rule and fetches the resulting document.
func (s *Service) FetchURL(ctx context.Context, src *model.BookSource, cx *rule.Context, urlRule string) (*rule.Document, error) {
	if cx == nil {
		cx = s.ContextFor(ctx, src)
	}
	spec := netx.Spec{SourceKey: "", Base: "", CookieJar: true}
	if src != nil {
		spec = s.specFor(src)
	}
	req, err := s.Client.AnalyzeURL(s.Analyzer, cx, urlRule, spec)
	if err != nil {
		return nil, err
	}
	resp, err := s.Client.Do(ctx, req)
	if err != nil {
		return nil, err
	}
	if resp.Status >= 400 {
		return nil, fmt.Errorf("HTTP %d: %s", resp.Status, req.URL)
	}
	return s.DocumentFor(resp.Body, resp.URL), nil
}

// DocumentFor sniffs the payload and wraps it as HTML or JSON.
func (s *Service) DocumentFor(body, url string) *rule.Document {
	trimmed := strings.TrimSpace(body)
	if trimmed == "" {
		return rule.NewHTML(body, url)
	}
	if trimmed[0] == '{' || trimmed[0] == '[' {
		if doc := rule.NewJSON(body, url); doc != nil {
			return doc
		}
	}
	return rule.NewHTML(body, url)
}

// ---------------------------------------------------------------------------
// replacement rules / purification

var defaultNoise = []*regexp.Regexp{
	regexp.MustCompile(`(?i)^\s*(本章未完|请记住本站|最新章节|手机用户请|一秒记住|百度搜索|笔趣|69书吧|www\.[a-z0-9\-]+\.[a-z]{2,})\s*$`),
	regexp.MustCompile(`^\s*(上一章|下一章|返回目录|加入书签|投推荐票)\s*$`),
	regexp.MustCompile(`(?i)(https?://)?[a-z0-9\-]+\.(com|net|cn|org|cc|la|info|xyz|vip|top)/?`),
}

// ApplyReplace runs the user's replacement rules for a scope, ordered by
// their configured position.
func ApplyReplace(rules []model.ReplaceRule, scope int, text string) string {
	if text == "" {
		return ""
	}
	for _, r := range rules {
		if !r.IsEnabled || strings.TrimSpace(r.Pattern) == "" {
			continue
		}
		if r.Scope != 2 && r.Scope != scope {
			continue
		}
		if rp, err := regexp.Compile(r.Pattern); err == nil {
			text = rp.ReplaceAllString(text, r.Replacement)
		}
	}
	return text
}

// CleanContent normalises chapter text: trims lines, drops ad noise, keeps
// paragraph breaks.
func CleanContent(text string) string {
	text = strings.ReplaceAll(text, "\r\n", "\n")
	text = strings.ReplaceAll(text, "\r", "\n")
	text = strings.ReplaceAll(text, "\u00a0", " ")
	lines := strings.Split(text, "\n")
	out := make([]string, 0, len(lines))
	for _, line := range lines {
		line = strings.TrimSpace(line)
		if line == "" {
			continue
		}
		noise := false
		for _, re := range defaultNoise {
			if re.MatchString(line) {
				noise = true
				break
			}
		}
		if noise {
			continue
		}
		out = append(out, line)
	}
	return strings.Join(out, "\n")
}

// ReplaceRules loads persisted rules once per call site.
func (s *Service) ReplaceRules() []model.ReplaceRule {
	rules, err := s.Store.ReplaceRules()
	if err != nil {
		return nil
	}
	return rules
}

// ---------------------------------------------------------------------------
// helpers

func firstNonEmpty(values ...string) string {
	for _, v := range values {
		if strings.TrimSpace(v) != "" {
			return v
		}
	}
	return ""
}

// resolveAgainst turns a relative reference into an absolute URL.
func resolveAgainst(base, ref string) string {
	ref = strings.TrimSpace(ref)
	if ref == "" || strings.Contains(ref, "://") {
		return ref
	}
	bu, err := neturl.Parse(base)
	if err != nil || bu.Host == "" {
		return ref
	}
	ru, err := neturl.Parse(ref)
	if err != nil {
		return ref
	}
	return bu.ResolveReference(ru).String()
}

// stripTags removes residual HTML markup from an extracted field.
func stripTags(s string) string {
	if !strings.Contains(s, "<") {
		return s
	}
	re := regexp.MustCompile(`<[^>]*>`)
	return unescapeBasic(re.ReplaceAllString(s, ""))
}

func unescapeBasic(s string) string {
	r := strings.NewReplacer("&nbsp;", " ", "&amp;", "&", "&lt;", "<", "&gt;", ">", "&quot;", `"`, "&#39;", "'")
	return strings.TrimSpace(r.Replace(s))
}

// fetchWithRetry retries transient failures once.
func (s *Service) fetchWithRetry(ctx context.Context, src *model.BookSource, cx *rule.Context, urlRule string) (*rule.Document, error) {
	doc, err := s.FetchURL(ctx, src, cx, urlRule)
	if err == nil {
		return doc, nil
	}
	select {
	case <-ctx.Done():
		return nil, ctx.Err()
	case <-time.After(400 * time.Millisecond):
	}
	return s.FetchURL(ctx, src, cx, urlRule)
}

var errNoSource = errors.New("book: source not found")
