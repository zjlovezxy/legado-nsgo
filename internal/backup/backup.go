// Package backup exports and imports a Legado-compatible backup document that
// holds the bookshelf, sources, subscriptions and rule sets.
package backup

import (
	"encoding/json"
	"fmt"
	"time"

	"legado-nsgo/internal/model"
	"legado-nsgo/internal/store"
)

// Payload mirrors the field names Legado uses in its .json backups so an
// export can be restored by either app.
type Payload struct {
	Version     int               `json:"version"`
	DeviceName  string            `json:"deviceName,omitempty"`
	BackupTime  int64             `json:"backupTime,omitempty"`
	Books       []json.RawMessage `json:"books,omitempty"`
	BookSources []json.RawMessage `json:"bookSources,omitempty"`
	BookGroups  []json.RawMessage `json:"bookGroups,omitempty"`
	RssSources  []json.RawMessage `json:"rssSources,omitempty"`
	ReplaceRule []json.RawMessage `json:"replaceRules,omitempty"`
	TxtTocRule  []json.RawMessage `json:"txtTocRules,omitempty"`
	HTTPTTS     []json.RawMessage `json:"httpTTS,omitempty"`
	ReadRecord  []json.RawMessage `json:"readRecord,omitempty"`
}

// Result summarises an import.
type Result struct {
	Books   int
	Sources int
	Rss     int
	Rules   int
	Groups  int
}

func raw(v any) (json.RawMessage, error) {
	b, err := json.Marshal(v)
	if err != nil {
		return nil, err
	}
	return json.RawMessage(b), nil
}

// Export serialises the whole library.
func Export(st *store.Store, deviceName string) (string, error) {
	p := Payload{Version: 1, DeviceName: deviceName, BackupTime: time.Now().UnixMilli()}

	books, err := st.Books(-1)
	if err != nil {
		return "", err
	}
	for _, b := range books {
		if r, err := raw(b); err == nil {
			p.Books = append(p.Books, r)
		}
	}

	sources, err := st.Sources()
	if err != nil {
		return "", err
	}
	for _, s := range sources {
		if s.RawJSON != "" {
			p.BookSources = append(p.BookSources, json.RawMessage(s.RawJSON))
			continue
		}
		if r, err := raw(s); err == nil {
			p.BookSources = append(p.BookSources, r)
		}
	}

	groups, err := st.Groups()
	if err != nil {
		return "", err
	}
	for _, g := range groups {
		if r, err := raw(g); err == nil {
			p.BookGroups = append(p.BookGroups, r)
		}
	}

	rssSources, err := st.RssSources()
	if err != nil {
		return "", err
	}
	for _, s := range rssSources {
		if s.RawJSON != "" {
			p.RssSources = append(p.RssSources, json.RawMessage(s.RawJSON))
			continue
		}
		if r, err := raw(s); err == nil {
			p.RssSources = append(p.RssSources, r)
		}
	}

	rules, err := st.ReplaceRules()
	if err != nil {
		return "", err
	}
	for _, r := range rules {
		if x, err := raw(r); err == nil {
			p.ReplaceRule = append(p.ReplaceRule, x)
		}
	}

	txtRules, err := st.TxtTocRules()
	if err != nil {
		return "", err
	}
	for _, r := range txtRules {
		if x, err := raw(r); err == nil {
			p.TxtTocRule = append(p.TxtTocRule, x)
		}
	}

	tts, err := st.HttpTTSEngines()
	if err != nil {
		return "", err
	}
	for _, e := range tts {
		if x, err := raw(e); err == nil {
			p.HTTPTTS = append(p.HTTPTTS, x)
		}
	}

	b, err := json.MarshalIndent(p, "", "  ")
	if err != nil {
		return "", err
	}
	return string(b), nil
}

// Import restores a backup document, skipping entries already present.
func Import(st *store.Store, data string) (Result, error) {
	var p Payload
	if err := json.Unmarshal([]byte(data), &p); err != nil {
		return Result{}, fmt.Errorf("无法解析备份文件: %w", err)
	}
	var res Result

	for _, r := range p.BookGroups {
		var g model.BookGroup
		if err := json.Unmarshal(r, &g); err != nil || g.GroupName == "" {
			continue
		}
		if err := st.SaveGroup(g); err == nil {
			res.Groups++
		}
	}
	for _, r := range p.Books {
		var b model.Book
		if err := json.Unmarshal(r, &b); err != nil || b.BookUrl == "" {
			continue
		}
		if err := st.SaveBook(b); err == nil {
			res.Books++
		}
	}
	for _, r := range p.BookSources {
		var s model.BookSource
		if err := json.Unmarshal(r, &s); err != nil || s.BookSourceUrl == "" {
			continue
		}
		s.RawJSON = string(r)
		if err := st.SaveSource(s); err == nil {
			res.Sources++
		}
	}
	for _, r := range p.RssSources {
		var s model.RssSource
		if err := json.Unmarshal(r, &s); err != nil || s.SourceUrl == "" {
			continue
		}
		s.RawJSON = string(r)
		if err := st.SaveRssSource(s); err == nil {
			res.Rss++
		}
	}
	for _, r := range p.ReplaceRule {
		var rule model.ReplaceRule
		if err := json.Unmarshal(r, &rule); err != nil || rule.Pattern == "" {
			continue
		}
		if _, err := st.SaveReplaceRule(rule); err == nil {
			res.Rules++
		}
	}
	for _, r := range p.TxtTocRule {
		var rule model.TxtTocRule
		if err := json.Unmarshal(r, &rule); err != nil || rule.Name == "" {
			continue
		}
		if _, err := st.SaveTxtTocRule(rule); err == nil {
			res.Rules++
		}
	}
	for _, r := range p.HTTPTTS {
		var e model.HttpTTS
		if err := json.Unmarshal(r, &e); err != nil || e.Name == "" {
			continue
		}
		_, _ = st.SaveHttpTTS(e)
	}
	return res, nil
}
