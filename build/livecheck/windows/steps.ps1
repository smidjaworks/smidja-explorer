# The steps of internal/livecheck's plan (plan.go), each taken on Windows.
# A failed step is pictured as fail-<n>.png and ends the check: the steps
# after it would run on a screen the check no longer knows.

function Invoke-OneStep($step) {
    switch ($step.do) {
        'wait' { [void](Find-Control $step.name $step.role $step.timeoutMs) }
        'invoke' { Invoke-Control (Find-Control $step.name $step.role $step.timeoutMs) }
        'type' { Set-ControlText (Find-Control $step.name $step.role $step.timeoutMs) $step.text }
        'keys' { Send-Chords $step.keys }
        'shot' { Save-Screen (Join-Path $Results ($step.file + '.png')) }
        'pause' { Start-Sleep -Milliseconds $step.forMs }
        'serve' { Invoke-Serve $step.dir $script:Plan.serve }
        default { throw "this driver does not know the step '$($step.do)'" }
    }
}

function Invoke-Steps($steps) {
    $n = 0
    foreach ($step in $steps) {
        $n++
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
