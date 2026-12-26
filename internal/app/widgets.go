package app

import (
	"strconv"
	"strings"
	"time"
	"unicode"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

func iconButton(glyph *ui.SVG, label string, onClick func()) ui.Element {
	return ui.Button("").Label(label).Tooltip(label).Style(
		s.Width(28), s.Height(28), s.HitSlop(8), s.NoShrink(true), s.Padding(0), s.Radius(radiusCtrl),
		s.Background(s.Transparent), s.BorderWidth(0), s.TextColor(mono.Text), controlStates,
	).OnClick(onClick).Children(func() {
		ui.Icon(glyph).Style(s.FontSize(16))
	})
}

func actionButton(glyph *ui.SVG, label string, onClick func(), look s.Attr) ui.Element {
	return ui.Button("").Label(label).Style(
		s.Radius(radiusCtrl), s.Height(32), s.HitSlop(6, 0), s.Padding(0, 12), s.Gap(8), s.NoShrink(true),
		s.FontSize(14), s.FontWeight(s.Medium), s.TextColor(mono.Text),
		s.Background(s.Transparent), s.BorderWidth(1), s.BorderColor(s.Transparent),
		controlStates, look,
	).OnClick(onClick).Children(func() {
		if glyph != nil {
			ui.Icon(glyph).Style(s.FontSize(16))
		}
		ui.Text(label).Style(s.SingleLine(true))
	})
}

func primaryButton(glyph *ui.SVG, label string, onClick func()) ui.Element {
	return actionButton(glyph, label, onClick, s.Of(
		s.Background(mono.Accent), s.TextColor(mono.OnAccent),
		s.Hover(s.Background(mono.AccentHover), s.TextColor(mono.OnAccent)),
		s.Pressed(s.Background(mono.AccentHover), s.BorderColor(mono.OnAccent), s.TextColor(mono.OnAccent)),
	))
}

func secondaryButton(glyph *ui.SVG, label string, onClick func()) ui.Element {
	return actionButton(glyph, label, onClick, s.BorderColor(mono.BorderDefault))
}

func ghostButton(label string, onClick func()) ui.Element {
	return actionButton(nil, label, onClick, s.Background(s.Transparent))
}

// Keep the native radio group, keyboard handling and accessibility tree.
// A single thumb moves independently under the fixed labels.
func segments(selected *ui.Signal[int], label string, width float32, labels ...string) {
	ui.Box().Style(
		s.Width(width*float32(len(labels))+4), s.Height(28), s.Padding(2),
		s.Background(mono.SwitcherTrack), s.Radius(radiusCtrl), s.NoShrink(true),
	).Children(func() {
		ui.Box().Style(
			s.Position(s.Absolute), s.Top(2), s.Left(2), s.Width(width), s.Height(24),
			s.Background(mono.SwitcherThumb), s.Radius(radiusThumb),
			s.BorderWidth(1), s.BorderColor(mono.SwitcherOutline),
			s.X(func() float32 { return width * float32(selected.Get()) }),
			ui.Animate(&ui.Transition{Pose: true, Animation: ui.Animation{Duration: 200 * time.Millisecond, Ease: ui.CubicBezier(.2, 0, 0, 1)}}),
		)
		group := ui.Segmented(selected, labels...)
		group.Label(label).Style(s.Background(s.Transparent), s.BorderWidth(0), s.Gap(0), s.Padding(0), s.Height(24))
		for i := range labels {
			group.Choice(i).Style(
				s.Background(s.Transparent), s.TextColor(mono.TextMuted), s.Width(width), s.Height(24), s.HitSlop(10, 0),
				s.FontSize(13), s.FontWeight(s.Medium), s.Radius(radiusThumb), s.Padding(0), s.BorderWidth(0),
				s.Hover(s.Background(mono.Hover)), s.Pressed(s.Background(mono.Active)),
				s.Checked(s.Background(s.Transparent), s.TextColor(mono.Text), s.BorderWidth(0)),
			)
		}
	})
}

func kbdChip(label string) ui.Element {
	return ui.Text(label).Style(s.Height(22), s.Padding(2, 8), s.Radius(radiusThumb),
		s.Background(mono.Subtle), s.FontSize(12), s.FontWeight(s.Medium),
		s.TextColor(mono.TextSecondary), s.SingleLine(true))
}

func tagPillToggle(active func() bool, label string, height, padX, fontSize float32, restBorder s.Color, onToggle func()) ui.Element {
	return ui.Button("").Label(label).Checked(active).Style(
		s.Height(height), s.HitSlop(8, 0), s.MaxWidth(240), s.Radius(radiusPill), controlStates,
		s.Padding(0, padX), s.FontSize(fontSize),
		s.BorderWidth(1),
		s.Dynamic(func() s.Attr {
			if active() {
				return s.Of(s.Background(mono.AccentSoft), s.BorderColor(mono.BorderStrong), s.TextColor(mono.AccentText))
			}
			return s.Of(s.Background(mono.Subtle), s.BorderColor(restBorder), s.TextColor(mono.TextSecondary))
		}),
	).OnClick(onToggle).Children(func() {
		ui.Text(label).Style(s.FontSize(fontSize), s.SingleLine(true))
	})
}

// infoTip renders the circular "!" trigger with a hover/focus card.
// Light mode uses the subtle float shadow; dark mode relies on surface elevation
// and border without shadow (ui-design-mono 01 §3).
func infoTip(label string, lines [][2]string) ui.Element {
	anchor := ui.Button("").Label(label).Style(
		s.Width(28), s.Height(28), s.HitSlop(8), s.Padding(0), s.Radius(radiusCtrl), controlStates,
		s.Background(s.Transparent), s.BorderWidth(0), s.TextColor(mono.TextSecondary),
		s.Hover(s.Background(mono.Hover), s.BorderColor(mono.BorderStrong), s.TextColor(mono.Text)),
	).Children(func() {
		ui.Text("!").Style(s.FontSize(12), s.FontWeight(s.Semibold), s.Width(16), s.Height(16), s.TextAlign(s.Center), s.BorderWidth(1), s.BorderColor(mono.TextMuted), s.Radius(radiusPill))
	})
	ui.TooltipBase(anchor, label, func(tip ui.Element) {
		tip.Style(
			s.Width(304), s.Padding(12, 14), s.Radius(radiusCard),
			s.Background(mono.Elevated), s.BorderWidth(1), s.BorderColor(mono.BorderDefault),
			s.Shadow(s.BoxShadow{X: 0, Y: 4, Blur: 16, Spread: 0, Color: mono.FloatShadow}),
		).Children(func() {
			ui.Column().Style(s.Gap(6)).Children(func() {
				ui.Text(label).Style(s.FontSize(12), s.FontWeight(s.Semibold), s.TextColor(mono.Text), s.SingleLine(true))
				for _, line := range lines {
					ui.Row().Style(s.Gap(8), s.Align(s.Center)).Children(func() {
						ui.Text(line[0]).Style(
							s.FontSize(12), s.FontWeight(s.Semibold),
							s.TextColor(mono.AccentText), s.Width(84), s.SingleLine(true),
						)
						ui.Text(line[1]).Style(
							s.FontSize(12), s.TextColor(mono.TextSecondary),
							s.Grow(1), s.SingleLine(true),
						)
					})
				}
			})
		})
	})
	return anchor
}

func sectionHeader(label, addLabel string, onAdd func()) {
	ui.Row().Style(s.Height(28), s.Padding(0, 8), s.Gap(4), s.Align(s.Center)).Children(func() {
		ui.Text(label).Style(s.FontSize(12), s.FontWeight(s.Semibold), s.TextColor(mono.TextMuted), s.Grow(1), s.SingleLine(true))
		if addLabel != "" && onAdd != nil {
			iconButton(iconPlus, addLabel, onAdd)
		}
	})
}

func countText(n func() int) {
	ui.Show(func() bool { return n() > 0 }, func() {
		ui.Text(func() string { return strconv.Itoa(n()) }).Style(
			s.FontSize(12), s.FontFeatures("tnum"), s.TextColor(mono.TextMuted), s.SingleLine(true),
		)
	})
}

// preview flattens text to one line, stopping after maxRunes.
func preview(text string, maxRunes int) string {
	var b strings.Builder
	b.Grow(min(len(text), maxRunes*3))
	written, inSpace := 0, true
	for _, r := range text {
		if unicode.IsSpace(r) {
			inSpace = true
			continue
		}
		if inSpace && written > 0 {
			if written >= maxRunes {
				b.WriteRune('…')
				return b.String()
			}
			b.WriteByte(' ')
			written++
		}
		if written >= maxRunes {
			b.WriteRune('…')
			return b.String()
		}
		b.WriteRune(r)
		written++
		inSpace = false
	}
	return b.String()
}

func filterMenu(glyph *ui.SVG, label string, value func() string, build func(*ui.Menu)) {
	ui.Button("").Label(label).Style(
		s.Height(28), s.HitSlop(8, 0), s.Padding(0, 12), s.Gap(8), s.MaxWidth(176),
		s.Background(mono.Subtle), s.BorderWidth(0), s.Radius(radiusCtrl), controlStates,
	).PopoverMenuButton(func(m *ui.Menu) { m.MaxWidth(320); build(m) }).Children(func() {
		ui.Icon(glyph).Style(s.FontSize(16))
		ui.Text(value).Style(s.FontSize(13), s.SingleLine(true))
		ui.Icon(iconChevronDown).Style(s.FontSize(14))
	})
}
