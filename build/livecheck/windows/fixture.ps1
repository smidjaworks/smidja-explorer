# The serve and start steps on the run's fixture.
#
# The serve step: the folder of the run's fixture (C:\fixture, mapped read
# only) answered over HTTP at the plan's address, by server.ps1 in a process
# of its own. The server is started at the first serve step; a later one only
# changes the folder it answers from, so the address never has to be bound
# twice.

$Fixture = 'C:\fixture'
$ServeCurrent = Join-Path $env:TEMP 'livecheck-serve.txt'
$script:Server = $null
$script:Started = @()

function Invoke-Serve([string] $dir, [string] $address) {
    $root = Join-Path $Fixture $dir
    if (-not (Test-Path $root -PathType Container)) { throw "the fixture has no folder $dir" }
    [System.IO.File]::WriteAllText($ServeCurrent, $root)
    if ($null -eq $script:Server -or $script:Server.HasExited) {
        $script:Server = Start-Server $address
    }
}

function Start-Server([string] $address) {
    $argLine = "-NoProfile -ExecutionPolicy Bypass -File `"$(Join-Path $PSScriptRoot 'server.ps1')`" " +
        "-Address $address -Current `"$ServeCurrent`""
    $p = Start-Process -FilePath 'powershell.exe' -ArgumentList $argLine -WindowStyle Hidden -PassThru
    $hostPart, $port = $address.Split(':')
    $until = (Get-Date).AddSeconds(20)
    while ((Get-Date) -lt $until) {
        if ($p.HasExited) { throw "the fixture's server stopped at once (exit $($p.ExitCode))" }
        $c = New-Object System.Net.Sockets.TcpClient
        try { $c.Connect($hostPart, [int]$port); return $p } catch { Start-Sleep -Milliseconds 250 } finally { $c.Dispose() }
    }
    throw "the fixture's server did not answer at $address"
}

function Stop-Server {
    if ($null -ne $script:Server -and -not $script:Server.HasExited) {
        Stop-Process -Id $script:Server.Id -Force -ErrorAction SilentlyContinue
    }
}

# The start step: the program <file>.exe of the fixture, with its
# arguments, hidden, until the check ends (Stop-Started). One that ends at
# once fails the step.
function Invoke-Start([string] $file, $arguments) {
    $program = Join-Path $Fixture ($file + '.exe')
    if (-not (Test-Path $program -PathType Leaf)) { throw "the fixture has no program $file" }
    $argLine = (@($arguments) | Where-Object { $null -ne $_ } | ForEach-Object { '"' + $_ + '"' }) -join ' '
    $log = Join-Path $Results ("start-$file.log")
    $start = @{ FilePath = $program; WindowStyle = 'Hidden'; PassThru = $true; RedirectStandardError = $log }
    if ($argLine -ne '') { $start.ArgumentList = $argLine }
    $p = Start-Process @start
    Start-Sleep -Seconds 1
    if ($p.HasExited) { throw "$file stopped at once (exit $($p.ExitCode)); its log is start-$file.log" }
    $script:Started += $p
    Write-DriverNote "started $file, process $($p.Id)"
}

function Stop-Started {
    foreach ($p in $script:Started) {
        if (-not $p.HasExited) { Stop-Process -Id $p.Id -Force -ErrorAction SilentlyContinue }
    }
}
