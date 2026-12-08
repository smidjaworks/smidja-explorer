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
    text = $CT::Text
}

function Get-AppProcessIds {
    $ids = @($script:AppProcess.Id)
    $views = Get-CimInstance Win32_Process -Filter "Name='msedgewebview2.exe'" -ErrorAction SilentlyContinue
    foreach ($v in $views) { $ids += [int]$v.ProcessId }
    return $ids
}

function Get-AppWindows {
    $ids = Get-AppProcessIds
    $all = $A::RootElement.FindAll([System.Windows.Automation.TreeScope]::Children,
        [System.Windows.Automation.Condition]::TrueCondition)
    return @($all | Where-Object { $ids -contains $_.Current.ProcessId })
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
    do {
        $el = Find-Once $name $role
        if ($null -ne $el) { return $el }
        Start-Sleep -Milliseconds 250
    } while ((Get-Date) -lt $until)
    $what = if ($role) { "$role '$name'" } else { "'$name'" }
    throw "no control $what after $timeoutMs ms"
}

function Get-Pattern($el, $pattern) {
    $p = $null
    if ($el.TryGetCurrentPattern($pattern, [ref]$p)) { return $p }
    return $null
}

# Presses the control the way its kind is pressed: invoke, select, toggle,
# else a click on its middle, which in the sandbox reaches only the sandbox.
function Invoke-Control($el) {
    $inv = Get-Pattern $el ([System.Windows.Automation.InvokePattern]::Pattern)
    if ($null -ne $inv) { $inv.Invoke(); return }
    $sel = Get-Pattern $el ([System.Windows.Automation.SelectionItemPattern]::Pattern)
    if ($null -ne $sel) { $sel.Select(); return }
    $tog = Get-Pattern $el ([System.Windows.Automation.TogglePattern]::Pattern)
    if ($null -ne $tog) { $tog.Toggle(); return }
    Invoke-ClickOn $el
}

function Invoke-ClickOn($el) {
    $r = $el.Current.BoundingRectangle
    if ($r.IsEmpty) { throw "the control has no place on the screen" }
    Set-AppForeground
    Invoke-Click ([int]($r.X + $r.Width / 2)) ([int]($r.Y + $r.Height / 2))
}

# Typed key by key, so the page sees the input as a person's.
function Set-ControlText($el, [string] $text) {
    Set-AppForeground
    $el.SetFocus()
    Start-Sleep -Milliseconds 100
    [System.Windows.Forms.SendKeys]::SendWait('^a')
    [System.Windows.Forms.SendKeys]::SendWait((ConvertTo-Literal $text))
}
