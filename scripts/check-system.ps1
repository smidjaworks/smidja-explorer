<#
.SYNOPSIS
Shows which features of smidja explorer work on this computer.

.DESCRIPTION
Reads the Windows version, WebView2, the graphics card with its driver and
memory, and the free disk space, and prints a table of the app's features.
It only reads: it changes nothing, sends nothing and needs no administrator.

    powershell -ExecutionPolicy Bypass -File .\check-system.ps1

Exit code: 0 when the app can run here, 1 when it cannot or not yet.
#>
[CmdletBinding()]
param()

$ErrorActionPreference = 'Stop'

# What the app asks for. A test of internal/app/feature/modelmanager holds
# these numbers to the app's own and to the catalogue of models.
$MinDriver = 580
$MinCompute = [version]'7.5'
# The card's memory a model takes, in MB, estimated: the app's own choice, and
# the lightest one there is.
$Memory = @{
    Image    = @{ Usual = 1800; Lightest = 700 }
    Art      = @{ Usual = 4000; Lightest = 4000 }
    Photo    = @{ Usual = 2200; Lightest = 2200 }
    Describe = @{ Usual = 3400; Lightest = 2500 }
    Text     = @{ Usual = 1300; Lightest = 1300 }
    Face     = @{ Usual = 400; Lightest = 400 }
}
# What Windows and other programs keep of the card's memory: a guess.
$MemoryKept = 1000
# The app's own choice of every model, with what they run on.
$ModelsGB = 10

$Colours = @{ 'Works' = 'Green'; 'Limited' = 'Yellow'; 'Not yet' = 'Yellow'; 'Not tested' = 'Yellow'; 'No' = 'Red' }

function Get-Windows {
    $os = Get-CimInstance Win32_OperatingSystem
    # The machine's own processor, also when this PowerShell is a 32-bit one.
    $arch = (Get-ItemProperty 'HKLM:\SYSTEM\CurrentControlSet\Control\Session Manager\Environment').PROCESSOR_ARCHITECTURE
    [pscustomobject]@{
        Name   = $os.Caption -replace '^Microsoft ', ''
        Build  = [int]$os.BuildNumber
        Arch   = $arch
        Server = $os.ProductType -ne 1
    }
}

function Get-WebView {
    $client = 'Microsoft\EdgeUpdate\Clients\{F3017226-FE2A-4295-8BDF-00C3A9A7E4C5}'
    foreach ($key in "HKLM:\SOFTWARE\WOW6432Node\$client", "HKLM:\SOFTWARE\$client", "HKCU:\Software\$client") {
        $found = Get-ItemProperty $key -Name pv -ErrorAction SilentlyContinue
        if ($found -and $found.pv -and $found.pv -ne '0.0.0.0') { return $found.pv }
    }
    ''
}

# Get-SystemFolder is the 64-bit system folder, also from a 32-bit PowerShell.
function Get-SystemFolder {
    if ([Environment]::Is64BitOperatingSystem -and -not [Environment]::Is64BitProcess) { return "$env:windir\Sysnative" }
    "$env:windir\System32"
}

function Read-NvidiaSmi([string]$Fields) {
    $exe = Join-Path (Get-SystemFolder) 'nvidia-smi.exe'
    if (-not (Test-Path $exe)) { return $null }
    try { $lines = @(& $exe "--query-gpu=$Fields" '--format=csv,noheader,nounits') } catch { return $null }
    if ($LASTEXITCODE -ne 0 -or $lines.Count -eq 0) { return $null }
    # The first card, as the app takes it.
    , @($lines[0] -split ',' | ForEach-Object { $_.Trim() })
}

