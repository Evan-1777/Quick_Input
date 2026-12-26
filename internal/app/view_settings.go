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

func (a *App) settingsView() {
	ui.Column().Style(styleFill, styleEnclosedCard).Children(func() {
		ui.Row().Style(toolbarStyle).Children(func() {
			iconButton(iconChevronLeft, "返回", func() {
				a.lib.err.Set("")
				a.lib.page.Set(pageList)
			})
			ui.Text("设置").Style(sectionTitle)
		})
		documentBody(func() {
			ui.Text("快捷面板").Style(pageTitle)
			ui.Row().Style(s.Height(44), styleRowCenter, s.Gap(12)).Children(func() {
				ui.Text("显示未分组").Style(s.Grow(1), s.FontSize(14))
				ui.Switch(a.showUngroupedSig, "").Label("显示未分组开关").Style(s.HitSlop(12, 4)).OnChange(func() {
					a.lib.err.Set("")
					a.report(a.SetShowUngrouped(a.showUngroupedSig.Peek()))
				})
			})
			ui.Column().Style(s.Gap(8)).Children(func() {
				ui.Text("唤出快捷键").Style(sectionTitle)
				for _, spec := range hotkeyOptions {
					a.hotkeyRow(spec)
				}
			})
		})
	})
}

func (a *App) hotkeyRow(spec string) {
	selected := func() bool { return a.savedSig.Get() == spec }
	ui.Button("").Label(spec).Checked(selected).Style(
		s.Height(40), s.HitSlop(2, 0), s.Padding(0, 12), s.Gap(8), s.Radius(radiusCtrl),
		s.BorderWidth(0), s.Align(s.Center), s.Justify(s.Start),
		s.Background(s.Transparent), s.When(selected, s.Background(mono.AccentSoft)), controlStates,
	).OnClick(func() {
		a.lib.err.Set("")
		a.report(a.SetHotkey(spec))
	}).Children(func() {
		for _, part := range strings.Split(spec, "+") {
			kbdChip(part)
		}
		ui.Spacer()
		ui.Show(selected, func() {
			ui.Icon(iconCheck).Style(s.FontSize(16), s.TextColor(mono.AccentText))
		})
	})
}
