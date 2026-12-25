package app

import (
	"fmt"
	"slices"
	"strings"
	"time"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"quick-input/internal/store"
)

// inspectorPane renders the right pane inside the enclosed main workspace.
func (a *App) inspectorPane() {
	ui.Column().Style(styleFill, s.Background(mono.Elevated)).Children(func() {
		ui.Dynamic(func() {
			if ed := a.editor.Get(); ed != nil {
				a.inspectorEditor(ed)
				return
			}
			_ = a.dataVer.Get()
			chosenLen := a.lib.chosen.Len()
			if chosenLen > 1 {
				a.inspectorBatch()
				return
			}
			targetID := a.lib.selectedID.Get()
			if chosenLen == 1 {
				keys := a.lib.chosen.Keys()
				if len(keys) > 0 {
					targetID = keys[0]
				}
			}
			if sn, ok := a.snippetByID(targetID); ok {
				a.inspectorDetail(sn)
				return
			}
			a.inspectorEmpty()
		})
	})
}

func (a *App) inspectorEmpty() {
	ui.Column().Style(styleFill, s.Align(s.Center), s.Justify(s.Center), s.Gap(10)).Children(func() {
		ui.Icon(iconLayers).Style(s.FontSize(24), s.TextColor(mono.TextMuted))
		ui.Text("选择一条预设文本查看详情").Style(s.FontSize(13.5), s.TextColor(mono.TextSecondary))
		secondaryButton(iconPlus, "新建预设文本", func() { a.openEditor(nil) })
	})
}

func (a *App) inspectorBatch() {
	ids := a.chosenIDs()
	ui.Row().Style(
		s.Height(40), s.Padding(0, 16), s.Gap(8), styleRowCenter, styleBorderBottom,
	).Children(func() {
		ui.Icon(iconLayers).Style(s.FontSize(15), s.TextColor(mono.AccentText))
		ui.Text(fmt.Sprintf("批量操作 · %d 项", len(ids))).Style(
			s.FontSize(14), s.FontWeight(s.Bold), s.TextColor(mono.Text), s.Grow(1),
		)
		ghostButton("取消选择", func() { a.lib.chosen.Clear() })
	})
	ui.ScrollView().Style(s.Grow(1), s.Padding(20, 20), s.Gap(16)).Children(func() {
		ui.Column().Style(s.Gap(10), s.Padding(16), styleSubtleCard).Children(func() {
			ui.Text("归属调整").Style(s.FontSize(12), s.FontWeight(s.Bold), s.TextColor(mono.TextMuted))
			ui.Row().Style(s.Wrap(true), s.Gap(8)).Children(func() {
				menuBtn := func(label string, build func(m *ui.Menu)) {
					ui.PopoverMenuButton(label, build).Style(s.Radius(radiusCtrl), s.Height(32), s.Padding(0, 12))
				}
				menuBtn("移入分组", func(m *ui.Menu) {
					m.Item("未分组").OnClick(func() {
						a.report(a.moveSnippets(ids, nil))
					})
					for i := range a.groups {
						g := a.groups[i]
						m.Item(g.Name).OnClick(func() {
							gid := g.ID
							a.report(a.moveSnippets(ids, &gid))
						})
					}
				})
				tagMenu := func(label string, add bool) {
					menuBtn(label, func(m *ui.Menu) {
						for _, tag := range a.tags {
							tag := tag
							m.Item(tag.Name).OnClick(func() {
								if add {
									a.report(a.updateTags(ids, []int64{tag.ID}, nil))
								} else {
									a.report(a.updateTags(ids, nil, []int64{tag.ID}))
								}
							})
						}
					})
				}
				tagMenu("添加标签", true)
				tagMenu("移除标签", false)
			})
		})

		ui.Column().Style(
			s.Gap(8), s.Padding(16), s.Radius(radiusCard),
			s.Background(mono.DangerSoft), s.BorderWidth(1), s.BorderColor(mono.DangerBorder),
		).Children(func() {
			ui.Row().Style(styleRowCenter, s.Gap(8)).Children(func() {
				ui.Text(fmt.Sprintf("删除选中的 %d 条预设文本", len(ids))).Style(
					s.FontSize(13), s.TextColor(mono.Danger), s.Grow(1),
				)
				dangerButton("删除所选", func() { a.askDeleteSnippets(ids) })
			})
		})
	})
}

