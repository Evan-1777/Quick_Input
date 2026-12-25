package app

import (
	"image"
	"image/png"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/egoist/mygo/ui"

	"quick-input/internal/store"
)

func encodePNG(f *os.File, img *image.RGBA) error {
	return png.Encode(f, img)
}

func seedRichApp(t *testing.T) *App {
	t.Helper()
	st, err := store.NewStore(":memory:")
	if err != nil {
		t.Fatalf("NewStore: %v", err)
	}
	t.Cleanup(func() { st.Close() })

	work, _ := st.SaveGroup(0, "工作沟通")
	dev, _ := st.SaveGroup(0, "研发评审")
	ops, _ := st.SaveGroup(0, "日常回复")
	tDaily, _ := st.SaveTag(0, "高频")
	tMail, _ := st.SaveTag(0, "邮件")
	tTmpl, _ := st.SaveTag(0, "模板")

	_, _ = st.SaveSnippet(store.SnippetInput{
		Title:   "项目周报开场",
		Content: "各位好，以下是 {{项目}} 本周（{{date}}）进展同步：\n\n负责人：{{负责人}}\n关键结论：已完成核心重构与性能调优。",
		GroupID: &work.ID,
		TagIDs:  []int64{tDaily.ID, tMail.ID, tTmpl.ID},
	})
	_, _ = st.SaveSnippet(store.SnippetInput{
		Title:   "PR 评审通过",
		Content: "LGTM，{{date}} {{time}} 已验证测试通过，可以合并。",
		GroupID: &dev.ID,
		TagIDs:  []int64{tDaily.ID},
	})
	_, _ = st.SaveSnippet(store.SnippetInput{
		Title:   "客户跟进邮件",
		Content: "{{客户}} 您好：\n关于 {{需求}} 的报价方案已于 {{datetime}} 更新，如有疑问欢迎随时沟通。",
		GroupID: &work.ID,
		TagIDs:  []int64{tMail.ID, tTmpl.ID},
	})
	_, _ = st.SaveSnippet(store.SnippetInput{
		Title:   "会议确认",
		Content: "收到，我会准时参加今天下午的同步会。",
		GroupID: &ops.ID,
		TagIDs:  []int64{tDaily.ID},
	})
	_, _ = st.SaveSnippet(store.SnippetInput{
		Title:   "待整理笔记",
		Content: "临时记录：后续整理成正式模板。",
		GroupID: nil,
		TagIDs:  nil,
	})

	a := New(st, &fakePaster{}, newFakeShortcuts())
	a.SetStartupHotkey("Alt+Space", "Alt+Space")
	if err := a.Reload(); err != nil {
		t.Fatalf("Reload: %v", err)
	}
	return a
}

func TestOverlayBuiltinAndCustomVariables(t *testing.T) {
	a := seedRichApp(t)
	paster := a.paster.(*fakePaster)
	a.ShowOverlay()
	tt := ui.NewTester(a.OverlayView, 580, 420)

	// Switch to 研发评审 and paste built-in-only snippet directly.
	if err := tt.Click("研发评审"); err != nil {
		t.Fatalf("click 研发评审: %v", err)
	}
	tt.Key(0, ui.KeyEnter)
	if a.overlay.filling != nil {
		t.Fatal("built-in-only snippet should paste directly without fill form")
	}
	if len(paster.texts) != 1 || strings.Contains(paster.texts[0], "{{") {
		t.Fatalf("expected resolved built-in paste, got %v", paster.texts)
	}
	if !strings.Contains(paster.texts[0], time.Now().Format("2006-01-02")) {
		t.Fatalf("missing current date in %q", paster.texts[0])
	}

	// Select custom-variable snippet in 工作沟通.
	a.ShowOverlay()
	tt = ui.NewTester(a.OverlayView, 580, 420)
	a.overlay.filter.Keyword = "周报"
	tt.Frame()
	tt.Key(0, ui.KeyEnter)
	if a.overlay.filling == nil {
		t.Fatal("custom-variable snippet must open inline fill form")
	}
	if !tt.HasText("实时预览") || !tt.HasText("留空") {
		t.Fatalf("fill view missing preview/empty highlight: %v", tt.Texts())
	}

	// Type first field, press Enter to advance to second field, leave second empty, press Enter to paste.
	tt.Type("Quick Input")
	if !tt.HasText("Quick Input 本周") {
		t.Fatalf("live preview did not update: %v", tt.Texts())
	}
	tt.Key(0, ui.KeyEnter)
	if a.overlay.filling.focusIdx != 1 {
		t.Fatalf("Enter should advance to field 1, got %d", a.overlay.filling.focusIdx)
	}
	tt.Key(0, ui.KeyEnter)
	if a.overlay.visible || a.overlay.filling != nil {
		t.Fatal("submit should hide overlay and clear fill state")
	}
	if len(paster.texts) != 2 {
		t.Fatalf("expected 2 pastes, got %d", len(paster.texts))
	}
	got := paster.texts[1]
	if !strings.Contains(got, "Quick Input") || !strings.Contains(got, "负责人：\n") {
		t.Fatalf("unexpected resolved text: %q", got)
	}
	if strings.Contains(got, "{{") {
		t.Fatalf("unfilled variable should resolve to blank, got: %q", got)
	}

	// Escape in fill form returns to search mode preserving keyword.
	a.ShowOverlay()
	tt = ui.NewTester(a.OverlayView, 580, 420)
	a.overlay.filter.Keyword = "客户"
	tt.Frame()
	tt.Key(0, ui.KeyEnter)
	if a.overlay.filling == nil {
		t.Fatal("expected fill form")
	}
	tt.Key(0, ui.KeyEscape)
	if a.overlay.filling != nil {
		t.Fatal("Escape should exit fill form")
	}
	if a.overlay.filter.Keyword != "客户" {
		t.Fatalf("Escape lost keyword: %q", a.overlay.filter.Keyword)
	}
}

