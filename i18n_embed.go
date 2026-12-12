//go:build !android && !androidlinux

package main

import "embed"

// Arayüz çevirileri (Türkçe metin -> dil); Windows penceresine /i18n/<kod>.js olarak sunulur.
// Telefonda gerekmez: app.html çevirileri APK'nın içinden (assets/i18n) yükler.
//
//go:embed i18n/*.json
var i18nFS embed.FS
