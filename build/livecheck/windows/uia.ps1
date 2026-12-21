# The app's controls through UI Automation, by their accessible names. The
# app's window, its web view (msedgewebview2.exe, a process of its own) and
# the system's dialogs it opens are all looked through.

Add-Type -AssemblyName UIAutomationClient
Add-Type -AssemblyName UIAutomationTypes

$A = [System.Windows.Automation.AutomationElement]
$CT = [System.Windows.Automation.ControlType]

# internal/livecheck's roles as UI Automation's control types.
$RoleTypes = @{
    button = $CT::Button; tab = $CT::TabItem; treeitem = $CT::TreeItem; listitem = $CT::ListItem
    link = $CT::Hyperlink; edit = $CT::Edit; menuitem = $CT::MenuItem; checkbox = $CT::CheckBox
    radio = $CT::RadioButton; text = $CT::Text
}

# The app may be another process than the one the driver started: an
# installer closes it and starts the installed one. The steps go on with it.
function Update-AppProcess {
    if ($null -eq $script:AppProcess -or -not $script:AppProcess.HasExited) { return }
    $now = Get-Process -Name 'smidja-explorer' -ErrorAction SilentlyContinue | Select-Object -First 1
    if ($null -ne $now) {
        $script:AppProcess = $now
        Write-DriverNote "the app is now process $($now.Id)"
    }
}

# The app, its web view, and its installer and uninstaller, which runs from
# a copy named Un.exe (Un_A.exe in older releases of NSIS).
function Get-AppProcessIds {
    $ids = @($script:AppProcess.Id)
    $ids += @(Get-Process -Name 'smidja-explorer*', 'Un', 'Un_*' -ErrorAction SilentlyContinue | ForEach-Object { $_.Id })
    $views = Get-CimInstance Win32_Process -Filter "Name='msedgewebview2.exe'" -ErrorAction SilentlyContinue
    foreach ($v in $views) { $ids += [int]$v.ProcessId }
    return $ids
}

function Get-AppWindows {
    $ids = Get-AppProcessIds
    $all = $A::RootElement.FindAll([System.Windows.Automation.TreeScope]::Children,
        [System.Windows.Automation.Condition]::TrueCondition)
    return @($all | Where-Object { $ids -contains (Get-ElementProcessId $_) })
}

# The process of a top-level window as Windows has it. UI Automation's own
# ProcessId is 0 for the web view's window inside Windows Sandbox (its
# provider runs where UI Automation cannot read its process), so the web
# content would never be looked through: the window's handle tells it. A
# window that closed since it was listed has no handle and belongs to nobody.
function Get-ElementProcessId($el) {
    $handle = $el.Current.NativeWindowHandle
    if ($null -eq $handle) { return -1 }
    $h = [IntPtr]$handle
    if ($h -ne [IntPtr]::Zero) {
        $id = Get-WindowProcessId $h
        if ($id -ne 0) { return $id }
    }
    return $el.Current.ProcessId
}

function New-Condition([string] $name, [string] $role) {
    $byName = New-Object System.Windows.Automation.PropertyCondition($A::NameProperty, $name)
    if (-not $role) { return $byName }
    $byType = New-Object System.Windows.Automation.PropertyCondition($A::ControlTypeProperty, $RoleTypes[$role])
    return New-Object System.Windows.Automation.AndCondition($byName, $byType)
}

function Find-Once([string] $name, [string] $role) {
    $cond = New-Condition $name $role
    foreach ($w in Get-AppWindows) {
        if ($w.Current.Name -eq $name -and -not $role) { return $w }
        $found = $w.FindFirst([System.Windows.Automation.TreeScope]::Descendants, $cond)
        if ($null -ne $found) { return $found }
    }
    return $null
}

function Find-Control([string] $name, [string] $role, [long] $timeoutMs) {
    $until = (Get-Date).AddMilliseconds($timeoutMs)
    $err = ''
    do {
        # UI Automation may fail while a window opens or closes; the next look tells.
        try { $el = Find-Once $name $role; $err = '' } catch { $el = $null; $err = "; the last look failed: $_" }
        if ($null -ne $el) { return $el }
        Start-Sleep -Milliseconds 250
    } while ((Get-Date) -lt $until)
    $what = if ($role) { "$role '$name'" } else { "'$name'" }
    throw "no control $what after $timeoutMs ms$err"
}

function Get-Pattern($el, $pattern) {
    $p = $null
    if ($el.TryGetCurrentPattern($pattern, [ref]$p)) { return $p }
    return $null
}

# Presses the control the way its kind is pressed: invoke, select, toggle,
# else a click on its middle, which in the sandbox reaches only the sandbox.
function Invoke-Control($el) {
    Wait-Enabled $el
    $inv = Get-Pattern $el ([System.Windows.Automation.InvokePattern]::Pattern)
    if ($null -ne $inv) { $inv.Invoke(); return }
    $sel = Get-Pattern $el ([System.Windows.Automation.SelectionItemPattern]::Pattern)
    if ($null -ne $sel) { $sel.Select(); return }
    $tog = Get-Pattern $el ([System.Windows.Automation.TogglePattern]::Pattern)
    if ($null -ne $tog) { $tog.Toggle(); return }
    Invoke-ClickOn $el
}

# A control drawn off (disabled) may come on in a moment, as a dialog's
# button does once its field is filled; pressing one still off fails.
function Wait-Enabled($el) {
    $until = (Get-Date).AddSeconds(5)
    while (-not $el.Current.IsEnabled) {
        if ((Get-Date) -gt $until) { throw "the control is off (disabled)" }
        Start-Sleep -Milliseconds 200
    }
}

