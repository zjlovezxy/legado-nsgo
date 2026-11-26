package model

// BookSource is a Legado/legado-E book source. Field names and JSON tags
// follow legado-E's Kotlin data class exactly so community sources import
// without transformation.
type BookSource struct {
	BookSourceName    string        `json:"bookSourceName"`
	BookSourceUrl     string        `json:"bookSourceUrl"`
	BookSourceGroup   string        `json:"bookSourceGroup,omitempty"`
	BookSourceType    int           `json:"bookSourceType"`
	BookSourceComment string        `json:"bookSourceComment,omitempty"`
	CustomOrder       int           `json:"customOrder"`
	Enabled           bool          `json:"enabled"`
	EnabledExplore    bool          `json:"enabledExplore"`
	EnabledCookieJar  *bool         `json:"enabledCookieJar,omitempty"`
	ConcurrentRate    string        `json:"concurrentRate,omitempty"`
	Header            string        `json:"header,omitempty"`
	LoginUrl          string        `json:"loginUrl,omitempty"`
	LoginUi           string        `json:"loginUi,omitempty"`
	LoginCheckJs      string        `json:"loginCheckJs,omitempty"`
	CoverDecodeJs     string        `json:"coverDecodeJs,omitempty"`
	BookUrlPattern    string        `json:"bookUrlPattern,omitempty"`
	SearchUrl         string        `json:"searchUrl,omitempty"`
	ExploreUrl        string        `json:"exploreUrl,omitempty"`
	LastUpdateTime    int64         `json:"lastUpdateTime"`
	RespondTime       int64         `json:"respondTime"`
	Weight            int           `json:"weight"`
	ExploreScreen     string        `json:"exploreScreen,omitempty"`
	RuleSearch        *SearchRule   `json:"ruleSearch,omitempty"`
	RuleExplore       *ExploreRule  `json:"ruleExplore,omitempty"`
	RuleBookInfo      *BookInfoRule `json:"ruleBookInfo,omitempty"`
	RuleToc           *TocRule      `json:"ruleToc,omitempty"`
	RuleContent       *ContentRule  `json:"ruleContent,omitempty"`
	EventListener     bool          `json:"eventListener,omitempty"`
	VariableComment   string        `json:"variableComment,omitempty"`
	JsLib             string        `json:"jsLib,omitempty"`
	// RawJSON holds the source's original JSON verbatim so that fields this
	// build does not model survive an export.
	RawJSON string `json:"-"`
}

// CookieJarEnabled reports whether the source wants a persisted cookie jar.
func (s *BookSource) CookieJarEnabled() bool {
	return s.EnabledCookieJar == nil || *s.EnabledCookieJar
}

// SearchRule extracts search results.
type SearchRule struct {
	CheckKeyWord string `json:"checkKeyWord,omitempty"`
	BookList     string `json:"bookList,omitempty"`
	Name         string `json:"name,omitempty"`
	Author       string `json:"author,omitempty"`
	Kind         string `json:"kind,omitempty"`
	WordCount    string `json:"wordCount,omitempty"`
	LastChapter  string `json:"lastChapter,omitempty"`
	Intro        string `json:"intro,omitempty"`
	CoverUrl     string `json:"coverUrl,omitempty"`
	BookUrl      string `json:"bookUrl,omitempty"`
}

// ExploreRule extracts discovery listings.
type ExploreRule struct {
	BookList    string `json:"bookList,omitempty"`
	Name        string `json:"name,omitempty"`
	Author      string `json:"author,omitempty"`
	Kind        string `json:"kind,omitempty"`
	WordCount   string `json:"wordCount,omitempty"`
	LastChapter string `json:"lastChapter,omitempty"`
	Intro       string `json:"intro,omitempty"`
	CoverUrl    string `json:"coverUrl,omitempty"`
	BookUrl     string `json:"bookUrl,omitempty"`
}

// BookInfoRule extracts a book's detail page.
type BookInfoRule struct {
	Init         string `json:"init,omitempty"`
	Name         string `json:"name,omitempty"`
	Author       string `json:"author,omitempty"`
	Kind         string `json:"kind,omitempty"`
	WordCount    string `json:"wordCount,omitempty"`
	LastChapter  string `json:"lastChapter,omitempty"`
	Intro        string `json:"intro,omitempty"`
	CoverUrl     string `json:"coverUrl,omitempty"`
	TocUrl       string `json:"tocUrl,omitempty"`
	CanReName    string `json:"canReName,omitempty"`
	DownloadUrls string `json:"downloadUrls,omitempty"`
}

// TocRule extracts a chapter list.
type TocRule struct {
	PreUpdateJs string `json:"preUpdateJs,omitempty"`
	ChapterList string `json:"chapterList,omitempty"`
	ChapterName string `json:"chapterName,omitempty"`
	ChapterUrl  string `json:"chapterUrl,omitempty"`
	FormatJs    string `json:"formatJs,omitempty"`
	IsVolume    string `json:"isVolume,omitempty"`
	BaseUrl     string `json:"baseUrl,omitempty"`
	NextTocUrl  string `json:"nextTocUrl,omitempty"`
}

// ContentRule extracts chapter text.
type ContentRule struct {
	Content        string `json:"content,omitempty"`
	Title          string `json:"title,omitempty"`
	NextContentUrl string `json:"nextContentUrl,omitempty"`
	WebJs          string `json:"webJs,omitempty"`
	SourceRegex    string `json:"sourceRegex,omitempty"`
	ReplaceRegex   string `json:"replaceRegex,omitempty"`
	ImageStyle     string `json:"imageStyle,omitempty"`
	PayAction      string `json:"payAction,omitempty"`
}

// ExploreCategory is one entry of a source's explore listing menu.
type ExploreCategory struct {
	Title string        `json:"title"`
	Url   string        `json:"url"`
	Style *ExploreStyle `json:"style,omitempty"`
}

// ExploreStyle carries the layout hints of an explore category.
type ExploreStyle struct {
	LayoutFill        string `json:"layout_flexGrow,omitempty"`
	LayoutBasis       string `json:"layout_flexBasisPercent,omitempty"`
	LayoutOrientation string `json:"layout_orientation,omitempty"`
}