func (a *App) inspectorDetail(sn store.Snippet) {
	c := ui.Current()
	m := a.metaFor(sn)
	isCopied := func() bool { return a.lib.copiedID.Get() == sn.ID }

	ui.Row().Style(
		s.Height(40), s.Padding(0, 14), s.Gap(6), styleRowCenter, styleBorderBottom,
	).Children(func() {
		groupLabel := sn.GroupName
		if groupLabel == "" {
			groupLabel = "未分组"
		}
		metaBadge(groupLabel).Style(s.NoShrink(true))
		if m.badgeLabel != "" {
			varBadge(m.badgeLabel, false).Style(s.NoShrink(true))
		}
		ui.Spacer()
		actionButtonFn(
			func() *ui.SVG {
				if isCopied() {
					return iconCheck
				}
				return iconCopy
			},
			mono.TextSecondary,
			func() string {
				if isCopied() {
					return "已复制"
				}
				return "复制"
			},
			false, mono.Elevated, mono.Hover, mono.BorderDefault, mono.Text,
			func() {
				// Keep unfilled custom placeholders intact when copying directly from detail view.
				resolved := m.tmpl.resolvePreview(sn.Content, nil, time.Now())
				c.Clipboard().SetText(resolved)
				a.lib.copiedID.Set(sn.ID)
				id := sn.ID
				c.After(1500*time.Millisecond, func() {
					if a.lib.copiedID.Peek() == id {
						a.lib.copiedID.Set(0)
					}
				})
			},
		)
		secondaryButton(iconPencil, "编辑", func() { a.openEditor(&sn) })
		iconButton(iconTrash, "删除所选", func() { a.askDeleteSnippets([]int64{sn.ID}) })
	})

	ui.ScrollView().Style(s.Grow(1), s.Padding(16, 22), s.Gap(12)).Children(func() {
		ui.Text(sn.Title).Style(s.FontSize(16), s.FontWeight(s.Bold), s.TextColor(mono.Text))
		if len(sn.Tags) > 0 {
			ui.Row().Style(s.Wrap(true), s.Gap(6)).Children(func() {
				for _, tag := range sn.Tags {
					metaBadge("#" + tag.Name)
				}
			})
		}

		ui.Column().Style(s.Gap(8), s.Padding(16), styleSubtleCard).Children(func() {
			ui.Row().Style(s.Gap(6), styleRowCenter).Children(func() {
				ui.Text("内容").Style(s.FontSize(12), s.FontWeight(s.Bold), s.TextColor(mono.TextMuted), s.Grow(1))
				infoTip("变量语法", varSyntaxTooltipLines())
			})
			ui.Text(sn.Content).Style(s.FontSize(13.5), s.TextColor(mono.Text))
		})

		if m.tmpl.hasAny {
			a.variablePreviewCard(sn.Content, m.tmpl)
		}
	})
}

func (a *App) variablePreviewCard(raw string, ti templateInfo) {
	ui.Column().Style(
		s.Gap(6), s.Padding(12, 14), s.Radius(radiusCard),
		s.Background(mono.Panel), s.BorderWidth(1), s.BorderColor(mono.BorderSubtle),
	).Children(func() {
		ui.Text("实时预览").Style(s.FontSize(12), s.FontWeight(s.Bold), s.TextColor(mono.TextSecondary))
		ui.Row().Style(s.Wrap(true), s.Gap(6)).Children(func() {
			for _, key := range ti.builtins {
				metaBadge("{{" + key + "}}")
			}
			for _, name := range ti.custom {
				chip("{{"+name+"}}", mono.WarningSoft, mono.WarningBorder, mono.Warning, 11.5, 8, radiusPill, nil)
			}
		})
		ui.Text(ti.resolvePreview(raw, nil, time.Now())).Style(s.FontSize(13), s.TextColor(mono.Text))
	})
}

func (a *App) requestDiscardEditor(next func()) {
	ed := a.editor.Peek()
	if ed == nil || !a.editorDirtyPeek(ed) {
		next()
		return
	}
	a.askDelete("放弃未保存改动", "当前编辑尚未保存，确定放弃吗？", "放弃", next)
}

func (a *App) editorDirtyPeek(draft *editorState) bool {
	return a.editorDirtyValues(draft.id, draft.title.Peek(), draft.content.Peek(), draft.groupID.Peek(), draft.tagIDs.Peek())
}

func (a *App) editorDirtyRead(draft *editorState) bool {
	return a.editorDirtyValues(draft.id, draft.title.Get(), draft.content.Get(), draft.groupID.Get(), draft.tagIDs.Get())
}