func TestOverlayFillCtrlEnterAndInfoTooltip(t *testing.T) {
	a := seedRichApp(t)
	paster := a.paster.(*fakePaster)
	a.ShowOverlay()
	tt := ui.NewTester(a.OverlayView, 580, 420)
	a.overlay.filter.Keyword = "客户"
	tt.Frame()
	tt.Key(0, ui.KeyEnter)

	// Hover "!" info icon and advance clock past tooltip delay (600ms).
	tipRect, ok := tt.Find("!")
	if !ok {
		t.Fatalf("! info button missing: %v", tt.Texts())
	}
	tt.Move(tipRect.X+tipRect.W/2, tipRect.Y+tipRect.H/2)
	tt.Advance(700 * time.Millisecond)
	if !tt.HasText("空值规则") {
		t.Fatalf("tooltip did not appear on hover: %v", tt.Texts())
	}

	// Ctrl+Enter submits immediately from any field.
	tt.Key(ui.Ctrl, ui.KeyEnter)
	if len(paster.texts) != 1 || strings.Contains(paster.texts[0], "{{") {
		t.Fatalf("Ctrl+Enter paste failed: %v", paster.texts)
	}
}

func TestManagerInspectorCopyAndEditorTooltip(t *testing.T) {
	a := seedRichApp(t)
	a.ShowManager(false)
	tt := ui.NewTester(a.ManagerView, 1040, 660)
	tt.SetSize(1040, 660)

	// Select PR 评审通过 (built-in vars) and verify live preview + copy.
	if err := tt.Click("PR 评审通过"); err != nil {
		t.Fatalf("click PR 评审通过: %v", err)
	}
	if !tt.HasText("实时预览") {
		t.Fatalf("detail pane missing live preview: %v", tt.Texts())
	}
	if err := tt.Click("复制"); err != nil {
		t.Fatalf("click 复制: %v", err)
	}
	if strings.Contains(tt.Clipboard(), "{{") || !strings.Contains(tt.Clipboard(), time.Now().Format("2006-01-02")) {
		t.Fatalf("copied text not resolved: %q", tt.Clipboard())
	}
	if !tt.HasText("已复制") {
		t.Fatalf("copy feedback missing: %v", tt.Texts())
	}

	// Copying a snippet with custom variables preserves placeholders instead of wiping them.
	if err := tt.Click("项目周报开场"); err != nil {
		t.Fatalf("click 项目周报开场: %v", err)
	}
	if err := tt.Click("复制"); err != nil {
		t.Fatalf("click 复制 for custom var snippet: %v", err)
	}
	got := tt.Clipboard()
	if !strings.Contains(got, time.Now().Format("2006-01-02")) || !strings.Contains(got, "{{项目}}") {
		t.Fatalf("copied custom var snippet should resolve builtins and keep placeholders, got %q", got)
	}

	// Open editor and hover "!" tooltip to confirm syntax reference renders.
	if err := tt.Click("编辑"); err != nil {
		t.Fatalf("click 编辑: %v", err)
	}
	bang, ok := tt.Find("!")
	if !ok {
		t.Fatalf("editor ! tooltip missing: %v", tt.Texts())
	}
	tt.Move(bang.X+bang.W/2, bang.Y+bang.H/2)
	tt.Advance(700 * time.Millisecond)
	if !tt.HasText("{{datetime}}") || !tt.HasText("{{变量名}}") {
		t.Fatalf("syntax tooltip missing entries: %v", tt.Texts())
	}
}

