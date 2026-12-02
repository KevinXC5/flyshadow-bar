package ui

import (
	"context"
	"fmt"
	"runtime"
	"sort"
	"strconv"
	"strings"
	"time"

	"github.com/egoist/mygo"
	"github.com/egoist/mygo/ui"
	"github.com/egoist/mygo/ui/chart"
	"github.com/egoist/mygo/ui/markdown"

	"github.com/KevinXC5/flyshadow-bar/internal/cliinstall"
	"github.com/KevinXC5/flyshadow-bar/internal/config"
	"github.com/KevinXC5/flyshadow-bar/internal/core"
	"github.com/KevinXC5/flyshadow-bar/internal/engine"
	"github.com/KevinXC5/flyshadow-bar/internal/updater"
	"github.com/KevinXC5/flyshadow-bar/internal/version"
)

// viewModel 持有主窗口 UI 状态，所有读写均发生在主线程（或 ui.Tester 测试线程）。
type viewModel struct {
	app *App

	snap           engine.Snapshot
	activeTab      int // 0=节点, 1=规则, 2=连接, 3=设置
	windowPinned   bool
	searchQuery    string
	onlyStarred    bool
	sortByDelay    bool
	portDraft      string
	portDirty      bool
	openAtLogin    bool
	openAtLoginSet bool

	// 自定义规则页状态
	ruleDomainDraft  string
	ruleLabelDraft   string
	ruleMatchDraft   int
	ruleActionDraft  int
	editingRuleID    int
	ruleSearchQuery  string
	ruleFilterAction int // -1=全部, 0=直连, 1=拒绝, 2=代理

	// 实时连接与进程流量页状态
	connSubTab       int // 0=连接列表, 1=进程流量
	connections      []core.ConnectionInfo
	connSearchQuery  string
	connsPaused      bool
	connSortField    connSortField
	connSortAsc      bool
	connSortMenuOpen bool
	procTraffic      engine.ProcessTrafficSnapshot
	procSearchQuery  string
	procOnlyProxy    bool
	procSortField    procSortField

	// 订阅密码配置弹窗状态
	subModalOpen     bool
	subPasswordDraft string
	subPasswordShow  bool
	subSaving        bool
	subModalErr      string

	// 生效分流规则查看弹窗状态
	activeRulesModal activeRulesModalState

	// TUN 模式开启确认弹窗状态
	tunModalOpen bool
	tunBusy      bool
	tunModalErr  string

	checkingUpdate         bool
	updateNativeEnabled    bool
	updateAvailable        string
	updateInstalledVersion string
	updateCanReinstall     bool
	updateNotes            string
	updateInstalled        bool
	updateDownloading      bool
	updateDownloaded    int64
	updateTotal         int64
	updateCancel        context.CancelFunc
	updateResult        *updater.CheckResult
	updateErr           string
	updateMarkdownOpts  markdown.Options
	cliStatus           cliinstall.Status
	cliStatusLoaded     bool
	cliInstalling       bool
	uiStyleOverride     string // 供离线单测与预览切换界面风格（smartisan / classic）；运行时留空读取 app.prefs
	toastMsg            string
	toastExpiresAt      time.Time
	dismissActiveToasts bool
	toastVisibleFn      func() bool
}

const toastPendingTTL = 2 * time.Second

func (vm *viewModel) isToastVisible() bool {
	if vm.toastVisibleFn != nil {
		return vm.toastVisibleFn()
	}
	return vm.app == nil || vm.app.isWindowVisible()
}

// showToast 仅在主窗口当前可见时排队瞬时提示，避免窗口隐藏期间的异步结果（如测速完成）
// 积压到下次重新打开窗口时才突然弹出。
func (vm *viewModel) showToast(msg string) {
	if msg == "" || !vm.isToastVisible() {
		return
	}
	vm.toastMsg = msg
	vm.toastExpiresAt = time.Now().Add(toastPendingTTL)
}

// queueToastOnShow 排队一条明确需要在下次打开窗口时展示的提示（如更新重启后的版本提示）。
func (vm *viewModel) queueToastOnShow(msg string) {
	if msg == "" {
		return
	}
	vm.toastMsg = msg
	vm.toastExpiresAt = time.Time{}
}

// clearToastsOnHide 在主窗口收起时丢弃未消费的瞬时提示，并标记下次重开首帧清掉残留 Toast。
func (vm *viewModel) clearToastsOnHide() {
	vm.toastMsg = ""
	vm.toastExpiresAt = time.Time{}
	vm.dismissActiveToasts = true
}

func newViewModel(app *App, initial engine.Snapshot) *viewModel {
	vm := &viewModel{
		app:              app,
		snap:             initial,
		portDraft:        strconv.Itoa(initial.ProxyPort),
		ruleMatchDraft:   config.MatchDomainSuffix,
		ruleActionDraft:  2,
		ruleFilterAction: -1,
		procOnlyProxy:    true,
	}
	if app != nil {
		vm.windowPinned = app.isWindowPinned()
		if app.updates != nil {
			vm.applyNativeUpdateStatus(app.updates.Status())
		}
	}
	return vm
}

func (vm *viewModel) isWindowPinned() bool {
	if vm.app != nil {
		return vm.app.isWindowPinned()
	}
	return vm.windowPinned
}

func (vm *viewModel) toggleWindowPinned() {
	var next bool
	if vm.app != nil {
		next = vm.app.toggleWindowPinned()
	} else {
		vm.windowPinned = !vm.windowPinned
		next = vm.windowPinned
	}
	if next {
		vm.showToast("已置顶窗口")
	} else {
		vm.showToast("已取消置顶")
	}
}

func (vm *viewModel) applyNativeUpdateStatus(st UpdateStatus) {
	vm.updateNativeEnabled = st.Enabled
	vm.updateAvailable = st.Available
	vm.updateInstalledVersion = st.InstalledVersion
	vm.updateCanReinstall = st.CanReinstall
	vm.updateNotes = st.Notes
	vm.updateInstalled = st.Installed
}

func (vm *viewModel) readyUpdateVersion() string {
	if vm.updateInstalledVersion != "" {
		return vm.updateInstalledVersion
	}
	return vm.updateAvailable
}

func (vm *viewModel) hasSupersedingUpdate() bool {
	if !vm.updateInstalled || vm.updateAvailable == "" {
		return false
	}
	installedVer := vm.readyUpdateVersion()
	return installedVer != "" && updater.CompareVersions(vm.updateAvailable, installedVer) > 0
}

func (vm *viewModel) canInstallUpdate() bool {
	if !vm.updateNativeEnabled || vm.updateAvailable == "" {
		return false
	}
	if !vm.updateInstalled {
		return true
	}
	return vm.updateCanReinstall && vm.hasSupersedingUpdate()
}

// palette 定义浅色 / 深色下的双风格配色层次：
// smartisan=true 时采用锤子 OS 暖象牙纸白 / 纯正炭黑轻拟物色系；
// smartisan=false 时完整保留原版冷静蓝灰现代简约色系。
type palette struct {
	smartisan     bool
	canvas        ui.Color
	card          ui.Color
	cardElevated  ui.Color
	cardHover     ui.Color
	cardSelected  ui.Color
	border        ui.Color
	borderStrong  ui.Color
	text          ui.Color
	textSecondary ui.Color
	textMuted     ui.Color
	accent        ui.Color
	accentSoft    ui.Color
	success       ui.Color
	successSoft   ui.Color
	warning       ui.Color
	warningSoft   ui.Color
	danger        ui.Color
	dangerSoft    ui.Color
	purple        ui.Color
	purpleSoft    ui.Color
	pillBg        ui.Color
	starGold      ui.Color
	sm            smartisanStyle
}

func paletteFor(dark bool) palette {
	return paletteForStyle(dark, true)
}

func paletteForStyle(dark, smartisan bool) palette {
	sm := smartisanStyleFor(dark)
	if !smartisan {
		if dark {
			return palette{
				smartisan:     false,
				canvas:        ui.Hex("#111318"),
				card:          ui.Hex("#181c23"),
				cardElevated:  ui.Hex("#1f242e"),
				cardHover:     ui.Hex("#222834"),
				cardSelected:  ui.RGBA(56, 139, 253, 0.14),
				border:        ui.RGBA(255, 255, 255, 0.08),
				borderStrong:  ui.RGBA(96, 165, 250, 0.42),
				text:          ui.Hex("#f1f5f9"),
				textSecondary: ui.Hex("#cbd5e1"),
				textMuted:     ui.Hex("#8b97a8"),
				accent:        ui.Hex("#4f8cff"),
				accentSoft:    ui.RGBA(79, 140, 255, 0.18),
				success:       ui.Hex("#34d399"),
				successSoft:   ui.RGBA(52, 211, 153, 0.16),
				warning:       ui.Hex("#fbbf24"),
				warningSoft:   ui.RGBA(251, 191, 36, 0.16),
				danger:        ui.Hex("#f87171"),
				dangerSoft:    ui.RGBA(248, 113, 113, 0.16),
				purple:        ui.Hex("#a78bfa"),
				purpleSoft:    ui.RGBA(167, 139, 250, 0.16),
				pillBg:        ui.RGBA(255, 255, 255, 0.06),
				starGold:      ui.Hex("#fbbf24"),
				sm:            sm,
			}
		}
		return palette{
			smartisan:     false,
			canvas:        ui.Hex("#f5f7fb"),
			card:          ui.Hex("#ffffff"),
			cardElevated:  ui.Hex("#f8fafc"),
			cardHover:     ui.Hex("#f1f5f9"),
			cardSelected:  ui.RGBA(37, 99, 235, 0.08),
			border:        ui.RGBA(15, 23, 42, 0.08),
			borderStrong:  ui.RGBA(37, 99, 235, 0.35),
			text:          ui.Hex("#0f172a"),
			textSecondary: ui.Hex("#334155"),
			textMuted:     ui.Hex("#64748b"),
			accent:        ui.Hex("#2563eb"),
			accentSoft:    ui.RGBA(37, 99, 235, 0.11),
			success:       ui.Hex("#059669"),
			successSoft:   ui.RGBA(5, 150, 105, 0.12),
			warning:       ui.Hex("#d97706"),
			warningSoft:   ui.RGBA(217, 119, 6, 0.12),
			danger:        ui.Hex("#dc2626"),
			dangerSoft:    ui.RGBA(220, 38, 38, 0.11),
			purple:        ui.Hex("#7c3aed"),
			purpleSoft:    ui.RGBA(124, 58, 237, 0.11),
			pillBg:        ui.RGBA(15, 23, 42, 0.05),
			starGold:      ui.Hex("#f59e0b"),
			sm:            sm,
		}
	}
	if dark {
		return palette{
			smartisan:     true,
			canvas:        ui.Hex("#1a1b1d"),
			card:          ui.Hex("#25262a"),
			cardElevated:  ui.Hex("#1c1d20"),
			cardHover:     ui.Hex("#2d2f34"),
			cardSelected:  ui.RGBA(92, 158, 255, 0.13),
			border:        ui.RGBA(255, 255, 255, 0.085),
			borderStrong:  ui.RGBA(92, 158, 255, 0.48),
			text:          ui.Hex("#f0f0ee"),
			textSecondary: ui.Hex("#b8b9be"),
			textMuted:     ui.Hex("#7d7f86"),
			accent:        ui.Hex("#5c9eff"),
			accentSoft:    ui.RGBA(92, 158, 255, 0.17),
			success:       ui.Hex("#34d382"),
			successSoft:   ui.RGBA(52, 211, 130, 0.16),
			warning:       ui.Hex("#f5b841"),
			warningSoft:   ui.RGBA(245, 184, 65, 0.16),
			danger:        ui.Hex("#ef5b5b"),
			dangerSoft:    ui.RGBA(239, 91, 91, 0.16),
			purple:        ui.Hex("#a78bfa"),
			purpleSoft:    ui.RGBA(167, 139, 250, 0.16),
			pillBg:        ui.RGBA(255, 255, 255, 0.07),
			starGold:      ui.Hex("#f5b841"),
			sm:            sm,
		}
	}
	return palette{
		smartisan:     true,
		canvas:        ui.Hex("#f1f0ec"),
		card:          ui.Hex("#ffffff"),
		cardElevated:  ui.Hex("#f4f3ef"),
		cardHover:     ui.Hex("#ecebe5"),
		cardSelected:  ui.RGBA(59, 130, 246, 0.08),
		border:        ui.RGBA(42, 38, 32, 0.10),
		borderStrong:  ui.RGBA(59, 130, 246, 0.42),
		text:          ui.Hex("#1e1d1b"),
		textSecondary: ui.Hex("#54524d"),
		textMuted:     ui.Hex("#8a8780"),
		accent:        ui.Hex("#3b82f6"),
		accentSoft:    ui.RGBA(59, 130, 246, 0.11),
		success:       ui.Hex("#22b567"),
		successSoft:   ui.RGBA(34, 181, 103, 0.12),
		warning:       ui.Hex("#d98a16"),
		warningSoft:   ui.RGBA(217, 138, 22, 0.12),
		danger:        ui.Hex("#d94646"),
		dangerSoft:    ui.RGBA(217, 70, 70, 0.11),
		purple:        ui.Hex("#7c3aed"),
		purpleSoft:    ui.RGBA(124, 58, 237, 0.11),
		pillBg:        ui.RGBA(42, 38, 32, 0.06),
		starGold:      ui.Hex("#d98a16"),
		sm:            sm,
	}
}

func (vm *viewModel) isSmartisan() bool {
	if vm.uiStyleOverride != "" {
		return config.NormalizeUIStyle(vm.uiStyleOverride) == config.UIStyleSmartisan
	}
	return config.NormalizeUIStyle(vm.currentPrefs().UIStyle) == config.UIStyleSmartisan
}

