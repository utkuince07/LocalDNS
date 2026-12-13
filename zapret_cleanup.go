// Eski sürümlerden kalan zapret'in temizliği. LocalDNS artık zapret (WinDivert) kullanmıyor: Discord sesi
// güvenli DNS ile bulunan sunucuya doğrudan gider. Eski sürümler zapret'i indirip istenirse Windows Defender
// istisnasına eklemişti; açılışta bunlar bir kez kaldırılır.
package main

import (
	"os"
	"path/filepath"
	"strings"
	"time"
)

func zapretHome() string { return filepath.Join(secureDir(), "zapret") }

// Daha eski sürümlerin kullandığı, kullanıcının yazabildiği klasör
func oldZapretDir() string { return filepath.Join(dataDir, "zapret") }

// removeOldZapret: kalan zapret klasörlerini, çalışan winws'i ve Defender istisnalarını kaldırır (yönetici gerekir)
func removeOldZapret() {
	var dirs []string
	for _, d := range []string{zapretHome(), oldZapretDir()} {
		if _, err := os.Stat(d); err == nil {
			dirs = append(dirs, d)
		}
	}
	if len(dirs) == 0 {
		return
	}
	applog("[i] Eski sürümden kalan zapret kaldırılıyor…")
	if isWindows {
		var conds []string
		for _, d := range dirs {
			conds = append(conds, "$_.Path -like "+psQuote(d+`\*`))
		}
		_ = psCommand("Get-Process winws -ErrorAction SilentlyContinue | Where-Object { " + strings.Join(conds, " -or ") + " } | Stop-Process -Force").Run()
		runHidden("sc", "stop", "WinDivert") // takılı kalmış sürücüyü bırak (yoksa zararsız)
		for _, d := range dirs {
			_ = psCommand("Remove-MpPreference -ExclusionPath " + psQuote(d) + " -ErrorAction SilentlyContinue").Run()
		}
		time.Sleep(500 * time.Millisecond)
	}
	for _, d := range dirs {
		if err := os.RemoveAll(d); err != nil {
			applog("[!] zapret klasörü silinemedi (bir sonraki açılışta yeniden denenecek): %v", err)
		}
	}
}
