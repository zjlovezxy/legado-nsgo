package main

import (
	"strings"

	"github.com/nsgo-dev/nsgo/core"
	"github.com/nsgo-dev/nsgo/icons/lucide"
	"github.com/nsgo-dev/nsgo/ui"

	"legado-nsgo/internal/model"
)

// ReaderView is the chapter reader.
func ReaderView(cx *core.Scope, app *AppState) core.Node {
	colors := ui.ColorsOf(cx)
	cfg := app.readConfig.Get()
	b := app.book.Get()
	chapters := app.chapters.Get()
	idx := app.index.Get()

	name := "阅读"
	chapterTitle := ""
	total := len(chapters)
	if b != nil {
		name = b.Name
	}
	if idx >= 0 && idx < total {
		chapterTitle = chapters[idx].Title
	}

	head := core.View{
		Style: core.Style{
			Direction: core.Row, AlignItems: core.AlignCenter, Gap: 10,
			Padding: core.Edges{Top: 12, Bottom: 10, Left: 16, Right: 16},
			Borders: core.Edges{Bottom: 1}, FlexShrink: 0,
		},
		StyleFunc: func() core.Style {
			return core.Style{Background: paper(cx), BorderColors: core.EdgeColors{Bottom: colors.Line()}}
		},
		Children: []core.Node{
			ui.IconButton{Icon: lucide.ChevronLeft, Label: "返回", Size: 30, OnPress: app.closeReader},
			col(1,
				core.Text{Content: name, MaxLines: 1, Style: core.Style{FontSize: 14, FontWeight: ui.Semibold},
					StyleFunc: func() core.Style { return core.Style{Color: colors.Text()} }},
				core.Text{Content: chapterTitle, MaxLines: 1, Style: core.Style{FontSize: 11},
					StyleFunc: func() core.Style { return core.Style{Color: colors.Faint()} }},
			).withFlex(),
			ui.IconButton{Icon: lucide.List, Label: "目录", Size: 30,
				OnPress: func() { app.tocOpen.Set(!app.tocOpen.GetUntracked()) }},
			ui.IconButton{Icon: lucide.RefreshCw, Label: "刷新目录", Size: 30,
				OnPress: app.refreshCurrentBook},
		},
	}

	var body core.Node
	if app.tocOpen.Get() {
		body = tocPanel(cx, app)
	} else {
		body = readerBody(cx, app, cfg)
	}

	return core.View{
		Style:     core.Style{Direction: core.Column, FlexGrow: 1, FlexShrink: 1},
		StyleFunc: func() core.Style { return core.Style{Background: paper(cx)} },
		Children: []core.Node{
			head,
			core.View{Style: core.Style{FlexGrow: 1, FlexShrink: 1, MinHeight: core.Pt(0)}, Children: []core.Node{body}},
			readerFooter(cx, app),
		},
	}
}

// paraStyle is the reading typography from the read config.
func paraStyle(cfg model.ReadConfig, color core.Color) core.Style {
	size := cfg.TextSize
	if size <= 0 {
		size = 18
	}
	line := cfg.LineSpacing
	if line <= 0 {
		line = 1.7
	}
	return core.Style{
		FontSize:   core.Points(size),
		LineHeight: core.Points(float32(size) * line),
		Color:      color,
	}
}

func readerBody(cx *core.Scope, app *AppState, cfg model.ReadConfig) core.Node {
	colors := ui.ColorsOf(cx)
	text := app.content.Get()
	loading := app.loadText.Get()

	if text == "" {
		if loading {
			return emptyState(cx, lucide.BookOpen, "正在加载正文…", "解析书源规则并抓取章节内容")
		}
		return emptyState(cx, lucide.BookOpen, "正文为空", "可在「书源」中调试该源的正文规则")
	}

	paras := splitParagraphs(text)
	nodes := make([]core.Node, 0, len(paras)+1)
	for _, p := range paras {
		nodes = append(nodes, core.Text{
			Content: p,
			Style:   paraStyle(cfg, colors.Text()),
			StyleFunc: func() core.Style {
				return core.Style{Color: colors.Text()}
			},
		})
	}
	nodes = append(nodes, core.View{Style: core.Style{Height: core.Pt(60)}})

	return ui.ScrollView{
		Style:        ui.FillRest,
		ContentStyle: core.Style{Padding: core.Edges{Top: 22, Bottom: 20, Left: 26, Right: 26}, Gap: 14},
		Children:     nodes,
	}
}

// splitParagraphs trims and drops blank lines.
func splitParagraphs(text string) []string {
	raw := strings.Split(strings.ReplaceAll(text, "\r\n", "\n"), "\n")
	out := make([]string, 0, len(raw))
	for _, line := range raw {
		line = strings.TrimSpace(line)
		if line == "" {
			continue
		}
		out = append(out, line)
	}
	if len(out) == 0 {
		return []string{strings.TrimSpace(text)}
	}
	return out
}