func TestOverlayCrossGroupJumpAndManagerShortcuts(t *testing.T) {
	a := seedRichApp(t)
	a.ShowOverlay()
	tt := ui.NewTester(a.OverlayView, 580, 420)
	// Default group is 工作沟通, searching LGTM (in 研发评审) offers jump to all.
	a.overlay.filter.Keyword = "LGTM"
	tt.Frame()
	if !tt.HasText("当前分组无匹配结果") || !tt.HasText("在全部中查看") {
		t.Fatalf("missing cross-group empty jump: %v", tt.Texts())
	}
	if err := tt.Click("在全部中查看"); err != nil {
		t.Fatalf("click 在全部中查看: %v", err)
	}
	if a.overlay.filter.Scope != scopeAll || !tt.HasText("PR 评审通过") {
		t.Fatalf("jump to all failed: scope=%s texts=%v", a.overlay.filter.Scope, tt.Texts())
	}

	// Manager shortcuts: Ctrl+N opens editor, dirty indicator shows when typing, Ctrl+S saves.
	a.ShowManager(false)
	mt := ui.NewTester(a.ManagerView, 1040, 660)
	mt.SetSize(1040, 660)
	mt.Key(ui.Ctrl, ui.KeyN)
	if a.editor == nil || !mt.HasText("新建预设文本") {
		t.Fatalf("Ctrl+N did not open editor")
	}
	mt.Type("快捷键新建")
	if !mt.HasText("未保存") {
		t.Fatalf("dirty badge missing: %v", mt.Texts())
	}
	if err := mt.Click("内容"); err != nil {
		t.Fatalf("focus 内容: %v", err)
	}
	mt.Type("正文内容 {{date}}")
	mt.Key(ui.Ctrl, ui.KeyS)
	if a.editor != nil {
		t.Fatalf("Ctrl+S did not save and close editor")
	}
	if !mt.HasText("快捷键新建") {
		t.Fatalf("saved snippet missing from list: %v", mt.Texts())
	}
}

func TestOverlayFillShiftTabBackAndEditorDirty(t *testing.T) {
	a := seedRichApp(t)
	_, err := a.store.SaveSnippet(store.SnippetInput{
		Title:   "三变量模板",
		Content: "{{a}} / {{b}} / {{c}}",
	})
	if err != nil {
		t.Fatalf("SaveSnippet: %v", err)
	}
	if err := a.SetShowUngrouped(true); err != nil {
		t.Fatalf("SetShowUngrouped: %v", err)
	}
	a.ShowOverlay()
	tt := ui.NewTester(a.OverlayView, 580, 420)
	a.overlay.filter = FilterState{Scope: scopeAll, Keyword: "三变量"}
	tt.Frame()
	tt.Key(0, ui.KeyEnter)
	if a.overlay.filling == nil || len(a.overlay.filling.tmpl.custom) != 3 {
		t.Fatalf("expected 3 custom vars, got %+v", a.overlay.filling)
	}
	// Shift+Tab from field 0 wraps to last field (2), Tab wraps back to 0.
	tt.Key(ui.Shift, ui.KeyTab)
	if a.overlay.filling.focusIdx != 2 {
		t.Fatalf("Shift+Tab from 0 got focusIdx=%d, want 2", a.overlay.filling.focusIdx)
	}
	tt.Key(0, ui.KeyTab)
	if a.overlay.filling.focusIdx != 0 {
		t.Fatalf("Tab from 2 got focusIdx=%d, want 0", a.overlay.filling.focusIdx)
	}
	if err := tt.Click("返回列表"); err != nil {
		t.Fatalf("click 返回列表: %v", err)
	}
	if a.overlay.filling != nil {
		t.Fatal("返回列表 did not exit fill mode")
	}

	// Verify editorDirty tracks content, group, tag changes and resets when reverted.
	sn := a.snippets[0]
	a.openEditor(&sn)
	if a.editorDirty(a.editor) {
		t.Fatal("fresh edit draft should be clean")
	}
	a.editor.title = sn.Title + "x"
	if !a.editorDirty(a.editor) {
		t.Fatal("modified title should be dirty")
	}
	a.editor.title = sn.Title
	if a.editorDirty(a.editor) {
		t.Fatal("reverted title should be clean")
	}
	a.editor.tagIDs = append(a.editor.tagIDs, 9999)
	if !a.editorDirty(a.editor) {
		t.Fatal("changed tags should be dirty")
	}
}

