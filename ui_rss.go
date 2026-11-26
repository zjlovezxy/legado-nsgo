package main

import (
	"strings"
	"time"

	"github.com/nsgo-dev/nsgo/core"
	"github.com/nsgo-dev/nsgo/icons/lucide"
	"github.com/nsgo-dev/nsgo/ui"

	"legado-nsgo/internal/model"
)

// RssView is the 订阅 tab: sources, refresh and the article stream.
func RssView(cx *core.Scope, app *AppState) core.Node {
	colors := ui.ColorsOf(cx)
	sources := app.rssSources.Get()
	articles := app.articles.Get()

	header := core.View{
		Style: core.Style{
			Direction: core.Row, AlignItems: core.AlignCenter, Gap: 8,
			Padding: core.Edges{Top: 12, Bottom: 8, Left: 20, Right: 20}, FlexShrink: 0,
		},
		Children: []core.Node{
			col(2,
				ui.Text("订阅", 16, ui.Semibold, colors.Text),
				ui.Text(itoa(len(sources))+" 个订阅源 · "+itoa(len(articles))+" 篇文章", 12, ui.Regular, colors.Muted),
			).withFlex(),
			ui.Button{Text: "添加订阅", Icon: lucide.Plus, Variant: ui.ButtonSecondary,
				OnPress: func() {
					if app.rssUrl.GetUntracked() == "" {
						app.rssUrl.Set(" ")
					} else {
						app.rssUrl.Set("")
					}
				}},
			ui.Button{Text: "刷新全部", Icon: lucide.RefreshCw, Variant: ui.ButtonPrimary,
				OnPress: app.refreshRss},
		},
	}

	children := []core.Node{header}
	if app.rssUrl.Get() != "" {
		children = append(children, rssAddPanel(cx, app))
	}

	pills := []core.Node{pill(cx, "全部", app.rssFilter.Get() == "", func() {
		app.rssFilter.Set("")
		app.reloadRss()
	})}
	for _, s := range sources {
		s := s
		label := s.SourceName
		if n := app.store.UnreadCount(s.SourceUrl); n > 0 {
			label = label + " · " + itoa(n)
		}
		pills = append(pills, pill(cx, label, app.rssFilter.Get() == s.SourceUrl, func() {
			app.rssFilter.Set(s.SourceUrl)
			app.reloadRss()
		}))
	}
	children = append(children, core.View{
		Style: core.Style{
			Direction: core.Row, Gap: 8, Wrap: core.Wrap,
			Padding: core.Edges{Bottom: 10, Left: 20, Right: 20}, FlexShrink: 0,
		},
		Children: pills,
	})

	if len(articles) == 0 {
		children = append(children, emptyState(cx, lucide.Rss, "还没有文章",
			"添加 RSS/Atom 订阅源后点「刷新全部」"))
	} else {
		children = append(children, core.View{
			Style: core.Style{FlexGrow: 1, FlexShrink: 1, MinHeight: core.Pt(0), Padding: core.Edges{Left: 20, Right: 20}},
			Children: []core.Node{
				ui.List{
					Style:         ui.FillRest,
					EstimatedSize: 68,
					Gap:           8,
					Count:         func() int { return len(articles) },
					Key:           func(i int) any { return articles[i].Origin + "|" + articles[i].Link },
					Row: func(cx *core.Scope, row core.ListRow) core.Node {
						i := row.Index()
						if i < 0 || i >= len(articles) {
							return core.View{}
						}
						return articleRow(cx, app, articles[i])
					},
				},
			},
		})
	}

	return core.View{Style: core.Style{Direction: core.Column, FlexGrow: 1, FlexShrink: 1}, Children: children}
}

