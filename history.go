// İstatistik: gün gün DNS sorgusu, engellenen reklam ve zararlı site, tünelden açılan bağlantı sayısı ve en çok
// engellenen / tünelden açılan adresler. Bağlıyken sayaçlardan toplanır ve klasöre (istatistik.json) yazılır;
// bilgisayar ya da telefon dışına hiçbir yere gönderilmez.
package main

import (
	"context"
	"encoding/json"
	"os"
	"path/filepath"
	"sort"
	"sync"
	"time"
)

type dayStat struct {
	Date    string `json:"date"` // 2006-01-02 (yerel saat)
	Queries int64  `json:"queries"`
	Ads     int64  `json:"ads"`
	Threats int64  `json:"threats"`
	Tunnels int64  `json:"tunnels"`
}

type histData struct {
	Since      string           `json:"since,omitempty"`
	Days       []dayStat        `json:"days"`
	TopAds     map[string]int64 `json:"topAds"`
	TopThreats map[string]int64 `json:"topThreats"`
	TopTunnels map[string]int64 `json:"topTunnels"`
}

const (
	histDays = 30  // saklanan gün sayısı
	histTop  = 300 // her listede saklanan en çok ad
)

var (
	histMu    sync.Mutex
	hist      histData
	histDirty bool
	histLast  [4]int64 // son toplamadaki sayaçlar: sorgu, reklam, zararlı, tünel
	histInit  bool
)

func histFile() string { return filepath.Join(dataDir, "istatistik.json") }

func loadHistory() {
	histMu.Lock()
	defer histMu.Unlock()
	hist = histData{}
	if b, err := os.ReadFile(histFile()); err == nil {
		_ = json.Unmarshal(b, &hist)
	}
	fixHist()
	loadLearnedOnce.Do(loadLearned)
}

var loadLearnedOnce sync.Once

func fixHist() {
	if hist.TopAds == nil {
		hist.TopAds = map[string]int64{}
	}
	if hist.TopThreats == nil {
		hist.TopThreats = map[string]int64{}
	}
	if hist.TopTunnels == nil {
		hist.TopTunnels = map[string]int64{}
	}
	if hist.Since == "" {
		hist.Since = time.Now().Format("2006-01-02")
	}
}

// today: bugünün kaydı (yoksa eklenir, 30 günden eskiler atılır). histMu tutulurken çağrılır.
func today() *dayStat {
	d := time.Now().Format("2006-01-02")
	if n := len(hist.Days); n == 0 || hist.Days[n-1].Date != d {
		hist.Days = append(hist.Days, dayStat{Date: d})
		if len(hist.Days) > histDays {
			hist.Days = hist.Days[len(hist.Days)-histDays:]
		}
	}
	return &hist.Days[len(hist.Days)-1]
}

func bump(m map[string]int64, name string) {
	m[name]++
	if len(m) > histTop*2 { // en az görülenleri at
		type kv struct {
			k string
			v int64
		}
		var all []kv
		for k, v := range m {
			all = append(all, kv{k, v})
		}
		sort.Slice(all, func(i, j int) bool { return all[i].v > all[j].v })
		for _, x := range all[histTop:] {
			delete(m, x.k)
		}
	}
}

// noteBlocked: engellenen adın sitesi (ör. ads.ornek.com -> ornek.com) listeye işlenir
func noteBlocked(f *filter, name string) {
	histMu.Lock()
	fixHist()
	if f == thrF {
		bump(hist.TopThreats, family(name))
	} else {
		bump(hist.TopAds, family(name))
	}
	histDirty = true
	histMu.Unlock()
}

func noteTunnel(name string) {
	histMu.Lock()
	fixHist()
	bump(hist.TopTunnels, family(name))
	histDirty = true
	histMu.Unlock()
}

// collectHistory: sayaçlardaki artışı bugüne ekler
func collectHistory() {
	now := [4]int64{stats.total.Load(), adF.blocks.Load(), thrF.blocks.Load(), stats.tunnels.Load()}
	histMu.Lock()
	defer histMu.Unlock()
	fixHist()
	if !histInit {
		histInit, histLast = true, [4]int64{}
	}
	var d [4]int64
	for i := range now {
		d[i] = now[i] - histLast[i]
		if d[i] < 0 { // sayaç sıfırlandı
			d[i] = now[i]
		}
	}
	histLast = now
	if d == ([4]int64{}) {
		return
	}
	t := today()
	t.Queries += d[0]
	t.Ads += d[1]
	t.Threats += d[2]
	t.Tunnels += d[3]
	histDirty = true
}

func saveHistory() {
	saveLearned()
	collectHistory()
	histMu.Lock()
	if !histDirty {
		histMu.Unlock()
		return
	}
	b, _ := json.Marshal(hist)
	histDirty = false
	histMu.Unlock()
	f := histFile()
	if os.WriteFile(f+".tmp", b, 0o644) == nil {
		_ = os.Rename(f+".tmp", f)
	}
}

func resetHistory() {
	histMu.Lock()
	hist = histData{}
	fixHist()
	histLast = [4]int64{stats.total.Load(), adF.blocks.Load(), thrF.blocks.Load(), stats.tunnels.Load()}
	histInit, histDirty = true, true
	histMu.Unlock()
	saveHistory()
}

// historyView: arayüz için: son 30 gün ve her listenin en çok görülen 10 adı
func historyView() map[string]any {
	collectHistory()
	histMu.Lock()
	defer histMu.Unlock()
	top := func(m map[string]int64) [][2]any {
		type kv struct {
			k string
			v int64
		}
		var all []kv
		for k, v := range m {
			all = append(all, kv{k, v})
		}
		sort.Slice(all, func(i, j int) bool { return all[i].v > all[j].v || all[i].v == all[j].v && all[i].k < all[j].k })
		out := [][2]any{}
		for i := 0; i < len(all) && i < 10; i++ {
			out = append(out, [2]any{all[i].k, all[i].v})
		}
		return out
	}
	return map[string]any{"since": hist.Since, "days": append([]dayStat{}, hist.Days...),
		"topAds": top(hist.TopAds), "topThreats": top(hist.TopThreats), "topTunnels": top(hist.TopTunnels)}
}

// historyLoop: bağlıyken 5 dakikada bir sayaçları toplar ve değiştiyse kaydeder (disk yazımı az olsun;
// arayüz istatistiği isteyince sayılar ayrıca toplanır, kapanırken de kaydedilir)
func historyLoop(ctx context.Context) {
	t := time.NewTicker(5 * time.Minute)
	defer t.Stop()
	for {
		select {
		case <-ctx.Done():
			saveHistory()
			return
		case <-t.C:
			saveHistory()
		}
	}
}
