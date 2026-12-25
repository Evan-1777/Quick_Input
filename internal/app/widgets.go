package app

import (
	"strconv"
	"strings"
	"unicode"

	"github.com/egoist/mygo/ui"
)

// iconButton is a 28x28 toolbar icon button (ui-design-mono 01 §8).
// Transparent at rest, shifting to interactiveHover on hover.
func iconButton(c *ui.Context, p palette, glyph *ui.SVG, label string) ui.Element {
	b := ui.Button(c, "").Label(label).Tooltip(label).
		Size(28, 28).Padding(0).Radius(radiusCtrl).
		Background(ui.Transparent).Border(0, ui.Transparent).TextColor(p.Text)
	b.Children(func() { ui.Icon(c, glyph).FontSize(15) })
	if b.Hovered() {
		b.Background(p.Hover)
	}
	return b
}

func actionButton(c *ui.Context, glyph *ui.SVG, iconColor ui.Color, label string, primary bool, bg, hover, border, text ui.Color) ui.Element {
	var b ui.Element
	if primary {
		b = ui.PrimaryButton(c, "")
	} else {
		b = ui.Button(c, "")
	}
	b.Radius(radiusCtrl).Height(28).Padding(0, 12).Gap(6).
		Background(bg).TextColor(text)
	if border != ui.Transparent {
		b.Border(1, border)
	} else {
		b.Border(0, ui.Transparent)
	}
	if b.Hovered() {
		if hover != ui.Transparent {
			b.Background(hover)
		}
		if primary {
			b.TextColor(text)
		}
	}
	b.Children(func() {
		if glyph != nil {
			ui.Icon(c, glyph).FontSize(14).TextColor(iconColor)
		}
		ui.Text(c, label).FontSize(13).SingleLine()
	})
	return b
}

func primaryButton(c *ui.Context, p palette, glyph *ui.SVG, label string) ui.Element {
	return actionButton(c, glyph, p.OnAccent, label, true, p.Accent, p.AccentHover, ui.Transparent, p.OnAccent)
}

func secondaryButton(c *ui.Context, p palette, glyph *ui.SVG, label string) ui.Element {
	return actionButton(c, glyph, p.TextSecondary, label, false, p.Elevated, p.Hover, p.BorderDefault, p.Text)
}

func ghostButton(c *ui.Context, p palette, label string) ui.Element {
	return actionButton(c, nil, ui.Transparent, label, false, ui.Transparent, p.Hover, ui.Transparent, p.Text)
}

func dangerButton(c *ui.Context, p palette, label string) ui.Element {
	b := actionButton(c, nil, ui.Transparent, label, false, p.DangerSoft, ui.Transparent, ui.Transparent, p.Danger)
	if b.Hovered() {
		b.Border(1, p.DangerBorder)
	}
	return b
}

func chip(c *ui.Context, label string, bg, border, text ui.Color, fontSize, padX, radius float32, glyph *ui.SVG) ui.Element {
	box := ui.Row(c).Height(20).Padding(0, padX).Gap(4).Radius(radius).
		Background(bg).AlignItems(ui.Center)
	if border != ui.Transparent {
		box.Border(1, border)
	}
	box.Children(func() {
		if glyph != nil {
			ui.Icon(c, glyph).FontSize(11).TextColor(text)
		}
		ui.Text(c, label).FontSize(fontSize).TextColor(text).SingleLine()
	})
	return box
}

func metaBadge(c *ui.Context, p palette, label string) ui.Element {
	return chip(c, label, p.Subtle, p.BorderSubtle, p.TextSecondary, 11.5, 8, radiusPill, nil)
}

func varBadge(c *ui.Context, p palette, label string, onSelected bool) ui.Element {
	if label == "" {
		return ui.Element{}
	}
	bg, border := p.AccentSoft, ui.Transparent
	if onSelected {
		bg, border = p.Elevated, p.BorderDefault
	}
	return chip(c, label, bg, border, p.AccentText, 11, 7, radiusPill, iconBraces)
}

func kbdChip(c *ui.Context, p palette, label string) ui.Element {
	return chip(c, label, p.Panel, p.BorderDefault, p.TextSecondary, 11, 6, radiusThumb, nil)
}

func tagPillToggle(c *ui.Context, p palette, on *bool, label string, height, padX, fontSize float32, restBorder ui.Color) ui.Element {
	tg := ui.Toggle(c, on, label).Height(height).Radius(radiusPill).
		Padding(0, padX).FontSize(fontSize)
	if *on {
		tg.Background(p.AccentSoft).Border(1, p.BorderStrong).TextColor(p.AccentText)
	} else {
		tg.Background(p.Subtle).Border(1, restBorder).TextColor(p.TextSecondary)
	}
	return tg
}

// infoTip renders the circular "!" trigger with a hover/focus card.
// Light mode uses the subtle float shadow; dark mode relies on surface elevation
// and border without shadow (ui-design-mono 01 §3).
func infoTip(c *ui.Context, p palette, label string, lines [][2]string) ui.Element {
	anchor := ui.Button(c, "").Label(label).
		Size(18, 18).Padding(0).Radius(radiusPill).
		Background(p.Subtle).Border(1, p.BorderDefault).TextColor(p.TextSecondary)
	anchor.Children(func() {
		ui.Text(c, "!").FontSize(11).Bold().TextColor(p.TextSecondary).SingleLine()
	})
	if anchor.Hovered() {
		anchor.Background(p.Hover).Border(1, p.BorderStrong).TextColor(p.Text)
	}
	ui.TooltipBase(c, anchor, func(tip ui.Element) {
		tip.AttachTo(anchor, ui.AnchorBottom, ui.AnchorTop).Margin(6, 0, 0, 0)
		tip.Width(304).Padding(12, 14).Radius(radiusCard).
			Background(p.Elevated).Border(1, p.BorderDefault)
		if !p.Dark {
			tip.Shadow(0, 4, 16, 0, ui.RGBA(26, 29, 35, 0.09))
		}
		tip.Children(func() {
			ui.Column(c).Gap(6).Children(func() {
				ui.Text(c, label).FontSize(12).Bold().TextColor(p.Text).SingleLine()
				for _, line := range lines {
					ui.Row(c).Gap(8).AlignItems(ui.Center).Children(func() {
						ui.Text(c, line[0]).FontSize(11.5).Bold().
							TextColor(p.AccentText).Width(84).SingleLine()
						ui.Text(c, line[1]).FontSize(11.5).
							TextColor(p.TextSecondary).Grow(1).SingleLine()
					})
				}
			})
		})
	})
	return anchor
}

func sectionHeader(c *ui.Context, p palette, label, addLabel string, onAdd func()) {
	ui.Row(c).Height(28).Padding(0, 8).Gap(4).AlignItems(ui.Center).Children(func() {
		ui.Text(c, label).FontSize(12).Bold().TextColor(p.TextMuted).Grow(1).SingleLine()
		if addLabel != "" && onAdd != nil {
			if iconButton(c, p, iconPlus, addLabel).Size(22, 22).Clicked() {
				onAdd()
			}
		}
	})
}

func countText(c *ui.Context, p palette, n int) {
	if n > 0 {
		ui.Text(c, strconv.Itoa(n)).FontSize(12).FontFeatures("tnum").TextColor(p.TextMuted).SingleLine()
	}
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
