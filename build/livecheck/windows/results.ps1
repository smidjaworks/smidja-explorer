# The results the runner reads (internal/livecheck/result.go): one line of
# steps.jsonl per step, and done.json last, written whole through a
# temporary file so the runner never reads half of it.

$Utf8 = New-Object System.Text.UTF8Encoding($false)

function Write-StepResult([int] $n, $step, [bool] $ok, [string] $err, [long] $ms) {
    $line = [ordered]@{ step = $n; do = $step.do; label = $step.label; ok = $ok; error = $err; ms = $ms }
    $json = ($line | ConvertTo-Json -Compress) + "`n"
    [System.IO.File]::AppendAllText((Join-Path $Results 'steps.jsonl'), $json, $Utf8)
}

function Write-Done([hashtable] $done) {
    $tmp = Join-Path $Results 'done.json.tmp'
    [System.IO.File]::WriteAllText($tmp, ($done | ConvertTo-Json -Compress), $Utf8)
    Move-Item -Path $tmp -Destination (Join-Path $Results 'done.json') -Force
}

# A line in driver.log: what went wrong in the driver itself, beside a step.
function Write-DriverNote([string] $text) {
    $line = (Get-Date).ToString('HH:mm:ss.fff') + ' ' + $text + "`n"
    [System.IO.File]::AppendAllText((Join-Path $Results 'driver.log'), $line, $Utf8)
}