func TestDirtyDiscardProtectionAndExistingTagBind(t *testing.T) {
	a := seedRichApp(t)
	a.ShowManager(false)
	sn := a.snippets[0]
	a.openEditor(&sn)
	a.editor.title = sn.Title + " 未保存"

	tt := ui.NewTester(a.ManagerView, 1040, 660)
	// Clicking another snippet while editor is dirty prompts discard and keeps highlight consistent.
	other := a.snippets[1]
	if err := tt.Click(other.Title); err != nil {
		t.Fatalf("click %s: %v", other.Title, err)
	}
	if a.lib.confirm == nil || a.lib.confirm.title != "放弃未保存改动" {
		t.Fatalf("expected discard confirm when switching row, got %+v", a.lib.confirm)
	}
	if !a.lib.chosen.Has(sn.ID) || a.lib.chosen.Has(other.ID) {
		t.Fatalf("highlight should remain on dirty snippet %d until confirmed", sn.ID)
	}
	tt.Move(600, 300)
	if err := tt.Click("取消"); err != nil {
		t.Fatalf("click dialog 取消: %v", err)
	}
	if a.editor == nil || a.editor.id != sn.ID {
		t.Fatal("dirty editor should remain open after canceling switch")
	}

	if err := tt.Click("取消"); err != nil {
		t.Fatalf("click 取消: %v", err)
	}
	if a.lib.confirm == nil || a.lib.confirm.title != "放弃未保存改动" {
		t.Fatalf("expected discard confirm dialog, got %+v", a.lib.confirm)
	}
	if err := tt.Click("放弃"); err != nil {
		t.Fatalf("click 放弃: %v", err)
	}
	if a.editor != nil {
		t.Fatal("editor should close after confirming discard")
	}

	// Binding an already-existing tag name (case-insensitive) should bind cleanly without error.
	a.openEditor(&sn)
	existing := a.tags[0]
	a.editor.tagIDs = nil
	a.editor.newTag = existing.Name
	a.addTagToDraft()
	if a.editor.err != "" {
		t.Fatalf("unexpected error binding existing tag: %s", a.editor.err)
	}
	if len(a.editor.tagIDs) != 1 || a.editor.tagIDs[0] != existing.ID {
		t.Fatalf("expected tag %d bound, got %v", existing.ID, a.editor.tagIDs)
	}

	// Active tag filter strip appears in middle pane and can clear the tag.
	a.editor = nil
	a.lib.filter.TagIDs = []int64{existing.ID}
	tt.Frame()
	if err := tt.Click("移除标签 " + existing.Name); err != nil {
		t.Fatalf("click active tag chip: %v", err)
	}
	if len(a.lib.filter.TagIDs) != 0 {
		t.Fatalf("expected tag filter cleared, got %v", a.lib.filter.TagIDs)
	}

	// Sidebar collapses and restores via toolbar button and Ctrl+B.
	if err := tt.Click("收起侧栏"); err != nil {
		t.Fatalf("click 收起侧栏: %v", err)
	}
	if !a.lib.sidebarHidden {
		t.Fatal("sidebar should be hidden after clicking 收起侧栏")
	}
	tt.Key(ui.Ctrl, ui.KeyB)
	if a.lib.sidebarHidden {
		t.Fatal("sidebar should be visible after Ctrl+B")
	}
}