func (vm *viewModel) render(c *ui.Context) {
	if vm.app != nil {
		if c.Shortcut(ui.Cmd, ui.KeyW) {
			vm.app.hideWindow()
		} else if c.Shortcut(0, ui.KeyEscape) {
			if vm.subModalOpen {
				if !vm.subSaving {
					vm.closeSubscribeModal()
				}
			} else if vm.tunModalOpen {
				if !vm.tunBusy {
					vm.tunModalOpen = false
					vm.tunModalErr = ""
				}
			} else if vm.activeRulesModal.open {
				vm.closeActiveRulesModal()
			} else if vm.connSortMenuOpen {
				vm.connSortMenuOpen = false
			} else {
				vm.app.hideWindow()
			}
		}
		c.OnShortcut(ui.Cmd, ui.KeyQ, mygo.App.Quit)
	}

	if vm.dismissActiveToasts {
		c.CloseToast("")
		vm.dismissActiveToasts = false
	}
	if vm.toastMsg != "" {
		msg := vm.toastMsg
		exp := vm.toastExpiresAt
		vm.toastMsg = ""
		vm.toastExpiresAt = time.Time{}
		if exp.IsZero() || !time.Now().After(exp) {
			c.Toast(msg)
		}
	}

	base := c.Theme()
	p := paletteForStyle(base.Dark, vm.isSmartisan())
	themed := *base.WithAccent(p.accent)
	themed.Background = p.canvas
	themed.Surface = p.card
	themed.SurfaceHover = p.cardHover
	themed.SurfacePressed = p.cardElevated
	themed.Border = p.border
	themed.Text = p.text
	themed.TextMuted = p.textMuted
	themed.Radius = 8.5
	if !p.smartisan {
		themed.Radius = 9
	}
	themed.Spacing = 3.2
	// 全局采用精致细滚动条，配合列表右侧外置槽道，绝不遮挡高亮卡片边框
	thumbBase := ui.RGBA(42, 38, 32, 0.22)
	thumbHover := ui.RGBA(42, 38, 32, 0.42)
	if !p.smartisan {
		thumbBase = ui.RGBA(15, 23, 42, 0.22)
		thumbHover = ui.RGBA(15, 23, 42, 0.42)
	}
	if base.Dark {
		thumbBase = ui.RGBA(255, 255, 255, 0.18)
		thumbHover = ui.RGBA(255, 255, 255, 0.36)
	}
	themed.ScrollbarStyle = ui.ScrollbarStyle{
		TrackWidth: 8,
		ThumbWidth: 3.5,
		MinLength:  24,
		Thumb:      thumbBase,
		Hover:      thumbHover,
		Active:     thumbHover,
	}
	c.SetTheme(&themed)

	// 拟物风采用锤子三段式物理面板（独立额头顶栏 + 压纹中槽 + 极简底栏）；简约风保留原清爽直排布局
	ui.Column(c).Fill().Background(p.canvas).Children(func() {
		vm.renderTitleBar(c, p)
		padTop, padBottom, bodyGap := float32(8), float32(8), float32(8)
		if !p.smartisan {
			padTop, padBottom, bodyGap = 4, 12, 9
		}
		applySmartisanCanvas(ui.Column(c).Grow(1).Padding(padTop, 14, padBottom, 14).Gap(bodyGap), p).Children(func() {
			vm.renderUpdateTopBanner(c, p)
			vm.renderCompactOverview(c, p)
			switch vm.activeTab {
			case 0:
				vm.renderNodesView(c, p)
			case 1:
				vm.renderRulesView(c, p)
			case 2:
				vm.renderConnectionsView(c, p)
			default:
				vm.renderSettingsView(c, p)
			}
		})
		if p.smartisan {
			vm.renderFooterBar(c, p)
		}
	})

	vm.renderSubscribeModal(c, p)
	vm.renderActiveRulesModal(c, p)
	vm.renderTunModal(c, p)
}

func (vm *viewModel) renderTitleBar(c *ui.Context, p palette) {
	bar := c.TitleBar()
	minH := float32(42)
	if !p.smartisan {
		minH = 40
	}
	h := max(bar.Height, minH)
	winW, _ := c.Size()
	narrow := winW > 0 && winW < 470
	// 与下方主内容区左右 14px 内边距保持严格像素对齐
	leftPad := max(bar.Left+12, 14)
	rightPad := max(bar.Right+12, 14)
	gap := float32(6)
	segPadX := float32(8.5)
	if narrow {
		gap = 4
		segPadX = 6.5
	}

	renderRow := func() {
		ui.Row(c).Height(h).Padding(0, rightPad, 0, leftPad).AlignItems(ui.Center).Gap(6).
			DragWindow().Children(func() {
			ui.Row(c).AlignItems(ui.Center).Gap(7).Children(func() {
				if logo := appLogoBitmap(); logo != nil {
					ui.Image(c, logo).Size(20, 20).Fit(ui.Contain)
				}
				ui.Text(c, "FlyShadow Bar").FontSize(13).Bold().TextColor(p.text).NoWrap()
			})
			ui.Spacer(c)
			ui.Row(c).AlignItems(ui.Center).Gap(gap).Children(func() {
				prevTab := vm.activeTab
				if renderSegmentedWithPadX(c.Key("nav-tabs"), p, &vm.activeTab, segPadX, "节点", "规则", "连接", "设置").Changed() {
					if vm.activeTab != 2 {
						vm.connSortMenuOpen = false
					}
					if vm.activeTab == 2 && prevTab != 2 && vm.app != nil {
						go vm.app.refreshConnections()
					}
				}

				captureOn := vm.snap.CaptureEnabled
				capTip := "打开抓包分析窗口（查看 HTTP/HTTPS/UDP 请求详情）"
				capFg, capBg, capBorder := p.accent, p.accentSoft, p.borderStrong
				if captureOn {
					capTip = "抓包录制中 · 点击打开抓包分析窗口"
					capFg, capBg, capBorder = p.danger, p.dangerSoft, p.danger
				}
				if renderToolbarIconBtn(c, p, "btn-titlebar-capture", "抓包分析", capTip, svgActivity, captureOn, capFg, capBg, capBorder, false) && vm.app != nil {
					vm.app.openCaptureWindow("")
				}

				pinned := vm.isWindowPinned()
				pinIcon := svgPin
				pinTip := "置顶窗口（切换应用时不自动收起）"
				if pinned {
					pinIcon = svgPinFilled
					pinTip = "取消置顶（恢复失焦自动收起）"
				}
				if renderToolbarIconBtn(c, p, "btn-pin-window", "置顶窗口", pinTip, pinIcon, pinned, p.accent, p.accentSoft, p.borderStrong, false) {
					vm.toggleWindowPinned()
				}
			})
		})
	}

	if !p.smartisan {
		renderRow()
		return
	}

	ui.Column(c).LinearGradient(ui.LinearGradient{
		From:  p.sm.chromeTopFrom,
		To:    p.sm.chromeTopTo,
		Angle: 180,
	}).InsetShadow(0, 1, 0, 0, p.sm.chromeHighlight).
		Shadow(0, 1, 3, 0, p.sm.cardShadow).Children(func() {
		renderRow()
		ui.Box(c).Height(1).Background(p.sm.chromeDivider)
	})
}

// renderFooterBar 绘制锤子风格极简底部状态栏（右侧等宽显示版本号与快捷入口按钮）。
func (vm *viewModel) renderFooterBar(c *ui.Context, p palette) {
	snap := vm.snap
	ui.Column(c).LinearGradient(ui.LinearGradient{
		From:  p.sm.chromeBottomFrom,
		To:    p.sm.chromeBottomTo,
		Angle: 180,
	}).Children(func() {
		ui.Box(c).Height(1).Background(p.sm.chromeDivider)
		ui.Row(c).Height(30).Padding(0, 14).AlignItems(ui.Center).Gap(8).
			InsetShadow(0, 1, 0, 0, p.sm.chromeHighlight).Children(func() {
			ui.Spacer(c)

			verStr := nonEmpty(snap.AppVersion, version.Version)
			if verStr != "" && !strings.HasPrefix(verStr, "v") && verStr != "dev" {
				verStr = "v" + verStr
			}
			ui.Text(c, verStr).FontSize(11).FontFeatures("tnum").TextColor(p.textMuted).NoWrap()

			moreBtn := ui.ButtonBase(c.Key("btn-footer-settings")).Size(26, 20).AlignItems(ui.Center).Center().
				Cursor(ui.CursorPointer).Label("更多设置").Tooltip("前往设置与更新")
			applySmartisanButton(moreBtn, p, 5.5, moreBtn.Hovered())
			moreBtn.Children(func() {
				ui.Text(c, "···").FontSize(11).Bold().TextColor(p.textSecondary).NoWrap()
			})
			if moreBtn.Clicked() {
				vm.activeTab = 3
				vm.connSortMenuOpen = false
			}
		})
	})
}

