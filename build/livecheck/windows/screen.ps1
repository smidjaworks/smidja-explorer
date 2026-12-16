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
    [StructLayout(LayoutKind.Sequential)] public struct GuiInfo {
        public int size; public int flags; public IntPtr active, focus, capture, menuOwner, moveSize, caret; public int l, t, r, b;
    }
    [DllImport("user32.dll")] public static extern bool GetGUIThreadInfo(uint thread, ref GuiInfo info);
    [DllImport("user32.dll", CharSet = CharSet.Unicode)] public static extern int GetClassName(IntPtr hWnd, System.Text.StringBuilder name, int max);
    public static string ClassOf(IntPtr h) { var s = new System.Text.StringBuilder(256); GetClassName(h, s, 256); return h == IntPtr.Zero ? "none" : s.ToString(); }
    // Where the keyboard is: the window in front, and the one with the focus in it.
    public static string Keyboard() {
        IntPtr front = GetForegroundWindow(); uint pid;
        var i = new GuiInfo(); i.size = Marshal.SizeOf(typeof(GuiInfo));
        GetGUIThreadInfo(GetWindowThreadProcessId(front, out pid), ref i);
        return "front " + ClassOf(front) + ", focus " + ClassOf(i.focus);
    }
    [DllImport("user32.dll")] public static extern void mouse_event(uint flags, uint dx, uint dy, uint data, UIntPtr extra);
    [DllImport("user32.dll")] public static extern bool SystemParametersInfo(uint action, uint param, IntPtr value, uint flags);
}
'@

function Set-DpiAware {
    # Per monitor v2, so the pictures and the clicks are in real pixels.
    [void][LiveCheckNative]::SetProcessDpiAwarenessContext([IntPtr](-4))
}

# The sandbox is a remote session, for which Windows switches animations off;
# the web view then reports reduced motion and the app plays nothing. On, as
# on a desktop (SPI_SETCLIENTAREAANIMATION).
function Set-AnimationsOn {
    if (-not [LiveCheckNative]::SystemParametersInfo(0x1043, 0, [IntPtr]1, 2)) { Write-DriverNote 'animations stay off' }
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

# The app's window in front for keys. In the sandbox the web view's window
# stands beside the app's. Keys reach the page only while the app's is in
# front and hands them on; sent to the web view's own they reach nothing,
# though UI Automation still tells the control's focus. A press or a SetFocus
# by UI Automation flips which of the two is in front, so this runs after
# them, right before the keys.
function Set-KeysForeground {
    $front = [LiveCheckNative]::GetForegroundWindow()
    if ((Get-AppProcessIds) -notcontains (Get-WindowProcessId $front)) {
        Set-AppForeground
        $front = [LiveCheckNative]::GetForegroundWindow()
    }
    if (-not (Test-WebView $front)) { return }
    $script:AppProcess.Refresh()
    Set-WindowForeground $script:AppProcess.MainWindowHandle
    Start-Sleep -Milliseconds 150 # the app hands the keyboard on to its page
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
    Set-KeysForeground
    foreach ($c in $chords) {
        [System.Windows.Forms.SendKeys]::SendWait((ConvertTo-SendKeys $c))
        Start-Sleep -Milliseconds 120
    }
}

# Text typed as it is: SendKeys' own signs are put in braces.
function ConvertTo-Literal([string] $text) {
    return [regex]::Replace($text, '[+^%~(){}\[\]]', { param($m) '{' + $m.Value + '}' })
}
