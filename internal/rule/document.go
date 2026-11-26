package rule

import (
	stdhtml "html"
	"net/url"
	"strings"

	"github.com/PuerkitoBio/goquery"
	xhtml "golang.org/x/net/html"
)

// Document is the parsed source of one fetch: HTML, JSON or plain text.
type Document struct {
	// Text is the raw response body (already charset-decoded).
	Text string
	// URL is the document's absolute address, used to resolve relative links.
	URL string

	gq        *goquery.Document
	hn        *xhtml.Node
	json      any
	jsonTried bool
	jsonErr   error
}

// NewHTML parses raw HTML into a Document.
func NewHTML(raw, pageURL string) *Document {
	d := &Document{Text: raw, URL: pageURL}
	if strings.TrimSpace(raw) == "" {
		return d
	}
	gq, err := goquery.NewDocumentFromReader(strings.NewReader(raw))
	if err == nil {
		d.gq = gq
		d.hn = gq.Nodes[0]
	} else if node, err2 := xhtml.Parse(strings.NewReader(raw)); err2 == nil {
		d.hn = node
		d.gq = goquery.NewDocumentFromNode(node)
	}
	return d
}

// NewJSON parses raw JSON (or JSONP) into a Document.
func NewJSON(raw, pageURL string) *Document {
	return &Document{Text: raw, URL: pageURL}
}

// NewText wraps a plain string.
func NewText(raw, pageURL string) *Document {
	return &Document{Text: raw, URL: pageURL}
}

// Goquery returns the parsed HTML document (nil when not HTML).
func (d *Document) Goquery() *goquery.Document { return d.gq }

// HTMLNode returns the parsed html node tree (nil when not HTML).
func (d *Document) HTMLNode() *xhtml.Node { return d.hn }

// JSON lazily decodes the body as JSON, unwrapping JSONP if needed.
func (d *Document) JSON() (any, error) {
	if d.jsonTried {
		return d.json, d.jsonErr
	}
	d.jsonTried = true
	txt := strings.TrimSpace(d.Text)
	if txt == "" {
		return nil, errEmpty
	}
	if i := strings.IndexByte(txt, '('); i > 0 && strings.HasSuffix(txt, ")") && !strings.HasPrefix(txt, "{") && !strings.HasPrefix(txt, "[") {
		// JSONP: callback({...})
		txt = txt[i+1 : len(txt)-1]
	}
	v, err := decodeJSON(txt)
	if err != nil {
		d.jsonErr = err
		return nil, err
	}
	d.json = v
	return v, nil
}

// Value is one extraction result: an HTML node, a JSON value, or plain text.
type Value struct {
	Sel   *goquery.Selection
	JSON  any
	Str   string
	IsStr bool
}

// Root wraps the whole document as a value, for rules evaluated at document
// level (used as the single "item" when a source has no list rule).
func (d *Document) Root() Value {
	if d.gq != nil {
		return Value{Sel: d.gq.Selection}
	}
	if d.json != nil {
		if v, err := d.JSON(); err == nil {
			return Value{JSON: v}
		}
	}
	return Value{Str: d.Text, IsStr: true}
}

// String renders a value the way Legado does: text for elements, raw text
// for strings, and a JSON encoding for structured values.
func (v Value) String() string {
	switch {
	case v.IsStr:
		return v.Str
	case v.Sel != nil:
		return strings.TrimSpace(v.Sel.Text())
	case v.JSON != nil:
		return jsonToString(v.JSON)
	}
	return ""
}

// HTML renders a value as HTML when it is an element, else as its text.
func (v Value) HTML() string {
	switch {
	case v.Sel != nil:
		s, err := v.Sel.Html()
		if err != nil {
			return v.String()
		}
		return s
	case v.JSON != nil:
		return jsonToString(v.JSON)
	}
	return v.Str
}

// resolveURL makes a link absolute against the document URL.
func resolveURL(base, link string) string {
	link = strings.TrimSpace(link)
	if link == "" {
		return ""
	}
	if strings.HasPrefix(link, "http://") || strings.HasPrefix(link, "https://") || strings.HasPrefix(link, "data:") {
		return link
	}
	b, err := url.Parse(base)
	if err != nil {
		return link
	}
	ref, err := url.Parse(link)
	if err != nil {
		return link
	}
	return b.ResolveReference(ref).String()
}

// unescape HTML entities in extracted text.
func unescape(s string) string { return stdhtml.UnescapeString(s) }

var errEmpty = errString("rule: empty document")

type errString string

func (e errString) Error() string { return string(e) }
