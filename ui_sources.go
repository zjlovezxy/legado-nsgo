package main

import (
	"github.com/nsgo-dev/nsgo/core"
	"github.com/nsgo-dev/nsgo/icons/lucide"
	"github.com/nsgo-dev/nsgo/ui"

	"legado-nsgo/internal/model"
)

// SourcesView manages Legado book sources.
func SourcesView(cx *core.Scope, app *AppState) core.Node {
	colors := ui.ColorsOf(cx)
	sources := app.sources.Get()
	groups := app.sourceGroups.Get()

	enabled := 0
	for _, s := range sources {
		if s.Enabled {
			enabled++
		}
	}

	header := core.View{
		Style: core.Style{
			Direction: core.Row, AlignItems: core.AlignCenter, Gap: 8,
			Padding: core.Edges{Top: 12, Bottom: 8, Left: 20, Right: 20}, FlexShrink: 0,
		},
		Children: []core.Node{
			col(2,
				ui.Text("书源管理", 16, ui.Semibold, colors.Text),
				ui.Text(itoa(len(sources))+" 个书源 · "+itoa(enabled)+" 个启用", 12, ui.Regular, colors.Muted),
			).withFlex(),
			ui.Button{Text: "导入书源", Icon: lucide.Plus, Variant: ui.ButtonPrimary,
				OnPress: func() { app.importText.Set(" ") }},
			ui.IconButton{Icon: lucide.RefreshCw, Label: "刷新", Size: 30, OnPress: app.reloadSources},
		},
	}

	pills := []core.Node{pill(cx, "全部组", app.sourceFilter.Get() == "", func() { app.sourceFilter.Set("") })}
	for _, g := range groups {
		g := g
		pills = append(pills, pill(cx, g.Name+" "+itoa(g.Count), app.sourceFilter.Get() == g.Name,
			func() { app.sourceFilter.Set(g.Name) }))
	}
	groupBar := core.View{
		Style: core.Style{
			Direction: core.Row, Gap: 8, Wrap: core.Wrap,
			Padding: core.Edges{Bottom: 10, Left: 20, Right: 20}, FlexShrink: 0,
		},
		Children: pills,
	}

	children := []core.Node{header, groupBar}

	if t := app.importText.Get(); t != "" {
		children = append(children, importPanel(cx, app))
	}
	if d := app.sourceDetail.Get(); d != nil {
		children = append(children, debugPanel(cx, app))
	}

	filtered := make([]model.BookSource, 0, len(sources))
	for _, s := range sources {
		if f := app.sourceFilter.Get(); f != "" && s.BookSourceGroup != f {
			continue
		}
		filtered = append(filtered, s)
	}

	if len(filtered) == 0 {
		children = append(children, emptyState(cx, lucide.BookOpen, "还没有书源", "粘贴 Legado 书源 JSON 或订阅链接即可导入"))
	} else {
		children = append(children, core.View{
			Style: core.Style{FlexGrow: 1, FlexShrink: 1, MinHeight: core.Pt(0), Padding: core.Edges{Left: 20, Right: 20}},
			Children: []core.Node{
				ui.List{
					Style:         ui.FillRest,
					EstimatedSize: 72,
					Gap:           8,
					Count:         func() int { return len(filtered) },
					Key:           func(i int) any { return filtered[i].BookSourceUrl },
					Row: func(cx *core.Scope, row core.ListRow) core.Node {
						i := row.Index()
						if i < 0 || i >= len(filtered) {
							return core.View{}
						}
						return sourceRow(cx, app, filtered[i])
					},
				},
			},
		})
	}

	return core.View{
		Style:    core.Style{Direction: core.Column, FlexGrow: 1, FlexShrink: 1},
		Children: children,
	}
}

func sourceRow(cx *core.Scope, app *AppState, src model.BookSource) core.Node {
	colors := ui.ColorsOf(cx)
	sub := src.BookSourceGroup
	if sub == "" {
		sub = "未分组"
	}
	if src.RespondTime > 0 {
		sub = sub + " · " + itoa(int(src.RespondTime)) + "ms"
	}
	return core.View{
		Style: core.Style{
			Padding: core.All(12), CornerRadius: 14, Gap: 10,
			Direction: core.Row, AlignItems: core.AlignCenter,
		},
		StyleFunc: func() core.Style { return core.Style{Background: colors.Surface()} },
		Children: []core.Node{
			core.View{
				Style: core.Style{
					Width: core.Pt(36), Height: core.Pt(36), CornerRadius: 10,
					AlignItems: core.AlignCenter, JustifyContent: core.JustifyCenter,
				},
				StyleFunc: func() core.Style { return core.Style{Background: coverTint(src.BookSourceName)} },
				Children: []core.Node{
					ui.Icon(lucide.BookOpen, 16, func() core.Color { return core.RGBA(0xffffff, 0.92) }),
				},
			},
			col(3,
				core.Text{Content: src.BookSourceName, MaxLines: 1, Style: core.Style{FontSize: 14, FontWeight: ui.Semibold},
					StyleFunc: func() core.Style { return core.Style{Color: colors.Text()} }},
				core.Text{Content: sub, MaxLines: 1, Style: core.Style{FontSize: 11},
					StyleFunc: func() core.Style { return core.Style{Color: colors.Faint()} }},
			).withFlex(),
			ui.IconButton{Icon: lucide.Bug, Label: "调试", Size: 28,
				OnPress: func() { app.debugSource(src) }},
			ui.Switch{Checked: func() bool { return src.Enabled }, OnChange: func(bool) { app.toggleSource(src) }, Label: "启用"},
			ui.IconButton{Icon: lucide.Trash, Label: "删除", Size: 28,
				OnPress: func() { app.deleteSource(src) }},
		},
	}
}

