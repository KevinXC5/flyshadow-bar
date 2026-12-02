package ui

import (
	"context"
	"fmt"
	"net"
	"strings"
	"time"

	"github.com/egoist/mygo/ui"

	"github.com/KevinXC5/flyshadow-bar/internal/config"
)

var quickMatchTypes = []struct {
	code  int
	label string
}{
	{config.MatchDomainSuffix, "后缀"},
	{config.MatchDomainExact, "完全"},
	{config.MatchDomainKeyword, "关键词"},
	{config.MatchCIDR4, "CIDR"},
	{config.MatchProcessName, "进程"},
}

func (vm *viewModel) renderRulesView(c *ui.Context, p palette) {
	snap := vm.snap

	// 1. 顶部极速添加 / 编辑自定义规则卡片
	applySmartisanCard(ui.Column(c).Padding(10, 12).Gap(8), p, 11.5).Children(func() {
		// 第一行：输入框 + 标签 + 提交/取消按钮（严格等高 28px）
		ui.Row(c).AlignItems(ui.Center).Gap(6).Children(func() {
			inp := applySmartisanInput(ui.TextInput(c.Key("rule-domain-input"), &vm.ruleDomainDraft).
				Grow(1).Placeholder("域名、IP/CIDR 或进程名"), p)
			applySmartisanInput(ui.TextInput(c.Key("rule-label-input"), &vm.ruleLabelDraft).
				Width(76).Placeholder("分组"), p)

			submitIcon := svgPlus
			submitTip := "添加"
			if vm.editingRuleID > 0 {
				submitIcon = svgCheck
				submitTip = "保存"
			}
			hasDraft := strings.TrimSpace(vm.ruleDomainDraft) != "" || vm.editingRuleID > 0
			submitClicked := renderToolbarIconBtn(c, p, "rule-submit", submitTip, submitTip, submitIcon, hasDraft, p.accent, p.accentSoft, p.borderStrong, false)
			if submitClicked || inp.Submitted() {
				vm.submitRuleDraft()
			}
			if vm.editingRuleID > 0 {
				if renderToolbarIconBtn(c, p, "rule-cancel-edit", "取消", "取消编辑", svgClose, false, p.text, p.cardHover, p.border, false) {
					vm.resetRuleDraft()
				}
			}
		})

		// 第二行：匹配类型快捷选择 + 动作三选一（拟物微凸/按下锁定芯片）
		ui.Row(c).AlignItems(ui.Center).Gap(6).Children(func() {
			ui.Row(c).Gap(4).AlignItems(ui.Center).Children(func() {
				for _, mt := range quickMatchTypes {
					if renderSelectableChip(c, p, fmt.Sprintf("rm-%d", mt.code), mt.label, mt.label, "", vm.ruleMatchDraft == mt.code, p.accent, p.accentSoft, 6) {
						vm.ruleMatchDraft = mt.code
					}
				}
			})

			ui.Spacer(c)

			// 动作三选一（代理 / 直连 / 拒绝）
			actions := []struct {
				code  int
				label string
				fg    ui.Color
				bg    ui.Color
			}{
				{2, "代理", p.accent, p.accentSoft},
				{0, "直连", p.success, p.successSoft},
				{1, "拒绝", p.danger, p.dangerSoft},
			}
			ui.Row(c).Gap(4).AlignItems(ui.Center).Children(func() {
				for _, act := range actions {
					if renderSelectableChip(c, p, fmt.Sprintf("ra-%d", act.code), act.label, act.label, "", vm.ruleActionDraft == act.code, act.fg, act.bg, 6) {
						vm.ruleActionDraft = act.code
					}
				}
			})
		})
	})

	// 2. 搜索与动作过滤栏
	ui.Row(c).AlignItems(ui.Center).Gap(6).Children(func() {
		applySmartisanInput(ui.SearchField(c.Key("rule-search"), &vm.ruleSearchQuery).Grow(1).Placeholder("搜索规则…"), p)

		filters := []struct {
			code  int
			label string
		}{
			{-1, "全部"},
			{2, "代理"},
			{0, "直连"},
			{1, "拒绝"},
		}
		for _, f := range filters {
			selected := vm.ruleFilterAction == f.code
			btn := ui.Button(c.Key(fmt.Sprintf("rf-%d", f.code)), f.label).Height(smartisanControlHeight).Padding(0, 8).Radius(7.5).Cursor(ui.CursorPointer)
			if selected {
				applySmartisanPressed(btn, p, 7.5, p.borderStrong, btn.Hovered())
				btn.TextColor(p.accent)
			} else {
				applySmartisanButton(btn, p, 7.5, btn.Hovered())
			}
			if btn.Clicked() {
				vm.ruleFilterAction = f.code
			}
		}

		if snap.HasCloudAuth {
			syncBtn := ui.Box(c.Key("rules-sync")).Size(smartisanControlHeight, smartisanControlHeight).Center().
				Label("同步云端规则").Tooltip("同步云端规则")
			if snap.Syncing {
				applySmartisanPressed(syncBtn, p, 7.5, p.borderStrong, false)
			} else {
				syncBtn.Cursor(ui.CursorPointer)
				applySmartisanButton(syncBtn, p, 7.5, syncBtn.Hovered())
			}
			syncBtn.Children(func() {
				if snap.Syncing {
					ui.Spinner(c).Size(13, 13)
				} else {
					ui.Icon(c, svgRefresh).Size(14, 14).TextColor(p.textSecondary)
				}
			})
			if !snap.Syncing && syncBtn.Clicked() {
				vm.runAsync(func() error {
					ctx, cancel := context.WithTimeout(context.Background(), 20*time.Second)
					defer cancel()
					_, err := vm.app.eng.SyncCustomRules(ctx)
					return err
				}, "云端规则已同步")
			}
		}
	})

	// 3. 若有多个规则分组标签，显示拟物分组启停药丸栏
	if len(snap.RuleLabels) > 1 {
		activeSet := make(map[string]bool, len(snap.ActiveRuleLabels))
		for _, l := range snap.ActiveRuleLabels {
			activeSet[l] = true
		}
		ui.Row(c).AlignItems(ui.Center).Gap(5).Children(func() {
			ui.Text(c, "分组:").FontSize(11).TextColor(p.textMuted)
			for _, lbl := range snap.RuleLabels {
				isOn := activeSet[lbl]
				name := lbl
				if lbl == config.DefaultRuleActiveSentinel {
					name = "默认"
				}
				if renderSelectableChip(c, p, "rlbl-"+lbl, name, name, "切换分组", isOn, p.accent, p.accentSoft, 99) {
					targetLbl := lbl
					next := !isOn
					vm.runAsync(func() error {
						return vm.app.eng.SetRuleLabelActive(targetLbl, next)
					}, fmt.Sprintf("分组「%s」已%s", name, toggleWord(next)))
				}
			}
		})
	}

	filtered := vm.filteredRules()
	ui.Row(c).AlignItems(ui.Center).Padding(0, 4).Children(func() {
		if p.smartisan {
			ui.Text(c, "规则列表").FontSize(11).FontWeight(500).TextColor(p.textMuted).NoWrap()
			ui.Spacer(c)
		}
		summary := fmt.Sprintf("自定义 %d 条 · 生效 %d 条", len(snap.CustomRules), snap.RuleCount)
		if len(filtered) != len(snap.CustomRules) {
			summary = fmt.Sprintf("显示 %d / %d 条 · 生效 %d 条", len(filtered), len(snap.CustomRules), snap.RuleCount)
		}
		ui.Text(c, summary).FontSize(10.5).FontFeatures("tnum").TextColor(p.textMuted)
	})

	// 4. 拟物风整块圆角分组规则卡片 + 内部细线；简约风独立卡片
	ui.Scroll(c.Key("rules-scroll")).Grow(1).Margin(0, -10, 0, 0).Children(func() {
		if !p.smartisan {
			ui.Column(c).Gap(5).Padding(0, 10, 6, 0).Children(func() {
				if len(filtered) == 0 {
					emptyText := "无匹配规则"
					if len(snap.CustomRules) == 0 {
						emptyText = "暂无自定义规则"
					}
					ui.Column(c).Padding(28, 16).Center().Children(func() {
						ui.Text(c, emptyText).FontSize(12.5).TextColor(p.textMuted)
					})
					return
				}
				for _, rule := range filtered {
					vm.renderRuleRow(c, p, rule)
				}
			})
			return
		}
		ui.Column(c).Padding(0, 10, 6, 0).Children(func() {
			if len(filtered) == 0 {
				emptyText := "无匹配规则"
				if len(snap.CustomRules) == 0 {
					emptyText = "暂无自定义规则"
				}
				applySmartisanCard(ui.Column(c).Padding(28, 16).Center(), p, 12).Children(func() {
					ui.Text(c, emptyText).FontSize(12.5).TextColor(p.textMuted)
				})
				return
			}
			applySmartisanCard(ui.Column(c).Clip(), p, 12).Children(func() {
				for i, rule := range filtered {
					if i > 0 {
						ui.Box(c).Padding(0, 12).Children(func() {
							renderSmartisanDivider(c, p)
						})
					}
					vm.renderRuleRow(c, p, rule)
				}
			})
		})
	})
}

