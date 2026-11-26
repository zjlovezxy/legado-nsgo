package rule

import (
	"context"
	"regexp"
	"strconv"
	"strings"

	"legado-nsgo/internal/model"
)

// Context is the variable set a rule is evaluated against: the search key,
// pagination, the current book/chapter, and the source's @put store.
type Context struct {
	Ctx     context.Context
	Key     string
	Page    int
	BaseURL string
	Source  map[string]any
	Book    map[string]any
	Chapter map[string]any
	// BookSource is the typed source behind Source, for Go-side use.
	BookSource *model.BookSource
	// BookObj and ChapterObj mirror Book/Chapter for Go callers.
	BookObj    *model.Book
	ChapterObj *model.BookChapter
	// Vars persists @put values for the whole source evaluation.
	Vars map[string]string
	// Cookies maps host → cookie string for java.getCookie/setCookie.
	Cookies map[string]string
	// Result is the text a <js> block receives.
	Result string
}

// SetSource binds a typed source and exposes it to scripts as a plain map.
func (c *Context) SetSource(src *model.BookSource) {
	c.BookSource = src
	if src == nil {
		c.Source = nil
		c.BaseURL = ""
		return
	}
	c.BaseURL = src.BookSourceUrl
	c.Source = map[string]any{
		"bookSourceUrl":     src.BookSourceUrl,
		"bookSourceName":    src.BookSourceName,
		"bookSourceGroup":   src.BookSourceGroup,
		"bookSourceType":    src.BookSourceType,
		"bookSourceComment": src.BookSourceComment,
		"header":            src.Header,
		"loginUrl":          src.LoginUrl,
		"searchUrl":         src.SearchUrl,
		"exploreUrl":        src.ExploreUrl,
		"concurrentRate":    src.ConcurrentRate,
		"variableComment":   src.VariableComment,
		"jsLib":             src.JsLib,
		"enabledCookieJar":  src.CookieJarEnabled(),
	}
}

// SetBook binds a typed book for rules that read book.* variables.
func (c *Context) SetBook(b *model.Book) {
	c.BookObj = b
	if b == nil {
		c.Book = nil
		return
	}
	c.Book = map[string]any{
		"name":               b.Name,
		"author":             b.Author,
		"bookUrl":            b.BookUrl,
		"tocUrl":             b.TocUrl,
		"origin":             b.Origin,
		"originName":         b.OriginName,
		"kind":               b.Kind,
		"intro":              b.Intro,
		"coverUrl":           b.CoverUrl,
		"group":              b.Group,
		"type":               b.Type,
		"variable":           b.Variable,
		"wordCount":          b.WordCount,
		"latestChapterTitle": b.LatestChapterTitle,
	}
}

// SetChapter binds a typed chapter.
func (c *Context) SetChapter(ch *model.BookChapter) {
	c.ChapterObj = ch
	if ch == nil {
		c.Chapter = nil
		return
	}
	c.Chapter = map[string]any{
		"title":    ch.Title,
		"url":      ch.Url,
		"bookUrl":  ch.BookUrl,
		"index":    ch.Index,
		"baseUrl":  ch.BaseUrl,
		"isVolume": ch.IsVolume,
		"variable": ch.Variable,
	}
}

// NewContext returns a context with initialised maps.
func NewContext() *Context {
	return &Context{Vars: map[string]string{}, Cookies: map[string]string{}}
}

func (c *Context) put(k, v string) {
	if c.Vars == nil {
		c.Vars = map[string]string{}
	}
	c.Vars[k] = v
}

func (c *Context) get(k string) string {
	if c.Vars == nil {
		return ""
	}
	return c.Vars[k]
}

var (
	braceVar   = regexp.MustCompile(`\{\{\s*([^{}]+?)\s*\}\}`)
	dollarExpr = regexp.MustCompile(`\$\{([^{}]+)\}`)
	putRuleRe  = regexp.MustCompile(`@put:\{([^}]*)\}`)
	getRuleRe  = regexp.MustCompile(`@get:\{([^}]*)\}`)
)

