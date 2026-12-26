package app

import (
	"fmt"
	"slices"
	"strings"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"quick-input/internal/store"
)

// A split keeps both panes mounted while the window changes size. The narrow
// navigation is temporary, independent of the user's desktop sidebar preference.
const (
	singlePaneWidth = 680
	threePaneWidth  = 944
)

func (a *App) toggleSidebar() {
	if ui.Current().Size().Peek().Width < threePaneWidth {
		a.lib.navOpen.Set(!a.lib.navOpen.Peek())
	} else {
		a.lib.sidebarHidden.Set(!a.lib.sidebarHidden.Peek())
	}
}

func (a *App) ManagerView() {
	c := ui.Current()
	installTheme(c)
	size := c.Size()
	wide := func() bool { return size.Get().Width >= threePaneWidth }
	compact := func() bool { return size.Get().Width < singlePaneWidth }
	ui.Watch(wide, func(bool, bool) { a.lib.navOpen.Set(false) })
	for _, mod := range []ui.Modifiers{ui.Ctrl, ui.Cmd} {
		shortcut := func(key ui.Key, run func()) {
			ui.Shortcut(mod, key, func() {
				if a.lib.page.Peek() == pageList && !a.lib.confirmOpen.Peek() && !a.loadFailed.Peek() && a.dataVer.Peek() != 0 {
					run()
				}
			})
		}
		shortcut(ui.KeyN, func() { a.requestDiscardEditor(func() { a.openEditor(nil) }) })
		shortcut(ui.KeyB, a.toggleSidebar)
		shortcut(ui.KeyF, func() {
			a.lib.navOpen.Set(false)
			a.lib.detailOpen.Set(false)
			if size.Peek().Width < singlePaneWidth {
				a.lib.chosen.Clear()
			}
			if a.editor.Peek() == nil || size.Peek().Width >= singlePaneWidth {
				c.After(0, func() { a.lib.searchEl.Focus() })
			}
		})
		shortcut(ui.KeyE, func() {
			if sn, ok := a.snippetByID(a.lib.selectedID.Peek()); ok && a.editor.Peek() == nil && a.lib.chosen.PeekLen() <= 1 {
				a.openEditor(&sn)
			}
		})
	}

	ui.Show(a.lib.selecting, func() { ui.Shortcut(0, ui.KeyEscape, a.cancelSelection) })
	ui.Column().Style(styleFill, s.Background(mono.Panel), s.Padding(8), s.Gap(8)).Children(func() {
		ui.Show(func() bool { return a.lib.err.Get() != "" }, a.errorBar)
		ui.Split(a.lib.splitNav, func() {
			ui.Show(wide, func() { a.sidebar(false) })
		}, func() {
			ui.Show(func() bool { return a.lib.page.Get() == pageSettings }, a.settingsView, func() {
				ui.Show(compact, func() {
					showDetail := func() bool {
						return a.editor.Get() != nil || !a.lib.selecting.Get() && !a.dataUnavailable() && (a.lib.detailOpen.Get() || a.lib.chosen.Len() > 1)
					}
					ui.Column().Style(styleFill).Hidden(func() bool { return showDetail() && !a.lib.navOpen.Get() }).Children(a.browser)
					ui.Column().Style(styleFill).Hidden(func() bool { return !showDetail() || a.lib.navOpen.Get() }).Children(a.inspectorPane)
				}, func() {
					ui.SplitPercent(a.lib.detailPercent, a.browser, a.inspectorPane).Second().
						Collapsed(func() bool {
							return a.editor.Get() == nil && (a.lib.selecting.Get() || a.dataUnavailable() || a.lib.selectedID.Get() == 0)
						}).
						Gap(8).Limits(ui.SplitLimits{FirstMin: 264, FirstMax: 440, SecondMin: 384}).
						Reset(61).Label("预设列表宽度").Style(styleFill)
				})
			})
		}).Collapsed(func() bool { return !wide() || a.lib.sidebarHidden.Get() }).
			Gap(8).Limits(ui.SplitLimits{FirstMin: 192, FirstMax: 320, SecondMin: 656}).
			Reset(224).Label("侧栏宽度").Style(s.Grow(1), s.Width(s.Fill))
		a.confirmDialog()
	})
}

