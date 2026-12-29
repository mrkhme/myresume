$ErrorActionPreference = 'Stop'
$generator = Join-Path $PSScriptRoot 'generate-examples.ps1'
$temp = [IO.Directory]::CreateTempSubdirectory('myresume test ').FullName
$oldHome, $oldProfile = $env:HOME, $env:USERPROFILE
$root = 'myresume-examples'
$builtin = "$root/builtin"
$full = "$root/full-config"
$config = "$full/config.yaml"
$cv = "$full/resume.yaml"
$css = "$full/templates/html/style.css"

function Test-Generation([switch] $Force) {
    & $generator -Force:$Force *> $null
    if ($LASTEXITCODE -ne 1 -or $PWD.Path -ne $temp) { throw 'Verwacht alleen een PDF-fout en herstel van de aanroepmap.' }
    if (Get-ChildItem -Force $env:HOME) { throw 'Gebruikersprofiel gewijzigd.' }
    foreach ($dir in $builtin, $full) {
        $counts = if ($dir -eq $builtin) { @{html=4; md=3; docx=2; txt=2; pdf=0} }
                  else { @{html=9; md=4; docx=3; pdf=0} }
        foreach ($ext in $counts.Keys) {
            if (@(Get-ChildItem "$dir/*.$ext").Count -ne $counts[$ext]) { throw "Onjuist aantal $ext in $dir." }
        }
    }
}

function Test-Refusal {
    $before = (Get-FileHash "$builtin/bewaar", $config, "$root/outside/bewaar").Hash
    try { & $generator -Force *> $null }
    catch {
        $after = (Get-FileHash "$builtin/bewaar", $config, "$root/outside/bewaar").Hash
        if (Compare-Object $before $after) { throw 'Bestanden gewijzigd voor weigering.' }
        return
    }
    throw 'Onveilig doel geaccepteerd.'
}

Push-Location -LiteralPath $temp
try {
    $env:HOME = $env:USERPROFILE = (New-Item -ItemType Directory profile).FullName
    Test-Generation
    Set-Content $cv ((Get-Content $cv -Raw).Replace('John Doe', 'Testpersoon'))
    Set-Content $config ((Get-Content $config -Raw).Replace('name: html-flat', 'name: eigen build'))
    Add-Content $css 'body { color: tomato; }'
    $before = (Get-FileHash $cv, $config, $css).Hash
    Test-Generation
    if (Compare-Object $before (Get-FileHash $cv, $config, $css).Hash) { throw 'Invoer gewijzigd.' }
    if (!(Select-String "$full/resume-html.html" -Pattern Testpersoon -Quiet)) { throw 'HTML niet vernieuwd.' }

    $outside = New-Item -ItemType Directory "$root/outside"
    Set-Content "$root/outside/bewaar" 'extern'
    Set-Content "$builtin/bewaar" 'lokaal'
    Test-Generation -Force
    if ((Test-Path "$builtin/bewaar") -or (Select-String $cv -Pattern Testpersoon -Quiet) -or
        (Get-Content "$root/outside/bewaar") -ne 'extern') { throw 'Onjuiste reset.' }

    Set-Content "$builtin/bewaar" 'lokaal'
    $original = Get-Content $config -Raw
    foreach ($path in '.', 'templates') {
        Set-Content $config ($original.Replace("directory: $path", 'directory: ../outside'))
        Test-Refusal
    }
    Set-Content $config $original
    $type = if ($IsWindows) { 'Junction' } else { 'SymbolicLink' }
    $link = New-Item -ItemType $type -Path "$full/link" -Target $outside.FullName
    Test-Refusal
    Remove-Item -LiteralPath $link.FullName
    Set-Content $config 'version: 1'
    Test-Refusal
}
finally {
    $env:HOME, $env:USERPROFILE = $oldHome, $oldProfile
    Pop-Location
    if ((Split-Path $temp) -eq [IO.Path]::TrimEndingDirectorySeparator([IO.Path]::GetTempPath()) -and
        (Split-Path $temp -Leaf) -like 'myresume test *') {
        Remove-Item -LiteralPath $temp -Recurse -Force
    }
}
