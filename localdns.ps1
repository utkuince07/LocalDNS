# LocalDNS ayar betigi (LocalDNS.exe tarafindan cagrilir).
#   -Action nrpt -Domains "a.com,b.com"  Yalnizca bu alan adlarinin DNS sorgularini 127.0.0.1'e yonlendirir (NRPT).
#                                        Sistem DNS'i degismez; diger her sey eski DNS'i kullanir. (Discord / Oyun modu)
#   -Action pac                          Windows'a proxy betigi (PAC) verir (Web modu, tarayicilar).
#   -Action web -Domains "."            nrpt + pac birlikte (tek PowerShell calismasi, daha hizli)
#   -Action restore                      Hepsini geri alir (NRPT kurallari, eski surumlerden kalan DNS/proxy ayari).
param([string]$Action = '', [string]$Domains = '')
$ErrorActionPreference = 'Stop'
[Console]::OutputEncoding = [Text.Encoding]::UTF8

$store  = Join-Path $env:ProgramData 'LocalDNS'
$backup = Join-Path $store 'dns-backup.json'
$ifaces = 'HKLM:\SYSTEM\CurrentControlSet\Services\Tcpip\Parameters\Interfaces'
$pacBackup = Join-Path $store 'pac-backup.json'
$pacUrl = 'http://127.0.0.1:8053/proxy.pac'
$inet   = 'HKCU:\Software\Microsoft\Windows\CurrentVersion\Internet Settings'

