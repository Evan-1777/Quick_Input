package app

import (
	"testing"

	"github.com/egoist/mygo/ui"

	"quick-input/internal/store"
)

func TestOverlayFilterAndKeyboard(t *testing.T) {
	fx := newFixture(t)
	fx.app.ShowOverlay()
	tt := ui.NewTester(fx.app.OverlayView, 560, 380)
	defer tt.Close()

	if tt.HasText("Search") {
		t.Fatal("placeholder must be Chinese, found English Search")
	}
	if !tt.HasText("Greeting") || !tt.HasText("Mixed") {
		t.Fatalf("默认分组行缺失: %v", tt.Texts())
	}
	if tt.HasText("Farewell") {
		t.Fatalf("默认分组不应显示其他分组: %v", tt.Texts())
	}

	tt.Type("gree")
	if !tt.HasText("Greeting") || tt.HasText("Farewell") || tt.HasText("Ungrouped") {
		t.Fatalf("keyword filter wrong: %v", tt.Texts())
	}

	tt.Key(0, ui.KeyEscape)
	if kw := fx.app.overlay.keyword.Peek(); kw != "" {
		t.Fatalf("Escape did not clear the keyword: %q", kw)
	}
	if !tt.HasText("Greeting") || !tt.HasText("Mixed") {
		t.Fatalf("Escape should keep the panel open: %v", tt.Texts())
	}

	// Down and Enter need every row, so widen the scope explicitly.
	fx.app.setOverlayFilter(FilterState{Scope: scopeAll})
	tt.Frame()
	tt.Key(0, ui.KeyDown)
	tt.Key(0, ui.KeyEnter)
	if len(fx.paster.texts) != 1 || fx.paster.texts[0] != "Goodbye world" {
		t.Fatalf("pasted %v, want Goodbye world", fx.paster.texts)
	}
	if fx.app.overlay.visible.Peek() {
		t.Fatal("insert must hide the panel")
	}
	checkReactiveHealth(t, tt)
}

func TestOverlayWrapUpAndTagIntersection(t *testing.T) {
	fx := newFixture(t)
	fx.app.ShowOverlay()
	tt := ui.NewTester(fx.app.OverlayView, 560, 380)
	defer tt.Close()
	tt.Key(0, ui.KeyUp)
	tt.Key(0, ui.KeyEnter)
	if len(fx.paster.texts) != 1 || fx.paster.texts[0] != "Hello world" {
		t.Fatalf("wrap up pasted %v, want Hello world", fx.paster.texts)
	}

	fx = newFixture(t)
	fx.app.ShowOverlay()
	fx.app.setOverlayFilter(FilterState{Scope: scopeAll, TagIDs: []int64{fx.tagA, fx.tagB}})
	tt2 := ui.NewTester(fx.app.OverlayView, 560, 380)
	defer tt2.Close()
	if !tt2.HasText("Farewell") || !tt2.HasText("Mixed") {
		t.Fatalf("tag intersection missing rows: %v", tt2.Texts())
	}
	if tt2.HasText("Greeting") || tt2.HasText("Ungrouped") {
		t.Fatalf("tag intersection kept non-matching rows: %v", tt2.Texts())
	}

	tt2.Key(0, ui.KeyEscape)
	if ids := fx.app.overlay.tagIDs.Peek(); len(ids) != 0 {
		t.Fatalf("Escape did not clear tag filter: %v", ids)
	}
	tt2.Key(0, ui.KeyEscape)
	if fx.app.overlay.visible.Peek() {
		t.Fatal("third Escape should hide the panel")
	}
}

