package ui

import (
	"context"
	"fmt"
	"log"
	"os"
	"runtime"
	"strings"
	"sync"
	"time"

	"github.com/egoist/mygo"
	"github.com/egoist/mygo/ui"

	"github.com/KevinXC5/flyshadow-bar/internal/applog"
	"github.com/KevinXC5/flyshadow-bar/internal/cliinstall"
	"github.com/KevinXC5/flyshadow-bar/internal/config"
	"github.com/KevinXC5/flyshadow-bar/internal/control"
	"github.com/KevinXC5/flyshadow-bar/internal/engine"
	"github.com/KevinXC5/flyshadow-bar/internal/version"
)

// RunOptions 配置 GUI 应用启动行为。
type RunOptions struct {
	ConfigPath          string
	CoreLibPath         string
	StartHidden         bool
	ShowOnceOnStart     bool
	EnableTunOnStart    bool
	NoConnect           bool
	DisableAutoSysProxy bool
}

// App 串联 Engine、本地控制服务、系统托盘、增量更新与 MyGo Native UI 主窗口。
type App struct {
	eng     *engine.Engine
	ctrl    *control.Server
	tray    *trayController
	win          *mygo.Window
	vm           *viewModel
	captureWin   *mygo.Window
	captureVM    *captureViewModel
	captureUnsub func()
	captureDirty chan struct{}
	updates      *UpdateManager
	prefs     config.AppPrefs
	prefsPath string

	updateProgressReset func()

	quitting               bool
	pinWindow              bool // 置顶窗口：开启后失焦不自动收起（--show 启动默认开启，也可由标题栏置顶按钮随时切换）
	dockVisible            bool // macOS Dock 图标当前是否已展示（独立抓包大窗口打开期间自动显示，关闭后收回）
	programmaticMove       bool // 程序主动定位主窗口期间屏蔽 OnMove 误判为用户拖动
	mainWindowPositioned   bool // 本次运行周期内主窗口是否已完成首次定位
	hasLastProgrammaticPos bool
	lastProgrammaticPos    config.WindowPosition
	winPosSaveMu           sync.Mutex
	winPosLatest           *config.WindowPosition
	winPosDirty            bool
	winPosSaveTimer        *time.Timer
	lastBlurHide           time.Time
	blurGuardUntil         time.Time // 系统授权弹窗前后短暂屏蔽失焦自动收起，防止 macOS SecurityAgent 退出时误隐主窗口
	unsub                  func()
	stopCh                 chan struct{}
	closeOnce              sync.Once
}

// Run 启动单进程 GUI/托盘桌面应用，阻塞直至应用退出。
func Run(opts RunOptions) error {
	isolatedInstance := strings.TrimSpace(opts.ConfigPath) != "" ||
		strings.TrimSpace(os.Getenv("FLYSHADOW_BAR_DIR")) != "" ||
		strings.TrimSpace(os.Getenv("FLYSHADOW_CONFIG_DIR")) != ""
	if isolatedInstance {
		mygo.App.SetName("FlyShadow Bar Dev")
	} else {
		mygo.App.SetName("FlyShadow Bar")
	}
	// 正式打包由 mygo build 注入 packageVersion；仅在未注入时回退到 version.Version，
	// 避免覆盖 mygo.Updater 用于匹配增量补丁的当前版本号。
	if v := mygo.App.Version(); v != "" && v != "0.0.0" {
		version.Version = v
	} else {
		mygo.App.SetVersion(version.Version)
	}

	if !isolatedInstance && !mygo.App.RequestSingleInstanceLock() {
		log.Printf("[app] 检测到已有 FlyShadow Bar 实例在运行，唤醒现有实例后退出")
		return nil
	}

	// macOS 作为轻量菜单栏应用，默认隐藏 Dock 图标
	if runtime.GOOS == "darwin" {
		mygo.App.SetActivationPolicy(mygo.ActivationPolicyAccessory)
	}

	log.Printf("[app] 启动 FlyShadow Bar: version=%s os=%s/%s startHidden=%v showOnce=%v noConnect=%v noAutoSysProxy=%v",
		version.Version, runtime.GOOS, runtime.GOARCH, opts.StartHidden, opts.ShowOnceOnStart, opts.NoConnect, opts.DisableAutoSysProxy)

	prefsPath := config.PrefsPathForConfig(opts.ConfigPath)
	prefs := config.LoadAppPrefs(prefsPath)
	applyThemeSource(prefs.ThemeMode)

	eng, err := engine.New(engine.Options{
		ConfigPath:          opts.ConfigPath,
		CoreLibPath:         opts.CoreLibPath,
		DisableAutoSysProxy: opts.DisableAutoSysProxy,
	})
	if err != nil {
		log.Printf("[app] 初始化引擎失败: %v", err)
		return fmt.Errorf("初始化 FlyShadow 引擎失败: %w", err)
	}

	app := &App{
		eng:          eng,
		prefs:        prefs,
		prefsPath:    prefsPath,
		stopCh:       make(chan struct{}),
		captureDirty: make(chan struct{}, 1),
	}
	app.updates = newUpdateManager(func() {
		mygo.RunOnMain(func() {
			log.Printf("[updater] 正在重启以应用新版本")
			app.quitting = true
			// 先挂起脱离当前进程组的 macOS 重启看门狗，再交由 MyGo 正常走完退出、换包与拉起流程
			// （cleanup 由 OnWillQuit / OnQuit 统一执行，避免提前清理干扰退出事件循环）
			armRelaunchWatchdog("--relaunch")
			mygo.App.Relaunch("--relaunch")
		})
	}, eng.LocalProxyURL)

	// 启动本地控制服务（供 CLI 与 SSH 终端操作运行中的实例）
	ctrlSrv, err := control.StartServer(eng, control.ServerOptions{
		OnShowUI: func() {
			mygo.RunOnMain(func() { app.showWindow() })
		},
		OnQuit: func() {
			mygo.App.Quit()
		},
	})
	if err != nil {
		log.Printf("[app] 启动本地控制服务失败: %v", err)
		eng.Shutdown()
		return fmt.Errorf("启动本地控制服务失败: %w", err)
	}
	log.Printf("[app] 本地控制服务已就绪: addr=%s", ctrlSrv.Addr())
	app.ctrl = ctrlSrv

	// 再次启动同一二进制时唤醒主窗口（若抓包大窗口正打开则优先唤醒抓包窗口）
	mygo.App.OnSecondInstance(func(_ []string, _ string) {
		if app.isCaptureWindowVisible() {
			app.openCaptureWindow("")
			return
		}
		app.showWindow()
	})
	// macOS 点击 Dock 图标时：若抓包大窗口处于打开/最小化态则直接还原并置前，否则打开主面板
	mygo.App.OnActivate(func(_ bool) {
		if app.captureWin != nil && (app.dockVisible || app.captureWin.IsVisible()) {
			app.openCaptureWindow("")
			return
		}
		app.showWindow()
	})
	if runtime.GOOS == "darwin" {
		dockMenu := mygo.NewMenu([]*mygo.MenuItem{
			{
				ID:    "dock-capture",
				Label: "显示抓包分析",
				Click: func(*mygo.MenuItem, *mygo.Window) {
					mygo.RunOnMain(func() { app.openCaptureWindow("") })
				},
			},
			{
				ID:    "dock-main",
				Label: "打开主面板",
				Click: func(*mygo.MenuItem, *mygo.Window) {
					mygo.RunOnMain(func() { app.showWindow() })
				},
			},
		})
		mygo.App.Dock.SetMenu(dockMenu)
	}
	// 防止关闭窗口导致托盘常驻应用退出
	mygo.App.OnWindowAllClosed(func() {})
	mygo.App.OnBeforeQuit(func(*mygo.QuitEvent) {
		app.quitting = true
	})
	mygo.App.OnWillQuit(func(*mygo.QuitEvent) {
		app.cleanup()
	})
	mygo.App.OnQuit(func() {
		app.cleanup()
	})

	mygo.App.WhenReady(func() {
		app.onReady(opts)
	})

	if err := mygo.App.Run(); err != nil {
		app.cleanup()
		return err
	}
	app.cleanup()
	return nil
}

