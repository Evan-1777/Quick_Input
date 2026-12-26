package app

import (
	"fmt"
	"slices"
	"time"
	"unicode/utf8"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"quick-input/internal/store"
)

// OverlayView builds the 580x420 command palette following ui-design-mono v0.4.0,
// switching between search mode and inline variable fill-in mode.
func (a *App) OverlayView() {
	installTheme(ui.Current())
	ui.Column().Style(
		styleFill, s.Background(mono.Elevated), s.Radius(radiusCard),
		s.BorderWidth(1), s.BorderColor(mono.BorderDefault), s.Overflow(s.Clip),
	).Children(func() {
		ui.Show(a.dataUnavailable, func() {
			a.dataState()
			ui.Shortcut(0, ui.KeyEscape, a.HideOverlay)
		}, func() {
			ui.Dynamic(func() {
				if fs := a.overlay.filling.Get(); fs != nil {
					a.overlayFillView(fs)
				} else {
					a.overlaySearchView()
				}
			})
		})
	})
}

func (a *App) overlayItems() []store.Snippet {
	_ = a.dataVer.Get()
	allowUngrouped := a.showUngroupedSig.Get()
	f := a.overlayFilterRead()
	return a.cachedFilter(&a.overlay.cache, f, allowUngrouped)
}

func (a *App) overlaySearchView() {
	// Consume `[` / `]` (and fullwidth `【` / `】`) typed into the search box.
	ui.Watch(func() string { return a.overlay.keyword.Get() }, func(raw, _ string) {
		keyword, step := splitBrackets(raw)
		if keyword == raw {
			return
		}
		a.overlay.keyword.Set(keyword)
		if step != 0 {
			f := a.overlayFilterPeek()
			f.Keyword = keyword
			a.setOverlayFilter(cycleGroup(f, groupSteps(a.groups, a.showUngrouped), step))
		}
		a.resetOverlayCursor()
	})

	items := ui.NewMemoFunc(a.overlayItems, sameSnippets)
	ui.WatchFunc(items.Get, func(next, _ []store.Snippet) {
		maxIdx := max(len(next)-1, 0)
		if c := a.overlay.chosen.Peek(); c > maxIdx {
			a.overlay.chosen.Set(maxIdx)
		} else if c < 0 {
			a.overlay.chosen.Set(0)
		}
	}, sameSnippets)

	a.overlaySearchBar(items)
	a.overlayFilters()

	ui.Box().Style(s.Grow(1), s.Overflow(s.Clip)).Children(func() {
		ui.Show(func() bool { return len(items.Get()) > 0 }, func() {
			a.overlay.listEl = ui.List(items, func(sn store.Snippet) int64 { return sn.ID }, func(sn store.Snippet, r ui.ListRow) {
				a.overlayRow(sn, r)
			}).RowLabel(func(sn store.Snippet) string { return sn.Title }).
				RowStyle(s.Of(s.Background(s.Transparent), s.Padding(0))).
				Style(styleFill, s.Padding(8, 8))
		}, func() {
			a.overlayEmpty()
		})
	})

}

