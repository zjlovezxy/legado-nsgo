package main

import (
	"sort"

	"github.com/nsgo-dev/nsgo/core"
	"github.com/nsgo-dev/nsgo/icons/lucide"
	"github.com/nsgo-dev/nsgo/ui"

	"legado-nsgo/internal/model"
)

// ShelfView is the bookshelf: search, groups and the book list.
func ShelfView(cx *core.Scope, app *AppState) core.Node {

	searchBar := core.View{
		Style: core.Style{
			Direction: core.Row, AlignItems: core.AlignCenter, Gap: 8,
			Padding:    core.Edges{Top: 12, Bottom: 10, Left: 20, Right: 20},
			FlexShrink: 0,
		},
		Children: []core.Node{
			ui.Input{
				Value:       func() string { return app.searchText },
				OnChange:    func(s string) { app.searchText = s },
				OnSubmit:    func(s string) { app.search(s) },
				Placeholder: "搜索书名或作者，回车在全部启用书源中并发检索…",
				Style:       core.Style{FlexGrow: 1, FlexShrink: 1},
			},
			ui.Button{
				Text: "搜索", Icon: lucide.Search, Busy: app.searching.Get,
				OnPress: func() { app.search(app.searchText) },
			},
			core.Show{
				When: func() bool { return app.searchKey.Get() != "" },
				Then: func(cx *core.Scope) core.Node {
					return ui.IconButton{
						Icon: lucide.X, Label: "清空搜索", Size: 30,
						OnPress: func() {
							app.searchText = ""
							app.search("")
						},
					}
				},
			},
			ui.IconButton{
				Icon: lucide.FileText, Label: "导入本地 TXT", Size: 30,
				OnPress: func() {
					cx.PickFiles(core.PickFilesOptions{Types: []string{".txt"}}, func(files []core.File, err error) {
						if err != nil || len(files) == 0 {
							return
						}
						app.importTxt(files[0].Path)
					})
				},
			},
		},
	}

	if searching := app.searchKey.Get(); searching != "" {
		if results := app.searchResult.Get(); app.searching.Get() || len(results) > 0 {
			return core.View{
				Style: core.Style{Direction: core.Column, FlexGrow: 1, FlexShrink: 1},
				Children: []core.Node{
					searchBar,
					core.View{Style: core.Style{FlexGrow: 1, FlexShrink: 1, MinHeight: core.Pt(0)}, Children: []core.Node{searchResults(cx, app)}},
				},
			}
		}
	}

	books := app.shelf.Get()
	groups := app.groups.Get()

	pills := []core.Node{pill(cx, "全部", app.shelfGroup.Get() == groupAllBooks, func() { app.selectGroup(groupAllBooks) })}
	for _, g := range groups {
		g := g
		label := g.GroupName
		if n := app.store.BookCountInGroup(g.GroupId); n > 0 {
			label = label + " " + itoa(n)
		}
		pills = append(pills, pill(cx, label, app.shelfGroup.Get() == g.GroupId, func() { app.selectGroup(g.GroupId) }))
	}

	header := core.View{
		Style: core.Style{
			Padding: core.Edges{Bottom: 10, Left: 20, Right: 20}, Gap: 10, FlexShrink: 0,
		},
		Children: []core.Node{
			continueReading(cx, app, books),
			core.View{Style: core.Style{Direction: core.Row, Gap: 8, Wrap: core.Wrap}, Children: pills},
		},
	}

	var body core.Node
	if len(books) == 0 {
		body = emptyState(cx, lucide.Library, "书架还是空的", "先到「书源」导入 Legado 书源，再搜索书籍加入书架")
	} else {
		body = bookList(cx, app, books)
	}

	return core.View{
		Style: core.Style{Direction: core.Column, FlexGrow: 1, FlexShrink: 1},
		Children: []core.Node{
			searchBar,
			header,
			core.View{
				Style:    core.Style{FlexGrow: 1, FlexShrink: 1, MinHeight: core.Pt(0), Padding: core.Edges{Left: 20, Right: 20}},
				Children: []core.Node{body},
			},
		},
	}
}

// continueReading shows the most recently read book.
func continueReading(cx *core.Scope, app *AppState, books []model.Book) core.Node {
	colors := ui.ColorsOf(cx)
	var latest *model.Book
	for i := range books {
		b := &books[i]
		if latest == nil || b.DurChapterTime > latest.DurChapterTime {
			latest = b
		}
	}
	if latest == nil || latest.DurChapterTime == 0 {
		return core.View{Style: core.Style{Height: core.Pt(0)}}
	}
	b := *latest
	pct := int(b.Progress() * 100)
	sub := "上次读到 " + itoa(pct) + "%"
	if b.DurChapterTitle != "" {
		sub = b.DurChapterTitle + " · " + itoa(pct) + "%"
	}
	return core.View{
		Style:     core.Style{Padding: core.All(14), CornerRadius: 18, Gap: 12, Direction: core.Row, AlignItems: core.AlignCenter},
		StyleFunc: func() core.Style { return core.Style{Background: colors.AccentFill()} },
		Children: []core.Node{
			col(4,
				core.Text{Content: "继续阅读", Style: core.Style{FontSize: 11, FontWeight: ui.Medium},
					StyleFunc: func() core.Style { return core.Style{Color: core.RGBA(0xffffff, 0.75)} }},
				core.Text{Content: b.Name, Style: core.Style{FontSize: 16, FontWeight: ui.Semibold},
					StyleFunc: func() core.Style { return core.Style{Color: core.RGBA(0xffffff, 0.98)} }},
				core.Text{Content: sub, Style: core.Style{FontSize: 12}, MaxLines: 1,
					StyleFunc: func() core.Style { return core.Style{Color: core.RGBA(0xffffff, 0.72)} }},
			).withFlex(),
			ui.Button{
				Text:    "接着读",
				Variant: ui.ButtonOutline,
				OnPress: func() { app.openBook(&b) },
			},
		},
	}
}

