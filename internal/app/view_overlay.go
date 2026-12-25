package app

import (
	"slices"
	"time"

	"github.com/egoist/mygo/ui"

	"quick-input/internal/store"
)

// OverlayView builds the 580x420 command palette following ui-design-mono v0.4.0,
// switching between search mode and inline variable fill-in mode.
func (a *App) OverlayView(c *ui.Context) {
	_, p := useTheme(c)
	ui.Column(c).Fill().Background(p.Elevated).Radius(radiusCard).
		Border(1, p.BorderDefault).Clip().Children(func() {
		if a.overlay.filling != nil {
			a.overlayFillView(c, p, a.overlay.filling)
			return
		}
		a.overlaySearchView(c, p)
	})
}

func (a *App) overlaySearchView(c *ui.Context, p palette) {
	if a.consumeGroupBrackets() {
		a.resetOverlayCursor()
	}
	items := a.cachedFilter(&a.overlay.cache, a.overlay.filter, a.showUngrouped)
	a.overlay.chosen = min(max(a.overlay.chosen, 0), max(len(items)-1, 0))

	a.overlay.list.Key = func(i int) any { return items[i].ID }
	a.overlay.list.Label = func(i int) string { return items[i].Title }

	a.overlaySearchBar(c, p, items)
	if len(a.groups) > 0 || a.showUngrouped {
		a.overlayScopeBar(c, p)
	}
	if len(a.tags) > 0 {
		a.overlayTagBar(c, p)
	}
	ui.List(c, &a.overlay.list, len(items), func(i int) {
		a.overlayRow(c, p, items, i)
	}).Grow(1).Padding(8, 8).Children(func() {
		if len(items) == 0 {
			a.overlayEmpty(c, p)
		}
	})
	a.overlayFooter(c, p, len(items))
}

func (a *App) consumeGroupBrackets() bool {
	keyword, step := splitBrackets(a.overlay.filter.Keyword)
	if keyword == a.overlay.filter.Keyword {
		return false
	}
	a.overlay.filter.Keyword = keyword
	if step != 0 {
		a.overlay.filter = cycleGroup(a.overlay.filter, groupSteps(a.groups, a.showUngrouped), step)
	}
	return true
}

func (a *App) overlaySearchBar(c *ui.Context, p palette, items []store.Snippet) {
	ui.Row(c).Height(48).Padding(0, 14).Gap(10).AlignItems(ui.Center).
		Background(p.Elevated).BorderWidth(0, 0, 1, 0).BorderColor(p.BorderSubtle).
		Children(func() {
			ui.Icon(c, iconSearch).FontSize(16).TextColor(p.TextMuted)
			in := ui.TextInput(c, &a.overlay.filter.Keyword).
				Grow(1).FontSize(14).Background(ui.Transparent).Border(0, ui.Transparent).
				Placeholder("搜索标题或内容").AutoFocus().Bind(&a.overlay.search)
			in.OnTextKey(func(k ui.TextKey) bool {
				switch {
				case k.Key == ui.KeyUp || k.Key == ui.KeyDown:
					if len(items) == 0 {
						return true
					}
					step := 1
					if k.Key == ui.KeyUp {
						step = -1
					}
					a.overlay.chosen = nextIndex(a.overlay.chosen, len(items), step)
					a.overlay.list.ScrollIntoView(a.overlay.chosen)
					return true
				case k.Key == ui.KeyEscape && a.overlay.filter.Keyword != "":
					k.SetText("")
					a.resetOverlayCursor()
					return true
				}
				return false
			})
			if in.Changed() {
				a.resetOverlayCursor()
			}
			if in.Submitted() {
				a.chooseCurrent(items)
			}
			if a.overlay.filter.Keyword != "" {
				if iconButton(c, p, iconClose, "清除搜索").Clicked() {
					a.overlay.filter.Keyword = ""
					a.resetOverlayCursor()
					a.overlay.search.Focus(c)
				}
			}
		})

	if !a.overlay.search.FocusWithin(c) && c.Shortcut(0, ui.KeyEnter) {
		a.chooseCurrent(items)
	}
	if c.Shortcut(0, ui.KeyEscape) {
		base := a.defaultOverlayScope()
		switch {
		case a.overlay.filter.Keyword != "":
			a.overlay.filter.Keyword = ""
			a.resetOverlayCursor()
		case !sameScope(a.overlay.filter, base) || len(a.overlay.filter.TagIDs) > 0:
			a.overlay.filter = base
			a.resetOverlayCursor()
		default:
			a.HideOverlay()
		}
	}
}