func (a *App) onReady(opts RunOptions) {
	initialSnap := a.eng.Snapshot()
	a.vm = newViewModel(a, initialSnap)

	var err error
	a.tray, err = newTrayController(a)
	if err != nil {
		log.Printf("创建系统托盘失败: %v", err)
	}

	// 启动默认静默驻留菜单栏 / 系统托盘，不提前创建主窗口；
	// 仅在显式传 --show（钉住窗口）或 --relaunch（更新重启后弹出一次，失焦仍自动收起）时立即弹窗。
	hidden := opts.StartHidden || mygo.App.WasOpenedAtLogin()
	if !hidden {
		a.setWindowPinned(true)
		a.ensureWindow()
		a.showWindow()
	} else if opts.ShowOnceOnStart {
		a.ensureWindow()
		if a.vm != nil && version.Version != "" && version.Version != "dev" {
			a.vm.queueToastOnShow("已更新至 " + version.Version)
		}
		a.showWindow()
	}

	// 订阅引擎状态快照，实时驱动托盘和主窗口刷新
	a.unsub = a.eng.Subscribe(func(snap engine.Snapshot) {
		mygo.RunOnMain(func() {
			if a.vm != nil {
				a.vm.snap = snap
			}
			if a.tray != nil {
				a.tray.Update(snap)
			}
			if a.win != nil && a.win.IsVisible() {
				a.win.Invalidate()
			}
			if a.captureWin != nil && a.captureWin.IsVisible() && a.captureVM != nil && a.eng != nil {
				a.captureVM.status = a.eng.CaptureStatus()
				a.captureWin.Invalidate()
			}
		})
	})

	// 后台启动本地代理与自动建连，避免阻塞 UI 首次渲染
	go func() {
		if err := a.eng.Start(!opts.NoConnect); err != nil {
			log.Printf("启动引擎失败: %v", err)
		}
		if opts.EnableTunOnStart && !a.eng.Snapshot().TunActive {
			if err := a.eng.SetTunEnabled(true); err != nil {
				log.Printf("[tun] 提权重启后自动开启 TUN 失败: %v", err)
			}
		}
	}()

	// 仅在窗口打开且位于「连接」页时按需轮询活跃连接，平时零额外开销
	go a.connectionsPollLoop()

	// 抓包大窗口节流刷新循环（窗口未打开时零开销）
	go a.captureRefreshLoop()

	// 安装完成后自动将命令行工具 fsbar 链接到对应的 PATH 目录（开发调试或隔离验收模式仅做只读检测）
	go a.ensureCLIOnStartup(opts.DisableAutoSysProxy)

	// 绑定 MyGo 签名增量更新的后台自动巡检、静默下载与就绪回调
	if a.updates != nil {
		a.updates.availableFn = func(st UpdateStatus) {
			mygo.RunOnMain(func() {
				if a.updateProgressReset != nil {
					a.updateProgressReset()
				}
				if a.vm != nil {
					a.vm.applyNativeUpdateStatus(st)
					a.vm.updateDownloading = true
					a.vm.updateDownloaded = 0
					a.vm.updateTotal = 0
					a.vm.updateErr = ""
				}
				if a.win != nil && a.win.IsVisible() {
					a.win.Invalidate()
				}
				a.refreshTrayMenu()
			})
		}
		a.updates.readyFn = func(st UpdateStatus) {
			mygo.RunOnMain(func() {
				if a.vm != nil {
					a.vm.updateDownloading = false
					a.vm.applyNativeUpdateStatus(st)
				}
				if a.win != nil && a.win.IsVisible() {
					a.win.Invalidate()
				}
				a.refreshTrayMenu()
			})
		}
		a.updates.installFailFn = func() {
			mygo.RunOnMain(func() {
				if a.vm != nil {
					a.vm.updateDownloading = false
				}
				if a.win != nil && a.win.IsVisible() {
					a.win.Invalidate()
				}
			})
		}
		fn, reset := newThrottledUpdateProgress(func(downloaded, total int64) {
			a.updateWindow(func() {
				if a.vm != nil {
					a.vm.updateDownloaded = downloaded
					a.vm.updateTotal = total
				}
			})
		})
		a.updates.progressFn = fn
		a.updateProgressReset = reset
		a.updates.StartBackground(a.stopCh)
	}
}

