package app

import (
	"slices"
	"strconv"
	"strings"

	"quick-input/internal/store"
)

const (
	scopeAll       = "all"
	scopeUngrouped = "ungrouped"
	scopeGroup     = "group"
)

// FilterState is the in-memory filter shared by the overlay and the manager.
type FilterState struct {
	Keyword string
	Scope   string
	GroupID *int64
	TagIDs  []int64
}

// snippetMeta holds precomputed per-snippet values built once on Reload so
// rendering and filtering allocate almost nothing per frame.
type snippetMeta struct {
	searchText string
	preview    string
	metaText   string
	badgeLabel string
	tmpl       templateInfo
}

func formatVarBadge(ti templateInfo) string {
	if !ti.hasAny {
		return ""
	}
	if !ti.hasCustom() {
		return "日期"
	}
	return strconv.Itoa(len(ti.custom)) + " 变量"
}

func buildSnippetMeta(sn store.Snippet) snippetMeta {
	var metaBuf strings.Builder
	if sn.GroupName != "" {
		metaBuf.WriteString(sn.GroupName)
	}
	for _, t := range sn.Tags {
		if metaBuf.Len() > 0 {
			metaBuf.WriteString(" · ")
		}
		metaBuf.WriteString(t.Name)
	}
	ti := parseTemplate(sn.Content)
	return snippetMeta{
		searchText: strings.ToLower(sn.Title + "\n" + sn.Content),
		preview:    preview(sn.Content, 110),
		metaText:   metaBuf.String(),
		badgeLabel: formatVarBadge(ti),
		tmpl:       ti,
	}
}

// filterCache avoids re-scanning snippets on unchanged frames.
type filterCache struct {
	valid     bool
	rev       uint64
	keyword   string
	scope     string
	groupID   int64
	hasGroup  bool
	ungrouped bool
	tagIDs    []int64
	items     []store.Snippet
}

func (fc *filterCache) matches(rev uint64, f FilterState, allowUngrouped bool) bool {
	if !fc.valid || fc.rev != rev || fc.keyword != f.Keyword || fc.scope != f.Scope || fc.ungrouped != allowUngrouped {
		return false
	}
	hasGroup := f.GroupID != nil
	if hasGroup != fc.hasGroup || (hasGroup && *f.GroupID != fc.groupID) {
		return false
	}
	return slices.Equal(fc.tagIDs, f.TagIDs)
}

func (fc *filterCache) store(rev uint64, f FilterState, allowUngrouped bool, items []store.Snippet) {
	fc.valid = true
	fc.rev = rev
	fc.keyword = f.Keyword
	fc.scope = f.Scope
	fc.ungrouped = allowUngrouped
	fc.hasGroup = f.GroupID != nil
	if f.GroupID != nil {
		fc.groupID = *f.GroupID
	} else {
		fc.groupID = 0
	}
	fc.tagIDs = append(fc.tagIDs[:0], f.TagIDs...)
	fc.items = items
}

func snippetMatches(sn store.Snippet, meta *snippetMeta, keyword string, f FilterState, allowUngrouped bool) bool {
	if !allowUngrouped && sn.GroupID == nil {
		return false
	}
	if keyword != "" {
		haystack := ""
		if meta != nil {
			haystack = meta.searchText
		} else {
			haystack = strings.ToLower(sn.Title + "\n" + sn.Content)
		}
		if !strings.Contains(haystack, keyword) {
			return false
		}
	}
	switch f.Scope {
	case scopeUngrouped:
		if sn.GroupID != nil {
			return false
		}
	case scopeGroup:
		if f.GroupID == nil || sn.GroupID == nil || *sn.GroupID != *f.GroupID {
			return false
		}
	}
	return hasEveryTag(sn.Tags, f.TagIDs)
}

func filterSnippetsIndexed(snippets []store.Snippet, meta []snippetMeta, f FilterState, allowUngrouped bool) []store.Snippet {
	keyword := strings.ToLower(strings.TrimSpace(f.Keyword))
	useMeta := len(meta) == len(snippets)
	result := make([]store.Snippet, 0, len(snippets))
	for i, sn := range snippets {
		var m *snippetMeta
		if useMeta {
			m = &meta[i]
		}
		if snippetMatches(sn, m, keyword, f, allowUngrouped) {
			result = append(result, sn)
		}
	}
	return result
}

