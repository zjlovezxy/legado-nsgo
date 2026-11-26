package main

import (
	"time"

	"github.com/nsgo-dev/nsgo/core"
	"github.com/nsgo-dev/nsgo/icons/lucide"
	"github.com/nsgo-dev/nsgo/ui"

	"legado-nsgo/internal/model"
)

// SettingsView holds appearance, reading typography, data and about.
func SettingsView(cx *core.Scope, app *AppState) core.Node {
	colors := ui.ColorsOf(cx)
	cfg := app.readConfig.Get()
	theme := app.themeMode.Get()
	today := time.Now().Format("2006-01-02")
	seconds := app.store.TodayReadSeconds(today)
	streak := app.store.ReadStreak(today)

	appearance := card(cx,
		row(6,
			ui.Icon(lucide.Sun, 16, colors.Accent),
			ui.Text("外观", 14, ui.Semibold, colors.Text),
		),
		core.View{
			Style: core.Style{Direction: core.Row, Gap: 8, Wrap: core.Wrap},
			Children: []core.Node{
				pill(cx, "浅色", theme == 1, func() { app.setTheme(1) }),
				pill(cx, "深色", theme == 2, func() { app.setTheme(2) }),
				pill(cx, "护眼", theme == 3, func() { app.setTheme(3) }),
				pill(cx, "跟随系统", theme == 0, func() { app.setTheme(0) }),
			},
		},
		stepRow(cx, "正文字号", itoa(cfg.TextSize)+" px", func(delta int) {
			c := app.readConfig.GetUntracked()
			c.TextSize = clampInt(c.TextSize+delta*1, 12, 32)
			app.saveReadConfig(c)
		}),
		stepRow(cx, "行间距", formatFloat(cfg.LineSpacing), func(delta int) {
			c := app.readConfig.GetUntracked()
			c.LineSpacing = clampFloat(c.LineSpacing+float32(delta)*0.1, 1.2, 2.6)
			app.saveReadConfig(c)
		}),
	)

	reading := card(cx,
		row(6,
			ui.Icon(lucide.Library, 16, colors.Accent),
			ui.Text("阅读统计", 14, ui.Semibold, colors.Text),
		),
		mutedLine(cx, "今日阅读 "+itoa(seconds/60)+" 分钟 · 连续 "+itoa(streak)+" 天"),
		mutedLine(cx, "书架 "+itoa(len(app.shelf.Get()))+" 本 · 书源 "+itoa(len(app.sources.Get()))+" 个"),
	)

	dataCard := card(cx,
		row(6,
			ui.Icon(lucide.Download, 16, colors.Accent),
			ui.Text("数据与备份", 14, ui.Semibold, colors.Text),
		),
		mutedLine(cx, "备份包含书架、书源、订阅、净化规则与阅读进度（Legado JSON 兼容格式）"),
		core.View{
			Style: core.Style{Direction: core.Row, Gap: 8, Wrap: core.Wrap},
			Children: []core.Node{
				ui.Button{Text: "导出备份", Variant: ui.ButtonSecondary,
					OnPress: func() { app.exportBackup(cx) }},
				ui.Button{Text: "导入备份", Variant: ui.ButtonSecondary,
					OnPress: func() {
						cx.PickFiles(core.PickFilesOptions{Types: []string{".json"}}, func(files []core.File, err error) {
							if err != nil || len(files) == 0 {
								return
							}
							app.importBackup(files[0].Path)
						})
					}},
				ui.Button{Text: "清除章节缓存", Variant: ui.ButtonGhost,
					OnPress: func() { app.clearCache() }},
			},
		},
		func() core.Node {
			if msg := app.backupText.Get(); msg != "" {
				return core.View{
					Style:     core.Style{Padding: core.All(10), CornerRadius: 10},
					StyleFunc: func() core.Style { return core.Style{Background: colors.Inset()} },
					Children: []core.Node{
						core.Text{Content: msg, Style: core.Style{FontSize: 11},
							StyleFunc: func() core.Style { return core.Style{Color: colors.Muted()} }},
					},
				}
			}
			return core.View{}
		}(),
	)

	webdav := card(cx,
		row(6,
			ui.Icon(lucide.Upload, 16, colors.Accent),
			ui.Text("WebDAV 同步", 14, ui.Semibold, colors.Text),
		),
		ui.Input{Value: func() string { return app.webdavURLDraft }, OnChange: func(s string) {
			app.webdavURLDraft = s
			_ = app.store.SetValue("webdavUrl", s)
		}, Placeholder: "https://dav.example.com/legado/"},
		ui.Input{Value: func() string { return app.webdavUserDraft }, OnChange: func(s string) {
			app.webdavUserDraft = s
			_ = app.store.SetValue("webdavUser", s)
		}, Placeholder: "用户名"},
		ui.Input{Value: func() string { return app.webdavPassDraft }, OnChange: func(s string) {
			app.webdavPassDraft = s
			_ = app.store.SetValue("webdavPassword", s)
		}, Placeholder: "密码 / 应用专用密码"},
		row(8,
			ui.Button{Text: "上传备份", Variant: ui.ButtonSecondary,
				OnPress: func() { app.webdavUpload() }},
			ui.Button{Text: "下载备份", Variant: ui.ButtonSecondary,
				OnPress: func() { app.webdavDownload() }},
		),
	)

	about := card(cx,
		row(6,
			ui.Icon(lucide.BookOpen, 16, colors.Accent),
			ui.Text("关于", 14, ui.Semibold, colors.Text),
		),
		mutedLine(cx, "阅读 Go 版 · 兼容 Legado 3.0 书源/订阅/净化规则"),
		mutedLine(cx, "纯 Go + NSGo 原生渲染，SQLite 存储，无 CGo 依赖"),
	)

	return ui.ScrollView{
		Style:        ui.FillRest,
		ContentStyle: core.Style{Padding: core.Edges{Top: 14, Bottom: 24, Left: 20, Right: 20}, Gap: 12},
		Children: []core.Node{
			appearance, reading, dataCard, webdav, about,
		},
	}
}

// stepRow is a label with −/+ steppers.
func stepRow(cx *core.Scope, label, value string, onStep func(int)) core.Node {
	colors := ui.ColorsOf(cx)
	return core.View{
		Style: core.Style{Direction: core.Row, AlignItems: core.AlignCenter, Gap: 8},
		Children: []core.Node{
			ui.Text(label, 13, ui.Regular, colors.Text),
			core.View{Style: core.Style{FlexGrow: 1}},
			ui.Button{Text: "−", Variant: ui.ButtonGhost, OnPress: func() { onStep(-1) }},
			core.Text{Content: value, Style: core.Style{FontSize: 13, FontWeight: ui.Medium},
				StyleFunc: func() core.Style { return core.Style{Color: colors.Muted()} }},
			ui.Button{Text: "+", Variant: ui.ButtonGhost, OnPress: func() { onStep(1) }},
		},
	}
}

func clampInt(v, lo, hi int) int {
	if v < lo {
		return lo
	}
	if v > hi {
		return hi
	}
	return v
}

func clampFloat(v, lo, hi float32) float32 {
	if v < lo {
		return lo
	}
	if v > hi {
		return hi
	}
	return v
}

func formatFloat(v float32) string {
	whole := int(v)
	frac := int((v-float32(whole))*10 + 0.5)
	if frac >= 10 {
		whole++
		frac = 0
	}
	return itoa(whole) + "." + itoa(frac)
}

var _ = model.ReadConfig{}