// overlayScopeBar matches the ui-design-mono CapsuleTabs proportions:
// 28px outer rail (8px radius, 2px padding) with 24px thumb (6px radius, 1px outline).
func (a *App) overlayScopeBar(c *ui.Context, p palette) {
	ui.Row(c).Height(38).Padding(0, 12).AlignItems(ui.Center).
		Background(p.Subtle).BorderWidth(0, 0, 1, 0).BorderColor(p.BorderSubtle).
		Children(func() {
			ui.ScrollHorizontal(c).Grow(1).Children(func() {
				ui.Row(c).Height(28).Padding(2).Gap(2).Radius(radiusCtrl).
					Background(p.SwitcherTrack).AlignItems(ui.Center).Children(func() {
					for i := range a.groups {
						g := a.groups[i]
						a.overlayScopeTab(c, p, g.Name, scopeGroup, &g.ID)
					}
					a.overlayScopeTab(c, p, "全部", scopeAll, nil)
					if a.showUngrouped {
						a.overlayScopeTab(c, p, "未分组", scopeUngrouped, nil)
					}
				})
			})
		})
}

func (a *App) overlayScopeTab(c *ui.Context, p palette, label, scope string, id *int64) {
	active := sameScope(a.overlay.filter, FilterState{Scope: scope, GroupID: id})
	tab := ui.Row(c).Height(24).Padding(0, 10).Radius(radiusThumb).AlignItems(ui.Center)
	switch {
	case active:
		thumbBg := p.Elevated
		if p.Dark {
			thumbBg = p.Active
		}
		tab.Background(thumbBg).Border(1, p.SwitcherOutline)
	case tab.Hovered():
		tab.Background(p.Hover)
	}
	tab.Children(func() {
		col := p.TextMuted
		if active {
			col = p.Text
		}
		ui.Text(c, label).FontSize(12.5).TextColor(col).SingleLine()
	})
	if tab.Clicked() {
		a.overlay.filter.Scope = scope
		a.overlay.filter.GroupID = nil
		if scope == scopeGroup && id != nil {
			gid := *id
			a.overlay.filter.GroupID = &gid
		}
		a.resetOverlayCursor()
		a.overlay.search.Focus(c)
	}
}

func (a *App) overlayTagBar(c *ui.Context, p palette) {
	ui.Row(c).Height(32).Padding(0, 12).Gap(6).AlignItems(ui.Center).
		Background(p.Elevated).BorderWidth(0, 0, 1, 0).BorderColor(p.BorderSubtle).
		Children(func() {
			ui.ScrollHorizontal(c).Grow(1).Children(func() {
				ui.Row(c).Gap(6).AlignItems(ui.Center).Children(func() {
					for _, tag := range a.tags {
						tag := tag
						on := slices.Contains(a.overlay.filter.TagIDs, tag.ID)
						if tagPillToggle(c, p, &on, tag.Name, 22, 9, 11.5, p.BorderSubtle).Changed() {
							a.overlay.filter.TagIDs = toggleID(a.overlay.filter.TagIDs, tag.ID)
							a.resetOverlayCursor()
							a.overlay.search.Focus(c)
						}
					}
				})
			})
		})
}

