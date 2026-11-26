// Package netx is the HTTP layer: cookie carrying, charset sniffing,
// per-source rate limiting, and Legado URL rule analysis.
package netx

import (
	"bytes"
	"compress/gzip"
	"context"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"strings"
	"sync"
	"time"

	"golang.org/x/text/encoding/simplifiedchinese"
	"golang.org/x/text/encoding/traditionalchinese"
	"golang.org/x/text/transform"
)

// DefaultUA is a mobile browser string; many Chinese book sites only serve
// their mobile layout (and sometimes a different charset) without it.
const DefaultUA = "Mozilla/5.0 (Linux; U; Android 13; zh-cn; Pixel 7 Build/TQ3A) AppleWebKit/537.36 " +
	"(KHTML, like Gecko) Version/4.0 Chrome/120.0.0.0 Mobile Safari/537.36"

// CookieProvider persists cookies per host.
type CookieProvider interface {
	LoadCookie(host string) string
	SaveCookie(host, cookie string)
}

// Request is one fetch, already analysed from a source rule.
type Request struct {
	URL     string
	Method  string
	Body    string
	Headers map[string]string
	Charset string
	// SourceKey scopes the rate limiter.
	SourceKey string
	// DisableCookie skips the cookie jar when the source opts out.
	DisableCookie bool
}

// Response is a decoded fetch result.
type Response struct {
	URL    string
	Status int
	Body   string
	Raw    []byte
	Header http.Header
}

// Client is a shared HTTP client for every source.
type Client struct {
	hc   *http.Client
	jar  CookieProvider
	mu   sync.Mutex
	last map[string]time.Time
	rate map[string]rateSpec
}

type rateSpec struct {
	count   int
	perEach time.Duration
}

// NewClient builds a client. jar may be nil.
func NewClient(jar CookieProvider) *Client {
	tr := &http.Transport{
		Proxy:                 http.ProxyFromEnvironment,
		MaxIdleConns:          64,
		MaxIdleConnsPerHost:   8,
		IdleConnTimeout:       60 * time.Second,
		TLSHandshakeTimeout:   15 * time.Second,
		ExpectContinueTimeout: 2 * time.Second,
	}
	return &Client{
		hc:   &http.Client{Transport: tr, Timeout: 45 * time.Second},
		jar:  jar,
		last: map[string]time.Time{},
		rate: map[string]rateSpec{},
	}
}

// SetRate configures the per-source throttle from a Legado concurrentRate
// string such as "1/1000" (one request per 1000 ms) or "0" (unlimited).
func (c *Client) SetRate(sourceKey, spec string) {
	spec = strings.TrimSpace(spec)
	if sourceKey == "" {
		return
	}
	c.mu.Lock()
	defer c.mu.Unlock()
	if spec == "" || spec == "0" {
		delete(c.rate, sourceKey)
		return
	}
	parts := strings.SplitN(spec, "/", 2)
	var count int
	var ms int
	if len(parts) == 2 {
		_, _ = fmt.Sscanf(parts[0], "%d", &count)
		_, _ = fmt.Sscanf(parts[1], "%d", &ms)
	} else {
		_, _ = fmt.Sscanf(spec, "%d", &ms)
		count = 1
	}
	if count < 1 || ms < 0 {
		return
	}
	c.rate[sourceKey] = rateSpec{count: count, perEach: time.Duration(ms) * time.Millisecond}
}

func (c *Client) waitRate(ctx context.Context, sourceKey string) error {
	if sourceKey == "" {
		return nil
	}
	c.mu.Lock()
	spec, ok := c.rate[sourceKey]
	last := c.last[sourceKey]
	c.mu.Unlock()
	if !ok {
		return nil
	}
	gap := spec.perEach / time.Duration(spec.count)
	if gap <= 0 {
		return nil
	}
	if wait := time.Until(last.Add(gap)); wait > 0 {
		select {
		case <-ctx.Done():
			return ctx.Err()
		case <-time.After(wait):
		}
	}
	c.mu.Lock()
	c.last[sourceKey] = time.Now()
	c.mu.Unlock()
	return nil
}

