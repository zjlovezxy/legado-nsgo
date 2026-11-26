package rule

import (
	"encoding/json"
	"fmt"
	"strings"

	"github.com/PaesslerAG/jsonpath"
)

func decodeJSON(txt string) (any, error) {
	var v any
	dec := json.NewDecoder(strings.NewReader(txt))
	dec.UseNumber()
	if err := dec.Decode(&v); err != nil {
		return nil, err
	}
	return v, nil
}

func jsonToString(v any) string {
	switch t := v.(type) {
	case nil:
		return ""
	case string:
		return t
	case json.Number:
		return t.String()
	case bool:
		if t {
			return "true"
		}
		return "false"
	case float64:
		return strings.TrimSuffix(strings.TrimSuffix(fmt.Sprintf("%.6f", t), "0"), ".")
	case map[string]any, []any:
		b, err := json.Marshal(t)
		if err != nil {
			return fmt.Sprint(t)
		}
		return string(b)
	}
	return fmt.Sprint(v)
}

// jsonValues evaluates a JSONPath expression and flattens arrays.
func (a *Analyzer) jsonValues(doc *Document, path string) ([]Value, error) {
	data, err := doc.JSON()
	if err != nil {
		return nil, err
	}
	path = strings.TrimSpace(path)
	path = strings.TrimPrefix(path, "@Json:")
	path = strings.TrimPrefix(path, "@json:")
	path = strings.TrimSpace(path)
	if path == "" || path == "$" {
		return flattenJSON(data), nil
	}
	// Legado tolerates a bare "data.list" and "..list" form.
	if !strings.HasPrefix(path, "$") {
		if strings.HasPrefix(path, "..") {
			path = "$" + path
		} else if strings.HasPrefix(path, ".") {
			path = "$" + path
		} else {
			path = "$." + path
		}
	}
	res, err := jsonpath.Get(path, data)
	if err != nil {
		return nil, err
	}
	return flattenJSON(res), nil
}

func flattenJSON(v any) []Value {
	switch t := v.(type) {
	case []any:
		out := make([]Value, 0, len(t))
		for _, item := range t {
			out = append(out, flattenJSON(item)...)
		}
		return out
	case nil:
		return nil
	default:
		return []Value{{JSON: v}}
	}
}