func (a *App) overlayRow(c *ui.Context, p palette, items []store.Snippet, i int) {
	sn := items[i]
	m := a.metaFor(sn)
	row := ui.Row(c).Key(sn.ID).Height(52).Padding(0, 12).Gap(10).Radius(radiusCtrl).
		AlignItems(ui.Center)
	if row.Hovered() && a.overlay.chosen != i {
		a.overlay.chosen = i
		c.Invalidate()
	}
	chosen := a.overlay.chosen == i
	switch {
	case chosen:
		row.Background(p.AccentSoft)
	case row.Hovered():
		row.Background(p.Hover)
	}
	row.Children(func() {
		ui.Column(c).Grow(1).Justify(ui.Center).Gap(3).Children(func() {
			ui.Row(c).Gap(6).AlignItems(ui.Center).Children(func() {
				title := ui.Text(c, sn.Title).FontSize(13.5).TextColor(p.Text).SingleLine()
				if chosen {
					title.Bold()
				}
				varBadge(c, p, m.badgeLabel, chosen)
			})
			ui.Text(c, m.preview).FontSize(12).TextColor(p.TextSecondary).SingleLine()
		})
		ui.Row(c).Gap(8).AlignItems(ui.Center).Shrink(0).Children(func() {
			if m.metaText != "" {
				ui.Text(c, m.metaText).FontSize(11.5).TextColor(p.TextMuted).SingleLine()
			}
			if chosen {
				ui.Icon(c, iconReturn).FontSize(13).TextColor(p.AccentText)
			}
		})
	})
	if row.Clicked() {
		a.chooseSnippet(sn.ID)
	}
}

func (a *App) overlayFooter(c *ui.Context, p palette, count int) {
	ui.Row(c).Height(34).Padding(0, 12).Gap(12).AlignItems(ui.Center).
		Background(p.Panel).BorderWidth(1, 0, 0, 0).BorderColor(p.BorderSubtle).
		Children(func() {
			kbdHint(c, p, "[ ]", "切换分组")
			kbdHint(c, p, "↑↓", "选择")
			kbdHint(c, p, "↵", "粘贴")
			kbdHint(c, p, "Esc", "返回")
			ui.Spacer(c)
			countText(c, p, count)
		})
}

func kbdHint(c *ui.Context, p palette, key, label string) {
	ui.Row(c).Gap(4).AlignItems(ui.Center).Children(func() {
		kbdChip(c, p, key)
		ui.Text(c, label).FontSize(11).TextColor(p.TextMuted).SingleLine()
	})
}

func (a *App) overlayEmpty(c *ui.Context, p palette) {
	filtered := a.overlay.filter.Keyword != "" || a.overlay.filter.Scope != scopeAll || len(a.overlay.filter.TagIDs) > 0
	ui.Column(c).Fill().Center().Gap(10).Children(func() {
		ui.Icon(c, iconInbox).FontSize(22).TextColor(p.TextMuted)
		if filtered {
			if a.overlay.filter.Scope != scopeAll && a.overlay.filter.Keyword != "" {
				allFilter := FilterState{Keyword: a.overlay.filter.Keyword, Scope: scopeAll, TagIDs: a.overlay.filter.TagIDs}
				if hasFilterMatchIndexed(a.snippets, a.meta, allFilter, a.showUngrouped) {
					ui.Text(c, "当前分组无匹配结果").FontSize(13).TextColor(p.TextSecondary)
					if secondaryButton(c, p, iconSearch, "在全部中查看").Clicked() {
						a.overlay.filter.Scope, a.overlay.filter.GroupID = scopeAll, nil
						a.resetOverlayCursor()
						a.overlay.search.Focus(c)
					}
					return
				}
			}
			ui.Text(c, "没有匹配的预设文本").FontSize(13).TextColor(p.TextSecondary)
			if secondaryButton(c, p, nil, "清除筛选").Clicked() {
				a.overlay.filter = FilterState{Scope: scopeAll}
				a.resetOverlayCursor()
				a.overlay.search.Focus(c)
			}
			return
		}
		if !a.showUngrouped && len(a.snippets) > 0 {
			ui.Text(c, "暂无分组预设文本").FontSize(13).TextColor(p.TextSecondary)
			if secondaryButton(c, p, nil, "打开管理窗口").Clicked() {
				a.ShowManager(false)
			}
			return
		}
		ui.Text(c, "暂无预设文本").FontSize(13).TextColor(p.TextSecondary)
		if secondaryButton(c, p, iconPlus, "新建预设文本").Clicked() {
			a.ShowManager(true)
		}
	})
}

