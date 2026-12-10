# LocalDNS ayar betigi (LocalDNS.exe tarafindan cagrilir).
#   -Action nrpt -Domains "a.com,b.com"  Yalnizca bu alan adlarinin DNS sorgularini 127.0.0.1'e yonlendirir (NRPT).
#                                        Sistem DNS'i degismez; diger her sey eski DNS'i kullanir. (Discord / Oyun modu)
#   -Action pac                          Windows'a proxy betigi (PAC) verir. (Web modu)
#   -Action restore                      Hepsini geri alir (NRPT kurallari, PAC, eski surumden kalan DNS ayari).
param([string]$Action = 'run', [string]$Domains = '')
$ErrorActionPreference = 'Stop'
[Console]::OutputEncoding = [Text.Encoding]::UTF8

$dir    = $PSScriptRoot
$store  = Join-Path $env:ProgramData 'LocalDNS'
$backup = Join-Path $store 'dns-backup.json'
$ifaces = 'HKLM:\SYSTEM\CurrentControlSet\Services\Tcpip\Parameters\Interfaces'
$pacBackup = Join-Path $store 'pac-backup.json'
$inet   = 'HKCU:\Software\Microsoft\Windows\CurrentVersion\Internet Settings'
$pacUrl = 'http://127.0.0.1:8053/proxy.pac'

# Proxy ayari degisince calisan uygulamalara haber verir (Chrome, Edge, Discord vb.)
Add-Type -Namespace W -Name N -MemberDefinition '[DllImport("wininet.dll")] public static extern bool InternetSetOption(IntPtr h, int o, IntPtr b, int l);'
function Update-Inet {
  [W.N]::InternetSetOption([IntPtr]::Zero, 39, [IntPtr]::Zero, 0) | Out-Null
  [W.N]::InternetSetOption([IntPtr]::Zero, 37, [IntPtr]::Zero, 0) | Out-Null
}

function Set-LocalDns {
  # Eski ayar yalnizca bir kez yedeklenir; yedek varsa uzerine yazilmaz.
  if (-not (Test-Path $backup)) {
    $saved = @(Get-NetAdapter -Physical | Where-Object Status -eq 'Up' | ForEach-Object {
      $ns = "$((Get-ItemProperty -Path (Join-Path $ifaces $_.InterfaceGuid) -ErrorAction SilentlyContinue).NameServer)".Trim()
      if ($ns -eq '127.0.0.1') { $ns = '' }
      [pscustomobject]@{ Index = $_.ifIndex; Name = $_.Name; Static = $ns }   # Static bos ise DNS otomatik (DHCP)
    })
    if ($saved.Count -eq 0) { throw 'Bagli bir ag baglantisi bulunamadi.' }
    New-Item -ItemType Directory -Force -Path $store | Out-Null
    ConvertTo-Json -InputObject $saved | Set-Content -Path $backup -Encoding UTF8
  }
  foreach ($e in (Get-Content -Path $backup -Raw | ConvertFrom-Json)) {
    if (-not (Get-NetAdapter -InterfaceIndex $e.Index -ErrorAction SilentlyContinue)) { continue }
    Set-DnsClientServerAddress -InterfaceIndex $e.Index -ServerAddresses '127.0.0.1'
    Write-Host "DNS ayarlandi: $($e.Name)"
  }
  Clear-DnsClientCache
}

function Restore-LocalDns {
  if (-not (Test-Path $backup)) { return }
  $failed = $false
  foreach ($e in (Get-Content -Path $backup -Raw | ConvertFrom-Json)) {
    if (-not (Get-NetAdapter -InterfaceIndex $e.Index -ErrorAction SilentlyContinue)) { continue }
    try {
      if ($e.Static) { Set-DnsClientServerAddress -InterfaceIndex $e.Index -ServerAddresses ($e.Static -split '[ ,]+' | Where-Object { $_ }) }
      else           { Set-DnsClientServerAddress -InterfaceIndex $e.Index -ResetServerAddresses }
      Write-Host "DNS geri alindi: $($e.Name)"
    } catch {
      $failed = $true
      Write-Host "Geri alinamadi ($($e.Name)): $_"
    }
  }
  if (-not $failed) { Remove-Item -Path $backup -ErrorAction SilentlyContinue }
  Clear-DnsClientCache
}

