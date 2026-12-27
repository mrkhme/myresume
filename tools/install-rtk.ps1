param(
    [Parameter(Mandatory)] [string] $Bin,
    [Parameter(Mandatory)] [string] $TempDir
)

$ErrorActionPreference = 'Stop'
$PSNativeCommandUseErrorActionPreference = $true
$version = '1.4.0'
$existing = Get-Command rtk -CommandType Application -ErrorAction SilentlyContinue | Select-Object -First 1
if ($existing -and (& $existing.Source --version) -eq "rtk $version") {
    Write-Host "RTK $version beschikbaar via PATH."
    return
}

# SHA-256 van de officiële release-archieven, vastgelegd per platform.
$hashes = @{
    'x86_64-pc-windows-msvc.zip' = 'cf37502dbbc57591600469164729770d8669ce59beaa15862e6a92f4c3644ee4'
    'x86_64-unknown-linux-musl.tar.gz' = 'de84bd34266d0bcf78b7a33c94e603611ad29df3eacf8cc24cec411466d141c9'
    'aarch64-unknown-linux-musl.tar.gz' = 'ecea6d948997175637c118f5a083353276cd7f5e9e83b14bf687083121473167'
    'x86_64-apple-darwin.tar.gz' = 'f80213989170874ca32b41a719eeebd8060ed4ce625db27204714f1efdaccb62'
    'aarch64-apple-darwin.tar.gz' = 'fc29c0490326f1a165283f5cab5a33f41849f13f1b1aec9f163dcab4715c7044'
}
$arch = switch ([Runtime.InteropServices.RuntimeInformation]::OSArchitecture) {
    'X64' { 'x86_64' }
    'Arm64' { 'aarch64' }
}
$target = if ($IsWindows) { 'pc-windows-msvc.zip' }
          elseif ($IsLinux) { 'unknown-linux-musl.tar.gz' }
          elseif ($IsMacOS) { 'apple-darwin.tar.gz' }
$asset = "$arch-$target"
if (!$hashes.ContainsKey($asset)) { throw "Geen ondersteunde RTK $version-download voor dit platform." }

$archive = Join-Path $TempDir "rtk-$asset"
Invoke-WebRequest "https://github.com/rtk-ai/rtk/releases/download/v$version/rtk-$asset" -OutFile $archive
if ((Get-FileHash -LiteralPath $archive -Algorithm SHA256).Hash -ne $hashes[$asset]) {
    throw 'De SHA-256 van het RTK-archief wijkt af.'
}
if ($IsWindows) {
    Expand-Archive -LiteralPath $archive -DestinationPath "$TempDir/rtk-release"
    Copy-Item -LiteralPath "$TempDir/rtk-release/rtk.exe" -Destination $Bin
} else {
    tar -xzf $archive -C $Bin rtk
}
Write-Host "RTK $version lokaal geïnstalleerd."
