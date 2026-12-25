package app

import (
	"errors"
	"fmt"
	"slices"
	"sort"
	"time"

	"github.com/egoist/mygo"
	"github.com/egoist/mygo/ui"

	"quick-input/internal/platform"
	"quick-input/internal/store"
)

// Shortcuts is the global shortcut registry the app drives.
type Shortcuts interface {
	Register(spec string, fn func()) error
	Unregister(spec string)
}

type mygoShortcuts struct{}

func (mygoShortcuts) Register(spec string, fn func()) error {
	return mygo.GlobalShortcut.Register(spec, fn)
}
func (mygoShortcuts) Unregister(spec string) { mygo.GlobalShortcut.Unregister(spec) }

// NewShortcuts returns the real MyGo shortcut registry.
func NewShortcuts() Shortcuts { return mygoShortcuts{} }

type page int

const (
	pageList page = iota
	pageSettings
)

// fillState holds the active inline variable fill-in session inside the overlay.
type fillState struct {
	snippet      store.Snippet
	tmpl         templateInfo
	values       []string
	handles      []ui.Handle
	focusIdx     int
	focusPending bool
}

// overlayState is the quick panel's model. Handles and list state live here,
// never elements.
type overlayState struct {
	filter  FilterState
	cache   filterCache
	chosen  int
	visible bool
	list    ui.ListState
	search  ui.Handle
	filling *fillState
}

// libraryState is the manager's 3-pane workbench model.
type libraryState struct {
	filter    FilterState
	cache     filterCache
	chosen    ui.Selection[int64]
	list      ui.ListState
	groupList ui.ListState
	page      page

	splitNav      float32
	splitList     float32
	sidebarHidden bool

	selectedID   int64
	copiedID     int64
	copiedUntil  time.Time
	searchHandle ui.Handle

	err string

	addingKind    string // "group" or "tag"
	addingValue   string
	renamingKind  string
	renamingID    int64
	renamingValue string

	confirm *confirmState
}

type confirmState struct {
	title   string
	message string
	action  string
	run     func()
}

// editorState is the right-pane editor draft with cached template parsing.
type editorState struct {
	id          int64
	title       string
	content     string
	groupID     *int64
	tagIDs      []int64
	newTag      string
	err         string
	lastContent string
	cachedTmpl  templateInfo
}

func (e *editorState) template() templateInfo {
	if e.content != e.lastContent {
		e.lastContent = e.content
		e.cachedTmpl = parseTemplate(e.content)
	}
	return e.cachedTmpl
}

// App owns the store, the platform paster and both window views.
type App struct {
	store     *store.Store
	paster    platform.Paster
	shortcuts Shortcuts

	panel   *mygo.Window
	manager *mygo.Window

	dataRev        uint64
	groups         []store.Group
	tags           []store.Tag
	snippets       []store.Snippet
	meta           []snippetMeta
	metaByID       map[int64]int
	ungroupedCount int
	groupCounts    map[int64]int
	tagCounts      map[int64]int

	showUngrouped bool
	hotkey        string // registered with the OS
	saved         string // persisted preference

	overlay overlayState
	lib     libraryState
	editor  *editorState
}

// New builds the app model. Windows are injected later by Attach.
func New(st *store.Store, paster platform.Paster, shortcuts Shortcuts) *App {
	if shortcuts == nil {
		shortcuts = NewShortcuts()
	}
	a := &App{store: st, paster: paster, shortcuts: shortcuts}
	a.lib.filter.Scope = scopeAll
	a.lib.splitNav = 196
	a.lib.splitList = 286
	a.overlay.filter.Scope = scopeAll
	if value, err := st.GetSetting(store.SettingOverlayShowUngrouped); err == nil && value == "1" {
		a.showUngrouped = true
	}
	return a
}

// SetShowUngrouped persists the panel's ungrouped preference and updates state.
func (a *App) SetShowUngrouped(show bool) error {
	value := "0"
	if show {
		value = "1"
	}
	if err := a.store.SetSetting(store.SettingOverlayShowUngrouped, value); err != nil {
		return fmt.Errorf("保存设置失败: %w", err)
	}
	a.showUngrouped = show
	if !show && a.overlay.filter.Scope == scopeUngrouped {
		a.overlay.filter = a.defaultOverlayScope()
	}
	a.overlay.cache.valid = false
	return nil
}

// SetStartupHotkey records the registered combination and the saved one.
func (a *App) SetStartupHotkey(registered, saved string) { a.hotkey, a.saved = registered, saved }

// RegisterHotkey registers spec for toggling the overlay.
func (a *App) RegisterHotkey(spec string) error {
	return a.shortcuts.Register(spec, a.ToggleOverlay)
}

// Attach injects the windows. Both may be nil in tests.
func (a *App) Attach(panel, manager *mygo.Window) { a.panel, a.manager = panel, manager }