func (a *App) browser() {
	ui.Column().Style(styleFill).Hidden(a.lib.navOpen).Children(a.libraryPane)
	ui.Show(a.lib.navOpen, func() { a.sidebar(true) })
}

func navHeight(width float32) float32 {
	if width < 600 {
		return 44
	}
	return 32
}

func (a *App) sidebar(temporary bool) {
	size := ui.Current().Size()
	ui.Column().Style(styleFill).Children(func() {
		ui.Row().Style(
			s.Height(48), s.Padding(0, 16), s.Gap(8), styleRowCenter,
		).Children(func() {
			appMark(24)
			ui.Text("Quick Input").Style(
				s.FontSize(16), s.FontWeight(s.Semibold), s.TextColor(mono.Text),
				s.SingleLine(true), s.Grow(1),
			)
			if temporary {
				iconButton(iconChevronLeft, "返回列表", a.toggleSidebar)
			}
		})

		ui.ScrollView().Style(s.Grow(1), s.Padding(8, 8), s.Gap(2)).Children(func() {
			a.sidebarGroup(store.Group{}, false, "全部", scopeAll, func() int {
				_ = a.dataVer.Get()
				return len(a.snippets)
			})
			a.sidebarGroup(store.Group{}, false, "未分组", scopeUngrouped, func() int {
				_ = a.dataVer.Get()
				return a.ungroupedCount
			})

			ui.Box().Style(s.Height(12))
			sectionHeader("分组", "新建分组", func() { a.startAdding("group") })
			ui.Show(func() bool { return a.lib.addingKind.Get() == "group" }, func() {
				a.sidebarInput(a.lib.addingValue, "分组名称",
					func(v string) error { return a.saveGroup(0, v) },
					func() {
						a.lib.addingKind.Set("")
						a.lib.addingValue.Set("")
					})
			})
			ui.Show(func() bool {
				_ = a.dataVer.Get()
				return len(a.groups) > 0
			}, func() {
				ui.List(func() []store.Group {
					_ = a.dataVer.Get()
					return a.groups
				}, func(g store.Group) int64 { return g.ID }, func(g store.Group, _ ui.ListRow) {
					a.sidebarGroup(g, true, g.Name, scopeGroup, func() int {
						_ = a.dataVer.Get()
						return a.groupCounts[g.ID]
					})
				}).RowLabel(func(g store.Group) string { return g.Name }).
					RowStyle(s.Of(s.Background(s.Transparent), s.Padding(0))).
					Reorder(a.reorderGroups).
					Style(
						s.Height(func() s.Length {
							_ = a.dataVer.Get()
							return s.Px(float32(len(a.groups)) * (navHeight(size.Get().Width) + 2))
						}),
						s.Gap(2),
					)
			})

			ui.Box().Style(s.Height(12))
			sectionHeader("标签", "新建标签", func() { a.startAdding("tag") })
			ui.Show(func() bool { return a.lib.addingKind.Get() == "tag" }, func() {
				a.sidebarInput(a.lib.addingValue, "标签名称",
					func(v string) error { return a.saveTag(0, v) },
					func() {
						a.lib.addingKind.Set("")
						a.lib.addingValue.Set("")
					})
			})
			ui.Show(func() bool {
				_ = a.dataVer.Get()
				return len(a.tags) == 0
			}, func() {
				ui.Text("暂无标签").Style(s.FontSize(12), s.TextColor(mono.TextMuted), s.Padding(4, 8))
			})
			ui.For(func() []store.Tag {
				_ = a.dataVer.Get()
				return a.tags
			}, func(t store.Tag) int64 { return t.ID }, func(tag store.Tag) {
				a.sidebarTag(tag, func() int {
					_ = a.dataVer.Get()
					return a.tagCounts[tag.ID]
				})
			})
		})

		ui.Row().Style(
			s.Height(48), s.Padding(0, 8), s.Gap(8), styleRowCenter,
		).Children(func() {
			inSettings := func() bool { return a.lib.page.Get() == pageSettings }
			ui.Button("").Style(
				s.Grow(1), s.Height(32), s.HitSlop(6, 0), s.Padding(0, 8), s.Gap(8), s.Radius(radiusCtrl),
				s.Justify(s.Start), styleRowCenter, s.BorderWidth(0),
				s.Dynamic(func() s.Attr {
					if inSettings() {
						return s.Background(mono.AccentSoft)
					}
					return s.Background(s.Transparent)
				}),
				controlStates,
			).OnClick(func() {
				if a.lib.page.Peek() == pageSettings {
					a.lib.page.Set(pageList)
					a.lib.err.Set("")
				} else {
					a.ShowSettings()
				}
			}).Children(func() {
				colorAttr := s.Dynamic(func() s.Attr {
					if inSettings() {
						return s.TextColor(mono.AccentText)
					}
					return s.TextColor(mono.TextSecondary)
				})
				ui.Icon(iconSettings).Style(s.FontSize(16), colorAttr)
				ui.Text("设置").Style(s.FontSize(14), colorAttr, s.SingleLine(true))
			})
			iconButton(iconPanel, "唤出面板", a.ShowOverlay)
		})
	})
}

