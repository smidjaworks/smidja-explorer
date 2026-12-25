# The installer checks' own script (build/livecheck/checks/installer.json
# and installer-silent.json, ADR 0058, 0073), run by their run steps inside
# the sandbox only: it runs the fixture's installers and holds what they leave
# on the disk and in the registry to board 121's table. It throws on the first
# thing that is not so. It runs in the driver, so the driver's functions
# (uia.ps1) are here too.

param([string] $What, [string] $Version, [string] $Code)

$Product = 'smidja explorer'
$OldProduct = 'Reference library'
$Uninstalls = 'HKCU:\Software\Microsoft\Windows\CurrentVersion\Uninstall'
$RunKey = 'HKCU:\Software\Microsoft\Windows\CurrentVersion\Run'
$Programs = Join-Path $env:LOCALAPPDATA 'Programs'
$StartMenu = [Environment]::GetFolderPath('Programs')
$Desktop = [Environment]::GetFolderPath('Desktop')

function Assert-That([bool] $ok, [string] $what) {
    if (-not $ok) { throw "not so: $what" }
}

function Get-Entry([string] $name) {
    return Get-ItemProperty -Path (Join-Path $Uninstalls $name) -ErrorAction SilentlyContinue
}

function Get-RunValue([string] $name) {
    $run = Get-ItemProperty -Path $RunKey -ErrorAction SilentlyContinue
    if ($null -eq $run) { return $null }
    return $run.$name
}

