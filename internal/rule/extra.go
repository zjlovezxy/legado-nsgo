package rule

import (
	"encoding/json"
	"html"
	"regexp"
	"strings"

	"legado-nsgo/internal/model"
)

// ParseExploreCategories decodes a source's exploreUrl JSON array.
func ParseExploreCategories(raw string) []model.ExploreCategory {
	var entries []struct {
		Title string              `json:"title"`
		Url   string              `json:"url"`
		Style *model.ExploreStyle `json:"style"`
	}
	if err := json.Unmarshal([]byte(raw), &entries); err != nil {
		return nil
	}
	out := make([]model.ExploreCategory, 0, len(entries))
	for _, e := range entries {
		if strings.TrimSpace(e.Url) == "" && strings.TrimSpace(e.Title) == "" {
			continue
		}
		out = append(out, model.ExploreCategory{Title: e.Title, Url: e.Url, Style: e.Style})
	}
	return out
}

// ReplaceText applies a Legado replacement rule (`pattern##replacement` or a
// bare pattern that is removed) to plain text.
func ReplaceText(text, ruleStr string) string {
	if ruleStr == "" || text == "" {
		return text
	}
	pat, repl := ruleStr, ""
	if strings.Contains(ruleStr, "##") {
		pat, repl = SplitReplacement(ruleStr)
	}
	if strings.TrimSpace(pat) == "" {
		return text
	}
	return replaceRegex(text, pat, repl)
}

// SplitReplacement splits `rule##pattern##replacement` into its regex parts.
func SplitReplacement(ruleStr string) (string, string) {
	parts := strings.SplitN(ruleStr, "##", 3)
	switch len(parts) {
	case 0:
		return "", ""
	case 1:
		return parts[0], ""
	case 2:
		return parts[1], ""
	default:
		return parts[1], parts[2]
	}
}

var tagRe = regexp.MustCompile(`<[^>]*>`)

// StripHTMLTags removes markup from an extracted field.
func StripHTMLTags(s string) string {
	if !strings.Contains(s, "<") {
		return s
	}
	return strings.TrimSpace(tagRe.ReplaceAllString(s, ""))
}

// blockBreakRe matches the end of a block element in an HTML fragment.
var blockBreakRe = regexp.MustCompile(`(?i)</\s*(p|div|li|ul|ol|h[1-6]|blockquote|tr|section|article)\s*>|<br\s*/?>`)

// HTMLToText renders an HTML fragment as plain text, one paragraph per block
// element, so feed descriptions and JSON article bodies read like the site.
func HTMLToText(s string) string {
	s = strings.TrimSpace(s)
	if s == "" {
		return ""
	}
	// Some feeds escape the markup once more than the XML layer unescapes.
	for i := 0; i < 2 && strings.Contains(s, "&lt;") && strings.Contains(s, "&gt;"); i++ {
		s = html.UnescapeString(s)
	}
	if !strings.Contains(s, "<") {
		return s
	}
	s = blockBreakRe.ReplaceAllString(s, "\n")
	lines := strings.Split(s, "\n")
	out := make([]string, 0, len(lines))
	for _, line := range lines {
		line = strings.TrimSpace(StripHTMLTags(line))
		line = html.UnescapeString(line)
		line = strings.ReplaceAll(line, "\u00a0", " ")
		if line == "" {
			continue
		}
		out = append(out, line)
	}
	return strings.Join(out, "\n")
}