// ensureWindow 按需懒创建主窗口，避免默认静默驻留托盘时产生多余窗口对象与显存开销。
func (a *App) ensureWindow() {
	if a.win != nil {
		return
	}
	if a.vm == nil {
		a.vm = newViewModel(a, a.eng.Snapshot())
	} else {
		a.vm.snap = a.eng.Snapshot()
	}
	winH := calcPreferredPopoverHeight()
	a.win = mygo.NewWindow(mygo.WindowOptions{
		Title:             "FlyShadow Bar",
		Width:             500,
		Height:            winH,
		MinWidth:          440,
		MinHeight:         600,
		StateKey:          "popover-v5",
		Hidden:            true,
		SkipTaskbar:       true,
		AlwaysOnTop:       true,
		TitleBarStyle:     mygo.TitleBarHidden,
		HideWindowButtons: true,
		Content:           ui.View(a.vm.render),
	})

	// 点击窗口关闭按钮时隐藏至托盘而非退出，仅在真正退出应用时放行关闭
	a.win.OnClose(func(e *mygo.CloseEvent) {
		if !a.quitting {
			e.PreventDefault()
			a.captureMainWindowPosBeforeHide()
			a.win.Hide()
			a.refreshTrayMenu()
		}
	})
	// 托盘弹窗体验：点击面板外部自动收起（已置顶、更新下载中、系统授权保护期或模态弹窗打开时保留不收起）
	a.win.OnBlur(func() {
		if !shouldHideOnBlurAt(a.quitting, a.pinWindow, a.win != nil && a.win.IsVisible(), a.vm, a.blurGuardUntil, time.Now()) {
			return
		}
		if a.vm != nil {
			a.vm.connSortMenuOpen = false
		}
		a.captureMainWindowPosBeforeHide()
		a.lastBlurHide = time.Now()
		a.win.Hide()
		a.refreshTrayMenu()
	})
	a.win.OnMove(func() {
		a.handleMainWindowMove()
	})
	a.win.OnShow(func() { a.refreshTrayMenu() })
	a.win.OnHide(func() {
		a.flushMainWindowPos(false)
		if a.vm != nil {
			a.vm.clearToastsOnHide()
		}
		a.refreshTrayMenu()
	})
}

func (a *App) connectionsPollLoop() {
	ticker := time.NewTicker(1500 * time.Millisecond)
	defer ticker.Stop()

	for {
		select {
		case <-a.stopCh:
			return
		case <-ticker.C:
			var needPoll bool
			mygo.RunOnMain(func() {
				needPoll = a.win != nil && a.win.IsVisible() && a.vm != nil && a.vm.activeTab == 2 && !a.vm.connsPaused
			})
			if needPoll {
				a.refreshConnections()
			}
		}
	}
}

func (a *App) refreshConnections() {
	if a.eng == nil {
		return
	}
	list, err := a.eng.Connections()
	procStats := a.eng.ProcessTrafficStats()
	a.updateWindow(func() {
		if a.vm != nil {
			if err == nil {
				a.vm.connections = list
			}
			a.vm.procTraffic = procStats
		}
	})
}

func (a *App) resetProcessTraffic() {
	if a.eng == nil {
		return
	}
	a.eng.ResetProcessTraffic()
	procStats := a.eng.ProcessTrafficStats()
	a.updateWindow(func() {
		if a.vm != nil {
			a.vm.procTraffic = procStats
			a.vm.showToast("已重置进程流量统计")
		}
	})
}

func (a *App) cleanup() {
	a.closeOnce.Do(func() {
		a.flushMainWindowPos(true)
		if a.stopCh != nil {
			close(a.stopCh)
		}
		if a.captureUnsub != nil {
			a.captureUnsub()
			a.captureUnsub = nil
		}
		if a.unsub != nil {
			a.unsub()
			a.unsub = nil
		}
		if a.tray != nil {
			a.tray.Destroy()
			a.tray = nil
		}
		if a.ctrl != nil {
			a.ctrl.Close()
			a.ctrl = nil
		}
		if a.eng != nil {
			a.eng.Shutdown()
		}
	})
}

func (a *App) isWindowVisible() bool {
	return a.win != nil && a.win.IsVisible()
}

func (a *App) isWindowPinned() bool {
	return a.pinWindow
}

// setWindowPinned 更新窗口置顶状态，开启后窗口在失焦时保持可见且始终悬浮于其他窗口之上。
func (a *App) setWindowPinned(pinned bool) {
	a.pinWindow = pinned
	if a.vm != nil {
		a.vm.windowPinned = pinned
	}
	if a.win != nil {
		a.win.SetAlwaysOnTop(true)
		a.win.Invalidate()
	}
}

func (a *App) toggleWindowPinned() bool {
	next := !a.pinWindow
	a.setWindowPinned(next)
	return next
}

