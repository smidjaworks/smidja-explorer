# The video of a check: ffmpeg from C:\recorder (the host's, mapped read
# only) records the sandbox's desktop with gdigrab. Matroska, so a recording
# cut short still plays; stopped with q on its input, so it ends cleanly.

$Ffmpeg = 'C:\recorder\ffmpeg.exe'

function Start-Recording([string] $path) {
    if (-not (Test-Path $Ffmpeg)) { throw "no recorder at $Ffmpeg" }
    $info = New-Object System.Diagnostics.ProcessStartInfo
    $info.FileName = $Ffmpeg
    $info.Arguments = "-hide_banner -loglevel error -nostats -f gdigrab -framerate 20 -draw_mouse 1 -i desktop " +
        "-c:v libx264 -preset ultrafast -crf 28 -pix_fmt yuv420p -y `"$path`""
    $info.UseShellExecute = $false
    $info.CreateNoWindow = $true
    $info.RedirectStandardInput = $true
    $p = [System.Diagnostics.Process]::Start($info)
    Start-Sleep -Milliseconds 800 # the first frames, before the app's window
    if ($p.HasExited) { throw "the recorder stopped at once (exit $($p.ExitCode))" }
    return $p
}

function Stop-Recording([System.Diagnostics.Process] $p) {
    if ($p.HasExited) { return }
    Start-Sleep -Milliseconds 800 # the last frames
    $p.StandardInput.Write('q')
    $p.StandardInput.Flush()
    if (-not $p.WaitForExit(20000)) { $p.Kill() }
}
