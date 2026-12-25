package app

import "github.com/egoist/mygo/ui"

// ui-design-mono v0.4.0 radius tokens (mapped from .ui-design/tokens/tokens.json).
const (
	radiusCard  = float32(12)
	radiusCtrl  = float32(8)
	radiusThumb = float32(6)
	radiusPill  = float32(9999)
)

// palette holds the exact sRGB equivalents of ui-design-mono v0.4.0 OKLCH tokens.
type palette struct {
	Dark            bool
	Canvas          ui.Color // surface.canvas
	Panel           ui.Color // surface.panel
	Subtle          ui.Color // surface.subtle
	Elevated        ui.Color // surface.elevated
	Hover           ui.Color // surface.interactiveHover
	Active          ui.Color // surface.interactiveActive
	BorderSubtle    ui.Color // border.subtle
	BorderDefault   ui.Color // border.default
	BorderStrong    ui.Color // border.strong
	Focus           ui.Color // border.focus
	Text            ui.Color // text.primary
	TextSecondary   ui.Color // text.secondary
	TextMuted       ui.Color // text.muted
	TextInverse     ui.Color // text.inverse
	Accent          ui.Color // accent.solid
	AccentHover     ui.Color // accent.hover
	AccentSoft      ui.Color // accent.soft
	AccentText      ui.Color // accent.text
	OnAccent        ui.Color // accent.contrast
	SwitcherTrack   ui.Color // control.switcherTrack
	SwitcherOutline ui.Color // control.switcherOutline
	Warning         ui.Color // status.warning.fg
	WarningSoft     ui.Color // status.warning.bg
	WarningBorder   ui.Color // status.warning.border
	Danger          ui.Color // status.danger.fg
	DangerSoft      ui.Color // status.danger.bg
	DangerBorder    ui.Color // status.danger.border
	Info            ui.Color // status.info.fg
}

var lightPalette = palette{
	Dark:            false,
	Canvas:          ui.Hex("#FAFAFC"),
	Panel:           ui.Hex("#F0F2F4"),
	Subtle:          ui.Hex("#F5F6F8"),
	Elevated:        ui.Hex("#FFFFFF"),
	Hover:           ui.Hex("#E6E8EC"),
	Active:          ui.Hex("#D8DBE0"),
	BorderSubtle:    ui.Hex("#DFE1E5"),
	BorderDefault:   ui.Hex("#CBCED3"),
	BorderStrong:    ui.Hex("#6D727A"),
	Focus:           ui.Hex("#2B303B"),
	Text:            ui.Hex("#1A1D23"),
	TextSecondary:   ui.Hex("#41454D"),
	TextMuted:       ui.Hex("#51555D"),
	TextInverse:     ui.Hex("#FBFCFD"),
	Accent:          ui.Hex("#20242C"),
	AccentHover:     ui.Hex("#333842"),
	AccentSoft:      ui.Hex("#DEE1E7"),
	AccentText:      ui.Hex("#242932"),
	OnAccent:        ui.Hex("#FBFCFD"),
	SwitcherTrack:   ui.Hex("#E2E4E9"),
	SwitcherOutline: ui.Hex("#70747D"),
	Warning:         ui.Hex("#824D00"),
	WarningSoft:     ui.Hex("#F6E8D0"),
	WarningBorder:   ui.Hex("#DDC39C"),
	Danger:          ui.Hex("#A32226"),
	DangerSoft:      ui.Hex("#FFE2DF"),
	DangerBorder:    ui.Hex("#F0B5AF"),
	Info:            ui.Hex("#075485"),
}

var darkPalette = palette{
	Dark:            true,
	Canvas:          ui.Hex("#101214"),
	Panel:           ui.Hex("#17181C"),
	Subtle:          ui.Hex("#141518"),
	Elevated:        ui.Hex("#1F2226"),
	Hover:           ui.Hex("#26292E"),
	Active:          ui.Hex("#35383E"),
	BorderSubtle:    ui.Hex("#292B30"),
	BorderDefault:   ui.Hex("#373B41"),
	BorderStrong:    ui.Hex("#767A83"),
	Focus:           ui.Hex("#DBDEE5"),
	Text:            ui.Hex("#EDEEF1"),
	TextSecondary:   ui.Hex("#BEC1C8"),
	TextMuted:       ui.Hex("#A1A5AC"),
	TextInverse:     ui.Hex("#101214"),
	Accent:          ui.Hex("#E6E8EC"),
	AccentHover:     ui.Hex("#CED1D7"),
	AccentSoft:      ui.Hex("#2F333B"),
	AccentText:      ui.Hex("#E2E5E9"),
	OnAccent:        ui.Hex("#101214"),
	SwitcherTrack:   ui.Hex("#23252A"),
	SwitcherOutline: ui.Hex("#80838B"),
	Warning:         ui.Hex("#E5B15B"),
	WarningSoft:     ui.Hex("#2C1F0B"),
	WarningBorder:   ui.Hex("#4E3916"),
	Danger:          ui.Hex("#FC7A73"),
	DangerSoft:      ui.Hex("#341816"),
	DangerBorder:    ui.Hex("#5D2D2A"),
	Info:            ui.Hex("#7CB8EA"),
}

var (
	cachedLightTheme = buildTheme(false)
	cachedDarkTheme  = buildTheme(true)
)

func buildTheme(dark bool) *ui.Theme {
	t := ui.LightTheme()
	p := lightPalette
	if dark {
		t = ui.DarkTheme()
		p = darkPalette
	}
	t.Background = p.Canvas
	t.Surface = p.Elevated
	t.SurfaceHover = p.Hover
	t.SurfacePressed = p.Active
	t.Border = p.BorderDefault
	t.Text = p.Text
	t.TextMuted = p.TextMuted
	t.Accent = p.Accent
	t.AccentText = p.OnAccent
	t.AccentHover = p.AccentHover
	t.AccentPressed = p.AccentHover
	t.Danger = p.Danger
	t.Warning = p.Warning
	t.Success = p.Info
	t.Selection = p.AccentSoft
	t.Focus = p.Focus
	t.Inverse = p.Text
	t.InverseText = p.TextInverse
	t.Scrollbar = p.BorderDefault
	t.ScrollbarWidth = 4
	t.Radius = radiusCtrl
	t.Spacing = 4
	t.FontSize = 13.5
	return t
}

// useTheme installs the cached mono theme for the current frame with zero allocations.
func useTheme(c *ui.Context) (*ui.Theme, palette) {
	if c.Theme().Dark {
		c.SetTheme(cachedDarkTheme)
		return cachedDarkTheme, darkPalette
	}
	c.SetTheme(cachedLightTheme)
	return cachedLightTheme, lightPalette
}
