// Öğrenilenleri hatırla: hangi sitede hangi bölme yönteminin çalıştığı, hangi sitelerin adına (SNI) bakılarak
// engellendiği ve yöntemlerin genel başarı sayıları klasöre (ogrenilen.json) yazılır. Uygulama yeniden açılınca
// ilk bağlantılar yöntem aramadan, doğrudan çalışan yöntemle açılır. Dosyada yalnızca alan adı aileleri
// (ör. discord.com) ve yöntem adları vardır; bilgisayar ya da telefon dışına gönderilmez.
//
// Ağa göre: sağlayıcılar farklı filtreler kullanır (evdeki internetle telefonun mobil verisi gibi). Bilgiler,
// ağın DNS sunucularından türetilen kısa bir kimlikle (ağ profili) ayrı tutulur; ağ değişince o ağda öğrenilenler
// kullanılır, yeni sitelerde de önce o ağda en çok çalışan yöntem denenir. Kimlik yalnızca özettir, DNS adresleri
// dosyaya yazılmaz.
package main

import (
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"time"
)

const maxNetProfiles = 8

// netProfile: bir ağda öğrenilenler (o ağ şu an kullanılmıyorken saklanır)
type netProfile struct {
	Learned map[string]learnEntry `json:"learned"`
	SNI     map[string]int64      `json:"sni"`
	Wins    map[string]int        `json:"wins"`
	T       int64                 `json:"t"` // son kullanım (unix)
}

var (
	curNet      string                     // learnMu ile korunur: şu anki ağın kimliği ("" = bilinmiyor)
	netProfiles = map[string]*netProfile{} // learnMu ile korunur: diğer ağlar
)

// netID: ağın kimliği: DNS sunucularının sıralı listesinin özeti
func netID(servers []string) string {
	if len(servers) == 0 {
		return ""
	}
	l := append([]string(nil), servers...)
	sort.Strings(l)
	h := sha256.Sum256([]byte(strings.Join(l, ",")))
	return hex.EncodeToString(h[:6])
}

// switchNet: ağ değişti: şu anki bilgiler eski ağın profiline kaldırılır, yeni ağınkiler yüklenir.
// İlk kez tanınan ağ, önceden (ağsız) öğrenilenleri devralır.
func switchNet(id string) {
	if id == "" {
		return
	}
	loadLearnedOnce.Do(loadLearned) // dosya henüz okunmadıysa önce o
	learnMu.Lock()
	if id == curNet {
		learnMu.Unlock()
		return
	}
	prev := curNet
	curNet = id
	learnDirty = true
	if prev == "" {
		learnMu.Unlock()
		return // ilk tanınan ağ: bellektekiler bu ağındır
	}
	cut := time.Now().Add(-learnKeep).Unix()
	old := &netProfile{Learned: map[string]learnEntry{}, Wins: map[string]int{}, SNI: map[string]int64{}, T: time.Now().Unix()}
	for fam, m := range learned {
		if t := learnedAt[fam]; t >= cut {
			old.Learned[fam] = learnEntry{M: m, T: t}
		}
	}
	for m, w := range stratWins {
		old.Wins[m] = w
	}
	next := netProfiles[id]
	delete(netProfiles, id)
	learned, learnedAt, stratWins = map[string]string{}, map[string]int64{}, map[string]int{}
	n := 0
	if next != nil {
		for fam, e := range next.Learned {
			if e.T >= cut {
				learned[fam], learnedAt[fam] = e.M, e.T
				n++
			}
		}
		for m, w := range next.Wins {
			stratWins[m] = w
		}
	}
	learnMu.Unlock()

	sniBlockMu.Lock()
	for fam, t := range sniBlockFm {
		old.SNI[fam] = t.Unix()
	}
	sniBlockFm, sniDirty = map[string]time.Time{}, true
	if next != nil {
		for fam, t := range next.SNI {
			if t >= cut {
				sniBlockFm[fam] = time.Unix(t, 0)
			}
		}
	}
	sniBlockMu.Unlock()

	learnMu.Lock()
	netProfiles[prev] = old
	pruneProfiles()
	learnMu.Unlock()
	if n > 0 {
		applog(tr("[i] Ağ değişti: bu ağda %d sitede çalışan yöntem hatırlandı.", "[i] Network changed: working methods remembered for %d sites on this network."), n)
	} else {
		applog("%s", tr("[i] Ağ değişti: bu ağda yöntemler yeniden öğrenilecek.", "[i] Network changed: methods will be learned again on this network."))
	}
}

// pruneProfiles: learnMu tutulurken: eski ve fazla profiller silinir
func pruneProfiles() {
	cut := time.Now().Add(-learnKeep).Unix()
	for id, p := range netProfiles {
		if p == nil || p.T < cut {
			delete(netProfiles, id)
		}
	}
	for len(netProfiles) > maxNetProfiles-1 {
		oldest, ot := "", int64(1<<62)
		for id, p := range netProfiles {
			if p.T < ot {
				oldest, ot = id, p.T
			}
		}
		delete(netProfiles, oldest)
	}
}

const learnKeep = 7 * 24 * time.Hour // bu kadar süre kullanılmayan bilgi unutulur (engel kalkmış olabilir)

type learnEntry struct {
	M string `json:"m"` // yöntem
	T int64  `json:"t"` // son başarı (unix)
}

type learnFile struct {
	V       int                    `json:"v"` // 1: tek ağ; 2: ağ profilleriyle
	Learned map[string]learnEntry  `json:"learned"`
	SNI     map[string]int64       `json:"sni"`
	Wins    map[string]int         `json:"wins"`
	Net     string                 `json:"net,omitempty"`  // v2: yukarıdakilerin ait olduğu (son) ağ
	Nets    map[string]*netProfile `json:"nets,omitempty"` // v2: diğer ağlar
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
	if json.Unmarshal(b, &f) != nil || (f.V != 1 && f.V != 2) {
		return
	}
	known := map[string]bool{}
	for _, s := range strategies {
		known[s.id] = true
	}
	cut := time.Now().Add(-learnKeep).Unix()
	n := 0
	learnMu.Lock()
	if f.V == 2 && curNet == "" {
		curNet = f.Net
	}
	for id, p := range f.Nets {
		if p != nil && id != "" && id != curNet {
			netProfiles[id] = p
		}
	}
	pruneProfiles()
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
	f := learnFile{V: 2, Learned: map[string]learnEntry{}, SNI: map[string]int64{}, Wins: map[string]int{}, Nets: map[string]*netProfile{}}
	learnMu.Lock()
	dirty := learnDirty
	learnDirty = false
	f.Net = curNet
	for id, p := range netProfiles {
		f.Nets[id] = p
	}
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
	if os.WriteFile(p+".tmp", b, 0o600) == nil {
		_ = os.Rename(p+".tmp", p)
	}
}

// forgetLearned: Onarım ve "öğrenilenleri sıfırla" için
func forgetLearned() {
	learnMu.Lock()
	learned, learnedAt, stratWins = map[string]string{}, map[string]int64{}, map[string]int{}
	netProfiles = map[string]*netProfile{}
	learnDirty = false
	learnMu.Unlock()
	sniBlockMu.Lock()
	sniBlockFm, sniDirty = map[string]time.Time{}, false
	sniBlockMu.Unlock()
	_ = os.Remove(learnFilePath())
}