func TestRenderSnapshots(t *testing.T) {
	outDir := os.Getenv("SNAPSHOT_DIR")
	if outDir == "" {
		t.Skip("set SNAPSHOT_DIR to render PNG visual snapshots")
	}
	if err := os.MkdirAll(outDir, 0o755); err != nil {
		t.Fatalf("mkdir %s: %v", outDir, err)
	}

	save := func(name string, tt *ui.Tester) {
		t.Helper()
		f, err := os.Create(filepath.Join(outDir, name))
		if err != nil {
			t.Fatalf("create %s: %v", name, err)
		}
		defer f.Close()
		if err := encodePNG(f, tt.Image()); err != nil {
			t.Fatalf("encode %s: %v", name, err)
		}
	}

	for _, mode := range []struct {
		name string
		dark bool
	}{
		{"light", false},
		{"dark", true},
	} {
		// Overlay search mode
		a := seedRichApp(t)
		a.ShowOverlay()
		a.overlay.filter.Scope = scopeAll
		tt := ui.NewTester(a.OverlayView, 580, 420)
		tt.SetScale(2)
		tt.SetDark(mode.dark)
		save("overlay-search-"+mode.name+".png", tt)

		// Pick the rich snippet with custom + built-in variables ("项目周报开场").
		richIdx := 0
		for i, sn := range a.snippets {
			if sn.Title == "项目周报开场" {
				richIdx = i
				break
			}
		}

		// Overlay fill mode (one filled, one empty warning highlight)
		a.ShowOverlayFill(a.snippets[richIdx].ID)
		a.overlay.filling.values[0] = "Quick Input"
		tt = ui.NewTester(a.OverlayView, 580, 420)
		tt.SetScale(2)
		tt.SetDark(mode.dark)
		save("overlay-fill-"+mode.name+".png", tt)

		// Manager 3-pane detail mode
		a = seedRichApp(t)
		richIdx = 0
		for i, sn := range a.snippets {
			if sn.Title == "项目周报开场" {
				richIdx = i
				break
			}
		}
		a.ShowManager(false)
		a.lib.selectedID = a.snippets[richIdx].ID
		tt = ui.NewTester(a.ManagerView, 1040, 660)
		tt.SetScale(2)
		tt.SetDark(mode.dark)
		save("manager-detail-"+mode.name+".png", tt)

		// Manager editor with "!" tooltip hovered
		a.openEditor(&a.snippets[richIdx])
		tt = ui.NewTester(a.ManagerView, 1040, 660)
		tt.SetScale(2)
		tt.SetDark(mode.dark)
		if bang, ok := tt.Find("!"); ok {
			tt.Move(bang.X+bang.W/2, bang.Y+bang.H/2)
			tt.Advance(700 * time.Millisecond)
		}
		save("manager-editor-"+mode.name+".png", tt)

		// Manager settings view
		a.ShowSettings()
		tt = ui.NewTester(a.ManagerView, 1040, 660)
		tt.SetScale(2)
		tt.SetDark(mode.dark)
		save("manager-settings-"+mode.name+".png", tt)
	}

	// Extra edge-case snapshots (light): batch panel, min viewport 820x500, cross-group empty jump
	a := seedRichApp(t)
	a.ShowManager(false)
	a.lib.chosen.Add(a.snippets[0].ID)
	a.lib.chosen.Add(a.snippets[1].ID)
	tt := ui.NewTester(a.ManagerView, 1040, 660)
	tt.SetScale(2)
	save("manager-batch-light.png", tt)

	a = seedRichApp(t)
	a.ShowManager(false)
	tt = ui.NewTester(a.ManagerView, 820, 500)
	tt.SetScale(2)
	save("manager-minsize-light.png", tt)

	a = seedRichApp(t)
	a.ShowOverlay()
	a.overlay.filter.Keyword = "LGTM"
	tt = ui.NewTester(a.OverlayView, 580, 420)
	tt.SetScale(2)
	save("overlay-crossgroup-light.png", tt)

	a = seedRichApp(t)
	a.ShowManager(false)
	a.lib.sidebarHidden = true
	tt = ui.NewTester(a.ManagerView, 1040, 660)
	tt.SetScale(2)
	save("manager-collapsed-light.png", tt)

	a = seedRichApp(t)
	a.ShowManager(false)
	a.openEditor(&a.snippets[len(a.snippets)-1])
	tt = ui.NewTester(a.ManagerView, 820, 500)
	tt.SetScale(2)
	save("manager-editor-minsize-light.png", tt)
}
