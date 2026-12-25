package app

import (
	"reflect"
	"testing"
	"time"
)

func resolveTemplate(text string, values map[string]string, now time.Time) string {
	ti := parseTemplate(text)
	if !ti.hasCustom() || len(values) == 0 {
		return ti.render(text, nil, now, false)
	}
	slice := make([]string, len(ti.custom))
	for i, name := range ti.custom {
		slice[i] = values[name]
	}
	return ti.render(text, slice, now, false)
}

func TestParseTemplate(t *testing.T) {
	cases := []struct {
		name     string
		in       string
		builtins []string
		custom   []string
		hasAny   bool
	}{
		{"plain text", "Hello world", nil, nil, false},
		{"empty braces", "a {{}} b {{   }} c", nil, nil, false},
		{"unclosed brace", "hello {{name", nil, nil, false},
		{"builtins only", "{{date}} {{TIME}} {{DateTime}} {{date}}", []string{"date", "time", "datetime"}, nil, true},
		{"custom dedup order", "Hi {{姓名}}, project {{项目}} by {{姓名}} on {{date}}", []string{"date"}, []string{"姓名", "项目"}, true},
		{"spaced custom", "{{  收件人  }} / {{主题}}", nil, []string{"收件人", "主题"}, true},
		{"nested literal prefix", "a {{ {{x}} b", nil, []string{"x"}, true},
		{"multiline ignored", "a {{\nname}} b", nil, nil, false},
		{"adjacent chinese punctuation", "「{{主题}}」，请于{{date}}前回复！", []string{"date"}, []string{"主题"}, true},
		{"five repeated custom vars", "{{a}}-{{a}}-{{a}}-{{a}}-{{a}}", nil, []string{"a"}, true},
		{"mixed case builtins", "{{Date}} {{Time}} {{DATETIME}}", []string{"date", "time", "datetime"}, nil, true},
		{"triple braces outer literal", "{{{name}}}", nil, []string{"name"}, true},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			got := parseTemplate(tc.in)
			if got.hasAny != tc.hasAny {
				t.Fatalf("hasAny = %v, want %v", got.hasAny, tc.hasAny)
			}
			if !reflect.DeepEqual(got.builtins, tc.builtins) {
				t.Fatalf("builtins = %v, want %v", got.builtins, tc.builtins)
			}
			if !reflect.DeepEqual(got.custom, tc.custom) {
				t.Fatalf("custom = %v, want %v", got.custom, tc.custom)
			}
		})
	}
}

func TestResolveTemplate(t *testing.T) {
	now := time.Date(2026, 12, 25, 13, 48, 59, 0, time.Local)
	in := "[{{datetime}}] {{收件人}} 你好，{{项目}} 将于 {{date}} {{time}} 交付。抄送 {{抄送}}。"

	got := resolveTemplate(in, map[string]string{"收件人": "林工", "项目": "v0.3.0"}, now)
	want := "[2026-12-25 13:48] 林工 你好，v0.3.0 将于 2026-12-25 13:48 交付。抄送 。"
	if got != want {
		t.Fatalf("resolve =\n%q\nwant:\n%q", got, want)
	}

	ti := parseTemplate(in)
	preview := ti.resolvePreview(in, []string{"林工"}, now)
	wantPreview := "[2026-12-25 13:48] 林工 你好，{{项目}} 将于 2026-12-25 13:48 交付。抄送 {{抄送}}。"
	if preview != wantPreview {
		t.Fatalf("preview =\n%q\nwant:\n%q", preview, wantPreview)
	}

	if plain := resolveTemplate("无变量文本", nil, now); plain != "无变量文本" {
		t.Fatalf("plain = %q", plain)
	}
	if triple := resolveTemplate("{{{name}}}", map[string]string{"name": "hi"}, now); triple != "{hi}" {
		t.Fatalf("triple = %q, want {hi}", triple)
	}
}

func BenchmarkParseTemplate(b *testing.B) {
	text := "[{{datetime}}] Hi {{收件人}}, please review {{项目}} before {{date}} {{time}}. Thanks, {{签名}}."
	for b.Loop() {
		_ = parseTemplate(text)
	}
}

func BenchmarkResolveTemplate(b *testing.B) {
	text := "[{{datetime}}] Hi {{收件人}}, please review {{项目}} before {{date}} {{time}}. Thanks, {{签名}}."
	info := parseTemplate(text)
	vals := []string{"Alex", "Quick Input", "Evan"}
	now := time.Now()
	for b.Loop() {
		_ = info.resolve(text, vals, now)
	}
}
