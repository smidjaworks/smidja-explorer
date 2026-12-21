# The steps of internal/livecheck's plan (plan.go), each taken on Windows.
# A failed step is pictured as fail-<n>.png and ends the check: the steps
# after it would run on a screen the check no longer knows.

function Invoke-OneStep($step) {
    switch ($step.do) {
        'wait' { [void](Find-Control $step.name $step.role $step.timeoutMs) }
        'invoke' { Invoke-Control (Find-Control $step.name $step.role $step.timeoutMs) }
        'menu' { Open-ControlMenu (Find-Control $step.name $step.role $step.timeoutMs) }
        'type' { Set-ControlText (Find-Control $step.name $step.role $step.timeoutMs) $step.text }
        'keys' { Send-StepKeys $step }
        'shot' { Save-Screen (Join-Path $Results ($step.file + '.png')) }
        'tree' { Save-Tree (Join-Path $Results ($step.file + '.txt')) }
        'pause' { Start-Sleep -Milliseconds $step.forMs }
        'serve' { Invoke-Serve $step.dir $script:Plan.serve }
        'start' { Invoke-Start $step.file $step.args }
        'run' { Invoke-Script $step.file $step.args }
        default { throw "this driver does not know the step '$($step.do)'" }
    }
}

# Keys on the app, or on the control the step names, focused first: after a
# menu or a dialog closes, the web view may hold the keyboard nowhere.
function Send-StepKeys($step) {
    if ($step.name) {
        Set-ControlFocus (Find-Control $step.name $step.role $step.timeoutMs)
        Write-Keyboard $step
        foreach ($c in $step.keys) {
            [System.Windows.Forms.SendKeys]::SendWait((ConvertTo-SendKeys $c))
            Start-Sleep -Milliseconds 120
        }
        return
    }
    Send-Chords $step.keys
    Write-Keyboard $step
}

# Where the keys of a step went, in driver.log: a key lost is told from one
# the page did nothing with.
function Write-Keyboard($step) {
    $on = try { $A::FocusedElement.Current.Name } catch { '?' }
    Write-DriverNote "keys $($step.keys -join ' '): $([LiveCheckNative]::Keyboard()), on '$on'"
}

# A check's own script, scripts\<file>.ps1 beside this one, with its
# arguments, in this process, so it has the driver's functions.
function Invoke-Script([string] $file, $arguments) {
    $script = Join-Path $PSScriptRoot "scripts\$file.ps1"
    if (-not (Test-Path $script -PathType Leaf)) { throw "the driver has no script $file" }
    $list = @($arguments | Where-Object { $null -ne $_ })
    [void](& $script @list)
}

function Invoke-Steps($steps) {
    $n = 0
    foreach ($step in $steps) {
        $n++
        Update-AppProcess
        $watch = [System.Diagnostics.Stopwatch]::StartNew()
        try {
            Invoke-OneStep $step
            Write-StepResult $n $step $true '' $watch.ElapsedMilliseconds
        } catch {
            Write-StepResult $n $step $false "$_" $watch.ElapsedMilliseconds
            Save-Failure $n
            return $false
        }
    }
    return $true
}

# The screen and the controls at a failed step; neither may hide the step's
# own error, so a failure here is written down and passed over.
function Save-Failure([int] $n) {
    try { Save-Screen (Join-Path $Results "fail-$n.png") -Desktop } catch { Write-DriverNote "fail-$n.png: $_" }
    try { Save-Tree (Join-Path $Results "fail-$n.txt") } catch { Write-DriverNote "fail-$n.txt: $_" }
}