func (a *App) showWindow() {
	a.showWindowWithPlacement(false)
}

func (a *App) showWindowWithPlacement(preferTrayIfUnset bool) {
	a.ensureWindow()
	if a.win == nil {
		return
	}
	a.prepareMainWindowPosition(preferTrayIfUnset)
	// 弹出主面板时立即向系统核对代理真实状态，防止外部清空后开关仍停留在旧状态；
	// 若距离上次订阅同步已超过 6 小时，同时在后台静默刷新套餐流量、到期时间、节点与云端规则。
	if a.eng != nil {
		go a.eng.RefreshSystemProxy()
		go func() {
			ctx, cancel := context.WithTimeout(context.Background(), 25*time.Second)
			defer cancel()
			_, _ = a.eng.SyncSubscriptionIfStale(ctx, engine.DefaultAutoSyncInterval)
		}()
	}
	a.win.Restore()
	a.win.Show()
	a.win.Focus()
	mygo.App.Focus()
	a.win.Invalidate()
	a.refreshTrayMenu()
}

func (a *App) hideWindow() {
	if a.win == nil {
		return
	}
	if a.vm != nil {
		a.vm.connSortMenuOpen = false
		a.vm.closeActiveRulesModal()
	}
	a.captureMainWindowPosBeforeHide()
	a.win.Hide()
	a.refreshTrayMenu()
}

// shouldHideOnBlur 判断主窗口失焦时是否应自动收起（所有主标签页均一致自动收起，仅置顶窗口、更新下载中或模态弹窗打开时保持可见）。
func shouldHideOnBlur(quitting, pinWindow, visible bool, vm *viewModel) bool {
	return shouldHideOnBlurAt(quitting, pinWindow, visible, vm, time.Time{}, time.Now())
}

// shouldHideOnBlurAt 在 shouldHideOnBlur 基础上增加系统授权前后的短暂失焦保护期判断，
// 防止 macOS 管理员密码 / 钥匙串认证弹窗关闭瞬间异步投递的失焦事件误把主窗口收起。
func shouldHideOnBlurAt(quitting, pinWindow, visible bool, vm *viewModel, blurGuardUntil, now time.Time) bool {
	if quitting || pinWindow || !visible {
		return false
	}
	if !blurGuardUntil.IsZero() && now.Before(blurGuardUntil) {
		return false
	}
	if vm != nil && (vm.updateDownloading || vm.subModalOpen || vm.subSaving || vm.activeRulesModal.open || vm.tunModalOpen || vm.tunBusy || vm.snap.TunStarting) {
		return false
	}
	return true
}

// guardBlurFor 在主线程延长主窗口失焦保护截止时间，避免系统授权框切换焦点时误触发自动收起。
func (a *App) guardBlurFor(d time.Duration) {
	if a == nil || d <= 0 {
		return
	}
	until := time.Now().Add(d)
	if until.After(a.blurGuardUntil) {
		a.blurGuardUntil = until
	}
}

func (a *App) toggleWindow() {
	if a.isWindowVisible() {
		a.hideWindow()
	} else {
		a.showWindowWithPlacement(true)
	}
}

// toggleWindowFromTray 在点击菜单栏 / 系统托盘图标时切换主窗口显隐：
// 首次或未曾自定义位置时自动定位到图标附近，用户手动拖动后则记忆并沿用上次关闭/隐藏时的位置。
func (a *App) toggleWindowFromTray() {
	if a.isWindowVisible() {
		a.hideWindow()
		return
	}
	// 点击菜单栏图标会先触发 OnBlur 收起面板，250ms 内忽略紧随其后的 OnClick 避免闪现重开
	if time.Since(a.lastBlurHide) < 250*time.Millisecond {
		return
	}
	a.showWindowWithPlacement(true)
}

const (
	// mainWindowMoveThreshold 用于过滤程序调用 SetPosition 或窗口显示瞬间由系统/DPI 舍入引起的微小位移，
	// 避免尚未手动拖动过的窗口被误判为自定义位置。
	mainWindowMoveThreshold   = 4
	mainWindowPosSaveDebounce = 350 * time.Millisecond
)

type mainWindowPlacementAction int

const (
	placementKeepCurrent mainWindowPlacementAction = iota
	placementApplySaved
	placementNearTray
)

func absInt(v int) int {
	if v < 0 {
		return -v
	}
	return v
}

func windowPositionMovedSignificantly(a, b config.WindowPosition, threshold int) bool {
	return absInt(a.X-b.X) > threshold || absInt(a.Y-b.Y) > threshold
}

// isRectVisibleOnDisplays 判断窗口矩形在任意已连接显示器工作区内是否具备足够可见区域（至少露出可拖动标题区）。
func isRectVisibleOnDisplays(rect mygo.Rectangle, displays []mygo.Display) bool {
	if rect.Width <= 0 || rect.Height <= 0 || len(displays) == 0 {
		return false
	}
	minVisibleW := min(100, rect.Width)
	minVisibleH := min(50, rect.Height)
	for _, d := range displays {
		area := d.WorkArea
		if area.Width <= 0 || area.Height <= 0 {
			area = d.Bounds
		}
		if area.Width <= 0 || area.Height <= 0 {
			continue
		}
		overlapW := min(area.X+area.Width, rect.X+rect.Width) - max(area.X, rect.X)
		overlapH := min(area.Y+area.Height, rect.Y+rect.Height) - max(area.Y, rect.Y)
		if overlapW >= minVisibleW && overlapH >= minVisibleH {
			return true
		}
	}
	return false
}