// renderCompactOverview 顶部核心概览区：
// 拟物风呈双层硬件面板（圆形状态徽章 + 蓝灯拨动开关 + 一体化双联精密仪表视窗 + 灰调底槽机械按键）；
// 简约风完整保留原版清爽单卡布局（状态胶囊 + 方框电源键 + 双并排圆角卡片 + 柔色块 Bento 卡片）。
func (vm *viewModel) renderCompactOverview(c *ui.Context, p palette) {
	snap := vm.snap
	nodeName := "未选择节点"
	if snap.CurrentNode != nil {
		nodeName = snap.CurrentNode.DisplayName
	}

	isConnected := snap.State == engine.StateConnected
	isConnecting := snap.State == engine.StateConnecting

	renderQuickControls := func() {
		vm.renderModeBar(c, p, snap.ModeCode)

		isDark := c.Theme().Dark
		tileColor := func(darkHex, lightHex string, darkAlpha, lightAlpha float32) (ui.Color, ui.Color) {
			if isDark {
				col := ui.Hex(darkHex)
				return col, col.Alpha(darkAlpha)
			}
			col := ui.Hex(lightHex)
			return col, col.Alpha(lightAlpha)
		}
		sysColor, sysSoft := tileColor("#5c9eff", "#3b82f6", 0.14, 0.09)
		tunColor, tunSoft := tileColor("#f5b841", "#d98a16", 0.14, 0.10)
		udpColor, udpSoft := tileColor("#34d382", "#22b567", 0.14, 0.09)
		nativeColor, nativeSoft := tileColor("#a78bfa", "#7c3aed", 0.14, 0.09)
		if !p.smartisan {
			sysColor, sysSoft = tileColor("#60a5fa", "#2563eb", 0.15, 0.10)
			tunColor, tunSoft = tileColor("#fbbf24", "#d97706", 0.14, 0.11)
			udpColor, udpSoft = tileColor("#34d399", "#059669", 0.14, 0.10)
			nativeColor, nativeSoft = tileColor("#a78bfa", "#7c3aed", 0.15, 0.10)
		}

		ui.Row(c).Gap(6).AlignItems(ui.Stretch).Children(func() {
			sysTip := "点击开启系统代理（HTTP / HTTPS / SOCKS5）"
			if snap.SystemProxy {
				sysTip = fmt.Sprintf("系统代理已开启 (127.0.0.1:%d)，点击关闭", snap.ProxyPort)
			}
			vm.renderQuickTile(c, p, quickTileSpec{
				key:         "qt-sysproxy",
				label:       "系统代理",
				tooltip:     sysTip,
				icon:        svgWideSysProxy,
				active:      snap.SystemProxy,
				activeColor: sysColor,
				activeSoft:  sysSoft,
				onClick: func() {
					next := !snap.SystemProxy
					vm.runAsync(func() error { return vm.app.eng.SetSystemProxy(next) }, toggleToast("系统代理", next))
				},
			})

			tunBusy := snap.TunStarting || vm.tunBusy
			tunLabel := "TUN 模式"
			tunTip := "点击开启 TUN 虚拟网卡，接管全机 TCP / UDP 流量"
			if tunBusy {
				tunLabel = "启动中…"
				tunTip = "正在初始化 TUN 虚拟网卡…"
			} else if snap.TunActive {
				if snap.TunDevice != "" {
					tunTip = fmt.Sprintf("TUN 已开启（%s），点击关闭", snap.TunDevice)
				} else {
					tunTip = "TUN 虚拟网卡已开启，点击关闭"
				}
			}
			vm.renderQuickTile(c, p, quickTileSpec{
				key:         "qt-tun",
				label:       tunLabel,
				tooltip:     tunTip,
				icon:        svgWideTun,
				active:      snap.TunActive,
				loading:     tunBusy,
				activeColor: tunColor,
				activeSoft:  tunSoft,
				onClick: func() {
					if tunBusy {
						return
					}
					vm.requestToggleTun(!snap.TunActive)
				},
			})

			udpSupported := snap.CurrentNode == nil || snap.CurrentNode.EnableQuic
			udpActive := snap.UDPAccelerationEnabled && udpSupported
			udpTip := "点击开启 UDP 加速"
			if !udpSupported {
				if snap.UDPAccelerationEnabled {
					udpTip = "当前节点不支持 UDP 加速（切回支持节点后自动生效）"
				} else {
					udpTip = "当前节点不支持 UDP 加速"
				}
			} else if udpActive {
				udpTip = "UDP 加速已开启，点击关闭"
			}
			udpPowered := isConnected && udpActive
			vm.renderQuickTile(c, p, quickTileSpec{
				key:         "qt-udp",
				label:       "UDP 加速",
				tooltip:     udpTip,
				icon:        svgWideUDPBoost,
				active:      udpActive,
				unpowered:   p.smartisan && udpActive && !udpPowered,
				unsupported: !udpSupported,
				activeColor: udpColor,
				activeSoft:  udpSoft,
				onClick: func() {
					if !udpSupported {
						vm.showToast("当前节点不支持 UDP 加速")
						return
					}
					next := !snap.UDPAccelerationEnabled
					vm.runAsync(func() error { return vm.app.eng.SetUDPAcceleration(next) }, toggleToast("UDP 加速", next))
				},
			})

			nativeSupported := snap.CurrentNode == nil || snap.CurrentNode.NativeUDP
			nativeActive := snap.NativeUDP && nativeSupported
			nativeTip := "点击开启原生 UDP 转发"
			if !nativeSupported {
				if snap.NativeUDP {
					nativeTip = "当前节点不支持原生 UDP（切回支持节点后自动生效）"
				} else {
					nativeTip = "当前节点不支持原生 UDP"
				}
			} else if nativeActive {
				nativeTip = "原生 UDP 转发已开启，点击关闭"
			}
			nativePowered := isConnected && nativeActive
			vm.renderQuickTile(c, p, quickTileSpec{
				key:         "qt-native",
				label:       "原生 UDP",
				tooltip:     nativeTip,
				icon:        svgWideNativeUDP,
				active:      nativeActive,
				unpowered:   p.smartisan && nativeActive && !nativePowered,
				unsupported: !nativeSupported,
				activeColor: nativeColor,
				activeSoft:  nativeSoft,
				onClick: func() {
					if !nativeSupported {
						vm.showToast("当前节点不支持原生 UDP")
						return
					}
					next := !snap.NativeUDP
					vm.runAsync(func() error { return vm.app.eng.SetNativeUDP(next) }, toggleToast("原生 UDP", next))
				},
			})
		})
	}

	if !p.smartisan {
		// 经典简约风格：原版紧凑高密度单层概览卡
		ui.Column(c).Padding(11, 12).Gap(9).Radius(13).
			Background(p.card).Border(1, p.border).
			Shadow(0, 1, 6, 0, ui.RGBA(0, 0, 0, 0.04)).Children(func() {
			ui.Row(c).AlignItems(ui.Center).Gap(8).Children(func() {
				ui.Row(c).Grow(1).AlignItems(ui.Center).Gap(6).Children(func() {
					renderPill(c, p, StateLabel(snap.State), stateDotColor(snap.State, p), stateBgColor(snap.State, p))
					ui.Text(c, nodeName).Grow(1).FontSize(14).Bold().TextColor(p.text).Ellipsis("…")
					if snap.EffectiveTransport.EnableQuic {
						renderMiniTag(c, p, "UDP加速", p.success, p.successSoft)
					}
					if snap.EffectiveTransport.EnableNativeUDP {
						renderMiniTag(c, p, "UDP", p.purple, p.purpleSoft)
					}
				})

				if isConnected || isConnecting {
					pwrBtn := ui.Box(c.Key("btn-disconnect")).Size(32, 32).Radius(9.5).Center().
						Background(p.dangerSoft).Border(1, p.danger).Cursor(ui.CursorPointer).
						Label("断开").Tooltip("断开")
					if pwrBtn.Hovered() {
						pwrBtn.Background(p.danger)
						pwrBtn.Children(func() {
							ui.Icon(c, svgPower).Size(15, 15).TextColor(ui.Hex("#ffffff"))
						})
					} else {
						pwrBtn.Children(func() {
							ui.Icon(c, svgPower).Size(15, 15).TextColor(p.danger)
						})
					}
					if pwrBtn.Clicked() {
						vm.runAsync(func() error { return vm.app.eng.Disconnect() }, "已断开")
					}
				} else {
					pwrBtn := ui.Box(c.Key("btn-connect")).Size(32, 32).Radius(9.5).Center().
						Background(p.accent).Cursor(ui.CursorPointer).
						Label("连接").Tooltip("连接")
					if pwrBtn.Hovered() {
						pwrBtn.Opacity(0.9)
					}
					pwrBtn.Children(func() {
						ui.Icon(c, svgPower).Size(15, 15).TextColor(ui.Hex("#ffffff"))
					})
					if pwrBtn.Clicked() {
						vm.runAsync(func() error { return vm.app.eng.Connect() }, "")
					}
				}
			})

			if snap.State == engine.StateError && snap.LastError != "" {
				ui.Row(c).Padding(5, 8).Radius(7).Background(p.dangerSoft).Children(func() {
					ui.Text(c, snap.LastError).FontSize(11).TextColor(p.danger).Wrap()
				})
			}

			ui.Row(c).Gap(8).AlignItems(ui.Stretch).Children(func() {
				vm.renderSpeedChart(c, p, snap)
				vm.renderSubscriptionCard(c, p, snap)
			})

			renderQuickControls()
		})
		return
	}

	stateFg := stateDotColor(snap.State, p)
	stateBg := stateBgColor(snap.State, p)
	stateBorder := stateFg.Alpha(0.28)
	if snap.State == engine.StateDisconnected {
		stateBorder = p.border
	}

	applySmartisanCard(ui.Column(c).Clip(), p, 13).Children(func() {
		// 上层明亮主面板
		ui.Column(c).Padding(9.5, 12, 8.5, 12).Gap(7.5).Children(func() {
			// 第一行：通/断电圆形硬件徽章 + 节点主标题与状态铭牌 + 经典锤子蓝灯主开关
			ui.Row(c).AlignItems(ui.Center).Gap(9).Children(func() {
				renderStateHardwareBadge(c, p, snap.State)

				ui.Row(c).Grow(1).MinWidth(0).AlignItems(ui.Center).Gap(6).Children(func() {
					nameColor := p.textSecondary
					if isConnected {
						nameColor = p.text
					}
					ui.Text(c, nodeName).FontSize(14).Bold().TextColor(nameColor).Ellipsis("…")

					// 拟物状态胶囊铭牌（带细色边与顶边微高光）
					hi := ui.RGBA(255, 255, 255, 0.72)
					if p.sm.dark {
						hi = ui.RGBA(255, 255, 255, 0.08)
					}
					ui.Row(c).Shrink(0).Padding(1.5, 7).Radius(99).
						Background(stateBg).Border(0.75, stateBorder).
						InsetShadow(0, 1, 0, 0, hi).
						AlignItems(ui.Center).Gap(4).Children(func() {
						if isConnected {
							renderStatusLed(c, stateFg, 5, true)
						} else if snap.State == engine.StateDisconnected {
							ui.Box(c).Size(5, 5).Radius(99).Border(1.2, p.textMuted)
						} else {
							renderStatusLed(c, stateFg, 5, false)
						}
						ui.Text(c, StateLabel(snap.State)).FontSize(10).Bold().TextColor(stateFg).NoWrap()
					})
				})

				connectedOrConnecting := isConnected || isConnecting
				swVal := connectedOrConnecting
				swLabel := "连接"
				swTip := "开启代理连接"
				if connectedOrConnecting {
					swLabel = "断开"
					swTip = "断开当前代理连接"
				}
				if renderSmartisanSwitch(c, p, "btn-main-power-sw", swLabel, swTip, &swVal, false).Changed() {
					if swVal {
						vm.runAsync(func() error { return vm.app.eng.Connect() }, "")
					} else {
						vm.runAsync(func() error { return vm.app.eng.Disconnect() }, "已断开")
					}
				}
			})

			if snap.State == engine.StateError && snap.LastError != "" {
				ui.Row(c).Padding(5, 8).Radius(7).Background(p.dangerSoft).Border(1, p.danger.Alpha(0.25)).Children(func() {
					ui.Text(c, snap.LastError).FontSize(11).TextColor(p.danger).Wrap()
				})
			}

			// 第二行：一体化双联精密仪表视窗（左：示波刻度速率仪 | 右：机械分段流量计量表）
			vm.renderInstrumentBay(c, p, snap)
		})

		// 上下分层精密细线
		renderSmartisanDivider(c, p)

		// 下层微灰仪表控制槽：代理模式切换 + 四联物理快捷键帽
		ui.Column(c).Padding(7.5, 12, 8.5, 12).Gap(6.5).Background(p.sm.cardFooterBg).Children(func() {
			renderQuickControls()
		})
	})
}

// renderInstrumentBay 绘制嵌在主卡片内的一体化双联精密仪表视窗：
// 整体为微凹玻璃仪表槽，中间以 1px 精密竖隔板分为左侧示波刻度速率仪与右侧机械分段流量计量表。
func (vm *viewModel) renderInstrumentBay(c *ui.Context, p palette, snap engine.Snapshot) {
	bayBg := ui.Hex("#f4f3ee")
	bayInset := ui.RGBA(32, 28, 20, 0.065)
	bayBottomHi := ui.RGBA(255, 255, 255, 0.85)
	if p.sm.dark {
		bayBg = ui.Hex("#17181b")
		bayInset = ui.RGBA(0, 0, 0, 0.52)
		bayBottomHi = ui.RGBA(255, 255, 255, 0.045)
	}

	ui.Row(c).Radius(10).Clip().
		Background(bayBg).
		Border(1, p.sm.wellBorder).
		InsetShadow(0, 1.5, 3.5, 0, bayInset).
		InsetShadow(0, -1, 0, 0, bayBottomHi).
		AlignItems(ui.Stretch).Children(func() {
		vm.renderSpeedChart(c, p, snap)
		// 中间精密玻璃竖隔板
		ui.Box(c).Width(1).Margin(7, 0).Background(p.sm.cardDivider)
		vm.renderSubscriptionCard(c, p, snap)
	})
}

// renderSpeedChart 绘制左侧实时示波刻度速率仪（逻辑保持不变，支持任意连接态实时展示速率与延迟）。
func (vm *viewModel) renderSpeedChart(c *ui.Context, p palette, snap engine.Snapshot) {
	pingVal := "--"
	var pingMs int64
	if snap.State == engine.StateConnected {
		if snap.TunnelPingMs > 0 {
			pingMs = int64(snap.TunnelPingMs)
			pingVal = fmt.Sprintf("%d ms", pingMs)
		} else if snap.CurrentNode != nil && snap.CurrentNode.DelayMs > 0 {
			pingMs = snap.CurrentNode.DelayMs
			pingVal = fmt.Sprintf("%d ms", pingMs)
		}
	}

	samples := snap.SpeedHistory
	if len(samples) < 2 {
		samples = make([]engine.SpeedSample, 24)
		samples[len(samples)-1] = engine.SpeedSample{
			UploadBps:   snap.UploadSpeedBps,
			DownloadBps: snap.DownloadSpeedBps,
		}
	}

	// 计算纵轴自适应上限（保底 64 KB/s，避免极低背景流量把曲线拉满抖动）
	peak := float64(64 * 1024)
	for _, s := range samples {
		if float64(s.DownloadBps) > peak {
			peak = float64(s.DownloadBps)
		}
		if float64(s.UploadBps) > peak {
			peak = float64(s.UploadBps)
		}
	}
	peak *= 1.18

	n := len(samples)
	xs := make([]float32, n)
	ysDown := make([]float32, n)
	ysUp := make([]float32, n)
	for i, s := range samples {
		xs[i] = float32(i) / float32(n-1)
		ysDown[i] = float32(min(1.0, max(0.0, float64(s.DownloadBps)/peak)))
		ysUp[i] = float32(min(1.0, max(0.0, float64(s.UploadBps)/peak)))
	}

	pingCol := p.textMuted
	if pingMs > 0 {
		switch {
		case pingMs < 120:
			pingCol = p.success
		case pingMs < 280:
			pingCol = p.warning
		default:
			pingCol = p.danger
		}
	}

	col := ui.Column(c).Grow(1).MinWidth(0).Padding(8, 10, 7, 10).Gap(5)
	if !p.smartisan {
		col.Radius(9.5).Background(p.cardElevated).Border(1, p.border)
	}
	col.Children(func() {
		// 顶部仪器数字读数行：显式固定 Height(20)，与右舱 20x20 图标微键严格处于同一水平中轴线
		ui.Row(c).Height(20).AlignItems(ui.Center).Gap(7).Children(func() {
			ui.Row(c).AlignItems(ui.Center).Gap(3.5).Children(func() {
				renderStatusLed(c, p.accent, 5, p.smartisan && snap.DownloadSpeedBps > 0)
				ui.Text(c, "↓ "+FormatSpeed(snap.DownloadSpeedBps)).FontSize(11).Bold().
					FontFeatures("tnum").TextColor(p.text).NoWrap()
			})
			ui.Row(c).AlignItems(ui.Center).Gap(3.5).Children(func() {
				renderStatusLed(c, p.success, 5, p.smartisan && snap.UploadSpeedBps > 0)
				ui.Text(c, "↑ "+FormatSpeed(snap.UploadSpeedBps)).FontSize(10.5).
					FontFeatures("tnum").TextColor(p.textSecondary).NoWrap()
			})
			ui.Spacer(c)
			if p.smartisan {
				// 拟物微凹延迟刻录铭牌
				ui.Row(c).Height(18).Padding(0, 5.5).Radius(4.5).Background(p.pillBg).
					Border(0.75, p.sm.cardDivider).
					InsetShadow(0, 0.8, 1.5, 0, p.sm.wellInsetShadow).
					AlignItems(ui.Center).Tooltip("隧道延迟").Children(func() {
					ui.Text(c, pingVal).FontSize(10).Bold().FontFeatures("tnum").TextColor(pingCol).NoWrap()
				})
			} else {
				ui.Text(c, pingVal).FontSize(10.5).FontFeatures("tnum").TextColor(p.textMuted).NoWrap().Tooltip("隧道延迟")
			}
		})

		// 精密示波器网格 + 底部标尺刻度（拟物风）+ 双通道实时曲线
		ui.Box(c).Grow(1).MinHeight(50).Draw(func(pt *ui.Painter, r ui.Rect) {
			if r.W <= 4 || r.H <= 6 {
				return
			}
			plot := ui.Rect{X: r.X + 1, Y: r.Y + 3, W: r.W - 4, H: r.H - 8}
			if !p.smartisan {
				plot = ui.Rect{X: r.X, Y: r.Y + 2, W: r.W, H: r.H - 4}
			}
			if plot.W <= 2 || plot.H <= 2 {
				return
			}

			if p.smartisan {
				gridSub := p.sm.cardDivider.Alpha(0.7)
				gridBase := p.sm.cardDivider
				pt.Line(plot.X, plot.Y, plot.X+plot.W, plot.Y, 0.7, gridSub)
				pt.Line(plot.X, plot.Y+plot.H*0.5, plot.X+plot.W, plot.Y+plot.H*0.5, 0.7, gridSub)
				pt.Line(plot.X, plot.Y+plot.H, plot.X+plot.W, plot.Y+plot.H, 0.85, gridBase)

				const ticks = 12
				tickCol := p.textMuted.Alpha(0.28)
				majorCol := p.textMuted.Alpha(0.45)
				for i := 0; i <= ticks; i++ {
					tx := plot.X + plot.W*float32(i)/float32(ticks)
					tickH := float32(2.2)
					col := tickCol
					if i%4 == 0 {
						tickH = 3.5
						col = majorCol
					}
					pt.Line(tx, plot.Y+plot.H+1, tx, plot.Y+plot.H+1+tickH, 0.8, col)
				}
			} else {
				gridColor := p.border
				pt.Line(plot.X, plot.Y+plot.H*0.5, plot.X+plot.W, plot.Y+plot.H*0.5, 0.75, gridColor)
				pt.Line(plot.X, plot.Y+plot.H, plot.X+plot.W, plot.Y+plot.H, 0.75, gridColor)
			}

			if areaDown := chart.Area(plot, xs, nil, ysDown, chart.CurveMonotone); areaDown != nil {
				pt.FillPathGradient(areaDown, ui.LinearGradient{
					From:  p.accent.Alpha(0.22),
					To:    p.accent.Alpha(0.01),
					Angle: 180,
				})
			}
			if lineDown := chart.Line(plot, xs, ysDown, chart.CurveMonotone); lineDown != nil {
				pt.StrokePath(lineDown, 1.6, p.accent)
			}

			if areaUp := chart.Area(plot, xs, nil, ysUp, chart.CurveMonotone); areaUp != nil {
				pt.FillPathGradient(areaUp, ui.LinearGradient{
					From:  p.success.Alpha(0.14),
					To:    p.success.Alpha(0.0),
					Angle: 180,
				})
			}
			if lineUp := chart.Line(plot, xs, ysUp, chart.CurveMonotone); lineUp != nil {
				pt.StrokePath(lineUp, 1.25, p.success)
			}

			if p.smartisan {
				drawTracerDot := func(normY float32, col ui.Color) {
					cx := plot.X + plot.W
					cy := plot.Y + (1-normY)*plot.H
					pt.Fill(ui.Rect{X: cx - 4.5, Y: cy - 4.5, W: 9, H: 9}, col.Alpha(0.24), 99)
					pt.Fill(ui.Rect{X: cx - 2.4, Y: cy - 2.4, W: 4.8, H: 4.8}, col, 99)
					pt.Fill(ui.Rect{X: cx - 1, Y: cy - 1, W: 2, H: 2}, ui.Hex("#ffffff").Alpha(0.9), 99)
				}
				if snap.UploadSpeedBps > 0 {
					drawTracerDot(ysUp[n-1], p.success)
				}
				if snap.DownloadSpeedBps > 0 {
					drawTracerDot(ysDown[n-1], p.accent)
				}
			}
		})
	})
}

