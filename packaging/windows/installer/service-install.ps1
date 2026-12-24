param(
    [Parameter(Mandatory = $true)][string]$InstallDirectory,
    [string]$PasswordFile = "",
    [string]$NoticeFile = "",
    # Silent Setup: nobody can type a password, so a fresh installation makes one
    # that is never shown and Caspian Control offers to make another.
    [switch]$GeneratePassword,
    # Changes nothing. Exit 0 when the saved settings would be kept.
    [switch]$CheckState
)
$ErrorActionPreference = "Stop"
. (Join-Path $PSScriptRoot "state-folder.ps1")

function Invoke-SC([string[]]$ServiceArgs) {
    $result = & sc.exe @ServiceArgs 2>&1
    if ($LASTEXITCODE -ne 0) { throw "sc.exe failed: $($ServiceArgs -join ' '): $($result -join ' ')" }
}

$executable = Join-Path $InstallDirectory "caspian.exe"
$state = Join-Path $env:ProgramData "Caspian"
$panelAccount = "NT SERVICE\caspian-panel"
if ($CheckState) { exit [int](-not (Test-CaspianKeptState $state)) }
$notice = Initialize-CaspianStateFolder $state
if ($notice -and $NoticeFile) { [IO.File]::WriteAllText($NoticeFile, $notice) }

if (-not (Get-Service caspian-panel -ErrorAction SilentlyContinue)) {
    New-Service -Name caspian-panel -BinaryPathName "`"$executable`" serve --panel" -DisplayName "Caspian-BYOC (panel)" -StartupType Automatic | Out-Null
}
Invoke-SC @("config", "caspian-panel", "start=", "auto")
Invoke-SC @("config", "caspian-panel", "obj=", $panelAccount)
Invoke-SC @("sidtype", "caspian-panel", "unrestricted")
Invoke-SC @("failure", "caspian-panel", "reset=", "300", "actions=", "restart/2000/restart/2000/restart/2000")

if (-not (Get-Service caspian -ErrorAction SilentlyContinue)) {
    New-Service -Name caspian -BinaryPathName "`"$executable`" serve --privileged" -DisplayName "Caspian-BYOC (privileged)" -StartupType Automatic | Out-Null
}
Invoke-SC @("config", "caspian", "start=", "auto")
Invoke-SC @("failure", "caspian", "reset=", "300", "actions=", "restart/2000/restart/2000/restart/2000")

$stateFile = Join-Path $state "state.json"
$seed = Join-Path $state "first-run-password"
if (-not (Test-Path $stateFile)) {
    # Empty. Says that nobody has seen the panel password.
    $unshown = Join-Path $state "panel-password-not-shown"
    if ($GeneratePassword) {
        $bytes = New-Object byte[] 18
        [Security.Cryptography.RandomNumberGenerator]::Create().GetBytes($bytes)
        $password = [Convert]::ToBase64String($bytes)
        [IO.File]::WriteAllText($unshown, "")
    } else {
        if (-not $PasswordFile -or -not (Test-Path -LiteralPath $PasswordFile)) {
            throw "A fresh installation needs a panel password from Setup."
        }
        try {
            $password = ([IO.File]::ReadAllText($PasswordFile, [Text.Encoding]::UTF8)) -replace "`r?`n$", ""
        } finally {
            Remove-Item -LiteralPath $PasswordFile -Force -ErrorAction SilentlyContinue
        }
        if ($password.Length -lt 8) { throw "The panel password must contain at least 8 characters." }
        Remove-Item -LiteralPath $unshown -Force -ErrorAction SilentlyContinue
    }
    [IO.File]::WriteAllText($seed, $password)
    & icacls.exe $seed /inheritance:r /grant:r "${panelAccount}:F" "*S-1-5-18:F" | Out-Null
}

Start-Service caspian
Start-Service caspian-panel
