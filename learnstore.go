// Öğrenilenleri hatırla: hangi sitede hangi bölme yönteminin çalıştığı, hangi sitelerin adına (SNI) bakılarak
// engellendiği ve yöntemlerin genel başarı sayıları klasöre (ogrenilen.json) yazılır. Uygulama yeniden açılınca
// ilk bağlantılar yöntem aramadan, doğrudan çalışan yöntemle açılır. Dosyada yalnızca alan adı aileleri
// (ör. discord.com) ve yöntem adları vardır; bilgisayar ya da telefon dışına gönderilmez.
package main

import (
	"encoding/json"
	"os"
	"path/filepath"
	"time"
)

const learnKeep = 7 * 24 * time.Hour // bu kadar süre kullanılmayan bilgi unutulur (engel kalkmış olabilir)

type learnEntry struct {
	M string `json:"m"` // yöntem
	T int64  `json:"t"` // son başarı (unix)
}

type learnFile struct {
	V       int                   `json:"v"`
	Learned map[string]learnEntry `json:"learned"`
	SNI     map[string]int64      `json:"sni"`
	Wins    map[string]int        `json:"wins"`
}

var (
	learnedAt  = map[string]int64{} // learnMu ile korunur: aile -> son başarı
	learnDirty bool                 // learnMu ile korunur
)

func learnFilePath() string { return filepath.Join(dataDir, "ogrenilen.json") }

// noteLearned: learnMu tutulurken çağrılır
func noteLearned(fam, mode string) {
	if learned[fam] != mode {
		learnDirty = true
	}
	learned[fam] = mode
	now := time.Now().Unix()
	if now-learnedAt[fam] > 3600 { // saatte bir güncellemek yeter; her bağlantıda diske yazılmasın
		learnDirty = true
	}
	learnedAt[fam] = now
	stratWins[mode]++
}

func loadLearned() {
	b, err := os.ReadFile(learnFilePath())
	if err != nil {
		return
	}
	var f learnFile
	if json.Unmarshal(b, &f) != nil || f.V != 1 {
		return
	}
	known := map[string]bool{}
	for _, s := range strategies {
		known[s.id] = true
	}
	cut := time.Now().Add(-learnKeep).Unix()
	n := 0
	learnMu.Lock()
	for fam, e := range f.Learned {
		if e.T >= cut && known[e.M] && fam != "" {
			learned[fam], learnedAt[fam] = e.M, e.T
			n++
		}
	}
	for m, w := range f.Wins {
		if known[m] && w > 0 {
			stratWins[m] = min(w, 1000) // eski başarılar yeni öğrenmeyi bastırmasın
		}
	}
	learnMu.Unlock()
	sniBlockMu.Lock()
	for fam, t := range f.SNI {
		if t >= cut && fam != "" {
			sniBlockFm[fam] = time.Unix(t, 0)
		}
	}
	sniBlockMu.Unlock()
	if n > 0 {
		applog("[i] %d sitede çalışan yöntem hatırlandı.", n)
	}
}

func saveLearned() {
	f := learnFile{V: 1, Learned: map[string]learnEntry{}, SNI: map[string]int64{}, Wins: map[string]int{}}
	learnMu.Lock()
	dirty := learnDirty
	learnDirty = false
	cut := time.Now().Add(-learnKeep).Unix()
	for fam, m := range learned {
		if t := learnedAt[fam]; t >= cut {
			f.Learned[fam] = learnEntry{M: m, T: t}
		}
	}
	for m, w := range stratWins {
		f.Wins[m] = w
	}
	learnMu.Unlock()
	sniBlockMu.Lock()
	if sniDirty {
		dirty, sniDirty = true, false
	}
	for fam, t := range sniBlockFm {
		f.SNI[fam] = t.Unix()
	}
	sniBlockMu.Unlock()
	if !dirty {
		return
	}
	b, _ := json.Marshal(f)
	p := learnFilePath()
	if os.WriteFile(p+".tmp", b, 0o644) == nil {
		_ = os.Rename(p+".tmp", p)
	}
}

// forgetLearned: Onarım ve "öğrenilenleri sıfırla" için
func forgetLearned() {
	learnMu.Lock()
	learned, learnedAt, stratWins = map[string]string{}, map[string]int64{}, map[string]int{}
	learnDirty = false
	learnMu.Unlock()
	sniBlockMu.Lock()
	sniBlockFm, sniDirty = map[string]time.Time{}, false
	sniBlockMu.Unlock()
	_ = os.Remove(learnFilePath())
}