// renderSubscriptionCard 绘制右侧机械分段流量计量舱（拟物风）或清爽订阅流量卡（简约风）。
func (vm *viewModel) renderSubscriptionCard(c *ui.Context, p palette, snap engine.Snapshot) {
	colW := float32(186)
	if !p.smartisan {
		colW = 176
	}
	col := ui.Column(c).Width(colW).Padding(8, 10, 7, 10).Gap(5.5)
	if !p.smartisan {
		col.Radius(9.5).Background(p.cardElevated).Border(1, p.border)
	}
	col.Children(func() {
		// 第一行：固定 Height(20)，与左舱速率/延迟读数行严格水平对齐
		ui.Row(c).Height(20).AlignItems(ui.Center).Gap(4).Children(func() {
			if snap.Traffic != nil && snap.Traffic.Level > 0 {
				if p.smartisan {
					tag := ui.Row(c).Height(18).Padding(0, 6).AlignItems(ui.Center)
					applySmartisanButton(tag, p, 5, false)
					tag.Children(func() {
						ui.Text(c, fmt.Sprintf("VIP %d", snap.Traffic.Level)).FontSize(9.5).Bold().
							FontFeatures("tnum").TextColor(p.textSecondary).NoWrap()
					})
				} else {
					renderMiniTag(c, p, fmt.Sprintf("VIP %d", snap.Traffic.Level), p.accent, p.accentSoft)
				}
			} else {
				ui.Text(c, "套餐流量").FontSize(10.5).FontWeight(500).TextColor(p.textMuted).NoWrap()
			}
			ui.Spacer(c)

			// 钥匙微键：弹窗填写或更换订阅密码
			keyTip := "配置订阅密码"
			if snap.HasCloudAuth {
				keyTip = "更换订阅密码"
			}
			keyBtn := ui.ButtonBase(c.Key("btn-sub-config")).Size(20, 20).AlignItems(ui.Center).Center().
				Cursor(ui.CursorPointer).Label("配置订阅密码").Tooltip(keyTip)
			if p.smartisan {
				applySmartisanButton(keyBtn, p, 5.5, keyBtn.Hovered())
			} else {
				keyBtn.Radius(5)
				if keyBtn.Hovered() {
					keyBtn.Background(p.pillBg)
				}
			}
			keyBtn.Children(func() {
				ui.Icon(c, svgKey).Size(11, 11).TextColor(p.textSecondary)
			})
			if keyBtn.Clicked() {
				vm.openSubscribeModal()
			}

			if snap.HasCloudAuth {
				syncBtn := ui.ButtonBase(c.Key("btn-sync-sub")).Size(20, 20).AlignItems(ui.Center).Center().
					Label("同步订阅").Tooltip("同步订阅与规则")
				if snap.Syncing {
					if p.smartisan {
						applySmartisanPressed(syncBtn, p, 5.5, p.borderStrong, false)
					} else {
						syncBtn.Radius(5).Background(p.accentSoft)
					}
				} else {
					syncBtn.Cursor(ui.CursorPointer)
					if p.smartisan {
						applySmartisanButton(syncBtn, p, 5.5, syncBtn.Hovered())
					} else {
						syncBtn.Radius(5)
						if syncBtn.Hovered() {
							syncBtn.Background(p.pillBg)
						}
					}
				}
				syncBtn.Children(func() {
					if snap.Syncing {
						ui.Spinner(c).Size(10, 10)
					} else {
						ui.Icon(c, svgRefresh).Size(11, 11).TextColor(p.textSecondary)
					}
				})
				if !snap.Syncing && syncBtn.Clicked() {
					vm.runAsync(func() error {
						ctx, cancel := context.WithTimeout(context.Background(), 25*time.Second)
						defer cancel()
						_, err := vm.app.eng.SyncSubscription(ctx)
						return err
					}, "订阅已同步")
				}
			}
		})

		if snap.Traffic != nil && snap.Traffic.TrafficSize > 0 {
			used := snap.Traffic.TrafficUpload + snap.Traffic.TrafficDownload
			total := snap.Traffic.TrafficSize
			ratio := min(1.0, max(0.0, float64(used)/float64(total)))
			pct := int(ratio*100 + 0.5)
			usageColor := p.text
			barColor := p.accent
			barFrom := ui.Hex("#5596ff")
			barTo := ui.Hex("#2b6fe8")
			pctCol := p.textMuted
			if ratio >= 0.90 {
				usageColor = p.danger
				barColor = p.danger
				barFrom = ui.Hex("#f16c6c")
				barTo = ui.Hex("#cc3a3a")
				pctCol = p.danger
			} else if ratio >= 0.75 {
				usageColor = p.warning
				barColor = p.warning
				barFrom = ui.Hex("#f6bf4f")
				barTo = ui.Hex("#d48613")
				pctCol = p.warning
			}

			// 第二行：已用 / 总量 + 右对齐百分比刻度读数
			ui.Row(c).AlignItems(ui.Baseline).Gap(2.5).Children(func() {
				ui.Text(c, FormatBytes(used)).FontSize(12).Bold().FontFeatures("tnum").TextColor(usageColor).NoWrap()
				ui.Text(c, "/"+FormatBytes(total)).FontSize(9.5).FontFeatures("tnum").TextColor(p.textMuted).Ellipsis("…")
				ui.Spacer(c)
				if p.smartisan {
					ui.Text(c, fmt.Sprintf("%d%%", pct)).FontSize(9.5).Bold().FontFeatures("tnum").TextColor(pctCol).NoWrap()
				}
			})

			if p.smartisan {
				// 第三行：锤子精密 12 格机械 LED 凹槽流量刻度表
				slotOffBg := ui.RGBA(42, 38, 32, 0.085)
				slotFrameBg := ui.Hex("#eae8e1")
				if p.sm.dark {
					slotOffBg = ui.RGBA(255, 255, 255, 0.06)
					slotFrameBg = ui.Hex("#121316")
				}
				ui.Box(c).Height(13).Radius(4.5).Background(slotFrameBg).
					Border(1, p.sm.wellBorder).
					InsetShadow(0, 1, 2, 0, p.sm.wellInsetShadow).
					Draw(func(pt *ui.Painter, r ui.Rect) {
						const segs = 12
						const gap float32 = 2
						inner := ui.Rect{X: r.X + 2.5, Y: r.Y + 2.5, W: r.W - 5, H: r.H - 5}
						if inner.W <= 4 || inner.H <= 2 {
							return
						}
						segW := (inner.W - gap*float32(segs-1)) / float32(segs)
						filledExact := float32(ratio) * float32(segs)
						if used > 0 && filledExact < 0.35 {
							filledExact = 0.35
						}
						for i := 0; i < segs; i++ {
							sx := inner.X + float32(i)*(segW+gap)
							segRect := ui.Rect{X: sx, Y: inner.Y, W: segW, H: inner.H}
							pt.Fill(segRect, slotOffBg, 1.8)
							frac := filledExact - float32(i)
							if frac <= 0 {
								continue
							}
							if frac > 1 {
								frac = 1
							}
							litRect := ui.Rect{X: sx, Y: inner.Y, W: max(float32(2), segW*frac), H: inner.H}
							pt.FillGradient(litRect, ui.LinearGradient{
								From:  barFrom,
								To:    barTo,
								Angle: 180,
							}, 1.8)
							pt.Fill(ui.Rect{X: litRect.X + 0.5, Y: litRect.Y + 0.5, W: max(float32(0), litRect.W-1), H: 1}, ui.RGBA(255, 255, 255, 0.35), 1)
						}
					})
			} else {
				// 简约风：原版 4px 简洁圆角进度条
				ui.Box(c).Height(4).Radius(99).Background(p.pillBg).Draw(func(pt *ui.Painter, r ui.Rect) {
					if r.W <= 0 || ratio <= 0 {
						return
					}
					fillW := max(float32(4), r.W*float32(ratio))
					if fillW > r.W {
						fillW = r.W
					}
					pt.Fill(ui.Rect{X: r.X, Y: r.Y, W: fillW, H: r.H}, barColor, 99)
				})
			}

			// 第四行：到期时间 + 剩余流量
			remain := total - used
			if remain < 0 {
				remain = 0
			}
			ui.Row(c).AlignItems(ui.Center).Gap(4).Children(func() {
				if snap.Traffic.ExpireTime > 0 {
					ui.Text(c, "到期 "+FormatExpireDate(int64(snap.Traffic.ExpireTime))).
						FontSize(9.5).FontFeatures("tnum").TextColor(p.textMuted).NoWrap()
				}
				ui.Spacer(c)
				if p.smartisan {
					ui.Text(c, "余 "+FormatBytes(remain)).
						FontSize(9.5).FontFeatures("tnum").TextColor(p.textMuted).Ellipsis("…")
				}
			})
		} else if snap.HasCloudAuth {
			ui.Spacer(c)
			ui.Text(c, "点击右上角同步").FontSize(10.5).TextColor(p.textMuted).NoWrap()
		} else {
			ui.Spacer(c)
			setupBtn := renderSmartisanTactileButton(c, p, "btn-sub-setup-inline", "填写订阅密码", "配置订阅密码以同步节点与套餐", false)
			if setupBtn.Clicked() {
				vm.openSubscribeModal()
			}
		}
	})
}

func (vm *viewModel) openSubscribeModal() {
	vm.subModalOpen = true
	if vm.app != nil && vm.app.eng != nil {
		vm.subPasswordDraft = vm.app.eng.SubscribePassword()
	} else {
		vm.subPasswordDraft = ""
	}
	vm.subPasswordShow = false
	vm.subModalErr = ""
}

func (vm *viewModel) closeSubscribeModal() {
	vm.subModalOpen = false
	vm.subPasswordDraft = ""
	vm.subPasswordShow = false
	vm.subModalErr = ""
}

// renderSubscribeModal 绘制配置/更换订阅密码的模态弹窗。
func (vm *viewModel) renderSubscribeModal(c *ui.Context, p palette) {
	if !vm.subModalOpen {
		return
	}
	winW, winH := c.Size()
	panelW := min(float32(368), max(float32(300), winW-36))
	backdropAlpha := float32(0.40)
	if c.Theme().Dark {
		backdropAlpha = 0.54
	}
	modal := ui.DialogBase(c.Key("sub-password-modal"), &vm.subModalOpen, func(backdrop, panel ui.Element) {
		backdrop.Background(ui.RGBA(0, 0, 0, backdropAlpha))
		applyStyleModalPanel(panel.Width(panelW).MaxHeight(max(float32(260), winH-48)).Padding(16).Gap(12), p, c.Theme().Dark, 13)

		// 标题栏
		ui.Row(c).AlignItems(ui.Center).Gap(7).Children(func() {
			iconBox := ui.Box(c).Size(24, 24).Radius(7).Background(p.accentSoft).Center()
			if p.smartisan {
				applySmartisanButton(iconBox, p, 7, false)
			}
			iconBox.Children(func() {
				ui.Icon(c, svgKey).Size(13, 13).TextColor(p.accent)
			})
			title := "配置订阅密码"
			if vm.snap.HasCloudAuth {
				title = "更换订阅密码"
			}
			ui.Text(c, title).FontSize(14).Bold().TextColor(p.text)
			ui.Spacer(c)
			if renderMiniIconBtn(c, p, "btn-sub-modal-close", "关闭", "关闭", svgClose, 24, 13, false, false) && !vm.subSaving {
				vm.closeSubscribeModal()
			}
		})

		ui.Text(c, "输入订阅密码后将自动校验，并同步节点、套餐流量与云端规则。").
			FontSize(11.5).TextColor(p.textMuted).Wrap()

		// 密码输入行（支持掩码切换与回车直接提交，统一 28px 高度）
		ui.Row(c).AlignItems(ui.Center).Gap(6).Children(func() {
			inp := applySmartisanInput(ui.TextInput(c.Key("sub-pw-input"), &vm.subPasswordDraft).
				Grow(1).Placeholder("请输入订阅密码").AutoFocus(), p)
			if !vm.subPasswordShow {
				inp.Password()
			}
			if inp.Submitted() && !vm.subSaving {
				vm.submitSubscribePassword()
			}

			eyeIcon := svgEye
			eyeTip := "显示密码"
			if vm.subPasswordShow {
				eyeIcon = svgEyeOff
				eyeTip = "隐藏密码"
			}
			if renderToolbarIconBtn(c, p, "btn-sub-pw-eye", eyeTip, eyeTip, eyeIcon, vm.subPasswordShow, p.accent, p.accentSoft, p.borderStrong, false) {
				vm.subPasswordShow = !vm.subPasswordShow
			}
		})

		if vm.subModalErr != "" {
			ui.Row(c).Padding(6, 9).Radius(7).Background(p.dangerSoft).Children(func() {
				ui.Text(c, vm.subModalErr).FontSize(11).TextColor(p.danger).Wrap()
			})
		}

		// 底部操作按钮
		ui.Row(c).AlignItems(ui.Center).Gap(8).Children(func() {
			ui.Spacer(c)
			if renderSmartisanTactileButton(c, p, "btn-sub-cancel", "取消", "", vm.subSaving).Clicked() {
				vm.closeSubscribeModal()
			}
			saveLabel := "保存并同步"
			if vm.subSaving {
				saveLabel = "校验中…"
			}
			saveDisabled := vm.subSaving || strings.TrimSpace(vm.subPasswordDraft) == ""
			saveBtn := ui.ButtonBase(c.Key("btn-sub-save")).Height(smartisanControlHeight).Padding(0, 13).
				AlignItems(ui.Center).Center().Label(saveLabel).Disabled(saveDisabled)
			if saveDisabled {
				applySmartisanButton(saveBtn, p, 7.5, false)
				saveBtn.Opacity(0.55)
			} else {
				saveBtn.Cursor(ui.CursorPointer)
				applySmartisanPrimaryButton(saveBtn, p, p.accent, 7.5, saveBtn.Hovered())
			}
			saveBtn.Children(func() {
				txtCol := ui.Hex("#ffffff")
				if saveDisabled {
					txtCol = p.textMuted
				}
				ui.Text(c, saveLabel).FontSize(11.5).Bold().TextColor(txtCol).NoWrap()
			})
			if !saveDisabled && saveBtn.Clicked() {
				vm.submitSubscribePassword()
			}
		})
	})
	if modal.Dismissed() {
		if vm.subSaving {
			// 正在校验同步期间防止误触背景关闭弹窗
			vm.subModalOpen = true
		} else {
			vm.closeSubscribeModal()
		}
	}
}

