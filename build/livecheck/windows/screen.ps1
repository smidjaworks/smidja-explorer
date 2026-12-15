# The screen: pictures of the app's windows (its window, the web view's and
# any system dialog it opens, cut to the rectangle holding them all), of the
# whole desktop when none is found or for a failure, and the keys and the
# mouse, which in the sandbox reach only the sandbox's own desktop.

Add-Type -AssemblyName System.Drawing
Add-Type -AssemblyName System.Windows.Forms
Add-Type @'
using System;
using System.Runtime.InteropServices;
public static class LiveCheckNative {
    [DllImport("user32.dll")] public static extern bool SetProcessDpiAwarenessContext(IntPtr value);
    [DllImport("user32.dll")] public static extern bool SetForegroundWindow(IntPtr hWnd);
    [DllImport("user32.dll")] public static extern IntPtr GetForegroundWindow();
    [DllImport("user32.dll")] public static extern bool SetCursorPos(int x, int y);
    [DllImport("user32.dll")] public static extern IntPtr GetWindow(IntPtr hWnd, uint cmd);
    [DllImport("user32.dll")] public static extern uint GetWindowThreadProcessId(IntPtr hWnd, out uint pid);
    [DllImport("user32.dll")] public static extern void mouse_event(uint flags, uint dx, uint dy, uint data, UIntPtr extra);
}
'@

function Set-DpiAware {
    # Per monitor v2, so the pictures and the clicks are in real pixels.
    [void][LiveCheckNative]::SetProcessDpiAwarenessContext([IntPtr](-4))
}

# The desktop is drawn only while the sandbox's window is open on the host:
# minimised, or with the host's screen locked, there is no screen to copy and
# GDI says "the handle is invalid". So a picture is tried a few times.
# -Desktop takes the whole desktop, as a failure's picture does.
function Save-Screen([string] $path, [switch] $Desktop) {
    $last = $null
    foreach ($try in 1..5) {
        try {
            $bounds = if ($Desktop) { $null } else { Get-AppBounds }
            if ($null -eq $bounds) { $bounds = [System.Windows.Forms.SystemInformation]::VirtualScreen }
            Save-ScreenOnce $path $bounds
            return
        } catch { $last = $_ }
        Start-Sleep -Milliseconds 1000
    }
    throw "no picture of the screen (is the sandbox's window minimised, or the host's screen locked?): $last"
}

# The rectangle holding the app's visible windows, cut to the desktop; $null
# when none is found (no app yet, or UI Automation sees none of them).
function Get-AppBounds {
    if ($null -eq $script:AppProcess) { return $null }
    $screen = [System.Windows.Forms.SystemInformation]::VirtualScreen
    $all = $null
    try { $windows = Get-AppWindows } catch { return $null }
    foreach ($w in $windows) {
        $r = $w.Current.BoundingRectangle
        if ($r.IsEmpty -or $w.Current.IsOffscreen) { continue }
        $rect = [System.Drawing.Rectangle]::Intersect($screen,
            (New-Object System.Drawing.Rectangle([int]$r.X, [int]$r.Y, [int]$r.Width, [int]$r.Height)))
        if ($rect.Width -le 0 -or $rect.Height -le 0) { continue }
        $all = if ($null -eq $all) { $rect } else { [System.Drawing.Rectangle]::Union($all, $rect) }
    }
    return $all
}

function Save-ScreenOnce([string] $path, [System.Drawing.Rectangle] $bounds) {
    $bmp = New-Object System.Drawing.Bitmap($bounds.Width, $bounds.Height)
    $g = [System.Drawing.Graphics]::FromImage($bmp)
    try {
        $g.CopyFromScreen($bounds.Left, $bounds.Top, 0, 0, $bmp.Size)
        $bmp.Save($path, [System.Drawing.Imaging.ImageFormat]::Png)
    } finally {
        $g.Dispose()
        $bmp.Dispose()
    }
}

function Get-WindowProcessId([IntPtr] $h) {
    $id = [uint32]0
    [void][LiveCheckNative]::GetWindowThreadProcessId($h, [ref]$id)
    return [int]$id
}