func (vm *viewModel) renderRuleRow(c *ui.Context, p palette, rule config.DomainRule) {
	enabled := rule.IsEnabled()
	row := ui.Row(c.Key(fmt.Sprintf("rule-%d", rule.ID))).AlignItems(ui.Center).Gap(8)
	if p.smartisan {
		row.Padding(8, 11)
		if vm.editingRuleID == rule.ID {
			row.Background(p.cardSelected)
		} else if row.Hovered() {
			row.Background(p.cardHover)
		}
	} else {
		bg := p.card
		bdr := p.border
		if vm.editingRuleID == rule.ID {
			bg = p.cardSelected
			bdr = p.borderStrong
		}
		row.Padding(7, 10).Radius(10).Background(bg).Border(1, bdr)
	}
	if !enabled {
		row.Opacity(0.58)
	}

	row.Children(func() {
		swVal := enabled
		if renderSmartisanSwitch(c, p, "sw", rule.Domain, "", &swVal, false).Changed() {
			id := rule.ID
			vm.runAsync(func() error {
				_, err := vm.app.eng.ToggleCustomRule(id)
				return err
			}, "")
		}

		ui.Column(c).Grow(1).MinWidth(0).Gap(2.5).Children(func() {
			ui.Row(c).AlignItems(ui.Center).Gap(6).Children(func() {
				ui.Text(c, rule.Domain).Grow(1).FontSize(12.5).Bold().TextColor(p.text).Ellipsis("…")
			})
			ui.Row(c).AlignItems(ui.Center).Gap(5).Children(func() {
				renderMiniTag(c, p, config.RuleMatchingLabel(rule.Matching), p.textSecondary, p.pillBg)
				if strings.TrimSpace(rule.Label) != "" {
					renderMiniTag(c, p, "#"+rule.Label, p.accent, p.accentSoft)
				}
			})
		})

		actFg, actBg := ruleActionColors(rule.ProxyType, p)
		renderPill(c, p, config.RuleActionLabel(rule.ProxyType), actFg, actBg)

		if renderMiniIconBtn(c, p, "edit", "编辑", "编辑规则", svgEdit, 24, 13, vm.editingRuleID == rule.ID, false) {
			vm.editingRuleID = rule.ID
			vm.ruleDomainDraft = rule.Domain
			vm.ruleMatchDraft = rule.Matching
			vm.ruleActionDraft = rule.ProxyType
			vm.ruleLabelDraft = rule.Label
		}

		if renderMiniIconBtn(c, p, "del", "删除", "删除规则", svgTrash, 24, 13, false, true) {
			id := rule.ID
			dom := rule.Domain
			if vm.editingRuleID == id {
				vm.resetRuleDraft()
			}
			vm.runAsync(func() error {
				return vm.app.eng.DeleteCustomRule(id)
			}, "已删除 "+dom)
		}
	})
}

