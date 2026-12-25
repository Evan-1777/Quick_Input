package app

import (
	"slices"
	"time"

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
		ui.Show(func() bool { return a.overlay.filling.Get() != nil }, func() {
			ui.Dynamic(func() {
				if fs := a.overlay.filling.Get(); fs != nil {
					a.overlayFillView(fs)
				}
			})
		}, func() {
			a.overlaySearchView()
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

	sameSnippets := func(x, y []store.Snippet) bool {
		if len(x) != len(y) {
			return false
		}
		for i := range x {
			if x[i].ID != y[i].ID || x[i].Title != y[i].Title || x[i].Content != y[i].Content {
				return false
			}
		}
		return true
	}
	items := ui.NewSignalFunc(a.cachedFilter(&a.overlay.cache, a.overlayFilterPeek(), a.showUngrouped), sameSnippets)
	ui.WatchFunc(a.overlayItems, func(next, _ []store.Snippet) {
		items.Set(next)
		maxIdx := max(len(next)-1, 0)
		if c := a.overlay.chosen.Peek(); c > maxIdx {
			a.overlay.chosen.Set(maxIdx)
		} else if c < 0 {
			a.overlay.chosen.Set(0)
		}
	}, sameSnippets)

	a.overlaySearchBar(items)
	ui.Show(func() bool {
		_ = a.dataVer.Get()
		return len(a.groups) > 0 || a.showUngroupedSig.Get()
	}, func() {
		a.overlayScopeBar()
	})
	ui.Show(func() bool {
		_ = a.dataVer.Get()
		return len(a.tags) > 0
	}, func() {
		a.overlayTagBar()
	})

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

	a.overlayFooter(func() int { return len(items.Get()) })
}

func (a *App) overlaySearchBar(items *ui.Signal[[]store.Snippet]) {
	ui.Row().Style(
		s.Height(48), s.Padding(0, 14), s.Gap(10), styleRowCenter,
		s.Background(mono.Elevated), styleBorderBottom,
	).Children(func() {
		ui.Icon(iconSearch).Style(s.FontSize(16), s.TextColor(mono.TextMuted))
		ui.TextInput(a.overlay.keyword).
			Placeholder("搜索标题或内容").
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
			Style(s.Grow(1), s.FontSize(14), styleTransparentIn).
			AutoFocus().
			Ref(&a.overlay.search)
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

// overlayScopeBar matches the ui-design-mono CapsuleTabs proportions:
// 28px outer rail (8px radius, 2px padding) with 24px thumb (6px radius, 1px outline).
func (a *App) overlayScopeBar() {
	ui.Row().Style(
		s.Height(38), s.Padding(0, 12), styleRowCenter,
		s.Background(mono.Subtle), styleBorderBottom,
	).Children(func() {
		ui.ScrollView().Style(s.Grow(1), s.Direction(s.Horizontal), s.Overflow(s.ScrollX)).Children(func() {
			ui.Row().Style(
				s.Height(28), s.Padding(2), s.Gap(2), s.Radius(radiusCtrl),
				s.Background(mono.SwitcherTrack), styleRowCenter,
			).Children(func() {
				ui.For(func() []store.Group {
					_ = a.dataVer.Get()
					return a.groups
				}, func(g store.Group) int64 { return g.ID }, func(g store.Group) {
					gid := g.ID
					a.overlayScopeTab(g.Name, scopeGroup, &gid)
				})
				a.overlayScopeTab("全部", scopeAll, nil)
				ui.Show(a.showUngroupedSig, func() {
					a.overlayScopeTab("未分组", scopeUngrouped, nil)
				})
			})
		})
	})
}

func (a *App) overlayScopeTab(label, scope string, id *int64) {
	active := func() bool {
		return sameScope(a.overlayFilterRead(), FilterState{Scope: scope, GroupID: id})
	}
	ui.Button("").Label(label).Style(
		s.Height(24), s.Padding(0, 10), s.Radius(radiusThumb), styleRowCenter,
		s.Dynamic(func() s.Attr {
			if active() {
				return s.Of(s.Background(mono.SwitcherThumb), s.BorderWidth(1), s.BorderColor(mono.SwitcherOutline))
			}
			return s.Of(s.Background(s.Transparent), s.BorderWidth(0))
		}),
		s.Hover(s.Background(mono.Hover)),
	).OnClick(func() {
		a.overlay.scope.Set(scope)
		if scope == scopeGroup && id != nil {
			gid := *id
			a.overlay.groupID.Set(&gid)
		} else {
			a.overlay.groupID.Set(nil)
		}
		a.resetOverlayCursor()
		a.overlay.search.Focus()
	}).Children(func() {
		ui.Text(label).Style(
			s.FontSize(12.5), s.SingleLine(true),
			s.Dynamic(func() s.Attr {
				if active() {
					return s.TextColor(mono.Text)
				}
				return s.TextColor(mono.TextMuted)
			}),
		)
	})
}

func (a *App) overlayTagBar() {
	ui.Row().Style(
		s.Height(32), s.Padding(0, 12), s.Gap(6), styleRowCenter,
		s.Background(mono.Elevated), styleBorderBottom,
	).Children(func() {
		ui.ScrollView().Style(s.Grow(1), s.Direction(s.Horizontal), s.Overflow(s.ScrollX)).Children(func() {
			ui.Row().Style(s.Gap(6), styleRowCenter).Children(func() {
				ui.For(func() []store.Tag {
					_ = a.dataVer.Get()
					return a.tags
				}, func(t store.Tag) int64 { return t.ID }, func(tag store.Tag) {
					tagPillToggle(
						func() bool { return slices.Contains(a.overlay.tagIDs.Get(), tag.ID) },
						tag.Name, 22, 9, 11.5, mono.BorderSubtle,
						func() {
							a.overlay.tagIDs.Set(toggleID(slices.Clone(a.overlay.tagIDs.Peek()), tag.ID))
							a.resetOverlayCursor()
							a.overlay.search.Focus()
						},
					)
				})
			})
		})
	})
}

func (a *App) overlayRow(sn store.Snippet, r ui.ListRow) {
	m := a.metaFor(sn)
	chosen := func() bool { return a.overlay.chosen.Get() == r.Index() }
	ui.Row().Style(
		s.Height(52), s.Padding(0, 12), s.Gap(10), s.Radius(radiusCtrl), styleRowCenter,
		s.Dynamic(func() s.Attr {
			if chosen() {
				return s.Background(mono.AccentSoft)
			}
			return s.Background(s.Transparent)
		}),
		s.Hover(s.Background(mono.Hover)),
	).OnHover(func(in bool) {
		if in && a.overlay.chosen.Peek() != r.Index() {
			a.overlay.chosen.Set(r.Index())
		}
	}).OnClick(func() {
		a.chooseSnippet(sn.ID)
	}).Children(func() {
		ui.Column().Style(s.Grow(1), s.Justify(s.Center), s.Gap(3)).Children(func() {
			ui.Row().Style(s.Gap(6), styleRowCenter).Children(func() {
				ui.Text(sn.Title).Style(
					s.FontSize(13.5), s.TextColor(mono.Text), s.SingleLine(true),
					s.Dynamic(func() s.Attr {
						if chosen() {
							return s.FontWeight(s.Bold)
						}
						return s.FontWeight(s.Regular)
					}),
				)
				if m.badgeLabel != "" {
					varBadgeReactive(m.badgeLabel, chosen)
				}
			})
			ui.Text(m.preview).Style(s.FontSize(12), s.TextColor(mono.TextSecondary), s.SingleLine(true))
		})
		ui.Row().Style(s.Gap(8), styleRowCenter, s.NoShrink(true)).Children(func() {
			if m.metaText != "" {
				ui.Text(m.metaText).Style(s.FontSize(11.5), s.TextColor(mono.TextMuted), s.SingleLine(true))
			}
			ui.Show(chosen, func() {
				ui.Icon(iconReturn).Style(s.FontSize(13), s.TextColor(mono.AccentText))
			})
		})
	})
}

func (a *App) overlayFooter(count func() int) {
	ui.Row().Style(
		s.Height(34), s.Padding(0, 12), s.Gap(12), styleRowCenter,
		s.Background(mono.Panel), styleBorderTop,
	).Children(func() {
		kbdHint("[ ]", "切换分组")
		kbdHint("↑↓", "选择")
		kbdHint("↵", "粘贴")
		kbdHint("Esc", "返回")
		ui.Spacer()
		countText(count)
	})
}

func kbdHint(key, label string) {
	ui.Row().Style(s.Gap(4), styleRowCenter).Children(func() {
		kbdChip(key)
		ui.Text(label).Style(s.FontSize(11), s.TextColor(mono.TextMuted), s.SingleLine(true))
	})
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
		s.Height(44), s.Padding(0, 12), s.Gap(8), styleRowCenter,
		s.Background(mono.Panel), styleBorderBottom,
	).Children(func() {
		iconButton(iconChevronLeft, "返回列表", func() {
			a.overlay.filling.Set(nil)
			a.overlay.search.Focus()
		})
		ui.Text(fs.snippet.Title).Style(
			s.FontSize(14), s.FontWeight(s.Bold), s.TextColor(mono.Text),
			s.SingleLine(true), s.Grow(1),
		)
		infoTip("变量填写说明", varFillTooltipLines())
	})

	ui.ScrollView().Style(s.Grow(1), s.Padding(12, 16), s.Gap(12)).Children(func() {
		for i, name := range fs.tmpl.custom {
			i, name := i, name
			valSig := fs.values[i]
			empty := func() bool { return valSig.Get() == "" }
			ui.Column().Style(s.Gap(4)).Children(func() {
				ui.Row().Style(s.Gap(8), styleRowCenter).Children(func() {
					ui.Text(name).Style(s.FontSize(12.5), s.FontWeight(s.Bold), s.TextColor(mono.Text), s.SingleLine(true))
					ui.Show(empty, func() {
						ui.Text("留空").Style(s.FontSize(11), s.TextColor(mono.Warning), s.SingleLine(true))
					})
				})
				ti := ui.TextInput(valSig).
					Placeholder("输入" + name).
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
					Style(
						s.Height(32), s.FontSize(13.5), s.Radius(radiusCtrl),
						s.Background(mono.Elevated), s.BorderWidth(1),
						s.Dynamic(func() s.Attr {
							if empty() {
								return s.BorderColor(mono.WarningBorder)
							}
							return s.BorderColor(mono.BorderDefault)
						}),
					).Ref(&fs.inputs[i])
				if i == 0 {
					ti.AutoFocus()
				}
			})
		}

		ui.Column().Style(s.Gap(6), s.Padding(12, 14), styleSubtleCard).Children(func() {
			ui.Text("实时预览").Style(s.FontSize(12), s.FontWeight(s.Bold), s.TextColor(mono.TextMuted), s.SingleLine(true))
			ui.Text(func() string {
				return fs.tmpl.resolvePreview(fs.snippet.Content, fs.readValues(), time.Now())
			}).Style(s.FontSize(13), s.TextColor(mono.TextSecondary))
		})
	})

	ui.Row().Style(
		s.Height(44), s.Padding(0, 12), s.Gap(10), styleRowCenter,
		s.Background(mono.Panel), styleBorderTop,
	).Children(func() {
		kbdHint("Tab", "切换")
		kbdHint("Esc", "返回")
		ui.Spacer()
		kbdChip("Ctrl+↵")
		primaryButton(iconReturn, "粘贴", a.submitFill)
	})

	ui.Shortcut(0, ui.KeyEscape, func() {
		a.overlay.filling.Set(nil)
		a.overlay.search.Focus()
	})
	ui.Shortcut(ui.Ctrl, ui.KeyEnter, a.submitFill)
	ui.Shortcut(ui.Cmd, ui.KeyEnter, a.submitFill)
}
