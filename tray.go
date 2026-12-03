package main

import (
	"log/slog"
	"sync"

	"github.com/energye/systray"
	"github.com/wailsapp/wails/v2/pkg/runtime"
)

var (
	trayToggleItem *systray.MenuItem
	trayToggleMu   sync.Mutex
)

func setTrayToggleItem(item *systray.MenuItem) {
	trayToggleMu.Lock()
	trayToggleItem = item
	trayToggleMu.Unlock()
}

func updateTrayProxyMenu(connected bool) {
	trayToggleMu.Lock()
	item := trayToggleItem
	trayToggleMu.Unlock()
	if item == nil {
		return
	}
	if connected {
		item.SetTitle("关闭代理")
		item.SetTooltip("代理已开启")
		item.Check()
	} else {
		item.SetTitle("开启代理")
		item.SetTooltip("代理已关闭")
		item.Uncheck()
	}
}

func (a *App) refreshTrayProxyMenu() {
	a.mu.Lock()
	running := a.manager != nil && a.manager.Running()
	a.mu.Unlock()
	updateTrayProxyMenu(running)
}

func (a *App) startTray() {
	go systray.Run(a.onTrayReady, func() {
		slog.Info("系统托盘已退出")
	})
}

func (a *App) onTrayReady() {
	systray.SetIcon(trayIcon)
	systray.SetTitle("EasyClash")
	systray.SetTooltip("EasyClash")

	showItem := systray.AddMenuItem("显示主窗口", "显示主窗口")
	showDockItem := systray.AddMenuItem("显示悬浮窗", "显示悬浮窗")
	toggleItem := systray.AddMenuItem("开启代理", "代理已关闭")
	setTrayToggleItem(toggleItem)
	a.refreshTrayProxyMenu()
	systray.AddSeparator()
	quitItem := systray.AddMenuItem("退出", "退出 EasyClash")

	showItem.Click(func() {
		a.showMainWindow()
	})
	showDockItem.Click(func() {
		a.showMiniDock()
	})
	toggleItem.Click(func() {
		go func() {
			status, err := a.ToggleProxy()
			if err != nil {
				slog.Error("托盘切换代理失败", "error", err)
				if a.ctx != nil {
					runtime.EventsEmit(a.ctx, "proxy:error", err.Error())
				}
				return
			}
			a.emitStatus(status)
		}()
	})
	quitItem.Click(func() {
		go a.requestQuit()
	})

	systray.SetOnClick(func(menu systray.IMenu) {
		a.showMainWindow()
	})
	// 不注册 SetOnRClick：systray 默认会直接 ShowMenu()。
	// 之前的回调在托盘线程里抢 a.mu，代理操作持锁时会卡住，导致右键菜单弹不出来。
	slog.Info("系统托盘已就绪")
}

func (a *App) showMainWindow() {
	if a.ctx == nil {
		return
	}
	if a.compact.Load() {
		if err := a.SetCompactMode(false); err != nil {
			slog.Warn("从托盘恢复主窗口尺寸失败", "error", err)
		}
		runtime.EventsEmit(a.ctx, "window:compact", false)
	}
	runtime.WindowShow(a.ctx)
	runtime.WindowUnminimise(a.ctx)
}

// showMiniDock 从托盘重新显示悬浮窗（右键隐藏后唯一恢复入口）。
func (a *App) showMiniDock() {
	if a.ctx == nil {
		return
	}
	if !a.compact.Load() {
		// 之前是主窗口形态，先切到悬浮窗尺寸与位置。
		if err := a.SetCompactMode(true); err != nil {
			slog.Warn("从托盘切换悬浮窗失败", "error", err)
			return
		}
		runtime.EventsEmit(a.ctx, "window:compact", true)
	}
	// Wails 的 Show() 会把窗口从 TOPMOST 降级，需在显示后重新置顶并裁剪区域。
	runtime.WindowShow(a.ctx)
	runtime.WindowUnminimise(a.ctx)
	runtime.WindowSetAlwaysOnTop(a.ctx, true)
	applyWindowRegion(36, 148, 18)
}

func (a *App) requestQuit() {
	a.quitting.Store(true)
	a.mu.Lock()
	if _, err := a.disableLocked(); err != nil {
		slog.Error("退出前关闭代理失败", "error", err)
	}
	a.mu.Unlock()
	systray.Quit()
	if a.ctx != nil {
		runtime.Quit(a.ctx)
	}
}
