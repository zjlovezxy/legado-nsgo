package rule

import (
	"regexp"
	"strconv"
	"strings"

	"github.com/PuerkitoBio/goquery"
)

var (
	indexSuffix = regexp.MustCompile(`^(.*[^\d.])(?:\.(-?\d+)(?::-?(-?\d+))?)$`)
	excludeSfx  = regexp.MustCompile(`^(.*[^^])!(-?\d+)(?::-?(-?\d+))?$`)
	attrSuffix  = regexp.MustCompile(`^(.*[^@])@([\w:.-]+)$`)
)

// cssValues evaluates a CSS rule (Legado sugar included) on the roots.
func (a *Analyzer) cssValues(doc *Document, roots []Value, ruleStr, baseURL string) ([]Value, error) {
	ruleStr = strings.TrimSpace(ruleStr)
	ruleStr = strings.TrimPrefix(ruleStr, "@css:")
	ruleStr = strings.TrimSpace(ruleStr)
	if ruleStr == "" {
		return nil, nil
	}

	selector, attr := splitAttr(ruleStr)

	// An index suffix on the attribute side (".list@text.0") is normalised
	// here; indexes inside the selector are handled by the chain selector.
	var from, to int
	var exclude bool
	if attr != "" {
		if s2, a2, f, t, ex := parseIndex("", attr); f != 0 || t != 0 || ex {
			_ = s2
			attr, from, to, exclude = a2, f, t, ex
		}
	}

	sels := a.selectAll(doc, roots, selector)
	if len(sels) == 0 {
		return nil, nil
	}
	if exclude {
		sels = applyExclude(sels, from, to)
	} else if from != 0 || to != 0 {
		sels = applyRange(sels, from, to)
	}

	values := make([]Value, 0, len(sels))
	for _, sel := range sels {
		if v, ok := extractAttr(sel, attr, baseURL); ok {
			values = append(values, v)
			continue
		}
		values = append(values, Value{Sel: sel})
	}
	return values, nil
}

func splitAttr(rule string) (selector, attr string) {
	if m := attrSuffix.FindStringSubmatch(rule); m != nil {
		return strings.TrimSpace(m[1]), m[2]
	}
	return rule, ""
}

// parseIndex extracts `.N`, `.N:M`, `!N` style index operators.
func parseIndex(selector, attr string) (sel, at string, from, to int, exclude bool) {
	sel, at = selector, attr
	apply := func(m []string) bool {
		f, err := strconv.Atoi(m[2])
		if err != nil {
			return false
		}
		from = f
		if m[3] != "" {
			t, err := strconv.Atoi(m[3])
			if err != nil {
				return false
			}
			to = t
		}
		return true
	}
	if m := indexSuffix.FindStringSubmatch(sel); m != nil {
		if apply(m) {
			sel = strings.TrimSpace(m[1])
		}
	}
	if m := excludeSfx.FindStringSubmatch(sel); m != nil {
		if apply(m) {
			sel = strings.TrimSpace(m[1])
			exclude = true
		}
	}
	if at != "" {
		if m := indexSuffix.FindStringSubmatch(at); m != nil {
			if apply(m) {
				at = strings.TrimSpace(m[1])
			}
		}
		if m := excludeSfx.FindStringSubmatch(at); m != nil {
			if apply(m) {
				at = strings.TrimSpace(m[1])
				exclude = true
			}
		}
	}
	return sel, at, from, to, exclude
}

type selectorSeg struct {
	comb    string // "", ">", "+", "~"
	sel     string
	hasIdx  bool
	from    int
	to      int
	exclude bool
}

