//go:build windows

package main

import (
	"log/slog"
	"syscall"
	"unsafe"
)

// Wails 的透明无边框窗口仍是完整矩形 HWND，圆角外的透明像素照样拦截鼠标，
// 会挡住后面的应用。这里用 SetWindowRgn 把窗口裁成与可见胶囊一致的区域。
var (
	user32DLL          = syscall.NewLazyDLL("user32.dll")
	gdi32DLL           = syscall.NewLazyDLL("gdi32.dll")
	procFindWindow     = user32DLL.NewProc("FindWindowW")
	procSetWindowRgn   = user32DLL.NewProc("SetWindowRgn")
	procGetDpiForWindow = user32DLL.NewProc("GetDpiForWindow")
	procCreateRoundRect = gdi32DLL.NewProc("CreateRoundRectRgn")
	procDeleteObject   = gdi32DLL.NewProc("DeleteObject")
)

func appWindowHandle() uintptr {
	title, err := syscall.UTF16PtrFromString("EasyClash")
	if err != nil {
		return 0
	}
	hwnd, _, _ := procFindWindow.Call(0, uintptr(unsafe.Pointer(title)))
	return hwnd
}

func windowDpiScale(hwnd uintptr) float64 {
	if hwnd == 0 {
		return 1
	}
	dpi, _, _ := procGetDpiForWindow.Call(hwnd)
	if dpi == 0 {
		return 1
	}
	return float64(dpi) / 96.0
}

// applyWindowRegion 把窗口裁成圆角矩形（单位 DIP，内部换算成物理像素）。
func applyWindowRegion(widthDIP, heightDIP, radiusDIP int) {
	hwnd := appWindowHandle()
	if hwnd == 0 {
		slog.Warn("未找到窗口句柄，跳过窗口区域裁剪")
		return
	}
	scale := windowDpiScale(hwnd)
	w := int(float64(widthDIP) * scale)
	h := int(float64(heightDIP) * scale)
	r := int(float64(radiusDIP) * scale)
	if r <= 0 {
		r = 1
	}
	hrgn, _, _ := procCreateRoundRect.Call(0, 0, uintptr(w), uintptr(h), uintptr(r*2), uintptr(r*2))
	if hrgn == 0 {
		slog.Warn("创建窗口圆角区域失败")
		return
	}
	// SetWindowRgn 成功时由系统接管 hrgn 句柄，失败时需自行释放。
	ret, _, _ := procSetWindowRgn.Call(hwnd, hrgn, 1)
	if ret == 0 {
		procDeleteObject.Call(hrgn)
		slog.Warn("设置窗口区域失败")
	}
}

// clearWindowRegion 恢复主窗口的矩形区域。
func clearWindowRegion() {
	hwnd := appWindowHandle()
	if hwnd == 0 {
		return
	}
	procSetWindowRgn.Call(hwnd, 0, 1)
}