func (vm *viewModel) submitSubscribePassword() {
	pw := strings.TrimSpace(vm.subPasswordDraft)
	if pw == "" {
		vm.subModalErr = "请输入订阅密码"
		return
	}
	if vm.app == nil || vm.app.eng == nil {
		return
	}
	vm.subSaving = true
	vm.subModalErr = ""

	go func() {
		ctx, cancel := context.WithTimeout(context.Background(), 25*time.Second)
		defer cancel()
		_, err := vm.app.eng.SetSubscribePassword(ctx, pw)
		vm.app.updateWindow(func() {
			vm.subSaving = false
			if err != nil {
				vm.subModalErr = err.Error()
				return
			}
			vm.subPasswordDraft = ""
			vm.subPasswordShow = false
			vm.subModalErr = ""
			vm.subModalOpen = false
			vm.showToast("订阅已配置并同步")
		})
	}()
}

// requestToggleTun 处理主面板/设置页中的 TUN 开关：
// 关闭直接执行还原路由；开启前先弹出透明确认与系统授权说明弹窗，由用户确认后再执行。
func (vm *viewModel) requestToggleTun(enable bool) {
	if vm.tunBusy || vm.snap.TunStarting {
		return
	}
	if !enable {
		vm.runAsync(func() error {
			return vm.app.eng.SetTunEnabled(false)
		}, "已关闭 TUN 模式并还原路由")
		return
	}
	vm.tunModalErr = ""
	vm.tunModalOpen = true
}

func (vm *viewModel) confirmEnableTun() {
	if vm.app == nil || vm.app.eng == nil || vm.tunBusy {
		return
	}
	vm.tunBusy = true
	vm.tunModalErr = ""
	mainWasVisible := vm.app.isWindowVisible()
	vm.app.guardBlurFor(60 * time.Second)
	go func() {
		err := vm.app.eng.SetTunEnabledWithAuthHook(true, func() {
			mygo.RunOnMain(func() {
				if vm.app != nil {
					vm.app.restoreWindowAfterAuth(mainWasVisible, false)
				}
			})
		})
		vm.app.updateWindow(func() {
			vm.tunBusy = false
			if err != nil {
				vm.tunModalErr = err.Error()
			} else {
				vm.tunModalOpen = false
				vm.tunModalErr = ""
				vm.showToast("已开启 TUN 模式")
			}
			// macOS 系统授权弹窗关闭后焦点可能被切回其他普通前台应用，主动将本窗口重新拉回前台并延续失焦保护
			if vm.app != nil {
				vm.app.restoreWindowAfterAuth(mainWasVisible, false)
			}
		})
	}()
}

func (vm *viewModel) renderTunModal(c *ui.Context, p palette) {
	if !vm.tunModalOpen {
		return
	}
	winW, winH := c.Size()
	panelW := min(float32(396), max(float32(316), winW-32))
	backdropAlpha := float32(0.42)
	if c.Theme().Dark {
		backdropAlpha = 0.56
	}
	needsWinRestart := runtime.GOOS == "windows" && vm.app != nil && vm.app.eng != nil && vm.app.eng.TunNeedsElevationRestart()

	modal := ui.DialogBase(c.Key("main-tun-modal"), &vm.tunModalOpen, func(backdrop, panel ui.Element) {
		backdrop.Background(ui.RGBA(0, 0, 0, backdropAlpha))
		applyStyleModalPanel(panel.Width(panelW).MaxHeight(max(float32(280), winH-44)).Padding(16).Gap(11), p, c.Theme().Dark, 13)

		ui.Row(c).AlignItems(ui.Center).Gap(7).Children(func() {
			iconBox := ui.Box(c).Size(24, 24).Radius(7).Background(p.accentSoft).Center()
			if p.smartisan {
				applySmartisanButton(iconBox, p, 7, false)
			}
			iconBox.Children(func() {
				ui.Icon(c, svgShield).Size(13.5, 13.5).TextColor(p.accent)
			})
			ui.Text(c, "开启 TUN 虚拟网卡模式").FontSize(14).Bold().TextColor(p.text)
			ui.Spacer(c)
			if renderMiniIconBtn(c, p, "btn-main-tun-close", "关闭", "关闭", svgClose, 24, 13, false, false) && !vm.tunBusy {
				vm.tunModalOpen = false
				vm.tunModalErr = ""
			}
		})

		ui.Text(c, "开启后将创建虚拟网卡接管系统流量，不遵循系统代理的桌面应用与命令行也可走代理与规则分流，并在抓包分析中捕获全机流量。").
			FontSize(11.5).TextColor(p.textSecondary).Wrap()

		ui.Column(c).Padding(9, 10).Gap(5).Radius(8.5).Background(p.warningSoft).Border(1, p.warning.Alpha(0.35)).Children(func() {
			ui.Text(c, "权限与路由安全说明").FontSize(11.5).Bold().TextColor(p.warning)
			for _, line := range tunSafetyBullets(runtime.GOOS, needsWinRestart) {
				ui.Text(c, "• "+line).FontSize(11).TextColor(p.textSecondary).Wrap()
			}
		})

		if vm.tunModalErr != "" {
			ui.Row(c).Padding(6, 9).Radius(7).Background(p.dangerSoft).Children(func() {
				ui.Text(c, vm.tunModalErr).FontSize(11).TextColor(p.danger).Wrap()
			})
		}

		ui.Row(c).AlignItems(ui.Center).Gap(8).Children(func() {
			ui.Spacer(c)
			if renderSmartisanTactileButton(c, p, "btn-main-tun-cancel", "取消", "", vm.tunBusy).Clicked() {
				vm.tunModalOpen = false
				vm.tunModalErr = ""
			}
			if needsWinRestart {
				relaunchBtn := ui.ButtonBase(c.Key("btn-main-tun-relaunch")).Height(smartisanControlHeight).Padding(0, 14).
					AlignItems(ui.Center).Center().Cursor(ui.CursorPointer).Label("以管理员身份重启")
				applySmartisanPrimaryButton(relaunchBtn, p, p.accent, 7.5, relaunchBtn.Hovered())
				relaunchBtn.Children(func() {
					ui.Text(c, "以管理员身份重启").FontSize(11.5).Bold().TextColor(ui.Hex("#ffffff")).NoWrap()
				})
				if relaunchBtn.Clicked() {
					if err := vm.app.eng.RelaunchAsAdmin(); err != nil {
						vm.tunModalErr = err.Error()
					} else {
						mygo.App.Quit()
					}
				}
			} else {
				confirmLabel := "确认并开启 TUN"
				if vm.tunBusy {
					confirmLabel = "正在授权启动…"
				}
				confirmBtn := ui.ButtonBase(c.Key("btn-main-tun-confirm")).Height(smartisanControlHeight).Padding(0, 14).
					AlignItems(ui.Center).Center().Label(confirmLabel).Disabled(vm.tunBusy)
				if vm.tunBusy {
					applySmartisanButton(confirmBtn, p, 7.5, false)
					confirmBtn.Opacity(0.55)
				} else {
					confirmBtn.Cursor(ui.CursorPointer)
					applySmartisanPrimaryButton(confirmBtn, p, p.accent, 7.5, confirmBtn.Hovered())
				}
				confirmBtn.Children(func() {
					col := ui.Hex("#ffffff")
					if vm.tunBusy {
						col = p.textMuted
					}
					ui.Text(c, confirmLabel).FontSize(11.5).Bold().TextColor(col).NoWrap()
				})
				if !vm.tunBusy && confirmBtn.Clicked() {
					vm.confirmEnableTun()
				}
			}
		})
	})
	if modal.Dismissed() {
		if vm.tunBusy {
			vm.tunModalOpen = true
		} else {
			vm.tunModalOpen = false
			vm.tunModalErr = ""
		}
	}
}

func tunSafetyBullets(goos string, winNeedsRestart bool) []string {
	if goos == "windows" {
		if winNeedsRestart {
			return []string{
				"Windows 下创建 Wintun 虚拟网卡并配置路由需要管理员权限（UAC），请点击下方按钮以管理员身份重启。",
				"自动保留局域网（10/8、172.16/12、192.168/16）与 100.64.0.0/10 等远程隧道网段，不删除原默认路由。",
				"关闭 TUN 或退出 FlyShadow Bar 时自动卸载虚拟网卡并清理全部新增路由。",
			}
		}
		return []string{
			"将通过内置/官方 wintun.dll 创建虚拟网卡（198.18.0.1/16）并添加分片接管路由。",
			"自动保留局域网（10/8、172.16/12、192.168/16）与 100.64.0.0/10 等远程隧道网段，不删除原默认路由。",
			"关闭 TUN 或退出 FlyShadow Bar 时自动销毁虚拟网卡并完整还原路由表。",
		}
	}
	return []string{
		"点击确认后将弹出 macOS 系统管理员密码/触控 ID 授权框，用于创建原生 utun 虚拟网卡与安全路由。",
		"自动保留局域网与 100.64.0.0/10（如 Tailscale 等远程隧道）路由，绝不删除系统原有默认网关。",
		"内置父进程看门狗：关闭 TUN、退出或程序异常终止后 1 秒内自动还原全部路由，避免断网。",
	}
}

func (vm *viewModel) renderModeBar(c *ui.Context, p palette, active core.ProxyMode) {
	options := []struct {
		mode  core.ProxyMode
		label string
	}{
		{core.ProxyModeRule, "规则"},
		{core.ProxyModeGlobal, "全局"},
		{core.ProxyModeDirect, "直连"},
	}

	selectedIdx := 0
	for i, opt := range options {
		if opt.mode == active {
			selectedIdx = i
			break
		}
	}
	applySmartisanWell(ui.Row(c.Key("mode-bar")).Height(smartisanControlHeight).Padding(2.5).Gap(0).AlignItems(ui.Stretch), p, 8).Children(func() {
		for i, opt := range options {
			if i > 0 {
				sepCol := ui.Color{}
				if p.smartisan && i != selectedIdx && (i-1) != selectedIdx {
					sepCol = p.sm.cardDivider
				}
				ui.Box(c).Width(1).Margin(5, 1).Background(sepCol)
			}
			selected := opt.mode == active
			item := ui.Row(c.Key(opt.mode.String())).Grow(1).Padding(0, 6).Radius(6).
				Center().Cursor(ui.CursorPointer)
			if selected {
				if p.smartisan {
					applySmartisanButton(item, p, 6, false)
				} else {
					item.Background(p.card).Border(1, p.borderStrong).Shadow(0, 1, 2, 0, ui.RGBA(0, 0, 0, 0.06))
				}
			} else if item.Hovered() {
				item.Background(p.cardHover.Alpha(0.7))
			}
			item.Children(func() {
				txt := ui.Text(c, opt.label).FontSize(11.5).NoWrap()
				if selected {
					if p.smartisan {
						txt.Bold().TextColor(p.text)
					} else {
						txt.Bold().TextColor(p.accent)
					}
				} else {
					txt.TextColor(p.textMuted)
				}
			})
			if item.Clicked() && !selected {
				nextMode := opt.mode
				vm.runAsync(func() error { return vm.app.eng.SetMode(nextMode) }, "已切换至"+nextMode.Label())
			}
		}
	})
}

type quickTileSpec struct {
	key         string
	label       string
	tooltip     string
	icon        *ui.SVG
	active      bool
	unpowered   bool // 档位已按下锁定，但总隧道尚未连接通电（保持机械凹陷，熄灭 LED 与彩光）
	loading     bool
	unsupported bool
	activeColor ui.Color
	activeSoft  ui.Color
	onClick     func()
}

