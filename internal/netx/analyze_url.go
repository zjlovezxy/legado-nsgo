package netx

import (
	"encoding/json"
	"fmt"
	"net/url"
	"strconv"
	"strings"

	"legado-nsgo/internal/rule"
)

// Spec is the per-source request configuration.
type Spec struct {
	// SourceKey scopes cookies/rate limiting (usually the source URL).
	SourceKey string
	// Base is the absolute base used to resolve relative rules.
	Base string
	// HeaderJSON is the source's `header` field: a JSON object of headers.
	HeaderJSON string
	// Charset is the source's declared charset.
	Charset string
	// ConcurrentRate is the source's throttle spec.
	ConcurrentRate string
	// CookieJar enables cookie carrying (sources may opt out).
	CookieJar bool
}

type urlOptions struct {
	Method  string            `json:"method"`
	Body    string            `json:"body"`
	Headers map[string]string `json:"headers"`
	Charset string            `json:"charset"`
	WebView bool              `json:"webView"`
	WebJs   string            `json:"webJs"`
	Retry   int               `json:"retry"`
}

// AnalyzeURL turns a Legado URL rule into a concrete Request.
func (c *Client) AnalyzeURL(a *rule.Analyzer, cx *rule.Context, rawRule string, spec Spec) (Request, error) {
	rawRule = strings.TrimSpace(rawRule)
	if rawRule == "" {
		return Request{}, fmt.Errorf("netx: empty url rule")
	}
	if cx == nil {
		cx = rule.NewContext()
	}
	if cx.BaseURL == "" {
		cx.BaseURL = spec.Base
	}

	var opts urlOptions
	var target string

	lower := strings.ToLower(rawRule)
	if strings.HasPrefix(lower, "@js:") || strings.HasPrefix(lower, "<js>") {
		code := rawRule
		if strings.HasPrefix(lower, "@js:") {
			code = rawRule[len("@js:"):]
		} else {
			code = strings.TrimSuffix(strings.TrimPrefix(rawRule, "<js>"), "</js>")
		}
		out, err := a.EvalJSString(cx, code)
		if err != nil {
			return Request{}, err
		}
		target = strings.TrimSpace(out)
		if strings.HasPrefix(target, "{") {
			var obj struct {
				URL     string            `json:"url"`
				Method  string            `json:"method"`
				Body    string            `json:"body"`
				Headers map[string]string `json:"headers"`
				Charset string            `json:"charset"`
			}
			if err := json.Unmarshal([]byte(target), &obj); err == nil && obj.URL != "" {
				opts.Method, opts.Body, opts.Headers, opts.Charset = obj.Method, obj.Body, obj.Headers, obj.Charset
				target = obj.URL
			}
		} else if strings.HasPrefix(target, "[") {
			var arr []string
			if err := json.Unmarshal([]byte(target), &arr); err == nil && len(arr) > 0 {
				target = arr[0]
				if len(arr) > 1 {
					opts.Method = arr[1]
				}
				if len(arr) > 2 {
					opts.Body = arr[2]
				}
			}
		}
	} else {
		target = rawRule
		// A trailing ,{...} object carries method/body/headers.
		if i := findOptionsJSON(target); i > 0 {
			var o urlOptions
			if err := json.Unmarshal([]byte(target[i:]), &o); err == nil {
				opts = o
				target = target[:i]
			}
		}
		target = interpolateURL(a, cx, target)
	}

	target = strings.TrimSpace(target)
	if target == "" {
		return Request{}, fmt.Errorf("netx: url rule produced empty url")
	}
	if !strings.Contains(target, "://") {
		base := spec.Base
		if cx.BaseURL != "" {
			base = cx.BaseURL
		}
		if b, err := url.Parse(base); err == nil && b.Host != "" {
			if ref, err := url.Parse(target); err == nil {
				target = b.ResolveReference(ref).String()
			}
		} else if strings.HasPrefix(target, "//") {
			target = "https:" + target
		} else if !strings.HasPrefix(target, "/") {
			target = "https://" + target
		}
	}

	headers := map[string]string{}
	if spec.HeaderJSON != "" {
		var h map[string]string
		if err := json.Unmarshal([]byte(spec.HeaderJSON), &h); err == nil {
			for k, v := range h {
				headers[k] = a.InterpolateString(cx, v)
			}
		}
	}
	for k, v := range opts.Headers {
		headers[k] = a.InterpolateString(cx, v)
	}

	method := strings.ToUpper(strings.TrimSpace(opts.Method))
	if method == "" {
		if opts.Body != "" {
			method = "POST"
		} else {
			method = "GET"
		}
	}
	body := a.InterpolateString(cx, opts.Body)
	if opts.Charset != "" && spec.Charset == "" {
		spec.Charset = opts.Charset
	}
	return Request{
		URL:           target,
		Method:        method,
		Body:          body,
		Headers:       headers,
		Charset:       spec.Charset,
		SourceKey:     spec.SourceKey,
		DisableCookie: !spec.CookieJar,
	}, nil
}

// interpolateURL expands {{key}}/{{page}} and other {{...}} variables,
// escaping the search key when the rule builds a query string.
func interpolateURL(a *rule.Analyzer, cx *rule.Context, template string) string {
	if !strings.Contains(template, "{{") {
		return template
	}
	const ph = "\x00KEY\x00"
	escapedKey := url.QueryEscape(cx.Key)
	t := strings.ReplaceAll(template, "{{key}}", ph)
	t = strings.ReplaceAll(t, "{{ searchKey }}", ph)
	t = strings.ReplaceAll(t, "{{page}}", strconv.Itoa(cx.Page))
	t = strings.ReplaceAll(t, "{{ page }}", strconv.Itoa(cx.Page))
	t = a.InterpolateString(cx, t)
	return strings.ReplaceAll(t, ph, escapedKey)
}

// findOptionsJSON locates a trailing ",{...}" options object.
func findOptionsJSON(s string) int {
	depth := 0
	inStr := false
	for i := len(s) - 1; i >= 0; i-- {
		switch s[i] {
		case '"':
			inStr = !inStr
		case '}':
			if !inStr {
				depth++
				if depth == 1 {
					// Walk back to the matching '{' and check for a comma.
					d := 0
					inS := false
					for j := i - 1; j >= 0; j-- {
						switch s[j] {
						case '"':
							inS = !inS
						case '}':
							if !inS {
								d++
							}
						case '{':
							if !inS {
								if d == 0 {
									if j > 0 && s[j-1] == ',' {
										return j - 1
									}
									return -1
								}
								d--
							}
						}
					}
				}
			}
		}
	}
	return -1
}
