# mygo-kook — KOOK Web（Windows x64 桌面封装）

> **AI 生成声明：本项目的封装代码、文档与构建配置由 AI 生成和整理。**

这是一个用 [MyGo](https://mygo.run/) 写的 KOOK 网页桌面壳：一个原生 Windows 窗口直接加载 KOOK 官方网站。没有本地镜像、没有前端构建、没有注入脚本，也不伪造 Electron/KOOK User-Agent。

## 快速开始

1. 从 [Releases](https://github.com/yzzz272/mygo-kook/releases) 下载 `mygo-kook-v0.1.0-windows-amd64.zip` 并解压（内含 `KOOK-Web.exe`、`README.md`、`LICENSE`、`THIRD_PARTY_NOTICES.md`）。
2. 双击 `KOOK-Web.exe`，首次打开会显示 KOOK 扫码登录页。
3. 用 KOOK 手机客户端扫码登录即可；登录状态保存在本机配置目录（跨重启保留尚未实测）。

系统要求：Windows 10/11 x64 + Microsoft Edge WebView2 Runtime（Windows 11 通常已自带）。缺少 WebView2 时程序会弹出提示和官方下载地址，而不是显示空白窗口。

## 行为

- 顶层页面：`https://www.kookapp.cn/app/home/friend/online`
- 窗口标题固定为 `KOOK Web`，初始 `1280×840`，最小 `800×600`
- 关闭页面后台节流，减少最小化对语音/消息的影响
- 外部链接：用户点击的站外链接交给默认浏览器；KOOK 站内弹窗在应用内新窗口打开并共享登录会话；脚本弹窗与非 http(s) 跳转被拒绝
- 远程页面按不受信任内容处理：没有 preload、没有 `mygo.Bind`、没有 `TrustedOrigins`，页面无法调用任何 Go 方法；TLS 校验保持 WebView2 默认
- 启动前检查 WebView2 Runtime

## 数据位置

- WebView2 配置与会话：`%LOCALAPPDATA%\KOOK Web\WebView2`（路径固定，跨版本不变；登录状态存于此）
- 退出登录或重置：关闭程序后删除上述目录
- 程序不在 exe 旁边写数据，不写注册表，不创建开机启动项

## 麦克风权限

1. 页面调用 `getUserMedia({audio: true})` 时，`Page.SetPermissionHandler` 先检查来源和权限种类。
2. 只有来源为 `https://www.kookapp.cn` 或 `https://kookapp.cn`（HTTPS、默认端口），且请求**只包含麦克风**时才继续。
3. 继续后弹出系统模态对话框询问（本构建未签名、无 manifest，系统按钮为“确定”= 允许、“取消”= 拒绝）；允许后本次运行内同一来源不再询问，拒绝不记忆，下次会再问。
4. 摄像头、通知、定位、混合请求（麦克风+摄像头）以及其他任何来源一律直接拒绝。

Windows 侧还需在“设置 → 隐私和安全性 → 麦克风”中允许桌面应用访问麦克风；本程序不修改系统隐私设置。

### 语音：尚未端到端验证

来源/权限策略有单元测试覆盖（`permission_test.go` 覆盖 `isKookOrigin`、`allowPermission`、`navigationFor`、`popupFor`）；授权对话框 `microphoneConsent.allow` 已实现，但**没有**单元测试，也**没有**在 KOOK 页面被真实触发。此外**没有**登录真实账号、加入真实语音频道、录制或播放音频，也没有做真实通话测试。语音能否工作还取决于 WebView2 的 WebRTC 实现、当前 KOOK 网页版本、本机麦克风设备和网络对 KOOK 语音/信令服务的可达性。请用真实账号自行验证。

## 构建

要求：Windows x64、Go 1.27.3 或更新版本（不需要 Bun/Node/cgo）。

```powershell
pwsh -File build.ps1
```

脚本按以下顺序查找 Go：`-GoExe` 参数 → PATH 上的 `go` → 仓库旁边解压的工具链 `..\tools\go1.27.3\bin\go.exe`。也可以显式指定：

```powershell
pwsh -File build.ps1 -GoExe C:\path\to\go.exe
```

产物固定为 `build\KOOK-Web.exe`（windows/amd64、GUI 子系统、无控制台窗口，`-trimpath`、`-buildvcs=false`、`-ldflags "-s -w -H=windowsgui"`，`CGO_ENABLED=0`）。构建只影响当前进程的环境变量，不改 PATH 或系统设置。

打包本地发布资产（ZIP + `SHA256SUMS.txt` + 发布说明，输出到被 git 忽略的 `build\release`，不上传任何内容）：

```powershell
pwsh -File release.ps1              # 先构建再打包
pwsh -File release.ps1 -SkipBuild   # 直接打包已有的 build\KOOK-Web.exe
```

## 验证记录

- `gofmt -l .` 无输出；`go vet ./...`、`go test ./...` 通过（来源、权限、弹窗、导航策略单元测试）
- `build.ps1` 成功生成 `build\KOOK-Web.exe`；PE 头为 machine `0x8664`（AMD64）、optional header `0x020B`（PE32+）、subsystem `2`（Windows GUI）
- 启动冒烟测试：窗口正常响应并显示 KOOK 扫码登录页，同时创建了 `%LOCALAPPDATA%\KOOK Web\WebView2`
- 未验证：真实账号登录、登录状态跨重启保留、语音通话端到端

## 已知限制

- 不做托盘、自动更新、安装器、开机启动、屏幕共享，也不完整模拟官方客户端
- 使用普通 `go build`，没有图标和版本资源；未做代码签名，首次运行可能出现 SmartScreen 提示
- KOOK 网页改版可能导致页面或语音行为变化，本封装不保证长期兼容
- 只是网页壳：账号、消息、语音数据都由 KOOK 官方网页与服务器处理

## 许可与 KOOK 的关系

- 本项目采用 [MIT License](LICENSE)，版权归 mygo-kook contributors。
- 本项目与 KOOK 官方**没有任何关系**，不是官方客户端，也未获其背书；KOOK 名称与相关资产归其权利人所有。本仓库和发布包都不包含 KOOK 的代码、图标或其他资产，运行时只是加载 KOOK 官网。
- 发布包内含 MyGo、purego、golang.org/x/* 与 Go 运行时的代码，其许可声明见 [THIRD_PARTY_NOTICES.md](THIRD_PARTY_NOTICES.md)，随发布包一同分发。