func TestOverlayGroupBracketsAndUngrouped(t *testing.T) {
	fx := newFixture(t)
	fx.app.ShowOverlay()
	tt := ui.NewTester(fx.app.OverlayView, 560, 380)
	defer tt.Close()

	if tt.HasText("Ungrouped") {
		t.Fatalf("默认应隐藏未分组: %v", tt.Texts())
	}
	if tt.HasText("未分组") {
		t.Fatalf("默认不应渲染未分组筛选项: %v", tt.Texts())
	}
	assertOverlayScope(t, fx, scopeGroup, &fx.groupA)
	if !tt.HasText("Greeting") || !tt.HasText("Mixed") {
		t.Fatalf("默认分组行缺失: %v", tt.Texts())
	}
	if tt.HasText("Farewell") {
		t.Fatalf("默认不应显示其他分组: %v", tt.Texts())
	}

	// With no row to show, the group names in the filter column are the
	// only matches, so the ordering check cannot hit a row's meta text.
	fx.app.overlay.keyword.Set("zzz")
	tt.Frame()
	work, ok := tt.Find("工作")
	living, ok2 := tt.Find("生活")
	all, ok3 := tt.Find("全部")
	if !ok || !ok2 || !ok3 || work.X >= living.X || living.X >= all.X {
		t.Fatalf("分组应排在全部之前: work=%v living=%v all=%v", work, living, all)
	}
	fx.app.overlay.keyword.Set("")
	tt.Frame()

	// A full-width bracket commits like a half-width one and leaves no
	// residue in the keyword.
	tt.Type("】")
	assertOverlayScope(t, fx, scopeGroup, &fx.groupB)
	if kw := fx.app.overlay.keyword.Peek(); kw != "" {
		t.Fatalf("全角方括号残留: %q", kw)
	}
	if !tt.HasText("Farewell") || tt.HasText("Greeting") {
		t.Fatalf("】 后未切到生活分组: %v", tt.Texts())
	}

	tt.Type("]")
	assertOverlayScope(t, fx, scopeAll, nil)
	if !tt.HasText("Greeting") || !tt.HasText("Farewell") {
		t.Fatalf("] 未循环到全部: %v", tt.Texts())
	}

	tt.Type("]")
	assertOverlayScope(t, fx, scopeGroup, &fx.groupA)

	tt.Type("[")
	assertOverlayScope(t, fx, scopeAll, nil)

	// Clicking a group restores the search focus, so the next keys land in
	// the field; brackets keep the keyword and move one group.
	if err := tt.Click("全部"); err != nil {
		t.Fatalf("click 全部: %v", err)
	}
	tt.Type("hello")
	if kw := fx.app.overlay.keyword.Peek(); kw != "hello" {
		t.Fatalf("点击分组后按键未进入搜索框: %q", kw)
	}
	tt.Type("]")
	assertOverlayScope(t, fx, scopeGroup, &fx.groupA)
	if kw := fx.app.overlay.keyword.Peek(); kw != "hello" {
		t.Fatalf("切组后关键字 = %q, want hello", kw)
	}
	if tt.HasText("没有匹配的预设文本") {
		t.Fatalf("方括号不应产生空结果帧: %v", tt.Texts())
	}
	if !tt.HasText("Greeting") || !tt.HasText("Mixed") {
		t.Fatalf("切组后缺少匹配行: %v", tt.Texts())
	}

	// A tag click hands the focus to the toggle; it must come back too.
	if err := tt.Click("urgent"); err != nil {
		t.Fatalf("click urgent: %v", err)
	}
	tt.Type("x")
	if kw := fx.app.overlay.keyword.Peek(); kw != "hellox" {
		t.Fatalf("点击标签后按键未进入搜索框: %q", kw)
	}

	tt.Type("zzz")
	if !tt.HasText("没有匹配的预设文本") {
		t.Fatalf("无匹配空态缺失: %v", tt.Texts())
	}
	if err := tt.Click("清除筛选"); err != nil {
		t.Fatalf("click 清除筛选: %v", err)
	}
	if fx.app.overlay.scope.Peek() != scopeAll {
		t.Fatalf("清除筛选应回到全部: %+v", fx.app.overlayFilterPeek())
	}
	tt.Type("q")
	if kw := fx.app.overlay.keyword.Peek(); kw != "q" {
		t.Fatalf("清除筛选后按键未进入搜索框: %q", kw)
	}

	// Several brackets in one frame move only one group and leave no
	// brackets in the keyword.
	tt.Type("[[[[")
	assertOverlayScope(t, fx, scopeGroup, &fx.groupB)
	if kw := fx.app.overlay.keyword.Peek(); kw != "q" {
		t.Fatalf("多枚方括号残留: %q", kw)
	}
	tt.Type("]]")
	assertOverlayScope(t, fx, scopeAll, nil)
	if kw := fx.app.overlay.keyword.Peek(); kw != "q" {
		t.Fatalf("多枚方括号残留: %q", kw)
	}

	// Shown ungrouped joins the cycle after 全部.
	fx = newFixture(t)
	if err := fx.app.SetShowUngrouped(true); err != nil {
		t.Fatalf("开启显示未分组: %v", err)
	}
	fx.app.ShowOverlay()
	tt2 := ui.NewTester(fx.app.OverlayView, 560, 380)
	defer tt2.Close()
	assertOverlayScope(t, fx, scopeGroup, &fx.groupA)
	if !tt2.HasText("未分组") {
		t.Fatalf("开启后未分组筛选项未出现: %v", tt2.Texts())
	}
	if err := tt2.Click("全部"); err != nil {
		t.Fatalf("click 全部: %v", err)
	}
	if !tt2.HasText("Ungrouped") {
		t.Fatalf("全部作用域应显示未分组条目: %v", tt2.Texts())
	}
	tt2.Type("]")
	assertOverlayScope(t, fx, scopeUngrouped, nil)
	if !tt2.HasText("Ungrouped") || tt2.HasText("Greeting") {
		t.Fatalf("] 后应只显示未分组: %v", tt2.Texts())
	}

	// With every snippet ungrouped and the preference off, the empty state
	// says why and offers the manager once the scope is 全部.
	fx = newFixture(t)
	ids := make([]int64, 0, len(fx.app.snippets))
	for _, snippet := range fx.app.snippets {
		ids = append(ids, snippet.ID)
	}
	if err := fx.app.store.BatchMoveGroup(ids, nil); err != nil {
		t.Fatalf("全部移为未分组: %v", err)
	}
	fx.app.ShowOverlay()
	fx.app.setOverlayFilter(FilterState{Scope: scopeAll})
	tt3 := ui.NewTester(fx.app.OverlayView, 560, 380)
	defer tt3.Close()
	if !tt3.HasText("暂无分组预设文本") || !tt3.HasText("打开管理窗口") {
		t.Fatalf("未分组空态缺失: %v", tt3.Texts())
	}

	// Escape at the default scope hides the panel at once.
	fx = newFixture(t)
	fx.app.ShowOverlay()
	tt4 := ui.NewTester(fx.app.OverlayView, 560, 380)
	defer tt4.Close()
	tt4.Key(0, ui.KeyEscape)
	if fx.app.overlay.visible.Peek() {
		t.Fatal("默认作用域下无关键字 Esc 应隐藏面板")
	}
}

