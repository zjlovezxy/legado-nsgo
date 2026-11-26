package rule

import (
	"strings"

	"github.com/dlclark/regexp2"
)

// regexValues applies a regular expression rule to the current results (or
// to the raw document when there are none).
func (a *Analyzer) regexValues(doc *Document, roots []Value, ruleStr string) ([]Value, error) {
	l := strings.ToLower(ruleStr)
	switch {
	case strings.HasPrefix(l, "@regex:"):
		ruleStr = ruleStr[len("@regex:"):]
	case strings.HasPrefix(ruleStr, ":"):
		ruleStr = ruleStr[1:]
	}
	ruleStr = strings.TrimSpace(ruleStr)
	if ruleStr == "" {
		return nil, nil
	}
	re, err := regexp2.Compile(ruleStr, regexp2.RE2)
	if err != nil {
		// Retry with full PCRE support (lookahead/lookbehind).
		re, err = regexp2.Compile(ruleStr, 0)
		if err != nil {
			return nil, err
		}
	}
	re.MatchTimeout = defaultMatchTimeout

	var sources []string
	if len(roots) == 0 {
		sources = []string{doc.Text}
	} else {
		for _, r := range roots {
			s := r.String()
			if s != "" {
				sources = append(sources, s)
			}
		}
	}
	var out []Value
	for _, src := range sources {
		m, err := re.FindStringMatch(src)
		for err == nil && m != nil {
			groups := m.Groups()
			// Skip the implicit full-match group; prefer the first capture.
			if len(groups) > 1 {
				out = append(out, Value{Str: groups[1].String(), IsStr: true})
			} else {
				out = append(out, Value{Str: m.String(), IsStr: true})
			}
			m, err = re.FindNextMatch(m)
		}
	}
	return out, nil
}

// replaceRegex applies Legado's `##pattern##replacement` transformation.
func replaceRegex(input, pattern, replacement string) string {
	re, err := regexp2.Compile(pattern, regexp2.RE2)
	if err != nil {
		re, err = regexp2.Compile(pattern, 0)
		if err != nil {
			return input
		}
	}
	re.MatchTimeout = defaultMatchTimeout
	out, err := re.Replace(input, replacement, -1, -1)
	if err != nil {
		return input
	}
	return out
}
