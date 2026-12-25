package app

import (
	"fmt"
	"slices"
	"strings"
	"time"

	"github.com/egoist/mygo"
	"github.com/egoist/mygo/ui"

	"quick-input/internal/store"
)

// inspectorPane renders the right pane inside the enclosed main workspace.
func (a *App) inspectorPane(c *ui.Context, p palette) {
	ui.Column(c).Fill().Background(p.Elevated).Children(func() {
		if a.editor != nil {
			a.inspectorEditor(c, p, a.editor)
			return
		}
		if a.lib.chosen.Len() > 1 {
			a.inspectorBatch(c, p)
			return
		}
		targetID := a.lib.selectedID
		if a.lib.chosen.Len() == 1 {
			targetID = a.firstChosenID()
		}
		if sn, ok := a.snippetByID(targetID); ok {
			a.inspectorDetail(c, p, sn)
			return
		}
		a.inspectorEmpty(c, p)
	})
}

func (a *App) inspectorEmpty(c *ui.Context, p palette) {
	ui.Column(c).Fill().Center().Gap(10).Children(func() {
		ui.Icon(c, iconLayers).FontSize(24).TextColor(p.TextMuted)
		ui.Text(c, "选择一条预设文本查看详情").FontSize(13.5).TextColor(p.TextSecondary)
		if secondaryButton(c, p, iconPlus, "新建预设文本").Clicked() {
			a.openEditor(nil)
		}
	})
}

func (a *App) inspectorBatch(c *ui.Context, p palette) {
	ids := a.chosenIDs()
	ui.Row(c).Height(40).Padding(0, 16).Gap(8).AlignItems(ui.Center).
		BorderWidth(0, 0, 1, 0).BorderColor(p.BorderSubtle).Children(func() {
		ui.Icon(c, iconLayers).FontSize(15).TextColor(p.AccentText)
		ui.Text(c, fmt.Sprintf("批量操作 · %d 项", len(ids))).FontSize(14).Bold().TextColor(p.Text).Grow(1)
		if ghostButton(c, p, "取消选择").Clicked() {
			a.lib.chosen.Clear()
		}
	})
	ui.Scroll(c).Grow(1).Padding(20, 20).Gap(16).Children(func() {
		ui.Column(c).Gap(10).Padding(16).Radius(radiusCard).
			Background(p.Subtle).Border(1, p.BorderSubtle).Children(func() {
			ui.Text(c, "归属调整").FontSize(12).Bold().TextColor(p.TextMuted)
			ui.Row(c).Wrap().Gap(8).Children(func() {
				menuBtn := func(label string, build func(m *ui.Menu)) {
					ui.PopoverMenuButton(c, label, build).Radius(radiusCtrl).Height(32).Padding(0, 12)
				}
				menuBtn("移入分组", func(m *ui.Menu) {
					if m.Item("未分组").Chosen() {
						a.report(a.moveSnippets(ids, nil))
					}
					for i := range a.groups {
						g := a.groups[i]
						if m.Item(g.Name).Chosen() {
							a.report(a.moveSnippets(ids, &g.ID))
						}
					}
				})
				tagMenu := func(label string, add bool) {
					menuBtn(label, func(m *ui.Menu) {
						for _, tag := range a.tags {
							tag := tag
							if m.Item(tag.Name).Chosen() {
								if add {
									a.report(a.updateTags(ids, []int64{tag.ID}, nil))
								} else {
									a.report(a.updateTags(ids, nil, []int64{tag.ID}))
								}
							}
						}
					})
				}
				tagMenu("添加标签", true)
				tagMenu("移除标签", false)
			})
		})

		ui.Column(c).Gap(8).Padding(16).Radius(radiusCard).
			Background(p.DangerSoft).Border(1, p.DangerBorder).Children(func() {
			ui.Row(c).AlignItems(ui.Center).Gap(8).Children(func() {
				ui.Text(c, fmt.Sprintf("删除选中的 %d 条预设文本", len(ids))).
					FontSize(13).TextColor(p.Danger).Grow(1)
				if dangerButton(c, p, "删除所选").Clicked() {
					a.askDeleteSnippets(ids)
				}
			})
		})
	})
}

