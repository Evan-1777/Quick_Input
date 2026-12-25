#Requires -Version 5.1
<#
.SYNOPSIS
    安装、升级或卸载 Quick Input（Windows 11 x64）。
.DESCRIPTION
    从 GitHub Releases 下载便携压缩包，通过 SHA256SUMS.txt 校验后安装至
    %LOCALAPPDATA%\Programs\QuickInput，并创建开始菜单快捷方式。
#>
param(
    [string]$Version = "",
    [string]$Repo = "Evan-1777/Quick_Input",
    [switch]$Desktop,
    [switch]$Startup,
    [switch]$Uninstall,
    [switch]$RemoveData
)

$ErrorActionPreference = "Stop"
[Net.ServicePointManager]::SecurityProtocol = [Net.ServicePointManager]::SecurityProtocol -bor [Net.SecurityProtocolType]::Tls12
$InstallDir = Join-Path $env:LOCALAPPDATA "Programs\QuickInput"
$ExePath = Join-Path $InstallDir "Quick Input.exe"
$DataDir = Join-Path $env:APPDATA "QuickInput"
$StartMenuShortcut = Join-Path $env:APPDATA "Microsoft\Windows\Start Menu\Programs\Quick Input.lnk"
$DesktopShortcut = Join-Path ([Environment]::GetFolderPath("Desktop")) "Quick Input.lnk"
$StartupShortcut = Join-Path $env:APPDATA "Microsoft\Windows\Start Menu\Programs\Startup\Quick Input.lnk"

function New-Shortcut {
    param([string]$Path, [string]$Target, [string]$WorkingDir)
    $shell = New-Object -ComObject WScript.Shell
    $sc = $shell.CreateShortcut($Path)
    $sc.TargetPath = $Target
    $sc.WorkingDirectory = $WorkingDir
    $sc.Description = "Quick Input"
    $sc.Save()
}

if ($Uninstall) {
    Get-Process -Name "Quick Input" -ErrorAction SilentlyContinue | Stop-Process -Force
    Start-Sleep -Milliseconds 300
    foreach ($sc in @($StartMenuShortcut, $DesktopShortcut, $StartupShortcut)) {
        if (Test-Path $sc) { Remove-Item $sc -Force }
    }
    if (Test-Path $InstallDir) { Remove-Item $InstallDir -Recurse -Force }
    if ($RemoveData -and (Test-Path $DataDir)) { Remove-Item $DataDir -Recurse -Force }
    Write-Host "已卸载 Quick Input。"
    exit 0
}

if (-not $Version) {
    $release = Invoke-RestMethod -Uri "https://api.github.com/repos/$Repo/releases/latest" -Headers @{ "User-Agent" = "QuickInput-Installer" } -UseBasicParsing
    $Version = $release.tag_name
}
if (-not $Version.StartsWith("v")) {
    $Version = "v$Version"
}

$zipName = "QuickInput-$Version-windows-amd64.zip"
$baseUrl = "https://github.com/$Repo/releases/download/$Version"
$tmp = Join-Path ([IO.Path]::GetTempPath()) ("quickinput-install-" + [guid]::NewGuid().ToString("N"))
New-Item -ItemType Directory -Force -Path $tmp | Out-Null

try {
    $zipFile = Join-Path $tmp $zipName
    $sumFile = Join-Path $tmp "SHA256SUMS.txt"

    Write-Host "正在下载 Quick Input $Version ..."
    Invoke-WebRequest -Uri "$baseUrl/$zipName" -OutFile $zipFile -UseBasicParsing
    Invoke-WebRequest -Uri "$baseUrl/SHA256SUMS.txt" -OutFile $sumFile -UseBasicParsing

    $line = Get-Content $sumFile | Where-Object { $_ -match ("^([0-9a-fA-F]{64})\s+" + [regex]::Escape($zipName) + "$") } | Select-Object -First 1
    $expected = if ($line) { ($line -split '\s+')[0] } else { "" }
    if (-not $expected) {
        throw "在 SHA256SUMS.txt 中未找到 $zipName 的校验值。"
    }
    $actual = (Get-FileHash $zipFile -Algorithm SHA256).Hash.ToLowerInvariant()
    if ($actual -ne $expected.ToLowerInvariant()) {
        throw "SHA-256 校验失败：期望 $expected，实际 $actual。"
    }

    Get-Process -Name "Quick Input" -ErrorAction SilentlyContinue | Stop-Process -Force
    Start-Sleep -Milliseconds 300

    New-Item -ItemType Directory -Force -Path $InstallDir | Out-Null
    Expand-Archive -Path $zipFile -DestinationPath $InstallDir -Force

    New-Shortcut -Path $StartMenuShortcut -Target $ExePath -WorkingDir $InstallDir
    if ($Desktop) { New-Shortcut -Path $DesktopShortcut -Target $ExePath -WorkingDir $InstallDir }
    if ($Startup) { New-Shortcut -Path $StartupShortcut -Target $ExePath -WorkingDir $InstallDir }

    Write-Host "已安装 Quick Input $Version 到 $InstallDir"
} finally {
    if (Test-Path $tmp) { Remove-Item $tmp -Recurse -Force }
}