# The control's context menu, as the keyboard asks for it: the control
# focused, then Shift+F10. The web view takes a right click made by
# mouse_event in the sandbox as a hover only, so the mouse is not used, and
# the pointer is moved to the desktop's corner first: left over the menu,
# its hover on an item would close the submenu a step opens.
function Open-ControlMenu($el) {
    Set-ControlFocus $el
    [void][LiveCheckNative]::SetCursorPos(0, 0)
    [System.Windows.Forms.SendKeys]::SendWait('+{F10}')
    Start-Sleep -Milliseconds 150
}

function Invoke-ClickOn($el) {
    $r = $el.Current.BoundingRectangle
    if ($r.IsEmpty) { throw "the control has no place on the screen" }
    Set-WindowForeground (Get-TopWindow $el)
    Invoke-Click ([int]($r.X + $r.Width / 2)) ([int]($r.Y + $r.Height / 2))
}

# Typed key by key, so the page sees the input as a person's. The web view
# takes the keys after SendWait returns, and a field the page has just drawn
# may lose the first ones, so the text is read back until the field holds it,
# and typed once more when it never does.
function Set-ControlText($el, [string] $text) {
    $held = $null
    foreach ($try in 1..3) {
        Send-ControlText $el $text
        $until = (Get-Date).AddSeconds(5)
        do {
            $held = Get-ControlText $el
            if ($null -eq $held -or $held -eq $text) { return }
            Start-Sleep -Milliseconds 200
        } while ((Get-Date) -lt $until)
    }
    throw "the field holds '$held', not the text typed"
}

function Send-ControlText($el, [string] $text) {
    Set-ControlFocus $el
    [System.Windows.Forms.SendKeys]::SendWait('^a')
    [System.Windows.Forms.SendKeys]::SendWait((ConvertTo-Literal $text))
    Start-Sleep -Milliseconds 150
}

# Keys reach a field only when the field has the keyboard's focus and the
# app's window is in front (Set-KeysForeground, after SetFocus, which may
# change it). When UI Automation's SetFocus leaves the focus elsewhere, the
# field is clicked, as a person would. The focus is waited for up to a second
# first: a control below the fold is scrolled to as it takes the focus, and a
# click made while it still moves lands where it was, on nothing, and takes
# the focus from the page. A click made is written to driver.log.
function Set-ControlFocus($el) {
    $el.SetFocus()
    $until = (Get-Date).AddSeconds(1)
    do {
        Start-Sleep -Milliseconds 150
        if ($el.Current.HasKeyboardFocus) { Set-KeysForeground; return }
    } while ((Get-Date) -lt $until)
    Write-DriverNote "focus by a click: '$($el.Current.Name)' did not take it"
    Invoke-ClickOn $el
    Start-Sleep -Milliseconds 150
    Set-KeysForeground
}

# The handle of the top-level window an element is in.
function Get-TopWindow($el) {
    $walker = [System.Windows.Automation.TreeWalker]::ControlViewWalker
    $root = $A::RootElement
    $top = $el
    $parent = $walker.GetParent($top)
    while ($null -ne $parent -and -not $root.Equals($parent)) {
        $top = $parent
        $parent = $walker.GetParent($top)
    }
    return [IntPtr]$top.Current.NativeWindowHandle
}

# The field's text, or $null when it does not tell it.
function Get-ControlText($el) {
    $v = Get-Pattern $el ([System.Windows.Automation.ValuePattern]::Pattern)
    if ($null -eq $v) { return $null }
    return $v.Current.Value
}

# What UI Automation sees, for a failed step or a tree step: every top-level window with its
# process, then the app's windows' controls, so a name the check expects can
# be compared with the names there are.
function Save-Tree([string] $path) {
    $lines = New-Object System.Collections.Generic.List[string]
    $ids = Get-AppProcessIds
    $lines.Add("app processes: $($ids -join ', ')")
    $all = $A::RootElement.FindAll([System.Windows.Automation.TreeScope]::Children,
        [System.Windows.Automation.Condition]::TrueCondition)
    foreach ($w in $all) {
        $c = $w.Current
        $h = [IntPtr]$c.NativeWindowHandle
        $lines.Add("window pid=$($c.ProcessId) win32pid=$(Get-WindowProcessId $h) owner=$([LiveCheckNative]::GetWindow($h, 4)) hwnd=$h class='$($c.ClassName)' name='$($c.Name)'")
    }
    $desktop = @('Shell_TrayWnd', 'Progman')
    foreach ($w in $all) {
        if ($desktop -notcontains $w.Current.ClassName) { Add-TreeLines $lines $w 0 }
    }
    [System.IO.File]::WriteAllLines($path, $lines)
}

function Add-TreeLines($lines, $el, [int] $depth) {
    if ($lines.Count -gt 4000 -or $depth -gt 40) { return }
    $c = $el.Current
    $lines.Add(('  ' * $depth) + "$($c.ControlType.ProgrammaticName) '$($c.Name)' pid=$($c.ProcessId)")
    $walker = [System.Windows.Automation.TreeWalker]::ControlViewWalker
    $child = $walker.GetFirstChild($el)
    while ($null -ne $child) {
        Add-TreeLines $lines $child ($depth + 1)
        $child = $walker.GetNextSibling($child)
    }
}