func (a *App) sidebarNavRow(glyph *ui.SVG, label string, active func() bool, count func() int, renaming func() bool, onRenameSave func(string) error, onEdit, onDelete, onClick func()) {
	hovered := ui.NewSignal(false)
	ui.Show(renaming, func() {
		a.sidebarInput(a.lib.renamingValue, "", onRenameSave, func() { a.lib.renamingKind.Set("") })
	}, func() {
		size := ui.Current().Size()
		ui.Row().Focusable().Role(ui.RoleButton).Label(label).Checked(active).Style(
			s.Height(func() s.Length { return s.Px(navHeight(size.Get().Width)) }), s.Padding(0, 8), s.Gap(8), s.Radius(radiusCtrl), styleRowCenter,
			s.Dynamic(func() s.Attr {
				if active() {
					return s.Background(mono.AccentSoft)
				}
				return s.Background(s.Transparent)
			}),
			controlStates,
		).OnHover(func(in bool) {
			hovered.Set(in)
		}).OnClick(onClick).OnKey(func(k ui.KeyEvent) bool {
			switch k.Key {
			case ui.KeyEnter, ui.KeySpace:
				onClick()
			case ui.KeyF2:
				if onEdit == nil {
					return false
				}
				onEdit()
			case ui.KeyDelete:
				if onDelete == nil {
					return false
				}
				onDelete()
			default:
				return false
			}
			return true
		}).Children(func() {
			colorAttr := s.Dynamic(func() s.Attr {
				if active() {
					return s.TextColor(mono.AccentText)
				}
				return s.TextColor(mono.TextSecondary)
			})
			ui.Box().Style(
				s.Position(s.Absolute), s.Left(0), s.Top(func() s.Length { return s.Px((navHeight(size.Get().Width) - 16) / 2) }), s.Height(16), s.Width(3), s.Radius(radiusPill),
				s.Background(mono.Accent),
			).Hidden(func() bool { return !active() })
			ui.Icon(glyph).Style(s.FontSize(16), colorAttr)
			ui.Text(label).Style(
				s.FontSize(14), colorAttr, s.SingleLine(true), s.Grow(1),
				s.Dynamic(func() s.Attr {
					if active() {
						return s.FontWeight(s.Semibold)
					}
					return s.FontWeight(s.Regular)
				}),
			)
			if onEdit != nil {
				noun := "分组"
				if glyph == iconTag {
					noun = "标签"
				}
				ui.Show(hovered, func() {
					iconButton(iconPencil, "重命名"+noun, onEdit)
					iconButton(iconTrash, "删除"+noun, onDelete)
				}, func() {
					countText(count)
				})
			} else {
				countText(count)
			}
		})
	})
}