func (a *App) inspectorDetail(c *ui.Context, p palette, sn store.Snippet) {
	m := a.metaFor(sn)
	copied := a.lib.copiedID == sn.ID && time.Now().Before(a.lib.copiedUntil)

	ui.Row(c).Height(40).Padding(0, 14).Gap(6).AlignItems(ui.Center).
		BorderWidth(0, 0, 1, 0).BorderColor(p.BorderSubtle).Children(func() {
		groupLabel := sn.GroupName
		if groupLabel == "" {
			groupLabel = "未分组"
		}
		metaBadge(c, p, groupLabel).Shrink(0)
		if m.badgeLabel != "" {
			varBadge(c, p, m.badgeLabel, false).Shrink(0)
		}
		ui.Spacer(c)
		copyLabel, copyIcon := "复制", iconCopy
		if copied {
			copyLabel, copyIcon = "已复制", iconCheck
		}
		if secondaryButton(c, p, copyIcon, copyLabel).Clicked() {
			// Keep unfilled custom placeholders intact when copying directly from detail view.
			resolved := m.tmpl.resolvePreview(sn.Content, nil, time.Now())
			c.Services().WriteClipboard(resolved)
			a.markCopied(sn.ID)
		}
		if secondaryButton(c, p, iconPencil, "编辑").Clicked() {
			a.openEditor(&sn)
		}
		if iconButton(c, p, iconTrash, "删除所选").Clicked() {
			a.askDeleteSnippets([]int64{sn.ID})
		}
	})

	ui.Scroll(c).Grow(1).Padding(16, 22).Gap(12).Children(func() {
		ui.Text(c, sn.Title).FontSize(16).Bold().TextColor(p.Text).Wrap()
		if len(sn.Tags) > 0 {
			ui.Row(c).Wrap().Gap(6).Children(func() {
				for _, tag := range sn.Tags {
					metaBadge(c, p, "#"+tag.Name)
				}
			})
		}

		ui.Column(c).Gap(8).Padding(16).Radius(radiusCard).
			Background(p.Subtle).Border(1, p.BorderSubtle).Children(func() {
			ui.Row(c).Gap(6).AlignItems(ui.Center).Children(func() {
				ui.Text(c, "内容").FontSize(12).Bold().TextColor(p.TextMuted).Grow(1)
				infoTip(c, p, "变量语法", varSyntaxTooltipLines())
			})
			ui.Text(c, sn.Content).FontSize(13.5).TextColor(p.Text).Wrap()
		})

		if m.tmpl.hasAny {
			a.variablePreviewCard(c, p, sn.Content, m.tmpl)
		}
	})
}

func (a *App) markCopied(id int64) {
	until := time.Now().Add(1500 * time.Millisecond)
	a.lib.copiedID, a.lib.copiedUntil = id, until
	if a.manager == nil {
		return
	}
	win := a.manager
	time.AfterFunc(1550*time.Millisecond, func() {
		mygo.RunOnMain(func() {
			if a.lib.copiedID == id && !time.Now().Before(a.lib.copiedUntil) {
				a.lib.copiedID = 0
				win.Invalidate()
			}
		})
	})
}

func (a *App) variablePreviewCard(c *ui.Context, p palette, raw string, ti templateInfo) {
	ui.Column(c).Gap(6).Padding(12, 14).Radius(radiusCard).
		Background(p.Panel).Border(1, p.BorderSubtle).Children(func() {
		ui.Text(c, "实时预览").FontSize(12).Bold().TextColor(p.TextSecondary)
		ui.Row(c).Wrap().Gap(6).Children(func() {
			for _, key := range ti.builtins {
				metaBadge(c, p, "{{"+key+"}}")
			}
			for _, name := range ti.custom {
				chip(c, "{{"+name+"}}", p.WarningSoft, p.WarningBorder, p.Warning, 11.5, 8, radiusPill, nil)
			}
		})
		ui.Text(c, ti.resolvePreview(raw, nil, time.Now())).
			FontSize(13).TextColor(p.Text).Wrap()
	})
}

