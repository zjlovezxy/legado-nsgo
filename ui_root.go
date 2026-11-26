package main

import (
	"github.com/nsgo-dev/nsgo/core"
	"github.com/nsgo-dev/nsgo/icons/lucide"
	"github.com/nsgo-dev/nsgo/ui"
)

// RootView is the app shell: header, active tab page and the bottom tab bar.
func RootView(cx *core.Scope, app *AppState) core.Node {
	// The tree is rebuilt whenever anything it reads changes; NSGo nodes are
	// immutable props, so whole-tree rebuilds keep the UI in step with state.
	return core.Dynamic(func(cx *core.Scope) core.Node { return rootBody(cx, app) })
}

func rootBody(cx *core.Scope, app *AppState) core.Node {
	if app.reading.Get() {
		return ReaderView(cx, app)
	}
	if app.articleOpen.Get() {
		return ArticleView(cx, app)
	}
	colors := ui.ColorsOf(cx)

	var page core.Node
	switch app.tab.Get() {
	case tabShelf:
		page = ShelfView(cx, app)
	case tabSources:
		page = SourcesView(cx, app)
	case tabRss:
		page = RssView(cx, app)
	case tabSettings:
		page = SettingsView(cx, app)
	default:
		page = ShelfView(cx, app)
	}

	return core.View{
		Style:     core.Style{Direction: core.Column, FlexGrow: 1, FlexShrink: 1},
		StyleFunc: func() core.Style { return core.Style{Background: colors.Background()} },
		Children: []core.Node{
			topBar(cx, app),
			core.View{Style: core.Style{FlexGrow: 1, FlexShrink: 1, MinHeight: core.Pt(0)}, Children: []core.Node{page}},
			tabBar(cx, app),
		},
	}
}

func topBar(cx *core.Scope, app *AppState) core.Node {
	colors := ui.ColorsOf(cx)
	title := "阅读"
	subtitle := "书架"
	switch app.tab.Get() {
	case tabSources:
		subtitle = "书源"
	case tabRss:
		subtitle = "订阅"
	case tabSettings:
		subtitle = "设置"
	}

	status := app.status.Get()
	right := []core.Node{}
	if s := app.busy.Get(); s != "" {
		right = append(right, ui.Text(s, 12, ui.Medium, colors.Accent))
	} else if status != "" {
		right = append(right, core.Text{Content: status, MaxLines: 1,
			Style:     core.Style{FontSize: 12},
			StyleFunc: func() core.Style { return core.Style{Color: colors.Muted()} }})
	}

	return core.View{
		Style: core.Style{
			Direction: core.Row, AlignItems: core.AlignCenter,
			JustifyContent: core.JustifySpaceBetween,
			Padding:        core.Edges{Top: 14, Bottom: 12, Left: 20, Right: 20},
			Borders:        core.Edges{Bottom: 1},
			FlexShrink:     0,
		},
		StyleFunc: func() core.Style {
			return core.Style{Background: colors.Background(), BorderColors: core.EdgeColors{Bottom: colors.Line()}}
		},
		Children: []core.Node{
			row(10,
				core.View{
					Style: core.Style{
						Width: core.Pt(30), Height: core.Pt(30), CornerRadius: 9,
						AlignItems: core.AlignCenter, JustifyContent: core.JustifyCenter,
					},
					StyleFunc: func() core.Style { return core.Style{Background: colors.AccentFill()} },
					Children:  []core.Node{ui.Icon(lucide.BookOpen, 17, colors.OnAccent)},
				},
				col(0,
					ui.Text(title, 17, ui.Semibold, colors.Text),
					ui.Text(subtitle+" · Legado Go", 11, ui.Regular, colors.Faint),
				),
			),
			row(10, right...),
		},
	}
}

func tabBar(cx *core.Scope, app *AppState) core.Node {
	colors := ui.ColorsOf(cx)
	items := []struct {
		id   string
		text string
		icon func() *core.SVG
	}{
		{tabShelf, "书架", lucide.Library},
		{tabSources, "书源", lucide.BookOpen},
		{tabRss, "订阅", lucide.Rss},
		{tabSettings, "设置", lucide.Settings},
	}
	nodes := make([]core.Node, 0, len(items))
	for _, it := range items {
		it := it
		active := app.tab.Get() == it.id
		nodes = append(nodes, ui.Press{
			OnPress: func() { app.switchTab(it.id) },
			Style: core.Style{
				FlexGrow: 1, Padding: core.Symmetric(7, 10), CornerRadius: 14, Gap: 3,
				AlignItems: core.AlignCenter, Height: core.Pt(50),
			},
			StyleFunc: func() core.Style {
				if active {
					return core.Style{Background: colors.Surface()}
				}
				return core.Style{}
			},
			Children: []core.Node{
				ui.Icon(it.icon, 18, func() core.Color {
					if active {
						return colors.Accent()
					}
					return colors.Faint()
				}),
				core.Text{Content: it.text, Style: core.Style{FontSize: 11},
					StyleFunc: func() core.Style {
						c := colors.Muted()
						if active {
							c = colors.Accent()
						}
						return core.Style{Color: c, FontWeight: ui.Medium}
					}},
			},
		})
	}

	return core.View{
		Style: core.Style{
			Direction: core.Row, AlignItems: core.AlignCenter, Gap: 6,
			Padding: core.Edges{Top: 8, Bottom: 10, Left: 16, Right: 16},
			Borders: core.Edges{Top: 1}, FlexShrink: 0,
		},
		StyleFunc: func() core.Style {
			return core.Style{Background: colors.Background(), BorderColors: core.EdgeColors{Top: colors.Line()}}
		},
		Children: nodes,
	}
}