// renderQuickTile 绘制快捷功能按键：
// 拟物风采用真实锁定式机械按键（关闭凸起待按 / 开启凹陷锁定 + 右上角 LED 灯）；
// 简约风完整保留原版柔色块高亮 Bento 卡片。
func (vm *viewModel) renderQuickTile(c *ui.Context, p palette, spec quickTileSpec) {
	if !p.smartisan {
		bg := p.cardElevated
		bdr := p.border
		iconColor := p.textMuted.Alpha(0.75)
		labelColor := p.textMuted
		active := spec.active && !spec.unsupported
		if active {
			bg = spec.activeSoft
			bdr = spec.activeColor.Alpha(0.55)
			iconColor = spec.activeColor
			labelColor = p.text
		} else if spec.loading {
			bdr = spec.activeColor.Alpha(0.45)
			iconColor = spec.activeColor
			labelColor = p.textSecondary
		} else if spec.unsupported {
			iconColor = p.textMuted.Alpha(0.42)
			labelColor = p.textMuted.Alpha(0.62)
		}
		tile := ui.Column(c.Key(spec.key)).Grow(1).MinWidth(0).
			Padding(6, 6, 6, 6).Gap(4).Radius(9.5).
			Background(bg).Border(1, bdr).AlignItems(ui.Stretch).
			Label(spec.label).Tooltip(spec.tooltip)
		if spec.unsupported {
			tile.Opacity(0.62)
		} else {
			tile.Cursor(ui.CursorPointer)
			if active {
				tile.Shadow(0, 1, 6, 0, spec.activeColor.Alpha(0.14))
			}
			if tile.Hovered() {
				if active {
					tile.Background(spec.activeColor.Alpha(0.22)).Border(1, spec.activeColor.Alpha(0.75))
				} else {
					tile.Background(p.cardHover).Border(1, p.borderStrong)
					iconColor = p.textSecondary
					labelColor = p.textSecondary
				}
			}
		}
		tile.Children(func() {
			ui.Box(c).Height(26).Center().Children(func() {
				if spec.loading {
					ui.Spinner(c).Size(14, 14)
				} else if spec.icon != nil {
					ui.Icon(c, spec.icon).Size(88, 26).TextColor(iconColor)
				}
			})
			ui.Row(c).Center().Children(func() {
				txt := ui.Text(c, spec.label).FontSize(11).TextColor(labelColor).NoWrap()
				if active {
					txt.Bold()
				}
			})
		})
		if tile.Clicked() && spec.onClick != nil {
			spec.onClick()
		}
		return
	}

	iconColor := p.textSecondary.Alpha(0.78)
	labelColor := p.textSecondary

	active := spec.active && !spec.unsupported
	lit := active && !spec.unpowered
	if lit {
		iconColor = spec.activeColor
		labelColor = p.text
	} else if active {
		// 机械按下待命但隧道未通电：保持清晰中性色，不冒充已生效彩光
		iconColor = p.textSecondary
		labelColor = p.text
	} else if spec.loading {
		iconColor = spec.activeColor
		labelColor = p.textSecondary
	} else if spec.unsupported {
		iconColor = p.textMuted.Alpha(0.45)
		labelColor = p.textMuted.Alpha(0.62)
	}

	padTop, padBottom := float32(6), float32(6.5)
	if active {
		// 按下凹陷态视觉微沉 0.5px，增强实体按压反馈
		padTop, padBottom = 6.5, 6
	}

	tile := ui.Column(c.Key(spec.key)).Grow(1).MinWidth(0).
		Padding(padTop, 6, padBottom, 6).Gap(4).Radius(9.5).
		AlignItems(ui.Stretch).
		Label(spec.label).Tooltip(spec.tooltip)

	if spec.unsupported {
		tile.Background(p.sm.cardFooterBg).Border(1, p.border).Opacity(0.55)
	} else {
		tile.Cursor(ui.CursorPointer)
		hovered := tile.Hovered()
		if lit {
			applySmartisanPressed(tile, p, 9.5, spec.activeColor.Alpha(0.42), hovered)
		} else if active {
			applySmartisanPressed(tile, p, 9.5, p.sm.btnBorder, hovered)
		} else if spec.loading {
			applySmartisanPressed(tile, p, 9.5, spec.activeColor.Alpha(0.45), false)
		} else {
			applySmartisanButton(tile, p, 9.5, hovered)
			if hovered {
				iconColor = p.text
				labelColor = p.text
			}
		}
	}

	tile.Children(func() {
		// 右上角精密状态 LED 指示灯（仅在按下且通电生效时发光点亮，否则为暗孔）
		led := ui.Box(c).Absolute().Right(6).Top(5.5).Size(5, 5).Radius(99)
		if lit {
			led.Background(spec.activeColor).Shadow(0, 0, 4.5, 0.45, spec.activeColor.Alpha(0.80))
		} else if !spec.unsupported {
			led.Background(p.sm.swLedOff)
		}

		// 上半部：宽幅矢量图形直接铺满横向视觉区
		ui.Box(c).Height(24).Center().Children(func() {
			if spec.loading {
				ui.Spinner(c).Size(13, 13)
			} else if spec.icon != nil {
				ui.Icon(c, spec.icon).Size(84, 24).TextColor(iconColor)
			}
		})

		// 下半部：文字水平居中对齐
		ui.Row(c).Center().Children(func() {
			txt := ui.Text(c, spec.label).FontSize(10.5).TextColor(labelColor).NoWrap()
			if active {
				txt.Bold()
			}
		})
	})

	if tile.Clicked() && spec.onClick != nil {
		spec.onClick()
	}
}

func (vm *viewModel) renderNodesView(c *ui.Context, p palette) {
	snap := vm.snap

	// 搜索与图标工具栏（统一 28px 标准高度 + 微凹输入槽）
	ui.Row(c).AlignItems(ui.Center).Gap(6).Children(func() {
		applySmartisanInput(ui.SearchField(c.Key("node-search"), &vm.searchQuery).Grow(1).Placeholder("搜索节点…"), p)

		starTip := "只看收藏"
		starIcon := svgStarOutline
		if vm.onlyStarred {
			starTip = "显示全部"
			starIcon = svgStarFilled
		}
		if renderToolbarIconBtn(c, p, "filter-star", "收藏", starTip, starIcon, vm.onlyStarred, p.starGold, p.warningSoft, p.warning, false) {
			vm.onlyStarred = !vm.onlyStarred
		}

		sortTip := "按延迟排序"
		if vm.sortByDelay {
			sortTip = "默认排序"
		}
		if renderToolbarIconBtn(c, p, "sort-nodes", "按延迟排序", sortTip, svgSortAsc, vm.sortByDelay, p.accent, p.accentSoft, p.borderStrong, false) {
			vm.sortByDelay = !vm.sortByDelay
		}

		pingBtn := ui.Box(c.Key("btn-ping")).Size(smartisanControlHeight, smartisanControlHeight).Center().Label("测速").Tooltip("测速")
		if snap.Pinging {
			applySmartisanPressed(pingBtn, p, 7.5, p.borderStrong, false)
		} else {
			pingBtn.Cursor(ui.CursorPointer)
			applySmartisanButton(pingBtn, p, 7.5, pingBtn.Hovered())
		}
		pingBtn.Children(func() {
			if snap.Pinging {
				ui.Spinner(c).Size(13, 13)
			} else {
				ui.Icon(c, svgGauge).Size(14.5, 14.5).TextColor(p.textSecondary)
			}
		})
		if !snap.Pinging && pingBtn.Clicked() {
			vm.runAsync(func() error {
				_, err := vm.app.eng.PingAll(context.Background())
				return err
			}, "测速完成")
		}
	})

	filtered := vm.filteredNodes()

	// 分区标题栏（拟物风左标题+右总数；简约风保留简洁总数行）
	ui.Row(c).AlignItems(ui.Center).Padding(0, 4).Gap(8).Children(func() {
		if p.smartisan {
			ui.Text(c, "节点列表").FontSize(11).FontWeight(500).TextColor(p.textMuted).NoWrap()
			ui.Spacer(c)
			if snap.Pinging {
				ui.Text(c, fmt.Sprintf("%d/%d", snap.PingCompleted, snap.PingTotal)).FontSize(10.5).Bold().FontFeatures("tnum").TextColor(p.accent).NoWrap()
			}
			summary := fmt.Sprintf("共 %d 个节点", len(snap.Nodes))
			if len(filtered) != len(snap.Nodes) {
				summary = fmt.Sprintf("显示 %d / %d 个节点", len(filtered), len(snap.Nodes))
			}
			ui.Text(c, summary).FontSize(10.5).FontFeatures("tnum").TextColor(p.textMuted).NoWrap()
		} else {
			summary := fmt.Sprintf("共 %d 个节点", len(snap.Nodes))
			if len(filtered) != len(snap.Nodes) {
				summary = fmt.Sprintf("显示 %d / %d 个节点", len(filtered), len(snap.Nodes))
			}
			ui.Text(c, summary).FontSize(10.5).TextColor(p.textMuted)
			ui.Spacer(c)
			if snap.Pinging {
				ui.Text(c, fmt.Sprintf("%d/%d", snap.PingCompleted, snap.PingTotal)).FontSize(10.5).TextColor(p.accent)
			}
		}
	})

	// 拟物风使用整块圆角分组大卡片 + 内部 1px 细横线；简约风保留原版独立行卡片
	ui.Scroll(c.Key("node-scroll")).Grow(1).Margin(0, -10, 0, 0).Children(func() {
		if !p.smartisan {
			ui.Column(c).Gap(4).Padding(0, 10, 6, 0).Children(func() {
				if len(filtered) == 0 {
					emptyText := "无匹配节点"
					if len(snap.Nodes) == 0 {
						emptyText = "暂无节点"
					}
					ui.Column(c).Padding(32, 16).Center().Children(func() {
						ui.Text(c, emptyText).FontSize(12.5).TextColor(p.textMuted)
					})
					return
				}
				for _, node := range filtered {
					vm.renderNodeRow(c, p, node)
				}
			})
			return
		}
		ui.Column(c).Padding(0, 10, 6, 0).Children(func() {
			if len(filtered) == 0 {
				emptyText := "无匹配节点"
				if len(snap.Nodes) == 0 {
					emptyText = "暂无节点"
				}
				applySmartisanCard(ui.Column(c).Padding(30, 16).Center(), p, 12).Children(func() {
					ui.Text(c, emptyText).FontSize(12.5).TextColor(p.textMuted)
				})
				return
			}
			applySmartisanCard(ui.Column(c).Clip(), p, 12).Children(func() {
				for i, node := range filtered {
					if i > 0 {
						ui.Box(c).Padding(0, 12).Children(func() {
							renderSmartisanDivider(c, p)
						})
					}
					vm.renderNodeRow(c, p, node)
				}
			})
		})
	})
}

func (vm *viewModel) renderNodeRow(c *ui.Context, p palette, node engine.NodeSnapshot) {
	row := ui.Row(c.Key(node.ID)).AlignItems(ui.Center).Gap(8).Cursor(ui.CursorPointer)
	if p.smartisan {
		row.Padding(7.5, 11)
		if node.Selected {
			row.Background(p.cardSelected)
		} else if row.Hovered() {
			row.Background(p.cardHover)
		}
	} else {
		bg := p.card
		bdr := p.border
		if node.Selected {
			bg = p.cardSelected
			bdr = p.borderStrong
		}
		row.Padding(6.5, 10).Radius(9.5).Background(bg).Border(1, bdr)
		if !node.Selected && row.Hovered() {
			row.Background(p.cardHover)
		}
	}

	row.Children(func() {
		// 拟物风选中态左侧悬浮精密蓝光灯柱
		if p.smartisan && node.Selected {
			ui.Box(c).Absolute().Left(3).Top(9).Bottom(9).Width(2.5).Radius(99).
				Background(p.accent).Shadow(0, 0, 4.5, 0.3, p.accent.Alpha(0.65))
		}

		starIcon := svgStarOutline
		starColor := p.textMuted
		if node.Starred {
			starIcon = svgStarFilled
			starColor = p.starGold
		}
		starBox := ui.Box(c.Key("star")).Size(22, 22).Center().Radius(5).Cursor(ui.CursorPointer)
		if starBox.Hovered() {
			starBox.Background(p.pillBg)
		}
		starBox.Children(func() {
			ui.Icon(c, starIcon).Size(13, 13).TextColor(starColor)
		})
		if starBox.Clicked() {
			id := node.ID
			vm.runAsync(func() error {
				_, err := vm.app.eng.ToggleStar(id)
				return err
			}, "")
		}

		// 中间节点名称与协议标签（紧凑排布，MinWidth(0) 防止长节点名挤压右侧延迟区）
		infoBox := ui.Column(c.Key("select")).Grow(1).MinWidth(0).Gap(2).Cursor(ui.CursorPointer)
		infoBox.Children(func() {
			ui.Row(c).AlignItems(ui.Center).Gap(5).Children(func() {
				title := ui.Text(c, node.DisplayName).FontSize(12.5).TextColor(p.text).Ellipsis("…")
				if node.Selected {
					title.Bold().TextColor(p.accent)
				}
				if node.EnableQuic {
					renderMiniTag(c, p, "UDP加速", p.success, p.successSoft)
				}
				if node.NativeUDP {
					renderMiniTag(c, p, "UDP", p.purple, p.purpleSoft)
				}
				if node.TrafficRate > 0 && node.TrafficRate != 1 {
					renderMiniTag(c, p, fmt.Sprintf("%.1fx", node.TrafficRate), p.textSecondary, p.pillBg)
				}
			})
			if node.Description != "" {
				ui.Text(c, node.Description).FontSize(10).TextColor(p.textMuted).Ellipsis("…")
			}
		})
		if infoBox.Clicked() {
			id := node.ID
			name := node.DisplayName
			vm.runAsync(func() error { return vm.app.eng.SelectNode(id) }, "已切换至 "+name)
		}

		triggerPing := func() {
			id := node.ID
			vm.runAsync(func() error {
				_, err := vm.app.eng.PingNode(id)
				return err
			}, "")
		}

		if node.EnableQuic {
			// 支持 UDP 加速的节点：上下两行同时展示 TCP 与 UDP 加速延迟，便于直接对比
			tcpMs := node.TCPDelayMs
			if tcpMs == 0 && node.UDPDelayMs == 0 && node.DelayMs != 0 {
				tcpMs = node.DelayMs
			}
			udpMs := node.UDPDelayMs
			tcpTesting := node.TCPTesting || (node.Testing && !node.TCPTesting && !node.UDPTesting)
			udpTesting := node.UDPTesting || (node.Testing && !node.TCPTesting && !node.UDPTesting)

			delayCol := ui.Column(c.Key("delay")).Shrink(0).Gap(3).AlignItems(ui.Stretch).
				Cursor(ui.CursorPointer).Tooltip("点击测速（同时测试 TCP 与 UDP 加速延迟）")
			delayCol.Children(func() {
				renderNodeDelayRow(c, p, "TCP", tcpMs, tcpTesting)
				renderNodeDelayRow(c, p, "UDP", udpMs, udpTesting)
			})
			if delayCol.Clicked() {
				triggerPing()
			}
		} else {
			tcpMs := node.TCPDelayMs
			if tcpMs == 0 && node.DelayMs != 0 {
				tcpMs = node.DelayMs
			}
			tcpTesting := node.TCPTesting || node.Testing
			delayText := FormatDelay(tcpMs, tcpTesting)
			delayColor, delayBg := delayColors(tcpMs, tcpTesting, p)
			delayPill := ui.Row(c.Key("delay")).Shrink(0).MinWidth(82).Padding(3.5, 7).Radius(6.5).
				Background(delayBg).Center().Gap(4).Cursor(ui.CursorPointer).
				Tooltip("点击测速")
			if p.smartisan {
				bottomHi := ui.RGBA(255, 255, 255, 0.72)
				if p.sm.dark {
					bottomHi = ui.RGBA(255, 255, 255, 0.06)
				}
				delayPill.Border(0.75, delayColor.Alpha(0.28)).
					InsetShadow(0, 1, 2, 0, p.sm.wellInsetShadow).
					InsetShadow(0, -0.75, 0, 0, bottomHi)
			}
			delayPill.Children(func() {
				if tcpTesting {
					ui.Spinner(c).Size(10, 10)
				}
				ui.Text(c, delayText).FontSize(11).Bold().FontFeatures("tnum").TextColor(delayColor).NoWrap()
			})
			if delayPill.Clicked() {
				triggerPing()
			}
		}
	})
}