// Reload replaces snapshots from SQLite, rebuilds metadata/counts, and prunes
// stale filters and selections.
func (a *App) Reload() error {
	groups, err := a.store.ListGroups()
	if err != nil {
		return err
	}
	tags, err := a.store.ListTags()
	if err != nil {
		return err
	}
	snippets, err := a.store.ListSnippets(store.SnippetFilter{GroupScope: scopeAll})
	if err != nil {
		return err
	}
	a.groups, a.tags, a.snippets = groups, tags, snippets
	a.rebuildIndex()
	a.dataRev++
	pruneFilter(&a.overlay.filter, groups, tags)
	pruneFilter(&a.lib.filter, groups, tags)
	a.pruneSelection()
	a.syncSelected()
	return nil
}

func (a *App) rebuildIndex() {
	if cap(a.meta) < len(a.snippets) {
		a.meta = make([]snippetMeta, len(a.snippets))
	} else {
		a.meta = a.meta[:len(a.snippets)]
	}
	if a.metaByID == nil {
		a.metaByID = make(map[int64]int, len(a.snippets))
	} else {
		clear(a.metaByID)
	}
	if a.groupCounts == nil {
		a.groupCounts = make(map[int64]int, len(a.groups))
	} else {
		clear(a.groupCounts)
	}
	if a.tagCounts == nil {
		a.tagCounts = make(map[int64]int, len(a.tags))
	} else {
		clear(a.tagCounts)
	}
	ungrouped := 0
	for i, sn := range a.snippets {
		a.meta[i] = buildSnippetMeta(sn)
		a.metaByID[sn.ID] = i
		if sn.GroupID == nil {
			ungrouped++
		} else {
			a.groupCounts[*sn.GroupID]++
		}
		for _, tag := range sn.Tags {
			a.tagCounts[tag.ID]++
		}
	}
	a.ungroupedCount = ungrouped
}

func (a *App) metaFor(sn store.Snippet) snippetMeta {
	if i, ok := a.metaByID[sn.ID]; ok && i < len(a.meta) {
		return a.meta[i]
	}
	return buildSnippetMeta(sn)
}

func (a *App) snippetByID(id int64) (store.Snippet, bool) {
	if i, ok := a.metaByID[id]; ok && i < len(a.snippets) {
		return a.snippets[i], true
	}
	return store.Snippet{}, false
}

func (a *App) groupByID(id int64) (store.Group, bool) {
	if i := slices.IndexFunc(a.groups, func(g store.Group) bool { return g.ID == id }); i >= 0 {
		return a.groups[i], true
	}
	return store.Group{}, false
}

func (a *App) tagByID(id int64) (store.Tag, bool) {
	if i := slices.IndexFunc(a.tags, func(t store.Tag) bool { return t.ID == id }); i >= 0 {
		return a.tags[i], true
	}
	return store.Tag{}, false
}

func (a *App) syncSelected() {
	if a.lib.selectedID != 0 {
		if _, ok := a.snippetByID(a.lib.selectedID); ok {
			return
		}
	}
	if len(a.snippets) > 0 {
		a.lib.selectedID = a.snippets[0].ID
	} else {
		a.lib.selectedID = 0
	}
}

func (a *App) reload() { a.report(a.Reload()) }

func (a *App) report(err error) {
	if err != nil {
		a.lib.err = err.Error()
	}
}

func (a *App) pruneSelection() {
	if a.lib.chosen.Len() == 0 {
		return
	}
	var stale []int64
	for id := range a.lib.chosen.All() {
		if _, ok := a.metaByID[id]; !ok {
			stale = append(stale, id)
		}
	}
	for _, id := range stale {
		a.lib.chosen.Remove(id)
	}
}

func (a *App) cachedFilter(cache *filterCache, f FilterState, allowUngrouped bool) []store.Snippet {
	if cache.matches(a.dataRev, f, allowUngrouped) {
		return cache.items
	}
	items := filterSnippetsIndexed(a.snippets, a.meta, f, allowUngrouped)
	cache.store(a.dataRev, f, allowUngrouped, items)
	return items
}

func (a *App) firstChosenID() int64 {
	for id := range a.lib.chosen.All() {
		return id
	}
	return 0
}

func (a *App) chosenIDs() []int64 {
	ids := make([]int64, 0, a.lib.chosen.Len())
	for id := range a.lib.chosen.All() {
		ids = append(ids, id)
	}
	if len(ids) > 1 {
		sort.Slice(ids, func(i, j int) bool { return ids[i] < ids[j] })
	}
	return ids
}