// decideMainWindowPlacement 决定主窗口打开前应保留当前位置、应用持久化的自定义位置，还是回退至托盘附近。
func decideMainWindowPlacement(currentBounds mygo.Rectangle, savedPos *config.WindowPosition, alreadyPositioned, preferTrayIfUnset bool, displays []mygo.Display) mainWindowPlacementAction {
	if savedPos != nil {
		savedRect := mygo.Rectangle{
			X:      savedPos.X,
			Y:      savedPos.Y,
			Width:  currentBounds.Width,
			Height: currentBounds.Height,
		}
		if alreadyPositioned {
			if isRectVisibleOnDisplays(currentBounds, displays) {
				return placementKeepCurrent
			}
			if isRectVisibleOnDisplays(savedRect, displays) {
				return placementApplySaved
			}
			return placementNearTray
		}
		// 跨重启首次展示：若 MyGo StateKey 已将窗口恢复到记忆坐标附近（含 Windows 多屏精准像素恢复）且可见，直接保留。
		if isRectVisibleOnDisplays(currentBounds, displays) &&
			!windowPositionMovedSignificantly(config.WindowPosition{X: currentBounds.X, Y: currentBounds.Y}, *savedPos, mainWindowMoveThreshold) {
			return placementKeepCurrent
		}
		if isRectVisibleOnDisplays(savedRect, displays) {
			return placementApplySaved
		}
		return placementNearTray
	}
	if preferTrayIfUnset {
		return placementNearTray
	}
	if isRectVisibleOnDisplays(currentBounds, displays) {
		return placementKeepCurrent
	}
	return placementNearTray
}

func (a *App) currentMainWindowBounds() mygo.Rectangle {
	if a.win == nil {
		return mygo.Rectangle{}
	}
	b := a.win.Bounds()
	if b.Width <= 0 {
		b.Width = 500
	}
	if b.Height <= 0 {
		b.Height = 780
	}
	return b
}

func (a *App) setMainWindowPosition(x, y int) {
	if a.win == nil {
		return
	}
	a.programmaticMove = true
	a.win.SetPosition(x, y)
	actualX, actualY := a.win.Position()
	a.lastProgrammaticPos = config.WindowPosition{X: actualX, Y: actualY}
	a.hasLastProgrammaticPos = true
	a.programmaticMove = false
}

func (a *App) prepareMainWindowPosition(preferTrayIfUnset bool) {
	if a.win == nil || a.win.IsVisible() {
		return
	}
	bounds := a.currentMainWindowBounds()
	displays := mygo.Screen.Displays()
	switch decideMainWindowPlacement(bounds, a.prefs.MainWindowPos, a.mainWindowPositioned, preferTrayIfUnset, displays) {
	case placementKeepCurrent:
		if !a.mainWindowPositioned && !a.hasLastProgrammaticPos && a.prefs.MainWindowPos == nil {
			a.lastProgrammaticPos = config.WindowPosition{X: bounds.X, Y: bounds.Y}
			a.hasLastProgrammaticPos = true
		}
	case placementApplySaved:
		if a.prefs.MainWindowPos != nil {
			a.setMainWindowPosition(a.prefs.MainWindowPos.X, a.prefs.MainWindowPos.Y)
		}
	case placementNearTray:
		a.positionWindowNearTray()
	}
	a.mainWindowPositioned = true
}

func (a *App) recordMainWindowPositionFromBounds(bounds mygo.Rectangle, displays []mygo.Display) bool {
	if !isRectVisibleOnDisplays(bounds, displays) {
		return false
	}
	pos := config.WindowPosition{X: bounds.X, Y: bounds.Y}
	if a.prefs.MainWindowPos == nil && a.hasLastProgrammaticPos &&
		!windowPositionMovedSignificantly(pos, a.lastProgrammaticPos, mainWindowMoveThreshold) {
		return false
	}
	if a.prefs.MainWindowPos != nil && *a.prefs.MainWindowPos == pos {
		return false
	}
	cp := pos
	a.prefs.MainWindowPos = &cp
	a.winPosSaveMu.Lock()
	latest := pos
	a.winPosLatest = &latest
	a.winPosDirty = true
	a.winPosSaveMu.Unlock()
	return true
}

func (a *App) handleMainWindowMove() {
	if a.programmaticMove || a.quitting || a.win == nil || !a.win.IsVisible() || a.win.IsMinimized() {
		return
	}
	if a.recordMainWindowPositionFromBounds(a.currentMainWindowBounds(), mygo.Screen.Displays()) {
		a.scheduleSaveMainWindowPos()
	}
}

func (a *App) captureMainWindowPosBeforeHide() {
	if a.quitting || a.win == nil || !a.win.IsVisible() || a.win.IsMinimized() {
		return
	}
	a.recordMainWindowPositionFromBounds(a.currentMainWindowBounds(), mygo.Screen.Displays())
	a.flushMainWindowPos(false)
}

func (a *App) scheduleSaveMainWindowPos() {
	if a.prefsPath == "" {
		return
	}
	a.winPosSaveMu.Lock()
	if a.winPosSaveTimer != nil {
		a.winPosSaveTimer.Stop()
	}
	a.winPosSaveTimer = time.AfterFunc(mainWindowPosSaveDebounce, func() {
		a.flushMainWindowPos(false)
	})
	a.winPosSaveMu.Unlock()
}

func (a *App) flushMainWindowPos(syncWrite bool) {
	if a.prefsPath == "" {
		return
	}
	a.winPosSaveMu.Lock()
	if a.winPosSaveTimer != nil {
		a.winPosSaveTimer.Stop()
		a.winPosSaveTimer = nil
	}
	if !a.winPosDirty || a.winPosLatest == nil {
		a.winPosSaveMu.Unlock()
		return
	}
	a.winPosDirty = false
	a.winPosSaveMu.Unlock()

	writeLatest := func() {
		if _, err := config.UpdateAppPrefs(a.prefsPath, func(p *config.AppPrefs) {
			a.mergePendingWindowPos(p)
		}); err != nil {
			log.Printf("[app] 保存主窗口记忆位置失败: %v", err)
		}
	}

	if syncWrite {
		writeLatest()
		return
	}
	go writeLatest()
}