func (a *App) sidebarGroup(group store.Group, hasGroup bool, label, scope string, count func() int) {
	glyph := iconInbox
	if scope == scopeAll {
		glyph = iconLayers
	}
	active := func() bool { return a.lib.page.Get() == pageList && a.lib.scope.Get() == scope }
	renaming := func() bool { return false }
	var onRenameSave func(string) error
	var onEdit, onDelete func()
	if hasGroup {
		g := group
		glyph = iconFolder
		active = func() bool {
			if a.lib.page.Get() != pageList || a.lib.scope.Get() != scopeGroup {
				return false
			}
			gid := a.lib.groupID.Get()
			return gid != nil && *gid == g.ID
		}
		renaming = func() bool {
			return a.lib.renamingKind.Get() == "group" && a.lib.renamingID.Get() == g.ID
		}
		onRenameSave = func(v string) error { return a.saveGroup(g.ID, v) }
		onEdit = func() { a.startRenaming("group", g.ID, g.Name) }
		onDelete = func() {
			a.askDelete("确认删除分组", fmt.Sprintf("「%s」下的预设文本将变为未分组，且不可撤销。", g.Name), "删除分组",
				func() { a.report(a.deleteGroup(g.ID)) })
		}
	}
	a.sidebarNavRow(glyph, label, active, count, renaming, onRenameSave, onEdit, onDelete, func() {
		a.lib.page.Set(pageList)
		a.lib.navOpen.Set(false)
		a.lib.detailOpen.Set(false)
		a.lib.scope.Set(scope)
		if hasGroup {
			gid := group.ID
			a.lib.groupID.Set(&gid)
		} else {
			a.lib.groupID.Set(nil)
		}
	})
}

func (a *App) sidebarTag(tag store.Tag, count func() int) {
	active := func() bool {
		return a.lib.page.Get() == pageList && slices.Contains(a.lib.tagIDs.Get(), tag.ID)
	}
	renaming := func() bool {
		return a.lib.renamingKind.Get() == "tag" && a.lib.renamingID.Get() == tag.ID
	}
	a.sidebarNavRow(iconTag, tag.Name, active, count, renaming,
		func(v string) error { return a.saveTag(tag.ID, v) },
		func() { a.startRenaming("tag", tag.ID, tag.Name) },
		func() {
			a.askDelete("确认删除标签", fmt.Sprintf("「%s」将从所有预设文本中解绑，且不可撤销。", tag.Name), "删除标签",
				func() { a.report(a.deleteTag(tag.ID)) })
		},
		func() {
			a.lib.page.Set(pageList)
			a.lib.navOpen.Set(false)
			a.lib.detailOpen.Set(false)
			a.lib.tagIDs.Set(toggleID(slices.Clone(a.lib.tagIDs.Peek()), tag.ID))
		},
	)
}

func (a *App) startAdding(kind string) {
	a.lib.addingKind.Set(kind)
	a.lib.addingValue.Set("")
	a.lib.renamingKind.Set("")
}

func (a *App) startRenaming(kind string, id int64, value string) {
	a.lib.renamingKind.Set(kind)
	a.lib.renamingID.Set(id)
	a.lib.renamingValue.Set(value)
	a.lib.addingKind.Set("")
}

func (a *App) sidebarInput(value *ui.Signal[string], placeholder string, save func(string) error, cancel func()) {
	ui.TextInput(value).
		Placeholder(placeholder).
		OnTextKey(func(k ui.TextKey) bool {
			if k.Key == ui.KeyEscape {
				cancel()
				return true
			}
			return false
		}).
		OnSubmit(func() {
			trimmed := strings.TrimSpace(value.Peek())
			if trimmed == "" {
				cancel()
				return
			}
			if err := save(trimmed); err != nil {
				a.lib.err.Set(err.Error())
				return
			}
			cancel()
			a.lib.err.Set("")
		}).
		Style(
			fieldStyle,
			s.Background(mono.Elevated), s.BorderWidth(1), s.BorderColor(mono.Focus),
		).
		AutoFocus()
}

func (a *App) currentScopeLabel() string {
	_ = a.dataVer.Get()
	switch a.lib.scope.Get() {
	case scopeUngrouped:
		return "未分组"
	case scopeGroup:
		if gid := a.lib.groupID.Get(); gid != nil {
			if g, ok := a.groupByID(*gid); ok {
				return g.Name
			}
		}
	}
	return "全部"
}

// The list and inspector must agree even if only a tag or a group changed.
func sameSnippets(left, right []store.Snippet) bool {
	return slices.EqualFunc(left, right, func(x, y store.Snippet) bool {
		return x.ID == y.ID && x.Title == y.Title && x.Content == y.Content &&
			x.GroupName == y.GroupName && equalInt64Ptr(x.GroupID, y.GroupID) && slices.Equal(x.Tags, y.Tags)
	})
}

