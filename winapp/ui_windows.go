//go:build windows

package main

import (
	"os"
	"os/exec"
	"path/filepath"
	"syscall"

	"github.com/jchv/go-webview2"
	"github.com/ncruces/zenity"
)

func runUI(url string) {
	dataDir := filepath.Join(os.Getenv("LOCALAPPDATA"), "NailDataStudio")
	os.MkdirAll(dataDir, 0o755)
	w := webview2.NewWithOptions(webview2.WebViewOptions{
		DataPath:  dataDir,
		AutoFocus: true,
		WindowOptions: webview2.WindowOptions{
			Title: appName, Width: 1400, Height: 900, IconId: 2, Center: true,
		},
	})
	if w == nil {
		// Máy không có WebView2 Runtime: mở bằng trình duyệt mặc định
		openBrowser(url)
		zenity.Info("Nail Data Studio đang chạy trong trình duyệt.\n\nMáy này chưa có Microsoft Edge WebView2 Runtime nên không mở được cửa sổ riêng.\n\nBấm OK để THOÁT chương trình (hãy xuất file trước khi bấm).",
			zenity.Title(appName))
		return
	}
	defer w.Destroy()
	w.SetSize(1400, 900, webview2.HintNone)
	w.Navigate(url)
	w.Run()
}

func openBrowser(url string) {
	cmd := exec.Command("rundll32", "url.dll,FileProtocolHandler", url)
	cmd.SysProcAttr = &syscall.SysProcAttr{HideWindow: true}
	cmd.Start()
}

func reveal(path string) {
	if path == "" {
		return
	}
	cmd := exec.Command("explorer", "/select,", path)
	cmd.Start()
}