func rssAddPanel(cx *core.Scope, app *AppState) core.Node {
	colors := ui.ColorsOf(cx)
	return core.View{
		Style: core.Style{Padding: core.Edges{Left: 20, Right: 20, Bottom: 12}, FlexShrink: 0},
		Children: []core.Node{
			core.View{
				Style:     cardStyle(cx),
				StyleFunc: func() core.Style { return core.Style{Background: colors.Surface()} },
				Children: []core.Node{
					ui.Text("添加订阅源", 14, ui.Semibold, colors.Text),
					ui.Input{
						Value:       func() string { return app.rssUrlDraft },
						OnChange:    func(s string) { app.rssUrlDraft = s },
						Placeholder: "https://example.com/feed.xml",
					},
					ui.Input{
						Value:       func() string { return app.rssNameDraft },
						OnChange:    func(s string) { app.rssNameDraft = s },
						Placeholder: "名称（可留空）",
					},
					row(8,
						ui.Button{Text: "添加", Variant: ui.ButtonPrimary,
							OnPress: func() {
								url := trimSpace(app.rssUrlDraft)
								if url == "" {
									return
								}
								app.addRssSource(url, trimSpace(app.rssNameDraft))
								app.rssUrlDraft = ""
								app.rssNameDraft = ""
								app.rssUrl.Set("")
							}},
						ui.Button{Text: "取消", Variant: ui.ButtonGhost,
							OnPress: func() {
								app.rssUrlDraft = ""
								app.rssNameDraft = ""
								app.rssUrl.Set("")
							}},
					),
				},
			},
		},
	}
}

func articleRow(cx *core.Scope, app *AppState, art model.RssArticle) core.Node {
	colors := ui.ColorsOf(cx)
	tint := coverTint(art.Title)
	unread := !art.Read
	return ui.Press{
		OnPress: func() { app.openArticle(art) },
		Style: core.Style{
			Padding: core.All(12), CornerRadius: 14, Gap: 12,
			Direction: core.Row, AlignItems: core.AlignCenter,
		},
		StyleFunc: func() core.Style { return core.Style{Background: colors.Surface()} },
		Children: []core.Node{
			core.View{
				Style:     core.Style{Width: core.Pt(4), Height: core.Pt(34), CornerRadius: 999},
				StyleFunc: func() core.Style { return core.Style{Background: tint} },
			},
			col(4,
				core.Text{Content: art.Title, MaxLines: 2, Style: core.Style{FontSize: 14, FontWeight: ui.Medium},
					StyleFunc: func() core.Style { return core.Style{Color: colors.Text()} }},
				row(6,
					core.Text{Content: originNameOf(app, art), MaxLines: 1, Style: core.Style{FontSize: 11},
						StyleFunc: func() core.Style { return core.Style{Color: colors.Faint()} }},
					core.Text{Content: "· " + formatWhen(art.PubDate), Style: core.Style{FontSize: 11},
						StyleFunc: func() core.Style { return core.Style{Color: colors.Faint()} }},
				),
			).withFlex(),
			func() core.Node {
				if !unread {
					return core.View{}
				}
				return core.View{
					Style:     core.Style{Width: core.Pt(7), Height: core.Pt(7), CornerRadius: 999},
					StyleFunc: func() core.Style { return core.Style{Background: colors.Danger()} },
				}
			}(),
		},
	}
}

// originNameOf resolves an article's source name.
func originNameOf(app *AppState, art model.RssArticle) string {
	for _, s := range app.rssSources.GetUntracked() {
		if s.SourceUrl != art.Origin {
			continue
		}
		if strings.TrimSpace(s.SourceName) != "" {
			return s.SourceName
		}
	}
	return hostOf(art.Origin)
}

// formatWhen renders a timestamp relative to now.
func formatWhen(ms int64) string {
	if ms <= 0 {
		return "未知时间"
	}
	t := time.UnixMilli(ms)
	d := time.Since(t)
	switch {
	case d < time.Minute:
		return "刚刚"
	case d < time.Hour:
		return itoa(int(d.Minutes())) + " 分钟前"
	case d < 24*time.Hour:
		return itoa(int(d.Hours())) + " 小时前"
	case d < 7*24*time.Hour:
		return itoa(int(d.Hours()/24)) + " 天前"
	default:
		return t.Format("2006-01-02")
	}
}