func (vm *viewModel) submitRuleDraft() {
	dom := strings.TrimSpace(vm.ruleDomainDraft)
	if dom == "" {
		vm.showToast("请输入规则内容")
		return
	}

	// 智能自动识别 CIDR（如果用户选的默认后缀但输入了带 / 的 IP 段）
	matching := vm.ruleMatchDraft
	if matching == config.MatchDomainSuffix && strings.Contains(dom, "/") {
		if _, _, err := net.ParseCIDR(dom); err == nil {
			if strings.Contains(dom, ":") {
				matching = config.MatchCIDR6
			} else {
				matching = config.MatchCIDR4
			}
		}
	}

	rule := config.DomainRule{
		ID:        vm.editingRuleID,
		Domain:    dom,
		Matching:  matching,
		ProxyType: vm.ruleActionDraft,
		Label:     strings.TrimSpace(vm.ruleLabelDraft),
		Enable:    config.IntPtr(1),
	}

	isEdit := vm.editingRuleID > 0
	vm.resetRuleDraft()

	if isEdit {
		vm.runAsync(func() error {
			_, err := vm.app.eng.UpdateCustomRule(rule)
			return err
		}, "已更新 "+rule.Domain)
		return
	}

	vm.runAsync(func() error {
		_, err := vm.app.eng.AddCustomRule(rule)
		return err
	}, "已添加 "+rule.Domain)
}

func (vm *viewModel) resetRuleDraft() {
	vm.editingRuleID = 0
	vm.ruleDomainDraft = ""
	vm.ruleLabelDraft = ""
	vm.ruleMatchDraft = config.MatchDomainSuffix
	vm.ruleActionDraft = 2
}

func (vm *viewModel) filteredRules() []config.DomainRule {
	q := strings.ToLower(strings.TrimSpace(vm.ruleSearchQuery))
	out := make([]config.DomainRule, 0, len(vm.snap.CustomRules))
	for _, r := range vm.snap.CustomRules {
		if vm.ruleFilterAction >= 0 && r.ProxyType != vm.ruleFilterAction {
			continue
		}
		if q != "" {
			if !strings.Contains(strings.ToLower(r.Domain), q) &&
				!strings.Contains(strings.ToLower(r.Label), q) &&
				!strings.Contains(strings.ToLower(config.RuleMatchingLabel(r.Matching)), q) {
				continue
			}
		}
		out = append(out, r)
	}
	return out
}

func ruleActionColors(proxyType int, p palette) (ui.Color, ui.Color) {
	switch proxyType {
	case 0:
		return p.success, p.successSoft
	case 1:
		return p.danger, p.dangerSoft
	default:
		return p.accent, p.accentSoft
	}
}

func toggleWord(on bool) string {
	if on {
		return "启用"
	}
	return "停用"
}
