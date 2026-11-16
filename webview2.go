package main

import (
	"fmt"
	"os"
	"path/filepath"
	"unsafe"

	"golang.org/x/sys/windows"
	"golang.org/x/sys/windows/registry"
)

const webView2DownloadURL = "https://go.microsoft.com/fwlink/p/?LinkId=2124703"

// webView2Channels are the EdgeUpdate channels of the WebView2 Runtime,
// most stable first, as WebView2Loader.dll tries them.
var webView2Channels = []string{
	"{F3017226-FE2A-4295-8BDF-00C3A9A7E4C5}", // Stable (Evergreen)
	"{2CD8A007-E189-409D-A2C8-9AF4EF3C72AA}", // Beta
	"{0D50BFEC-CD6A-4F9A-964C-C7416E3ACB10}", // Dev
	"{65C35B14-6C1D-4122-AC46-7148CC9D6497}", // Canary
}

// checkWebView2 mirrors MyGo's own runtime lookup, so the app refuses to
// start with an actionable message instead of showing a blank window.
func checkWebView2() error {
	if dir := os.Getenv("WEBVIEW2_BROWSER_EXECUTABLE_FOLDER"); dir != "" {
		if hasWebView2Files(dir) {
			return nil
		}
		return fmt.Errorf("WEBVIEW2_BROWSER_EXECUTABLE_FOLDER 指向的目录不是完整的 WebView2 运行时：%s\n\n请安装 WebView2 Runtime 后重试：\n%s", dir, webView2DownloadURL)
	}

	for _, channel := range webView2Channels {
		keyPath := `SOFTWARE\Microsoft\EdgeUpdate\ClientState\` + channel
		for _, root := range []registry.Key{registry.LOCAL_MACHINE, registry.CURRENT_USER} {
			for _, view := range []uint32{registry.WOW64_32KEY, registry.WOW64_64KEY} {
				key, err := registry.OpenKey(root, keyPath, registry.QUERY_VALUE|view)
				if err != nil {
					continue
				}
				dir, _, err := key.GetStringValue("EBWebView")
				_ = key.Close()
				if err == nil && hasWebView2Files(dir) {
					return nil
				}
			}
		}
	}
	return fmt.Errorf("未找到 Microsoft Edge WebView2 运行时。\n\nKOOK Web 需要 WebView2 才能显示页面，请安装后重新启动：\n%s", webView2DownloadURL)
}

func hasWebView2Files(dir string) bool {
	if _, err := os.Stat(filepath.Join(dir, "msedgewebview2.exe")); err != nil {
		return false
	}
	_, err := os.Stat(filepath.Join(dir, "EBWebView", "x64", "EmbeddedBrowserWebView.dll"))
	return err == nil
}

var (
	user32          = windows.NewLazySystemDLL("user32.dll")
	procMessageBoxW = user32.NewProc("MessageBoxW")
)

func showError(title, text string) {
	t, err := windows.UTF16PtrFromString(text)
	if err != nil {
		return
	}
	c, err := windows.UTF16PtrFromString(title)
	if err != nil {
		return
	}
	const (
		mbOK            = 0x0
		mbIconError     = 0x10
		mbSetForeground = 0x10000
	)
	_, _, _ = procMessageBoxW.Call(0, uintptr(unsafe.Pointer(t)), uintptr(unsafe.Pointer(c)), mbOK|mbIconError|mbSetForeground)
}