// splitSelector breaks a CSS selector into segments, keeping combinators and
// extracting per-segment index operators (".list.0", ".list!0:2").
func splitSelector(selector string) []selectorSeg {
	var tokens []string
	depth := 0
	inSingle, inDouble := false, false
	start := -1
	flush := func(i int) {
		if start >= 0 {
			tokens = append(tokens, selector[start:i])
			start = -1
		}
	}
	for i := 0; i < len(selector); i++ {
		c := selector[i]
		switch c {
		case '\'':
			if !inDouble {
				inSingle = !inSingle
			}
		case '"':
			if !inSingle {
				inDouble = !inDouble
			}
		case '[', '(':
			if !inSingle && !inDouble {
				depth++
			}
		case ']', ')':
			if !inSingle && !inDouble && depth > 0 {
				depth--
			}
		}
		if depth == 0 && !inSingle && !inDouble && (c == ' ' || c == '\t' || c == '\n') {
			flush(i)
			continue
		}
		if start < 0 {
			start = i
		}
		if depth == 0 && !inSingle && !inDouble && (c == '>' || c == '+' || c == '~') {
			flush(i)
			tokens = append(tokens, string(c))
		}
	}
	flush(len(selector))

	var segs []selectorSeg
	var pendingComb string
	for _, tok := range tokens {
		tok = strings.TrimSpace(tok)
		if tok == "" {
			continue
		}
		if tok == ">" || tok == "+" || tok == "~" {
			pendingComb = tok
			continue
		}
		seg := selectorSeg{comb: pendingComb, sel: tok}
		pendingComb = ""
		if m := indexSuffix.FindStringSubmatch(seg.sel); m != nil {
			if f, err := strconv.Atoi(m[2]); err == nil {
				seg.hasIdx, seg.from = true, f
				seg.sel = strings.TrimSpace(m[1])
				if m[3] != "" {
					if t2, err := strconv.Atoi(m[3]); err == nil {
						seg.to = t2
					}
				}
			}
		}
		if m := excludeSfx.FindStringSubmatch(seg.sel); m != nil {
			if f, err := strconv.Atoi(m[2]); err == nil {
				seg.hasIdx, seg.from, seg.exclude = true, f, true
				seg.sel = strings.TrimSpace(m[1])
				if m[3] != "" {
					if t2, err := strconv.Atoi(m[3]); err == nil {
						seg.to = t2
					}
				}
			}
		}
		segs = append(segs, seg)
	}
	return segs
}

func (a *Analyzer) selectAll(doc *Document, roots []Value, selector string) []*goquery.Selection {
	selector = strings.TrimSpace(selector)
	if selector == "" {
		if len(roots) == 0 {
			if doc.gq == nil {
				return nil
			}
			return []*goquery.Selection{doc.gq.Selection}
		}
		out := make([]*goquery.Selection, 0, len(roots))
		for _, r := range roots {
			if r.Sel != nil {
				out = append(out, r.Sel)
			}
		}
		return out
	}
	segs := splitSelector(selector)
	if len(segs) == 0 {
		return nil
	}
	// A leading combinator has nothing to hang off; drop it.
	segs[0].comb = ""

	var cur []*goquery.Selection
	first := segs[0]
	if len(roots) == 0 {
		if doc.gq == nil {
			return nil
		}
		doc.gq.Find(first.sel).Each(func(_ int, s *goquery.Selection) { cur = append(cur, s) })
	} else {
		for _, r := range roots {
			if r.Sel == nil {
				continue
			}
			if len(segs) == 1 && r.Sel.Is(first.sel) {
				cur = append(cur, r.Sel)
			}
			r.Sel.Find(first.sel).Each(func(_ int, s *goquery.Selection) { cur = append(cur, s) })
		}
	}
	cur = applySegIndex(cur, first)

	for _, seg := range segs[1:] {
		var next []*goquery.Selection
		for _, s := range cur {
			switch seg.comb {
			case ">":
				s.ChildrenFiltered(seg.sel).Each(func(_ int, c *goquery.Selection) { next = append(next, c) })
			case "+":
				if c := s.NextFiltered(seg.sel); c.Length() > 0 {
					next = append(next, c)
				}
			case "~":
				s.NextAllFiltered(seg.sel).Each(func(_ int, c *goquery.Selection) { next = append(next, c) })
			default:
				s.Find(seg.sel).Each(func(_ int, c *goquery.Selection) { next = append(next, c) })
			}
		}
		cur = applySegIndex(next, seg)
	}
	return cur
}

func applySegIndex(list []*goquery.Selection, seg selectorSeg) []*goquery.Selection {
	if !seg.hasIdx {
		return list
	}
	if seg.exclude {
		return applyExclude(list, seg.from, seg.to)
	}
	return applyRange(list, seg.from, seg.to)
}