// renderNodeDelayRow 绘制支持 UDP 加速节点的单条协议延迟铭牌（拟物微凹刻度槽 / 简约柔色胶囊）。
func renderNodeDelayRow(c *ui.Context, p palette, proto string, delayMs int64, testing bool) {
	fg, bg := delayColors(delayMs, testing, p)
	row := ui.Row(c.Key(proto)).MinWidth(82).Padding(1.5, 6).Radius(5).
		Background(bg).AlignItems(ui.Center).Gap(5)
	if p.smartisan {
		bottomHi := ui.RGBA(255, 255, 255, 0.72)
		if p.sm.dark {
			bottomHi = ui.RGBA(255, 255, 255, 0.06)
		}
		row.Border(0.75, fg.Alpha(0.26)).
			InsetShadow(0, 0.8, 1.5, 0, p.sm.wellInsetShadow).
			InsetShadow(0, -0.5, 0, 0, bottomHi)
	}
	row.Children(func() {
		ui.Text(c, proto).FontSize(9).Bold().TextColor(fg.Alpha(0.78)).NoWrap()
		ui.Spacer(c)
		if testing {
			ui.Spinner(c).Size(9, 9)
		} else {
			ui.Text(c, FormatDelay(delayMs, false)).FontSize(10).Bold().FontFeatures("tnum").TextColor(fg).NoWrap()
		}
	})
}

func (vm *viewModel) renderSettingsView(c *ui.Context, p palette) {
	snap := vm.snap
	if !vm.portDirty {
		vm.portDraft = strconv.Itoa(snap.ProxyPort)
	}
	if !vm.openAtLoginSet && vm.app != nil {
		vm.openAtLogin = mygo.App.OpenAtLogin()
		vm.openAtLoginSet = true
	}

	ui.Scroll(c.Key("settings-scroll")).Grow(1).Margin(0, -10, 0, 0).Children(func() {
		ui.Column(c).Gap(8).Padding(0, 10, 10, 0).Children(func() {

			// 1. 本地代理设置卡片
			renderSectionCard(c, p, "本地代理", func() {
				ui.Row(c).AlignItems(ui.Center).Gap(6).Children(func() {
					ui.Text(c, "代理端口").Grow(1).FontSize(12.5).TextColor(p.text)
					inp := applySmartisanInput(ui.TextInput(c.Key("port-input"), &vm.portDraft).Width(80).FontFeatures("tnum"), p)
					if inp.Changed() {
						vm.portDirty = true
					}
					saveClicked := renderToolbarIconBtn(c, p, "save-port", "应用", "保存并应用代理端口", svgCheck, vm.portDirty, p.accent, p.accentSoft, p.borderStrong, false)
					if saveClicked || inp.Submitted() {
						port, err := strconv.Atoi(strings.TrimSpace(vm.portDraft))
						if err != nil || port <= 0 || port > 65535 {
							vm.showToast("端口号需在 1-65535 之间")
						} else {
							vm.portDirty = false
							allowLAN := snap.AllowLAN
							vm.runAsync(func() error {
								return vm.app.eng.UpdateLocalProxySettings(port, allowLAN)
							}, fmt.Sprintf("端口已改为 %d", port))
						}
					}
					if renderToolbarIconBtn(c, p, "copy-proxy", "复制代理命令", "复制终端代理环境变量", svgCopy, false, p.accent, p.accentSoft, p.borderStrong, false) {
						cmd := fmt.Sprintf("export http_proxy=http://127.0.0.1:%d https_proxy=http://127.0.0.1:%d all_proxy=socks5://127.0.0.1:%d",
							snap.ProxyPort, snap.ProxyPort, snap.ProxyPort)
						if vm.app != nil {
							mygo.Clipboard.WriteText(cmd)
						}
						vm.showToast("已复制代理命令")
					}
				})

				renderSmartisanDivider(c, p)
				allowLAN := snap.AllowLAN
				renderSettingSwitch(c, p, "sw-lan", "允许局域网连接", "监听 0.0.0.0，供同网络设备使用", &allowLAN, func(v bool) {
					port := snap.ProxyPort
					vm.runAsync(func() error {
						return vm.app.eng.UpdateLocalProxySettings(port, v)
					}, toggleToast("局域网连接", v))
				})

				renderSmartisanDivider(c, p)
				tunActive := snap.TunActive
				tunDesc := "接管不遵循系统代理的桌面应用与命令行流量（支持全机抓包）"
				if snap.TunActive && snap.TunDevice != "" {
					tunDesc = fmt.Sprintf("已启用 · 虚拟网卡 %s（路由 %d 条，退出自动还原）", snap.TunDevice, snap.TunRouteCount)
				} else if snap.TunStarting || vm.tunBusy {
					tunDesc = "正在请求权限并创建虚拟网卡…"
				} else if snap.TunLastError != "" {
					tunDesc = "上次异常: " + snap.TunLastError
				}
				renderSettingSwitch(c, p, "sw-tun", "TUN 虚拟网卡模式", tunDesc, &tunActive, func(v bool) {
					vm.requestToggleTun(v)
				})

				renderSmartisanDivider(c, p)
				autoSys := snap.AutoSetSysProxy
				renderSettingSwitch(c, p, "sw-auto-sys", "启动时自动开启系统代理", "退出时自动关闭", &autoSys, func(v bool) {
					vm.runAsync(func() error {
						return vm.app.eng.SetAutoSysProxyOnStartUp(v)
					}, toggleToast("自动系统代理", v))
				})

				if snap.SysProxyServiceSelectionSupported {
					renderSmartisanDivider(c, p)
					vm.renderSysProxyServicesSection(c, p, snap)
				}

				if snap.ProxyAuthEnabled {
					ui.Text(c, "已启用本地代理鉴权").FontSize(11).TextColor(p.textMuted)
				}
			})

			// 2. 网络与分流设置卡片
			renderSectionCard(c, p, "网络与分流", func() {
				ipv6 := snap.IPv6Enable
				renderSettingSwitch(c, p, "sw-ipv6", "启用 IPv6", "", &ipv6, func(v bool) {
					vm.runAsync(func() error {
						return vm.app.eng.UpdateNetworkSettings(v, snap.UseBuildInDNS, snap.DirectConnPriority)
					}, toggleToast("IPv6", v))
				})

				renderSmartisanDivider(c, p)
				dns := snap.UseBuildInDNS
				renderSettingSwitch(c, p, "sw-dns", "内置 DNS", "", &dns, func(v bool) {
					vm.runAsync(func() error {
						return vm.app.eng.UpdateNetworkSettings(snap.IPv6Enable, v, snap.DirectConnPriority)
					}, toggleToast("内置 DNS", v))
				})

				renderSmartisanDivider(c, p)
				directPrio := snap.DirectConnPriority
				renderSettingSwitch(c, p, "sw-dprio", "直连优先", "", &directPrio, func(v bool) {
					vm.runAsync(func() error {
						return vm.app.eng.UpdateNetworkSettings(snap.IPv6Enable, snap.UseBuildInDNS, v)
					}, toggleToast("直连优先", v))
				})

				renderSmartisanDivider(c, p)
				ui.Row(c).AlignItems(ui.Center).Gap(6).Children(func() {
					geoState := "未加载 GeoIP"
					if snap.GeoIPLoaded {
						geoState = "已加载 GeoIP"
					}
					ui.Text(c, fmt.Sprintf("%d 条生效规则 · %s", snap.RuleCount, geoState)).
						Grow(1).FontSize(11.5).TextColor(p.textMuted).Ellipsis("…")
					if renderToolbarIconBtn(c, p, "btn-view-active-rules", "查看规则", "查看全部生效分流规则", svgListSearch, false, p.accent, p.accentSoft, p.borderStrong, false) {
						vm.openActiveRulesModal()
					}
					if renderToolbarIconBtn(c, p, "btn-reload-cfg", "重载配置", "重载配置", svgRefresh, false, p.accent, p.accentSoft, p.borderStrong, false) {
						vm.runAsync(func() error { return vm.app.eng.Reload() }, "配置已重载")
					}
				})
			})

			// 3. 界面与系统偏好卡片
			renderSectionCard(c, p, "界面与偏好", func() {
				themeIdx := themeModeToIndex(vm.currentPrefs().ThemeMode)
				ui.Row(c).AlignItems(ui.Center).Gap(8).Children(func() {
					ui.Text(c, "外观").Grow(1).FontSize(12.5).TextColor(p.text)
					if renderSegmented(c.Key("theme-seg"), p, &themeIdx, "跟随系统", "浅色", "深色").Changed() {
						mode := indexToThemeMode(themeIdx)
						if vm.app != nil {
							vm.app.setThemeMode(mode)
						}
					}
				})

				renderSmartisanDivider(c, p)
				renderUIStylePicker(c, p, vm.currentUIStyle(), func(nextStyle string) {
					if vm.app != nil {
						vm.app.setUIStyle(nextStyle)
					} else {
						vm.uiStyleOverride = nextStyle
					}
				})

				if runtime.GOOS == "darwin" {
					renderSmartisanDivider(c, p)
					showSpeed := vm.currentPrefs().ShowTraySpeed
					renderSettingSwitch(c, p, "sw-tray-speed", "菜单栏显示网速", "每 3 秒更新上下行速率", &showSpeed, func(v bool) {
						if vm.app != nil {
							vm.app.setShowTraySpeed(v)
						}
					})
				}

				renderSmartisanDivider(c, p)
				login := vm.openAtLogin
				renderSettingSwitch(c, p, "sw-autostart", "开机自启", "登录后静默运行", &login, func(v bool) {
					vm.openAtLogin = v
					if vm.app != nil {
						if err := mygo.App.SetOpenAtLogin(v); err != nil {
							vm.openAtLogin = mygo.App.OpenAtLogin()
							vm.showToast("设置失败: " + err.Error())
						} else {
							vm.showToast(toggleToast("开机自启", v))
						}
					}
				})
			})

			// 4. 关于与更新卡片
			renderSectionCard(c, p, "关于与更新", func() {
				renderKVRow(c, p, "客户端版本", version.Full())
				renderKVRow(c, p, "核心版本", nonEmpty(snap.CoreVersion, "未知"))
				renderKVRow(c, p, "核心路径", nonEmpty(snap.CoreLibPath, "未检测到"))
				renderKVRow(c, p, "配置文件", nonEmpty(snap.ConfigPath, "未知"))

				logPath := ""
				if vm.app != nil {
					logPath = vm.app.logFilePath()
				} else {
					logPath, _ = config.DefaultLogPath()
				}
				ui.Row(c).AlignItems(ui.Center).Gap(8).Children(func() {
					ui.Column(c).Grow(1).Gap(2).Children(func() {
						ui.Text(c, "程序日志").FontSize(11).TextColor(p.textMuted)
						ui.Text(c, nonEmpty(logPath, "未启用")).FontSize(11.5).TextColor(p.textSecondary).Wrap()
					})
					if renderToolbarIconBtn(c, p, "btn-open-logs", "打开目录", "在文件管理器中定位程序日志文件", svgFolder, false, p.accent, p.accentSoft, p.borderStrong, false) {
						if vm.app != nil {
							vm.app.openLogDirectory()
						}
					}
				})

				renderSmartisanDivider(c, p)
				ui.Row(c).AlignItems(ui.Center).Gap(8).Children(func() {
					cliDesc := "未链接"
					cliColor := p.textMuted
					if vm.cliStatusLoaded && vm.cliStatus.Installed {
						cliDesc = nonEmpty(vm.cliStatus.Detail, vm.cliStatus.LinkPath)
						if vm.cliStatus.InPATH {
							cliColor = p.textSecondary
						} else {
							cliColor = p.warning
						}
					}
					ui.Column(c).Grow(1).Gap(2).Children(func() {
						ui.Text(c, "命令行 (fsbar)").FontSize(11).TextColor(p.textMuted)
						ui.Text(c, cliDesc).FontSize(11.5).TextColor(cliColor).Wrap()
					})
					btnLabel := "链接到 PATH"
					if vm.cliStatusLoaded && vm.cliStatus.Installed {
						btnLabel = "重新链接"
					}
					cliTip := "将 fsbar 命令行链接到系统 PATH"
					if vm.cliStatusLoaded && vm.cliStatus.Installed {
						cliTip = "重新链接 fsbar 命令行到系统 PATH"
					}
					if renderToolbarIconBtn(c, p, "btn-install-cli", btnLabel, cliTip, svgLink, false, p.accent, p.accentSoft, p.borderStrong, vm.cliInstalling) {
						if vm.app != nil {
							vm.cliInstalling = true
							vm.app.installCLILink()
						}
					}
				})

				renderSmartisanDivider(c, p)
				vm.renderUpdateSection(c, p)
			})
		})
	})
}