function Get-Card {
    $names = @(Get-CimInstance Win32_VideoController | ForEach-Object { $_.Name } | Where-Object { $_ })
    $card = [pscustomobject]@{
        Name = $names -join ', '; Nvidia = [bool]($names -match 'NVIDIA'); Driver = ''; MemoryMB = 0; Compute = $null
    }
    $read = Read-NvidiaSmi 'name,driver_version,memory.total,compute_cap'
    # An old driver does not know compute_cap.
    if (-not $read) { $read = Read-NvidiaSmi 'name,driver_version,memory.total' }
    if (-not $read) { return $card }
    $card.Nvidia = $true
    $card.Name = $read[0]
    $card.Driver = $read[1]
    if ($read[2] -match '^\d+$') { $card.MemoryMB = [int]$read[2] }
    if ($read.Count -gt 3 -and $read[3] -match '^\d+\.\d+$') { $card.Compute = [version]$read[3] }
    $card
}

function Get-Machine {
    $system = Get-SystemFolder
    $drive = [IO.DriveInfo]::new([IO.Path]::GetPathRoot($env:LOCALAPPDATA))
    [pscustomobject]@{
        Windows   = Get-Windows
        WebView   = Get-WebView
        Card      = Get-Card
        VCMissing = @('MSVCP140.dll', 'MSVCP140_1.dll', 'VCRUNTIME140.dll', 'VCRUNTIME140_1.dll' |
                Where-Object { -not (Test-Path (Join-Path $system $_)) })
        Drive     = $drive.Name
        FreeGB    = [math]::Round($drive.AvailableFreeSpace / 1e9, 1)
    }
}

function New-Answer([string]$Status, [string]$Why = '') {
    [pscustomobject]@{ Status = $Status; Why = $Why }
}

# Test-Base says whether the app itself runs: what every feature needs.
function Test-Base($m) {
    $w = $m.Windows
    if ($w.Arch -ne 'AMD64') { return New-Answer 'No' "The app needs a 64-bit Intel or AMD processor; this one is $($w.Arch)." }
    if ($w.Build -lt 10240) { return New-Answer 'No' 'The app is made for Windows 11.' }
    if (-not $m.WebView) { return New-Answer 'Not yet' 'Install Microsoft Edge WebView2 first; it is free, from Microsoft.' }
    if ($w.Server -or $w.Build -lt 22000) { return New-Answer 'Not tested' 'Made for Windows 11; nobody has tried it on this Windows.' }
    New-Answer 'Works'
}

# Test-Card says whether the models can run on the graphics card at all.
function Test-Card($m) {
    $c = $m.Card
    $needs = 'an NVIDIA card of the GTX 16 or RTX 20 series or newer'
    if (-not $c.Nvidia) { return New-Answer 'No' "Needs $needs." }
    if ($c.Compute -and $c.Compute -lt $MinCompute) { return New-Answer 'No' "This card is too old; needs $needs." }
    if (-not $c.Driver) { return New-Answer 'Not yet' "Install NVIDIA's driver, $MinDriver or newer. Needs $needs." }
    if ([int]($c.Driver -split '\.')[0] -lt $MinDriver) {
        $why = "Update NVIDIA's driver to $MinDriver or newer; this one is $($c.Driver)."
        if (-not $c.Compute) { $why += " Needs $needs." }
        return New-Answer 'Not yet' $why
    }
    if (-not $c.Compute) { return New-Answer 'Not tested' "The card did not say how new it is; needs $needs." }
    if ($m.VCMissing) { return New-Answer 'Not yet' "Install Microsoft's Visual C++ Redistributable (x64) first." }
    New-Answer 'Works'
}

# Test-Models says whether the models a feature needs fit the card. They need
# not be there at once, so the largest one decides.
function Test-Models($m, $card, [string[]]$Models) {
    if ($card.Status -ne 'Works' -or $m.Card.MemoryMB -eq 0) { return $card }
    $free = $m.Card.MemoryMB - $MemoryKept
    $usual = ($Models | ForEach-Object { $Memory[$_].Usual } | Measure-Object -Maximum).Maximum
    $lightest = ($Models | ForEach-Object { $Memory[$_].Lightest } | Measure-Object -Maximum).Maximum
    if ($free -ge $usual) { return New-Answer 'Works' }
    if ($free -ge $lightest) { return New-Answer 'Limited' 'Choose the lighter model; the usual one needs more memory than this card has.' }
    # A number in a string keeps its decimal point in every language of Windows.
    New-Answer 'Limited' "May not fit: the model takes about $($lightest / 1000) GB of the card's memory."
}