func (a *App) reconcileSelection(items []store.Snippet) {
	// Prune a large multi-selection in one pass, even for Select All.
	pending := a.lib.chosen.PeekKeys()
	hidden := make(map[int64]bool, len(pending))
	for _, id := range pending {
		hidden[id] = true
	}
	current, found := a.lib.selectedID.Peek(), false
	for _, sn := range items {
		delete(hidden, sn.ID)
		found = found || sn.ID == current
		if found && len(hidden) == 0 {
			return
		}
	}
	for id := range hidden {
		a.lib.chosen.Delete(id)
	}
	if !found {
		var id int64
		if len(items) > 0 {
			id = items[0].ID
		}
		a.lib.selectedID.Set(id)
		a.lib.detailOpen.Set(false)
	}
}

func (a *App) libraryPane() {
	items := ui.NewMemoFunc(func() []store.Snippet {
		_ = a.dataVer.Get()
		return a.cachedFilter(&a.lib.cache, a.libFilterRead(), true)
	}, sameSnippets)
	ui.WatchFunc(items.Get, func(next, _ []store.Snippet) {
		a.reconcileSelection(next)
	}, nil)

	size := ui.Current().Size()
	ui.WatchFunc(a.lib.chosen.Keys, func(ids, _ []int64) {
		if len(ids) == 0 || a.lib.selecting.Peek() {
			return
		}
		ed := a.editor.Peek()
		if ed != nil && len(ids) == 1 && ed.id == ids[0] {
			return
		}
		selectRows := func() {
			a.editor.Set(nil)
			if len(ids) == 1 {
				a.lib.selectedID.Set(ids[0])
				a.lib.detailOpen.Set(size.Peek().Width < singlePaneWidth)
			}
		}
		if ed != nil && a.editorDirtyPeek(ed) {
			if ed.id != 0 {
				a.lib.chosen.Replace(ed.id)
			} else {
				a.lib.chosen.Clear()
			}
			a.requestDiscardEditor(func() {
				selectRows()
				a.lib.chosen.Replace(ids...)
			})
			return
		}
		selectRows()
	}, slices.Equal)

	// MyGo keeps the keyboard anchor separate from the set of selected rows.
	cursor := ui.NewSignal(a.lib.selectedID.Peek())
	ui.Column().Style(styleFill, styleEnclosedCard).Children(func() {
		a.libraryToolbar(items)
		a.librarySearch(items, cursor)

		ui.Show(func() bool { return len(a.lib.tagIDs.Get()) > 0 }, func() {
			a.activeTagStrip()
		})
		ui.Box().Style(s.Grow(1), s.Overflow(s.Clip)).Children(func() {
			ui.Show(func() bool { return !a.dataUnavailable() && len(items.Get()) > 0 }, func() {
				a.lib.listEl = ui.List(items, func(sn store.Snippet) int64 { return sn.ID }, func(sn store.Snippet, _ ui.ListRow) {
					a.libraryRow(sn)
				}).RowLabel(func(sn store.Snippet) string { return sn.Title }).
					RowStyle(s.Of(s.Background(s.Transparent), s.Padding(0))).
					Select(cursor).SelectMany(a.lib.chosen).
					ToggleAt(func(store.Snippet, ui.Point) bool { return a.lib.selecting.Peek() }).
					Reorder(func(rows []int, to int) { a.reorderSnippets(items.Peek(), rows, to) }).
					OnActivate(func(sn store.Snippet) {
						if a.lib.selecting.Peek() {
							return
						}
						a.requestDiscardEditor(func() { a.openEditor(&sn) })
					}).
					Style(styleFill, s.Padding(8, 8))
			}, func() {
				ui.Show(a.dataUnavailable, a.dataState, a.libraryEmpty)
			})
		})
	})
}