func TestOverlayDefaultScopeWithoutGroups(t *testing.T) {
	st, err := store.NewStore(":memory:")
	if err != nil {
		t.Fatalf("NewStore: %v", err)
	}
	defer st.Close()

	a := New(st, &fakePaster{}, newFakeShortcuts())
	if err := a.Reload(); err != nil {
		t.Fatalf("Reload: %v", err)
	}
	a.ShowOverlay()
	f := a.overlayFilterPeek()
	if f.Scope != scopeAll || f.GroupID != nil {
		t.Fatalf("无分组时默认作用域 = %+v, want all", f)
	}
}

func assertOverlayScope(t *testing.T, fx *fixture, scope string, groupID *int64) {
	t.Helper()
	filter := fx.app.overlayFilterPeek()
	if filter.Scope != scope {
		t.Fatalf("Scope = %q, want %q", filter.Scope, scope)
	}
	switch {
	case groupID == nil && filter.GroupID != nil:
		t.Fatalf("GroupID = %d, want nil", *filter.GroupID)
	case groupID != nil && (filter.GroupID == nil || *filter.GroupID != *groupID):
		t.Fatalf("GroupID = %v, want %d", filter.GroupID, *groupID)
	}
}

func TestOverlayEmptyState(t *testing.T) {
	fx := newFixture(t)
	fx.app.ShowOverlay()
	fx.app.overlay.keyword.Set("zzz")
	tt := ui.NewTester(fx.app.OverlayView, 560, 380)
	defer tt.Close()
	if !tt.HasText("没有匹配的预设文本") {
		t.Fatalf("filtered empty state missing: %v", tt.Texts())
	}
	if err := tt.Click("清除筛选"); err != nil {
		t.Fatalf("clear filter: %v", err)
	}
	if kw := fx.app.overlay.keyword.Peek(); kw != "" {
		t.Fatalf("clear filter kept keyword %q", kw)
	}
	if !tt.HasText("Greeting") {
		t.Fatalf("rows not restored: %v", tt.Texts())
	}
}

func checkReactiveHealth(t *testing.T, tt *ui.Tester) {
	t.Helper()
	if u := tt.Untracked(); len(u) > 0 {
		t.Fatalf("untracked signal reads: %v", u)
	}
	if s := tt.StaticEffects(); len(s) > 0 {
		t.Fatalf("static effects: %v", s)
	}
	if w := tt.OwnedWrites(); len(w) > 0 {
		t.Fatalf("owned writes: %v", w)
	}
}
