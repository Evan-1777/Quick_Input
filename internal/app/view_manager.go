package app

import (
	"fmt"
	"slices"
	"strings"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"quick-input/internal/store"
)

// ManagerView builds the 3-pane workbench following ui-design-mono v0.4.0:
// rounded, enclosed sidebar and main workspace separated by 8px canvas gutter.
func (a *App) ManagerView() {
	installTheme(ui.Current())

	shortcutActive := func() bool {
		return a.lib.page.Peek() == pageList && !a.lib.confirmOpen.Peek()
	}
	ui.Shortcut(ui.Ctrl, ui.KeyN, func() {
		if shortcutActive() {
			a.requestDiscardEditor(func() { a.openEditor(nil) })
		}
	})
	ui.Shortcut(ui.Cmd, ui.KeyN, func() {
		if shortcutActive() {
			a.requestDiscardEditor(func() { a.openEditor(nil) })
		}
	})
	ui.Shortcut(ui.Ctrl, ui.KeyF, func() {
		if shortcutActive() {
			a.lib.searchEl.Focus()
		}
	})
	ui.Shortcut(ui.Cmd, ui.KeyF, func() {
		if shortcutActive() {
			a.lib.searchEl.Focus()
		}
	})
	ui.Shortcut(ui.Ctrl, ui.KeyE, func() {
		if shortcutActive() && a.editor.Peek() == nil {
			if sn, ok := a.snippetByID(a.lib.selectedID.Peek()); ok {
				a.openEditor(&sn)
			}
		}
	})
	ui.Shortcut(ui.Cmd, ui.KeyE, func() {
		if shortcutActive() && a.editor.Peek() == nil {
			if sn, ok := a.snippetByID(a.lib.selectedID.Peek()); ok {
				a.openEditor(&sn)
			}
		}
	})
	ui.Shortcut(ui.Ctrl, ui.KeyB, func() {
		if shortcutActive() {
			a.lib.sidebarHidden.Set(!a.lib.sidebarHidden.Peek())
		}
	})
	ui.Shortcut(ui.Cmd, ui.KeyB, func() {
		if shortcutActive() {
			a.lib.sidebarHidden.Set(!a.lib.sidebarHidden.Peek())
		}
	})

	ui.Row().Style(styleFill, s.Padding(8), s.Gap(8), s.Background(mono.Canvas)).Children(func() {
		ui.Show(func() bool { return a.lib.page.Get() == pageSettings }, func() {
			a.sidebar(true)
			ui.Column().Style(s.Grow(1), s.Height(s.Fill), styleEnclosedCard).Children(func() {
				a.settingsView()
			})
		}, func() {
			ui.Split(a.lib.splitNav, func() {
				a.sidebar(false)
			}, func() {
				ui.Row().Style(
					styleFill,
					s.Dynamic(func() s.Attr {
						if a.lib.sidebarHidden.Get() {
							return s.Padding(0)
						}
						return s.Padding(0, 0, 0, 8)
					}),
				).Children(func() {
					ui.Split(a.lib.splitList, func() {
						a.libraryPane()
					}, func() {
						a.inspectorPane()
					}).Style(styleFill, styleEnclosedCard)
				})
			}).Collapsed(a.lib.sidebarHidden).Style(styleFill)
		})
		a.confirmDialog()
	})
}