func (a *App) overlaySearchBar(items ui.Reader[[]store.Snippet]) {
	ui.Row().Style(
		s.Height(56), s.Padding(0, 20), s.Gap(12), styleRowCenter,
	).Children(func() {
		ui.Icon(iconSearch).Style(s.FontSize(20), s.TextColor(mono.TextMuted))
		ui.TextInput(a.overlay.keyword).
			Placeholder("搜索预设").
			OnTextKey(func(k ui.TextKey) bool {
				list := items.Peek()
				switch {
				case k.Key == ui.KeyUp || k.Key == ui.KeyDown:
					if len(list) == 0 {
						return true
					}
					step := 1
					if k.Key == ui.KeyUp {
						step = -1
					}
					next := nextIndex(a.overlay.chosen.Peek(), len(list), step)
					a.overlay.chosen.Set(next)
					if a.overlay.listEl != nil && a.overlay.listEl.Valid() {
						a.overlay.listEl.ScrollTo(next, 0)
					}
					return true
				case k.Key == ui.KeyEscape && a.overlay.keyword.Peek() != "":
					k.SetText("")
					a.resetOverlayCursor()
					return true
				}
				return false
			}).
			OnChange(func() { a.resetOverlayCursor() }).
			OnSubmit(func() { a.chooseCurrent(items.Peek()) }).
			Style(s.Grow(1), s.Height(44), s.Padding(0), s.FontSize(16), styleTransparentIn).
			AutoFocus().
			Ref(&a.overlay.search)
		countText(func() int { return len(items.Get()) })
		ui.Show(func() bool { return a.overlay.keyword.Get() != "" }, func() {
			iconButton(iconClose, "清除搜索", func() {
				a.overlay.keyword.Set("")
				a.resetOverlayCursor()
				a.overlay.search.Focus()
			})
		})
	})

	ui.Shortcut(0, ui.KeyEnter, func() {
		if !a.overlay.search.FocusWithin() {
			a.chooseCurrent(items.Peek())
		}
	})
	ui.Shortcut(0, ui.KeyEscape, func() {
		base := a.defaultOverlayScope()
		cur := a.overlayFilterPeek()
		switch {
		case cur.Keyword != "":
			a.overlay.keyword.Set("")
			a.resetOverlayCursor()
		case !sameScope(cur, base) || len(cur.TagIDs) > 0:
			a.setOverlayFilter(base)
			a.resetOverlayCursor()
		default:
			a.HideOverlay()
		}
	})
}

func (a *App) overlayFilters() {
	size := ui.Current().Size()
	ui.Dynamic(func() {
		_ = a.dataVer.Get()
		steps := groupSteps(a.groups, a.showUngroupedSig.Get())
		if len(steps) == 1 && len(a.tags) == 0 {
			return
		}
		labels := make([]string, 0, len(steps))
		longest := 2
		for _, g := range a.groups {
			labels = append(labels, g.Name)
			longest = max(longest, utf8.RuneCountInString(g.Name))
		}
		labels = append(labels, "全部")
		if a.showUngroupedSig.Get() {
			labels = append(labels, "未分组")
			longest = max(longest, 3)
		}
		width := float32(longest*14 + 20)
		available := size.Get().Width - 32
		ui.Row().Style(s.Height(44), s.Padding(0, 16), s.Gap(12), styleRowCenter).Children(func() {
			if len(steps) > 1 {
				allowance := available
				if len(a.tags) > 0 {
					allowance -= 112
				}
				available -= a.scopePicker(steps, labels, width, allowance) + 12
				ui.Spacer()
			}
			if len(a.tags) > 0 {
				a.tagPicker(available)
			}
		})
	})
}

func (a *App) scopePicker(steps []FilterState, labels []string, width, room float32) float32 {
	index := func() int {
		f := a.overlayFilterRead()
		return max(0, slices.IndexFunc(steps, func(step FilterState) bool { return sameScope(f, step) }))
	}
	choose := func(i int) {
		a.overlay.scope.Set(steps[i].Scope)
		a.overlay.groupID.Set(cloneInt64Ptr(steps[i].GroupID))
		a.resetOverlayCursor()
		a.overlay.search.Focus()
	}
	total := float32(len(steps))*width + 4
	if len(steps) <= 5 && total <= room {
		selected := ui.NewSignal(0)
		ui.Watch(index, func(i, _ int) { selected.Set(i) })
		ui.Watch(selected.Get, func(i, _ int) {
			f := a.overlayFilterPeek()
			if !sameScope(steps[i], f) {
				choose(i)
			}
		})
		ui.Row().KeepFocus().Children(func() {
			segments(selected, "分组", width, labels...)
		})
		return total
	}
	filterMenu(iconFolder, "分组", func() string { return labels[index()] }, func(m *ui.Menu) {
		for i, label := range labels {
			m.Item(label).Checked(sameScope(steps[i], a.overlayFilterPeek())).OnClick(func() { choose(i) })
		}
	})
	return 176
}

