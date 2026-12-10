# Windows'ta LocalDNS.exe'yi açar, bellek kullanımını ölçer (Görev Yöneticisi'ndeki "Bellek" = özel çalışma kümesi).
# -MaxMB aşılırsa başarısız olur. -Shots verilirse pencere görüntülerini bu klasöre kaydeder.
param([int]$MaxMB = 20, [string]$Shots = "")
$ErrorActionPreference = "Stop"
Add-Type -AssemblyName System.Drawing
Add-Type @"
using System; using System.Runtime.InteropServices;
public static class W {
  [DllImport("user32.dll", CharSet=CharSet.Unicode)] public static extern IntPtr FindWindow(string c, string t);
  [DllImport("user32.dll")] public static extern bool PrintWindow(IntPtr h, IntPtr dc, uint f);
  [DllImport("user32.dll")] public static extern bool GetClientRect(IntPtr h, out RECT r);
  [DllImport("user32.dll")] public static extern bool ClientToScreen(IntPtr h, ref POINT p);
  [DllImport("user32.dll")] public static extern bool SetCursorPos(int x, int y);
  [DllImport("user32.dll")] public static extern void mouse_event(uint f, int x, int y, int d, IntPtr e);
  [DllImport("user32.dll")] public static extern bool SetForegroundWindow(IntPtr h);
  [DllImport("user32.dll")] public static extern bool PostMessage(IntPtr h, uint m, IntPtr w, IntPtr l);
  [DllImport("user32.dll")] public static extern uint GetDpiForWindow(IntPtr h);
  public struct RECT { public int L, T, R, B; } public struct POINT { public int X, Y; }
}
"@
function MemMB {
  $p = Get-Process LocalDNS
  $priv = (Get-Counter "\Process(LocalDNS)\Working Set - Private").CounterSamples[0].CookedValue
  "{0:N1} MB (özel çalışma kümesi) · çalışma kümesi {1:N1} MB · özel bayt {2:N1} MB" -f ($priv/1MB), ($p.WorkingSet64/1MB), ($p.PrivateMemorySize64/1MB)
  return $priv/1MB
}
function Shot($h, $name) {
  if (-not $Shots) { return }
  $r = New-Object W+RECT; [W]::GetClientRect($h, [ref]$r) | Out-Null
  $bmp = New-Object System.Drawing.Bitmap ($r.R), ($r.B)
  $g = [System.Drawing.Graphics]::FromImage($bmp); $dc = $g.GetHdc()
  [W]::PrintWindow($h, $dc, 3) | Out-Null   # PW_CLIENTONLY | PW_RENDERFULLCONTENT
  $g.ReleaseHdc($dc); $g.Dispose()
  $bmp.Save((Join-Path $Shots "$name.png")); $bmp.Dispose()
}
function Click($h, $x, $y) {
  $s = [W]::GetDpiForWindow($h) / 96.0
  $p = New-Object W+POINT; $p.X = [int]($x*$s); $p.Y = [int]($y*$s)
  [W]::ClientToScreen($h, [ref]$p) | Out-Null
  [W]::SetForegroundWindow($h) | Out-Null
  [W]::SetCursorPos($p.X, $p.Y) | Out-Null; Start-Sleep -Milliseconds 150
  [W]::mouse_event(2, 0, 0, 0, [IntPtr]::Zero); [W]::mouse_event(4, 0, 0, 0, [IntPtr]::Zero)
  Start-Sleep -Milliseconds 700
}
function Wheel($h, $x, $y, $d) {
  $s = [W]::GetDpiForWindow($h) / 96.0
  $p = New-Object W+POINT; $p.X = [int]($x*$s); $p.Y = [int]($y*$s)
  [W]::ClientToScreen($h, [ref]$p) | Out-Null
  [W]::SetCursorPos($p.X, $p.Y) | Out-Null; Start-Sleep -Milliseconds 100
  [W]::mouse_event(0x800, 0, 0, $d, [IntPtr]::Zero); Start-Sleep -Milliseconds 600
}
if ($Shots) { New-Item -ItemType Directory -Force $Shots | Out-Null }

Start-Process .\LocalDNS.exe
Start-Sleep 8
$h = [W]::FindWindow("LocalDNSWindow", "LocalDNS")
if ($h -eq [IntPtr]::Zero) { throw "Pencere bulunamadı" }
$m = @{}
Shot $h "1-ana"; $m.acik = MemMB; Write-Host "Açılışta: $($m.acik)"
Click $h 190 79; Shot $h "2-ayarlar"
Wheel $h 190 400 -600; Shot $h "3-ayarlar-asagi"
Wheel $h 190 400 -1200; Shot $h "4-ayarlar-en-asagi"
Click $h 302 79; Start-Sleep 1; Shot $h "5-loglar"
Click $h 74 79
Invoke-RestMethod -Method Post -Uri http://127.0.0.1:8053/api/start -Headers @{ "x-localdns" = "1" } -ContentType "application/json" -Body '{"mode":"discord"}' | Out-Null
Start-Sleep 12
Shot $h "6-bagli"; $m.bagli = MemMB; Write-Host "Bağlıyken: $($m.bagli)"
Click $h 302 79; Start-Sleep 1; Shot $h "7-loglar-bagli"; Click $h 74 79
1..20 | ForEach-Object { try { Resolve-DnsName discord.com -Type A -DnsOnly | Out-Null } catch {} }
Start-Sleep 3; $m.yuk = MemMB; Write-Host "DNS sorgularından sonra: $($m.yuk)"
[W]::PostMessage($h, 0x10, [IntPtr]::Zero, [IntPtr]::Zero) | Out-Null   # kapat = tepsiye gizle
Start-Sleep 6; $m.tepsi = MemMB; Write-Host "Tepsideyken: $($m.tepsi)"
Invoke-RestMethod -Method Post -Uri http://127.0.0.1:8053/api/quit -Headers @{ "x-localdns" = "1" } -ContentType "application/json" -Body '{}' | Out-Null
Start-Sleep 4
if (Get-Process LocalDNS -ErrorAction SilentlyContinue) { Stop-Process -Name LocalDNS -Force; throw "Çıkış çalışmadı" }
$worst = ($m.Values | Measure-Object -Maximum).Maximum
Write-Host ("En yüksek: {0:N1} MB (sınır {1} MB)" -f $worst, $MaxMB)
if ($worst -gt $MaxMB) { throw "Bellek sınırı aşıldı" }
