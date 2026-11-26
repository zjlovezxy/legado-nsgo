package model

import "strings"

// ReplaceRule is a Legado content purification rule.
type ReplaceRule struct {
	Id          int64  `json:"id"`
	Name        string `json:"name"`
	Group       string `json:"group,omitempty"`
	Pattern     string `json:"pattern"`
	Replacement string `json:"replacement"`
	// Scope: 0 正文, 1 标题, 2 全部
	Scope     int  `json:"scope"`
	IsRegex   bool `json:"isRegex"`
	IsEnabled bool `json:"isEnabled"`
	OrderIdx  int  `json:"order"`
}

// ScopeNames maps scope ids to user facing labels.
func (r ReplaceRule) ScopeName() string {
	switch r.Scope {
	case 1:
		return "标题"
	case 2:
		return "全部"
	default:
		return "正文"
	}
}

// TxtTocRule is a Legado rule that recognises chapter headings in a local TXT.
type TxtTocRule struct {
	Id      int64  `json:"id"`
	Name    string `json:"name"`
	Rule    string `json:"rule"`
	Example string `json:"example,omitempty"`
	Enabled bool   `json:"enabled"`
	// Serial is the ordering index in legado-E's builtin table.
	Serial int `json:"serial,omitempty"`
}

// HttpTTS is an online TTS engine definition.
type HttpTTS struct {
	Id             int64  `json:"id"`
	Name           string `json:"name"`
	Url            string `json:"url"`
	ContentType    string `json:"contentType,omitempty"`
	ConcurrentRate string `json:"concurrentRate,omitempty"`
	LoginUrl       string `json:"loginUrl,omitempty"`
	Header         string `json:"header,omitempty"`
	// Charset hint for the request body/response.
	Charset string `json:"charset,omitempty"`
}

// ReadConfig stores reader typography, 1:1 with legado-E's ReadConfig.
type ReadConfig struct {
	// Name is the configuration profile name.
	Name              string  `json:"name,omitempty"`
	PageAnim          int     `json:"pageAnim"`
	UseDefaultFont    bool    `json:"useDefaultFont"`
	FontName          string  `json:"fontName,omitempty"`
	TextFontWeight    int     `json:"textFontWeight"`
	AutoSize          bool    `json:"autoSize"`
	TextSize          int     `json:"textSize"`
	TextLetterSpacing float32 `json:"textLetterSpacing"`
	TextIndent        float32 `json:"textIndent"`
	LineSpacing       float32 `json:"lineSpacingExtra"`
	ParagraphSpacing  float32 `json:"paragraphSpacing"`
	PaddingTop        float32 `json:"paddingTop"`
	PaddingBottom     float32 `json:"paddingBottom"`
	PaddingLeft       float32 `json:"paddingLeft"`
	PaddingRight      float32 `json:"paddingRight"`
	ShowHeaderFooter  bool    `json:"showHeaderFooter"`
	// Theme / background.
	ThemeMode   int    `json:"themeMode"` // 0 跟随系统 1 浅色 2 深色 3 护眼
	LightColor  string `json:"lightColor,omitempty"`
	DarkColor   string `json:"darkColor,omitempty"`
	TextColor   int    `json:"textColor"`
	ReadBgColor int    `json:"readBgColor"`
	TtsEngine   string `json:"ttsEngine,omitempty"`
	// Preload chapters around the current one.
	PreDownloadNum int  `json:"preDownloadNum"`
	ShareTag       bool `json:"shareTag,omitempty"`
	// Full-screen tap zones.
	HideStatusBar bool `json:"hideStatusBar,omitempty"`
}

// DefaultReadConfig returns the warm-paper defaults of the design spec.
func DefaultReadConfig() ReadConfig {
	return ReadConfig{
		Name:             "默认",
		PageAnim:         0,
		UseDefaultFont:   true,
		TextSize:         18,
		LineSpacing:      1.6,
		ParagraphSpacing: 8,
		PaddingTop:       24,
		PaddingBottom:    24,
		PaddingLeft:      22,
		PaddingRight:     22,
		ThemeMode:        1,
		LightColor:       "#f5efe2",
		DarkColor:        "#18181b",
		PreDownloadNum:   2,
	}
}

// WebDAVConfig describes a WebDAV backup target.
type WebDAVConfig struct {
	Enabled  bool   `json:"enabled"`
	Url      string `json:"url"`
	Account  string `json:"account"`
	Password string `json:"password"`
	Dir      string `json:"dir"`
	// AutoBackupSeconds: 0 disables the timer.
	AutoBackupSeconds int `json:"autoBackupSeconds"`
}

// NormalizeDir returns the remote directory with a trailing slash.
func (w WebDAVConfig) NormalizeDir() string {
	d := strings.TrimSpace(w.Dir)
	if d == "" {
		return "/legado/"
	}
	if !strings.HasPrefix(d, "/") {
		d = "/" + d
	}
	if !strings.HasSuffix(d, "/") {
		d += "/"
	}
	return d
}

// AppSettings holds desktop-level preferences.
type AppSettings struct {
	ThemeMode    int     `json:"themeMode"` // 0 跟随系统 1 浅色 2 深色 3 护眼
	FontScale    float32 `json:"fontScale"`
	WebServer    bool    `json:"webServer"`
	WebPort      int     `json:"webPort"`
	TTSPlaySpeed float32 `json:"ttsPlaySpeed"`
	SeedSources  bool    `json:"seedSources"`
}

// DefaultAppSettings returns the app defaults.
func DefaultAppSettings() AppSettings {
	return AppSettings{ThemeMode: 1, FontScale: 1, WebPort: 1122, TTSPlaySpeed: 1, SeedSources: true}
}