func (vm *viewModel) renderSysProxyServicesSection(c *ui.Context, p palette, snap engine.Snapshot) {
	excludedSet := make(map[string]struct{}, len(snap.SysProxyExcludedServices))
	for _, s := range snap.SysProxyExcludedServices {
		excludedSet[s] = struct{}{}
	}

	type svcRow struct {
		name     string
		excluded bool
		missing  bool
	}
	rows := make([]svcRow, 0, len(snap.SysProxyServices)+len(snap.SysProxyExcludedServices))
	seen := make(map[string]struct{}, len(snap.SysProxyServices))
	activeCount := 0
	for _, s := range snap.SysProxyServices {
		seen[s] = struct{}{}
		_, ex := excludedSet[s]
		if !ex {
			activeCount++
		}
		rows = append(rows, svcRow{name: s, excluded: ex})
	}
	for _, ex := range snap.SysProxyExcludedServices {
		if _, ok := seen[ex]; ok {
			continue
		}
		rows = append(rows, svcRow{name: ex, excluded: true, missing: true})
	}

	desc := "取消勾选将跳过该网卡并清理其本机代理"
	if len(snap.SysProxyServices) > 0 {
		desc = fmt.Sprintf("已启用 %d/%d 个 · 取消勾选将跳过并清理该网卡本机代理", activeCount, len(snap.SysProxyServices))
	}

	ui.Column(c.Key("sysproxy-services")).Gap(7).Children(func() {
		ui.Row(c).AlignItems(ui.Center).Gap(8).Children(func() {
			ui.Column(c).Grow(1).Gap(2).Children(func() {
				ui.Text(c, "系统代理作用网卡").FontSize(12.5).TextColor(p.text)
				ui.Text(c, desc).FontSize(11).TextColor(p.textMuted).Wrap()
			})
			if renderToolbarIconBtn(c, p, "btn-refresh-sysproxy-svcs", "刷新网卡", "刷新系统网络服务列表", svgRefresh, false, p.accent, p.accentSoft, p.borderStrong, false) {
				vm.runAsync(func() error {
					_, err := vm.app.eng.SysProxyServices(true)
					return err
				}, "已刷新网卡列表")
			}
		})

		if len(rows) == 0 {
			ui.Text(c, "未检测到可用网络服务，可点击右侧按钮刷新").FontSize(11).TextColor(p.textMuted)
			return
		}

		ui.Column(c).Gap(5).Children(func() {
			for i, row := range rows {
				svcName := row.name
				enabled := !row.excluded
				rowKey := fmt.Sprintf("sysproxy-svc-%d", i)
				applySmartisanWell(ui.Row(c.Key(rowKey)).AlignItems(ui.Center).Gap(8).Padding(6, 9), p, 8).
					Children(func() {
						ui.Row(c).Grow(1).AlignItems(ui.Center).Gap(6).Children(func() {
							nameColor := p.text
							if row.excluded {
								nameColor = p.textMuted
							}
							ui.Text(c, svcName).FontSize(12).TextColor(nameColor).Ellipsis("…")
							if row.excluded {
								renderMiniTag(c, p, "已排除", p.warning, p.warningSoft)
							}
							if row.missing {
								renderMiniTag(c, p, "未检测到", p.textMuted, p.pillBg)
							}
						})
						if renderSmartisanSwitch(c, p, rowKey+"-sw", svcName, "", &enabled, false).Changed() {
							next := enabled
							toast := "已启用 " + svcName
							if !next {
								toast = "已排除 " + svcName
							}
							vm.runAsync(func() error {
								_, err := vm.app.eng.SetSysProxyServiceEnabled(svcName, next)
								return err
							}, toast)
						}
					})
			}
		})
	})
}

func (vm *viewModel) checkUpdate() {
	if vm.app == nil || vm.checkingUpdate || vm.updateDownloading {
		return
	}
	vm.checkingUpdate = true
	vm.updateErr = ""

	// 正式打包且安装目录可写时，优先使用 MyGo 签名增量更新清单；
	// 开发态或只读目录平滑回退到 GitHub Releases API 检查。
	if vm.app.updates != nil && vm.app.updates.enabled() {
		vm.updateNativeEnabled = true
		updates := vm.app.updates
		go func() {
			st, err := updates.Check(context.Background())
			vm.app.updateWindow(func() {
				vm.checkingUpdate = false
				if err != nil {
					vm.updateErr = err.Error()
					return
				}
				vm.applyNativeUpdateStatus(st)
				if st.Available == "" && !st.Installed {
					vm.updateResult = &updater.CheckResult{
						CurrentVersion: st.Version,
						HasUpdate:      false,
					}
				}
			})
			mygo.RunOnMain(func() { vm.app.refreshTrayMenu() })
		}()
		return
	}

	repo := vm.currentPrefs().UpdateRepo
	var localProxy string
	if vm.app.eng != nil {
		localProxy = vm.app.eng.LocalProxyURL()
	}
	go func() {
		ctx, cancel := context.WithTimeout(context.Background(), 25*time.Second)
		defer cancel()
		res, err := updater.CheckWithProxy(ctx, repo, version.Version, localProxy)
		vm.app.updateWindow(func() {
			vm.checkingUpdate = false
			if err != nil {
				vm.updateErr = "检查更新失败: " + err.Error()
				return
			}
			vm.updateResult = res
		})
	}()
}

func (vm *viewModel) installNativeUpdate() {
	if vm.app == nil || vm.app.updates == nil || vm.updateDownloading || !vm.canInstallUpdate() {
		return
	}
	if vm.app.updateProgressReset != nil {
		vm.app.updateProgressReset()
	}
	vm.updateDownloading = true
	vm.updateDownloaded = 0
	vm.updateTotal = 0
	vm.updateErr = ""

	ctx, cancel := context.WithCancel(context.Background())
	vm.updateCancel = cancel
	updates := vm.app.updates
	go func() {
		defer cancel()
		st, err := updates.Install(ctx)
		vm.app.updateWindow(func() {
			vm.updateCancel = nil
			vm.updateDownloading = false
			if err != nil {
				vm.updateErr = err.Error()
				return
			}
			vm.applyNativeUpdateStatus(st)
			vm.showToast("更新已就绪，重启后生效")
		})
		mygo.RunOnMain(func() { vm.app.refreshTrayMenu() })
	}()
}

func (vm *viewModel) cancelUpdateDownload() {
	if vm.updateCancel != nil {
		vm.updateCancel()
	}
	if vm.app != nil && vm.app.updates != nil {
		vm.app.updates.CancelInstall()
	}
}

func (vm *viewModel) restartForUpdate() {
	if vm.app == nil || vm.app.updates == nil {
		return
	}
	if err := vm.app.updates.Restart(); err != nil {
		vm.updateErr = err.Error()
	}
}

func (vm *viewModel) filteredNodes() []engine.NodeSnapshot {
	q := strings.ToLower(strings.TrimSpace(vm.searchQuery))
	out := make([]engine.NodeSnapshot, 0, len(vm.snap.Nodes))
	for _, n := range vm.snap.Nodes {
		if vm.onlyStarred && !n.Starred {
			continue
		}
		if q != "" {
			if !strings.Contains(strings.ToLower(n.DisplayName), q) &&
				!strings.Contains(strings.ToLower(n.Name), q) &&
				!strings.Contains(strings.ToLower(n.Description), q) &&
				!strings.Contains(strconv.Itoa(n.ID), q) {
				continue
			}
		}
		out = append(out, n)
	}

	sort.SliceStable(out, func(i, j int) bool {
		if vm.sortByDelay {
			di, dj := out[i].DelayMs, out[j].DelayMs
			if di <= 0 && dj <= 0 {
				return out[i].Starred && !out[j].Starred
			}
			if di <= 0 {
				return false
			}
			if dj <= 0 {
				return true
			}
			return di < dj
		}
		if out[i].Starred != out[j].Starred {
			return out[i].Starred
		}
		return false
	})
	return out
}

func (vm *viewModel) currentPrefs() config.AppPrefs {
	if vm.app != nil {
		return vm.app.prefs
	}
	return config.AppPrefs{ThemeMode: "system", UIStyle: vm.uiStyleOverride}
}

func (vm *viewModel) currentUIStyle() string {
	if vm.uiStyleOverride != "" {
		return config.NormalizeUIStyle(vm.uiStyleOverride)
	}
	return config.NormalizeUIStyle(vm.currentPrefs().UIStyle)
}

func (vm *viewModel) runAsync(fn func() error, okToast string) {
	if vm.app == nil || vm.app.eng == nil {
		return
	}
	go func() {
		err := fn()
		vm.app.updateWindow(func() {
			if err != nil {
				vm.showToast(err.Error())
			} else if okToast != "" {
				vm.showToast(okToast)
			}
		})
	}()
}

func renderToolbarIconBtn(c *ui.Context, p palette, key, label, tip string, svg *ui.SVG, active bool, activeFg, activeBg, activeBorder ui.Color, disabled bool) bool {
	btn := ui.ButtonBase(c.Key(key)).Size(smartisanControlHeight, smartisanControlHeight).
		AlignItems(ui.Center).Center().Label(label)
	if tip != "" {
		btn.Tooltip(tip)
	}
	fg := p.textSecondary
	hovered := !disabled && btn.Hovered()
	if active {
		if p.smartisan {
			// 拟物风激活态呈现物理按下凹陷锁定感 + 右上角发光指示点
			applySmartisanPressed(btn, p, 7.5, activeBorder, hovered)
		} else {
			btn.Radius(8).Background(activeBg).Border(1, activeBorder)
		}
		fg = activeFg
	} else {
		applySmartisanButton(btn, p, 7.5, hovered)
	}
	if disabled {
		btn.Disabled(true).Opacity(0.5)
	} else {
		btn.Cursor(ui.CursorPointer)
		if !active && hovered {
			fg = p.text
		}
	}
	btn.Children(func() {
		ui.Icon(c, svg).Size(14, 14).TextColor(fg)
		if p.smartisan && active {
			ui.Box(c).Absolute().Right(3.5).Top(3.5).Size(4.5, 4.5).Radius(99).
				Background(activeFg).Shadow(0, 0, 4, 0.3, activeFg.Alpha(0.75))
		}
	})
	return !disabled && btn.Clicked()
}

func renderPill(c *ui.Context, p palette, text string, fg, bg ui.Color) {
	renderStylePill(c, p, text, fg, bg)
}

func renderMiniTag(c *ui.Context, p palette, text string, fg, bg ui.Color) {
	renderStyleMiniTag(c, p, text, fg, bg)
}

func renderSectionCard(c *ui.Context, p palette, title string, body func()) {
	renderSmartisanGroup(c, p, title, "", body)
}

func renderSettingSwitch(c *ui.Context, p palette, key, title, desc string, val *bool, onChange func(bool)) {
	ui.Row(c.Key(key)).AlignItems(ui.Center).Gap(10).Children(func() {
		ui.Column(c).Grow(1).Gap(2).Children(func() {
			ui.Text(c, title).FontSize(12.5).FontWeight(500).TextColor(p.text)
			if desc != "" {
				ui.Text(c, desc).FontSize(11).TextColor(p.textMuted)
			}
		})
		if renderSmartisanSwitch(c, p, key+"-sw", title, "", val, false).Changed() {
			onChange(*val)
		}
	})
}

// applyPointerCursor 在控件未禁用时设置手型指针，禁用态保持默认指针。
func applyPointerCursor(el ui.Element, disabled bool) ui.Element {
	if !disabled {
		el.Cursor(ui.CursorPointer)
	}
	return el
}

// renderSegmented 使用 SegmentedBase 渲染锤子风格凹槽物理分段切换控件，并为每个分段项显式设置手型光标，
// 避免 mygo 内置 Segmented 子项截断外层 CursorPointer 继承。
func renderSegmented(c *ui.Context, p palette, selected *int, labels ...string) ui.Element {
	return renderSegmentedWithPadX(c, p, selected, 0, labels...)
}

func renderSegmentedWithPadX(c *ui.Context, p palette, selected *int, padX float32, labels ...string) ui.Element {
	t := c.Theme()
	if padX <= 0 {
		padX = t.Space(3.2)
	}
	parts := ui.SegmentedBase(c, selected, len(labels))
	g := parts.Track
	applySmartisanWell(g.Height(smartisanControlHeight).AlignItems(ui.Stretch).Padding(2.5).Gap(0), p, 7.5)
	segRadius := float32(5.5)
	g.Children(func() {
		for i, label := range labels {
			if i > 0 {
				sepCol := ui.Color{}
				if p.smartisan && i != *selected && (i-1) != *selected {
					sepCol = p.sm.cardDivider
				}
				ui.Box(c).Width(1).Margin(4.5, 1).Background(sepCol)
			}
			s := parts.Segment(i)
			s.Padding(0, padX).Center().Radius(segRadius).Cursor(ui.CursorPointer)
			if i == *selected {
				if p.smartisan {
					applySmartisanButton(s, p, segRadius, false)
				} else {
					selBg := t.Background
					if t.Dark {
						selBg = t.SurfacePressed
					}
					s.Background(selBg).Shadow(0, 1, 2, 0, ui.RGBA(0, 0, 0, 0.12))
				}
			} else if s.Hovered() {
				s.Background(p.cardHover.Alpha(0.75))
			}
			s.Children(func() {
				txt := ui.Text(c, label).FontSize(11.5).SingleLine()
				if i == *selected {
					if p.smartisan {
						txt.Bold().TextColor(p.text)
					} else {
						txt.TextColor(p.text)
					}
				} else {
					txt.TextColor(p.textMuted)
				}
			})
		}
	})
	return g
}

func renderKVRow(c *ui.Context, p palette, label, val string) {
	ui.Column(c).Gap(2).Children(func() {
		ui.Text(c, label).FontSize(11).TextColor(p.textMuted)
		ui.Text(c, val).FontSize(11.5).TextColor(p.textSecondary).Wrap()
	})
}

func stateDotColor(state engine.TunnelState, p palette) ui.Color {
	switch state {
	case engine.StateConnected:
		return p.success
	case engine.StateConnecting:
		return p.warning
	case engine.StateError:
		return p.danger
	default:
		return p.textMuted
	}
}

func stateBgColor(state engine.TunnelState, p palette) ui.Color {
	switch state {
	case engine.StateConnected:
		return p.successSoft
	case engine.StateConnecting:
		return p.warningSoft
	case engine.StateError:
		return p.dangerSoft
	default:
		return p.pillBg
	}
}

func delayColors(delayMs int64, testing bool, p palette) (ui.Color, ui.Color) {
	if testing {
		return p.accent, p.accentSoft
	}
	switch {
	case delayMs < 0:
		return p.danger, p.dangerSoft
	case delayMs == 0:
		return p.textMuted, p.pillBg
	case delayMs < 120:
		return p.success, p.successSoft
	case delayMs < 280:
		return p.warning, p.warningSoft
	default:
		return p.danger, p.dangerSoft
	}
}

func themeModeToIndex(mode string) int {
	switch mode {
	case "light":
		return 1
	case "dark":
		return 2
	default:
		return 0
	}
}

func indexToThemeMode(idx int) string {
	switch idx {
	case 1:
		return "light"
	case 2:
		return "dark"
	default:
		return "system"
	}
}

func toggleToast(name string, on bool) string {
	if on {
		return "已开启" + name
	}
	return "已关闭" + name
}

func nonEmpty(s, fallback string) string {
	if strings.TrimSpace(s) == "" {
		return fallback
	}
	return s
}