# The app's window in front, for keys: the web view's own window when it is
# a top-level window of its own (as in the sandbox), else the app's.
function Set-AppForeground {
    $p = $script:AppProcess
    if ($null -eq $p) { return }
    $view = Get-AppWindows | Where-Object { $_.Current.ClassName -eq 'Chrome_WidgetWin_1' } | Select-Object -First 1
    if ($null -ne $view) {
        Set-WindowForeground ([IntPtr]$view.Current.NativeWindowHandle)
        return
    }
    $p.Refresh()
    Set-WindowForeground $p.MainWindowHandle
}

# The window $h is in, in front for keys, unless the keys reach it already.
# In the sandbox the web view's window stands beside the app's, and the app,
# in front, hands the keyboard on to its page. Bringing the web view's own
# window forward then makes the two take the focus from each other, and now
# and then the page is left without it: UI Automation still tells the
# control's focus, and the key is lost.
function Set-TargetForeground([IntPtr] $h) {
    $front = [LiveCheckNative]::GetForegroundWindow()
    if ($front -eq $h) { return }
    $script:AppProcess.Refresh()
    if ($front -eq $script:AppProcess.MainWindowHandle -and (Test-WebView $h)) { return }
    Set-WindowForeground $h
}

# Whether $h is the web view's own window.
function Test-WebView([IntPtr] $h) {
    return $h -ne [IntPtr]::Zero -and $A::FromHandle($h).Current.ClassName -eq 'Chrome_WidgetWin_1'
}

function Set-WindowForeground([IntPtr] $h) {
    if ($h -ne [IntPtr]::Zero) { [void][LiveCheckNative]::SetForegroundWindow($h) }
}

function Invoke-Click([int] $x, [int] $y) {
    [void][LiveCheckNative]::SetCursorPos($x, $y)
    Start-Sleep -Milliseconds 80
    [LiveCheckNative]::mouse_event(0x0002, 0, 0, 0, [UIntPtr]::Zero) # left down
    [LiveCheckNative]::mouse_event(0x0004, 0, 0, 0, [UIntPtr]::Zero) # left up
}

# The keys of internal/livecheck's chords as SendKeys writes them.
$NamedKeys = @{
    enter = '{ENTER}'; esc = '{ESC}'; tab = '{TAB}'; space = ' '; backspace = '{BACKSPACE}'
    delete = '{DELETE}'; home = '{HOME}'; end = '{END}'; pageup = '{PGUP}'; pagedown = '{PGDN}'
    up = '{UP}'; down = '{DOWN}'; left = '{LEFT}'; right = '{RIGHT}'
}
1..12 | ForEach-Object { $NamedKeys["f$_"] = "{F$_}" }
$Modifiers = @{ ctrl = '^'; shift = '+'; alt = '%' }

function ConvertTo-SendKeys([string] $chord) {
    $parts = $chord.Split('+')
    # Not $parts[0..($n - 2)]: with one part that range is 0, -1, the key twice.
    $prefix = ($parts | Select-Object -First ($parts.Length - 1) | ForEach-Object { $Modifiers[$_] }) -join ''
    $key = $parts[-1]
    if ($NamedKeys.ContainsKey($key)) { return $prefix + $NamedKeys[$key] }
    return $prefix + $key
}

# Keys go to the window in front when it is the app's, so a field a step
# has just typed into keeps the focus (Enter after a path); else the app is
# brought forward first.
function Send-Chords($chords) {
    $front = Get-WindowProcessId ([LiveCheckNative]::GetForegroundWindow())
    if ((Get-AppProcessIds) -notcontains $front) { Set-AppForeground }
    foreach ($c in $chords) {
        [System.Windows.Forms.SendKeys]::SendWait((ConvertTo-SendKeys $c))
        Start-Sleep -Milliseconds 120
    }
}

# Text typed as it is: SendKeys' own signs are put in braces.
function ConvertTo-Literal([string] $text) {
    return [regex]::Replace($text, '[+^%~(){}\[\]]', { param($m) '{' + $m.Value + '}' })
}