func (a *App) editorDirtyValues(id int64, title, content string, groupID *int64, tagIDs []int64) bool {
	if id == 0 {
		return strings.TrimSpace(title) != "" || strings.TrimSpace(content) != ""
	}
	orig, ok := a.snippetByID(id)
	if !ok || title != orig.Title || content != orig.Content {
		return true
	}
	if !equalInt64Ptr(groupID, orig.GroupID) {
		return true
	}
	if len(tagIDs) != len(orig.Tags) {
		return true
	}
	for _, t := range orig.Tags {
		if !slices.Contains(tagIDs, t.ID) {
			return true
		}
	}
	return false
}

func (a *App) inspectorEditor(draft *editorState) {
	dirty := func() bool { return a.editorDirtyRead(draft) }
	closeEditor := func() {
		a.requestDiscardEditor(func() { a.editor.Set(nil) })
	}

	ui.Row().Style(
		s.Height(40), s.Padding(0, 16), s.Gap(8), styleRowCenter, styleBorderBottom,
	).Children(func() {
		title := "新建预设文本"
		if draft.id != 0 {
			title = "编辑预设文本"
		}
		ui.Text(title).Style(s.FontSize(14), s.FontWeight(s.Bold), s.TextColor(mono.Text))
		ui.Show(dirty, func() {
			chip("未保存", mono.WarningSoft, mono.WarningBorder, mono.Warning, 11, 7, radiusPill, nil)
		})
		ui.Spacer()
		iconButton(iconClose, "关闭", closeEditor)
	})

	ui.ScrollView().Style(s.Grow(1), s.Padding(16, 22), s.Gap(12)).Children(func() {
		ui.Field("标题", func() {
			ui.TextInput(draft.title).Placeholder("输入标题").Style(
				s.Height(34), s.FontSize(14), s.Radius(radiusCtrl),
				s.Background(mono.Elevated), s.BorderWidth(1), s.BorderColor(mono.BorderDefault),
			).AutoFocus()
		})

		ui.Box().Style(s.Width(s.Fill)).Children(func() {
			ui.Field("内容", func() {
				ui.TextArea(draft.content).Lines(5, 10).Style(
					s.FontSize(13.5), s.Radius(radiusCtrl),
					s.Background(mono.Elevated), s.BorderWidth(1), s.BorderColor(mono.BorderDefault),
				)
			})
			ui.Row().Style(
				s.Position(s.Absolute), s.Top(0), s.Right(0), s.Gap(4), styleRowCenter,
			).Children(func() {
				infoTip("变量语法", varSyntaxTooltipLines())
			})
		})

		ui.Dynamic(func() {
			raw := draft.content.Get()
			if ti := draft.template(raw); ti.hasAny {
				a.variablePreviewCard(raw, ti)
			}
		})

		ui.Row().Style(s.Wrap(true), s.Gap(12), s.Align(s.Start)).Children(func() {
			ui.Column().Style(s.Gap(6), s.MinWidth(150), s.Width(168)).Children(func() {
				ui.Text("分组").Style(s.FontSize(12), s.FontWeight(s.Bold), s.TextColor(mono.TextMuted))
				a.editorGroupSelect(draft)
			})
			ui.Column().Style(s.Gap(6), s.MinWidth(160), s.Grow(1)).Children(func() {
				ui.Text("标签").Style(s.FontSize(12), s.FontWeight(s.Bold), s.TextColor(mono.TextMuted))
				a.editorTags(draft)
			})
		})
		a.editorNewTag(draft)
	})

	ui.Row().Style(
		s.Height(44), s.Padding(0, 16), s.Gap(8), styleRowCenter,
		s.Background(mono.Panel), styleBorderTop,
	).Children(func() {
		ui.Show(func() bool { return draft.err.Get() != "" }, func() {
			ui.Text(draft.err).Style(s.FontSize(12), s.TextColor(mono.Danger), s.Grow(1))
		}, func() {
			kbdChip("Ctrl+S")
			ui.Spacer()
		})
		ghostButton("取消", closeEditor)
		valid := func() bool {
			return strings.TrimSpace(draft.title.Get()) != "" && strings.TrimSpace(draft.content.Get()) != ""
		}
		primaryButton(nil, "保存", a.saveDraft).Disabled(func() bool { return !valid() })
	})

	ui.Shortcut(0, ui.KeyEscape, closeEditor)
	ui.Shortcut(ui.Ctrl, ui.KeyS, a.saveDraft)
	ui.Shortcut(ui.Cmd, ui.KeyS, a.saveDraft)
}

