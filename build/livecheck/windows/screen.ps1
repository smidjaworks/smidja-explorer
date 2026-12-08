# The screen: pictures of the whole desktop, so a system dialog the app
# opens is in them too, and the keys and the mouse, which in the sandbox
# reach only the sandbox's own desktop.

Add-Type -AssemblyName System.Drawing
Add-Type -AssemblyName System.Windows.Forms
Add-Type @'
using System;
using System.Runtime.InteropServices;
public static class LiveCheckNative {
    [DllImport("user32.dll")] public static extern bool SetProcessDpiAwarenessContext(IntPtr value);
    [DllImport("user32.dll")] public static extern bool SetForegroundWindow(IntPtr hWnd);
    [DllImport("user32.dll")] public static extern bool SetCursorPos(int x, int y);
    [DllImport("user32.dll")] public static extern void mouse_event(uint flags, uint dx, uint dy, uint data, UIntPtr extra);
}
'@

function Set-DpiAware {
    # Per monitor v2, so the pictures and the clicks are in real pixels.
    [void][LiveCheckNative]::SetProcessDpiAwarenessContext([IntPtr](-4))
}

function Save-Screen([string] $path) {
    $bounds = [System.Windows.Forms.SystemInformation]::VirtualScreen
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

function Set-AppForeground {
    $p = $script:AppProcess
    if ($null -eq $p) { return }
    $p.Refresh()
    if ($p.MainWindowHandle -ne [IntPtr]::Zero) {
        [void][LiveCheckNative]::SetForegroundWindow($p.MainWindowHandle)
    }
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

function Send-Chords($chords) {
    Set-AppForeground
    foreach ($c in $chords) {
        [System.Windows.Forms.SendKeys]::SendWait((ConvertTo-SendKeys $c))
        Start-Sleep -Milliseconds 120
    }
}

# Text typed as it is: SendKeys' own signs are put in braces.
function ConvertTo-Literal([string] $text) {
    return [regex]::Replace($text, '[+^%~(){}\[\]]', { param($m) '{' + $m.Value + '}' })
}