func (a *App) tagPicker(room float32) {
	toggle := func(id int64) {
		a.overlay.tagIDs.Set(toggleID(slices.Clone(a.overlay.tagIDs.Peek()), id))
		a.resetOverlayCursor()
		a.overlay.search.Focus()
	}
	needed := 0
	for _, tag := range a.tags {
		needed += utf8.RuneCountInString(tag.Name)*14 + 28
	}
	if len(a.tags) > 3 || float32(needed) > room {
		filterMenu(iconTag, "标签", func() string {
			if n := len(a.overlay.tagIDs.Get()); n > 0 {
				return fmt.Sprintf("标签 %d", n)
			}
			return "标签"
		}, func(m *ui.Menu) {
			for _, tag := range a.tags {
				m.Item(tag.Name).Checked(slices.Contains(a.overlay.tagIDs.Peek(), tag.ID)).
					OnClick(func() { toggle(tag.ID) })
			}
		})
		return
	}
	ui.Row().Style(s.Gap(8), styleRowCenter).Children(func() {
		for _, tag := range a.tags {
			tagPillToggle(func() bool { return slices.Contains(a.overlay.tagIDs.Get(), tag.ID) },
				tag.Name, 28, 8, 13, s.Transparent, func() { toggle(tag.ID) }).Style(s.MinWidth(44), s.HitSlop(8, 0))
		}
	})
}

func (a *App) overlayRow(sn store.Snippet, r ui.ListRow) {
	m := a.metaFor(sn)
	chosen := func() bool { return a.overlay.chosen.Get() == r.Index() }
	a.resultRow(sn, chosen, func() {
		if m.metaText != "" {
			ui.Text(m.metaText).Style(captionStyle, s.MaxWidth(184), s.SingleLine(true))
		}
		ui.Show(chosen, func() {
			ui.Icon(iconReturn).Style(s.FontSize(16), s.TextColor(mono.AccentText))
		})
	}).OnHover(func(in bool) {
		if in && a.overlay.chosen.Peek() != r.Index() {
			a.overlay.chosen.Set(r.Index())
		}
	}).OnClick(func() { a.chooseSnippet(sn.ID) })
}

func (a *App) overlayEmpty() {
	ui.Dynamic(func() {
		_ = a.dataVer.Get()
		f := a.overlayFilterRead()
		allowUngrouped := a.showUngroupedSig.Get()
		filtered := f.Keyword != "" || f.Scope != scopeAll || len(f.TagIDs) > 0
		ui.Column().Style(styleFill, s.Align(s.Center), s.Justify(s.Center), s.Gap(10)).Children(func() {
			ui.Icon(iconInbox).Style(s.FontSize(22), s.TextColor(mono.TextMuted))
			if filtered {
				if f.Scope != scopeAll && f.Keyword != "" {
					allFilter := FilterState{Keyword: f.Keyword, Scope: scopeAll, TagIDs: f.TagIDs}
					if hasFilterMatchIndexed(a.snippets, a.meta, allFilter, allowUngrouped) {
						ui.Text("当前分组无匹配结果").Style(s.FontSize(13), s.TextColor(mono.TextSecondary))
						secondaryButton(iconSearch, "在全部中查看", func() {
							a.overlay.scope.Set(scopeAll)
							a.overlay.groupID.Set(nil)
							a.resetOverlayCursor()
							a.overlay.search.Focus()
						})
						return
					}
				}
				ui.Text("没有匹配的预设文本").Style(s.FontSize(13), s.TextColor(mono.TextSecondary))
				secondaryButton(nil, "清除筛选", func() {
					a.setOverlayFilter(FilterState{Scope: scopeAll})
					a.resetOverlayCursor()
					a.overlay.search.Focus()
				})
				return
			}
			if !allowUngrouped && len(a.snippets) > 0 {
				ui.Text("暂无分组预设文本").Style(s.FontSize(13), s.TextColor(mono.TextSecondary))
				secondaryButton(nil, "打开管理窗口", func() { a.ShowManager(false) })
				return
			}
			ui.Text("暂无预设文本").Style(s.FontSize(13), s.TextColor(mono.TextSecondary))
			secondaryButton(iconPlus, "新建预设文本", func() { a.ShowManager(true) })
		})
	})
}