// Do performs the request and decodes the body.
func (c *Client) Do(ctx context.Context, req Request) (*Response, error) {
	if err := c.waitRate(ctx, req.SourceKey); err != nil {
		return nil, err
	}
	method := strings.ToUpper(strings.TrimSpace(req.Method))
	if method == "" {
		method = http.MethodGet
	}
	var body io.Reader
	if req.Body != "" && method != http.MethodGet {
		body = strings.NewReader(req.Body)
	}
	u := strings.TrimSpace(req.URL)
	if u == "" {
		return nil, fmt.Errorf("netx: empty url")
	}
	if !strings.Contains(u, "://") {
		u = "https://" + u
	}
	hr, err := http.NewRequestWithContext(ctx, method, u, body)
	if err != nil {
		return nil, err
	}
	hr.Header.Set("User-Agent", DefaultUA)
	hr.Header.Set("Accept", "text/html,application/xhtml+xml,application/xml;q=0.9,*/*;q=0.8")
	hr.Header.Set("Accept-Language", "zh-CN,zh;q=0.9,en;q=0.8")
	if method != http.MethodGet && req.Body != "" {
		if ct, ok := req.Headers["Content-Type"]; !ok || ct == "" {
			hr.Header.Set("Content-Type", "application/x-www-form-urlencoded; charset=UTF-8")
		}
	}
	for k, v := range req.Headers {
		if strings.EqualFold(k, "Host") {
			hr.Host = v
			continue
		}
		hr.Header.Set(k, v)
	}
	if !req.DisableCookie && c.jar != nil {
		host := hostOf(u)
		if ck := c.jar.LoadCookie(host); ck != "" {
			if existing := hr.Header.Get("Cookie"); existing != "" {
				hr.Header.Set("Cookie", existing+"; "+ck)
			} else {
				hr.Header.Set("Cookie", ck)
			}
		}
	}

	resp, err := c.hc.Do(hr)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()

	if !req.DisableCookie && c.jar != nil {
		if setCookies := resp.Header.Values("Set-Cookie"); len(setCookies) > 0 {
			host := hostOf(u)
			merged := mergeCookieStrings(c.jar.LoadCookie(host), resp.Cookies())
			if merged != "" {
				c.jar.SaveCookie(host, merged)
			}
		}
	}

	var reader io.Reader = resp.Body
	if strings.EqualFold(resp.Header.Get("Content-Encoding"), "gzip") {
		if gz, err := gzip.NewReader(resp.Body); err == nil {
			defer gz.Close()
			reader = gz
		}
	}
	raw, err := io.ReadAll(io.LimitReader(reader, 32<<20))
	if err != nil {
		return nil, err
	}
	text := Decode(raw, resp.Header.Get("Content-Type"), req.Charset)
	return &Response{
		URL:    resp.Request.URL.String(),
		Status: resp.StatusCode,
		Body:   text,
		Raw:    raw,
		Header: resp.Header,
	}, nil
}

// Get is a convenience wrapper.
func (c *Client) Get(ctx context.Context, rawURL string) (string, error) {
	resp, err := c.Do(ctx, Request{URL: rawURL})
	if err != nil {
		return "", err
	}
	return resp.Body, nil
}

func hostOf(rawURL string) string {
	u, err := url.Parse(rawURL)
	if err != nil {
		return rawURL
	}
	return strings.ToLower(u.Host)
}

func mergeCookieStrings(existing string, fresh []*http.Cookie) string {
	jar := map[string]string{}
	order := []string{}
	add := func(name, value string) {
		if _, ok := jar[name]; !ok {
			order = append(order, name)
		}
		jar[name] = value
	}
	for _, part := range strings.Split(existing, ";") {
		part = strings.TrimSpace(part)
		if part == "" {
			continue
		}
		kv := strings.SplitN(part, "=", 2)
		if len(kv) == 2 {
			add(kv[0], kv[1])
		}
	}
	for _, ck := range fresh {
		if ck.MaxAge < 0 {
			delete(jar, ck.Name)
			continue
		}
		add(ck.Name, ck.Value)
	}
	parts := make([]string, 0, len(order))
	for _, name := range order {
		if v, ok := jar[name]; ok {
			parts = append(parts, name+"="+v)
		}
	}
	return strings.Join(parts, "; ")
}

// Decode converts a raw body to UTF-8 using the declared charset, the
// Content-Type header, a meta tag, or GB18030 as the last resort.
func Decode(raw []byte, contentType, declared string) string {
	if len(raw) == 0 {
		return ""
	}
	cs := normalizeCharset(declared)
	if cs == "" {
		cs = charsetFromContentType(contentType)
	}
	if cs == "" {
		cs = sniffMetaCharset(raw)
	}
	if cs == "" || cs == "utf-8" {
		return string(raw)
	}
	switch cs {
	case "gbk", "gb2312", "gb18030", "gb_2312-80":
		out, err := transformBytes(raw, simplifiedchinese.GB18030.NewDecoder())
		if err == nil {
			return out
		}
	case "big5", "big-5":
		out, err := transformBytes(raw, traditionalchinese.Big5.NewDecoder())
		if err == nil {
			return out
		}
	}
	return string(raw)
}

func transformBytes(raw []byte, t transform.Transformer) (string, error) {
	out, _, err := transform.Bytes(t, raw)
	if err != nil {
		return "", err
	}
	return string(out), nil
}

func normalizeCharset(cs string) string {
	cs = strings.ToLower(strings.TrimSpace(cs))
	cs = strings.Trim(cs, "\"'")
	switch cs {
	case "utf8":
		return "utf-8"
	case "gb2312", "gb_2312", "gb2312-80", "gbk":
		return "gb18030"
	}
	return cs
}

func charsetFromContentType(ct string) string {
	lower := strings.ToLower(ct)
	if i := strings.Index(lower, "charset="); i >= 0 {
		v := lower[i+len("charset="):]
		if j := strings.IndexAny(v, ";, \t"); j >= 0 {
			v = v[:j]
		}
		return normalizeCharset(v)
	}
	return ""
}

func sniffMetaCharset(raw []byte) string {
	head := raw
	if len(head) > 4096 {
		head = head[:4096]
	}
	lower := bytes.ToLower(head)
	if i := bytes.Index(lower, []byte("charset=")); i >= 0 {
		v := lower[i+len("charset="):]
		v = bytes.TrimLeft(v, "\"' ")
		end := 0
		for end < len(v) && (v[end] == '-' || v[end] == '_' || (v[end] >= '0' && v[end] <= '9') || (v[end] >= 'a' && v[end] <= 'z')) {
			end++
		}
		if end > 0 {
			return normalizeCharset(string(v[:end]))
		}
	}
	return ""
}