function Get-PathCount([string] $folder) {
    $value = [Environment]::GetEnvironmentVariable('Path', 'User')
    return @("$value".Split(';') | Where-Object { $_.TrimEnd('\') -eq $folder }).Count
}

function Get-Installer([string] $v) {
    $file = Join-Path $Fixture "smidja-explorer-$v-amd64-installer.exe"
    Assert-That (Test-Path $file) "the fixture has the installer of $v"
    return $file
}

# Runs a program to its own end and gives its exit code. Not -Wait, which
# waits for the app the installer starts as well.
function Invoke-ToEnd([string] $file, [string] $arguments) {
    $p = Start-Process -FilePath $file -ArgumentList $arguments -PassThru
    [void]$p.Handle # without it the exit code is lost
    if (-not $p.WaitForExit(180000)) { throw "$file $arguments did not end in three minutes" }
    return $p.ExitCode
}

function Invoke-Silent([string] $v, [int] $want, [string] $arguments = '/S') {
    $got = Invoke-ToEnd (Get-Installer $v) $arguments
    Assert-That ($got -eq $want) "the installer of $v with $arguments ends with $want (it ended with $got)"
}

# The installed version, its files whole, its entry and its shortcut.
function Assert-Installed([string] $v) {
    $e = Get-Entry $Product
    Assert-That ($null -ne $e) 'the uninstall entry is there'
    Assert-That ($e.DisplayVersion -eq $v) "the entry says $v (it says $($e.DisplayVersion))"
    $dir = $e.InstallLocation
    Assert-That (Test-Path (Join-Path $dir 'uninstall.exe')) "the uninstaller is in $dir"
    Assert-That ($e.EstimatedSize -gt 10000) "the entry's size is the program's ($($e.EstimatedSize) KB)"
    foreach ($f in Get-ChildItem 'C:\app' -Recurse -File) {
        $rel = $f.FullName.Substring('C:\app\'.Length)
        $there = Join-Path $dir $rel
        Assert-That (Test-Path $there) "$rel is installed"
        if ($rel -ne 'smidja-explorer.exe') { # built apart for the fixture, with its version and key
            Assert-That ((Get-FileHash $there).Hash -eq (Get-FileHash $f.FullName).Hash) "$rel is whole"
        }
    }
    Assert-That (Test-Path (Join-Path $StartMenu "$Product.lnk")) 'the Start menu has the shortcut'
    return $dir
}

function Assert-Default([string] $v) {
    $dir = Assert-Installed $v
    Assert-That ($dir -eq (Join-Path $Programs $Product)) "it is in the default folder ($dir)"
    Assert-That (-not (Test-Path (Join-Path $Desktop "$Product.lnk"))) 'no desktop shortcut unless ticked'
    Assert-That ($null -eq (Get-RunValue 'smidja-explorer')) 'no start with Windows unless ticked'
    Assert-That ((Get-PathCount $dir) -eq 1) "the PATH has the folder once (it has it $(Get-PathCount $dir) times)"
}

# Nothing of the program is left, and the pictures are there.
function Assert-Gone {
    $dir = Join-Path $Programs $Product
    $until = (Get-Date).AddSeconds(60) # the uninstaller goes on from its own copy in the temporary folder
    while (((Test-Path $dir) -or $null -ne (Get-Entry $Product)) -and (Get-Date) -lt $until) { Start-Sleep -Milliseconds 500 }
    $left = if (Test-Path $dir) { (Get-ChildItem $dir -Recurse -File | ForEach-Object { $_.FullName }) -join ', ' } else { '' }
    Assert-That (-not (Test-Path $dir)) "the program folder is gone (left: $left)"
    Assert-That ($null -eq (Get-Entry $Product)) 'the uninstall entry is gone'
    Assert-That (-not (Test-Path (Join-Path $StartMenu "$Product.lnk"))) 'the Start menu shortcut is gone'
    Assert-That ((Get-PathCount $dir) -eq 0) 'the PATH no longer has the folder'
    Assert-That (@(Get-ChildItem $Library -Recurse -File).Count -gt 0) 'the pictures are there'
}

function Assert-AppStarts([string] $when) {
    $until = (Get-Date).AddSeconds(20)
    while (-not (Get-Process 'smidja-explorer' -ErrorAction SilentlyContinue) -and (Get-Date) -lt $until) { Start-Sleep -Milliseconds 300 }
    Assert-That ($null -ne (Get-Process 'smidja-explorer' -ErrorAction SilentlyContinue)) "the app starts again after $when"
}

# Another program holds the worker while the app's own update runs: the
# update says so and leaves every file of the installed version in place.
function Test-Locked([string] $v) {
    $dir = Assert-Installed $v
    $files = @(Get-ChildItem $dir -Recurse -File | ForEach-Object { $_.FullName })
    Get-Process 'smidja-explorer', 'smidja-worker' -ErrorAction SilentlyContinue | Stop-Process -Force
    Start-Sleep -Seconds 2
    $mark = [datetime]'2001-02-03' # a file written over loses it
    foreach ($f in $files) { (Get-Item $f).LastWriteTime = $mark }
    $held = [System.IO.File]::Open((Join-Path $dir 'smidja-worker.exe'), 'Open', 'Read', 'Read')
    try { Invoke-Silent $v 4 '/S /UPDATE' } finally { $held.Close() }
    foreach ($f in $files) { Assert-That ((Get-Item $f).LastWriteTime -eq $mark) "$f was left as it was" }
    Assert-AppStarts 'an update that did not go in'
}

# Another program holds smidja.exe, as an assistant that runs smidja mcp
# does, while the uninstaller runs: it stops with 4 and removes nothing.
function Test-UninstallHeld([string] $v) {
    $dir = Assert-Installed $v
    Get-Process 'smidja-explorer', 'smidja-worker' -ErrorAction SilentlyContinue | Stop-Process -Force
    Start-Sleep -Seconds 2
    $held = [System.IO.File]::Open((Join-Path $dir 'smidja.exe'), 'Open', 'Read', 'Read')
    # _?= runs it in its place, not from a copy, so its exit code can be read
    try { $got = Invoke-ToEnd (Join-Path $dir 'uninstall.exe') "/S _?=$dir" } finally { $held.Close() }
    Assert-That ($got -eq 4) "the uninstaller ends with 4 while a file is held (it ended with $got)"
    [void](Assert-Installed $v)
}

# A version from before the app's name (ADR 0064), as its installer left it.
function Set-OldVersion {
    $dir = Join-Path $Programs $OldProduct
    [void](New-Item -ItemType Directory -Force (Join-Path $dir 'models'))
    foreach ($f in 'reflib.exe', 'rl.exe', 'rlworker.exe', 'uninstall.exe', 'models\own.bin') { Set-Content (Join-Path $dir $f) $f }
    $key = Join-Path $Uninstalls $OldProduct
    [void](New-Item -Force $key)
    Set-ItemProperty $key DisplayVersion '0.0.9'
    Set-ItemProperty $key InstallLocation $dir
    if (-not (Test-Path $RunKey)) { [void](New-Item -Force $RunKey) }
    Set-ItemProperty $RunKey 'reference-library' "`"$dir\reflib.exe`" --tray"
    $shell = New-Object -ComObject WScript.Shell
    foreach ($at in $StartMenu, $Desktop) {
        $l = $shell.CreateShortcut((Join-Path $at "$OldProduct.lnk"))
        $l.TargetPath = Join-Path $dir 'reflib.exe'
        $l.Save()
    }
}

function Test-OldName([string] $v) {
    Set-OldVersion
    Invoke-Silent $v 0
    $dir = Assert-Installed $v
    Assert-That ($dir -eq (Join-Path $Programs $OldProduct)) "it stays in its folder ($dir)"
    $old = 'reflib.exe', 'rl.exe', 'rlworker.exe'
    $until = (Get-Date).AddSeconds(10) # a scanner that has a new program open holds up its deletion
    do {
        Start-Sleep -Milliseconds 250
        $left = @($old | Where-Object { Test-Path (Join-Path $dir $_) })
    } while ($left.Count -gt 0 -and (Get-Date) -lt $until)
    Assert-That ($left.Count -eq 0) "the old programs are gone (left: $($left -join ', '); there: $((Get-ChildItem $dir).Name -join ', '))"
    Assert-That (Test-Path (Join-Path $dir 'models\own.bin')) 'its models are there'
    Assert-That ($null -eq (Get-Entry $OldProduct)) 'the old uninstall entry is gone'
    Assert-That ($null -eq (Get-RunValue 'reference-library')) 'the old start with Windows is gone'
    Assert-That ((Get-RunValue 'smidja-explorer') -eq "`"$dir\smidja-explorer.exe`" --tray") 'it starts with Windows under the new name'
    foreach ($at in $StartMenu, $Desktop) {
        Assert-That (-not (Test-Path (Join-Path $at "$OldProduct.lnk"))) "the old shortcut in $at is gone"
        Assert-That (Test-Path (Join-Path $at "$Product.lnk")) "the new shortcut is in $at"
    }
}

# Ticks the uninstaller's box for the library: its name ends with a size.
function Set-LibraryBox {
    $all = [System.Windows.Automation.Condition]::TrueCondition
    foreach ($w in Get-AppWindows) {
        foreach ($box in $w.FindAll([System.Windows.Automation.TreeScope]::Descendants, $all)) {
            if ($box.Current.Name -like 'Also remove the library*') { Invoke-Control $box; return }
        }
    }
    throw 'the uninstaller shows no box for the library'
}

switch ($What) {
    'open' { [void](Start-Process (Get-Installer $Version) -PassThru) }
    'silent' { Invoke-Silent $Version ([int]$Code) }
    'update' { Invoke-Silent $Version 0 '/S /UPDATE'; Assert-AppStarts 'an update' }
    'installed' { Assert-Default $Version }
    'locked' { Test-Locked $Version }
    'uninstall-held' { Test-UninstallHeld $Version }
    'old-name' { Test-OldName $Version }
    'uninstall' { [void](Start-Process (Join-Path (Get-Entry $Product).InstallLocation 'uninstall.exe') -PassThru) }
    'uninstall-silent' { [void](Invoke-ToEnd (Join-Path (Get-Entry $Product).InstallLocation 'uninstall.exe') '/S') }
    'tick-library' { Set-LibraryBox }
    'gone-library-kept' {
        Assert-Gone
        Assert-That (Test-Path (Join-Path $DataDir 'library.db')) 'the library was kept'
    }
    'gone-library-too' {
        Assert-Gone
        # Test-Path first: -Recurse on a folder that is gone searches its whole drive for the name
        $left = if (Test-Path $DataDir) { @(Get-ChildItem $DataDir -Recurse -File | ForEach-Object { $_.FullName }) } else { @() }
        Assert-That (@($left).Count -eq 0) "the data folder is empty (left: $($left -join ', '))"
    }
    default { throw "installer.ps1 does not know '$What'" }
}