func (a *App) requestDiscardEditor(next func()) {
	if a.editor == nil || !a.editorDirty(a.editor) {
		next()
		return
	}
	a.lib.confirm = &confirmState{
		title:   "放弃未保存改动",
		message: "当前编辑尚未保存，确定放弃吗？",
		action:  "放弃",
		run:     next,
	}
}

func (a *App) editorDirty(draft *editorState) bool {
	if draft.id == 0 {
		return strings.TrimSpace(draft.title) != "" || strings.TrimSpace(draft.content) != ""
	}
	orig, ok := a.snippetByID(draft.id)
	if !ok || draft.title != orig.Title || draft.content != orig.Content {
		return true
	}
	if (draft.groupID == nil) != (orig.GroupID == nil) || (draft.groupID != nil && *draft.groupID != *orig.GroupID) {
		return true
	}
	if len(draft.tagIDs) != len(orig.Tags) {
		return true
	}
	for _, t := range orig.Tags {
		if !slices.Contains(draft.tagIDs, t.ID) {
			return true
		}
	}
	return false
}

func (a *App) inspectorEditor(c *ui.Context, p palette, draft *editorState) {
	dirty := a.editorDirty(draft)
	closeEditor := func() {
		a.requestDiscardEditor(func() { a.editor = nil })
	}

	ui.Row(c).Height(40).Padding(0, 16).Gap(8).AlignItems(ui.Center).
		BorderWidth(0, 0, 1, 0).BorderColor(p.BorderSubtle).Children(func() {
		title := "新建预设文本"
		if draft.id != 0 {
			title = "编辑预设文本"
		}
		ui.Text(c, title).FontSize(14).Bold().TextColor(p.Text)
		if dirty {
			chip(c, "未保存", p.WarningSoft, p.WarningBorder, p.Warning, 11, 7, radiusPill, nil)
		}
		ui.Spacer(c)
		if iconButton(c, p, iconClose, "关闭").Clicked() {
			closeEditor()
		}
	})

	ui.Scroll(c).Grow(1).Padding(16, 22).Gap(12).Children(func() {
		ui.Field(c, "标题", func() {
			ui.TextInput(c, &draft.title).AutoFocus().Placeholder("输入标题").
				Height(34).FontSize(14).Radius(radiusCtrl).
				Background(p.Elevated).Border(1, p.BorderDefault)
		})

		ui.Box(c).FillWidth().Children(func() {
			ui.Field(c, "内容", func() {
				ui.TextArea(c, &draft.content).Lines(5, 10).FontSize(13.5).
					Radius(radiusCtrl).Background(p.Elevated).Border(1, p.BorderDefault)
			})
			ui.Row(c).Absolute().Top(0).Right(0).Gap(4).AlignItems(ui.Center).Children(func() {
				infoTip(c, p, "变量语法", varSyntaxTooltipLines())
			})
		})

		if ti := draft.template(); ti.hasAny {
			a.variablePreviewCard(c, p, draft.content, ti)
		}

		ui.Row(c).Wrap().Gap(12).AlignItems(ui.Start).Children(func() {
			ui.Column(c).Gap(6).MinWidth(150).Width(168).Children(func() {
				ui.Text(c, "分组").FontSize(12).Bold().TextColor(p.TextMuted)
				a.editorGroupSelect(c, draft)
			})
			ui.Column(c).Gap(6).MinWidth(160).Grow(1).Children(func() {
				ui.Text(c, "标签").FontSize(12).Bold().TextColor(p.TextMuted)
				a.editorTags(c, p, draft)
			})
		})
		a.editorNewTag(c, p, draft)
	})

	ui.Row(c).Height(44).Padding(0, 16).Gap(8).AlignItems(ui.Center).
		Background(p.Panel).BorderWidth(1, 0, 0, 0).BorderColor(p.BorderSubtle).
		Children(func() {
			if draft.err != "" {
				ui.Text(c, draft.err).FontSize(12).TextColor(p.Danger).Grow(1).Wrap()
			} else {
				kbdChip(c, p, "Ctrl+S")
				ui.Spacer(c)
			}
			if ghostButton(c, p, "取消").Clicked() {
				closeEditor()
			}
			valid := strings.TrimSpace(draft.title) != "" && strings.TrimSpace(draft.content) != ""
			if primaryButton(c, p, nil, "保存").Disabled(!valid).Clicked() {
				a.saveDraft()
			}
		})

	if c.Shortcut(0, ui.KeyEscape) {
		closeEditor()
	}
	if c.Shortcut(ui.Ctrl, ui.KeyS) || c.Shortcut(ui.Cmd, ui.KeyS) {
		a.saveDraft()
	}
}

