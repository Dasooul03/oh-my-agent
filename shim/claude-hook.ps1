#!/usr/bin/env pwsh
# oma hook shim — called by Claude Code via settings.json hooks
# Claude Code passes the event JSON via stdin.
$json = [Console]::In.ReadToEnd()
if (-not $json) { exit 0 }

$oma = "D:\agent\oh-my-agent-_demo\oma.exe"
$agent = "claude"
$event = $args[0]
if (-not $event) { $event = "unknown" }

# Pipe the JSON to oma's stdin
$json | & $oma hook ingest $agent $event
exit $LASTEXITCODE