// Interpolate expands {{name}} and ${js} inside a rule string.
func (c *Context) Interpolate(a *Analyzer, s string) string {
	if !strings.Contains(s, "{{") && !strings.Contains(s, "${") {
		return s
	}
	s = braceVar.ReplaceAllStringFunc(s, func(m string) string {
		expr := strings.TrimSpace(braceVar.FindStringSubmatch(m)[1])
		if v, ok := c.lookup(expr); ok {
			return v
		}
		if strings.ContainsAny(expr, "()+") {
			if out, err := a.evalJS(c, "return ("+expr+")", c.Result); err == nil {
				return out
			}
		}
		return ""
	})
	s = dollarExpr.ReplaceAllStringFunc(s, func(m string) string {
		expr := dollarExpr.FindStringSubmatch(m)[1]
		if out, err := a.evalJS(c, "return ("+expr+")", c.Result); err == nil {
			return out
		}
		return ""
	})
	return s
}

func (c *Context) lookup(name string) (string, bool) {
	name = strings.TrimSpace(name)
	if c.Vars != nil {
		if v, ok := c.Vars[name]; ok {
			return v, true
		}
	}
	switch strings.ToLower(name) {
	case "key", "searchkey":
		return c.Key, true
	case "page":
		return strconv.Itoa(c.Page), true
	case "baseurl", "baseUrl":
		return c.BaseURL, true
	case "result":
		return c.Result, true
	}
	parts := strings.Split(name, ".")
	if len(parts) == 2 {
		var m map[string]any
		switch strings.ToLower(parts[0]) {
		case "book":
			m = c.Book
		case "chapter":
			m = c.Chapter
		case "source":
			m = c.Source
		case "vars":
			if v, ok := c.Vars[parts[1]]; ok {
				return v, true
			}
		}
		if m != nil {
			if v, ok := m[parts[1]]; ok {
				return jsonToString(v), true
			}
		}
	}
	return "", false
}

// AnalyzeValue extracts values inside a single root value.
func (a *Analyzer) AnalyzeValue(cx *Context, v Value, ruleStr string) ([]Value, error) {
	return a.AnalyzeWithin(cx, nil, []Value{v}, ruleStr)
}

// StringValue is AnalyzeValue joined with newlines.
func (a *Analyzer) StringValue(cx *Context, v Value, ruleStr string) string {
	vals, err := a.AnalyzeValue(cx, v, ruleStr)
	if err != nil {
		return ""
	}
	if len(vals) == 1 && vals[0].IsStr {
		return vals[0].Str
	}
	parts := make([]string, 0, len(vals))
	for _, x := range vals {
		if s := x.String(); s != "" {
			parts = append(parts, s)
		}
	}
	return strings.Join(parts, "\n")
}

// Analyze extracts values at document level.
func (a *Analyzer) Analyze(cx *Context, doc *Document, ruleStr string) ([]Value, error) {
	return a.AnalyzeWithin(cx, doc, nil, ruleStr)
}

// AnalyzeWithin extracts values inside the given roots (a list item).
func (a *Analyzer) AnalyzeWithin(cx *Context, doc *Document, roots []Value, ruleStr string) ([]Value, error) {
	if cx == nil {
		cx = NewContext()
	}
	if doc == nil {
		doc = &Document{}
	}
	ruleStr = strings.TrimSpace(ruleStr)
	if ruleStr == "" {
		return roots, nil
	}
	ruleStr = cx.Interpolate(a, ruleStr)

	for _, alt := range splitTop(ruleStr, "||") {
		alt = strings.TrimSpace(alt)
		if alt == "" {
			continue
		}
		vals, err := a.andValues(cx, doc, roots, alt)
		if err != nil {
			return nil, err
		}
		if len(vals) > 0 {
			return vals, nil
		}
	}
	return nil, nil
}