// mergePendingWindowPos 将内存中最新记录的主窗口位置合并进即将落盘的 AppPrefs，
// 防止其他偏好项并发写盘时把尚未防抖落盘的最新窗口位置覆盖回旧值。
func (a *App) mergePendingWindowPos(p *config.AppPrefs) {
	if p == nil {
		return
	}
	a.winPosSaveMu.Lock()
	if a.winPosLatest != nil {
		cp := *a.winPosLatest
		p.MainWindowPos = &cp
		a.winPosDirty = false
		if a.winPosSaveTimer != nil {
			a.winPosSaveTimer.Stop()
			a.winPosSaveTimer = nil
		}
	}
	a.winPosSaveMu.Unlock()
}

func (a *App) positionWindowNearTray() {
	if a.win == nil || a.tray == nil || a.tray.tray == nil {
		return
	}
	winBounds := a.currentMainWindowBounds()
	winW, winH := winBounds.Width, winBounds.Height

	trayRect := a.tray.tray.Bounds()
	var display mygo.Display
	if trayRect.Width > 0 || trayRect.Height > 0 {
		center := mygo.Point{
			X: trayRect.X + trayRect.Width/2,
			Y: trayRect.Y + trayRect.Height/2,
		}
		display = mygo.Screen.DisplayNearestPoint(center)
	} else {
		display = mygo.Screen.PrimaryDisplay()
	}

	workArea := display.WorkArea
	if workArea.Width <= 0 || workArea.Height <= 0 {
		workArea = display.Bounds
	}
	if x, y, ok := calcTrayPopoverPos(trayRect, workArea, winW, winH, runtime.GOOS); ok {
		a.setMainWindowPosition(x, y)
	}
}

// calcPreferredPopoverHeight 根据主屏工作区高度自适应弹窗高度：
// 大屏最高取 900px 让单屏展示更多节点，小屏则留足安全余量避免顶住 Dock / 任务栏。
func calcPreferredPopoverHeight() int {
	disp := mygo.Screen.PrimaryDisplay()
	workH := disp.WorkArea.Height
	if workH <= 0 {
		workH = disp.Bounds.Height
	}
	if workH <= 0 {
		return 880
	}
	target := int(float64(workH) * 0.86)
	if target > 900 {
		target = 900
	}
	if target < 680 {
		target = max(600, workH-36)
	}
	return target
}

// calcTrayPopoverPos 计算窗口紧贴菜单栏 / 系统托盘图标的弹出坐标，并夹紧在屏幕工作区内。
func calcTrayPopoverPos(trayRect, workArea mygo.Rectangle, winW, winH int, goos string) (x, y int, ok bool) {
	if workArea.Width <= 0 || workArea.Height <= 0 || winW <= 0 || winH <= 0 {
		return 0, 0, false
	}
	const margin = 8

	hasTray := trayRect.Width > 0 && trayRect.Height > 0
	if !hasTray {
		// Windows 托盘图标被折叠在溢出区或取不到坐标时，贴工作区右下角（macOS 贴右上角）显示
		x = workArea.X + workArea.Width - winW - margin
		if goos == "darwin" {
			y = workArea.Y + margin
		} else {
			y = workArea.Y + workArea.Height - winH - margin
		}
	} else {
		x = trayRect.X + (trayRect.Width-winW)/2
		if goos == "darwin" {
			// macOS：紧贴菜单栏图标下方
			y = max(trayRect.Y+trayRect.Height+6, workArea.Y+4)
		} else {
			// Windows：判断托盘位于工作区底部还是顶部
			if trayRect.Y >= workArea.Y+workArea.Height/2 {
				y = min(trayRect.Y-winH-margin, workArea.Y+workArea.Height-winH-margin)
			} else {
				y = max(trayRect.Y+trayRect.Height+margin, workArea.Y+margin)
			}
		}
	}

	minX := workArea.X + margin
	maxX := workArea.X + workArea.Width - winW - margin
	if maxX < minX {
		x = workArea.X
	} else {
		x = max(minX, min(x, maxX))
	}

	minY := workArea.Y + 4
	maxY := workArea.Y + workArea.Height - winH - margin
	if maxY < minY {
		y = workArea.Y
	} else {
		y = max(minY, min(y, maxY))
	}
	return x, y, true
}

func (a *App) openSettingsTab() {
	a.ensureWindow()
	if a.vm != nil {
		a.vm.activeTab = 3
	}
	a.showWindowWithPlacement(true)
}

func (a *App) refreshTrayMenu() {
	if a.tray != nil && a.eng != nil {
		a.tray.Update(a.eng.Snapshot())
	}
}

func (a *App) updateWindow(fn func()) {
	if a.win == nil {
		return
	}
	a.win.Update(fn)
}

func (a *App) setThemeMode(mode string) {
	a.prefs.ThemeMode = mode
	applyThemeSource(mode)
	if updated, err := config.UpdateAppPrefs(a.prefsPath, func(p *config.AppPrefs) {
		p.ThemeMode = mode
		a.mergePendingWindowPos(p)
	}); err == nil {
		a.prefs = updated
	}
	if a.win != nil {
		a.win.Invalidate()
	}
	if a.captureWin != nil {
		a.captureWin.Invalidate()
	}
}

func (a *App) setUIStyle(style string) {
	style = config.NormalizeUIStyle(style)
	a.prefs.UIStyle = style
	if updated, err := config.UpdateAppPrefs(a.prefsPath, func(p *config.AppPrefs) {
		p.UIStyle = style
		a.mergePendingWindowPos(p)
	}); err == nil {
		a.prefs = updated
	}
	if a.win != nil {
		a.win.Invalidate()
	}
	if a.captureWin != nil {
		a.captureWin.Invalidate()
	}
}

