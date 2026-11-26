package rule

import (
	"context"
	"crypto/md5"
	"encoding/base64"
	"encoding/hex"
	"fmt"
	"net/url"
	"strconv"
	"strings"
	"time"

	"github.com/dop251/goja"
)

const defaultMatchTimeout = 3 * time.Second

// JSRequest is one HTTP call issued from a book source script.
type JSRequest struct {
	URL     string
	Method  string
	Body    string
	Headers map[string]string
	Charset string
}

// AjaxFunc performs a script-initiated request. It returns the decoded body.
type AjaxFunc func(ctx context.Context, req JSRequest) (string, error)

// Analyzer evaluates Legado rules. It is safe for concurrent use; each
// script runs in its own goja runtime with a wall-clock interrupt.
type Analyzer struct {
	Ajax AjaxFunc
	// ScriptTimeout bounds a single script run.
	ScriptTimeout time.Duration
}

// NewAnalyzer returns an analyzer with sane defaults.
func NewAnalyzer() *Analyzer {
	return &Analyzer{ScriptTimeout: defaultMatchTimeout}
}

// evalJS runs a Legado JS rule with the standard globals injected and
// returns the script's result.
func (a *Analyzer) evalJS(cx *Context, code, result string) (string, error) {
	vm := goja.New()
	vm.SetFieldNameMapper(nil)

	set := func(name string, v any) {
		if err := vm.Set(name, v); err != nil {
			// Non-fatal: a missing global only breaks scripts that use it.
			_ = err
		}
	}
	set("result", result)
	set("baseUrl", cx.BaseURL)
	set("key", cx.Key)
	set("page", cx.Page)
	set("source", cx.Source)
	set("book", cx.Book)
	set("chapter", cx.Chapter)

	java := vm.NewObject()
	mustSet := func(obj *goja.Object, name string, fn any) {
		_ = obj.Set(name, fn)
	}

	mustSet(java, "ajax", func(call goja.FunctionCall) goja.Value {
		u := call.Argument(0).String()
		body, err := a.ajax(cx, JSRequest{URL: u, Method: "GET"})
		if err != nil {
			return vm.ToValue("")
		}
		return vm.ToValue(body)
	})
	mustSet(java, "get", func(call goja.FunctionCall) goja.Value {
		u := call.Argument(0).String()
		body, err := a.ajax(cx, JSRequest{URL: u, Method: "GET"})
		if err != nil {
			return vm.ToValue("")
		}
		return vm.ToValue(body)
	})
	mustSet(java, "post", func(call goja.FunctionCall) goja.Value {
		u := call.Argument(0).String()
		bodyArg := ""
		if len(call.Arguments) > 1 {
			bodyArg = call.Argument(1).String()
		}
		headers := map[string]string{}
		if len(call.Arguments) > 2 {
			if o, ok := call.Argument(2).Export().(map[string]any); ok {
				for k, v := range o {
					headers[k] = fmt.Sprint(v)
				}
			}
		}
		res, err := a.ajax(cx, JSRequest{URL: u, Method: "POST", Body: bodyArg, Headers: headers})
		if err != nil {
			return vm.ToValue("")
		}
		return vm.ToValue(res)
	})
	mustSet(java, "connect", func(call goja.FunctionCall) goja.Value {
		res, err := a.ajax(cx, JSRequest{URL: call.Argument(0).String(), Method: "GET"})
		if err != nil {
			return vm.ToValue(map[string]any{"body": "", "code": 0})
		}
		return vm.ToValue(map[string]any{"body": res, "code": 200})
	})
	mustSet(java, "base64Encode", func(s string) string {
		return base64.StdEncoding.EncodeToString([]byte(s))
	})
	mustSet(java, "base64Decode", func(s string) string {
		b, err := base64.StdEncoding.DecodeString(strings.TrimSpace(s))
		if err != nil {
			if b2, err2 := base64.RawStdEncoding.DecodeString(strings.TrimSpace(s)); err2 == nil {
				return string(b2)
			}
			return ""
		}
		return string(b)
	})
	mustSet(java, "md5Encode", func(s string) string {
		sum := md5.Sum([]byte(s))
		return hex.EncodeToString(sum[:])
	})
	mustSet(java, "md5Encode16", func(s string) string {
		sum := md5.Sum([]byte(s))
		return hex.EncodeToString(sum[:])[8:24]
	})
	mustSet(java, "hexEncodeToString", func(s string) string {
		return hex.EncodeToString([]byte(s))
	})
	mustSet(java, "hexDecodeToString", func(s string) string {
		b, err := hex.DecodeString(strings.TrimSpace(s))
		if err != nil {
			return ""
		}
		return string(b)
	})
	mustSet(java, "strToBytes", func(s string) []int64 {
		raw := []byte(s)
		out := make([]int64, len(raw))
		for i, b := range raw {
			out[i] = int64(b)
		}
		return out
	})
	mustSet(java, "bytesToStr", func(b []int64) string {
		raw := make([]byte, len(b))
		for i, v := range b {
			raw[i] = byte(v)
		}
		return string(raw)
	})
	mustSet(java, "urlEncode", func(s string) string { return url.QueryEscape(s) })
	mustSet(java, "urlDecode", func(s string) string {
		v, err := url.QueryUnescape(s)
		if err != nil {
			return s
		}
		return v
	})
	mustSet(java, "encodeURI", func(s string) string { return url.PathEscape(s) })
	mustSet(java, "timeFormat", func(ts int64) string {
		return time.UnixMilli(ts).Format("2006-01-02 15:04:05")
	})
	mustSet(java, "log", func(args ...any) {
		// Scripts rely on log for debugging only; keep it silent in release.
		_ = args
	})
	mustSet(java, "logType", func(args ...any) { _ = args })
	mustSet(java, "toast", func(args ...any) { _ = args })
	mustSet(java, "longToast", func(args ...any) { _ = args })
	mustSet(java, "put", func(k, v string) {
		cx.put(k, v)
	})
	mustSet(java, "get", func(k string) string {
		return cx.get(k)
	})
	mustSet(java, "getCookie", func(u string) string {
		if cx.Cookies == nil {
			return ""
		}
		return cx.Cookies[normalizeHost(u)]
	})
	mustSet(java, "setCookie", func(u, v string) {
		if cx.Cookies == nil {
			cx.Cookies = map[string]string{}
		}
		cx.Cookies[normalizeHost(u)] = v
	})
	set("java", java)

	cookie := vm.NewObject()
	_ = cookie.Set("getCookie", func(u string) string {
		if cx.Cookies == nil {
			return ""
		}
		return cx.Cookies[normalizeHost(u)]
	})
	_ = cookie.Set("setCookie", func(u, v string) {
		if cx.Cookies == nil {
			cx.Cookies = map[string]string{}
		}
		cx.Cookies[normalizeHost(u)] = v
	})
	set("cookie", cookie)

	timeout := a.ScriptTimeout
	if timeout <= 0 {
		timeout = defaultMatchTimeout
	}
	timer := time.AfterFunc(timeout, func() {
		vm.Interrupt("script timeout")
	})
	defer timer.Stop()

	// Legado evaluates the rule as a program and uses its completion value,
	// so a trailing expression works and explicit `return` does not.
	v, err := vm.RunString(code)
	if err == nil {
		return valueToString(v), nil
	}
	// Sources written for Kotlin's Rhino style may use top-level `return`;
	// retry wrapped in a function.
	wrapped := "(function(){\n" + code + "\n})()"
	if v2, err2 := vm.RunString(wrapped); err2 == nil {
		return valueToString(v2), nil
	}
	return "", fmt.Errorf("js: %w", err)
}

