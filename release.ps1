# Packages the local release assets under build\release (ignored by git):
#
#   mygo-kook-v<version>-windows-amd64.zip   KOOK-Web.exe + README + LICENSE + THIRD_PARTY_NOTICES.md
#   SHA256SUMS.txt                            hashes of the archive and the loose executable
#   RELEASE_NOTES-v<version>.md               prose for the GitHub Release body
#
#   pwsh -File release.ps1              # build, then package
#   pwsh -File release.ps1 -SkipBuild   # package the existing build\KOOK-Web.exe
#
# The version comes from appVersion in main.go. Nothing is uploaded anywhere.

[CmdletBinding()]
param(
    [switch]$SkipBuild
)

$ErrorActionPreference = "Stop"
$root = Split-Path -Parent $MyInvocation.MyCommand.Path
Set-Location $root

if (-not $SkipBuild) {
    & (Join-Path $root "build.ps1")
}

$exe = Join-Path $root "build\KOOK-Web.exe"
if (-not (Test-Path -LiteralPath $exe)) {
    throw "$exe is missing. Run build.ps1 first, or drop -SkipBuild."
}

$mainGo = Get-Content -Raw -LiteralPath (Join-Path $root "main.go")
if ($mainGo -notmatch 'appVersion\s*=\s*"([0-9]+\.[0-9]+\.[0-9]+)"') {
    throw "cannot read appVersion from main.go"
}
$version = $Matches[1]

$releaseDir = Join-Path $root "build\release"
$stage = Join-Path $releaseDir "stage"
$zipName = "mygo-kook-v$version-windows-amd64.zip"
$zipPath = Join-Path $releaseDir $zipName

New-Item -ItemType Directory -Force -Path $releaseDir | Out-Null
if (Test-Path -LiteralPath $stage) {
    Remove-Item -Recurse -Force -LiteralPath $stage
}
New-Item -ItemType Directory -Force -Path $stage | Out-Null

foreach ($name in @("README.md", "LICENSE", "THIRD_PARTY_NOTICES.md")) {
    Copy-Item -LiteralPath (Join-Path $root $name) -Destination $stage
}
Copy-Item -LiteralPath $exe -Destination $stage

if (Test-Path -LiteralPath $zipPath) {
    Remove-Item -Force -LiteralPath $zipPath
}
Compress-Archive -Path (Join-Path $stage "*") -DestinationPath $zipPath -CompressionLevel Optimal
Remove-Item -Recurse -Force -LiteralPath $stage

$zipHash = (Get-FileHash -Algorithm SHA256 -LiteralPath $zipPath).Hash
$exeHash = (Get-FileHash -Algorithm SHA256 -LiteralPath $exe).Hash
@(
    "$zipHash  $zipName"
    "$exeHash  KOOK-Web.exe"
) | Set-Content -Encoding ascii -LiteralPath (Join-Path $releaseDir "SHA256SUMS.txt")

$notes = @"
# mygo-kook v$version (Windows x64)

> **AI 生成声明：本项目的封装代码、文档与构建配置由 AI 生成和整理。**

KOOK Web 的桌面封装：一个原生 Windows 窗口直接加载 KOOK 官方网站。

## 下载

- ``$zipName``：解压后运行 ``KOOK-Web.exe``

## 要求

- Windows 10/11 x64
- Microsoft Edge WebView2 Runtime（Windows 11 通常已自带）

## 说明

- 本版本未做代码签名，首次运行可能出现 Windows SmartScreen 提示。
- 麦克风权限只对 KOOK 官方来源弹窗询问；**语音通话尚未端到端验证**，详见 README。
- 本项目与 KOOK 官方无关，采用 MIT 许可；随附第三方许可声明见 ``THIRD_PARTY_NOTICES.md``。

SHA256：``$zipHash``
"@
Set-Content -Encoding utf8 -LiteralPath (Join-Path $releaseDir "RELEASE_NOTES-v$version.md") -Value $notes

$zip = Get-Item -LiteralPath $zipPath
Write-Host "Packaged $($zip.FullName) ($([math]::Round($zip.Length / 1MB, 2)) MiB)"
Write-Host "SHA256 $zipHash"