function Test-Tagging($m, $card) {
    $photo = Test-Models $m $card 'Photo'
    $art = Test-Models $m $card 'Art'
    if ($photo.Status -eq 'Works' -and $art.Status -ne 'Works') {
        return New-Answer 'Limited' 'Photos work; the tagger for illustrations may not fit this card''s memory.'
    }
    $art
}

# Add-Server is the answer of a feature a model server of the owner's own can
# do in place of the card.
function Add-Server($answer) {
    if ($answer.Status -eq 'Works') { return $answer }
    if ($answer.Status -eq 'No') { return New-Answer 'Limited' 'Only with a model server of your own on this computer (OpenAI API).' }
    New-Answer $answer.Status "$($answer.Why) Or use a model server of your own."
}

function New-Row([string]$Group, [string]$Feature, $Answer) {
    [pscustomobject]@{ Group = $Group; Feature = $Feature; Status = $Answer.Status; Why = $Answer.Why }
}

function Get-Rows($m) {
    $base = Test-Base $m
    $card = Test-Card $m
    $image = Test-Models $m $card 'Image'
    $face = Test-Models $m $card 'Face'
    $video = if ($base.Status -eq 'Works') { New-Answer 'Works' 'With ffmpeg: yours, or the app downloads it when you ask.' } else { $base }

    $plain = 'Without a graphics card'
    $models = 'With models on the graphics card'
    $rows = @(
        New-Row $plain 'Browsing, tabs and the viewer' $base
        New-Row $plain 'Copy, move, rename and undo' $base
        New-Row $plain 'Videos: thumbnails and previews' $video
        New-Row $plain 'Tags by hand, collections' $base
        New-Row $plain 'Search by word, tag, colour, size' $base
        New-Row $plain 'Alike by layout' $base
        New-Row $plain 'Duplicates and sequences' $base
        New-Row $plain 'Import, export, metadata files' $base
        New-Row $plain 'Extensions, command line, MCP' $base
        New-Row $models 'Suggested tags' (Test-Tagging $m $card)
        New-Row $models 'Tags learned from your answers' $image
        New-Row $models 'Tags put on by themselves' $image
        New-Row $models 'Find similar, look-alike groups' $image
        New-Row $models 'Search by a whole sentence' $image
        New-Row $models 'Faces: finding and naming people' $face
        New-Row $models 'Descriptions of pictures' (Add-Server (Test-Models $m $card 'Describe'))
        New-Row $models 'Groups of alike descriptions' (Add-Server (Test-Models $m $card 'Describe', 'Text'))
    )
    foreach ($row in $rows) {
        # Where the app does not run, nothing in it does.
        if ($base.Status -in 'No', 'Not yet') { $row.Status = $base.Status; $row.Why = '' }
        elseif ($base.Status -eq 'Not tested') {
            if ($row.Group -eq $plain) { $row.Why = '' }
            if ($row.Status -eq 'Works') { $row.Status = 'Not tested' }
        }
    }
    $rows
}

function Split-Text([string]$Text, [int]$Width) {
    $line = ''
    foreach ($word in $Text -split ' ') {
        if ($line -and ($line.Length + 1 + $word.Length) -gt $Width) { $line; $line = $word }
        elseif ($line) { $line += " $word" }
        else { $line = $word }
    }
    $line
}

function Get-Width {
    try { $width = [Console]::WindowWidth } catch { $width = 100 }
    [math]::Min(120, [math]::Max(80, $width)) - 1
}

