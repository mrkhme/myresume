#requires -Version 7.4
param([switch]$Force)

$ErrorActionPreference = 'Stop'
$PSNativeCommandUseErrorActionPreference = $false
$cli = Join-Path $PSScriptRoot '../bin/myresume'
if ($IsWindows) { $cli += '.exe' }
$root = Join-Path $PWD.ProviderPath 'myresume-examples'
$folders = [ordered]@{ builtin = 'rm027-builtin-ascii'; 'full-config' = 'rm027-local-html' }
$failed = $false

function Invoke-Resume {
    & $cli -q @args
    if ($LASTEXITCODE) { throw "myresume $args mislukt" }
}

function Add-ExampleBuild($name, $template, $formats) {
    Invoke-Resume build add $name --template $template --format $formats
    if ($formats -ne 'docx') {
        Invoke-Resume build add "$name-pdf" --template $template --format pdf
    }
}

function Initialize-Examples($folder) {
    if ($folder -eq 'builtin') {
        Add-ExampleBuild rm027-builtin-ascii ascii 'txt,md,html'
        Add-ExampleBuild unicode unicode 'txt,md,html'
        Add-ExampleBuild markdown modern-md 'md,html'
        foreach ($word in 'classic-docx', 'modern-docx') {
            Add-ExampleBuild $word $word docx
        }
    } else {
        foreach ($source in 'html', 'md', 'modern', 'modern-md', 'docx', 'classic-docx', 'modern-docx') {
            $option = if ($source -in 'html','md','docx') { '--type' } else { '--from' }
            $formats = switch -Wildcard ($source) {
                '*docx' { 'docx' }
                '*md'   { 'md,html' }
                default { 'html' }
            }
            $base = if ($option -eq '--from') { "copy-$source" } else { $source }
            Invoke-Resume template init $base $option $source
            Add-ExampleBuild "rm027-local-$base" $base $formats
            if ($formats -ne 'docx') {
                Invoke-Resume template init "$base-flat" $option $source --flat
                Add-ExampleBuild "$base-flat" "$base-flat" $formats
            }
        }
    }
    if ((Invoke-Resume build list) -cmatch '^default\s+modern\s+html\s') {
        Invoke-Resume build add modern-pdf --template modern --format pdf
    }
}

if (!(Test-Path -LiteralPath $cli -PathType Leaf)) { throw "Bouw eerst $cli" }
if ($env:MYRESUME_OUTPUT_DIRECTORY -or $env:MYRESUME_TEMPLATES_DIRECTORY -or $env:MYRESUME_RESUME_DEFAULT) {
    throw 'Verwijder eerst de MYRESUME-padinstellingen uit de omgeving.'
}

# Controleer beide doelen voordat de eerste werkmap verandert.
if ((Test-Path -LiteralPath $root) -and
    (Get-Item -LiteralPath $root -Force).Attributes.HasFlag([IO.FileAttributes]::ReparsePoint)) {
    throw "Link geweigerd: $root"
}
foreach ($folder in $folders.Keys) {
    $dir = Join-Path $root $folder
    if (!(Test-Path -LiteralPath $dir)) { continue }
    $item = Get-Item -LiteralPath $dir -Force
    if (!$item.PSIsContainer -or $item.Attributes.HasFlag([IO.FileAttributes]::ReparsePoint) -or
        (Get-ChildItem -LiteralPath $dir -Force -Recurse -Attributes ReparsePoint)) {
        throw "Onveilige voorbeeldmap: $dir"
    }
    $config = Join-Path $dir 'config.yaml'
    $builds = Invoke-Resume build list -c $config
    if (!($builds -cmatch "^$($folders[$folder])\s") -or !(Test-Path -LiteralPath "$dir/resume.yaml" -PathType Leaf)) {
        throw "Onbekende werkmap: $dir"
    }

    # Doctor toont ook zonder Chromium de door de CLI opgeloste doelpaden.
    $report = & $cli doctor -c $config 2>$null
    $targets = $report -cmatch '^\s+Target\s+'
    if (!$targets -or ($targets -cnotmatch "^\s+Target\s+$([regex]::Escape($dir))[/\\][^/\\]+$")) {
        throw "Controleer de uitvoermap van $config"
    }
    if ($folder -eq 'full-config' -and !((Invoke-Resume template list -c $config) -cmatch '^html\s+html\s+.*workspace$')) {
        throw "Controleer de lokale templates van $config"
    }
}

foreach ($folder in $folders.Keys) {
    $dir = Join-Path $root $folder
    if ($Force -and (Test-Path -LiteralPath $dir)) {
        Remove-Item -LiteralPath $dir -Recurse -Force
    }
    $new = !(Test-Path -LiteralPath $dir)
    if ($new) { Invoke-Resume init $dir | Out-Null }
    Push-Location -LiteralPath $dir
    try {
        $templates = Invoke-Resume template list
        foreach ($name in 'modern','modern-md','ascii','unicode','classic-docx','modern-docx') {
            if (!($templates -cmatch "^$name\s+.*builtin$")) { throw "Ingebouwde template ontbreekt: $name" }
        }
        if ($new) { Initialize-Examples $folder | Out-Null }
        foreach ($row in (Invoke-Resume build list | Select-Object -Skip 1)) {
            $name = ($row -split '\s{2,}', 2)[0]
            & $cli build --name $name -q
            if ($LASTEXITCODE) {
                $failed = $true
                if ($row -match '^default\s+modern\s+html,pdf\s') {
                    Invoke-Resume build --template modern --format html
                }
            }
        }
    } finally {
        Pop-Location
    }
}
if ($failed) { exit 1 }
