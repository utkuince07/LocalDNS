//go:build !(windows && tauri)

package main

// Tauri penceresi gömülü değil (geliştirme derlemesi ya da Windows dışı): yerleşik WebView2 penceresi kullanılır.
var uiExe, uiExeSum string
