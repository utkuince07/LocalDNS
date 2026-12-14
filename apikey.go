// Yerel API'nin oturum anahtarı. LocalDNS yönetici (root) olarak çalışır; arayüzü 127.0.0.1'de dinler.
// Host denetimi ve özel başlık web sitelerini durdurur, ama aynı bilgisayardaki yetkisiz bir program (ya da
// başka bir kullanıcı) da bu adrese istek atabilir. Anahtar her açılışta rastgele üretilir ve yalnızca
// pencereye verilir: Tauri penceresine ortam değişkeniyle, yerleşik pencereye betikle, tarayıcıya adresin
// "#k=" kısmıyla (bu kısım sunucuya, kayıtlara ve Referer'a gitmez). Linux / macOS'ta ikinci "sudo localdns"
// anahtarı yalnızca root'un okuyabildiği dosyadan alır.
package main

import (
	"crypto/rand"
	"crypto/subtle"
	"encoding/hex"
	"net/http"
	"os"
	"path/filepath"
	"strings"
)

var apiKey = newAPIKey()

func newAPIKey() string {
	b := make([]byte, 32)
	if _, err := rand.Read(b); err != nil {
		panic("rastgele anahtar üretilemedi: " + err.Error())
	}
	return hex.EncodeToString(b)
}

// keyOK: istek bu oturumun anahtarını taşıyor mu (sabit süreli karşılaştırma)
func keyOK(r *http.Request) bool {
	k := r.Header.Get("x-localdns")
	return len(k) == len(apiKey) && subtle.ConstantTimeCompare([]byte(k), []byte(apiKey)) == 1
}

// openAPIPath: anahtarsız açık yollar. ping yalnızca "LocalDNS çalışıyor mu" der; show yalnızca pencereyi öne getirir.
func openAPIPath(p string) bool { return p == "/api/ping" || p == "/api/show" }

func needsKey(p string) bool { return strings.HasPrefix(p, "/api/") && !openAPIPath(p) }

// uiURLWithKey: tarayıcıda açılacak arayüz adresi (anahtar adresin # kısmında)
func uiURLWithKey(base string) string { return base + "#k=" + apiKey }

func keyFile() string { return filepath.Join(secureDir(), "ui.key") }

// writeKeyFile: Linux / macOS: ikinci "sudo localdns" çalışan arayüzü açabilsin diye anahtar root'a özel dosyaya
func writeKeyFile() {
	d := secureDir()
	if err := os.MkdirAll(d, 0o700); err != nil {
		return
	}
	_ = os.Chmod(d, 0o700)
	f := keyFile()
	_ = os.Remove(f) // eski dosya başka izinlerle ya da bağlantı (symlink) olarak bırakılmışsa
	if fh, err := os.OpenFile(f, os.O_WRONLY|os.O_CREATE|os.O_EXCL, 0o600); err == nil {
		_, _ = fh.WriteString(apiKey)
		fh.Close()
	}
}

// readKeyFile: çalışan LocalDNS'in anahtarı (yalnızca root okuyabilir; okunamazsa "")
func readKeyFile() string {
	b, err := os.ReadFile(keyFile())
	if err != nil {
		return ""
	}
	k := strings.TrimSpace(string(b))
	if len(k) != 64 {
		return ""
	}
	if _, err := hex.DecodeString(k); err != nil {
		return ""
	}
	return k
}
