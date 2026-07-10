param(
    [string]$InstallDir = "$env:LOCALAPPDATA\Programs\goto"
)

$ErrorActionPreference = 'Stop'

if (-not (Get-Command go -ErrorAction SilentlyContinue)) {
    Write-Error "go was not found on PATH. Install Go, then rerun this script."
}

if ([string]::IsNullOrWhiteSpace($InstallDir)) {
    Write-Error "InstallDir cannot be empty."
}

$ScriptDir = Split-Path -Parent $MyInvocation.MyCommand.Path
Set-Location $ScriptDir

$BinaryName = 'goto.exe'
$AliasBinaryName = 'gt.exe'
$InstallPath = Join-Path $InstallDir $BinaryName
$AliasInstallPath = Join-Path $InstallDir $AliasBinaryName

Write-Host "Building $BinaryName..."
& go build -o $BinaryName .

Write-Host "Installing to $InstallPath and $AliasInstallPath..."
New-Item -ItemType Directory -Path $InstallDir -Force | Out-Null
Copy-Item -Path (Join-Path $ScriptDir $BinaryName) -Destination $InstallPath -Force
Copy-Item -Path (Join-Path $ScriptDir $BinaryName) -Destination $AliasInstallPath -Force

$UserPath = [Environment]::GetEnvironmentVariable('Path', 'User')
if ($null -eq $UserPath) {
    $UserPath = ''
}

$PathEntries = $UserPath -split ';' | Where-Object { -not [string]::IsNullOrWhiteSpace($_) }
$InstallDirFull = [System.IO.Path]::GetFullPath($InstallDir).TrimEnd('\')
$AlreadyOnPath = $false

foreach ($Entry in $PathEntries) {
    if ([System.IO.Path]::GetFullPath($Entry).TrimEnd('\') -ieq $InstallDirFull) {
        $AlreadyOnPath = $true
        break
    }
}

Write-Host
Write-Host "Installed goto to $InstallPath"
Write-Host "Installed gt to $AliasInstallPath as a short alias for goto"

if (-not $AlreadyOnPath) {
    $NewUserPath = if ([string]::IsNullOrWhiteSpace($UserPath)) {
        $InstallDir
    } else {
        "$UserPath;$InstallDir"
    }

    [Environment]::SetEnvironmentVariable('Path', $NewUserPath, 'User')
    Write-Host
    Write-Host "Added $InstallDir to your User PATH."
    Write-Host "Restart your shell for the PATH change to take effect."
}

Write-Host
Write-Host "Next: enable persistent PowerShell integration and completion so 'goto <name>' and 'gt <name>' can change directories."
Write-Host 'Run:'
Write-Host '  goto install powershell'
Write-Host 'Open a new PowerShell session, or reload $PROFILE, after running it.'