func (a *App) libraryToolbar(items ui.Reader[[]store.Snippet]) {
	ui.Row().Style(toolbarStyle, s.Padding(0, 12)).Children(func() {
		iconButton(iconSidebar, "切换侧栏", a.toggleSidebar)
		ui.Show(a.lib.selecting, func() {
			ui.Text(func() string { return fmt.Sprintf("已选 %d 项", a.lib.chosen.Len()) }).Style(s.Grow(1), s.FontSize(14), s.FontWeight(s.Medium))
			iconButton(iconClose, "取消多选", a.cancelSelection)
			primaryButton(nil, "完成", func() {
				if ids := a.lib.chosen.PeekKeys(); len(ids) == 1 {
					a.lib.selectedID.Set(ids[0])
				}
				a.lib.selecting.Set(false)
				a.lib.detailOpen.Set(true)
			}).Style(s.Height(28), s.FontSize(13)).Disabled(func() bool { return a.lib.chosen.Len() == 0 })
		}, func() {
			ui.Text(a.currentScopeLabel).Style(
				sectionTitle, s.SingleLine(true), s.MinWidth(0),
			)
			countText(func() int { return len(items.Get()) })
			ui.Spacer()
			create := func() { a.requestDiscardEditor(func() { a.openEditor(nil) }) }
			ui.Show(func() bool {
				return !a.dataUnavailable() && len(a.snippets) > 0
			}, func() {
				ui.Show(func() bool { return a.editor.Get() == nil }, func() {
					ui.Show(func() bool { return len(items.Get()) > 1 }, func() {
						iconButton(iconSelect, "多选", func() {
							a.lib.chosen.Clear()
							a.lib.detailOpen.Set(false)
							a.lib.selecting.Set(true)
						})
					})
					primaryButton(iconPlus, "新建", create).Style(s.Height(28), s.FontSize(13)).Tooltip("新建  Ctrl+N")
				}, func() {
					iconButton(iconPlus, "新建", create)
				})
			})
		})
	})
}

func (a *App) librarySearch(items ui.Reader[[]store.Snippet], cursor *ui.Signal[int64]) {
	ui.Row().Style(
		s.Height(28), s.MaxWidth(280), s.Margin(0, 12, 4, 12), s.Padding(0, 8, 0, 12), s.Gap(8), styleRowCenter,
		s.Background(mono.Subtle), s.BorderWidth(1), s.BorderColor(s.Transparent), s.Radius(radiusCtrl),
		s.FocusWithin(s.BorderColor(mono.Focus), s.Background(mono.Elevated)),
	).Children(func() {
		ui.Icon(iconSearch).Style(s.FontSize(16), s.TextColor(mono.TextMuted))
		ui.TextInput(a.lib.keyword).
			Placeholder("搜索预设").
			OnTextKey(func(k ui.TextKey) bool {
				if k.Key == ui.KeyEscape && a.lib.keyword.Peek() != "" {
					k.SetText("")
					return true
				}
				if k.Key == ui.KeyDown && len(items.Peek()) > 0 && !a.loadFailed.Peek() {
					cursor.Set(items.Peek()[0].ID)
					if !a.lib.selecting.Peek() {
						a.lib.chosen.Replace(cursor.Peek())
					}
					a.lib.listEl.ScrollTo(0, s.Start)
					a.lib.listEl.Focus()
					return true
				}
				return false
			}).
			OnSubmit(func() {
				if len(items.Peek()) > 0 && !a.loadFailed.Peek() && !a.lib.selecting.Peek() {
					a.lib.chosen.Replace(items.Peek()[0].ID)
				}
			}).
			Style(s.Grow(1), s.FontSize(13), s.Height(26), s.Padding(0), styleTransparentIn).
			Ref(&a.lib.searchEl)
		ui.Show(func() bool { return a.lib.keyword.Get() != "" }, func() {
			iconButton(iconClose, "清除搜索", func() {
				a.lib.keyword.Set("")
				a.lib.searchEl.Focus()
			}).Style(s.Width(24), s.Height(24))
		})
	})
}

