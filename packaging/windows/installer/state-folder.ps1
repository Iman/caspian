# SPDX-License-Identifier: AGPL-3.0-or-later
# Copyright (C) 2026 Iman Samizadeh
#
# How %ProgramData%\Caspian, the panel's state folder, is made and removed. The
# one implementation for Setup (service-install.ps1), install.ps1 and
# uninstall.ps1, which load it with a dot. It only defines functions.
#
# The folder is used only when it is a real folder owned by SYSTEM,
# Administrators or the panel service. Otherwise it is not repaired in place: it
# is renamed and a new one is made.
#
# Nothing here follows a link.

# The service's SID follows from its name, so this works before the service
# exists.
function Get-CaspianServiceOwners {
    $text = (& sc.exe showsid caspian-panel) -join " "
    if ($text -notmatch 'S-1-5-80(-\d+)+') { throw "sc.exe showsid did not give the SID of the panel service." }
    return @("S-1-5-18", "S-1-5-32-544", $Matches[0])
}

# Files may also belong to the administrator who is installing. Where Windows is
# set to give an administrator's new files that person's own SID, the password
# reset leaves state.json so. A standard user never has the SID of the person
# running an elevated installer.
function Get-CaspianFileOwners {
    return @(Get-CaspianServiceOwners) + [Security.Principal.WindowsIdentity]::GetCurrent().User.Value
}

function Get-CaspianItem([string]$Path) {
    return Get-Item -LiteralPath $Path -Force -ErrorAction SilentlyContinue
}

function Test-CaspianLink($Item) {
    return ($Item.Attributes -band [IO.FileAttributes]::ReparsePoint) -ne 0
}

# An owner that cannot be read is not a trusted one.
function Test-CaspianOwner($Item, [string[]]$Owners) {
    try {
        $owner = (Get-Acl -LiteralPath $Item.FullName).GetOwner([Security.Principal.SecurityIdentifier]).Value
    } catch {
        return $false
    }
    return $Owners -contains $owner
}

function Test-CaspianDirectory([string]$Path, [string[]]$Owners) {
    $item = Get-CaspianItem $Path
    return [bool]($item -and $item.PSIsContainer -and -not (Test-CaspianLink $item) -and (Test-CaspianOwner $item $Owners))
}

# A regular file, not a link, with one name only, and owned by one of Owners.
function Test-CaspianFile([string]$Path, [string[]]$Owners) {
    $item = Get-CaspianItem $Path
    if (-not $item -or $item.PSIsContainer -or (Test-CaspianLink $item)) { return $false }
    if (-not (Test-CaspianOwner $item $Owners)) { return $false }
    $names = @(& fsutil.exe hardlink list $item.FullName | Where-Object { $_ })
    return ($LASTEXITCODE -eq 0 -and $names.Count -eq 1)
}

# Whether an installation would keep the saved settings that are there now.
# Setup asks for a panel password when it would not.
function Test-CaspianKeptState([string]$Path) {
    $item = Get-CaspianItem $Path
    if (-not $item -or -not $item.PSIsContainer -or (Test-CaspianLink $item)) { return $false }
    return Test-CaspianFile (Join-Path $Path "state.json") (Get-CaspianFileOwners)
}

# Renames the item itself, never what a link points to.
function Move-CaspianAside($Item, [string]$Base) {
    $aside = "$Base.moved-" + [Guid]::NewGuid().ToString("N").Substring(0, 8)
    if ($Item.PSIsContainer) { [IO.Directory]::Move($Item.FullName, $aside) }
    else { [IO.File]::Move($Item.FullName, $aside) }
    return $aside
}

# Makes the folder with its owner and access list in one step.
function New-CaspianDirectory([string]$Path, $Security, [string[]]$Owners) {
    if ($PSVersionTable.PSEdition -eq "Core") {
        [IO.FileSystemAclExtensions]::Create([IO.DirectoryInfo]::new($Path), $Security)
    } else {
        [void][IO.Directory]::CreateDirectory($Path, $Security)
    }
    # Creating succeeds without a word when something is already there.
    if (-not (Test-CaspianDirectory $Path $Owners)) {
        throw "$Path was made by another account during the installation. Restart the computer and try again."
    }
}

# Gives everything below an accepted folder the folder's access list again. What
# is a link, or belongs to another account, is renamed out of the folder.
function Repair-CaspianContents([string]$Directory, [string]$Base, [string[]]$Owners) {
    foreach ($child in @(Get-ChildItem -LiteralPath $Directory -Force)) {
        $good = if ($child.PSIsContainer) { Test-CaspianDirectory $child.FullName $Owners }
                else { Test-CaspianFile $child.FullName $Owners }
        if (-not $good) {
            Move-CaspianAside $child $Base
            continue
        }
        & icacls.exe $child.FullName /reset /q | Out-Null
        if ($LASTEXITCODE -ne 0) { throw "icacls.exe failed for $($child.FullName)" }
        if ($child.PSIsContainer) { Repair-CaspianContents $child.FullName $Base $Owners }
    }
}

# Makes the state folder ready for the panel. Stop both services first. Returns
# one sentence for the user when something was moved aside, and nothing else.
function Initialize-CaspianStateFolder([string]$Path) {
    $service = Get-CaspianServiceOwners
    $files = Get-CaspianFileOwners
    $security = New-Object Security.AccessControl.DirectorySecurity
    $security.SetSecurityDescriptorSddlForm("O:BAD:PAI(A;OICI;FA;;;SY)(A;OICI;FA;;;BA)(A;OICI;FA;;;$($service[2]))")

    $item = Get-CaspianItem $Path
    if (-not $item) {
        New-CaspianDirectory $Path $security $service
        return
    }
    if (Test-CaspianDirectory $Path $service) {
        Set-Acl -LiteralPath $Path -AclObject $security
        $moved = @(Repair-CaspianContents $Path $Path $files)
        if ($moved.Count) { return "Caspian moved files that another account had put in its data folder to $($moved -join ', ')." }
        return
    }
    $wasFolder = $item.PSIsContainer -and -not (Test-CaspianLink $item)
    $aside = Move-CaspianAside $item $Path
    New-CaspianDirectory $Path $security $service
    $old = Join-Path $aside "state.json"
    if ($wasFolder -and (Test-CaspianFile $old $files)) {
        [IO.File]::Copy($old, (Join-Path $Path "state.json"))
        return "Caspian's data folder belonged to another account, so it was moved to $aside; your settings were kept, and you should check them in the panel."
    }
    return "Caspian's data folder belonged to another account, so it was moved to $aside and Caspian starts with new settings."
}

# Deletes a folder and its contents. A link is removed as a link.
function Remove-CaspianTree([string]$Path) {
    $item = Get-CaspianItem $Path
    if (-not $item) { return }
    if ($item.PSIsContainer) {
        if (-not (Test-CaspianLink $item)) {
            foreach ($child in @(Get-ChildItem -LiteralPath $Path -Force)) { Remove-CaspianTree $child.FullName }
        }
        [IO.Directory]::Delete($Path, $false)
    } else {
        Remove-Item -LiteralPath $Path -Force
    }
}
