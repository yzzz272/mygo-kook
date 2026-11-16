# Builds build\KOOK-Web.exe: a Windows GUI executable with no console window.
#
#   pwsh -File build.ps1
#   pwsh -File build.ps1 -GoExe C:\path\to\go.exe
#
# Go is looked up in this order: -GoExe, then go on PATH, then
# ..\tools\go1.27.3\bin\go.exe next to this repository (a toolchain unpacked
# beside the repo, not inside it). Needs Go 1.27.3 or newer for windows/amd64.
# No Bun, Node or cgo.

[CmdletBinding()]
param(
    [string]$GoExe = ""
)

$ErrorActionPreference = "Stop"
$root = Split-Path -Parent $MyInvocation.MyCommand.Path
Set-Location $root

function Resolve-GoExe {
    param([string]$Explicit)

    if ($Explicit) {
        if (-not (Test-Path -LiteralPath $Explicit)) {
            throw "-GoExe '$Explicit' does not exist."
        }
        return (Resolve-Path -LiteralPath $Explicit).Path
    }

    $onPath = Get-Command go -CommandType Application -ErrorAction SilentlyContinue
    if ($onPath) {
        return $onPath.Source
    }

    $sibling = Join-Path (Split-Path -Parent $root) "tools\go1.27.3\bin\go.exe"
    if (Test-Path -LiteralPath $sibling) {
        return (Resolve-Path -LiteralPath $sibling).Path
    }

    throw "Go 1.27.3+ not found. Install Go and put it on PATH, or pass -GoExe <path to go.exe>."
}

$GoExe = Resolve-GoExe -Explicit $GoExe

$out = Join-Path $root "build\KOOK-Web.exe"
if (Test-Path -LiteralPath $out) {
    try {
        $probe = [System.IO.File]::Open($out, [System.IO.FileMode]::Open, [System.IO.FileAccess]::Write, [System.IO.FileShare]::None)
        $probe.Close()
    } catch {
        throw "$out is in use. Close the running KOOK Web window and run build.ps1 again."
    }
}

# Process-local only: nothing here changes the machine's environment or PATH.
$env:CGO_ENABLED = "0"
$env:GOTOOLCHAIN = "local"
$env:GOOS = "windows"
$env:GOARCH = "amd64"

New-Item -ItemType Directory -Force -Path (Join-Path $root "build") | Out-Null

& $GoExe build -trimpath -buildvcs=false -ldflags "-s -w -H=windowsgui" -o $out .
if ($LASTEXITCODE -ne 0) {
    throw "go build failed with exit code $LASTEXITCODE"
}

$exe = Get-Item -LiteralPath $out
$size = [math]::Round($exe.Length / 1MB, 2)
Write-Host "Built $($exe.FullName) ($size MiB)"
