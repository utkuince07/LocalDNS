# LocalDNS'in Microsoft Store paketi (MSIX): x64 ve arm64 paketleri ve ikisini içeren .msixbundle.
# Kullanım: build.ps1 -Version 2.0.34 -X64 win-x64\LocalDNS.exe -Arm64 win-arm64\LocalDNS.exe -Out out
# Kimlik bilgileri ortam değişkenlerinden gelir (Partner Center > Ürün kimliği):
#   STORE_IDENTITY_NAME, STORE_PUBLISHER (CN=...), STORE_PUBLISHER_NAME
# Verilmezse deneme değerleri kullanılır: paket yalnızca Geliştirici Modu'nda denemek içindir, Store'a yüklenemez.
param(
  [Parameter(Mandatory)] [string]$Version,
  [Parameter(Mandatory)] [string]$X64,
  [Parameter(Mandatory)] [string]$Arm64,
  [string]$Out = 'msix-out'
)
$ErrorActionPreference = 'Stop'
$here = Split-Path -Parent $MyInvocation.MyCommand.Path

if ($Version -notmatch '^\d+\.\d+\.\d+$') { throw "Sürüm 2.0.34 biçiminde olmalı: $Version" }
$name = if ($env:STORE_IDENTITY_NAME) { $env:STORE_IDENTITY_NAME } else { 'LocalDNS.Test' }
$pub = if ($env:STORE_PUBLISHER) { $env:STORE_PUBLISHER } else { 'CN=LocalDNS Test' }
$pubName = if ($env:STORE_PUBLISHER_NAME) { $env:STORE_PUBLISHER_NAME } else { 'LocalDNS' }

# Windows SDK araçları (GitHub'ın Windows sanal makinelerinde kurulu gelir)
$sdk = Get-ChildItem "${env:ProgramFiles(x86)}\Windows Kits\10\bin\10.*\x64\makeappx.exe" |
  Sort-Object FullName -Descending | Select-Object -First 1
if (-not $sdk) { throw 'makeappx.exe bulunamadı (Windows 10 SDK gerekli)' }
$makeappx = $sdk.FullName

function Esc([string]$s) { [System.Security.SecurityElement]::Escape($s) }

New-Item -ItemType Directory -Force $Out | Out-Null
$Out = (Resolve-Path $Out).Path
$pkgs = Join-Path $Out 'paketler'
New-Item -ItemType Directory -Force $pkgs | Out-Null

foreach ($a in @(@{arch='x64'; exe=$X64}, @{arch='arm64'; exe=$Arm64})) {
  $layout = Join-Path $Out "layout-$($a.arch)"
  Remove-Item -Recurse -Force $layout -ErrorAction SilentlyContinue
  New-Item -ItemType Directory -Force "$layout\Assets" | Out-Null
  # Paket içinde ad LocalDNS.exe olmalı ("LocalDNS-Setup" adı kurulum moduna geçirir)
  Copy-Item $a.exe "$layout\LocalDNS.exe"
  Copy-Item "$here\Assets\*" "$layout\Assets\"
  $m = Get-Content -Raw -Encoding UTF8 "$here\AppxManifest.xml"
  $m = $m.Replace('{{NAME}}', (Esc $name)).Replace('{{PUBLISHER}}', (Esc $pub)).
          Replace('{{PUBLISHER_NAME}}', (Esc $pubName)).Replace('{{VERSION}}', "$Version.0").
          Replace('{{ARCH}}', $a.arch)
  [IO.File]::WriteAllText("$layout\AppxManifest.xml", $m, (New-Object Text.UTF8Encoding $false))
  & $makeappx pack /o /h SHA256 /d $layout /p "$pkgs\LocalDNS_$($a.arch).msix"
  if ($LASTEXITCODE) { throw "makeappx pack ($($a.arch)) başarısız" }
}

& $makeappx bundle /o /bv "$Version.0" /d $pkgs /p "$Out\LocalDNS_$Version.msixbundle"
if ($LASTEXITCODE) { throw 'makeappx bundle başarısız' }
Write-Host "Hazır: $Out\LocalDNS_$Version.msixbundle"