func (a *App) activeTagStrip() {
	remove := func(id int64) {
		a.lib.tagIDs.Set(toggleID(slices.Clone(a.lib.tagIDs.Peek()), id))
	}
	ui.Row().Style(s.Height(40), s.Padding(0, 12), s.Gap(8), styleRowCenter).Children(func() {
		ui.Dynamic(func() {
			_ = a.dataVer.Get()
			ids := a.lib.tagIDs.Get()
			if len(ids) > 1 {
				filterMenu(iconTag, "已选标签", func() string { return fmt.Sprintf("标签 %d", len(ids)) }, func(m *ui.Menu) {
					for _, id := range ids {
						if tag, ok := a.tagByID(id); ok {
							m.Item(tag.Name).Checked(true).OnClick(func() { remove(id) })
						}
					}
				})
				iconButton(iconClose, "清除标签", func() { a.lib.tagIDs.Set(nil) })
			} else if len(ids) == 1 {
				if tag, ok := a.tagByID(ids[0]); ok {
					ui.Button("").Label("移除标签 "+tag.Name).Tooltip(tag.Name).Style(
						s.Height(28), s.MaxWidth(216), s.Padding(0, 8), s.Gap(4), s.Radius(radiusPill), controlStates,
						s.Background(mono.AccentSoft), s.BorderWidth(0),
					).OnClick(func() { remove(tag.ID) }).Children(func() {
						ui.Text("#"+tag.Name).Style(s.FontSize(13), s.TextColor(mono.AccentText), s.SingleLine(true))
						ui.Icon(iconClose).Style(s.FontSize(14), s.NoShrink(true), s.TextColor(mono.AccentText))
					})
				}
			}
		})
	})
}

func (a *App) errorBar() {
	ui.Row().Style(
		s.Padding(8, 12), s.Gap(8), styleRowCenter,
		s.Background(mono.DangerSoft), s.BorderWidth(0, 0, 1, 0), s.BorderColor(mono.DangerBorder),
	).Children(func() {
		ui.Icon(iconAlert).Style(s.FontSize(14), s.TextColor(mono.Danger))
		ui.Text(a.lib.err).Style(s.FontSize(12), s.TextColor(mono.Danger), s.Grow(1))
		iconButton(iconClose, "关闭错误", func() { a.lib.err.Set("") })
	})
}

func (a *App) cancelSelection() {
	a.lib.chosen.Clear()
	a.lib.selecting.Set(false)
	a.lib.detailOpen.Set(false)
}

func (a *App) libraryRow(sn store.Snippet) {
	active := func() bool {
		return a.lib.chosen.Has(sn.ID) || !a.lib.selecting.Get() && a.lib.chosen.Len() == 0 && a.lib.selectedID.Get() == sn.ID
	}
	hovered := ui.NewSignal(false)
	a.resultRow(sn, active, func() {
		ui.Show(a.lib.selecting, func() {
			ui.Box().Style(s.Width(16), s.Height(16), s.Radius(4), s.BorderWidth(1), s.BorderColor(mono.BorderStrong),
				s.When(active, s.Background(mono.Accent), s.BorderColor(mono.Accent))).Children(func() {
				ui.Show(active, func() { ui.Icon(iconCheck).Style(s.FontSize(14), s.TextColor(mono.OnAccent)) })
			})
		}, func() {
			ui.Show(func() bool { return hovered.Get() && a.lib.chosen.Len() <= 1 }, func() {
				iconButton(iconPencil, "编辑", func() {
					a.requestDiscardEditor(func() { a.openEditor(&sn) })
				})
				iconButton(iconTrash, "删除", func() { a.askDeleteSnippets([]int64{sn.ID}) })
			}, func() {
				if sn.GroupName != "" {
					ui.Show(func() bool { return a.lib.scope.Get() == scopeAll }, func() {
						ui.Text(sn.GroupName).Style(captionStyle, s.MaxWidth(84), s.SingleLine(true))
					})
				}
			})
		})
	}).OnHover(func(in bool) { hovered.Set(in) })
}

