#requires -Version 7.4
$ErrorActionPreference = 'Stop'
$PSNativeCommandUseErrorActionPreference = $true
if ([version](node -p 'process.versions.node') -lt [version]'22.20.0') {
    throw 'OpenSpec vereist Node.js 22.20.0 of hoger.'
}

$oldConfig = $env:XDG_CONFIG_HOME
$oldTelemetry = $env:OPENSPEC_TELEMETRY
$temp = $null
$tools = Join-Path $PSScriptRoot 'tools'
Push-Location -LiteralPath $tools
try {
    $npm = if ($IsWindows) { 'npm.cmd' } else { 'npm' }
    & $npm ci --ignore-scripts --no-audit --no-fund --include=optional

    # Genereer apart zodat init de bestaande openspec/config.yaml intact laat.
    $temp = New-Item -ItemType Directory -Path (Join-Path $tools "node_modules/.openspec-$([guid]::NewGuid())")
    $env:XDG_CONFIG_HOME = Join-Path $temp.FullName 'config'
    $env:OPENSPEC_TELEMETRY = '0'
    node node_modules/@fission-ai/openspec/bin/openspec.js init $temp.FullName --tools codex --scope project --profile core --no-animation | Out-Null
    New-Item -ItemType Directory -Force ../.agents/skills | Out-Null
    Copy-Item "$($temp.FullName)/.agents/skills/*" ../.agents/skills/ -Recurse -Force
    Copy-Item node_modules/@dietrichgebert/ponytail/skills/ponytail* ../.agents/skills/ -Recurse -Force

    $bin = (Resolve-Path -LiteralPath 'node_modules/.bin').Path
    & "$tools/install-rtk.ps1" -Bin $bin -TempDir $temp.FullName
    if (($env:PATH -split [IO.Path]::PathSeparator)[0] -ne $bin) {
        $env:PATH = $bin + [IO.Path]::PathSeparator + $env:PATH
    }
    Write-Host 'Open een nieuwe Codex-sessie in de projectmap en controleer de Ponytail-hooks via /hooks.'
} finally {
    Pop-Location
    $env:XDG_CONFIG_HOME = $oldConfig
    $env:OPENSPEC_TELEMETRY = $oldTelemetry
    if ($temp -and $temp.Parent.FullName -eq (Join-Path $tools 'node_modules')) {
        Remove-Item -LiteralPath $temp.FullName -Recurse -Force
    }
}
