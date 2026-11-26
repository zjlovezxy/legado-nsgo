package main

import (
	"net/url"
	"strings"

	"github.com/nsgo-dev/nsgo/core"
	"github.com/nsgo-dev/nsgo/ui"
)

// paperTheme is 阅读's palette: warm paper, emerald accent.
func paperTheme() *core.Theme {
	t := core.DefaultTheme()
	t.Light = core.Palette{
		Background: core.RGB(0xf7f4ee), Surface: core.RGB(0xffffff),
		SurfaceHover: core.RGBA(0x1c1917, 0.05), SurfacePressed: core.RGBA(0x1c1917, 0.09),
		Border: core.RGB(0xe7e5e4), Text: core.RGB(0x1c1917), TextMuted: core.RGB(0x78716c),
		Accent: core.RGB(0x047857), AccentHover: core.RGB(0x065f46), AccentPressed: core.RGB(0x064e3b),
		AccentText: core.RGB(0xffffff),
		Danger:     core.RGB(0xe11d48), Warning: core.RGB(0xb45309), Success: core.RGB(0x047857),
		Selection: core.RGBA(0x047857, 0.18), Focus: core.RGBA(0x047857, 0.45),
		Scrollbar: core.RGBA(0x1c1917, 0.22),
		Colors: map[string]core.Color{
			"inset": core.RGB(0xefeae0), "raised": core.RGB(0xffffff),
			"field": core.RGB(0xffffff), "fieldBorder": core.RGB(0xe7e5e4),
			"line": core.RGB(0xe7e5e4), "faint": core.RGB(0xa8a29e),
			"accentFill": core.RGB(0x047857), "light": core.RGB(0x1c1917),
			"onLight": core.RGB(0xf7f4ee), "track": core.RGB(0xe7e5e4),
			"knob": core.RGB(0xffffff), "code": core.RGB(0x292524),
			"info": core.RGB(0x2563eb), "down": core.RGB(0xbe123c),
			"paper": core.RGB(0xf5efe2), "paperText": core.RGB(0x2a2622),
		},
	}
	t.Dark = core.Palette{
		Background: core.RGB(0x1a1816), Surface: core.RGB(0x262320),
		SurfaceHover: core.RGBA(0xe7e5e4, 0.07), SurfacePressed: core.RGBA(0xe7e5e4, 0.12),
		Border: core.RGBA(0xe7e5e4, 0.14), Text: core.RGB(0xe7e5e4), TextMuted: core.RGB(0xa8a29e),
		Accent: core.RGB(0x34d399), AccentHover: core.RGB(0x6ee7b7), AccentPressed: core.RGB(0x10b981),
		AccentText: core.RGB(0x1a1816),
		Danger:     core.RGB(0xfda4af), Warning: core.RGB(0xfbbf24), Success: core.RGB(0x34d399),
		Selection: core.RGBA(0x34d399, 0.22), Focus: core.RGBA(0x34d399, 0.6),
		Scrollbar: core.RGBA(0xe7e5e4, 0.28),
		Colors: map[string]core.Color{
			"inset": core.RGB(0x211e1b), "raised": core.RGB(0x302c28),
			"field": core.RGB(0x24211e), "fieldBorder": core.RGBA(0xe7e5e4, 0.16),
			"line": core.RGBA(0xe7e5e4, 0.10), "faint": core.RGB(0x8f8a84),
			"accentFill": core.RGB(0x34d399), "light": core.RGB(0xe7e5e4),
			"onLight": core.RGB(0x1a1816), "track": core.RGBA(0xe7e5e4, 0.18),
			"knob": core.RGB(0xf5f5f4), "code": core.RGB(0xe7e5e4),
			"info": core.RGB(0x93c5fd), "down": core.RGB(0xfda4af),
			"paper": core.RGB(0x1f1c19), "paperText": core.RGB(0xd8d2c8),
		},
	}
	return t
}

// row is a horizontal stack with gap and centred cross axis.
func row(gap core.Points, children ...core.Node) core.View {
	return core.View{
		Style:    core.Style{Direction: core.Row, AlignItems: core.AlignCenter, Gap: gap},
		Children: children,
	}
}

// rowTop is a horizontal stack aligned to the top.
func rowTop(gap core.Points, children ...core.Node) core.View {
	return core.View{
		Style:    core.Style{Direction: core.Row, AlignItems: core.AlignStart, Gap: gap},
		Children: children,
	}
}

// col is a vertical stack with gap.
func col(gap core.Points, children ...core.Node) flexView {
	return flexView{core.View{Style: core.Style{Gap: gap}, Children: children}}
}

// flexView is a column that can stretch inside a row.
type flexView struct{ core.View }

// withFlex lets the column take the leftover row width.
func (v flexView) withFlex() core.View {
	v.Style.FlexGrow = 1
	v.Style.FlexShrink = 1
	v.Style.MinWidth = core.Pt(0)
	return v.View
}