func importPanel(cx *core.Scope, app *AppState) core.Node {
	colors := ui.ColorsOf(cx)
	return core.View{
		Style: core.Style{Padding: core.Edges{Left: 20, Right: 20, Bottom: 12}, FlexShrink: 0},
		Children: []core.Node{
			core.View{
				Style:     cardStyle(cx),
				StyleFunc: func() core.Style { return core.Style{Background: colors.Surface()} },
				Children: []core.Node{
					row(6,
						ui.Icon(lucide.Upload, 15, colors.Accent),
						ui.Text("导入书源", 14, ui.Semibold, colors.Text),
					),
					ui.Input{
						Value:       func() string { return app.importDraft },
						OnChange:    func(s string) { app.importDraft = s },
						Placeholder: "粘贴书源 JSON（数组/单个对象），或 https:// 订阅链接",
						Multiline:   true,
						Style:       core.Style{MinHeight: core.Pt(96)},
					},
					row(8,
						ui.Button{Text: "导入", Variant: ui.ButtonPrimary,
							OnPress: func() { app.importSources(app.importDraft) }},
						ui.Button{Text: "从文件导入", Variant: ui.ButtonSecondary,
							OnPress: func() {
								cx.PickFiles(core.PickFilesOptions{Types: []string{".json", ".txt"}}, func(files []core.File, err error) {
									if err != nil || len(files) == 0 {
										return
									}
									if raw, err := readFileText(files[0].Path); err == nil {
										app.importDraft = raw
										app.importText.Set(raw)
										app.importSources(raw)
									}
								})
							}},
						ui.Button{Text: "取消", Variant: ui.ButtonGhost,
							OnPress: func() {
								app.importDraft = ""
								app.importText.Set("")
							}},
					),
				},
			},
		},
	}
}

func debugPanel(cx *core.Scope, app *AppState) core.Node {
	colors := ui.ColorsOf(cx)
	src := app.sourceDetail.Get()
	if src == nil {
		return core.View{}
	}
	out := app.debugOutput.Get()
	if out == "" {
		out = "正在请求…"
	}
	return core.View{
		Style: core.Style{Padding: core.Edges{Left: 20, Right: 20, Bottom: 12}, FlexShrink: 0},
		Children: []core.Node{
			core.View{
				Style:     core.Style{Padding: core.All(14), CornerRadius: 16, Gap: 8},
				StyleFunc: func() core.Style { return core.Style{Background: colors.Inset()} },
				Children: []core.Node{
					row(8,
						ui.Icon(lucide.Bug, 15, colors.Accent),
						ui.Text("调试 "+src.BookSourceName, 14, ui.Semibold, colors.Text),
						core.View{Style: core.Style{FlexGrow: 1}},
						ui.IconButton{Icon: lucide.X, Label: "关闭", Size: 26,
							OnPress: func() { app.sourceDetail.Set(nil) }},
					),
					mutedLine(cx, "搜索： "+truncate(src.SearchUrl, 90)),
					mutedLine(cx, "目录： "+truncate(ruleSummary(src), 90)),
					core.View{
						Style:     core.Style{MaxHeight: core.Pt(180), Padding: core.All(10), CornerRadius: 10},
						StyleFunc: func() core.Style { return core.Style{Background: colors.Surface()} },
						Children: []core.Node{
							ui.ScrollView{
								ContentStyle: core.Style{Gap: 4},
								Children: []core.Node{
									core.Text{Content: out, Style: core.Style{FontSize: 11},
										StyleFunc: func() core.Style { return core.Style{Color: colors.Muted()} }},
								},
							},
						},
					},
					row(8,
						ui.Button{Text: "重新请求", Variant: ui.ButtonSecondary,
							OnPress: func() { app.debugSource(*src) }},
					),
				},
			},
		},
	}
}

func ruleSummary(src *model.BookSource) string {
	parts := ""
	if src.RuleToc != nil {
		parts += src.RuleToc.ChapterList
	}
	if src.RuleContent != nil && src.RuleContent.Content != "" {
		parts += " | " + src.RuleContent.Content
	}
	return parts
}

func truncate(s string, n int) string {
	r := []rune(s)
	if len(r) <= n {
		return s
	}
	return string(r[:n]) + "…"
}
