package app

import (
	"fmt"
	"slices"
	"strings"

	"github.com/egoist/mygo/ui"

	"quick-input/internal/store"
)

// ManagerView builds the 3-pane workbench following ui-design-mono v0.4.0:
// rounded, enclosed sidebar and main workspace separated by 8px canvas gutter.
func (a *App) ManagerView(c *ui.Context) {
	_, p := useTheme(c)

	if a.lib.page == pageList && a.lib.confirm == nil {
		if c.Shortcut(ui.Ctrl, ui.KeyN) || c.Shortcut(ui.Cmd, ui.KeyN) {
			a.requestDiscardEditor(func() { a.openEditor(nil) })
		}
		if c.Shortcut(ui.Ctrl, ui.KeyF) || c.Shortcut(ui.Cmd, ui.KeyF) {
			a.lib.searchHandle.Focus(c)
		}
		if a.editor == nil && (c.Shortcut(ui.Ctrl, ui.KeyE) || c.Shortcut(ui.Cmd, ui.KeyE)) {
			if sn, ok := a.snippetByID(a.lib.selectedID); ok {
				a.openEditor(&sn)
			}
		}
		if c.Shortcut(ui.Ctrl, ui.KeyB) || c.Shortcut(ui.Cmd, ui.KeyB) {
			a.lib.sidebarHidden = !a.lib.sidebarHidden
		}
	}

	ui.Row(c).Fill().Padding(8).Gap(8).Background(p.Canvas).Children(func() {
		if a.lib.page == pageSettings {
			a.sidebar(c, p)
			ui.Column(c).Grow(1).FillHeight().Radius(radiusCard).
				Background(p.Elevated).Border(1, p.BorderSubtle).Clip().
				Children(func() {
					a.settingsView(c, p)
				})
		} else if a.lib.sidebarHidden {
			ui.Split(c, &a.lib.splitList, func() {
				a.libraryPane(c, p)
			}, func() {
				a.inspectorPane(c, p)
			}).Fill().Radius(radiusCard).Background(p.Elevated).
				Border(1, p.BorderSubtle).Clip()
		} else {
			ui.Split(c, &a.lib.splitNav, func() {
				a.sidebar(c, p)
			}, func() {
				ui.Row(c).Fill().Padding(0, 0, 0, 8).Children(func() {
					ui.Split(c, &a.lib.splitList, func() {
						a.libraryPane(c, p)
					}, func() {
						a.inspectorPane(c, p)
					}).Fill().Radius(radiusCard).Background(p.Elevated).
						Border(1, p.BorderSubtle).Clip()
				})
			}).Fill()
		}
		a.confirmDialog(c)
	})
}