func tocPanel(cx *core.Scope, app *AppState) core.Node {
	colors := ui.ColorsOf(cx)
	chapters := app.chapters.Get()
	cur := app.index.Get()
	if len(chapters) == 0 {
		return emptyState(cx, lucide.List, "目录为空", "点右上角刷新目录重新抓取")
	}
	return ui.List{
		Style:         ui.FillRest,
		EstimatedSize: 46,
		Gap:           2,
		Header: core.View{
			Style: core.Style{Padding: core.Edges{Top: 10, Bottom: 8, Left: 24, Right: 24}},
			Children: []core.Node{
				ui.Text("目录 · 共 "+itoa(len(chapters))+" 章", 12, ui.Medium, colors.Muted),
			},
		},
		Count: func() int { return len(chapters) },
		Key:   func(i int) any { return chapters[i].Index },
		Row: func(cx *core.Scope, row core.ListRow) core.Node {
			i := row.Index()
			if i < 0 || i >= len(chapters) {
				return core.View{}
			}
			ch := chapters[i]
			active := i == cur
			return ui.Press{
				OnPress: func() { app.jumpTo(i) },
				Style: core.Style{
					Padding: core.Symmetric(10, 24), Gap: 8,
					Direction: core.Row, AlignItems: core.AlignCenter,
				},
				StyleFunc: func() core.Style {
					if active {
						return core.Style{Background: colors.Surface()}
					}
					return core.Style{}
				},
				Children: []core.Node{
					core.Text{Content: ch.Title, MaxLines: 1, Style: core.Style{FontSize: 13},
						StyleFunc: func() core.Style {
							c := colors.Text()
							if active {
								c = colors.Accent()
							}
							return core.Style{Color: c}
						}},
					core.View{Style: core.Style{FlexGrow: 1}},
					core.Text{Content: itoa(ch.Index + 1), Style: core.Style{FontSize: 11},
						StyleFunc: func() core.Style { return core.Style{Color: colors.Faint()} }},
				},
			}
		},
	}
}

func readerFooter(cx *core.Scope, app *AppState) core.Node {
	colors := ui.ColorsOf(cx)
	chapters := app.chapters.Get()
	idx := app.index.Get()
	total := len(chapters)
	pct := 0
	if total > 0 {
		pct = int(float64(idx+1) * 100 / float64(total))
	}

	return core.View{
		Style: core.Style{
			Direction: core.Row, AlignItems: core.AlignCenter, Gap: 10,
			Padding: core.Symmetric(8, 18), Borders: core.Edges{Top: 1}, FlexShrink: 0,
		},
		StyleFunc: func() core.Style {
			return core.Style{Background: paper(cx), BorderColors: core.EdgeColors{Top: colors.Line()}}
		},
		Children: []core.Node{
			ui.Button{Text: "上一章", Variant: ui.ButtonGhost, Icon: lucide.ChevronLeft,
				Disabled: func() bool { return idx <= 0 },
				OnPress:  func() { app.chapter(-1) }},
			core.View{Style: core.Style{FlexGrow: 1, AlignItems: core.AlignCenter}, Children: []core.Node{
				core.Text{Content: "第 " + itoa(idx+1) + "/" + itoa(total) + " 章 · " + itoa(pct) + "%",
					Style:     core.Style{FontSize: 12},
					StyleFunc: func() core.Style { return core.Style{Color: colors.Muted()} }},
			}},
			ui.Button{Text: "下一章", Variant: ui.ButtonGhost, Icon: lucide.ChevronRight,
				Disabled: func() bool { return idx >= total-1 },
				OnPress:  func() { app.chapter(1) }},
		},
	}
}

// ArticleView renders one RSS article.
func ArticleView(cx *core.Scope, app *AppState) core.Node {
	colors := ui.ColorsOf(cx)
	cfg := app.readConfig.Get()
	body := app.articleBody.Get()

	head := core.View{
		Style: core.Style{
			Direction: core.Row, AlignItems: core.AlignCenter, Gap: 10,
			Padding: core.Edges{Top: 12, Bottom: 10, Left: 16, Right: 16},
			Borders: core.Edges{Bottom: 1}, FlexShrink: 0,
		},
		StyleFunc: func() core.Style {
			return core.Style{Background: paper(cx), BorderColors: core.EdgeColors{Bottom: colors.Line()}}
		},
		Children: []core.Node{
			ui.IconButton{Icon: lucide.ChevronLeft, Label: "返回", Size: 30,
				OnPress: func() { app.articleOpen.Set(false) }},
			core.Text{Content: app.articleTitle.Get(), MaxLines: 2,
				Style:     core.Style{FontSize: 14, FontWeight: ui.Semibold, FlexGrow: 1},
				StyleFunc: func() core.Style { return core.Style{Color: colors.Text()} }},
			ui.IconButton{Icon: lucide.RefreshCw, Label: "重新抓取", Size: 30,
				OnPress: func() {
					link := app.articleSrc.GetUntracked()
					if link == "" {
						return
					}
					art := model.RssArticle{Link: link, Title: app.articleTitle.GetUntracked()}
					app.openArticle(art)
				}},
		},
	}

	var content core.Node
	if strings.TrimSpace(body) == "" {
		content = emptyState(cx, lucide.Rss, "正在加载文章…", "抓取原文并套用正文规则")
	} else {
		paras := splitParagraphs(body)
		nodes := make([]core.Node, 0, len(paras)+1)
		for _, p := range paras {
			nodes = append(nodes, core.Text{Content: p, Style: paraStyle(cfg, colors.Text())})
		}
		nodes = append(nodes, core.View{Style: core.Style{Height: core.Pt(50)}})
		content = ui.ScrollView{
			Style:        ui.FillRest,
			ContentStyle: core.Style{Padding: core.Edges{Top: 20, Bottom: 20, Left: 26, Right: 26}, Gap: 12},
			Children:     nodes,
		}
	}

	return core.View{
		Style:     core.Style{Direction: core.Column, FlexGrow: 1, FlexShrink: 1},
		StyleFunc: func() core.Style { return core.Style{Background: paper(cx)} },
		Children: []core.Node{
			head,
			core.View{Style: core.Style{FlexGrow: 1, FlexShrink: 1, MinHeight: core.Pt(0)}, Children: []core.Node{content}},
		},
	}
}
