package app

import (
	"strconv"
	"strings"
	"unicode"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// iconButton is a 28x28 toolbar icon button (ui-design-mono 01 §8).
// Transparent at rest, shifting to interactiveHover on hover.
func iconButton(glyph *ui.SVG, label string, onClick func()) ui.Element {
	return ui.Button("").Label(label).Tooltip(label).Style(
		s.Width(28), s.Height(28), s.Padding(0), s.Radius(radiusCtrl),
		s.Background(s.Transparent), s.BorderWidth(0), s.TextColor(mono.Text),
		s.Hover(s.Background(mono.Hover)),
	).OnClick(onClick).Children(func() {
		ui.Icon(glyph).Style(s.FontSize(15))
	})
}

func actionButton(glyph *ui.SVG, iconColor s.Color, label string, primary bool, bg, hover, border, text s.Color, onClick func()) ui.Element {
	var b ui.Element
	if primary {
		b = ui.PrimaryButton("")
	} else {
		b = ui.Button("")
	}
	bw := float32(0)
	if border != s.Transparent {
		bw = 1
	}
	hoverAttrs := s.Of(s.Background(hover))
	if primary {
		hoverAttrs = s.Of(s.Background(hover), s.TextColor(text))
	}
	return b.Style(
		s.Radius(radiusCtrl), s.Height(28), s.Padding(0, 12), s.Gap(6),
		s.Background(bg), s.TextColor(text),
		s.BorderWidth(bw), s.BorderColor(border),
		s.Hover(hoverAttrs),
	).OnClick(onClick).Children(func() {
		if glyph != nil {
			ui.Icon(glyph).Style(s.FontSize(14), s.TextColor(iconColor))
		}
		ui.Text(label).Style(s.FontSize(13), s.SingleLine(true))
	})
}

func actionButtonFn(glyphFn func() *ui.SVG, iconColor s.Color, labelFn func() string, primary bool, bg, hover, border, text s.Color, onClick func()) ui.Element {
	var b ui.Element
	if primary {
		b = ui.PrimaryButton("")
	} else {
		b = ui.Button("")
	}
	bw := float32(0)
	if border != s.Transparent {
		bw = 1
	}
	hoverAttrs := s.Of(s.Background(hover))
	if primary {
		hoverAttrs = s.Of(s.Background(hover), s.TextColor(text))
	}
	return b.Style(
		s.Radius(radiusCtrl), s.Height(28), s.Padding(0, 12), s.Gap(6),
		s.Background(bg), s.TextColor(text),
		s.BorderWidth(bw), s.BorderColor(border),
		s.Hover(hoverAttrs),
	).OnClick(onClick).Children(func() {
		ui.Icon(glyphFn).Style(s.FontSize(14), s.TextColor(iconColor))
		ui.Text(labelFn).Style(s.FontSize(13), s.SingleLine(true))
	})
}

func primaryButton(glyph *ui.SVG, label string, onClick func()) ui.Element {
	return actionButton(glyph, mono.OnAccent, label, true, mono.Accent, mono.AccentHover, s.Transparent, mono.OnAccent, onClick)
}

func secondaryButton(glyph *ui.SVG, label string, onClick func()) ui.Element {
	return actionButton(glyph, mono.TextSecondary, label, false, mono.Elevated, mono.Hover, mono.BorderDefault, mono.Text, onClick)
}

func ghostButton(label string, onClick func()) ui.Element {
	return actionButton(nil, s.Transparent, label, false, s.Transparent, mono.Hover, s.Transparent, mono.Text, onClick)
}

func dangerButton(label string, onClick func()) ui.Element {
	return ui.Button("").Style(
		s.Radius(radiusCtrl), s.Height(28), s.Padding(0, 12), s.Gap(6),
		s.Background(mono.DangerSoft), s.TextColor(mono.Danger),
		s.BorderWidth(0), s.BorderColor(mono.DangerBorder),
		s.Hover(s.BorderWidth(1), s.BorderColor(mono.DangerBorder)),
	).OnClick(onClick).Children(func() {
		ui.Text(label).Style(s.FontSize(13), s.SingleLine(true))
	})
}

func chip(label string, bg, border, text s.Color, fontSize, padX, radius float32, glyph *ui.SVG) ui.Element {
	bw := float32(0)
	if border != s.Transparent {
		bw = 1
	}
	return ui.Row().Style(
		s.Height(20), s.Padding(0, padX), s.Gap(4), s.Radius(radius),
		s.Background(bg), s.Align(s.Center),
		s.BorderWidth(bw), s.BorderColor(border),
	).Children(func() {
		if glyph != nil {
			ui.Icon(glyph).Style(s.FontSize(11), s.TextColor(text))
		}
		ui.Text(label).Style(s.FontSize(fontSize), s.TextColor(text), s.SingleLine(true))
	})
}

func metaBadge(label string) ui.Element {
	return chip(label, mono.Subtle, mono.BorderSubtle, mono.TextSecondary, 11.5, 8, radiusPill, nil)
}

func varBadge(label string, onSelected bool) ui.Element {
	if label == "" {
		return ui.Element{}
	}
	bg, border := mono.AccentSoft, s.Transparent
	if onSelected {
		bg, border = mono.Elevated, mono.BorderDefault
	}
	return chip(label, bg, border, mono.AccentText, 11, 7, radiusPill, iconBraces)
}

func varBadgeReactive(label string, onSelected func() bool) ui.Element {
	if label == "" {
		return ui.Element{}
	}
	return ui.Row().Style(
		s.Height(20), s.Padding(0, 7), s.Gap(4), s.Radius(radiusPill),
		s.Align(s.Center),
		s.Dynamic(func() s.Attr {
			if onSelected() {
				return s.Of(s.Background(mono.Elevated), s.BorderWidth(1), s.BorderColor(mono.BorderDefault))
			}
			return s.Of(s.Background(mono.AccentSoft), s.BorderWidth(0))
		}),
	).Children(func() {
		ui.Icon(iconBraces).Style(s.FontSize(11), s.TextColor(mono.AccentText))
		ui.Text(label).Style(s.FontSize(11), s.TextColor(mono.AccentText), s.SingleLine(true))
	})
}

func kbdChip(label string) ui.Element {
	return chip(label, mono.Panel, mono.BorderDefault, mono.TextSecondary, 11, 6, radiusThumb, nil)
}

func tagPillToggle(active func() bool, label string, height, padX, fontSize float32, restBorder s.Color, onToggle func()) ui.Element {
	return ui.Button("").Label(label).Style(
		s.Height(height), s.Radius(radiusPill),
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
		s.Width(18), s.Height(18), s.Padding(0), s.Radius(radiusPill),
		s.Background(mono.Subtle), s.BorderWidth(1), s.BorderColor(mono.BorderDefault),
		s.TextColor(mono.TextSecondary),
		s.Hover(s.Background(mono.Hover), s.BorderColor(mono.BorderStrong), s.TextColor(mono.Text)),
	).Children(func() {
		ui.Text("!").Style(s.FontSize(11), s.FontWeight(s.Bold), s.TextColor(mono.TextSecondary), s.SingleLine(true))
	})
	ui.TooltipBase(anchor, label, func(tip ui.Element) {
		tip.Style(
			s.Width(304), s.Padding(12, 14), s.Radius(radiusCard),
			s.Background(mono.Elevated), s.BorderWidth(1), s.BorderColor(mono.BorderDefault),
			s.Shadow(s.BoxShadow{X: 0, Y: 4, Blur: 16, Spread: 0, Color: mono.FloatShadow}),
		).Children(func() {
			ui.Column().Style(s.Gap(6)).Children(func() {
				ui.Text(label).Style(s.FontSize(12), s.FontWeight(s.Bold), s.TextColor(mono.Text), s.SingleLine(true))
				for _, line := range lines {
					ui.Row().Style(s.Gap(8), s.Align(s.Center)).Children(func() {
						ui.Text(line[0]).Style(
							s.FontSize(11.5), s.FontWeight(s.Bold),
							s.TextColor(mono.AccentText), s.Width(84), s.SingleLine(true),
						)
						ui.Text(line[1]).Style(
							s.FontSize(11.5), s.TextColor(mono.TextSecondary),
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
		ui.Text(label).Style(s.FontSize(12), s.FontWeight(s.Bold), s.TextColor(mono.TextMuted), s.Grow(1), s.SingleLine(true))
		if addLabel != "" && onAdd != nil {
			iconButton(iconPlus, addLabel, onAdd).Style(s.Width(22), s.Height(22))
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