func hasFilterMatchIndexed(snippets []store.Snippet, meta []snippetMeta, f FilterState, allowUngrouped bool) bool {
	keyword := strings.ToLower(strings.TrimSpace(f.Keyword))
	useMeta := len(meta) == len(snippets)
	for i, sn := range snippets {
		var m *snippetMeta
		if useMeta {
			m = &meta[i]
		}
		if snippetMatches(sn, m, keyword, f, allowUngrouped) {
			return true
		}
	}
	return false
}

// groupSteps is the panel's [ / ] cycle: groups in sidebar order, then all,
// then ungrouped when shown. The first step is the panel's default scope.
func groupSteps(groups []store.Group, ungrouped bool) []FilterState {
	steps := make([]FilterState, 0, len(groups)+2)
	for i := range groups {
		steps = append(steps, FilterState{Scope: scopeGroup, GroupID: &groups[i].ID})
	}
	steps = append(steps, FilterState{Scope: scopeAll})
	if ungrouped {
		steps = append(steps, FilterState{Scope: scopeUngrouped})
	}
	return steps
}

func sameScope(a, b FilterState) bool {
	if a.Scope != b.Scope {
		return false
	}
	if a.Scope != scopeGroup {
		return true
	}
	return a.GroupID != nil && b.GroupID != nil && *a.GroupID == *b.GroupID
}

// cycleGroup moves the filter one step around steps, keeping keyword and tags.
func cycleGroup(f FilterState, steps []FilterState, step int) FilterState {
	if f.Scope == "" {
		f.Scope = scopeAll
	}
	if step == 0 || len(steps) == 0 {
		return f
	}
	if step < 0 {
		step = -1
	} else {
		step = 1
	}
	current := max(slices.IndexFunc(steps, func(s FilterState) bool { return sameScope(s, f) }), 0)
	target := steps[nextIndex(current, len(steps), step)]
	f.Scope, f.GroupID = target.Scope, nil
	if target.Scope == scopeGroup && target.GroupID != nil {
		id := *target.GroupID
		f.GroupID = &id
	}
	return f
}

// splitBrackets strips half-width and full-width brackets and returns net step.
func splitBrackets(keyword string) (string, int) {
	if !strings.ContainsAny(keyword, "[]【】") {
		return keyword, 0
	}
	step := 0
	cleaned := strings.Map(func(r rune) rune {
		switch r {
		case '[', '【':
			step--
		case ']', '】':
			step++
		default:
			return r
		}
		return -1
	}, keyword)
	return cleaned, step
}

func nextIndex(current, total, step int) int {
	if total <= 0 || current < 0 || current >= total {
		return 0
	}
	return (current + step + total) % total
}

func toggleID(ids []int64, id int64) []int64 {
	if i := slices.Index(ids, id); i >= 0 {
		out := make([]int64, 0, len(ids)-1)
		return append(append(out, ids[:i]...), ids[i+1:]...)
	}
	return append(ids, id)
}

func hasEveryTag(tags []store.Tag, ids []int64) bool {
	for _, id := range ids {
		if !slices.ContainsFunc(tags, func(t store.Tag) bool { return t.ID == id }) {
			return false
		}
	}
	return true
}

func pruneFilter(f *FilterState, groups []store.Group, tags []store.Tag) {
	if f.Scope == scopeGroup {
		if f.GroupID == nil || !slices.ContainsFunc(groups, func(g store.Group) bool { return g.ID == *f.GroupID }) {
			f.Scope, f.GroupID = scopeAll, nil
		}
	} else {
		f.GroupID = nil
	}
	if f.Scope == "" {
		f.Scope = scopeAll
	}
	f.TagIDs = slices.DeleteFunc(f.TagIDs, func(id int64) bool {
		return !slices.ContainsFunc(tags, func(t store.Tag) bool { return t.ID == id })
	})
}