// bookList is the virtualised shelf list.
func bookList(cx *core.Scope, app *AppState, books []model.Book) core.Node {
	sorted := make([]model.Book, len(books))
	copy(sorted, books)
	sort.SliceStable(sorted, func(i, j int) bool {
		return sorted[i].LatestChapterTime > sorted[j].LatestChapterTime
	})
	return ui.List{
		Style:         ui.FillRest,
		EstimatedSize: 84,
		Gap:           10,
		Count:         func() int { return len(sorted) },
		Key:           func(i int) any { return sorted[i].BookUrl },
		Row: func(cx *core.Scope, row core.ListRow) core.Node {
			i := row.Index()
			if i < 0 || i >= len(sorted) {
				return core.View{}
			}
			return bookRow(cx, app, sorted[i])
		},
	}
}

func bookRow(cx *core.Scope, app *AppState, b model.Book) core.Node {
	colors := ui.ColorsOf(cx)
	pct := int(b.Progress() * 100)
	meta := b.Author
	if meta == "" {
		meta = b.OriginName
	}
	sub := itoa(pct) + "%"
	if b.DurChapterTitle != "" {
		sub = b.DurChapterTitle
	}
	if n := app.store.ChapterCount(b.BookUrl); n > 0 {
		meta = meta + " · " + itoa(n) + " 章"
	}

	return ui.Press{
		OnPress: func() { app.openBook(&b) },
		Style: core.Style{
			Padding: core.All(12), CornerRadius: 16, Gap: 12,
			Direction: core.Row, AlignItems: core.AlignCenter,
			Borders: core.All(1),
		},
		StyleFunc: func() core.Style {
			return core.Style{Background: colors.Surface(), BorderColors: core.AllColors(colors.Line())}
		},
		Children: []core.Node{
			coverArt(b.Name, 52, 70),
			core.View{
				Style: core.Style{FlexGrow: 1, FlexShrink: 1, Gap: 5, MinWidth: core.Pt(0)},
				Children: []core.Node{
					core.Text{Content: b.Name, MaxLines: 1, Style: core.Style{FontSize: 15, FontWeight: ui.Semibold},
						StyleFunc: func() core.Style { return core.Style{Color: colors.Text()} }},
					core.Text{Content: meta, MaxLines: 1, Style: core.Style{FontSize: 12},
						StyleFunc: func() core.Style { return core.Style{Color: colors.Muted()} }},
					bar(cx, b.Progress()),
					core.Text{Content: sub, MaxLines: 1, Style: core.Style{FontSize: 11},
						StyleFunc: func() core.Style { return core.Style{Color: colors.Faint()} }},
				},
			},
			ui.IconButton{
				Icon: lucide.Trash, Label: "删除", Size: 28,
				OnPress: func() { app.removeBook(b) },
			},
		},
	}
}

// searchResults lists what every enabled source returned.
func searchResults(cx *core.Scope, app *AppState) core.Node {
	colors := ui.ColorsOf(cx)
	results := app.searchResult.Get()
	if len(results) == 0 {
		if app.searching.Get() {
			return emptyState(cx, lucide.Search, "正在检索…", "已向所有启用的书源并发发起搜索")
		}
		return emptyState(cx, lucide.Search, "没有结果", "换个关键词，或在「书源」里检查规则")
	}
	return ui.List{
		Style:         ui.FillRest,
		EstimatedSize: 76,
		Gap:           8,
		Count:         func() int { return len(results) },
		Key:           func(i int) any { return results[i].Origin + "|" + results[i].BookUrl },
		Row: func(cx *core.Scope, row core.ListRow) core.Node {
			i := row.Index()
			if i < 0 || i >= len(results) {
				return core.View{}
			}
			sb := results[i]
			onShelf := app.hasBook(sb.BookUrl)
			action := ui.Button{Text: "加入", Variant: ui.ButtonSecondary,
				OnPress: func() { app.addToShelf(sb) }}
			if onShelf {
				action = ui.Button{Text: "已在书架", Variant: ui.ButtonGhost, Disabled: func() bool { return true }}
			}
			return ui.Press{
				OnPress: func() { app.addToShelf(sb) },
				Style: core.Style{
					Padding: core.All(12), CornerRadius: 14, Gap: 12,
					Direction: core.Row, AlignItems: core.AlignCenter,
				},
				StyleFunc: func() core.Style { return core.Style{Background: colors.Surface()} },
				Children: []core.Node{
					coverArt(sb.Name, 44, 58),
					col(4,
						core.Text{Content: sb.Name, MaxLines: 1, Style: core.Style{FontSize: 14, FontWeight: ui.Semibold},
							StyleFunc: func() core.Style { return core.Style{Color: colors.Text()} }},
						core.Text{Content: sb.Author + " · " + sb.OriginName, MaxLines: 1,
							Style:     core.Style{FontSize: 12},
							StyleFunc: func() core.Style { return core.Style{Color: colors.Muted()} }},
					).withFlex(),
					action,
				},
			}
		},
	}
}
