//go:build !windows

package main

// 非 Windows 平台无需裁剪窗口区域。
func applyWindowRegion(widthDIP, heightDIP, radiusDIP int) {}
func clearWindowRegion()                                  {}