func (a *App) sidebar(c *ui.Context, p palette) {
	var side ui.Element
	if a.lib.page == pageSettings {
		side = ui.Column(c).Width(224).FillHeight()
	} else {
		side = ui.Column(c).Fill().MinWidth(172)
	}
	side.Radius(radiusCard).Background(p.Panel).Border(1, p.BorderSubtle).Clip()
	side.Children(func() {
		ui.Row(c).Height(40).Padding(0, 12).Gap(8).AlignItems(ui.Center).
			BorderWidth(0, 0, 1, 0).BorderColor(p.BorderSubtle).Children(func() {
			appMark(c, p, 20)
			ui.Text(c, "Quick Input").FontSize(14).Bold().TextColor(p.Text).SingleLine().Grow(1)
		})

		ui.Scroll(c).Grow(1).Padding(8, 8).Gap(2).Children(func() {
			a.sidebarGroup(c, p, nil, "全部", scopeAll, len(a.snippets))
			a.sidebarGroup(c, p, nil, "未分组", scopeUngrouped, a.ungroupedCount)

			ui.Box(c).Height(12)
			sectionHeader(c, p, "分组", "新建分组", func() { a.startAdding("group") })
			if a.lib.addingKind == "group" {
				a.sidebarInput(c, p, &a.lib.addingValue, "分组名称",
					func(v string) error { return a.saveGroup(0, v) },
					func() { a.lib.addingKind, a.lib.addingValue = "", "" })
			}
			if len(a.groups) > 0 {
				a.lib.groupList.Key = func(i int) any { return a.groups[i].ID }
				a.lib.groupList.Label = func(i int) string { return a.groups[i].Name }
				a.lib.groupList.Reorder = a.reorderGroups
				ui.List(c, &a.lib.groupList, len(a.groups), func(i int) {
					g := a.groups[i]
					a.sidebarGroup(c, p, &g, g.Name, scopeGroup, a.groupCounts[g.ID])
				}).Height(float32(len(a.groups) * 34)).Gap(2)
			}

			ui.Box(c).Height(12)
			sectionHeader(c, p, "标签", "新建标签", func() { a.startAdding("tag") })
			if a.lib.addingKind == "tag" {
				a.sidebarInput(c, p, &a.lib.addingValue, "标签名称",
					func(v string) error { return a.saveTag(0, v) },
					func() { a.lib.addingKind, a.lib.addingValue = "", "" })
			}
			if len(a.tags) == 0 {
				ui.Text(c, "暂无标签").FontSize(12).TextColor(p.TextMuted).Padding(4, 8)
			}
			for _, tag := range a.tags {
				tag := tag
				a.sidebarTag(c, p, tag, a.tagCounts[tag.ID])
			}
		})

		ui.Row(c).Height(44).Padding(0, 8).Gap(4).AlignItems(ui.Center).
			BorderWidth(1, 0, 0, 0).BorderColor(p.BorderSubtle).Children(func() {
			settingsBtn := ui.Button(c, "").Grow(1).Height(32).
				Padding(0, 8).Gap(8).Radius(radiusCtrl).Justify(ui.Start).AlignItems(ui.Center).
				Background(ui.Transparent).Border(0, ui.Transparent)
			switch {
			case a.lib.page == pageSettings:
				settingsBtn.Background(p.AccentSoft)
			case settingsBtn.Hovered():
				settingsBtn.Background(p.Hover)
			}
			settingsBtn.Children(func() {
				col := p.TextSecondary
				if a.lib.page == pageSettings {
					col = p.AccentText
				}
				ui.Icon(c, iconSettings).FontSize(15).TextColor(col)
				ui.Text(c, "设置").FontSize(13.5).TextColor(col).SingleLine()
			})
			if settingsBtn.Clicked() {
				if a.lib.page == pageSettings {
					a.lib.page = pageList
					a.lib.err = ""
				} else {
					a.ShowSettings()
				}
			}
			if iconButton(c, p, iconPanel, "唤出面板").Clicked() {
				a.ShowOverlay()
			}
		})
	})
}

func (a *App) sidebarNavRow(c *ui.Context, p palette, key any, glyph *ui.SVG, label string, active bool, count int, renaming bool, onRenameSave func(string) error, onEdit, onDelete, onClick func()) {
	row := ui.Row(c).Height(32).Padding(0, 8).Gap(8).Radius(radiusCtrl).AlignItems(ui.Center)
	if key != nil {
		row.Key(key)
	}
	hovered := row.Hovered()
	switch {
	case active:
		row.Background(p.AccentSoft)
	case hovered:
		row.Background(p.Hover)
	}
	if renaming {
		a.sidebarInput(c, p, &a.lib.renamingValue, "", onRenameSave, func() { a.lib.renamingKind = "" })
		return
	}
	row.Children(func() {
		col := p.TextSecondary
		if active {
			col = p.AccentText
		}
		ui.Icon(c, glyph).FontSize(15).TextColor(col)
		txt := ui.Text(c, label).FontSize(13.5).TextColor(col).SingleLine().Grow(1)
		if active {
			txt.Bold()
		}
		if onEdit != nil && hovered {
			noun := "分组"
			if glyph == iconTag {
				noun = "标签"
			}
			if iconButton(c, p, iconPencil, "重命名"+noun).Size(22, 22).Clicked() {
				onEdit()
			}
			if iconButton(c, p, iconTrash, "删除"+noun).Size(22, 22).Clicked() {
				onDelete()
			}
		} else {
			countText(c, p, count)
		}
	})
	if row.Clicked() {
		onClick()
	}
}