# Windows'a "otomatik proxy betigi" adresini verir: yalnizca Discord alan adlari DPI proxy'sinden gecer.
function Set-LocalPac {
  if (-not (Test-Path $pacBackup)) {
    $old = "$((Get-ItemProperty -Path $inet -Name AutoConfigURL -ErrorAction SilentlyContinue).AutoConfigURL)"
    if ($old -like 'http://127.0.0.1:*') { $old = '' }
    New-Item -ItemType Directory -Force -Path $store | Out-Null
    ConvertTo-Json -InputObject @{ Value = $old } | Set-Content -Path $pacBackup -Encoding UTF8
  }
  Set-ItemProperty -Path $inet -Name AutoConfigURL -Value $pacUrl
  Update-Inet
  Write-Host "Tarayici icin proxy betigi ayarlandi: $pacUrl"
}

function Restore-LocalPac {
  if (-not (Test-Path $pacBackup)) { return }
  $old = (Get-Content -Path $pacBackup -Raw | ConvertFrom-Json).Value
  if ($old) { Set-ItemProperty -Path $inet -Name AutoConfigURL -Value $old }
  else { Remove-ItemProperty -Path $inet -Name AutoConfigURL -ErrorAction SilentlyContinue }
  Remove-Item -Path $pacBackup -ErrorAction SilentlyContinue
  Update-Inet
  Write-Host 'Proxy ayari geri alindi.'
}

# Name Resolution Policy Table: yalnizca listelenen alan adlari (ve alt alan adlari) 127.0.0.1'e sorulur.
$nrptMark = Join-Path $store 'nrpt-active'
function Set-LocalNrpt {
  $list = @($Domains -split '[ ,;]+' | Where-Object { $_ })
  if ($list.Count -eq 0) { throw 'Yonlendirilecek alan adi yok.' }
  Remove-LocalNrpt -Quiet
  New-Item -ItemType Directory -Force -Path $store | Out-Null
  Set-Content -Path $nrptMark -Value ($list -join ',')
  foreach ($d in $list) {
    Add-DnsClientNrptRule -Namespace @(".$d", $d) -NameServers '127.0.0.1' -Comment 'LocalDNS' | Out-Null
  }
  Clear-DnsClientCache
  Write-Host "Yalnizca su adresler LocalDNS'ten geciyor: $($list -join ', ')"
}
function Remove-LocalNrpt([switch]$Quiet) {
  $rules = @(Get-DnsClientNrptRule -ErrorAction SilentlyContinue | Where-Object { $_.Comment -eq 'LocalDNS' })
  foreach ($r in $rules) { Remove-DnsClientNrptRule -Name $r.Name -Force }
  Remove-Item -Path $nrptMark -ErrorAction SilentlyContinue
  if ($rules.Count -and -not $Quiet) { Clear-DnsClientCache; Write-Host 'DNS yonlendirme kurallari kaldirildi.' }
}

function Restore-All { try { Remove-LocalNrpt } finally { try { Restore-LocalDns } finally { Restore-LocalPac } } }

if ($Action -eq 'set') { Set-LocalDns; return }    # eski surum (tum sistem DNS'i); artik kullanilmiyor
if ($Action -eq 'nrpt') { Set-LocalNrpt; return }  # Discord / Oyun modu
if ($Action -eq 'pac') { Set-LocalPac; return }   # Web modu: yalnizca tarayici, DNS'e dokunulmaz
if ($Action -eq 'restore') { Restore-All; return }

if (-not (Get-Command node -ErrorAction SilentlyContinue)) {
  Write-Host 'Node.js bulunamadi. https://nodejs.org adresinden kurup tekrar dene.'
  Read-Host 'Kapatmak icin Enter'
  return
}

$code = 0
try {
  Set-LocalDns
  $env:LOCALDNS_RESTORE = $PSCommandPath   # server.js, konsol kapatilirsa bu script'i "restore" ile cagirir
  Write-Host 'LocalDNS + Discord yonlendirmesi calisiyor. Panel: http://127.0.0.1:8053   Kapatmak icin Ctrl+C'
  & node (Join-Path $dir 'server.js')
  $code = $LASTEXITCODE
} catch {
  Write-Host "Hata: $_"
  $code = 1
} finally {
  Restore-All
}
if ($code) { Read-Host 'Sunucu hata ile kapandi. Kapatmak icin Enter' } else { Start-Sleep -Seconds 2 }