func applyRange(list []*goquery.Selection, from, to int) []*goquery.Selection {
	if from < 0 {
		from = len(list) + from
	}
	if to == 0 && from >= 0 && from < len(list) {
		return list[from : from+1]
	}
	if to < 0 {
		to = len(list) + to
	}
	if from < 0 {
		from = 0
	}
	if to >= len(list) {
		to = len(list) - 1
	}
	if from > to || from >= len(list) {
		return nil
	}
	return list[from : to+1]
}

func applyExclude(list []*goquery.Selection, from, to int) []*goquery.Selection {
	drop := map[int]bool{}
	if from < 0 {
		from = len(list) + from
	}
	if to == 0 {
		to = from
	}
	if to < 0 {
		to = len(list) + to
	}
	for i := from; i <= to; i++ {
		drop[i] = true
	}
	out := make([]*goquery.Selection, 0, len(list))
	for i, s := range list {
		if !drop[i] {
			out = append(out, s)
		}
	}
	return out
}

// extractAttr implements the @text / @html / @href family.
func extractAttr(sel *goquery.Selection, attr, baseURL string) (Value, bool) {
	attr = strings.TrimSpace(attr)
	if attr == "" {
		return Value{}, false
	}
	switch attr {
	case "text":
		s := unescape(sel.Text())
		return Value{Str: s, IsStr: true}, true
	case "ownText":
		return Value{Str: unescape(ownText(sel)), IsStr: true}, true
	case "textNodes":
		return Value{Str: unescape(sel.Text()), IsStr: true}, true
	case "html":
		h, err := sel.Html()
		if err != nil {
			h = ""
		}
		return Value{Str: h, IsStr: true}, true
	case "outerHtml":
		h, err := goquery.OuterHtml(sel)
		if err != nil {
			h = ""
		}
		return Value{Str: h, IsStr: true}, true
	case "all":
		h, _ := sel.Html()
		return Value{Str: unescape(sel.Text()) + "\n" + h, IsStr: true}, true
	}
	if v, ok := sel.Attr(attr); ok {
		if attr == "href" || attr == "src" || attr == "data-src" || attr == "data-original" ||
			strings.HasSuffix(attr, "-url") || strings.HasSuffix(attr, "Url") {
			return Value{Str: resolveURL(baseURL, v), IsStr: true}, true
		}
		return Value{Str: unescape(v), IsStr: true}, true
	}
	return Value{}, false
}

func ownText(sel *goquery.Selection) string {
	var b strings.Builder
	for _, n := range sel.Nodes {
		for c := n.FirstChild; c != nil; c = c.NextSibling {
			if c.Type == 3 { // xml.TextNode
				b.WriteString(c.Data)
			}
		}
	}
	return b.String()
}

// isCSSRule reports whether a rule should be treated as a CSS selector.
func isCSSRule(r string) bool {
	r = strings.TrimSpace(r)
	if r == "" {
		return false
	}
	return !isXPathRule(r) && !isJSONRule(r) && !isRegexRule(r) && !isJSRule(r)
}

func isXPathRule(r string) bool {
	l := strings.ToLower(r)
	if strings.HasPrefix(l, "@xpath:") {
		return true
	}
	return strings.HasPrefix(r, "//") || strings.HasPrefix(r, "/html") ||
		strings.HasPrefix(r, "./") || strings.HasPrefix(r, "(//")
}

func isJSONRule(r string) bool {
	l := strings.ToLower(strings.TrimSpace(r))
	if strings.HasPrefix(l, "@json:") {
		return true
	}
	return strings.HasPrefix(l, "$.") || strings.HasPrefix(l, "$[") ||
		strings.HasPrefix(l, "$..")
}

func isRegexRule(r string) bool {
	l := strings.ToLower(r)
	if strings.HasPrefix(l, "@regex:") {
		return true
	}
	// Legado's shorthand: a leading ':' marks a regex rule.
	return strings.HasPrefix(r, ":")
}

func isJSRule(r string) bool {
	l := strings.ToLower(strings.TrimSpace(r))
	return strings.HasPrefix(l, "@js:") || strings.HasPrefix(l, "<js>") ||
		strings.Contains(l, "<js>")
}