// reorderTarget turns dragged rows into ids to move and the anchor they go before.
func reorderTarget(ids []int64, rows []int, to int) (moving []int64, before *int64, ok bool) {
	if len(rows) == 0 {
		return nil, nil, false
	}
	moving = make([]int64, 0, len(rows))
	for _, row := range rows {
		if row < 0 || row >= len(ids) {
			return nil, nil, false
		}
		moving = append(moving, ids[row])
	}
	for i := max(to, 0); i < len(ids); i++ {
		if !slices.Contains(moving, ids[i]) {
			id := ids[i]
			before = &id
			break
		}
	}
	return moving, before, true
}

func (a *App) reorderSnippets(items []store.Snippet, rows []int, to int) {
	ids := make([]int64, len(items))
	for i := range items {
		ids[i] = items[i].ID
	}
	if moving, before, ok := reorderTarget(ids, rows, to); ok {
		a.report(a.store.ReorderSnippets(moving, before))
		a.reload()
	}
}

func (a *App) reorderGroups(rows []int, to int) {
	ids := make([]int64, len(a.groups))
	for i := range a.groups {
		ids[i] = a.groups[i].ID
	}
	if moving, before, ok := reorderTarget(ids, rows, to); ok {
		a.report(a.store.ReorderGroups(moving, before))
		a.reload()
	}
}

// ShowOverlay snapshots the target, reloads, resets the panel and places it
// on the display under the pointer: horizontally centered, a third down.
func (a *App) ShowOverlay() {
	a.paster.CaptureTarget()
	a.reload()
	a.resetOverlay()
	a.overlay.visible = true
	a.presentOverlay()
}

// ShowOverlayFill opens the overlay directly in variable fill-in mode for id.
func (a *App) ShowOverlayFill(id int64) {
	a.paster.CaptureTarget()
	a.reload()
	a.resetOverlay()
	sn, ok := a.snippetByID(id)
	if !ok {
		return
	}
	ti := a.metaFor(sn).tmpl
	if !ti.hasCustom() {
		a.chooseSnippet(id)
		return
	}
	a.overlay.visible = true
	a.openFill(sn, ti)
	a.presentOverlay()
}

func (a *App) presentOverlay() {
	if a.panel == nil {
		return
	}
	display := mygo.Screen.DisplayNearestPoint(mygo.Screen.CursorScreenPoint())
	width, height := a.panel.Size()
	work := display.WorkArea
	a.panel.SetPosition(work.X+(work.Width-width)/2, work.Y+(work.Height-height)/3)
	a.panel.Show()
	a.panel.Focus()
	if a.overlay.filling == nil {
		a.overlay.search.Focus()
	}
}

// HideOverlay hides the quick panel and clears any pending variable form.
func (a *App) HideOverlay() {
	a.overlay.visible = false
	a.overlay.filling = nil
	if a.panel != nil {
		a.panel.Hide()
	}
}

// ToggleOverlay shows or hides the quick panel.
func (a *App) ToggleOverlay() {
	if a.panel != nil && a.panel.IsVisible() {
		a.HideOverlay()
		return
	}
	a.ShowOverlay()
}

// ShowManager opens the manager workbench, optionally straight into creation.
func (a *App) ShowManager(create bool) {
	a.reload()
	a.lib.page = pageList
	if create {
		a.openEditor(nil)
	} else {
		a.editor = nil
	}
	if a.manager != nil {
		a.manager.Show()
		a.manager.Focus()
	}
}

// ShowSettings switches the manager to the settings view.
func (a *App) ShowSettings() {
	a.requestDiscardEditor(func() {
		a.lib.page = pageSettings
		a.lib.err = ""
		a.editor = nil
		if a.manager != nil {
			a.manager.Show()
			a.manager.Focus()
		}
	})
}

func (a *App) defaultOverlayScope() FilterState {
	return groupSteps(a.groups, a.showUngrouped)[0]
}

func (a *App) resetOverlayCursor() {
	a.overlay.chosen = 0
	a.overlay.list.ScrollTo(0, ui.Start)
}

func (a *App) resetOverlay() {
	a.overlay.filter = a.defaultOverlayScope()
	a.overlay.filling = nil
	a.resetOverlayCursor()
}

func (a *App) openFill(sn store.Snippet, ti templateInfo) {
	a.overlay.filling = &fillState{
		snippet:      sn,
		tmpl:         ti,
		values:       make([]string, len(ti.custom)),
		handles:      make([]ui.Handle, len(ti.custom)),
		focusIdx:     0,
		focusPending: true,
	}
}

// chooseSnippet reads from the in-memory index first to avoid a redundant DB
// round-trip on paste, opening inline fill-in mode when custom variables exist.
func (a *App) chooseSnippet(id int64) {
	sn, ok := a.snippetByID(id)
	var ti templateInfo
	if ok {
		ti = a.metaFor(sn).tmpl
	} else {
		var err error
		sn, err = a.store.GetSnippetByID(id)
		if err != nil {
			a.overlay.visible = false
			return
		}
		ti = parseTemplate(sn.Content)
	}
	if ti.hasCustom() {
		a.openFill(sn, ti)
		return
	}
	a.pasteAndHide(ti.resolve(sn.Content, nil, time.Now()))
}

