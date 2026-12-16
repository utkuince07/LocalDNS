# Store paketini Store'a göndermeden önce bu bilgisayarda denemek için.
# 1) Ayarlar > Sistem > Geliştiriciler için > Geliştirici Modu'nu aç.
# 2) Bu klasörde (layout-x64 ya da ARM'de layout-arm64) PowerShell'i aç ve çalıştır:
#      powershell -ExecutionPolicy Bypass -File ..\Dene.ps1
# Kaldırmak için: Ayarlar > Uygulamalar > LocalDNS > Kaldır.
$ErrorActionPreference = 'Stop'
$dir = Get-Location
if (-not (Test-Path "$dir\AppxManifest.xml")) { throw 'Bu komutu layout-x64 ya da layout-arm64 klasöründe çalıştır.' }
Add-AppxPackage -Register "$dir\AppxManifest.xml"
Write-Host 'LocalDNS (Store paketi) kuruldu. Başlat menüsünden aç, bağlan ve Discord''u dene.'
