package app

import (
	"strings"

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
func (a *App) settingsView(c *ui.Context, p palette) {
	ui.Column(c).Fill().Background(p.Elevated).Children(func() {
		ui.Row(c).Height(40).Padding(0, 16).Gap(8).AlignItems(ui.Center).
			BorderWidth(0, 0, 1, 0).BorderColor(p.BorderSubtle).Children(func() {
			if iconButton(c, p, iconChevronLeft, "返回").Clicked() {
				a.lib.page = pageList
			}
			ui.Text(c, "设置").FontSize(14).Bold().TextColor(p.Text)
		})

		ui.Scroll(c).Grow(1).Children(func() {
			ui.Column(c).FillWidth().MaxWidth(540).Margin(28, ui.Auto).Gap(20).Children(func() {
				ui.Column(c).Gap(8).Children(func() {
					ui.Text(c, "唤出快捷键").FontSize(12).Bold().TextColor(p.TextMuted)
					ui.Column(c).Radius(radiusCard).Background(p.Subtle).
						Border(1, p.BorderSubtle).Clip().Children(func() {
						for i, spec := range hotkeyOptions {
							a.hotkeyRow(c, p, spec, i == len(hotkeyOptions)-1)
						}
					})
				})

				ui.Column(c).Gap(8).Children(func() {
					ui.Text(c, "快捷面板").FontSize(12).Bold().TextColor(p.TextMuted)
					ui.Row(c).Height(48).Padding(0, 16).Gap(8).AlignItems(ui.Center).
						Radius(radiusCard).Background(p.Subtle).Border(1, p.BorderSubtle).
						Children(func() {
							ui.Text(c, "显示未分组").FontSize(13.5).TextColor(p.Text).Grow(1)
							on := a.showUngrouped
							if ui.Switch(c, &on).Label("显示未分组开关").Changed() {
								a.lib.err = ""
								a.report(a.SetShowUngrouped(on))
							}
						})
				})

				if a.lib.err != "" {
					ui.Text(c, a.lib.err).FontSize(12).TextColor(p.Danger).Wrap()
				}
			})
		})
	})
}

func (a *App) hotkeyRow(c *ui.Context, p palette, spec string, last bool) {
	selected := a.saved == spec
	row := ui.Button(c, "").Label(spec).Height(44).Padding(0, 16).Gap(6).
		Radius(0).Background(ui.Transparent).Border(0, ui.Transparent).AlignItems(ui.Center)
	switch {
	case selected:
		row.Background(p.AccentSoft)
	case row.Hovered():
		row.Background(p.Hover)
	}
	if !last {
		row.BorderWidth(0, 0, 1, 0).BorderColor(p.BorderSubtle)
	}
	row.Children(func() {
		parts := strings.Split(spec, "+")
		for i, part := range parts {
			kbdChip(c, p, part)
			if i < len(parts)-1 {
				ui.Text(c, "+").FontSize(11).TextColor(p.TextMuted)
			}
		}
		ui.Spacer(c)
		if selected {
			ui.Icon(c, iconCheck).FontSize(15).TextColor(p.AccentText)
		}
	})
	if row.Clicked() {
		a.lib.err = ""
		a.report(a.SetHotkey(spec))
	}
}
