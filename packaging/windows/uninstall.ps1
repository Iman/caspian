# SPDX-License-Identifier: AGPL-3.0-or-later
# Copyright (C) 2026 Iman Samizadeh
#
# Remove Caspian-BYOC from Windows. Stops both services first, which makes the
# privileged service replay its teardown journal (routes, filters, the tunnel
# adapter), then deletes the services, the program directory and the state.
# No link is followed while deleting.
$ErrorActionPreference = "SilentlyContinue"
. (Join-Path $PSScriptRoot "installer\state-folder.ps1")
foreach ($svc in @("caspian-panel", "caspian")) {
    if (Get-Service -Name $svc -ErrorAction SilentlyContinue) {
        Stop-Service -Name $svc -Force
        & sc.exe delete $svc | Out-Null
    }
}
Remove-CaspianTree (Join-Path $env:ProgramFiles "Caspian")
$state = Join-Path $env:ProgramData "Caspian"
$item = Get-CaspianItem $state
if ($item -and ((Test-CaspianLink $item) -or (Test-CaspianDirectory $state (Get-CaspianFileOwners)))) {
    Remove-CaspianTree $state
} elseif ($item) {
    Write-Host "left in place, because another account owns it: $state"
}
foreach ($moved in @(Get-ChildItem -Path $env:ProgramData -Filter "Caspian.moved-*" -Force)) {
    Write-Host "left in place, check it and delete it by hand: $($moved.FullName)"
}
Write-Host "removed"
