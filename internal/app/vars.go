package app

import (
	"slices"
	"strings"
	"time"
)

const (
	varDate     = "date"
	varTime     = "time"
	varDateTime = "datetime"
)

type varTokenKind uint8

const (
	tokenLiteral varTokenKind = iota
	tokenBuiltin
	tokenCustom
)

type varToken struct {
	kind      varTokenKind
	text      string // literal text, normalized builtin key, or custom variable name
	customIdx int    // index in templateInfo.custom for tokenCustom
}

// templateInfo stores the pre-parsed representation of a snippet body so
// rendering and UI badges avoid rescanning on every frame.
type templateInfo struct {
	tokens   []varToken
	builtins []string
	custom   []string
	hasAny   bool
}

func (ti templateInfo) hasCustom() bool { return len(ti.custom) > 0 }

func builtinKey(name string) (string, bool) {
	switch strings.ToLower(name) {
	case varDate:
		return varDate, true
	case varTime:
		return varTime, true
	case varDateTime:
		return varDateTime, true
	default:
		return "", false
	}
}

func resolveBuiltin(key string, now time.Time) string {
	switch key {
	case varDate:
		return now.Format("2006-01-02")
	case varTime:
		return now.Format("15:04")
	case varDateTime:
		return now.Format("2006-01-02 15:04")
	default:
		return ""
	}
}

// parseTemplate performs a single-pass scan for {{...}} placeholders without
// regex overhead. Empty tokens ({{}}), multiline tokens, and unclosed braces
// remain literal text.
func parseTemplate(text string) templateInfo {
	if !strings.Contains(text, "{{") {
		return templateInfo{}
	}
	var info templateInfo
	pos := 0
	for pos < len(text) {
		open := strings.Index(text[pos:], "{{")
		if open < 0 {
			info.tokens = append(info.tokens, varToken{kind: tokenLiteral, text: text[pos:]})
			break
		}
		open += pos
		for open+2 < len(text) && text[open+2] == '{' {
			open++
		}
		closeIdx := strings.Index(text[open+2:], "}}")
		if closeIdx < 0 {
			info.tokens = append(info.tokens, varToken{kind: tokenLiteral, text: text[pos:]})
			break
		}
		closeIdx += open + 2
		rawName := text[open+2 : closeIdx]
		name := strings.TrimSpace(rawName)
		if name == "" || strings.Contains(rawName, "{{") || strings.ContainsAny(rawName, "\r\n") {
			next := open + 2
			info.tokens = append(info.tokens, varToken{kind: tokenLiteral, text: text[pos:next]})
			pos = next
			continue
		}
		if open > pos {
			info.tokens = append(info.tokens, varToken{kind: tokenLiteral, text: text[pos:open]})
		}
		info.hasAny = true
		if key, ok := builtinKey(name); ok {
			info.tokens = append(info.tokens, varToken{kind: tokenBuiltin, text: key})
			if !slices.Contains(info.builtins, key) {
				info.builtins = append(info.builtins, key)
			}
		} else {
			idx := slices.Index(info.custom, name)
			if idx < 0 {
				idx = len(info.custom)
				info.custom = append(info.custom, name)
			}
			info.tokens = append(info.tokens, varToken{kind: tokenCustom, text: name, customIdx: idx})
		}
		pos = closeIdx + 2
	}
	if !info.hasAny {
		return templateInfo{}
	}
	return info
}

// render resolves built-ins using now and custom variables by index from values,
// avoiding map allocations on every overlay frame. When keepEmpty is true,
// unfilled custom placeholders stay visible as {{name}}.
func (ti templateInfo) render(fallback string, values []string, now time.Time, keepEmpty bool) string {
	if !ti.hasAny {
		return fallback
	}
	var b strings.Builder
	b.Grow(len(fallback) + len(ti.builtins)*16)
	for _, tok := range ti.tokens {
		switch tok.kind {
		case tokenLiteral:
			b.WriteString(tok.text)
		case tokenBuiltin:
			b.WriteString(resolveBuiltin(tok.text, now))
		case tokenCustom:
			var v string
			if tok.customIdx < len(values) {
				v = values[tok.customIdx]
			}
			if v != "" {
				b.WriteString(v)
			} else if keepEmpty {
				b.WriteString("{{")
				b.WriteString(tok.text)
				b.WriteString("}}")
			}
		}
	}
	return b.String()
}

func (ti templateInfo) resolvePreview(fallback string, values []string, now time.Time) string {
	return ti.render(fallback, values, now, true)
}

func (ti templateInfo) resolve(fallback string, values []string, now time.Time) string {
	return ti.render(fallback, values, now, false)
}

func varSyntaxTooltipLines() [][2]string {
	return [][2]string{
		{"{{date}}", "当前日期（如 2026-12-25）"},
		{"{{time}}", "当前时间（如 14:30）"},
		{"{{datetime}}", "日期时间（如 2026-12-25 14:30）"},
		{"{{变量名}}", "粘贴前填写，同名变量只填一次"},
	}
}

func varFillTooltipLines() [][2]string {
	return [][2]string{
		{"空值规则", "留空项按空字符串粘贴并高亮提醒"},
		{"Tab / ⇧Tab", "在变量输入框间前后切换"},
		{"Enter", "最后一项粘贴，Ctrl+↵ 随时粘贴"},
		{"{{date}}", "支持 date / time / datetime 自动填充"},
	}
}