// EvalJSString evaluates a Legado script rule and returns its result.
func (a *Analyzer) EvalJSString(cx *Context, code string) (string, error) {
	if cx == nil {
		cx = NewContext()
	}
	return a.evalJS(cx, code, cx.Result)
}

// InterpolateString expands {{var}} and ${js} in a template.
func (a *Analyzer) InterpolateString(cx *Context, s string) string {
	if cx == nil {
		cx = NewContext()
	}
	return cx.Interpolate(a, s)
}

func (a *Analyzer) ajax(cx *Context, req JSRequest) (string, error) {
	if a.Ajax == nil {
		return "", fmt.Errorf("js ajax: no transport configured")
	}
	ctx2 := context.Background()
	if cx != nil && cx.Ctx != nil {
		ctx2 = cx.Ctx
	}
	return a.Ajax(ctx2, req)
}

func valueToString(v goja.Value) string {
	if v == nil || goja.IsUndefined(v) || goja.IsNull(v) {
		return ""
	}
	switch t := v.Export().(type) {
	case string:
		return t
	case []byte:
		return string(t)
	case []any:
		parts := make([]string, 0, len(t))
		for _, item := range t {
			parts = append(parts, fmt.Sprint(item))
		}
		return strings.Join(parts, "\n")
	case map[string]any:
		return jsonToString(t)
	case int64:
		return strconv.FormatInt(t, 10)
	case float64:
		return strconv.FormatFloat(t, 'f', -1, 64)
	case bool:
		return strconv.FormatBool(t)
	}
	return v.String()
}

func normalizeHost(u string) string {
	u = strings.TrimSpace(u)
	if i := strings.Index(u, "://"); i >= 0 {
		u = u[i+3:]
	}
	if i := strings.IndexAny(u, "/?#"); i >= 0 {
		u = u[:i]
	}
	return strings.ToLower(u)
}
