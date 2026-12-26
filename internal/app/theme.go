package app

import (
	"time"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// ui-design-mono v0.4.0 radius tokens (mapped from .ui-design/tokens/tokens.json).
const (
	radiusCard  = float32(12)
	radiusCtrl  = float32(8)
	radiusThumb = float32(6)
	radiusPill  = float32(9999)
)

// monoPalette holds light/dark reactive equivalents of ui-design-mono v0.4.0 OKLCH tokens.
type monoPalette struct {
	Canvas          s.Color // surface.canvas
	Panel           s.Color // surface.panel
	Subtle          s.Color // surface.subtle
	Elevated        s.Color // surface.elevated
	Hover           s.Color // surface.interactiveHover
	Active          s.Color // surface.interactiveActive
	BorderSubtle    s.Color // border.subtle
	BorderDefault   s.Color // border.default
	BorderStrong    s.Color // border.strong
	Focus           s.Color // border.focus
	Text            s.Color // text.primary
	TextSecondary   s.Color // text.secondary
	TextMuted       s.Color // text.muted
	TextInverse     s.Color // text.inverse
	Accent          s.Color // accent.solid
	AccentHover     s.Color // accent.hover
	AccentSoft      s.Color // accent.soft
	AccentText      s.Color // accent.text
	OnAccent        s.Color // accent.contrast
	SwitcherTrack   s.Color // control.switcherTrack
	SwitcherOutline s.Color // control.switcherOutline
	SwitcherThumb   s.Color // active thumb fill in CapsuleTabs
	Warning         s.Color // status.warning.fg
	WarningSoft     s.Color // status.warning.bg
	WarningBorder   s.Color // status.warning.border
	Danger          s.Color // status.danger.fg
	DangerSoft      s.Color // status.danger.bg
	DangerBorder    s.Color // status.danger.border
	Info            s.Color // status.info.fg
	FloatShadow     s.Color // light-mode tooltip elevation shadow; transparent in dark mode
}

var mono = monoPalette{
	Canvas:          s.LightDark(s.Hex("#FAFAFC"), s.Hex("#101214")),
	Panel:           s.LightDark(s.Hex("#F0F2F4"), s.Hex("#17181C")),
	Subtle:          s.LightDark(s.Hex("#F5F6F8"), s.Hex("#141518")),
	Elevated:        s.LightDark(s.Hex("#FFFFFF"), s.Hex("#1F2226")),
	Hover:           s.LightDark(s.Hex("#E6E8EC"), s.Hex("#26292E")),
	Active:          s.LightDark(s.Hex("#D8DBE0"), s.Hex("#35383E")),
	BorderSubtle:    s.LightDark(s.Hex("#DFE1E5"), s.Hex("#292B30")),
	BorderDefault:   s.LightDark(s.Hex("#CBCED3"), s.Hex("#373B41")),
	BorderStrong:    s.LightDark(s.Hex("#6D727A"), s.Hex("#767A83")),
	Focus:           s.LightDark(s.Hex("#2B303B"), s.Hex("#DBDEE5")),
	Text:            s.LightDark(s.Hex("#1A1D23"), s.Hex("#EDEEF1")),
	TextSecondary:   s.LightDark(s.Hex("#41454D"), s.Hex("#BEC1C8")),
	TextMuted:       s.LightDark(s.Hex("#51555D"), s.Hex("#A1A5AC")),
	TextInverse:     s.LightDark(s.Hex("#FBFCFD"), s.Hex("#101214")),
	Accent:          s.LightDark(s.Hex("#20242C"), s.Hex("#E6E8EC")),
	AccentHover:     s.LightDark(s.Hex("#333842"), s.Hex("#CED1D7")),
	AccentSoft:      s.LightDark(s.Hex("#DEE1E7"), s.Hex("#2F333B")),
	AccentText:      s.LightDark(s.Hex("#242932"), s.Hex("#E2E5E9")),
	OnAccent:        s.LightDark(s.Hex("#FBFCFD"), s.Hex("#101214")),
	SwitcherTrack:   s.LightDark(s.Hex("#E2E4E9"), s.Hex("#23252A")),
	SwitcherOutline: s.LightDark(s.Hex("#70747D"), s.Hex("#80838B")),
	SwitcherThumb:   s.LightDark(s.Hex("#FFFFFF"), s.Hex("#35383E")),
	Warning:         s.LightDark(s.Hex("#824D00"), s.Hex("#E5B15B")),
	WarningSoft:     s.LightDark(s.Hex("#F6E8D0"), s.Hex("#2C1F0B")),
	WarningBorder:   s.LightDark(s.Hex("#DDC39C"), s.Hex("#4E3916")),
	Danger:          s.LightDark(s.Hex("#A32226"), s.Hex("#FC7A73")),
	DangerSoft:      s.LightDark(s.Hex("#FFE2DF"), s.Hex("#341816")),
	DangerBorder:    s.LightDark(s.Hex("#F0B5AF"), s.Hex("#5D2D2A")),
	Info:            s.LightDark(s.Hex("#075485"), s.Hex("#7CB8EA")),
	FloatShadow:     s.LightDark(s.RGBA(26, 29, 35, 0.09), s.Transparent),
}

// Reusable style bundles for layout symmetry and zero per-element overhead.
var (
	// Animate press geometry only. Palette changes must reach text and surfaces in the same frame.
	pressMotion = ui.Animate(&ui.Transition{
		Pose:      true,
		Animation: ui.Animation{Duration: 150 * time.Millisecond, Ease: ui.CubicBezier(.2, 0, 0, 1)},
	})
	controlStates = s.Of(
		s.Hover(s.Background(mono.Hover)), s.Pressed(s.Background(mono.Active), s.Scale(.98)), pressMotion,
		s.Disabled(s.Background(mono.Subtle), s.TextColor(mono.TextMuted), s.BorderColor(s.Transparent)),
	)
	fieldStyle = s.Of(
		s.Padding(0, 12), s.Height(32), s.FontSize(14), s.Radius(radiusCtrl),
		s.Background(mono.Subtle), s.BorderWidth(1), s.BorderColor(s.Transparent),
		s.Hover(s.BorderColor(mono.BorderDefault)),
		s.Focused(s.BorderColor(mono.Focus), s.Background(mono.Elevated)),
	)
	toolbarStyle       = s.Of(s.Height(48), s.Padding(0, 16), s.Gap(8), s.Align(s.Center))
	pageTitle          = s.Of(s.FontSize(20), s.FontWeight(s.Semibold), s.LineHeight(1.35), s.TextColor(mono.Text))
	sectionTitle       = s.Of(s.FontSize(16), s.FontWeight(s.Semibold), s.LineHeight(1.35), s.TextColor(mono.Text))
	captionStyle       = s.Of(s.FontSize(13), s.TextColor(mono.TextMuted), s.LineHeight(1.5))
	readingStyle       = s.Of(s.FontSize(14), s.LineHeight(1.65), s.TextColor(mono.Text))
	styleFill          = s.Of(s.Width(s.Fill), s.Height(s.Fill))
	styleRowCenter     = s.Of(s.Align(s.Center))
	styleEnclosedCard  = s.Of(s.Radius(radiusCard), s.Background(mono.Elevated), s.Overflow(s.Clip))
	styleTransparentIn = s.Of(s.Background(s.Transparent), s.BorderWidth(0))
)

var (
	cachedLightTheme = buildTheme(false)
	cachedDarkTheme  = buildTheme(true)
)

func buildTheme(dark bool) *ui.Theme {
	t := ui.LightTheme()
	if dark {
		t = ui.DarkTheme()
		t.Background = s.Hex("#101214")
		t.Surface = s.Hex("#1F2226")
		t.SurfaceHover = s.Hex("#26292E")
		t.SurfacePressed = s.Hex("#35383E")
		t.Border = s.Hex("#373B41")
		t.Text = s.Hex("#EDEEF1")
		t.TextMuted = s.Hex("#A1A5AC")
		t.Accent = s.Hex("#E6E8EC")
		t.AccentText = s.Hex("#101214")
		t.AccentHover = s.Hex("#CED1D7")
		t.AccentPressed = s.Hex("#CED1D7")
		t.Danger = s.Hex("#FC7A73")
		t.Warning = s.Hex("#E5B15B")
		t.Success = s.Hex("#7CB8EA")
		t.Selection = s.Hex("#2F333B")
		t.Focus = s.Hex("#DBDEE5")
		t.Inverse = s.Hex("#EDEEF1")
		t.InverseText = s.Hex("#101214")
		t.Scrollbar = s.Hex("#373B41")
	} else {
		t.Background = s.Hex("#FAFAFC")
		t.Surface = s.Hex("#FFFFFF")
		t.SurfaceHover = s.Hex("#E6E8EC")
		t.SurfacePressed = s.Hex("#D8DBE0")
		t.Border = s.Hex("#CBCED3")
		t.Text = s.Hex("#1A1D23")
		t.TextMuted = s.Hex("#51555D")
		t.Accent = s.Hex("#20242C")
		t.AccentText = s.Hex("#FBFCFD")
		t.AccentHover = s.Hex("#333842")
		t.AccentPressed = s.Hex("#333842")
		t.Danger = s.Hex("#A32226")
		t.Warning = s.Hex("#824D00")
		t.Success = s.Hex("#075485")
		t.Selection = s.Hex("#DEE1E7")
		t.Focus = s.Hex("#2B303B")
		t.Inverse = s.Hex("#1A1D23")
		t.InverseText = s.Hex("#FBFCFD")
		t.Scrollbar = s.Hex("#CBCED3")
	}
	t.ScrollbarWidth = 4
	t.Radius = radiusCtrl
	t.Spacing = 4
	t.FontSize = 14
	return t
}

// installTheme registers the cached mono light/dark themes on the current window.
func installTheme(c *ui.Context) {
	c.SetThemes(cachedLightTheme, cachedDarkTheme)
}
