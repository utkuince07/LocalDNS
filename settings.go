// Ayarları dışa / içe aktarma: Windows ve Android aynı dosya biçimini kullanır. Bir platformda olmayan
// ayarlar (ör. Android'deki uygulama listesi, Windows'taki ses düzeltmesi) diğerinde yok sayılır.
package main

import (
	"encoding/json"
	"errors"
	"os"
	"path/filepath"
	"strings"
	"time"
)

type settingsFile struct {
	App         string   `json:"app"`
	Format      int      `json:"format"`
	Mode        string   `json:"mode,omitempty"`
	DNS         []string `json:"dns,omitempty"`
	DNSCustom   string   `json:"dnsCustom,omitempty"`
	DNSAuto     *bool    `json:"dnsAuto,omitempty"`
	AdBlock     *bool    `json:"adBlock,omitempty"`
	AdLevel     string   `json:"adLevel,omitempty"`
	AdAllow     []string `json:"adAllow,omitempty"`
	Threat      *bool    `json:"threat,omitempty"`
	AutoStart   *bool    `json:"autoStart,omitempty"`
	AutoConnect *bool    `json:"autoConnect,omitempty"`
	Notify      *bool    `json:"notify,omitempty"`
	Game        *bool    `json:"game,omitempty"`   // masaüstü: oyun modu
	Hotkey      *bool    `json:"hotkey,omitempty"` // Windows: Ctrl+Alt+D
	Theme       string   `json:"theme,omitempty"`
	Lang        string   `json:"lang,omitempty"`
	IconColor   string   `json:"iconColor,omitempty"` // Windows: görev çubuğu simgesinin rengi
	Apps        []string `json:"apps,omitempty"`      // Android: seçili uygulamalar
}

func bp(b bool) *bool { return &b }

func exportSettings() settingsFile {
	cfgMu.Lock()
	defer cfgMu.Unlock()
	return settingsFile{App: "LocalDNS", Format: 1, Mode: cfg.Mode, DNS: cfg.DNS, DNSCustom: cfg.DNSCustom,
		DNSAuto: bp(cfg.DNSAuto), AdBlock: bp(cfg.AdBlock), AdLevel: cfg.AdLevel, AdAllow: cfg.AdAllow,
		Threat:    bp(cfg.Threat),
		AutoStart: bp(cfg.AutoStart), AutoConnect: bp(cfg.AutoConnect), Notify: bp(!cfg.NoNotify), Hotkey: bp(cfg.Hotkey), Game: bp(cfg.GameMode),
		Theme: cfg.Theme, Lang: cfg.Lang, IconColor: cfg.IconColor}
}

func parseSettings(b []byte) (settingsFile, error) {
	var s settingsFile
	if err := json.Unmarshal(b, &s); err != nil || s.App != "LocalDNS" {
		return s, errors.New(tr("Bu bir LocalDNS ayar dosyası değil.", "This is not a LocalDNS settings file."))
	}
	return s, nil
}

func validTheme(t string) bool { return t == "dark" || t == "light" || t == "system" }

// Görev çubuğu simgesi renkleri (arayüzdeki vurgu renkleriyle aynı adlar)
func validIconColor(c string) bool {
	switch c {
	case "blue", "teal", "violet", "orange", "pink":
		return true
	}
	return isHexColor(c)
}

// isHexColor: paletten seçilen özel renk, "#rrggbb"
func isHexColor(c string) bool {
	if len(c) != 7 || c[0] != '#' {
		return false
	}
	for _, r := range c[1:] {
		if !(r >= '0' && r <= '9' || r >= 'a' && r <= 'f' || r >= 'A' && r <= 'F') {
			return false
		}
	}
	return true
}

// normIconColor: mavi asıl simgedir, ayar dosyasına yazılmaz
func normIconColor(c string) string {
	if c == "blue" {
		return ""
	}
	return strings.ToLower(c)
}

func iconColorOr(c string) string {
	if validIconColor(c) {
		return strings.ToLower(c)
	}
	return "blue"
}
func validLang(l string) bool {
	for _, c := range uiLangs {
		if c == l {
			return true
		}
	}
	return false
}

// exportPath: Windows'ta İndirilenler klasörü (yoksa LocalDNS klasörü)
func exportPath() string {
	name := "LocalDNS-ayarlar-" + time.Now().Format("2006-01-02") + ".json"
	if d := downloadsDir(); d != "" {
		return filepath.Join(d, name)
	}
	return filepath.Join(dataDir, name)
}

func writeExport() (string, error) {
	b, _ := json.MarshalIndent(exportSettings(), "", "  ")
	p := exportPath()
	return p, os.WriteFile(p, b, 0o644)
}

// importSettings: dosyadaki ayarları uygular (bağlıysa gerekenler yeniden kurulur)
func (e *Engine) importSettings(s settingsFile) error {
	if s.DNS != nil || s.DNSCustom != "" {
		ids, cu, err := setDNSServers(s.DNS, s.DNSCustom)
		if err != nil {
			ids, cu, _ = setDNSServers(s.DNS, "")
		}
		cfgMu.Lock()
		cfg.DNS, cfg.DNSCustom = ids, cu
		cfgMu.Unlock()
	}
	cfgMu.Lock()
	if s.DNSAuto != nil {
		cfg.DNSAuto = *s.DNSAuto
	}
	if s.AutoConnect != nil {
		cfg.AutoConnect = *s.AutoConnect
	}
	if s.Notify != nil {
		cfg.NoNotify = !*s.Notify
	}
	if s.Game != nil && gameSupported {
		cfg.GameMode = *s.Game
	}
	if validTheme(s.Theme) {
		cfg.Theme = s.Theme
	}
	if validLang(s.Lang) {
		cfg.Lang = s.Lang
	}
	if validIconColor(s.IconColor) {
		cfg.IconColor = normIconColor(s.IconColor)
	}
	ad, lvl, allow := cfg.AdBlock, cfg.AdLevel, cfg.AdAllow
	thr := cfg.Threat
	autoStart := cfg.AutoStart
	game := cfg.GameMode
	cfgMu.Unlock()
	saveConfig()
	if gameSupported {
		setGameMode(game, true)
	}
	if s.AdBlock != nil {
		ad = *s.AdBlock
	}
	if s.AdLevel != "" {
		lvl = s.AdLevel
	}
	if s.AdAllow != nil {
		allow = s.AdAllow
	}
	e.SetAdblock(ad, lvl, allow)
	if s.Threat != nil && *s.Threat != thr {
		e.SetThreat(*s.Threat)
	}
	if s.AutoStart != nil && *s.AutoStart != autoStart && autostartSupported() {
		if err := setAutostart(*s.AutoStart); err != nil {
			return err
		}
		cfgMu.Lock()
		cfg.AutoStart = *s.AutoStart
		cfgMu.Unlock()
		saveConfig()
	}
	if s.Hotkey != nil && isWindows {
		cfgMu.Lock()
		was := cfg.Hotkey
		cfgMu.Unlock()
		if *s.Hotkey != was {
			if err := setHotkey(*s.Hotkey); err != nil {
				applog("[!] %v", err)
			} else {
				cfgMu.Lock()
				cfg.Hotkey = *s.Hotkey
				cfgMu.Unlock()
				saveConfig()
			}
		}
	}
	applog("%s", tr("[OK] Ayarlar içe aktarıldı.", "[OK] Settings imported."))
	return nil
}