func (a *App) sidebar(fixed bool) {
	base := s.Of(
		s.Radius(radiusCard), s.Background(mono.Panel),
		s.BorderWidth(1), s.BorderColor(mono.BorderSubtle), s.Overflow(s.Clip),
	)
	size := styleFill
	if fixed {
		size = s.Of(s.Width(224), s.Height(s.Fill))
	} else {
		size = s.Of(styleFill, s.MinWidth(172))
	}
	ui.Column().Style(size, base).Children(func() {
		ui.Row().Style(
			s.Height(40), s.Padding(0, 12), s.Gap(8), styleRowCenter, styleBorderBottom,
		).Children(func() {
			appMark(20)
			ui.Text("Quick Input").Style(
				s.FontSize(14), s.FontWeight(s.Bold), s.TextColor(mono.Text),
				s.SingleLine(true), s.Grow(1),
			)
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
							return s.Px(float32(len(a.groups) * 34))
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
			s.Height(44), s.Padding(0, 8), s.Gap(4), styleRowCenter, styleBorderTop,
		).Children(func() {
			inSettings := func() bool { return a.lib.page.Get() == pageSettings }
			ui.Button("").Style(
				s.Grow(1), s.Height(32), s.Padding(0, 8), s.Gap(8), s.Radius(radiusCtrl),
				s.Justify(s.Start), styleRowCenter, s.BorderWidth(0),
				s.Dynamic(func() s.Attr {
					if inSettings() {
						return s.Background(mono.AccentSoft)
					}
					return s.Background(s.Transparent)
				}),
				s.Hover(s.Background(mono.Hover)),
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
				ui.Icon(iconSettings).Style(s.FontSize(15), colorAttr)
				ui.Text("设置").Style(s.FontSize(13.5), colorAttr, s.SingleLine(true))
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
		ui.Row().Style(
			s.Height(32), s.Padding(0, 8), s.Gap(8), s.Radius(radiusCtrl), styleRowCenter,
			s.Dynamic(func() s.Attr {
				if active() {
					return s.Background(mono.AccentSoft)
				}
				return s.Background(s.Transparent)
			}),
			s.Hover(s.Background(mono.Hover)),
		).OnHover(func(in bool) {
			hovered.Set(in)
		}).OnClick(onClick).Children(func() {
			colorAttr := s.Dynamic(func() s.Attr {
				if active() {
					return s.TextColor(mono.AccentText)
				}
				return s.TextColor(mono.TextSecondary)
			})
			ui.Icon(glyph).Style(s.FontSize(15), colorAttr)
			ui.Text(label).Style(
				s.FontSize(13.5), colorAttr, s.SingleLine(true), s.Grow(1),
				s.Dynamic(func() s.Attr {
					if active() {
						return s.FontWeight(s.Bold)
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
					iconButton(iconPencil, "重命名"+noun, onEdit).Style(s.Width(22), s.Height(22))
					iconButton(iconTrash, "删除"+noun, onDelete).Style(s.Width(22), s.Height(22))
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
			s.FontSize(13), s.Height(30), s.Radius(radiusCtrl),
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

func (a *App) libraryPane() {
	// Keep dirty editor protected when the user clicks another row in the list.
	ui.Watch(func() int64 {
		if a.lib.chosen.Len() != 1 {
			return 0
		}
		keys := a.lib.chosen.Keys()
		if len(keys) == 0 {
			return 0
		}
		return keys[0]
	}, func(chosenID, _ int64) {
		if chosenID == 0 {
			return
		}
		ed := a.editor.Peek()
		if ed == nil {
			a.lib.selectedID.Set(chosenID)
			return
		}
		if chosenID == a.lib.selectedID.Peek() || ed.id == chosenID {
			return
		}
		if a.editorDirtyPeek(ed) {
			target := chosenID
			if ed.id != 0 {
				a.lib.chosen.Replace(ed.id)
			} else if sid := a.lib.selectedID.Peek(); sid != 0 {
				a.lib.chosen.Replace(sid)
			} else {
				a.lib.chosen.Clear()
			}
			a.requestDiscardEditor(func() {
				a.lib.selectedID.Set(target)
				a.lib.chosen.Replace(target)
				a.editor.Set(nil)
			})
			return
		}
		a.lib.selectedID.Set(chosenID)
		a.editor.Set(nil)
	})

	sameSnippets := func(x, y []store.Snippet) bool {
		if len(x) != len(y) {
			return false
		}
		for i := range x {
			if x[i].ID != y[i].ID || x[i].Title != y[i].Title || x[i].Content != y[i].Content || x[i].GroupName != y[i].GroupName {
				return false
			}
		}
		return true
	}
	items := ui.NewSignalFunc(a.cachedFilter(&a.lib.cache, a.libFilterPeek(), true), sameSnippets)
	ui.WatchFunc(func() []store.Snippet {
		_ = a.dataVer.Get()
		return a.cachedFilter(&a.lib.cache, a.libFilterRead(), true)
	}, func(next, _ []store.Snippet) {
		items.Set(next)
	}, sameSnippets)

	ui.Column().Style(styleFill, s.Background(mono.Elevated)).Children(func() {
		ui.Row().Style(
			s.Height(40), s.Padding(0, 10), s.Gap(6), styleRowCenter, styleBorderBottom,
		).Children(func() {
			iconButton(iconSidebar, "切换侧栏", func() {
				a.lib.sidebarHidden.Set(!a.lib.sidebarHidden.Peek())
			}).Style(s.Width(24), s.Height(24))
			ui.Text(a.currentScopeLabel).Style(
				s.FontSize(14), s.FontWeight(s.Bold), s.TextColor(mono.Text), s.SingleLine(true),
			)
			countText(func() int { return len(items.Get()) })
			ui.Spacer()
			// Solid accent budget: keep at most one solid primary button per screen (ui-design-mono 00 §4).
			ui.Show(func() bool { return a.editor.Get() == nil }, func() {
				primaryButton(iconPlus, "新建", func() {
					a.requestDiscardEditor(func() { a.openEditor(nil) })
				})
			}, func() {
				secondaryButton(iconPlus, "新建", func() {
					a.requestDiscardEditor(func() { a.openEditor(nil) })
				})
			})
		})

		ui.Row().Style(
			s.Height(40), s.Padding(0, 12), s.Gap(8), styleRowCenter, styleBorderBottom,
		).Children(func() {
			ui.Icon(iconSearch).Style(s.FontSize(14), s.TextColor(mono.TextMuted))
			ui.TextInput(a.lib.keyword).
				Placeholder("搜索标题或内容").
				Style(s.Grow(1), s.FontSize(13), styleTransparentIn).
				Ref(&a.lib.searchEl)
			ui.Show(func() bool { return a.lib.keyword.Get() != "" }, func() {
				iconButton(iconClose, "清除搜索", func() {
					a.lib.keyword.Set("")
				}).Style(s.Width(24), s.Height(24))
			})
		})

		ui.Show(func() bool { return len(a.lib.tagIDs.Get()) > 0 }, func() {
			a.activeTagStrip()
		})
		ui.Show(func() bool { return a.lib.err.Get() != "" }, func() {
			a.errorBar()
		})
		ui.Show(func() bool { return a.lib.chosen.Len() > 1 }, func() {
			ui.Row().Style(
				s.Height(32), s.Padding(0, 12), s.Gap(6), styleRowCenter,
				s.Background(mono.AccentSoft), styleBorderBottom,
			).Children(func() {
				ui.Text(func() string {
					return fmt.Sprintf("已选 %d 项", a.lib.chosen.Len())
				}).Style(s.FontSize(12), s.FontWeight(s.Bold), s.TextColor(mono.AccentText), s.Grow(1))
			})
		})

		ui.Box().Style(s.Grow(1), s.Overflow(s.Clip)).Children(func() {
			ui.Show(func() bool { return len(items.Get()) > 0 }, func() {
				a.lib.listEl = ui.List(items, func(sn store.Snippet) int64 { return sn.ID }, func(sn store.Snippet, _ ui.ListRow) {
					a.libraryRow(sn)
				}).RowLabel(func(sn store.Snippet) string { return sn.Title }).
					RowStyle(s.Of(s.Background(s.Transparent), s.Padding(0))).
					SelectMany(a.lib.chosen).
					Reorder(func(rows []int, to int) { a.reorderSnippets(items.Peek(), rows, to) }).
					OnActivate(func(sn store.Snippet) {
						a.requestDiscardEditor(func() { a.openEditor(&sn) })
					}).
					Style(styleFill, s.Padding(8, 8))
			}, func() {
				a.libraryEmpty()
			})
		})
	})
}

func (a *App) activeTagStrip() {
	ui.Row().Style(
		s.Padding(6, 12), s.Gap(6), s.Wrap(true), styleRowCenter,
		s.Background(mono.Subtle), styleBorderBottom,
	).Children(func() {
		ui.For(func() []int64 {
			_ = a.dataVer.Get()
			return a.lib.tagIDs.Get()
		}, func(id int64) int64 { return id }, func(id int64) {
			tag, ok := a.tagByID(id)
			if !ok {
				return
			}
			ui.Button("").Label("移除标签 "+tag.Name).Style(
				s.Height(22), s.Padding(0, 8), s.Gap(4), s.Radius(radiusPill),
				s.Background(mono.AccentSoft), s.BorderWidth(0),
			).OnClick(func() {
				a.lib.tagIDs.Set(toggleID(slices.Clone(a.lib.tagIDs.Peek()), tag.ID))
			}).Children(func() {
				ui.Text("#"+tag.Name).Style(s.FontSize(11.5), s.TextColor(mono.AccentText), s.SingleLine(true))
				ui.Icon(iconClose).Style(s.FontSize(10), s.TextColor(mono.AccentText))
			})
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
		iconButton(iconClose, "关闭错误", func() { a.lib.err.Set("") }).Style(s.Width(22), s.Height(22))
	})
}

func (a *App) libraryRow(sn store.Snippet) {
	m := a.metaFor(sn)
	hovered := ui.NewSignal(false)
	active := func() bool {
		if a.lib.chosen.Has(sn.ID) {
			return true
		}
		return a.lib.chosen.Len() == 0 && a.lib.selectedID.Get() == sn.ID
	}
	ui.Row().Style(
		s.Height(56), s.Padding(0, 12), s.Gap(8), s.Radius(radiusCtrl), styleRowCenter,
		s.Dynamic(func() s.Attr {
			if active() {
				return s.Background(mono.AccentSoft)
			}
			return s.Background(s.Transparent)
		}),
		s.Hover(s.Background(mono.Hover)),
	).OnHover(func(in bool) {
		hovered.Set(in)
	}).Children(func() {
		ui.Column().Style(s.Grow(1), s.Justify(s.Center), s.Gap(4)).Children(func() {
			ui.Row().Style(s.Gap(6), styleRowCenter).Children(func() {
				ui.Text(sn.Title).Style(
					s.FontSize(13.5), s.TextColor(mono.Text), s.SingleLine(true),
					s.Dynamic(func() s.Attr {
						if active() {
							return s.FontWeight(s.Bold)
						}
						return s.FontWeight(s.Regular)
					}),
				)
				if m.badgeLabel != "" {
					varBadgeReactive(m.badgeLabel, active)
				}
			})
			ui.Text(m.preview).Style(s.FontSize(12), s.TextColor(mono.TextSecondary), s.SingleLine(true))
		})
		ui.Show(func() bool { return hovered.Get() && a.lib.chosen.Len() <= 1 }, func() {
			ui.Row().Style(s.Gap(2), s.NoShrink(true)).Children(func() {
				iconButton(iconPencil, "编辑", func() {
					a.requestDiscardEditor(func() { a.openEditor(&sn) })
				}).Style(s.Width(24), s.Height(24))
				iconButton(iconTrash, "删除", func() {
					a.askDeleteSnippets([]int64{sn.ID})
				}).Style(s.Width(24), s.Height(24))
			})
		}, func() {
			if sn.GroupName != "" {
				ui.Text(sn.GroupName).Style(s.FontSize(12), s.TextColor(mono.TextMuted), s.SingleLine(true), s.NoShrink(true))
			}
		})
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
			secondaryButton(iconPlus, "新建预设文本", func() {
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
