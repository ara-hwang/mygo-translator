#Requires -Version 5.1
<#
.SYNOPSIS
  Installs a pinned llama.cpp Windows release for mygo-translator.

.DESCRIPTION
  Downloads the pinned variant directly from GitHub Releases and verifies every
  ZIP's SHA-256 before extracting the binaries that llama-server needs.

.EXAMPLE
  powershell -ExecutionPolicy Bypass -File scripts\setup-runtime.ps1

.EXAMPLE
  powershell -ExecutionPolicy Bypass -File scripts\setup-runtime.ps1 -Variant cuda
#>
param(
    [ValidateSet('cpu', 'cuda', 'vulkan', 'hip')]
    [string]$Variant = 'cpu',

    # Defaults to %LOCALAPPDATA%\mygo-translator\runtime, or <repo>\runtime in portable mode.
    [string]$Destination,

    [switch]$Force
)

$ErrorActionPreference = 'Stop'

$releaseTag = 'b12973'
$assets = @{
    cpu = [ordered]@{
        'llama-b12973-bin-win-cpu-x64.zip' = '617E10F8D9AD0029660FA2507C330E2141F98FB29C8712AF6F4E4AF7A2B3785F'
    }
    cuda = [ordered]@{
        'llama-b12973-bin-win-cuda-12.4-x64.zip' = 'A66111DF88E53AEF4CFB17309BE34B5F368B8A072168EFBF8764B49A7DFF7AA2'
        'cudart-llama-bin-win-cuda-12.4-x64.zip' = '8C79A9B226DE4B3CACFD1F83D24F962D0773BE79F1E7B75C6AF4DED7E32AE1D6'
    }
    vulkan = [ordered]@{
        'llama-b12973-bin-win-vulkan-x64.zip' = '773341304D3CEC928B746586ECC2D7D08A8A03E12DBAEF13BC01B5353B1DE87E'
    }
    hip = [ordered]@{
        'llama-b12973-bin-win-rocm-10.0-x64.zip' = '4DD0D9D7F11D464C2F27D43A21428A2D4D381AA3DEF3DBD7C69359F9A3A0B924'
    }
}

$repoRoot = Split-Path -Parent $PSScriptRoot
if (-not $Destination) {
    if ((Test-Path (Join-Path $repoRoot 'portable.txt')) -or (Test-Path (Join-Path $repoRoot 'models'))) {
        $Destination = Join-Path $repoRoot 'runtime'
    } elseif ($env:LOCALAPPDATA) {
        $dataRoot = Join-Path $env:LOCALAPPDATA 'mygo-translator'
        $legacyRoot = Join-Path $env:LOCALAPPDATA 'offline-translator'
        if (-not (Test-Path -LiteralPath $dataRoot) -and (Test-Path -LiteralPath $legacyRoot -PathType Container)) {
            $dataRoot = $legacyRoot
        }
        $Destination = Join-Path $dataRoot 'runtime'
    } else {
        $Destination = Join-Path $repoRoot 'runtime'
    }
}

Write-Host "llama.cpp build   : $releaseTag ($Variant)"
Write-Host "destination       : $Destination"

if ((Test-Path (Join-Path $Destination 'llama-server.exe')) -and -not $Force) {
    Write-Host "llama-server.exe already exists. Use -Force to overwrite." -ForegroundColor Yellow
    exit 0
}

$temp = Join-Path $env:TEMP ('mygo-translator-llama-' + [guid]::NewGuid().ToString('N'))
New-Item -ItemType Directory -Force -Path $temp | Out-Null

try {
    $downloadAssets = $assets[$Variant]
    $releaseURL = "https://github.com/ggml-org/llama.cpp/releases/download/$releaseTag"
    foreach ($name in $downloadAssets.Keys) {
        Write-Host "Downloading $name ..."
        $zip = Join-Path $temp $name
        Invoke-WebRequest -Uri "$releaseURL/$name" -OutFile $zip -UseBasicParsing
        $expected = $downloadAssets[$name]
        $actual = (Get-FileHash -LiteralPath $zip -Algorithm SHA256).Hash
        if ($actual -ne $expected) {
            throw "SHA-256 mismatch for ${name}: expected $expected, got $actual. Nothing was extracted or installed."
        }
        Write-Host "Verified SHA-256: $name ($actual)"
    }
    foreach ($name in $downloadAssets.Keys) {
        Expand-Archive -LiteralPath (Join-Path $temp $name) -DestinationPath $temp -Force
    }

    $binaries = Get-ChildItem -Path $temp -Recurse -File -Include '*.exe', '*.dll'
    if (-not ($binaries | Where-Object { $_.Name -eq 'llama-server.exe' })) {
        throw "llama-server.exe was not found in llama.cpp $releaseTag ($Variant)."
    }

    New-Item -ItemType Directory -Force -Path $Destination | Out-Null
    foreach ($file in $binaries) {
        Copy-Item -Path $file.FullName -Destination $Destination -Force
    }

    Write-Host "Installed $($binaries.Count) files into $Destination" -ForegroundColor Green
    Write-Host "Restart mygo-translator, or start the engine from the Models tab." -ForegroundColor Green
}
finally {
    Remove-Item -Recurse -Force $temp -ErrorAction SilentlyContinue
}
