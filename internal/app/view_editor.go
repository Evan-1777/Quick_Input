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
	ui.Column().Style(styleFill, styleEnclosedCard).Children(func() {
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
		})
	})
}

// Keep the outer toolbar full width while limiting the reading and form column.
func documentBody(content func()) {
	ui.ScrollView().Style(s.Grow(1), s.Padding(16, 24, 24, 24)).Children(func() {
		ui.Column().Style(s.Width(s.Fill), s.MaxWidth(640), s.Margin(0, s.AutoMargin), s.Gap(20)).Children(content)
	})
}

func (a *App) inspectorBatch() {
	ids := a.chosenIDs()
	ui.Row().Style(toolbarStyle).Children(func() {
		ui.Text(fmt.Sprintf("已选 %d 项", len(ids))).Style(sectionTitle, s.Grow(1))
		ghostButton("取消选择", a.cancelSelection).Style(s.Height(28), s.FontSize(13))
	})
	ui.List(ids, func(id int64) int64 { return id }, func(id int64, _ ui.ListRow) {
		if sn, ok := a.snippetByID(id); ok {
			ui.Column().Style(s.Height(56), s.Gap(4), s.Justify(s.Center)).Children(func() {
				ui.Text(sn.Title).Style(s.FontSize(14), s.SingleLine(true))
				meta := a.metaFor(sn).metaText
				if meta == "" {
					meta = "未分组"
				}
				ui.Text(meta).Style(captionStyle, s.SingleLine(true))
			})
		}
	}).RowStyle(s.Of(s.Padding(0, 16), s.Background(s.Transparent))).Style(s.Grow(1), s.Padding(0, 8))
	ui.Row().Style(s.Wrap(true), s.Padding(16), s.Gap(8), styleRowCenter).Children(func() {
		menuBtn := func(label string, build func(m *ui.Menu)) {
			ui.PopoverMenuButton(label, build).Style(s.Radius(radiusCtrl), s.Height(32), s.Padding(0, 8), s.FontSize(13), controlStates)
		}
		menuBtn("移入分组", func(m *ui.Menu) {
			m.Item("未分组").OnClick(func() { a.report(a.moveSnippets(ids, nil)) })
			for _, g := range a.groups {
				m.Item(g.Name).OnClick(func() { a.report(a.moveSnippets(ids, &g.ID)) })
			}
		})
		if len(a.tags) > 0 {
			tagMenu := func(label string, add bool) {
				menuBtn(label, func(m *ui.Menu) {
					for _, tag := range a.tags {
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
		}
		ui.Spacer()
		iconButton(iconTrash, "删除所选", func() { a.askDeleteSnippets(ids) }).Style(s.TextColor(mono.Danger))
	})
}

func (a *App) inspectorDetail(sn store.Snippet) {
	c := ui.Current()
	size := c.Size()
	ti := a.metaFor(sn).tmpl
	mode := ui.NewSignal(0)
	copied := func() bool { return a.lib.copiedID.Get() == sn.ID }
	group := sn.GroupName
	if group == "" {
		group = "未分组"
	}

	ui.Row().Style(toolbarStyle).Children(func() {
		ui.Show(func() bool { return size.Get().Width < singlePaneWidth }, func() {
			iconButton(iconChevronLeft, "返回列表", func() { a.lib.detailOpen.Set(false); a.lib.chosen.Clear() })
		})
		ui.Icon(iconFolder).Style(s.FontSize(16), s.TextColor(mono.TextMuted))
		ui.Text(group).Style(captionStyle, s.SingleLine(true), s.Grow(1))
		ui.Show(copied, func() {
			ui.Text("已复制").Style(captionStyle)
		})
		ui.Button("").Label("复制").Tooltip("复制").Style(
			s.Width(28), s.Height(28), s.Padding(0), s.BorderWidth(0), s.Background(s.Transparent), controlStates,
		).OnClick(func() {
			text := sn.Content
			if mode.Peek() == 0 {
				text = ti.resolvePreview(sn.Content, nil, time.Now())
			}
			c.Clipboard().SetText(text)
			a.lib.copiedID.Set(sn.ID)
			c.After(1500*time.Millisecond, func() {
				if a.lib.copiedID.Peek() == sn.ID {
					a.lib.copiedID.Set(0)
				}
			})
		}).Children(func() {
			ui.Icon(func() *ui.SVG {
				if copied() {
					return iconCheck
				}
				return iconCopy
			}).Style(s.FontSize(16))
		})
		iconButton(iconPencil, "编辑", func() { a.openEditor(&sn) })
		iconButton(iconTrash, "删除所选", func() { a.askDeleteSnippets([]int64{sn.ID}) })
	})

	documentBody(func() {
		ui.Column().Style(s.Gap(8)).Children(func() {
			ui.Text(sn.Title).Style(pageTitle).Selectable()
			if len(sn.Tags) > 0 {
				names := make([]string, len(sn.Tags))
				for i, tag := range sn.Tags {
					names[i] = "#" + tag.Name
				}
				expanded := ui.NewSignal(false)
				ui.Row().Style(s.Gap(8), s.Align(s.Start)).Children(func() {
					line := ui.Text(strings.Join(names, "   ")).Style(captionStyle, s.Grow(1),
						s.When(func() bool { return !expanded.Get() }, s.MaxLines(2)))
					cut := line.Truncated()
					ui.Show(func() bool { return expanded.Get() || cut.Get() }, func() {
						iconButton(iconChevronDown, "展开或收起标签", func() { expanded.Set(!expanded.Peek()) }).
							Style(s.When(expanded, s.Rotate(180)))
					})
				})
			}
		})
		if ti.hasAny {
			ui.Row().Style(styleRowCenter, s.Gap(8)).Children(func() {
				segments(mode, "内容视图", 76, "实时预览", "原文")
				ui.Spacer()
				infoTip("变量语法", varSyntaxTooltipLines())
			})
		}
		ui.Show(func() bool { return mode.Get() == 0 && ti.hasAny }, func() {
			templatePreview(ti)
		}, func() {
			ui.Text(sn.Content).Style(readingStyle).Selectable()
		})
	})
}

// Make placeholders distinguishable without a second list of variable names.
func templatePreview(ti templateInfo) {
	now := time.Now()
	ui.RichText(func() {
		for _, token := range ti.tokens {
			switch token.kind {
			case tokenLiteral:
				ui.Text(token.text)
			case tokenBuiltin:
				ui.Text(resolveBuiltin(token.text, now)).Style(s.FontWeight(s.Medium), s.FontFeatures("tnum"))
			case tokenCustom:
				ui.Text("{{"+token.text+"}}").Style(s.Background(mono.AccentSoft), s.TextColor(mono.AccentText), s.FontWeight(s.Medium))
			}
		}
	}).Style(readingStyle).Selectable()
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
	closeEditor := func() { a.requestDiscardEditor(func() { a.editor.Set(nil) }) }
	attempted := ui.NewSignal(false)
	var titleField, contentField ui.Element
	save := func() {
		if a.lib.confirmOpen.Peek() {
			return
		}
		attempted.Set(true)
		switch {
		case strings.TrimSpace(draft.title.Peek()) == "":
			titleField.Focus()
		case strings.TrimSpace(draft.content.Peek()) == "":
			contentField.Focus()
		default:
			a.saveDraft()
		}
	}
	title := "新建预设文本"
	if draft.id != 0 {
		title = "编辑预设文本"
	}
	ui.Row().Style(toolbarStyle).Children(func() {
		ui.Text(title).Style(sectionTitle)
		ui.Show(func() bool { return a.editorDirtyRead(draft) }, func() {
			ui.Text("未保存").Style(captionStyle)
		})
		ui.Spacer()
		ghostButton("取消", closeEditor).Style(s.Height(28), s.FontSize(13))
		primaryButton(nil, "保存", save).Tooltip("保存  Ctrl+S").Style(s.Height(28), s.FontSize(13)).
			Disabled(func() bool {
				return strings.TrimSpace(draft.title.Get()) == "" || strings.TrimSpace(draft.content.Get()) == ""
			})
	})

	ui.Show(func() bool { return draft.err.Get() != "" }, func() {
		ui.Text(draft.err).Style(s.FontSize(13), s.TextColor(mono.Danger), s.Background(mono.DangerSoft), s.Padding(8, 16))
	})
	documentBody(func() {
		validation := func(value *ui.Signal[string], message string) (func(bool), func() string) {
			touched := ui.NewSignal(false)
			return func(in bool) {
					if !in {
						touched.Set(true)
					}
				}, func() string {
					if (attempted.Get() || touched.Get()) && strings.TrimSpace(value.Get()) == "" {
						return message
					}
					return ""
				}
		}
		titleFocus, titleError := validation(draft.title, "请输入标题")
		ui.Field("标题", func() {
			ui.TextInput(draft.title).Style(fieldStyle).AutoFocus().OnFocus(titleFocus).Ref(&titleField)
		}).Error(titleError)

		contentFocus, contentError := validation(draft.content, "请输入内容")
		ui.Box().Style(s.Width(s.Fill)).Children(func() {
			ui.Field("内容", func() {
				ui.TextArea(draft.content).Lines(6, 12).Style(
					s.FontSize(14), s.LineHeight(1.5), s.Radius(radiusCtrl), s.Padding(12),
					s.Background(mono.Subtle), s.BorderWidth(1), s.BorderColor(s.Transparent),
					s.Hover(s.BorderColor(mono.BorderDefault)), s.Focused(s.BorderColor(mono.Focus), s.Background(mono.Elevated)),
				).OnFocus(contentFocus).Ref(&contentField)
			}).Error(contentError)
			ui.Row().Style(s.Position(s.Absolute), s.Top(-6), s.Right(0), styleRowCenter).Children(func() {
				infoTip("变量语法", varSyntaxTooltipLines())
			})
		})

		ui.Field("分组", func() { a.editorGroupSelect(draft) })
		ui.Column().Style(s.Gap(8)).Children(func() {
			ui.Text("标签").Style(s.FontSize(14), s.FontWeight(s.Medium))
			a.editorTags(draft)
			a.editorNewTag(draft)
		})
		ui.Dynamic(func() {
			if ti := draft.template(draft.content.Get()); ti.hasAny {
				ui.Column().Style(s.Gap(8)).Children(func() {
					ui.Text("实时预览").Style(sectionTitle)
					templatePreview(ti)
				})
			}
		})
	})
	ui.Shortcut(0, ui.KeyEscape, closeEditor)
	ui.Shortcut(ui.Ctrl, ui.KeyS, save)
	ui.Shortcut(ui.Cmd, ui.KeyS, save)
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
		ui.Row().Style(s.Wrap(true), s.Gap(8)).Children(func() {
			ui.For(func() []store.Tag {
				_ = a.dataVer.Get()
				return a.tags
			}, func(t store.Tag) int64 { return t.ID }, func(tag store.Tag) {
				tagPillToggle(
					func() bool { return slices.Contains(draft.tagIDs.Get(), tag.ID) },
					tag.Name, 28, 12, 13, s.Transparent,
					func() {
						draft.tagIDs.Set(toggleID(slices.Clone(draft.tagIDs.Peek()), tag.ID))
					},
				)
			})
		})
	})
}

func (a *App) editorNewTag(draft *editorState) {
	ui.Row().Style(s.Gap(8), styleRowCenter).Children(func() {
		ui.TextInput(draft.newTag).
			Placeholder("新标签").
			OnSubmit(a.addTagToDraft).
			Style(fieldStyle, s.Grow(1))
		iconButton(iconPlus, "添加标签", a.addTagToDraft).Style(s.Width(32), s.Height(32)).
			Disabled(func() bool { return strings.TrimSpace(draft.newTag.Get()) == "" })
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
	ui.Current().Toast("已保存")
}
