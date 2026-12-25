package app

import (
	"strings"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

var hotkeyOptions = []string{
	"Alt+Space",
	"Alt+Q",
	"Ctrl+Alt+Space",
	"Ctrl+Alt+Q",
	"Ctrl+Shift+Space",
	"Ctrl+Shift+Q",
}

// settingsView renders preferences inside the enclosed right workspace.
func (a *App) settingsView() {
	ui.Column().Style(styleFill, s.Background(mono.Elevated)).Children(func() {
		ui.Row().Style(
			s.Height(40), s.Padding(0, 16), s.Gap(8), styleRowCenter, styleBorderBottom,
		).Children(func() {
			iconButton(iconChevronLeft, "返回", func() {
				a.lib.page.Set(pageList)
			})
			ui.Text("设置").Style(s.FontSize(14), s.FontWeight(s.Bold), s.TextColor(mono.Text))
		})

		ui.ScrollView().Style(s.Grow(1)).Children(func() {
			ui.Column().Style(
				s.Width(s.Fill), s.MaxWidth(540), s.Margin(28, s.AutoMargin), s.Gap(20),
			).Children(func() {
				ui.Column().Style(s.Gap(8)).Children(func() {
					ui.Text("唤出快捷键").Style(s.FontSize(12), s.FontWeight(s.Bold), s.TextColor(mono.TextMuted))
					ui.Column().Style(styleSubtleCard, s.Overflow(s.Clip)).Children(func() {
						for i, spec := range hotkeyOptions {
							a.hotkeyRow(spec, i == len(hotkeyOptions)-1)
						}
					})
				})

				ui.Column().Style(s.Gap(8)).Children(func() {
					ui.Text("快捷面板").Style(s.FontSize(12), s.FontWeight(s.Bold), s.TextColor(mono.TextMuted))
					ui.Row().Style(
						s.Height(48), s.Padding(0, 16), s.Gap(8), styleRowCenter, styleSubtleCard,
					).Children(func() {
						ui.Text("显示未分组").Style(s.FontSize(13.5), s.TextColor(mono.Text), s.Grow(1))
						ui.Switch(a.showUngroupedSig, "显示未分组开关").OnChange(func() {
							a.lib.err.Set("")
							a.report(a.SetShowUngrouped(a.showUngroupedSig.Peek()))
						})
					})
				})

				ui.Show(func() bool { return a.lib.err.Get() != "" }, func() {
					ui.Text(a.lib.err).Style(s.FontSize(12), s.TextColor(mono.Danger))
				})
			})
		})
	})
}

func (a *App) hotkeyRow(spec string, last bool) {
	borderBottom := float32(1)
	if last {
		borderBottom = 0
	}
	selected := func() bool { return a.savedSig.Get() == spec }
	ui.Button("").Label(spec).Style(
		s.Height(44), s.Padding(0, 16), s.Gap(6), s.Radius(0),
		s.BorderWidth(0, 0, borderBottom, 0), s.BorderColor(mono.BorderSubtle),
		s.Align(s.Center), s.Justify(s.Start),
		s.Dynamic(func() s.Attr {
			if selected() {
				return s.Background(mono.AccentSoft)
			}
			return s.Background(s.Transparent)
		}),
		s.Hover(s.Background(mono.Hover)),
	).OnClick(func() {
		a.lib.err.Set("")
		a.report(a.SetHotkey(spec))
	}).Children(func() {
		parts := strings.Split(spec, "+")
		for i, part := range parts {
			kbdChip(part)
			if i < len(parts)-1 {
				ui.Text("+").Style(s.FontSize(11), s.TextColor(mono.TextMuted))
			}
		}
		ui.Spacer()
		ui.Show(selected, func() {
			ui.Icon(iconCheck).Style(s.FontSize(15), s.TextColor(mono.AccentText))
		})
	})
}