// andValues handles && (concatenate) and %% (interleave) inside one alternative.
func (a *Analyzer) andValues(cx *Context, doc *Document, roots []Value, ruleStr string) ([]Value, error) {
	interleave := strings.Contains(ruleStr, "%%")
	parts := splitTop(ruleStr, "%%")
	if !interleave {
		parts = splitTop(ruleStr, "&&")
	}
	if len(parts) == 1 {
		return a.single(cx, doc, roots, strings.TrimSpace(parts[0]))
	}

	results := make([][]Value, 0, len(parts))
	var firstErr error
	for _, p := range parts {
		p = strings.TrimSpace(p)
		if p == "" {
			continue
		}
		vals, err := a.single(cx, doc, roots, p)
		if err != nil && firstErr == nil {
			firstErr = err
		}
		results = append(results, vals)
	}
	if interleave {
		return interleaveValues(results), firstErr
	}
	var out []Value
	for _, vals := range results {
		out = append(out, vals...)
	}
	return out, firstErr
}

func interleaveValues(sets [][]Value) []Value {
	maxLen := 0
	for _, s := range sets {
		if len(s) > maxLen {
			maxLen = len(s)
		}
	}
	var out []Value
	for i := 0; i < maxLen; i++ {
		for _, s := range sets {
			if i < len(s) {
				out = append(out, s[i])
			}
		}
	}
	return out
}

// single evaluates one rule fragment (no && / || / %%) on the roots.
func (a *Analyzer) single(cx *Context, doc *Document, roots []Value, frag string) ([]Value, error) {
	frag = strings.TrimSpace(frag)
	if frag == "" {
		return nil, nil
	}

	// @put:{name:rule} stores a sub-rule's value and yields nothing.
	if m := putRuleRe.FindStringSubmatch(frag); m != nil {
		for _, pair := range strings.Split(m[1], ",") {
			kv := strings.SplitN(pair, ":", 2)
			if len(kv) != 2 {
				continue
			}
			vals, _ := a.AnalyzeWithin(cx, doc, roots, strings.TrimSpace(kv[1]))
			cx.put(strings.TrimSpace(kv[0]), joinValues(vals))
		}
		frag = strings.TrimSpace(putRuleRe.ReplaceAllString(frag, ""))
		if frag == "" {
			return nil, nil
		}
	}
	// @get:{name} reads it back.
	frag = getRuleRe.ReplaceAllStringFunc(frag, func(m string) string {
		name := strings.TrimSpace(getRuleRe.FindStringSubmatch(m)[1])
		return cx.get(name)
	})

	// ##pattern##replacement post-processing.
	var replPattern, replWith string
	var hasRepl bool
	if !strings.Contains(frag, "@js:") && !strings.Contains(frag, "<js>") {
		if parts := splitReplacement(frag); parts != nil {
			frag, replPattern, replWith = parts[0], parts[1], parts[2]
			hasRepl = true
		}
	}

	// Inline <js> transform: "<rule><js>...</js>".
	if idx := strings.LastIndex(frag, "<js>"); idx >= 0 {
		prefix := strings.TrimSpace(frag[:idx])
		code := frag[idx+len("<js>"):]
		code = strings.TrimSuffix(strings.TrimSpace(code), "</js>")
		base := roots
		if prefix != "" {
			vals, err := a.single(cx, doc, roots, prefix)
			if err != nil {
				return nil, err
			}
			base = vals
		}
		out, err := a.evalJS(cx, code, joinValues(base))
		if err != nil {
			return nil, err
		}
		if out == "" {
			return nil, nil
		}
		return []Value{{Str: out, IsStr: true}}, nil
	}

	base := doc.URL
	if base == "" {
		base = cx.BaseURL
	}
	var vals []Value
	var err error
	switch {
	case strings.HasPrefix(strings.ToLower(frag), "@js:"):
		out, jerr := a.evalJS(cx, frag[len("@js:"):], joinValues(roots))
		if jerr != nil {
			return nil, jerr
		}
		if out != "" {
			vals = []Value{{Str: out, IsStr: true}}
		}
	case isJSONRule(frag):
		if len(roots) > 0 {
			vals, err = a.jsonWithinRoots(roots, frag)
		} else {
			vals, err = a.jsonValues(doc, frag)
		}
	case isXPathRule(frag):
		vals, err = a.xpathValues(doc, roots, frag, base)
	case isRegexRule(frag):
		vals, err = a.regexValues(doc, roots, frag)
	case frag == "$":
		if len(roots) > 0 {
			vals = roots
		} else {
			vals = []Value{{Str: doc.Text, IsStr: true}}
		}
	default:
		vals, err = a.cssValues(doc, roots, frag, base)
	}
	if err != nil {
		return nil, err
	}
	if hasRepl {
		for i := range vals {
			s := vals[i].String()
			vals[i] = Value{Str: replaceRegex(s, replPattern, replWith), IsStr: true}
		}
	}
	return vals, nil
}

