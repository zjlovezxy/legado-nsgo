// Package model holds the Legado 3.0 compatible data entities.
//
// Every exported field carries a JSON tag equal to the Kotlin data class
// property in Luoyacheng/legado-E, so that imports and exports round-trip
// byte compatible field names with the community rule ecosystem.
package model

// BookType mirrors Legado's BookType enum.
const (
	BookTypeText  = 0 // 文本
	BookTypeAudio = 1 // 有声
	BookTypeImage = 2 // 图片 (漫画)
	BookTypeFile  = 3 // 文件
)

// Book is a bookshelf entry, 1:1 with legado-E's Book entity.
type Book struct {
	BookUrl            string      `json:"bookUrl"`
	TocUrl             string      `json:"tocUrl"`
	Origin             string      `json:"origin"`
	OriginName         string      `json:"originName"`
	Name               string      `json:"name"`
	Author             string      `json:"author"`
	Kind               string      `json:"kind,omitempty"`
	CustomTag          string      `json:"customTag,omitempty"`
	CoverUrl           string      `json:"coverUrl,omitempty"`
	Intro              string      `json:"intro,omitempty"`
	Charset            string      `json:"charset,omitempty"`
	LatestChapterTitle string      `json:"latestChapterTitle,omitempty"`
	LatestChapterTime  int64       `json:"latestChapterTime,omitempty"`
	LastCheckTime      int64       `json:"lastCheckTime,omitempty"`
	TotalChapterNum    int         `json:"totalChapterNum,omitempty"`
	Type               int         `json:"type"`
	Group              int64       `json:"group"`
	DurChapterTitle    string      `json:"durChapterTitle,omitempty"`
	DurChapterIndex    int         `json:"durChapterIndex"`
	DurChapterPos      int         `json:"durChapterPos"`
	DurChapterTime     int64       `json:"durChapterTime,omitempty"`
	Order              int64       `json:"order"`
	OriginOrder        int         `json:"originOrder"`
	CanUpdate          bool        `json:"canUpdate"`
	Variable           string      `json:"variable,omitempty"`
	ReadConfig         *ReadConfig `json:"readConfig,omitempty"`
	SyncTime           int64       `json:"syncTime,omitempty"`
	InfoHtml           string      `json:"infoHtml,omitempty"`
	TocHtml            string      `json:"tocHtml,omitempty"`
	WordCount          string      `json:"wordCount,omitempty"`
	// LatestChapterCount is the number of chapters unseen since the last
	// shelf refresh. It is a legado-E UI concern persisted for convenience.
	LatestChapterCount int `json:"latestChapterCount,omitempty"`
}

// BookChapter is one row of a book's table of contents.
type BookChapter struct {
	Url         string `json:"url"`
	Title       string `json:"title"`
	BookUrl     string `json:"bookUrl"`
	Index       int    `json:"index"`
	ResourceUrl string `json:"resourceUrl,omitempty"`
	Tag         string `json:"tag,omitempty"`
	// Start/End are byte offsets into a local file (TXT/EPUB), -1 online.
	Start int64 `json:"start,omitempty"`
	End   int64 `json:"end,omitempty"`
	// StartFragmentId/EndFragmentId address an EPUB spine item.
	StartFragmentId string `json:"startFragmentId,omitempty"`
	EndFragmentId   string `json:"endFragmentId,omitempty"`
	Variable        string `json:"variable,omitempty"`
	IsVolume        bool   `json:"isVolume,omitempty"`
	BaseUrl         string `json:"baseUrl,omitempty"`
}

// BookGroup is a bookshelf group.
type BookGroup struct {
	GroupId   int64  `json:"groupId"`
	GroupName string `json:"groupName"`
	Order     int    `json:"order"`
	Show      bool   `json:"show"`
}

// Bookmark is a reading bookmark or note.
type Bookmark struct {
	Id           int64  `json:"id"`
	BookUrl      string `json:"bookUrl,omitempty"`
	BookName     string `json:"bookName"`
	BookAuthor   string `json:"bookAuthor"`
	ChapterIndex int    `json:"chapterIndex"`
	ChapterName  string `json:"chapterName"`
	BookText     string `json:"bookText"`
	Content      string `json:"content"`
	Time         int64  `json:"time"`
}

// ReadRecord is one day of reading statistics.
type ReadRecord struct {
	Date        string `json:"date"` // YYYY-MM-DD
	BookName    string `json:"bookName"`
	ReadSeconds int    `json:"readSeconds"`
}

// SearchBook is a search result before it is put on the shelf.
type SearchBook struct {
	BookUrl            string `json:"bookUrl"`
	Origin             string `json:"origin"`
	OriginName         string `json:"originName"`
	Name               string `json:"name"`
	Author             string `json:"author"`
	Kind               string `json:"kind,omitempty"`
	CoverUrl           string `json:"coverUrl,omitempty"`
	Intro              string `json:"intro,omitempty"`
	WordCount          string `json:"wordCount,omitempty"`
	LatestChapterTitle string `json:"latestChapterTitle,omitempty"`
	Type               int    `json:"type"`
	Variable           string `json:"variable,omitempty"`
	OriginOrder        int    `json:"originOrder"`
	// RespondTime is how long the source took, in ms.
	RespondTime int64 `json:"respondTime,omitempty"`
}

// ExploreBook is one entry of a discovery listing.
type ExploreBook struct {
	BookUrl            string `json:"bookUrl"`
	Origin             string `json:"origin"`
	OriginName         string `json:"originName"`
	Name               string `json:"name"`
	Author             string `json:"author"`
	Kind               string `json:"kind,omitempty"`
	CoverUrl           string `json:"coverUrl,omitempty"`
	Intro              string `json:"intro,omitempty"`
	WordCount          string `json:"wordCount,omitempty"`
	LatestChapterTitle string `json:"latestChapterTitle,omitempty"`
	Type               int    `json:"type"`
	Variable           string `json:"variable,omitempty"`
}