func (a *App) editorGroupSelect(draft *editorState) {
	initial := "未分组"
	if gid := draft.groupID.Peek(); gid != nil {
		if g, ok := a.groupByID(*gid); ok {
			initial = g.Name
		}
	}
	groupName := ui.NewSignal(initial)
	options := func() []string {
		_ = a.dataVer.Get()
		out := make([]string, 0, len(a.groups)+1)
		out = append(out, "未分组")
		for _, g := range a.groups {
			out = append(out, g.Name)
		}
		return out
	}
	ui.Select(groupName, options).Style(s.Radius(radiusCtrl), s.Height(32)).OnChange(func() {
		name := groupName.Peek()
		if name == "未分组" {
			draft.groupID.Set(nil)
			return
		}
		if i := slices.IndexFunc(a.groups, func(g store.Group) bool { return g.Name == name }); i >= 0 {
			id := a.groups[i].ID
			draft.groupID.Set(&id)
		}
	})
}

func (a *App) editorTags(draft *editorState) {
	ui.Show(func() bool {
		_ = a.dataVer.Get()
		return len(a.tags) > 0
	}, func() {
		ui.Row().Style(s.Wrap(true), s.Gap(6)).Children(func() {
			ui.For(func() []store.Tag {
				_ = a.dataVer.Get()
				return a.tags
			}, func(t store.Tag) int64 { return t.ID }, func(tag store.Tag) {
				tagPillToggle(
					func() bool { return slices.Contains(draft.tagIDs.Get(), tag.ID) },
					tag.Name, 26, 10, 12, mono.BorderDefault,
					func() {
						draft.tagIDs.Set(toggleID(slices.Clone(draft.tagIDs.Peek()), tag.ID))
					},
				)
			})
		})
	}, func() {
		ui.Text("暂无标签").Style(s.FontSize(12), s.TextColor(mono.TextMuted), s.Padding(6, 0))
	})
}

func (a *App) editorNewTag(draft *editorState) {
	ui.Row().Style(s.Gap(8), styleRowCenter).Children(func() {
		ui.TextInput(draft.newTag).
			Placeholder("新建并绑定标签").
			OnSubmit(a.addTagToDraft).
			Style(
				s.Height(32), s.FontSize(13), s.Radius(radiusCtrl),
				s.Background(mono.Elevated), s.BorderWidth(1), s.BorderColor(mono.BorderDefault),
				s.Grow(1),
			)
		secondaryButton(iconPlus, "添加", a.addTagToDraft).Style(s.Height(32))
	})
}

func (a *App) addTagToDraft() {
	draft := a.editor.Peek()
	if draft == nil {
		return
	}
	name := strings.TrimSpace(draft.newTag.Peek())
	if name == "" {
		return
	}
	if i := slices.IndexFunc(a.tags, func(t store.Tag) bool { return strings.EqualFold(t.Name, name) }); i >= 0 {
		cur := slices.Clone(draft.tagIDs.Peek())
		if !slices.Contains(cur, a.tags[i].ID) {
			draft.tagIDs.Set(append(cur, a.tags[i].ID))
		}
		draft.newTag.Set("")
		draft.err.Set("")
		return
	}
	if err := a.saveTag(0, name); err != nil {
		draft.err.Set(err.Error())
		return
	}
	if i := slices.IndexFunc(a.tags, func(t store.Tag) bool { return strings.EqualFold(t.Name, name) }); i >= 0 {
		cur := slices.Clone(draft.tagIDs.Peek())
		if !slices.Contains(cur, a.tags[i].ID) {
			draft.tagIDs.Set(append(cur, a.tags[i].ID))
		}
	}
	draft.newTag.Set("")
	draft.err.Set("")
}

func (a *App) saveDraft() {
	draft := a.editor.Peek()
	if draft == nil {
		return
	}
	title, content := strings.TrimSpace(draft.title.Peek()), strings.TrimSpace(draft.content.Peek())
	if title == "" || content == "" {
		draft.err.Set("标题与内容不能为空")
		return
	}
	if _, err := a.saveSnippet(store.SnippetInput{
		ID:      draft.id,
		Title:   title,
		Content: content,
		GroupID: draft.groupID.Peek(),
		TagIDs:  draft.tagIDs.Peek(),
	}); err != nil {
		draft.err.Set(err.Error())
		return
	}
	a.editor.Set(nil)
	a.lib.err.Set("")
}