// jsonWithinRoots applies a JSONPath to JSON values found in the roots.
func (a *Analyzer) jsonWithinRoots(roots []Value, path string) ([]Value, error) {
	var out []Value
	for _, r := range roots {
		switch {
		case r.JSON != nil:
			d := &Document{json: r.JSON, jsonTried: true}
			vals, err := a.jsonValues(d, path)
			if err != nil {
				continue
			}
			out = append(out, vals...)
		case r.Sel != nil:
			// Elements may carry their own JSON attribute in JSON sources;
			// fall back to the element text.
			out = append(out, Value{Str: r.String(), IsStr: true})
		}
	}
	return out, nil
}

// String returns the first non-empty joined extraction.
func (a *Analyzer) String(cx *Context, doc *Document, ruleStr string) (string, error) {
	vals, err := a.Analyze(cx, doc, ruleStr)
	if err != nil {
		return "", err
	}
	return joinValues(vals), nil
}

// StringWithin is String but inside a list item's roots.
func (a *Analyzer) StringWithin(cx *Context, doc *Document, roots []Value, ruleStr string) (string, error) {
	vals, err := a.AnalyzeWithin(cx, doc, roots, ruleStr)
	if err != nil {
		return "", err
	}
	return joinValues(vals), nil
}

// StringList returns every extraction as its own line.
func (a *Analyzer) StringList(cx *Context, doc *Document, ruleStr string) ([]string, error) {
	vals, err := a.Analyze(cx, doc, ruleStr)
	if err != nil {
		return nil, err
	}
	out := make([]string, 0, len(vals))
	for _, v := range vals {
		s := strings.TrimSpace(v.String())
		if s != "" {
			out = append(out, s)
		}
	}
	return out, nil
}

func joinValues(vals []Value) string {
	parts := make([]string, 0, len(vals))
	for _, v := range vals {
		s := strings.TrimSpace(v.String())
		if s != "" {
			parts = append(parts, s)
		}
	}
	return strings.Join(parts, "\n")
}

// splitTop splits on sep while ignoring quotes, brackets and braces.
func splitTop(s, sep string) []string {
	var out []string
	depth := 0
	inSingle, inDouble := false, false
	start := 0
	for i := 0; i < len(s); i++ {
		c := s[i]
		switch c {
		case '\'':
			if !inDouble {
				inSingle = !inSingle
			}
		case '"':
			if !inSingle {
				inDouble = !inDouble
			}
		case '(', '[', '{':
			if !inSingle && !inDouble {
				depth++
			}
		case ')', ']', '}':
			if !inSingle && !inDouble && depth > 0 {
				depth--
			}
		}
		if depth == 0 && !inSingle && !inDouble && strings.HasPrefix(s[i:], sep) {
			out = append(out, s[start:i])
			start = i + len(sep)
			i += len(sep) - 1
		}
	}
	out = append(out, s[start:])
	return out
}

// splitReplacement recognises `rule##pattern##replacement`.
func splitReplacement(rule string) []string {
	idx := strings.Index(rule, "##")
	if idx <= 0 {
		return nil
	}
	rest := rule[idx+2:]
	idx2 := strings.Index(rest, "##")
	if idx2 < 0 {
		return nil
	}
	return []string{rule[:idx], rest[:idx2], rest[idx2+2:]}
}