# Proxy ayari: Windows'un baglanti ayarina (DefaultConnectionSettings) WinINet ile yazilir. Chrome, Edge,
# Opera, Brave ve Windows Ayarlar sayfasi bu ayari okur; yalnizca AutoConfigURL degerini yazmak yetmez.
# C# kodunu derlemek (Add-Type) birkac saniye surer: yalnizca proxy ayari gerektiginde yapilir.
function Use-LdProxy {
  if ('LdProxy' -as [type]) { return }
Add-Type -TypeDefinition @'
using System;
using System.Runtime.InteropServices;
public static class LdProxy {
  [StructLayout(LayoutKind.Sequential)] struct Opt { public int Option; public IntPtr Value; }
  [StructLayout(LayoutKind.Sequential)] struct OptList { public int Size; public IntPtr Conn; public int Count; public int Error; public IntPtr Opts; }
  [DllImport("wininet.dll", CharSet = CharSet.Unicode, SetLastError = true)]
  static extern bool InternetSetOptionW(IntPtr h, int o, IntPtr b, int l);
  [DllImport("wininet.dll", CharSet = CharSet.Unicode, SetLastError = true)]
  static extern bool InternetQueryOptionW(IntPtr h, int o, IntPtr b, ref int l);
  [DllImport("kernel32.dll")] static extern IntPtr GlobalFree(IntPtr p);
  const int PerConn = 75, Flags = 1, FlagsUI = 10, PacUrl = 4;

  static bool Call(bool set, Opt[] opts, out Opt[] result) {
    int os = Marshal.SizeOf(typeof(Opt));
    IntPtr arr = Marshal.AllocHGlobal(os * opts.Length);
    for (int i = 0; i < opts.Length; i++) Marshal.StructureToPtr(opts[i], arr + i * os, false);
    var l = new OptList { Size = Marshal.SizeOf(typeof(OptList)), Conn = IntPtr.Zero, Count = opts.Length, Opts = arr };
    IntPtr lp = Marshal.AllocHGlobal(l.Size);
    Marshal.StructureToPtr(l, lp, false);
    int n = l.Size;
    bool ok = set ? InternetSetOptionW(IntPtr.Zero, PerConn, lp, n) : InternetQueryOptionW(IntPtr.Zero, PerConn, lp, ref n);
    result = new Opt[opts.Length];
    for (int i = 0; i < opts.Length; i++) result[i] = (Opt)Marshal.PtrToStructure(arr + i * os, typeof(Opt));
    Marshal.FreeHGlobal(lp);
    Marshal.FreeHGlobal(arr);
    return ok;
  }

  // Simdiki ayar: bayraklar (1 dogrudan, 2 elle proxy, 4 betik, 8 otomatik algila) ve betik adresi
  public static object[] Get() {
    Opt[] r;
    if (!Call(false, new[] { new Opt { Option = FlagsUI }, new Opt { Option = PacUrl } }, out r) &&
        !Call(false, new[] { new Opt { Option = Flags }, new Opt { Option = PacUrl } }, out r))
      throw new InvalidOperationException("Proxy ayari okunamadi: " + Marshal.GetLastWin32Error());
    string url = r[1].Value == IntPtr.Zero ? "" : Marshal.PtrToStringUni(r[1].Value);
    if (r[1].Value != IntPtr.Zero) GlobalFree(r[1].Value);
    return new object[] { r[0].Value.ToInt32(), url };
  }

  public static void Set(int flags, string url) {
    IntPtr u = string.IsNullOrEmpty(url) ? IntPtr.Zero : Marshal.StringToHGlobalUni(url);
    Opt[] r;
    // Asil ve UI bayraklari birlikte yazilir (yalnizca biri yazilinca Windows digerini eski birakabiliyor)
    bool ok = Call(true, new[] { new Opt { Option = FlagsUI, Value = new IntPtr(flags) }, new Opt { Option = Flags, Value = new IntPtr(flags) }, new Opt { Option = PacUrl, Value = u } }, out r) ||
              Call(true, new[] { new Opt { Option = Flags, Value = new IntPtr(flags) }, new Opt { Option = PacUrl, Value = u } }, out r);
    if (u != IntPtr.Zero) Marshal.FreeHGlobal(u);
    if (!ok) throw new InvalidOperationException("Proxy ayari yazilamadi: " + Marshal.GetLastWin32Error());
    InternetSetOptionW(IntPtr.Zero, 39, IntPtr.Zero, 0); // ayarlar degisti
    InternetSetOptionW(IntPtr.Zero, 37, IntPtr.Zero, 0); // yenile
  }
}
'@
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

# Windows'a "otomatik proxy betigi" adresini verir: Web modunda tarayicidaki tum siteler DPI proxy'sinden gecer.
# Adrese her seferinde farkli bir ?v= eklenir; tarayicilar betigi onbellekten degil yeniden indirir.
function Set-LocalPac {
  Use-LdProxy
  if (-not (Test-Path $pacBackup)) {
    $cur = [LdProxy]::Get()
    $flags = [int]$cur[0]; $old = [string]$cur[1]
    if ($old -like 'http://127.0.0.1:*') { $old = ''; $flags = $flags -band (-bnot 4) }
    New-Item -ItemType Directory -Force -Path $store | Out-Null
    ConvertTo-Json -InputObject @{ Value = $old; Flags = $flags } | Set-Content -Path $pacBackup -Encoding UTF8
  }
  $url = "${pacUrl}?v=$([DateTimeOffset]::UtcNow.ToUnixTimeSeconds())"
  # 1 = dogrudan, 4 = betik kullan. "Otomatik algila" (8) gecici kapatilir: once onu denemek tarayiciyi yavaslatir.
  Remove-LegacyPacValue  # once: sonradan silmek Windows'un yeni ayarindaki betik bayragini da kaldiriyor
  [LdProxy]::Set(5, $url)
  # Teshis: Windows'un simdi ne gordugunu geri oku
  $chk = [LdProxy]::Get()
  $on = (([int]$chk[0]) -band 4) -ne 0
  Write-Host "Tarayici icin proxy betigi ayarlandi: $url"
  Write-Host ("Windows proxy durumu: kurulum betigi " + $(if ($on) { 'ACIK' } else { 'KAPALI (ayar tutmadi)' }) + ", bayraklar=" + $chk[0] + ", adres=" + $chk[1])
  if (-not $on) { throw 'Windows proxy ayarini kabul etmedi' }  # basarili sayilmasin: arayuz durumu dogru gostersin
}

# Eski surumler yalnizca AutoConfigURL degerini yaziyordu; bize aitse kaldir.
function Remove-LegacyPacValue {
  $v = "$((Get-ItemProperty -Path $inet -Name AutoConfigURL -ErrorAction SilentlyContinue).AutoConfigURL)"
  if ($v -like 'http://127.0.0.1:*') { Remove-ItemProperty -Path $inet -Name AutoConfigURL -ErrorAction SilentlyContinue }
}

function Restore-LocalPac {
  if (-not (Test-Path $pacBackup)) { return }
  Use-LdProxy
  $b = Get-Content -Path $pacBackup -Raw | ConvertFrom-Json
  $old = [string]$b.Value
  if ($null -ne $b.Flags) {
    $f = [int]$b.Flags
    if (-not $f) { $f = 1 }
    [LdProxy]::Set($f, $old)
  } else {
    # Eski surumun yedegi: yalnizca betik adresini geri koy ya da kaldir
    $cur = [LdProxy]::Get()
    if ($old) { [LdProxy]::Set(([int]$cur[0]) -bor 4, $old) }
    else { [LdProxy]::Set((([int]$cur[0]) -band (-bnot 4)) -bor 1, '') }
    Remove-LegacyPacValue
    if ($old) { Set-ItemProperty -Path $inet -Name AutoConfigURL -Value $old }
  }
  Remove-LegacyPacValue
  Remove-Item -Path $pacBackup -ErrorAction SilentlyContinue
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
    # "." = butun adlar (Web modu): bilgisayarin tum DNS sorgulari LocalDNS'in guvenli DNS'ine gider
    $ns = if ($d -eq '.') { @('.') } else { @(".$d", $d) }
    Add-DnsClientNrptRule -Namespace $ns -NameServers '127.0.0.1' -Comment 'LocalDNS' | Out-Null
  }
  Clear-DnsClientCache
  if ($list -contains '.') { Write-Host "Butun DNS sorgulari LocalDNS'ten (guvenli DNS) geciyor." }
  else { Write-Host "Yalnizca su adresler LocalDNS'ten geciyor: $($list -join ', ')" }
}
function Remove-LocalNrpt([switch]$Quiet) {
  $rules = @(Get-DnsClientNrptRule -ErrorAction SilentlyContinue | Where-Object { $_.Comment -eq 'LocalDNS' })
  foreach ($r in $rules) { Remove-DnsClientNrptRule -Name $r.Name -Force }
  Remove-Item -Path $nrptMark -ErrorAction SilentlyContinue
  if ($rules.Count -and -not $Quiet) { Clear-DnsClientCache; Write-Host 'DNS yonlendirme kurallari kaldirildi.' }
}

function Restore-All { try { Remove-LocalNrpt } finally { try { Restore-LocalDns } finally { Restore-LocalPac } } }

if ($Action -eq 'nrpt') { Set-LocalNrpt; return }  # Discord: Discord adresleri, Web: "." (hepsi)
if ($Action -eq 'pac') { Set-LocalPac; return }    # Web modu: tarayici proxy betigi
if ($Action -eq 'web') { Set-LocalNrpt; Set-LocalPac; return }  # Web modu: ikisi tek PowerShell calismasinda
if ($Action -eq 'restore') { Restore-All; return }

throw "Bilinmeyen islem: $Action"
