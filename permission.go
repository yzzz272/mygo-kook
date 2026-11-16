package main

import (
	"net/url"
	"strings"
	"sync"

	"github.com/egoist/mygo"
)

// kookPermissionHosts are the only origins whose pages may use the
// microphone. The hosts are exact: a lookalike or a subdomain gets nothing.
var kookPermissionHosts = map[string]bool{
	"www.kookapp.cn": true,
	"kookapp.cn":     true,
}

func isKookOrigin(origin string) bool {
	u, err := url.Parse(origin)
	if err != nil || !strings.EqualFold(u.Scheme, "https") {
		return false
	}
	if port := u.Port(); port != "" && port != "443" {
		return false
	}
	return kookPermissionHosts[strings.ToLower(u.Hostname())]
}

func isKookHost(host string) bool {
	host = strings.ToLower(host)
	return host == "kookapp.cn" || strings.HasSuffix(host, ".kookapp.cn")
}

func isHTTPURL(raw string) bool {
	u, err := url.Parse(raw)
	if err != nil {
		return false
	}
	switch strings.ToLower(u.Scheme) {
	case "http", "https":
		return true
	}
	return false
}

func isKookURL(raw string) bool {
	u, err := url.Parse(raw)
	if err != nil || !strings.EqualFold(u.Scheme, "https") {
		return false
	}
	return isKookHost(u.Hostname())
}

func microphoneOnly(req mygo.PermissionRequest) bool {
	return len(req.Permissions) == 1 && req.Permissions[0] == mygo.PermissionMicrophone
}

func allowPermission(req mygo.PermissionRequest) bool {
	return isKookOrigin(req.Origin) && microphoneOnly(req)
}

type navigationAction int

const (
	navigateInWindow navigationAction = iota
	openInBrowser
	blockNavigation
)

// navigationFor decides what the window does with a top-level navigation.
// KOOK pages stay in the window; a user-clicked link to another site goes to
// the default browser; script-initiated https redirects stay in the window
// so sign-in flows keep working; non-http(s) schemes are blocked.
func navigationFor(raw string, userInitiated bool) navigationAction {
	u, err := url.Parse(raw)
	if err != nil {
		return blockNavigation
	}
	switch strings.ToLower(u.Scheme) {
	case "https":
		if isKookHost(u.Hostname()) {
			return navigateInWindow
		}
		if userInitiated {
			return openInBrowser
		}
		return navigateInWindow
	case "http":
		if userInitiated {
			return openInBrowser
		}
		return blockNavigation
	default:
		return blockNavigation
	}
}

type popupAction int

const (
	denyPopup popupAction = iota
	openPopupInApp
	openPopupInBrowser
)

// popupFor decides what happens to window.open() and target="_blank" links.
// A user-opened KOOK popup stays in the app, in a window of its own, so it
// shares the login session; a user-opened popup of another site goes to the
// default browser; script-opened popups are refused.
func popupFor(raw string, userInitiated bool) popupAction {
	if !userInitiated {
		return denyPopup
	}
	if isKookURL(raw) {
		return openPopupInApp
	}
	if isHTTPURL(raw) {
		return openPopupInBrowser
	}
	return denyPopup
}

// microphoneConsent remembers the origins the user allowed for the rest of
// the run. A denial is not remembered, so the next request asks again.
type microphoneConsent struct {
	mu      sync.Mutex
	allowed map[string]bool
}

func (c *microphoneConsent) allow(win *mygo.Window, origin string) bool {
	c.mu.Lock()
	ok := c.allowed[origin]
	c.mu.Unlock()
	if ok {
		return true
	}

	res, err := mygo.Dialog.Message(mygo.MessageOptions{
		Parent:        win,
		Type:          mygo.MessageQuestion,
		Title:         "KOOK Web 麦克风权限",
		Message:       "允许 KOOK 使用麦克风吗？",
		Detail:        "请求来源：" + origin + "\n\n仅在你加入语音通话时需要。拒绝后，下次请求会再次询问。",
		Buttons:       []string{"允许", "取消"},
		DefaultButton: 1,
		CancelButton:  1,
	})
	if err != nil || res.Button != 0 {
		return false
	}

	c.mu.Lock()
	if c.allowed == nil {
		c.allowed = map[string]bool{}
	}
	c.allowed[origin] = true
	c.mu.Unlock()
	return true
}