func (a *App) editorGroupSelect(c *ui.Context, draft *editorState) {
	name := "未分组"
	if draft.groupID != nil {
		if g, ok := a.groupByID(*draft.groupID); ok {
			name = g.Name
		}
	}
	options := make([]string, 0, len(a.groups)+1)
	options = append(options, "未分组")
	for _, g := range a.groups {
		options = append(options, g.Name)
	}
	if ui.Select(c, &name, options).Radius(radiusCtrl).Height(32).Changed() {
		if name == "未分组" {
			draft.groupID = nil
			return
		}
		if i := slices.IndexFunc(a.groups, func(g store.Group) bool { return g.Name == name }); i >= 0 {
			id := a.groups[i].ID
			draft.groupID = &id
		}
	}
}

func (a *App) editorTags(c *ui.Context, p palette, draft *editorState) {
	if len(a.tags) == 0 {
		ui.Text(c, "暂无标签").FontSize(12).TextColor(p.TextMuted).Padding(6, 0)
		return
	}
	ui.Row(c).Wrap().Gap(6).Children(func() {
		for _, tag := range a.tags {
			tag := tag
			on := slices.Contains(draft.tagIDs, tag.ID)
			if tagPillToggle(c, p, &on, tag.Name, 26, 10, 12, p.BorderDefault).Changed() {
				draft.tagIDs = toggleID(draft.tagIDs, tag.ID)
			}
		}
	})
}

func (a *App) editorNewTag(c *ui.Context, p palette, draft *editorState) {
	ui.Row(c).Gap(8).AlignItems(ui.Center).Children(func() {
		in := ui.TextInput(c, &draft.newTag).Placeholder("新建并绑定标签").
			Height(32).FontSize(13).Radius(radiusCtrl).
			Background(p.Elevated).Border(1, p.BorderDefault).Grow(1)
		if in.Submitted() {
			a.addTagToDraft()
		}
		if secondaryButton(c, p, iconPlus, "添加").Height(32).Clicked() {
			a.addTagToDraft()
		}
	})
}

func (a *App) addTagToDraft() {
	draft := a.editor
	if draft == nil {
		return
	}
	name := strings.TrimSpace(draft.newTag)
	if name == "" {
		return
	}
	if i := slices.IndexFunc(a.tags, func(t store.Tag) bool { return strings.EqualFold(t.Name, name) }); i >= 0 {
		if !slices.Contains(draft.tagIDs, a.tags[i].ID) {
			draft.tagIDs = append(draft.tagIDs, a.tags[i].ID)
		}
		draft.newTag, draft.err = "", ""
		return
	}
	if err := a.saveTag(0, name); err != nil {
		draft.err = err.Error()
		return
	}
	if i := slices.IndexFunc(a.tags, func(t store.Tag) bool { return strings.EqualFold(t.Name, name) }); i >= 0 {
		draft.tagIDs = append(draft.tagIDs, a.tags[i].ID)
	}
	draft.newTag, draft.err = "", ""
}

func (a *App) saveDraft() {
	draft := a.editor
	if draft == nil {
		return
	}
	title, content := strings.TrimSpace(draft.title), strings.TrimSpace(draft.content)
	if title == "" || content == "" {
		draft.err = "标题与内容不能为空"
		return
	}
	if _, err := a.saveSnippet(store.SnippetInput{
		ID:      draft.id,
		Title:   title,
		Content: content,
		GroupID: draft.groupID,
		TagIDs:  draft.tagIDs,
	}); err != nil {
		draft.err = err.Error()
		return
	}
	a.editor = nil
	a.lib.err = ""
}
