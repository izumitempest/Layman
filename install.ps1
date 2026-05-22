# Layman Programming Language - Elegant Windows Installer
# Run in PowerShell as Administrator

$ErrorActionPreference = "Stop"

Write-Host "==============================================" -ForegroundColor Blue
Write-Host "📥 Layman Standalone global installation beginning..." -ForegroundColor White -Bold
Write-Host "==============================================" -ForegroundColor Blue

# Target paths
$InstallDir = "C:\Program Files\Layman"
$ExePath = "$InstallDir\layman.exe"
$GitHubRepo = "layman-lang/layman"
$DownloadUrl = "https://github.com/$GitHubRepo/releases/latest/download/layman-windows.exe"

# 1. Ensure installation directory exists
if (-not (Test-Path $InstallDir)) {
    Write-Host "• Creating directory: $InstallDir..." -ForegroundColor Cyan
    New-Item -ItemType Directory -Force -Path $InstallDir | Out-Null
}

# 2. Download executable
Write-Host "• Fetching latest Layman binary..." -ForegroundColor Cyan
Invoke-WebRequest -Uri $DownloadUrl -OutFile $ExePath -UserAgent "LaymanWindowsInstaller/1.0"

# 3. Add to User Path
Write-Host "• Checking system environment PATH..." -ForegroundColor Cyan
$UserPath = [Environment]::GetEnvironmentVariable("Path", [EnvironmentVariableTarget]::User)
if ($UserPath -split ';' -notcontains $InstallDir) {
    Write-Host "• Adding Layman to User PATH environment variable..." -ForegroundColor Green
    $NewPath = $UserPath + ";" + $InstallDir
    [Environment]::SetEnvironmentVariable("Path", $NewPath, [EnvironmentVariableTarget]::User)
    $env:Path += ";$InstallDir"
}

Write-Host "`n==============================================" -ForegroundColor Green
Write-Host "✅ Installation complete!" -ForegroundColor White -Bold
Write-Host "Layman is now installed globally."
Write-Host "Go must be installed for 'layman run' and 'layman build'." -ForegroundColor Yellow
Write-Host "Restart your terminal, then run: layman run script.dvn" -ForegroundColor Green
Write-Host "==============================================" -ForegroundColor Green
