package app

import (
	"fmt"
	"testing"

	"github.com/egoist/mygo/ui"

	"quick-input/internal/store"
)

func seedBenchApp(b *testing.B, count int) *App {
	b.Helper()
	st, err := store.NewStore(":memory:")
	if err != nil {
		b.Fatalf("NewStore: %v", err)
	}
	b.Cleanup(func() { st.Close() })
	g, _ := st.SaveGroup(0, "工作")
	t1, _ := st.SaveTag(0, "模板")
	for i := 0; i < count; i++ {
		_, _ = st.SaveSnippet(store.SnippetInput{
			Title:   fmt.Sprintf("模板 %03d", i),
			Content: fmt.Sprintf("你好 {{姓名}}，今天是 {{date}}，内容 %d。", i),
			GroupID: &g.ID,
			TagIDs:  []int64{t1.ID},
		})
	}
	a := New(st, &fakePaster{}, newFakeShortcuts())
	if err := a.Reload(); err != nil {
		b.Fatalf("Reload: %v", err)
	}
	return a
}

func BenchmarkFilterUncached200(b *testing.B) {
	a := seedBenchApp(b, 200)
	f := FilterState{Scope: scopeAll, Keyword: "模板 1"}
	for b.Loop() {
		res := filterSnippets(a.snippets, f)
		if len(res) == 0 {
			b.Fatal("empty")
		}
	}
}

func BenchmarkFilterIndexed200(b *testing.B) {
	a := seedBenchApp(b, 200)
	f := FilterState{Scope: scopeAll, Keyword: "模板 1"}
	for b.Loop() {
		res := filterSnippetsIndexed(a.snippets, a.meta, f, true)
		if len(res) == 0 {
			b.Fatal("empty")
		}
	}
}

func BenchmarkFilterCached200(b *testing.B) {
	a := seedBenchApp(b, 200)
	f := FilterState{Scope: scopeAll, Keyword: "模板 1"}
	for b.Loop() {
		res := a.cachedFilter(&a.overlay.cache, f, true)
		if len(res) == 0 {
			b.Fatal("empty")
		}
	}
}

func BenchmarkOverlayFrame200(b *testing.B) {
	a := seedBenchApp(b, 200)
	a.ShowOverlay()
	tt := ui.NewTester(a.OverlayView, 580, 420)
	for b.Loop() {
		tt.Frame()
	}
}

func BenchmarkManagerFrame200(b *testing.B) {
	a := seedBenchApp(b, 200)
	a.ShowManager(false)
	tt := ui.NewTester(a.ManagerView, 1040, 660)
	for b.Loop() {
		tt.Frame()
	}
}
