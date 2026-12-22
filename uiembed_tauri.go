//go:build windows && tauri

package main

import _ "embed"

// Tauri penceresi (desktop/ klasöründen derlenir; build.sh uiapp/ altına koyar).
//
// string olarak gömülür: salt okunur bölümde durur. []byte olsaydı yazılabilir bölüme konur ve Windows dosyanın
// tamamını programın kendi belleği (özel bellek) sayardı. Özeti (SHA-256) de build.sh hesaplayıp yanına koyar:
// açılışta birkaç MB'lık dosyanın tamamını okuyup belleğe çekmeye gerek kalmaz.
//
//go:embed uiapp/LocalDNS-UI.exe
var uiExe string

//go:embed uiapp/LocalDNS-UI.exe.sha256
var uiExeSum string