func (a *App) sidebarGroup(c *ui.Context, p palette, group *store.Group, label, scope string, count int) {
	glyph := iconInbox
	var key any
	active := a.lib.page == pageList && a.lib.filter.Scope == scope
	renaming := false
	var onRenameSave func(string) error
	var onEdit, onDelete func()
	if group != nil {
		g := *group
		glyph = iconFolder
		key = g.ID
		active = a.lib.page == pageList && a.lib.filter.Scope == scopeGroup &&
			a.lib.filter.GroupID != nil && *a.lib.filter.GroupID == g.ID
		renaming = a.lib.renamingKind == "group" && a.lib.renamingID == g.ID
		onRenameSave = func(v string) error { return a.saveGroup(g.ID, v) }
		onEdit = func() { a.startRenaming("group", g.ID, g.Name) }
		onDelete = func() {
			a.askDelete("确认删除分组", fmt.Sprintf("「%s」下的预设文本将变为未分组，且不可撤销。", g.Name), "删除分组",
				func() { a.report(a.deleteGroup(g.ID)) })
		}
	}
	a.sidebarNavRow(c, p, key, glyph, label, active, count, renaming, onRenameSave, onEdit, onDelete, func() {
		a.lib.page = pageList
		a.lib.filter.Scope = scope
		a.lib.filter.GroupID = nil
		if group != nil {
			gid := group.ID
			a.lib.filter.GroupID = &gid
		}
	})
}

func (a *App) sidebarTag(c *ui.Context, p palette, tag store.Tag, count int) {
	active := a.lib.page == pageList && slices.Contains(a.lib.filter.TagIDs, tag.ID)
	renaming := a.lib.renamingKind == "tag" && a.lib.renamingID == tag.ID
	a.sidebarNavRow(c, p, tag.ID, iconTag, tag.Name, active, count, renaming,
		func(v string) error { return a.saveTag(tag.ID, v) },
		func() { a.startRenaming("tag", tag.ID, tag.Name) },
		func() {
			a.askDelete("确认删除标签", fmt.Sprintf("「%s」将从所有预设文本中解绑，且不可撤销。", tag.Name), "删除标签",
				func() { a.report(a.deleteTag(tag.ID)) })
		},
		func() {
			a.lib.page = pageList
			a.lib.filter.TagIDs = toggleID(a.lib.filter.TagIDs, tag.ID)
		},
	)
}

func (a *App) startAdding(kind string) {
	a.lib.addingKind, a.lib.addingValue, a.lib.renamingKind = kind, "", ""
}

func (a *App) startRenaming(kind string, id int64, value string) {
	a.lib.renamingKind, a.lib.renamingID, a.lib.renamingValue, a.lib.addingKind = kind, id, value, ""
}

func (a *App) sidebarInput(c *ui.Context, p palette, value *string, placeholder string, save func(string) error, cancel func()) {
	in := ui.TextInput(c, value).AutoFocus().FontSize(13).
		Placeholder(placeholder).Height(30).Radius(radiusCtrl).
		Background(p.Elevated).Border(1, p.Focus)
	in.OnTextKey(func(k ui.TextKey) bool {
		if k.Key == ui.KeyEscape {
			cancel()
			return true
		}
		return false
	})
	if in.Submitted() {
		trimmed := strings.TrimSpace(*value)
		if trimmed == "" {
			cancel()
			return
		}
		if err := save(trimmed); err != nil {
			a.lib.err = err.Error()
			return
		}
		cancel()
		a.lib.err = ""
	}
}

func (a *App) currentScopeLabel() string {
	switch a.lib.filter.Scope {
	case scopeUngrouped:
		return "未分组"
	case scopeGroup:
		if a.lib.filter.GroupID != nil {
			if g, ok := a.groupByID(*a.lib.filter.GroupID); ok {
				return g.Name
			}
		}
	}
	return "全部"
}

