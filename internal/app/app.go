package app

import (
	"errors"
	"fmt"
	"slices"
	"sort"
	"time"

	"github.com/egoist/mygo"
	s "github.com/egoist/mygo/style"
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

func equalInt64Ptr(a, b *int64) bool {
	if a == nil || b == nil {
		return a == b
	}
	return *a == *b
}

func cloneInt64Ptr(p *int64) *int64 {
	if p == nil {
		return nil
	}
	v := *p
	return &v
}

// fillState holds the active inline variable fill-in session inside the overlay.
type fillState struct {
	snippet  store.Snippet
	tmpl     templateInfo
	values   []*ui.Signal[string]
	inputs   []ui.Element
	focusIdx int
}

func (fs *fillState) rawValues() []string {
	vals := make([]string, len(fs.values))
	for i, sig := range fs.values {
		vals[i] = sig.Peek()
	}
	return vals
}

func (fs *fillState) readValues() []string {
	vals := make([]string, len(fs.values))
	for i, sig := range fs.values {
		vals[i] = sig.Get()
	}
	return vals
}

// overlayState is the quick panel's signal-backed model.
type overlayState struct {
	keyword *ui.Signal[string]
	scope   *ui.Signal[string]
	groupID *ui.Signal[*int64]
	tagIDs  *ui.Signal[[]int64]
	cache   filterCache
	chosen  *ui.Signal[int]
	visible *ui.Signal[bool]
	listEl  *ui.ListElement[store.Snippet, int64]
	search  ui.Element
	filling *ui.Signal[*fillState]
}

// libraryState is the manager's 3-pane workbench model.
type libraryState struct {
	keyword *ui.Signal[string]
	scope   *ui.Signal[string]
	groupID *ui.Signal[*int64]
	tagIDs  *ui.Signal[[]int64]
	cache   filterCache

	selecting *ui.Signal[bool]
	chosen    *ui.Set[int64]
	listEl    *ui.ListElement[store.Snippet, int64]
	page      *ui.Signal[page]

	splitNav      *ui.Signal[float32]
	detailPercent *ui.Signal[float32]
	sidebarHidden *ui.Signal[bool]
	navOpen       *ui.Signal[bool] // temporary navigation when three columns do not fit
	detailOpen    *ui.Signal[bool] // drill-down on compact windows

	selectedID *ui.Signal[int64]
	copiedID   *ui.Signal[int64]
	searchEl   ui.Element

	err *ui.Signal[string]

	addingKind    *ui.Signal[string] // "group" or "tag"
	addingValue   *ui.Signal[string]
	renamingKind  *ui.Signal[string]
	renamingID    *ui.Signal[int64]
	renamingValue *ui.Signal[string]

	confirmOpen *ui.Signal[bool]
	confirm     *ui.Signal[*confirmState]
}

type confirmState struct {
	title   string
	message string
	action  string
	run     func()
}

// editorState is the right-pane editor draft with reactive signals and cached template parsing.
type editorState struct {
	id          int64
	title       *ui.Signal[string]
	content     *ui.Signal[string]
	groupID     *ui.Signal[*int64]
	tagIDs      *ui.Signal[[]int64]
	newTag      *ui.Signal[string]
	err         *ui.Signal[string]
	lastContent string
	cachedTmpl  templateInfo
}

func (e *editorState) template(content string) templateInfo {
	if content != e.lastContent {
		e.lastContent = content
		e.cachedTmpl = parseTemplate(content)
	}
	return e.cachedTmpl
}

// App owns the store, the platform paster and both window views.
type App struct {
	loadFailed *ui.Signal[bool]
	store      *store.Store
	paster     platform.Paster
	shortcuts  Shortcuts

	panel   *mygo.Window
	manager *mygo.Window

	dataRev        uint64
	dataVer        *ui.Signal[uint64]
	groups         []store.Group
	tags           []store.Tag
	snippets       []store.Snippet
	meta           []snippetMeta
	metaByID       map[int64]int
	ungroupedCount int
	groupCounts    map[int64]int
	tagCounts      map[int64]int

	showUngrouped    bool
	showUngroupedSig *ui.Signal[bool]
	hotkey           string // registered with the OS
	saved            string // persisted preference
	savedSig         *ui.Signal[string]

	overlay overlayState
	lib     libraryState
	editor  *ui.Signal[*editorState]
}

// New builds the app model. Windows are injected later by Attach.
func New(st *store.Store, paster platform.Paster, shortcuts Shortcuts) *App {
	if shortcuts == nil {
		shortcuts = NewShortcuts()
	}
	showUngrouped := false
	if value, err := st.GetSetting(store.SettingOverlayShowUngrouped); err == nil && value == "1" {
		showUngrouped = true
	}
	return &App{
		loadFailed:       ui.NewSignal(false),
		store:            st,
		paster:           paster,
		shortcuts:        shortcuts,
		dataVer:          ui.NewSignal(uint64(0)),
		showUngrouped:    showUngrouped,
		showUngroupedSig: ui.NewSignal(showUngrouped),
		savedSig:         ui.NewSignal(""),
		overlay: overlayState{
			keyword: ui.NewSignal(""),
			scope:   ui.NewSignal(scopeAll),
			groupID: ui.NewSignalFunc[*int64](nil, equalInt64Ptr),
			tagIDs:  ui.NewSignalFunc([]int64(nil), slices.Equal),
			chosen:  ui.NewSignal(0),
			visible: ui.NewSignal(false),
			filling: ui.NewSignal[*fillState](nil),
		},
		lib: libraryState{
			keyword:       ui.NewSignal(""),
			scope:         ui.NewSignal(scopeAll),
			groupID:       ui.NewSignalFunc[*int64](nil, equalInt64Ptr),
			tagIDs:        ui.NewSignalFunc([]int64(nil), slices.Equal),
			selecting:     ui.NewSignal(false),
			chosen:        ui.NewSet[int64](),
			page:          ui.NewSignal(pageList),
			splitNav:      ui.NewSignal(float32(224)),
			detailPercent: ui.NewSignal(float32(61)),
			sidebarHidden: ui.NewSignal(false),
			navOpen:       ui.NewSignal(false),
			detailOpen:    ui.NewSignal(false),
			selectedID:    ui.NewSignal(int64(0)),
			copiedID:      ui.NewSignal(int64(0)),
			err:           ui.NewSignal(""),
			addingKind:    ui.NewSignal(""),
			addingValue:   ui.NewSignal(""),
			renamingKind:  ui.NewSignal(""),
			renamingID:    ui.NewSignal(int64(0)),
			renamingValue: ui.NewSignal(""),
			confirmOpen:   ui.NewSignal(false),
			confirm:       ui.NewSignal[*confirmState](nil),
		},
		editor: ui.NewSignal[*editorState](nil),
	}
}

func (a *App) overlayFilterPeek() FilterState {
	return FilterState{
		Keyword: a.overlay.keyword.Peek(),
		Scope:   a.overlay.scope.Peek(),
		GroupID: cloneInt64Ptr(a.overlay.groupID.Peek()),
		TagIDs:  slices.Clone(a.overlay.tagIDs.Peek()),
	}
}

func (a *App) overlayFilterRead() FilterState {
	return FilterState{
		Keyword: a.overlay.keyword.Get(),
		Scope:   a.overlay.scope.Get(),
		GroupID: cloneInt64Ptr(a.overlay.groupID.Get()),
		TagIDs:  slices.Clone(a.overlay.tagIDs.Get()),
	}
}

func (a *App) setOverlayFilter(f FilterState) {
	a.overlay.keyword.Set(f.Keyword)
	a.overlay.scope.Set(f.Scope)
	a.overlay.groupID.Set(cloneInt64Ptr(f.GroupID))
	a.overlay.tagIDs.Set(slices.Clone(f.TagIDs))
}

func (a *App) libFilterPeek() FilterState {
	return FilterState{
		Keyword: a.lib.keyword.Peek(),
		Scope:   a.lib.scope.Peek(),
		GroupID: cloneInt64Ptr(a.lib.groupID.Peek()),
		TagIDs:  slices.Clone(a.lib.tagIDs.Peek()),
	}
}

func (a *App) libFilterRead() FilterState {
	return FilterState{
		Keyword: a.lib.keyword.Get(),
		Scope:   a.lib.scope.Get(),
		GroupID: cloneInt64Ptr(a.lib.groupID.Get()),
		TagIDs:  slices.Clone(a.lib.tagIDs.Get()),
	}
}

func (a *App) setLibFilter(f FilterState) {
	a.lib.keyword.Set(f.Keyword)
	a.lib.scope.Set(f.Scope)
	a.lib.groupID.Set(cloneInt64Ptr(f.GroupID))
	a.lib.tagIDs.Set(slices.Clone(f.TagIDs))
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
	a.showUngroupedSig.Set(show)
	if !show && a.overlay.scope.Peek() == scopeUngrouped {
		a.setOverlayFilter(a.defaultOverlayScope())
	}
	a.overlay.cache.valid = false
	return nil
}

// SetStartupHotkey records the registered combination and the saved one.
func (a *App) SetStartupHotkey(registered, saved string) {
	a.hotkey, a.saved = registered, saved
	a.savedSig.Set(saved)
}

// RegisterHotkey registers spec for toggling the overlay.
func (a *App) RegisterHotkey(spec string) error {
	return a.shortcuts.Register(spec, a.ToggleOverlay)
}

// Attach injects the windows. Both may be nil in tests.
func (a *App) Attach(panel, manager *mygo.Window) { a.panel, a.manager = panel, manager }

// Reload replaces snapshots from SQLite, rebuilds metadata/counts, and prunes
// stale filters and selections.
func (a *App) Reload() (err error) {
	defer func() { a.loadFailed.Set(err != nil) }()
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
	ov := a.overlayFilterPeek()
	pruneFilter(&ov, groups, tags)
	a.setOverlayFilter(ov)
	lb := a.libFilterPeek()
	pruneFilter(&lb, groups, tags)
	a.setLibFilter(lb)
	a.syncSelected()
	a.dataVer.Set(a.dataRev)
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
	items := a.cachedFilter(&a.lib.cache, a.libFilterPeek(), true)
	a.reconcileSelection(items)
}

func (a *App) reload() { _ = a.Reload() }

func (a *App) report(err error) {
	if err != nil {
		a.lib.err.Set(err.Error())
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

func (a *App) chosenIDs() []int64 {
	ids := a.lib.chosen.PeekKeys()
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
	a.overlay.visible.Set(true)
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
	a.overlay.visible.Set(true)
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
	if a.overlay.filling.Peek() == nil {
		a.overlay.search.Focus()
	}
}

// HideOverlay hides the quick panel and clears any pending variable form.
func (a *App) HideOverlay() {
	a.overlay.visible.Set(false)
	a.overlay.filling.Set(nil)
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
	a.lib.page.Set(pageList)
	if create {
		a.requestDiscardEditor(func() { a.openEditor(nil) })
	}
	if a.manager != nil {
		a.manager.Show()
		a.manager.Focus()
	}
}

// ShowSettings switches the manager to the settings view.
func (a *App) ShowSettings() {
	a.requestDiscardEditor(func() {
		a.lib.navOpen.Set(false)
		a.lib.selecting.Set(false)
		a.lib.page.Set(pageSettings)
		a.lib.err.Set("")
		a.editor.Set(nil)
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
	a.overlay.chosen.Set(0)
	if a.overlay.listEl != nil && a.overlay.listEl.Valid() {
		a.overlay.listEl.ScrollTo(0, s.Start)
	}
}

func (a *App) resetOverlay() {
	a.setOverlayFilter(a.defaultOverlayScope())
	a.overlay.filling.Set(nil)
	a.resetOverlayCursor()
}

func (a *App) openFill(sn store.Snippet, ti templateInfo) {
	vals := make([]*ui.Signal[string], len(ti.custom))
	for i := range vals {
		vals[i] = ui.NewSignal("")
	}
	a.overlay.filling.Set(&fillState{
		snippet:  sn,
		tmpl:     ti,
		values:   vals,
		inputs:   make([]ui.Element, len(ti.custom)),
		focusIdx: 0,
	})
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
			a.overlay.visible.Set(false)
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
	if fs := a.overlay.filling.Peek(); fs != nil {
		a.pasteAndHide(fs.tmpl.resolve(fs.snippet.Content, fs.rawValues(), time.Now()))
	}
}

func (a *App) pasteAndHide(text string) {
	a.HideOverlay()
	paste := func() {
		if err := a.paster.Paste(text); err != nil {
			if a.manager != nil {
				msg := err.Error()
				a.manager.Update(func() { a.lib.err.Set(msg) })
			} else {
				a.lib.err.Set(err.Error())
			}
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
		a.savedSig.Set(spec)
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
	a.savedSig.Set(spec)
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
	a.lib.selectedID.Set(sn.ID)
	a.lib.chosen.Replace(sn.ID)
	a.reload()
	return sn, nil
}

func (a *App) deleteSnippets(ids []int64) error {
	if err := a.store.DeleteSnippets(ids); err != nil {
		return err
	}
	for _, id := range ids {
		a.lib.chosen.Delete(id)
		if a.lib.selectedID.Peek() == id {
			a.lib.selectedID.Set(0)
		}
		if ed := a.editor.Peek(); ed != nil && ed.id == id {
			a.editor.Set(nil)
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
	if a.lib.scope.Peek() == scopeGroup {
		if gid := a.lib.groupID.Peek(); gid != nil && *gid == id {
			a.setLibFilter(FilterState{Scope: scopeAll})
		}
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
	a.lib.tagIDs.Set(slices.DeleteFunc(slices.Clone(a.lib.tagIDs.Peek()), func(x int64) bool { return x == id }))
	a.overlay.tagIDs.Set(slices.DeleteFunc(slices.Clone(a.overlay.tagIDs.Peek()), func(x int64) bool { return x == id }))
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
	draft := &editorState{
		title:   ui.NewSignal(""),
		content: ui.NewSignal(""),
		groupID: ui.NewSignalFunc[*int64](nil, equalInt64Ptr),
		tagIDs:  ui.NewSignalFunc([]int64(nil), slices.Equal),
		newTag:  ui.NewSignal(""),
		err:     ui.NewSignal(""),
	}
	if snippet != nil {
		draft.id = snippet.ID
		draft.title.Set(snippet.Title)
		draft.content.Set(snippet.Content)
		draft.groupID.Set(cloneInt64Ptr(snippet.GroupID))
		tags := make([]int64, len(snippet.Tags))
		for i, tag := range snippet.Tags {
			tags[i] = tag.ID
		}
		draft.tagIDs.Set(tags)
		a.lib.selectedID.Set(snippet.ID)
		a.lib.chosen.Replace(snippet.ID)
	} else {
		a.lib.chosen.Clear()
		draft.groupID.Set(cloneInt64Ptr(a.lib.groupID.Peek()))
		draft.tagIDs.Set(slices.Clone(a.lib.tagIDs.Peek()))
	}
	a.lib.navOpen.Set(false)
	a.lib.selecting.Set(false)
	a.editor.Set(draft)
}