function Write-Row([string]$Name, [string]$Status, [string]$Why, [int]$Width) {
    $lines = @(Split-Text $Why ($Width - 49))
    Write-Host ('  {0,-34}' -f $Name) -NoNewline
    Write-Host ('{0,-12}' -f $Status) -NoNewline -ForegroundColor $Colours[$Status]
    Write-Host $lines[0]
    $lines | Select-Object -Skip 1 | ForEach-Object { Write-Host ((' ' * 48) + $_) }
}

function Write-Machine($m, [int]$Width) {
    $w = $m.Windows
    $c = $m.Card
    $base = Test-Base $m
    $card = Test-Card $m
    $about = if ($c.Driver) { "$($c.Name), $([math]::Round($c.MemoryMB / 1024)) GB, driver $($c.Driver)" } elseif ($c.Name) { $c.Name } else { 'none found' }
    Write-Host "`nThis computer"
    Write-Host "  Windows         $($w.Name), build $($w.Build), $($w.Arch)"
    Write-Host "  WebView2        $(if ($m.WebView) { $m.WebView } else { 'not found' })"
    Write-Host "  Graphics card   $about"
    Write-Host "  Free on $($m.Drive)     $($m.FreeGB) GB"
    foreach ($why in @($base.Why, $card.Why) | Where-Object { $_ }) {
        Split-Text $why ($Width - 4) | ForEach-Object { Write-Host "  $_" -ForegroundColor Yellow }
    }
}

function Write-Verdict($m, $rows) {
    $base = Test-Base $m
    $models = @($rows | Where-Object { $_.Group -like 'With models*' })
    $good = @($models | Where-Object { $_.Status -in 'Works', 'Not tested' })
    Write-Host ''
    switch ($base.Status) {
        'No' { Write-Host "The app does not run on this computer. $($base.Why)" -ForegroundColor Red; return }
        'Not yet' { Write-Host "Not yet. $($base.Why)" -ForegroundColor Yellow; return }
        'Not tested' { Write-Host 'The app may run here, but nobody has tried it on this Windows.' -ForegroundColor Yellow }
        default {
            if ($good.Count -eq $models.Count) { Write-Host 'Ready: every feature should work on this computer.' -ForegroundColor Green }
            else { Write-Host 'The app runs here. Some features that use models do not, or only in part; see the table.' -ForegroundColor Yellow }
        }
    }
    if ((Test-Card $m).Status -eq 'Works' -and $m.FreeGB -lt $ModelsGB) {
        Write-Host "All the usual models take about $ModelsGB GB; $($m.Drive) has $($m.FreeGB) GB free. They can be kept on another drive." -ForegroundColor Yellow
    }
}

function Write-Report($m) {
    $width = Get-Width
    $rows = Get-Rows $m
    Write-Host 'smidja explorer: what works on this computer'
    Write-Machine $m $width
    foreach ($group in $rows | Group-Object Group) {
        Write-Host "`n$($group.Name)"
        Write-Host ('  ' + ('-' * ($width - 2))) -ForegroundColor DarkGray
        $last = ''
        foreach ($row in $group.Group) {
            # The same reason under one another is said once.
            $why = if ($row.Why -and $row.Why -eq $last) { 'the same' } else { $row.Why }
            Write-Row $row.Feature $row.Status $why $width
            $last = $row.Why
        }
    }
    Write-Verdict $m $rows
    Write-Host "Memory needs are estimates. Nothing was changed or sent.`n" -ForegroundColor DarkGray
}

# Wait-Reader keeps a window open that Explorer's Run with PowerShell opened.
function Wait-Reader {
    try {
        $parent = (Get-CimInstance Win32_Process -Filter "ProcessId=$PID").ParentProcessId
        if ((Get-Process -Id $parent).ProcessName -eq 'explorer') { [void](Read-Host 'Press Enter to close') }
    } catch { Write-Verbose "$_" }
}

# Dot-sourced, it only brings its functions, for a check with made-up machines.
if ($MyInvocation.InvocationName -ne '.') {
    $machine = Get-Machine
    Write-Report $machine
    Wait-Reader
    if ((Test-Base $machine).Status -in 'No', 'Not yet') { exit 1 }
    exit 0
}