// Show the full-width excerpt on its own line. Long metadata never competes
// with the excerpt and cannot displace a row's actions.
func (a *App) resultRow(sn store.Snippet, active func() bool, trailing func()) ui.Element {
	m := a.metaFor(sn)
	return ui.Column().Style(
		s.Height(56), s.Padding(0, 12), s.Justify(s.Center), s.Radius(radiusCtrl),
		s.When(active, s.Background(mono.AccentSoft)),
		s.Hover(s.Background(mono.Hover)), s.Pressed(s.Background(mono.Active)),
	).Children(func() {
		ui.Row().Style(s.Height(28), s.Gap(8), styleRowCenter).Children(func() {
			if m.badgeLabel != "" {
				ui.Icon(iconBraces).Style(s.FontSize(14), s.TextColor(mono.TextSecondary)).Tooltip(m.badgeLabel)
			}
			ui.Text(sn.Title).Style(s.FontSize(14), s.FontWeight(s.Medium), s.TextColor(mono.Text),
				s.When(active, s.FontWeight(s.Semibold)), s.SingleLine(true), s.Grow(1))
			trailing()
		})
		ui.Text(m.preview).Style(captionStyle, s.SingleLine(true), s.MarginBottom(4))
	})
}

func (a *App) libraryEmpty() {
	ui.Dynamic(func() {
		f := a.libFilterRead()
		filtered := f.Keyword != "" || f.Scope != scopeAll || len(f.TagIDs) > 0
		ui.Column().Style(styleFill, s.Align(s.Center), s.Justify(s.Center), s.Gap(10)).Children(func() {
			ui.Icon(iconInbox).Style(s.FontSize(24), s.TextColor(mono.TextMuted))
			if filtered {
				ui.Text("没有匹配的预设文本").Style(s.FontSize(13), s.TextColor(mono.TextSecondary))
				secondaryButton(nil, "清除筛选", func() {
					a.setLibFilter(FilterState{Scope: scopeAll})
				})
				return
			}
			ui.Text("暂无预设文本").Style(s.FontSize(13), s.TextColor(mono.TextSecondary))
			primaryButton(iconPlus, "新建预设文本", func() {
				a.requestDiscardEditor(func() { a.openEditor(nil) })
			})
		})
	})
}

func (a *App) askDelete(title, message, action string, run func()) {
	a.lib.confirm.Set(&confirmState{title: title, message: message, action: action, run: run})
	a.lib.confirmOpen.Set(true)
}

func (a *App) askDeleteSnippets(ids []int64) {
	if len(ids) == 0 {
		return
	}
	message := fmt.Sprintf("将删除 %d 条预设文本，且不可撤销。", len(ids))
	if len(ids) == 1 {
		if sn, ok := a.snippetByID(ids[0]); ok {
			message = fmt.Sprintf("「%s」将被删除，且不可撤销。", sn.Title)
		}
	}
	a.askDelete("确认删除预设文本", message, "删除预设", func() { a.report(a.deleteSnippets(ids)) })
}

func (a *App) confirmDialog() {
	ui.Dynamic(func() {
		cf := a.lib.confirm.Get()
		if cf == nil {
			return
		}
		action := cf.action
		if action == "" {
			action = "确定"
		}
		ui.AlertDialog(a.lib.confirmOpen, cf.title, cf.message,
			ui.AlertButton{Label: "取消"},
			ui.AlertButton{
				Label:       action,
				Destructive: true,
				OnClick: func() {
					a.lib.confirm.Set(nil)
					cf.run()
				},
			},
		)
	})
	ui.Watch(func() bool { return a.lib.confirmOpen.Get() }, func(open, prev bool) {
		if prev && !open {
			a.lib.confirm.Set(nil)
		}
	})
}

func (a *App) dataUnavailable() bool {
	return a.loadFailed.Get() || a.dataVer.Get() == 0
}

func (a *App) dataState() {
	ui.Show(a.loadFailed, func() {
		ui.Column().Style(styleFill, s.Align(s.Center), s.Justify(s.Center), s.Gap(12)).Children(func() {
			ui.Text("无法读取预设").Style(s.FontSize(14), s.TextColor(mono.Danger))
			secondaryButton(nil, "重试", a.reload)
		})
	}, func() {
		ui.Column().Label("正在加载预设").Style(styleFill, s.Padding(8, 20)).Children(func() {
			for i := range 4 {
				ui.Column().Style(s.Height(56), s.Gap(8), s.Justify(s.Center)).Children(func() {
					ui.Box().Style(s.Background(mono.Panel), s.Radius(radiusCtrl), s.Height(12), s.Width(80+16*i))
					ui.Box().Style(s.Background(mono.Subtle), s.Radius(radiusCtrl), s.Height(12))
				})
			}
		})
	})
}
