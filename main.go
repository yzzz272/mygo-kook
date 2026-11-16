package main

import (
	"fmt"
	"os"

	"github.com/egoist/mygo"
)

const (
	appName    = "KOOK Web"
	appVersion = "0.1.0"
	kookURL    = "https://www.kookapp.cn/app/home/friend/online"
)

func main() {
	defer func() {
		if r := recover(); r != nil {
			showError("KOOK Web 启动失败", fmt.Sprint(r))
			os.Exit(1)
		}
	}()

	if err := run(); err != nil {
		showError("KOOK Web 无法启动", err.Error())
		os.Exit(1)
	}
}

func run() error {
	if err := checkWebView2(); err != nil {
		return err
	}

	mygo.App.SetName(appName)
	mygo.App.SetVersion(appVersion)
	mygo.App.WhenReady(openMainWindow)
	return mygo.App.Run()
}

func openMainWindow() {
	win := mygo.NewWindow(mygo.WindowOptions{
		Title:           appName,
		URL:             kookURL,
		Width:           1280,
		Height:          840,
		MinWidth:        800,
		MinHeight:       600,
		BackgroundColor: "light-dark(#ffffff, #1e1e1e)",
		Page: mygo.PageOptions{
			DevTools:             mygo.DevToolsDisabled,
			BackgroundThrottling: mygo.ThrottlingOff,
		},
	})

	page := win.Page()
	page.OnPageTitleUpdated(func(e *mygo.TitleEvent) { e.PreventDefault() })

	consent := &microphoneConsent{}
	page.SetPermissionHandler(func(req mygo.PermissionRequest) bool {
		if !allowPermission(req) {
			return false
		}
		return consent.allow(win, req.Origin)
	})

	page.SetWindowOpenHandler(func(req mygo.WindowOpenRequest) *mygo.WindowOptions {
		switch popupFor(req.URL, req.UserInitiated) {
		case openPopupInApp:
			return &mygo.WindowOptions{
				Width:  960,
				Height: 720,
				Page:   mygo.PageOptions{DevTools: mygo.DevToolsDisabled},
			}
		case openPopupInBrowser:
			target := req.URL
			go func() { _ = mygo.Shell.OpenExternal(target) }()
		}
		return nil
	})

	page.OnWillNavigate(func(e *mygo.NavigateEvent) {
		switch navigationFor(e.URL, e.UserInitiated) {
		case openInBrowser:
			e.PreventDefault()
			target := e.URL
			go func() { _ = mygo.Shell.OpenExternal(target) }()
		case blockNavigation:
			e.PreventDefault()
		}
	})
}
