package app

import (
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

const iconSVGHead = `<svg xmlns="http://www.w3.org/2000/svg" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="1.75" stroke-linecap="round" stroke-linejoin="round">`
const iconSVGFoot = `</svg>`

func icon(body string) *ui.SVG {
	return ui.MustParseSVG([]byte(iconSVGHead + body + iconSVGFoot))
}

var (
	iconSelect      = icon(`<path d="m3 6 2 2 4-4M12 6h9M3 13l2 2 4-4M12 13h9M4 20h17"/>`)
	iconSearch      = icon(`<circle cx="11" cy="11" r="7"/><path d="m20 20-3.6-3.6"/>`)
	iconClose       = icon(`<path d="M18 6 6 18M6 6l12 12"/>`)
	iconPlus        = icon(`<path d="M12 5v14M5 12h14"/>`)
	iconPencil      = icon(`<path d="M12 20h9"/><path d="M16.5 3.5a2.1 2.1 0 0 1 3 3L7 19l-4 1 1-4Z"/>`)
	iconTrash       = icon(`<path d="M3 6h18M8 6V4h8v2M19 6l-1 14H6L5 6M10 11v5M14 11v5"/>`)
	iconSettings    = icon(`<circle cx="12" cy="12" r="3"/><path d="M19.4 15a1.65 1.65 0 0 0 .33 1.82l.06.06a2 2 0 1 1-2.83 2.83l-.06-.06a1.65 1.65 0 0 0-1.82-.33 1.65 1.65 0 0 0-1 1.51V21a2 2 0 1 1-4 0v-.09a1.65 1.65 0 0 0-1-1.51 1.65 1.65 0 0 0-1.82.33l-.06.06a2 2 0 1 1-2.83-2.83l.06-.06a1.65 1.65 0 0 0 .33-1.82 1.65 1.65 0 0 0-1.51-1H3a2 2 0 1 1 0-4h.09a1.65 1.65 0 0 0 1.51-1 1.65 1.65 0 0 0-.33-1.82l-.06-.06a2 2 0 1 1 2.83-2.83l.06.06a1.65 1.65 0 0 0 1.82.33H9a1.65 1.65 0 0 0 1-1.51V3a2 2 0 1 1 4 0v.09a1.65 1.65 0 0 0 1 1.51 1.65 1.65 0 0 0 1.82-.33l.06-.06a2 2 0 1 1 2.83 2.83l-.06.06a1.65 1.65 0 0 0-.33 1.82V9c.26.6.77 1.02 1.51 1H21a2 2 0 1 1 0 4h-.09a1.65 1.65 0 0 0-1.51 1Z"/>`)
	iconChevronDown = icon(`<path d="m6 9 6 6 6-6"/>`)
	iconChevronLeft = icon(`<path d="m15 18-6-6 6-6"/>`)
	iconCheck       = icon(`<path d="m20 6-11 11-5-5"/>`)
	iconPanel       = icon(`<rect x="3" y="4" width="18" height="16" rx="2"/><path d="M3 9h18"/>`)
	iconFolder      = icon(`<path d="M3 6h6l2 2h10v10H3V6Z"/>`)
	iconTag         = icon(`<path d="M4 4h7l9 9-7 7-9-9V4Z"/><circle cx="8" cy="8" r="1.2"/>`)
	iconInbox       = icon(`<path d="M4 5h16v14H4V5Z"/><path d="M4 13h4l2 3h4l2-3h4"/>`)
	iconAlert       = icon(`<path d="M12 3 2 21h20L12 3Z"/><path d="M12 9v5M12 18h.01"/>`)
	iconCopy        = icon(`<rect x="9" y="9" width="11" height="11" rx="2"/><path d="M5 15H4a2 2 0 0 1-2-2V4a2 2 0 0 1 2-2h9a2 2 0 0 1 2 2v1"/>`)
	iconReturn      = icon(`<path d="M9 10 4 15l5 5"/><path d="M20 4v7a4 4 0 0 1-4 4H4"/>`)
	iconLayers      = icon(`<path d="m12 3 9 5-9 5-9-5 9-5Z"/><path d="m3 12 9 5 9-5"/><path d="m3 16 9 5 9-5"/>`)
	iconBraces      = icon(`<path d="M8 3H7a2 2 0 0 0-2 2v5a2 2 0 0 1-2 2 2 2 0 0 1 2 2v5a2 2 0 0 0 2 2h1"/><path d="M16 3h1a2 2 0 0 1 2 2v5a2 2 0 0 0 2 2 2 2 0 0 0-2 2v5a2 2 0 0 1-2 2h-1"/>`)
	iconSidebar     = icon(`<rect x="3" y="4" width="18" height="16" rx="2"/><path d="M9 4v16"/>`)
)

// appMark is the product mark: a mono graphite rounded tile with two crisp bars.
func appMark(size float32) ui.Element {
	bar := max(size*0.12, 2)
	return ui.Box().Style(
		s.Width(size), s.Height(size),
		s.Radius(size*0.26), s.Background(mono.Accent), s.Overflow(s.Clip),
	).Children(func() {
		ui.Box().Style(
			s.Width(size*0.48), s.Height(bar),
			s.Radius(bar/2), s.Background(mono.OnAccent),
			s.Position(s.Absolute), s.Top(size*0.31), s.Left(size*0.26),
		)
		ui.Box().Style(
			s.Width(size*0.30), s.Height(bar),
			s.Radius(bar/2), s.Background(mono.OnAccent),
			s.Position(s.Absolute), s.Top(size*0.56), s.Left(size*0.26),
		)
	})
}