// calcPreferredCaptureWindowSize 根据主屏工作区自适应计算抓包分析大窗口默认尺寸：
// 大屏默认 1360×860 便于完整浏览 Headers 与格式化 JSON Body，小屏则贴合工作区保留安全边距。
func calcPreferredCaptureWindowSize() (int, int) {
	disp := mygo.Screen.PrimaryDisplay()
	workW := disp.WorkArea.Width
	workH := disp.WorkArea.Height
	if workW <= 0 {
		workW = disp.Bounds.Width
	}
	if workH <= 0 {
		workH = disp.Bounds.Height
	}
	w, h := 1360, 860
	if workW > 0 {
		maxW := max(960, int(float64(workW)*0.90))
		if w > maxW {
			w = maxW
		}
	}
	if workH > 0 {
		maxH := max(620, int(float64(workH)*0.88))
		if h > maxH {
			h = maxH
		}
	}
	return w, h
}

// ensureCaptureWindow 按需懒创建独立的宽屏“抓包分析”大窗口（非置顶、失焦不收起、可自由缩放）。
func (a *App) ensureCaptureWindow() {
	if a.captureWin != nil {
		return
	}
	if a.captureVM == nil {
		a.captureVM = newCaptureViewModel(a)
	}
	w, h := calcPreferredCaptureWindowSize()
	a.captureWin = mygo.NewWindow(mygo.WindowOptions{
		Title:                "FlyShadow Bar · 抓包分析",
		Width:                w,
		Height:               h,
		MinWidth:             960,
		MinHeight:            620,
		StateKey:             "capture-inspector-v2",
		Hidden:               true,
		SkipTaskbar:          false, // 独立大窗口保留 Windows 任务栏图标，方便最小化或被遮挡后一键切回
		TitleBarStyle:        mygo.TitleBarHidden,
		TrafficLightPosition: &mygo.Point{X: 16, Y: 18},
		TitleBarHeight:       48,
		Content:              ui.View(a.captureVM.render),
	})
	if runtime.GOOS == "windows" && len(appLogoPNG) > 0 {
		_ = a.captureWin.SetIcon(appLogoPNG)
	}
	a.captureWin.OnClose(func(e *mygo.CloseEvent) {
		if !a.quitting {
			e.PreventDefault()
			a.hideCaptureWindow()
		}
	})
	if a.captureUnsub == nil && a.eng != nil && a.eng.CaptureStore() != nil {
		a.captureUnsub = a.eng.CaptureStore().Subscribe(func() {
			select {
			case a.captureDirty <- struct{}{}:
			default:
			}
		})
	}
}

// openCaptureWindow 打开独立宽屏“抓包分析”窗口；若提供 initialFilter，自动填入搜索框便于追踪目标域名或进程。
func (a *App) openCaptureWindow(initialFilter string) {
	a.ensureCaptureWindow()
	if a.captureWin == nil {
		return
	}
	if a.captureVM != nil && a.eng != nil {
		a.captureVM.status = a.eng.CaptureStatus()
		a.captureVM.entries = a.eng.CaptureStore().Snapshot()
		if strings.TrimSpace(initialFilter) != "" {
			a.captureVM.searchQuery = strings.TrimSpace(initialFilter)
		}
	}
	// 打开独立大窗口时收起菜单栏小弹窗（若未置顶），避免遮挡大窗口视野
	if !a.pinWindow && a.isWindowVisible() {
		a.hideWindow()
	}
	// macOS 打开抓包大窗口时动态展示 Dock 图标（支持 Cmd+Tab 与点击 Dock 恢复）；
	// Windows 显式确保任务栏图标可见，最小化或切到后台后可随时从任务栏一键切回。
	a.syncDockPresence(true)
	a.captureWin.SetSkipTaskbar(false)
	a.captureWin.Restore()
	a.captureWin.Show()
	a.captureWin.Focus()
	mygo.App.Focus()
	a.captureWin.Invalidate()
}

func (a *App) hideCaptureWindow() {
	if a.captureWin != nil {
		a.captureWin.Hide()
	}
	a.syncDockPresence(false)
}

func (a *App) isCaptureWindowVisible() bool {
	return a != nil && a.captureWin != nil && a.captureWin.IsVisible()
}

// shouldShowDockIcon 判断当前平台是否应根据抓包大窗口的打开状态动态展示 Dock 图标（仅 macOS 生效）。
func shouldShowDockIcon(goos string, captureOpen bool) bool {
	return goos == "darwin" && captureOpen
}

// syncDockPresence 在 macOS 上按抓包大窗口状态动态切换 Dock 图标显示与隐藏：
// 打开抓包大窗口（含最小化与被其他应用遮挡期间）保持 Dock 图标可见，关闭大窗口后收回以维持轻量菜单栏形态。
func (a *App) syncDockPresence(captureOpen bool) {
	if a == nil {
		return
	}
	want := shouldShowDockIcon(runtime.GOOS, captureOpen)
	if want == a.dockVisible {
		return
	}
	a.dockVisible = want
	if runtime.GOOS != "darwin" {
		return
	}
	if want {
		mygo.App.Dock.Show()
	} else {
		mygo.App.Dock.Hide()
	}
}