func (a *App) chooseCurrent(items []store.Snippet) {
	if len(items) > 0 {
		idx := min(max(a.overlay.chosen.Peek(), 0), len(items)-1)
		a.chooseSnippet(items[idx].ID)
	}
}

func (a *App) overlayFillView(fs *fillState) {
	ui.Row().Style(
		toolbarStyle, s.Height(52), s.Gap(16),
	).Children(func() {
		iconButton(iconChevronLeft, "返回列表", func() {
			a.overlay.filling.Set(nil)
			a.overlay.search.Focus()
		})
		ui.Text(fs.snippet.Title).Style(
			sectionTitle,
			s.SingleLine(true), s.Grow(1),
		)
		infoTip("变量填写说明", varFillTooltipLines())
	})

	ui.ScrollView().Style(s.Grow(1), s.Padding(8, 20), s.Gap(16)).Children(func() {
		for i, name := range fs.tmpl.custom {
			i, name := i, name
			valSig := fs.values[i]
			empty := func() bool { return valSig.Get() == "" }
			ui.Column().Style(s.Gap(4)).Children(func() {
				ui.Row().Style(s.Gap(8), styleRowCenter).Children(func() {
					ui.Text(name).Style(s.FontSize(14), s.FontWeight(s.Medium), s.TextColor(mono.Text), s.SingleLine(true))
					ui.Show(empty, func() {
						ui.Text("留空").Style(s.FontSize(13), s.TextColor(mono.TextMuted), s.SingleLine(true))
					})
				})
				ti := ui.TextInput(valSig).
					Placeholder("输入"+name).
					OnTextKey(func(k ui.TextKey) bool {
						switch {
						case k.Key == ui.KeyEscape:
							a.overlay.filling.Set(nil)
							a.overlay.search.Focus()
							return true
						case k.Key == ui.KeyTab:
							step := 1
							if k.Mods&ui.Shift != 0 {
								step = -1
							}
							fs.focusIdx = nextIndex(i, len(fs.inputs), step)
							fs.inputs[fs.focusIdx].Focus()
							return true
						case k.Key == ui.KeyEnter && (k.Mods&(ui.Ctrl|ui.Cmd) != 0):
							a.submitFill()
							return true
						}
						return false
					}).
					OnSubmit(func() {
						if i < len(fs.inputs)-1 {
							fs.focusIdx = i + 1
							fs.inputs[fs.focusIdx].Focus()
						} else {
							a.submitFill()
						}
					}).
					Style(fieldStyle, s.Height(36), s.HitSlop(4, 0)).Ref(&fs.inputs[i])
				if i == 0 {
					ti.AutoFocus()
				}
			})
		}

		ui.Column().Style(s.Gap(8), s.Padding(8, 0)).Children(func() {
			ui.Text("实时预览").Style(s.FontSize(14), s.FontWeight(s.Semibold), s.TextColor(mono.Text))
			ui.Text(func() string {
				return fs.tmpl.resolvePreview(fs.snippet.Content, fs.readValues(), time.Now())
			}).Style(readingStyle)
		})
	})

	ui.Row().Style(
		s.Height(56), s.Padding(0, 20), s.Gap(12), styleRowCenter,
	).Children(func() {
		ui.Spacer()
		kbdChip("Ctrl+↵")
		primaryButton(iconReturn, "粘贴", a.submitFill).Style(s.HitSlop(6, 0))
	})

	ui.Shortcut(0, ui.KeyEscape, func() {
		a.overlay.filling.Set(nil)
		a.overlay.search.Focus()
	})
	ui.Shortcut(ui.Ctrl, ui.KeyEnter, a.submitFill)
	ui.Shortcut(ui.Cmd, ui.KeyEnter, a.submitFill)
}
