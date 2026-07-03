#!/usr/bin/env pwsh
# oma hook shim — auto-generated for agent {{AGENT}}
$json = [Console]::In.ReadToEnd()
if (-not $json) { exit 0 }

$oma = if (Test-Path "D:\agent\oh-my-agent-_demo\oma.exe") { "D:\agent\oh-my-agent-_demo\oma.exe" } else { "oma" }
$agent = "{{AGENT}}"
$event = $args[0]
if (-not $event) { $event = "unknown" }

$json | & $oma hook ingest $agent $event
exit $LASTEXITCODE