// cardStyle is the shared rounded panel look.
// hostOf is the host of a URL, for labels that want something shorter.
func hostOf(raw string) string {
	u, err := url.Parse(raw)
	if err != nil || u.Host == "" {
		return raw
	}
	return u.Host
}

// paper is the reader's page colour, warmer than the app's background.
func paper(cx *core.Scope) core.Color { return cx.Palette().Colors["paper"] }

func cardStyle(cx *core.Scope) core.Style {
	return core.Style{
		Padding:      core.All(14),
		CornerRadius: 16,
		Gap:          10,
	}
}

// cardStyleFunc paints a card with the surface colour.
func card(cx *core.Scope, children ...core.Node) core.View {
	colors := ui.ColorsOf(cx)
	return core.View{
		Style:     cardStyle(cx),
		StyleFunc: func() core.Style { return core.Style{Background: colors.Surface()} },
		Children:  children,
	}
}

// pill renders a rounded filter chip.
func pill(cx *core.Scope, label string, active bool, onPress func()) core.Node {
	colors := ui.ColorsOf(cx)
	return ui.Press{
		OnPress: onPress,
		Style: core.Style{
			Padding:      core.Symmetric(6, 14),
			CornerRadius: 999,
			Borders:      core.All(1),
		},
		StyleFunc: func() core.Style {
			if active {
				return core.Style{Background: colors.AccentFill(), BorderColors: core.AllColors(colors.AccentFill())}
			}
			return core.Style{Background: colors.Surface(), BorderColors: core.AllColors(colors.Line())}
		},
		Children: []core.Node{
			core.Text{Content: label, Style: core.Style{FontSize: 13},
				StyleFunc: func() core.Style {
					c := colors.Text()
					if active {
						c = colors.OnAccent()
					}
					return core.Style{Color: c}
				}},
		},
	}
}

// bar draws a thin progress line.
func bar(cx *core.Scope, ratio float64) core.Node {
	colors := ui.ColorsOf(cx)
	if ratio < 0 {
		ratio = 0
	}
	if ratio > 1 {
		ratio = 1
	}
	return core.View{
		Style:     core.Style{Height: core.Pt(4), CornerRadius: 999, Width: core.Pct(100), Overflow: core.Hidden},
		StyleFunc: func() core.Style { return core.Style{Background: colors.Track()} },
		Children: []core.Node{
			core.View{
				Style:     core.Style{Height: core.Pt(4), CornerRadius: 999, Width: core.Pct(float32(ratio * 100))},
				StyleFunc: func() core.Style { return core.Style{Background: colors.Accent()} },
			},
		},
	}
}

// coverTint picks a stable cover colour from the title.
func coverTint(name string) core.Color {
	colors := []core.Color{
		core.RGB(0xb45309), core.RGB(0x7c2d12), core.RGB(0x115e59),
		core.RGB(0x1e3a8a), core.RGB(0x4c1d95), core.RGB(0x9f1239),
		core.RGB(0x166534), core.RGB(0x3f3f46),
	}
	if name == "" {
		return colors[0]
	}
	sum := 0
	for _, r := range name {
		sum += int(r)
	}
	return colors[sum%len(colors)]
}

// coverArt is a book cover made of a tinted tile and the title's first rune.
func coverArt(name string, w, h core.Points) core.Node {
	initial := "书"
	if r := []rune(strings.TrimSpace(name)); len(r) > 0 {
		initial = string(r[0])
	}
	tint := coverTint(name)
	return core.View{
		Style: core.Style{
			Width: core.Pt(w), Height: core.Pt(h), CornerRadius: 10,
			AlignItems: core.AlignCenter, JustifyContent: core.JustifyCenter,
			Overflow: core.Hidden,
		},
		StyleFunc: func() core.Style { return core.Style{Background: tint} },
		Children: []core.Node{
			core.Text{Content: initial, Style: core.Style{FontSize: 22, FontWeight: ui.Semibold},
				StyleFunc: func() core.Style { return core.Style{Color: core.RGBA(0xffffff, 0.92)} }},
		},
	}
}

// mutedLine is a small grey caption.
func mutedLine(cx *core.Scope, s string) core.Text {
	colors := ui.ColorsOf(cx)
	return ui.Text(s, 12, ui.Regular, colors.Muted)
}

// emptyState renders a centred hint for empty lists.
func emptyState(cx *core.Scope, icon func() *core.SVG, title, sub string) core.Node {
	colors := ui.ColorsOf(cx)
	return core.View{
		Style: core.Style{
			AlignItems: core.AlignCenter, JustifyContent: core.JustifyCenter,
			Gap: 8, Padding: core.All(36), FlexGrow: 1,
		},
		Children: []core.Node{
			ui.Icon(icon, 40, colors.Faint),
			ui.Text(title, 15, ui.Semibold, colors.Text),
			ui.Text(sub, 13, ui.Regular, colors.Muted),
		},
	}
}
