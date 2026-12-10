//go:build windows && tauri

package main

import _ "embed"

// Tauri penceresi (desktop/ klasöründen derlenir; build.sh uiapp/ altına koyar)
//
//go:embed uiapp/LocalDNS-UI.exe
var uiExe []byte