// restoreWindowAfterAuth 在系统安全授权弹窗（osascript 管理员认证 / security 钥匙串认证）关闭后，
// 立即将发起授权的窗口拉回前台聚焦，并在 160ms 后补做一次前台激活，避免 macOS SecurityAgent
// 退出时把无 Dock 图标的菜单栏应用切回后台或误隐主窗口。
func (a *App) restoreWindowAfterAuth(mainWasVisible, captureWasVisible bool) {
	if a == nil {
		return
	}
	a.guardBlurFor(2 * time.Second)
	focusNow := func() {
		if a == nil || a.quitting {
			return
		}
		if captureWasVisible && a.captureWin != nil {
			a.captureWin.Restore()
			a.captureWin.Show()
			a.captureWin.Focus()
			mygo.App.Focus()
			a.captureWin.Invalidate()
			return
		}
		if mainWasVisible && a.win != nil {
			a.win.Restore()
			a.win.Show()
			a.win.Focus()
			mygo.App.Focus()
			a.win.Invalidate()
		}
	}
	focusNow()
	if runtime.GOOS == "darwin" {
		time.AfterFunc(160*time.Millisecond, func() {
			mygo.RunOnMain(focusNow)
		})
	}
}

// refocusMainWindowIfVisible 在系统安全授权弹窗关闭后将主窗口重新拉回前台聚焦（避免无 Dock 图标的菜单栏应用被系统切到后台）。
func (a *App) refocusMainWindowIfVisible() {
	if a == nil || a.win == nil || !a.win.IsVisible() {
		return
	}
	a.restoreWindowAfterAuth(true, false)
}

// refocusCaptureWindowIfVisible 在系统证书/TUN 授权弹窗关闭后将抓包分析大窗口重新拉回前台聚焦。
func (a *App) refocusCaptureWindowIfVisible() {
	if a == nil || a.captureWin == nil || !a.captureWin.IsVisible() {
		return
	}
	a.restoreWindowAfterAuth(false, true)
}

func (a *App) updateCaptureWindow(fn func()) {
	if a.captureWin == nil {
		return
	}
	a.captureWin.Update(fn)
}

func (a *App) captureRefreshLoop() {
	const throttle = 120 * time.Millisecond
	for {
		select {
		case <-a.stopCh:
			return
		case <-a.captureDirty:
			// 合并突发高频请求的刷新事件，降低 UI 重绘压力
			select {
			case <-a.stopCh:
				return
			case <-time.After(throttle):
			}
			// 排干合并窗口内积压的信号
			for {
				select {
				case <-a.captureDirty:
				default:
					goto syncNow
				}
			}
		syncNow:
			if a.eng == nil || a.eng.CaptureStore() == nil {
				continue
			}
			var visible bool
			mygo.RunOnMain(func() {
				visible = a.captureWin != nil && a.captureWin.IsVisible()
			})
			if !visible {
				continue
			}
			st := a.eng.CaptureStatus()
			entries := a.eng.CaptureStore().Snapshot()
			a.updateCaptureWindow(func() {
				if a.captureVM != nil {
					a.captureVM.status = st
					a.captureVM.entries = entries
				}
			})
		}
	}
}

func (a *App) setShowTraySpeed(show bool) {
	a.prefs.ShowTraySpeed = show
	if updated, err := config.UpdateAppPrefs(a.prefsPath, func(p *config.AppPrefs) {
		p.ShowTraySpeed = show
		a.mergePendingWindowPos(p)
	}); err == nil {
		a.prefs = updated
	}
	a.refreshTrayMenu()
}

// ensureCLIOnStartup 在应用启动后于后台检查并自动将 fsbar 链接至系统 PATH 目录。
func (a *App) ensureCLIOnStartup(skipAutoWrite bool) {
	var st cliinstall.Status
	if skipAutoWrite {
		st = cliinstall.Detect()
	} else {
		var err error
		st, err = cliinstall.EnsureAuto()
		if err != nil {
			log.Printf("自动链接命令行工具 fsbar 失败: %v", err)
			st = cliinstall.Detect()
		} else if st.Changed && st.LinkPath != "" {
			log.Printf("已自动链接命令行工具 fsbar -> %s", st.LinkPath)
		}
	}
	mygo.RunOnMain(func() {
		if a.vm != nil {
			a.vm.cliStatus = st
			a.vm.cliStatusLoaded = true
		}
		if a.win != nil && a.win.IsVisible() {
			a.win.Invalidate()
		}
	})
}

// installCLILink 由设置页主动触发，立即创建或修复 fsbar 命令行 PATH 链接。
func (a *App) installCLILink() {
	go func() {
		st, err := cliinstall.Ensure(cliinstall.Options{})
		a.updateWindow(func() {
			if a.vm == nil {
				return
			}
			a.vm.cliInstalling = false
			if err != nil {
				a.vm.showToast("链接 fsbar 失败: " + err.Error())
				a.vm.cliStatus = cliinstall.Detect()
				a.vm.cliStatusLoaded = true
				return
			}
			a.vm.cliStatus = st
			a.vm.cliStatusLoaded = true
			if st.LinkPath != "" {
				a.vm.showToast("已链接 fsbar 至 " + st.LinkPath)
			} else {
				a.vm.showToast("命令行工具 fsbar 已就绪")
			}
		})
	}()
}

func (a *App) logFilePath() string {
	if p := applog.CurrentPath(); p != "" {
		return p
	}
	p, _ := config.DefaultLogPath()
	return p
}

func (a *App) openLogDirectory() {
	p := a.logFilePath()
	if p == "" {
		return
	}
	go func() {
		if err := revealPathInFileManager(p); err != nil {
			log.Printf("[app] 打开日志目录失败 (%s): %v", p, err)
			a.updateWindow(func() {
				if a.vm != nil {
					a.vm.showToast("打开日志目录失败: " + err.Error())
				}
			})
		}
	}()
}

func applyThemeSource(mode string) {
	switch mode {
	case "light":
		mygo.Theme.SetSource(mygo.ThemeLight)
	case "dark":
		mygo.Theme.SetSource(mygo.ThemeDark)
	default:
		mygo.Theme.SetSource(mygo.ThemeSystem)
	}
}
