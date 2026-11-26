package model

// RssSource is a Legado RSS subscription source.
type RssSource struct {
	SourceUrl        string `json:"sourceUrl"`
	SourceName       string `json:"sourceName"`
	SourceGroup      string `json:"sourceGroup,omitempty"`
	SourceIcon       string `json:"sourceIcon,omitempty"`
	SourceComment    string `json:"sourceComment,omitempty"`
	Enabled          bool   `json:"enabled"`
	EnabledCookieJar *bool  `json:"enabledCookieJar,omitempty"`
	SortUrl          string `json:"sortUrl,omitempty"`
	SingleUrl        bool   `json:"singleUrl,omitempty"`
	ConcurrentRate   string `json:"concurrentRate,omitempty"`
	Header           string `json:"header,omitempty"`
	LoginUrl         string `json:"loginUrl,omitempty"`
	LoginUi          string `json:"loginUi,omitempty"`
	LoginCheckJs     string `json:"loginCheckJs,omitempty"`
	JsLib            string `json:"jsLib,omitempty"`
	Type             int    `json:"type"`
	LastUpdateTime   int64  `json:"lastUpdateTime"`
	CustomOrder      int    `json:"customOrder"`
	RuleArticles     string `json:"ruleArticles,omitempty"`
	RuleNextPage     string `json:"ruleNextPage,omitempty"`
	RuleTitle        string `json:"ruleTitle,omitempty"`
	RulePubDate      string `json:"rulePubDate,omitempty"`
	RuleDescription  string `json:"ruleDescription,omitempty"`
	RuleImage        string `json:"ruleImage,omitempty"`
	RuleLink         string `json:"ruleLink,omitempty"`
	RuleContent      string `json:"ruleContent,omitempty"`
	RuleAuthor       string `json:"ruleAuthor,omitempty"`
	RuleCategory     string `json:"ruleCategory,omitempty"`
	RuleVideo        string `json:"ruleVideo,omitempty"`
	// RawJSON preserves unknown fields on export.
	RawJSON string `json:"-"`
}

// RssArticle is one fetched subscription article.
type RssArticle struct {
	Origin      string `json:"origin"`
	Sort        string `json:"sort"`
	Title       string `json:"title"`
	Link        string `json:"link"`
	PubDate     int64  `json:"pubDate"`
	Description string `json:"description,omitempty"`
	Content     string `json:"content,omitempty"`
	Image       string `json:"image,omitempty"`
	Author      string `json:"author,omitempty"`
	Category    string `json:"category,omitempty"`
	Read        bool   `json:"read"`
	// Variable is the per-article js context persisted for deferred parsing.
	Variable string `json:"variable,omitempty"`
	Star     bool   `json:"star,omitempty"`
}
