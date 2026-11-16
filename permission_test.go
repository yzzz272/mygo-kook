package main

import (
	"testing"

	"github.com/egoist/mygo"
)

func TestIsKookOrigin(t *testing.T) {
	tests := []struct {
		origin string
		want   bool
	}{
		{"https://www.kookapp.cn", true},
		{"https://kookapp.cn", true},
		{"https://WWW.KOOKAPP.CN", true},
		{"https://www.kookapp.cn:443", true},
		{"http://www.kookapp.cn", false},
		{"https://www.kookapp.cn:8443", false},
		{"https://evil.kookapp.cn", false},
		{"https://www.kookapp.cn.evil.com", false},
		{"https://kookapp.cn.evil.com", false},
		{"", false},
		{"not a url", false},
	}
	for _, tt := range tests {
		if got := isKookOrigin(tt.origin); got != tt.want {
			t.Errorf("isKookOrigin(%q) = %v, want %v", tt.origin, got, tt.want)
		}
	}
}

func TestAllowPermission(t *testing.T) {
	tests := []struct {
		name string
		req  mygo.PermissionRequest
		want bool
	}{
		{
			name: "microphone from KOOK",
			req:  mygo.PermissionRequest{Origin: "https://www.kookapp.cn", Permissions: []mygo.Permission{mygo.PermissionMicrophone}},
			want: true,
		},
		{
			name: "microphone from another origin",
			req:  mygo.PermissionRequest{Origin: "https://example.com", Permissions: []mygo.Permission{mygo.PermissionMicrophone}},
			want: false,
		},
		{
			name: "camera and microphone together",
			req:  mygo.PermissionRequest{Origin: "https://www.kookapp.cn", Permissions: []mygo.Permission{mygo.PermissionCamera, mygo.PermissionMicrophone}},
			want: false,
		},
		{
			name: "camera only",
			req:  mygo.PermissionRequest{Origin: "https://www.kookapp.cn", Permissions: []mygo.Permission{mygo.PermissionCamera}},
			want: false,
		},
		{
			name: "notifications",
			req:  mygo.PermissionRequest{Origin: "https://www.kookapp.cn", Permissions: []mygo.Permission{mygo.PermissionNotifications}},
			want: false,
		},
		{
			name: "no permissions",
			req:  mygo.PermissionRequest{Origin: "https://www.kookapp.cn"},
			want: false,
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := allowPermission(tt.req); got != tt.want {
				t.Errorf("allowPermission(%+v) = %v, want %v", tt.req, got, tt.want)
			}
		})
	}
}

func TestPopupFor(t *testing.T) {
	tests := []struct {
		name          string
		url           string
		userInitiated bool
		want          popupAction
	}{
		{"KOOK popup", "https://www.kookapp.cn/app/discover", true, openPopupInApp},
		{"KOOK subdomain popup", "https://acc.kookapp.cn", true, openPopupInApp},
		{"external popup", "https://example.com/", true, openPopupInBrowser},
		{"lookalike popup", "https://kookapp.cn.evil.com/", true, openPopupInBrowser},
		{"script popup", "https://www.kookapp.cn/app/discover", false, denyPopup},
		{"external script popup", "https://example.com/", false, denyPopup},
		{"custom scheme popup", "kook://channel/123", true, denyPopup},
		{"invalid popup", "://", true, denyPopup},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := popupFor(tt.url, tt.userInitiated); got != tt.want {
				t.Errorf("popupFor(%q, %v) = %v, want %v", tt.url, tt.userInitiated, got, tt.want)
			}
		})
	}
}

func TestNavigationFor(t *testing.T) {
	tests := []struct {
		name          string
		url           string
		userInitiated bool
		want          navigationAction
	}{
		{"KOOK page", "https://www.kookapp.cn/app/home/friend/online", true, navigateInWindow},
		{"KOOK subdomain", "https://accounts.kookapp.cn/oauth2/authorize", true, navigateInWindow},
		{"external link clicked", "https://example.com/", true, openInBrowser},
		{"lookalike link clicked", "https://kookapp.cn.evil.com/", true, openInBrowser},
		{"external redirect", "https://example.com/", false, navigateInWindow},
		{"plain http clicked", "http://example.com/", true, openInBrowser},
		{"plain http redirect", "http://example.com/", false, blockNavigation},
		{"custom scheme", "kook://channel/123", true, blockNavigation},
		{"mailto", "mailto:a@example.com", true, blockNavigation},
		{"invalid", "://", true, blockNavigation},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := navigationFor(tt.url, tt.userInitiated); got != tt.want {
				t.Errorf("navigationFor(%q, %v) = %v, want %v", tt.url, tt.userInitiated, got, tt.want)
			}
		})
	}
}