func (a *App) libraryPane(c *ui.Context, p palette) {
	items := a.cachedFilter(&a.lib.cache, a.lib.filter, true)
	a.lib.list.Key = func(i int) any { return items[i].ID }
	a.lib.list.Label = func(i int) string { return items[i].Title }
	a.lib.list.Selection = &a.lib.chosen
	a.lib.list.Reorder = func(rows []int, to int) { a.reorderSnippets(items, rows, to) }

	if a.lib.chosen.Len() == 1 {
		chosenID := a.firstChosenID()
		if a.editor != nil {
			if chosenID != a.lib.selectedID && a.editor.id != chosenID {
				if a.editorDirty(a.editor) {
					// Keep highlight aligned with the dirty draft until the user confirms switching.
					target := chosenID
					a.lib.chosen.Clear()
					if a.editor.id != 0 {
						a.lib.chosen.Add(a.editor.id)
					} else if a.lib.selectedID != 0 {
						a.lib.chosen.Add(a.lib.selectedID)
					}
					a.requestDiscardEditor(func() {
						a.lib.selectedID = target
						a.lib.chosen.Clear()
						a.lib.chosen.Add(target)
						a.editor = nil
					})
				} else {
					a.lib.selectedID = chosenID
					a.editor = nil
				}
			}
		} else {
			a.lib.selectedID = chosenID
		}
	}

	ui.Column(c).Fill().Background(p.Elevated).Children(func() {
		ui.Row(c).Height(40).Padding(0, 10).Gap(6).AlignItems(ui.Center).
			BorderWidth(0, 0, 1, 0).BorderColor(p.BorderSubtle).Children(func() {
			toggleLabel := "收起侧栏"
			if a.lib.sidebarHidden {
				toggleLabel = "展开侧栏"
			}
			if iconButton(c, p, iconSidebar, toggleLabel).Size(24, 24).Clicked() {
				a.lib.sidebarHidden = !a.lib.sidebarHidden
			}
			ui.Text(c, a.currentScopeLabel()).FontSize(14).Bold().TextColor(p.Text).SingleLine()
			countText(c, p, len(items))
			ui.Spacer(c)
			// Solid accent budget: keep at most one solid primary button per screen (ui-design-mono 00 §4).
			var newBtn ui.Element
			if a.editor == nil {
				newBtn = primaryButton(c, p, iconPlus, "新建")
			} else {
				newBtn = secondaryButton(c, p, iconPlus, "新建")
			}
			if newBtn.Clicked() {
				a.requestDiscardEditor(func() { a.openEditor(nil) })
			}
		})

		ui.Row(c).Height(40).Padding(0, 12).Gap(8).AlignItems(ui.Center).
			BorderWidth(0, 0, 1, 0).BorderColor(p.BorderSubtle).Children(func() {
			ui.Icon(c, iconSearch).FontSize(14).TextColor(p.TextMuted)
			ui.TextInput(c, &a.lib.filter.Keyword).
				Placeholder("搜索标题或内容").Grow(1).FontSize(13).
				Background(ui.Transparent).Border(0, ui.Transparent).
				Bind(&a.lib.searchHandle)
			if a.lib.filter.Keyword != "" {
				if iconButton(c, p, iconClose, "清除搜索").Size(24, 24).Clicked() {
					a.lib.filter.Keyword = ""
				}
			}
		})

		if len(a.lib.filter.TagIDs) > 0 {
			a.activeTagStrip(c, p)
		}
		if a.lib.err != "" {
			a.errorBar(c, p)
		}
		if a.lib.chosen.Len() > 1 {
			ui.Row(c).Height(32).Padding(0, 12).Gap(6).AlignItems(ui.Center).
				Background(p.AccentSoft).BorderWidth(0, 0, 1, 0).BorderColor(p.BorderSubtle).
				Children(func() {
					ui.Text(c, fmt.Sprintf("已选 %d 项", a.lib.chosen.Len())).
						FontSize(12).Bold().TextColor(p.AccentText).Grow(1)
				})
		}

		ui.List(c, &a.lib.list, len(items), func(i int) {
			a.libraryRow(c, p, items, i)
		}).Grow(1).Padding(8, 8).Children(func() {
			if len(items) == 0 {
				a.libraryEmpty(c, p)
			}
		})
	})
}

func (a *App) activeTagStrip(c *ui.Context, p palette) {
	ui.Row(c).Padding(6, 12).Gap(6).Wrap().AlignItems(ui.Center).
		Background(p.Subtle).BorderWidth(0, 0, 1, 0).BorderColor(p.BorderSubtle).
		Children(func() {
			for _, id := range a.lib.filter.TagIDs {
				tag, ok := a.tagByID(id)
				if !ok {
					continue
				}
				b := ui.Button(c, "").Label("移除标签 "+tag.Name).Height(22).Padding(0, 8).Gap(4).
					Radius(radiusPill).Background(p.AccentSoft).Border(0, ui.Transparent)
				b.Children(func() {
					ui.Text(c, "#"+tag.Name).FontSize(11.5).TextColor(p.AccentText).SingleLine()
					ui.Icon(c, iconClose).FontSize(10).TextColor(p.AccentText)
				})
				if b.Clicked() {
					a.lib.filter.TagIDs = toggleID(a.lib.filter.TagIDs, tag.ID)
				}
			}
		})
}