func (a *App) submitFill() {
	if fs := a.overlay.filling; fs != nil {
		a.pasteAndHide(fs.tmpl.resolve(fs.snippet.Content, fs.values, time.Now()))
	}
}

func (a *App) pasteAndHide(text string) {
	a.HideOverlay()
	paste := func() {
		if err := a.paster.Paste(text); err != nil {
			mygo.RunOnMain(func() {
				a.lib.err = err.Error()
				if a.manager != nil {
					a.manager.Invalidate()
				}
			})
		}
	}
	if a.panel == nil {
		paste()
		return
	}
	go paste()
}

// SetHotkey registers the new combination first, then persists it. A save
// failure rolls the registration back, leaving the old combination active.
func (a *App) SetHotkey(spec string) error {
	if spec == a.hotkey {
		if spec == a.saved {
			return nil
		}
		if err := a.store.SetSetting(store.SettingHotkey, spec); err != nil {
			return fmt.Errorf("保存设置失败: %w", err)
		}
		a.saved = spec
		return nil
	}
	if err := a.shortcuts.Register(spec, a.ToggleOverlay); err != nil {
		return fmt.Errorf("快捷键 %s 注册失败，可能已被其他程序占用", spec)
	}
	if err := a.store.SetSetting(store.SettingHotkey, spec); err != nil {
		a.shortcuts.Unregister(spec)
		var rollback error
		if a.hotkey != "" {
			rollback = a.shortcuts.Register(a.hotkey, a.ToggleOverlay)
		}
		if rollback != nil {
			return fmt.Errorf("保存设置失败且无法恢复原快捷键: %w", errors.Join(err, rollback))
		}
		return fmt.Errorf("保存设置失败，已恢复原快捷键: %w", err)
	}
	old := a.hotkey
	a.hotkey, a.saved = spec, spec
	if old != "" && old != spec {
		a.shortcuts.Unregister(old)
	}
	return nil
}

func (a *App) saveSnippet(in store.SnippetInput) (store.Snippet, error) {
	sn, err := a.store.SaveSnippet(in)
	if err != nil {
		return store.Snippet{}, err
	}
	a.lib.selectedID = sn.ID
	a.reload()
	return sn, nil
}

func (a *App) deleteSnippets(ids []int64) error {
	if err := a.store.DeleteSnippets(ids); err != nil {
		return err
	}
	for _, id := range ids {
		a.lib.chosen.Remove(id)
		if a.lib.selectedID == id {
			a.lib.selectedID = 0
		}
		if a.editor != nil && a.editor.id == id {
			a.editor = nil
		}
	}
	a.reload()
	return nil
}

func (a *App) saveGroup(id int64, name string) error {
	_, err := a.store.SaveGroup(id, name)
	if err == nil {
		a.reload()
	}
	return err
}

func (a *App) deleteGroup(id int64) error {
	if err := a.store.DeleteGroup(id); err != nil {
		return err
	}
	if a.lib.filter.Scope == scopeGroup && a.lib.filter.GroupID != nil && *a.lib.filter.GroupID == id {
		a.lib.filter = FilterState{Scope: scopeAll}
	}
	a.reload()
	return nil
}

func (a *App) saveTag(id int64, name string) error {
	_, err := a.store.SaveTag(id, name)
	if err == nil {
		a.reload()
	}
	return err
}

func (a *App) deleteTag(id int64) error {
	if err := a.store.DeleteTag(id); err != nil {
		return err
	}
	a.lib.filter.TagIDs = slices.DeleteFunc(a.lib.filter.TagIDs, func(x int64) bool { return x == id })
	a.overlay.filter.TagIDs = slices.DeleteFunc(a.overlay.filter.TagIDs, func(x int64) bool { return x == id })
	a.reload()
	return nil
}

func (a *App) moveSnippets(ids []int64, groupID *int64) error {
	err := a.store.BatchMoveGroup(ids, groupID)
	if err == nil {
		a.reload()
	}
	return err
}

func (a *App) updateTags(ids, add, remove []int64) error {
	err := a.store.BatchUpdateTags(ids, add, remove)
	if err == nil {
		a.reload()
	}
	return err
}

func (a *App) openEditor(snippet *store.Snippet) {
	draft := &editorState{}
	if snippet != nil {
		draft.id = snippet.ID
		draft.title = snippet.Title
		draft.content = snippet.Content
		draft.groupID = snippet.GroupID
		for _, tag := range snippet.Tags {
			draft.tagIDs = append(draft.tagIDs, tag.ID)
		}
		a.lib.selectedID = snippet.ID
	}
	a.editor = draft
}
