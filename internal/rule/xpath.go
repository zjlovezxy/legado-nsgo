package rule

import (
	"strings"

	"github.com/PuerkitoBio/goquery"
	"github.com/antchfx/htmlquery"
	xhtml "golang.org/x/net/html"
)

// xpathValues evaluates an XPath 1.0 rule against the documents/roots.
func (a *Analyzer) xpathValues(doc *Document, roots []Value, ruleStr, baseURL string) ([]Value, error) {
	ruleStr = strings.TrimSpace(ruleStr)
	if strings.HasPrefix(strings.ToLower(ruleStr), "@xpath:") {
		ruleStr = ruleStr[len("@XPath:"):]
	}
	ruleStr = strings.TrimSpace(ruleStr)

	attr := ""
	if m := attrSuffix.FindStringSubmatch(ruleStr); m != nil {
		// "@href" style suffix on an xpath rule.
		ruleStr, attr = strings.TrimSpace(m[1]), m[2]
	}

	if len(roots) == 0 {
		if doc.hn == nil {
			return nil, nil
		}
		nodes, err := htmlquery.QueryAll(doc.hn, ruleStr)
		if err != nil {
			return nil, err
		}
		return nodesToValues(nodes, attr, baseURL), nil
	}

	var out []Value
	for _, r := range roots {
		node := valueNode(doc, r)
		if node == nil {
			continue
		}
		nodes, err := htmlquery.QueryAll(node, ruleStr)
		if err != nil {
			return nil, err
		}
		out = append(out, nodesToValues(nodes, attr, baseURL)...)
	}
	return out, nil
}

func valueNode(doc *Document, v Value) *xhtml.Node {
	if v.Sel != nil && len(v.Sel.Nodes) > 0 {
		return v.Sel.Nodes[0]
	}
	return nil
}

func nodesToValues(nodes []*xhtml.Node, attr, baseURL string) []Value {
	out := make([]Value, 0, len(nodes))
	for _, n := range nodes {
		if n.Type == xhtml.TextNode {
			t := strings.TrimSpace(n.Data)
			if t != "" {
				out = append(out, Value{Str: unescape(t), IsStr: true})
			}
			continue
		}
		sel := goquery.NewDocumentFromNode(n).Selection
		if v, ok := extractAttr(sel, attr, baseURL); ok {
			if v.Str != "" {
				out = append(out, v)
			}
			continue
		}
		out = append(out, Value{Sel: sel})
	}
	return out
}

// nodeAttr reads an attribute of a node.
func nodeAttr(n *xhtml.Node, name string) string {
	for _, at := range n.Attr {
		if strings.EqualFold(at.Key, name) {
			return at.Val
		}
	}
	return ""
}

// nodeText collects the concatenated text of a node.
func nodeText(n *xhtml.Node) string {
	var b strings.Builder
	var walk func(*xhtml.Node)
	walk = func(nd *xhtml.Node) {
		if nd.Type == xhtml.TextNode {
			b.WriteString(nd.Data)
		}
		for c := nd.FirstChild; c != nil; c = c.NextSibling {
			walk(c)
		}
	}
	walk(n)
	return strings.TrimSpace(b.String())
}