func (a *App) errorBar(c *ui.Context, p palette) {
	ui.Row(c).Padding(8, 12).Gap(8).AlignItems(ui.Center).Background(p.DangerSoft).
		BorderWidth(0, 0, 1, 0).BorderColor(p.DangerBorder).Children(func() {
		ui.Icon(c, iconAlert).FontSize(14).TextColor(p.Danger)
		ui.Text(c, a.lib.err).FontSize(12).TextColor(p.Danger).Grow(1).Wrap()
		if iconButton(c, p, iconClose, "关闭错误").Size(22, 22).Clicked() {
			a.lib.err = ""
		}
	})
}

func (a *App) libraryRow(c *ui.Context, p palette, items []store.Snippet, i int) {
	sn := items[i]
	m := a.metaFor(sn)
	chosen := a.lib.chosen.Has(sn.ID)
	active := chosen || (a.lib.chosen.Len() == 0 && a.lib.selectedID == sn.ID)
	row := ui.Row(c).Key(sn.ID).Height(56).Padding(0, 12).Gap(8).Radius(radiusCtrl).
		AlignItems(ui.Center)
	hovered := row.Hovered()
	switch {
	case active:
		row.Background(p.AccentSoft)
	case hovered:
		row.Background(p.Hover)
	}
	row.Children(func() {
		ui.Column(c).Grow(1).Justify(ui.Center).Gap(4).Children(func() {
			ui.Row(c).Gap(6).AlignItems(ui.Center).Children(func() {
				title := ui.Text(c, sn.Title).FontSize(13.5).TextColor(p.Text).SingleLine()
				if active {
					title.Bold()
				}
				varBadge(c, p, m.badgeLabel, active)
			})
			ui.Text(c, m.preview).FontSize(12).TextColor(p.TextSecondary).SingleLine()
		})
		if hovered && a.lib.chosen.Len() <= 1 {
			ui.Row(c).Gap(2).Shrink(0).Children(func() {
				if iconButton(c, p, iconPencil, "编辑").Size(24, 24).Clicked() {
					a.requestDiscardEditor(func() { a.openEditor(&sn) })
				}
				if iconButton(c, p, iconTrash, "删除").Size(24, 24).Clicked() {
					a.askDeleteSnippets([]int64{sn.ID})
				}
			})
		} else if sn.GroupName != "" {
			ui.Text(c, sn.GroupName).FontSize(12).TextColor(p.TextMuted).SingleLine().Shrink(0)
		}
	})
	if row.RowDoubleClicked() {
		a.requestDiscardEditor(func() { a.openEditor(&sn) })
	}
}

func (a *App) libraryEmpty(c *ui.Context, p palette) {
	filtered := a.lib.filter.Keyword != "" || a.lib.filter.Scope != scopeAll || len(a.lib.filter.TagIDs) > 0
	ui.Column(c).Fill().Center().Gap(10).Children(func() {
		ui.Icon(c, iconInbox).FontSize(24).TextColor(p.TextMuted)
		if filtered {
			ui.Text(c, "没有匹配的预设文本").FontSize(13).TextColor(p.TextSecondary)
			if secondaryButton(c, p, nil, "清除筛选").Clicked() {
				a.lib.filter = FilterState{Scope: scopeAll}
			}
			return
		}
		ui.Text(c, "暂无预设文本").FontSize(13).TextColor(p.TextSecondary)
		if secondaryButton(c, p, iconPlus, "新建预设文本").Clicked() {
			a.requestDiscardEditor(func() { a.openEditor(nil) })
		}
	})
}

func (a *App) askDelete(title, message, action string, run func()) {
	a.lib.confirm = &confirmState{title: title, message: message, action: action, run: run}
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

func (a *App) confirmDialog(c *ui.Context) {
	cf := a.lib.confirm
	if cf == nil {
		return
	}
	action := cf.action
	if action == "" {
		action = "确定"
	}
	open := true
	switch ui.AlertDialog(c, &open, cf.title, cf.message, "取消", action) {
	case 1:
		a.lib.confirm = nil
		cf.run()
	case ui.AlertDismissed:
		a.lib.confirm = nil
	}
	if !open {
		a.lib.confirm = nil
	}
}
