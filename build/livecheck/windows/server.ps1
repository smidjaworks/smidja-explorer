# The fixture's server inside the sandbox (fixture.ps1 starts it): files
# answered over HTTP at one loopback address, from the folder of the last
# serve step, which fixture.ps1 writes into the file -Current. Plain sockets,
# so nothing needs a URL reservation; GET and HEAD, one request a
# connection. Not run by run.ps1 itself: it runs until it is stopped.

param([string] $Address, [string] $Current)

$ErrorActionPreference = 'Stop'

function Get-Root {
    return [System.IO.File]::ReadAllText($Current).Trim()
}

# The file a path names under the root, or $null: no .. and no folder.
function Resolve-Target([string] $root, [string] $path) {
    $rel = [System.Uri]::UnescapeDataString(($path -split '\?')[0]).TrimStart('/')
    if ($rel -match '(^|/)\.\.(/|$)' -or $rel.Contains('\') -or $rel.Contains(':')) { return $null }
    $full = Join-Path $root ($rel -replace '/', '\')
    if (-not [System.IO.File]::Exists($full)) { return $null }
    return $full
}

function Send-Answer($stream, [int] $code, [byte[]] $body, [bool] $head) {
    $reason = if ($code -eq 200) { 'OK' } elseif ($code -eq 404) { 'Not Found' } else { 'Bad Request' }
    $text = "HTTP/1.1 $code $reason`r`nContent-Type: application/octet-stream`r`n" +
        "Content-Length: $($body.Length)`r`nConnection: close`r`n`r`n"
    $bytes = [System.Text.Encoding]::ASCII.GetBytes($text)
    $stream.Write($bytes, 0, $bytes.Length)
    if (-not $head -and $body.Length -gt 0) { $stream.Write($body, 0, $body.Length) }
    $stream.Flush()
}

function Invoke-Client($client) {
    $stream = $client.GetStream()
    $reader = New-Object System.IO.StreamReader($stream, [System.Text.Encoding]::ASCII)
    $request = $reader.ReadLine()
    while ($true) { $line = $reader.ReadLine(); if ([string]::IsNullOrEmpty($line)) { break } }
    $parts = "$request".Split(' ')
    if ($parts.Length -lt 2 -or ($parts[0] -ne 'GET' -and $parts[0] -ne 'HEAD')) {
        Send-Answer $stream 400 ([byte[]]@()) $false
        return
    }
    $file = Resolve-Target (Get-Root) $parts[1]
    if ($null -eq $file) { Send-Answer $stream 404 ([byte[]]@()) ($parts[0] -eq 'HEAD'); return }
    Send-Answer $stream 200 ([System.IO.File]::ReadAllBytes($file)) ($parts[0] -eq 'HEAD')
}

$hostPart, $port = $Address.Split(':')
$listener = New-Object System.Net.Sockets.TcpListener([System.Net.IPAddress]::Parse($hostPart), [int]$port)
$listener.Start()
while ($true) {
    $client = $listener.AcceptTcpClient()
    try { Invoke-Client $client } catch { } finally { $client.Close() }
}
