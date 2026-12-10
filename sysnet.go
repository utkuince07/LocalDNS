package main

import (
	"crypto/rand"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"sync/atomic"
)

// Sistem ayarları (DNS yönlendirmesi ve tarayıcı proxy betiği) Windows'ta artık doğrudan Go'dan yazılır:
// her bağlan/kes için PowerShell başlatmak (modül yükleme, C# derleme) saniyeler sürüyordu.
// PowerShell yalnızca yedek yol olarak ve eski sürümlerden kalan ayarları geri almak için kullanılır.

const (
	nrptComment      = "LocalDNS"
	nrptMaxPerRule   = 50   // Windows bir NRPT kuralında en fazla 50 ad alanı kabul eder
	nrptMarkerPrefix = "v2" // yeni (Go) biçimdeki işaret dosyası; yoksa kurallar PowerShell ile kurulmuştur
)

// nrptNames: NRPT kuralına yazılacak ad alanları. "." bütün adlar demektir (Web modu);
// diğerleri hem kendisi hem alt alan adlarıyla eşleşsin diye iki biçimde yazılır.
func nrptNames(domains []string) []string {
	var out []string
	seen := map[string]bool{}
	add := func(s string) {
		if !seen[s] {
			seen[s] = true
			out = append(out, s)
		}
	}
	for _, d := range domains {
		d = strings.ToLower(strings.TrimSpace(d))
		if d == "." {
			add(".")
			continue
		}
		if d = strings.Trim(d, "."); d == "" {
			continue
		}
		add("." + d)
		add(d)
	}
	return out
}

func chunkNames(names []string, n int) [][]string {
	var out [][]string
	for len(names) > n {
		out = append(out, names[:n])
		names = names[n:]
	}
	if len(names) > 0 {
		out = append(out, names)
	}
	return out
}

// ---------- NRPT öz-denetimi ----------
// Kurallar yazıldıktan sonra Windows'un DNS istemcisine rastgele bir ad sorulur. Soru bizim DNS
// sunucumuza ulaşırsa (cevap 127.0.0.2) yönlendirme gerçekten çalışıyordur.
var (
	checkName atomic.Value // string
	checkHits atomic.Int64
)

func newCheckName(domains []string) string {
	base := "discord.com"
	if len(domains) > 0 && domains[0] != "." {
		base = strings.Trim(strings.ToLower(domains[0]), ".")
	}
	var b [6]byte
	_, _ = rand.Read(b[:])
	n := "localdns-check-" + hex.EncodeToString(b[:]) + "." + base
	checkName.Store(n)
	return n
}

func isCheckName(name string) bool {
	n, _ := checkName.Load().(string)
	return n != "" && name == n
}

// ---------- Tarayıcı proxy betiği (PAC) yedeği ----------
// Biçim PowerShell sürümüyle aynıdır: {"Value": eski betik adresi, "Flags": eski bayraklar}
type pacBackup struct {
	Value string
	Flags *int `json:",omitempty"`
}

func pacBackupPath() string { return filepath.Join(secureDir(), "pac-backup.json") }
func nrptMarkPath() string  { return filepath.Join(secureDir(), "nrpt-active") }
func dnsBackupPath() string { return filepath.Join(secureDir(), "dns-backup.json") }

func readPacBackup() (*pacBackup, error) {
	b, err := os.ReadFile(pacBackupPath())
	if err != nil {
		return nil, err
	}
	b = []byte(strings.TrimPrefix(string(b), "\ufeff")) // PowerShell 5 UTF-8'i BOM ile yazar
	var p pacBackup
	if err := json.Unmarshal(b, &p); err != nil {
		return nil, err
	}
	return &p, nil
}

func writePacBackup(p pacBackup) error {
	if err := os.MkdirAll(secureDir(), 0o755); err != nil {
		return err
	}
	b, _ := json.Marshal(p)
	return os.WriteFile(pacBackupPath(), b, 0o644)
}

func isOurPac(url string) bool { return strings.HasPrefix(strings.ToLower(url), "http://127.0.0.1:") }

func pacURL(v int64) string { return fmt.Sprintf("http://127.0.0.1:%d/proxy.pac?v=%d", *uiPort, v) }

// legacyRules: işaret dosyası eski (PowerShell) biçimdeyse ya da eski sürümün DNS yedeği duruyorsa
// geri alma PowerShell ile de yapılmalıdır.
func legacyRules() bool {
	if _, err := os.Stat(dnsBackupPath()); err == nil {
		return true
	}
	b, err := os.ReadFile(nrptMarkPath())
	return err == nil && !strings.HasPrefix(string(b), nrptMarkerPrefix)
}