func (a *App) chooseCurrent(items []store.Snippet) {
	if len(items) > 0 {
		a.chooseSnippet(items[a.overlay.chosen].ID)
	}
}

func (a *App) overlayFillView(c *ui.Context, p palette, fs *fillState) {
	if fs.focusPending && len(fs.handles) > 0 {
		fs.handles[fs.focusIdx].Focus(c)
		fs.focusPending = false
	}

	ui.Row(c).Height(44).Padding(0, 12).Gap(8).AlignItems(ui.Center).
		Background(p.Panel).BorderWidth(0, 0, 1, 0).BorderColor(p.BorderSubtle).
		Children(func() {
			if iconButton(c, p, iconChevronLeft, "返回列表").Clicked() {
				a.overlay.filling = nil
				a.overlay.search.Focus(c)
			}
			ui.Text(c, fs.snippet.Title).FontSize(14).Bold().TextColor(p.Text).SingleLine().Grow(1)
			infoTip(c, p, "变量填写说明", varFillTooltipLines())
		})

	ui.Scroll(c).Grow(1).Padding(12, 16).Gap(12).Children(func() {
		for i, name := range fs.tmpl.custom {
			i, name := i, name
			empty := fs.values[i] == ""
			ui.Column(c).Gap(4).Children(func() {
				ui.Row(c).Gap(8).AlignItems(ui.Center).Children(func() {
					ui.Text(c, name).FontSize(12.5).Bold().TextColor(p.Text).SingleLine()
					if empty {
						ui.Text(c, "留空").FontSize(11).TextColor(p.Warning).SingleLine()
					}
				})
				border := p.BorderDefault
				if empty {
					border = p.WarningBorder
				}
				in := ui.TextInput(c, &fs.values[i]).
					Height(32).FontSize(13.5).Radius(radiusCtrl).
					Background(p.Elevated).Border(1, border).
					Placeholder("输入" + name).Bind(&fs.handles[i])
				in.OnTextKey(func(k ui.TextKey) bool {
					switch {
					case k.Key == ui.KeyEscape:
						a.overlay.filling = nil
						a.overlay.search.Focus(c)
						return true
					case k.Key == ui.KeyTab:
						step := 1
						if k.Mods&ui.Shift != 0 {
							step = -1
						}
						fs.focusIdx = nextIndex(i, len(fs.handles), step)
						fs.handles[fs.focusIdx].Focus(c)
						return true
					case k.Key == ui.KeyEnter && (k.Mods&(ui.Ctrl|ui.Cmd) != 0):
						a.submitFill()
						return true
					}
					return false
				})
				if in.Submitted() {
					if i < len(fs.handles)-1 {
						fs.focusIdx = i + 1
						fs.handles[fs.focusIdx].Focus(c)
					} else {
						a.submitFill()
					}
				}
			})
		}

		ui.Column(c).Gap(6).Padding(12, 14).Radius(radiusCard).
			Background(p.Subtle).Border(1, p.BorderSubtle).Children(func() {
			ui.Text(c, "实时预览").FontSize(12).Bold().TextColor(p.TextMuted).SingleLine()
			ui.Text(c, fs.tmpl.resolvePreview(fs.snippet.Content, fs.values, time.Now())).
				FontSize(13).TextColor(p.TextSecondary).Wrap()
		})
	})

	ui.Row(c).Height(44).Padding(0, 12).Gap(10).AlignItems(ui.Center).
		Background(p.Panel).BorderWidth(1, 0, 0, 0).BorderColor(p.BorderSubtle).
		Children(func() {
			kbdHint(c, p, "Tab", "切换")
			kbdHint(c, p, "Esc", "返回")
			ui.Spacer(c)
			kbdChip(c, p, "Ctrl+↵")
			if primaryButton(c, p, iconReturn, "粘贴").Clicked() {
				a.submitFill()
			}
		})

	if c.Shortcut(0, ui.KeyEscape) {
		a.overlay.filling = nil
		a.overlay.search.Focus(c)
	}
	if c.Shortcut(ui.Ctrl, ui.KeyEnter) || c.Shortcut(ui.Cmd, ui.KeyEnter) {
		a.submitFill()
	}
}
