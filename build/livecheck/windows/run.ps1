# The live checks' driver inside Windows Sandbox (ADR 0073): started at logon
# by the .wsb file that cmd/livecheck writes (internal/livecheck/winsandbox).
# It reads C:\results\plan.json, records the screen if asked, starts the app
# on C:\library with its own data folder and the check's env, takes the
# steps (a serve step answers a folder of C:\fixture over HTTP, a start step
# starts a program of it, fixture.ps1), copies the app's
# logs and writes C:\results\done.json last. Then it shuts the sandbox down,
# unless the plan keeps it.
#
# The folders are the ones winsandbox maps; the steps are those of
# internal/livecheck, and every driver takes each the same way.

$ErrorActionPreference = 'Stop'
$Results = 'C:\results'
$AppExe = 'C:\app\smidja-explorer.exe'
$Library = 'C:\library'
$DataDir = 'C:\data'

. (Join-Path $PSScriptRoot 'results.ps1')
. (Join-Path $PSScriptRoot 'screen.ps1')
. (Join-Path $PSScriptRoot 'uia.ps1')
. (Join-Path $PSScriptRoot 'steps.ps1')
. (Join-Path $PSScriptRoot 'record.ps1')
. (Join-Path $PSScriptRoot 'fixture.ps1')

# The app and its installer look for WebView2 in the registry. A sandbox
# whose Windows has none that works gets the host's own runtime, mapped at C:\webview,
# registered as an install for this user is.
function Register-WebView {
    $client = '{F3017226-FE2A-4295-8BDF-00C3A9A7E4C5}'
    $machine = 'HKLM:\SOFTWARE\WOW6432Node\Microsoft\EdgeUpdate'
    $pv = (Get-ItemProperty "$machine\Clients\$client" -ErrorAction SilentlyContinue).pv
    $has = (Get-ItemProperty "$machine\ClientState\$client" -ErrorAction SilentlyContinue).EBWebView # what the app's loader reads
    Write-DriverNote "this Windows' WebView2: version '$pv', folder '$has'"
    if ($has -and (Test-Path (Join-Path $has 'EBWebView\x64\EmbeddedBrowserWebView.dll'))) { return }
    $runtime = Get-ChildItem 'C:\webview' -Directory -ErrorAction SilentlyContinue |
        Where-Object { $_.Name -match '^\d+(\.\d+){3}$' } | Sort-Object { [version]$_.Name } | Select-Object -Last 1
    if ($null -eq $runtime) { Write-DriverNote 'no WebView2 here, and none lent'; return }
    foreach ($at in 'Clients', 'ClientState') {
        $key = "HKCU:\Software\Microsoft\EdgeUpdate\$at\$client"
        [void](New-Item -Force $key)
        Set-ItemProperty $key pv $runtime.Name
        Set-ItemProperty $key location (Split-Path $runtime.FullName)
        Set-ItemProperty $key EBWebView $runtime.FullName
    }
    Write-DriverNote "WebView2 $($runtime.Name) lent by the host"
}

function Start-App($plan) {
    if ($null -ne $plan.env) {
        foreach ($v in $plan.env.PSObject.Properties) { Set-Item -Path "env:$($v.Name)" -Value $v.Value }
    }
    $env:REFLIB_DATA = $DataDir
    $env:REFLIB_PLACES = "Library=$Library"
    if (-not (Test-Path $AppExe)) { throw "the app is not at $AppExe" }
    return Start-Process -FilePath $AppExe -PassThru
}

function Copy-AppLogs {
    $logs = Join-Path $DataDir 'logs'
    if (Test-Path $logs) {
        Copy-Item -Path $logs -Destination (Join-Path $Results 'logs') -Recurse -Force -ErrorAction SilentlyContinue
    }
}

function Stop-App([System.Diagnostics.Process] $app) {
    if ($null -eq $app) { return }
    Get-Process -Name 'smidja-explorer', 'smidja-worker' -ErrorAction SilentlyContinue | Stop-Process -Force -ErrorAction SilentlyContinue
}

function Invoke-Plan($plan) {
    $app = $null
    $recording = $null
    $done = @{ ok = $false }
    try {
        if ($plan.record) { $recording = Start-Recording (Join-Path $Results 'check.mkv') }
        Register-WebView
        $app = Start-App $plan
        $script:AppProcess = $app
        Write-DriverNote "the app started, process $($app.Id)"
        $done.ok = Invoke-Steps $plan.steps
    } catch {
        $done.error = "$_"
        try { Save-Screen (Join-Path $Results 'driver-error.png') -Desktop } catch { Write-DriverNote "driver-error.png: $_" }
    } finally {
        if ($null -ne $recording) {
            Stop-Recording $recording
            $done.video = 'check.mkv'
        }
        Stop-App $app
        Stop-Server
        Stop-Started
        Copy-AppLogs
    }
    return $done
}

Set-DpiAware
$plan = $null
try {
    $plan = Get-Content -Raw -Encoding UTF8 (Join-Path $Results 'plan.json') | ConvertFrom-Json
    $script:Plan = $plan
    $done = Invoke-Plan $plan
} catch {
    $done = @{ ok = $false; error = "the driver failed: $_" }
}
Write-Done $done
if ($null -eq $plan -or -not $plan.keep) {
    shutdown.exe /s /t 5 | Out-Null
}
