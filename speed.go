// DNS hız ölçümü: her sağlayıcıya birkaç soru sorulur, cevap süresi ölçülür. "Otomatik" seçiliyse bağlanırken
// en hızlı iki sağlayıcı kullanılır (biri engellenirse diğeri cevap verir).
package main

import (
	"context"
	"net/url"
	"sort"
	"strconv"
	"sync"
	"time"
)

type speedResult struct {
	ID   string `json:"id"`
	Name string `json:"name"`
	Ms   int64  `json:"ms"` // 0: ulaşılamadı
	OK   bool   `json:"ok"`
}

// measureUpstream: önce bağlantı kurulur (ilk soru), sonra üç sorunun en kısası alınır
func measureUpstream(u *upstream) (int64, bool) {
	ctx, cancel := context.WithTimeout(context.Background(), 6*time.Second)
	defer cancel()
	q := buildQuery("example.com")
	if _, err := ask(ctx, u, q); err != nil {
		return 0, false
	}
	best := int64(-1)
	for i := 0; i < 3; i++ {
		t0 := time.Now()
		if _, err := ask(ctx, u, q); err != nil {
			continue
		}
		if ms := time.Since(t0).Milliseconds(); best < 0 || ms < best {
			best = ms
		}
	}
	if best < 0 {
		return 0, false
	}
	if best == 0 {
		best = 1
	}
	return best, true
}

// dnsSpeedTest: bütün sağlayıcılar (ve özel adres varsa o) aynı anda ölçülür; en hızlıdan yavaşa sıralı
func dnsSpeedTest(custom string) []speedResult {
	type item struct {
		id, name string
		ups      []*upstream
	}
	var items []item
	for _, p := range dnsProviders {
		var ups []*upstream
		for _, ip := range p.IPs {
			ups = append(ups, &upstream{Name: p.Name, URL: "https://" + ip + "/dns-query", client: ipClient(p.TLSName, ip)})
		}
		for _, ip := range p.IPs { // DoH engelliyse DoT ile ölçülür
			ups = append(ups, &upstream{Name: p.Name, Kind: "DoT", dot: newDoT(p.TLSName, ip)})
		}
		items = append(items, item{p.ID, p.Name, ups})
	}
	if cu, err := cleanDoHURL(custom); err == nil && cu != "" {
		pu, _ := url.Parse(cu)
		items = append(items, item{"custom", pu.Host, []*upstream{customUpstream(cu)}})
	}
	out := make([]speedResult, len(items))
	var wg sync.WaitGroup
	for i, it := range items {
		wg.Add(1)
		go func(i int, it item) {
			defer wg.Done()
			r := speedResult{ID: it.id, Name: it.name}
			for _, u := range it.ups { // sağlayıcının en hızlı adresi
				if ms, ok := measureUpstream(u); ok && (!r.OK || ms < r.Ms) {
					r.Ms, r.OK = ms, true
				}
			}
			out[i] = r
		}(i, it)
	}
	wg.Wait()
	sort.SliceStable(out, func(i, j int) bool {
		if out[i].OK != out[j].OK {
			return out[i].OK
		}
		return out[i].Ms < out[j].Ms
	})
	return out
}

var (
	speedMu   sync.Mutex
	lastSpeed []speedResult
)

func speedSnapshot() []speedResult {
	speedMu.Lock()
	defer speedMu.Unlock()
	return append([]speedResult(nil), lastSpeed...)
}

// autoPickDNS: en hızlı iki sağlayıcıyı seçer (özel adres hesaba katılmaz). Hiçbirine ulaşılamazsa seçim değişmez.
func autoPickDNS() []speedResult {
	res := dnsSpeedTest("")
	speedMu.Lock()
	lastSpeed = res
	speedMu.Unlock()
	var ids []string
	for _, r := range res {
		if r.OK && len(ids) < 2 {
			ids = append(ids, r.ID)
		}
	}
	if len(ids) == 0 {
		applog("%s", tr("[!] DNS hız ölçümü: hiçbir sunucuya ulaşılamadı; seçim değiştirilmedi.",
			"[!] DNS speed test: no server answered; selection unchanged."))
		return res
	}
	_, _, _ = setDNSServers(ids, "")
	applog(tr("[OK] En hızlı DNS seçildi: %s", "[OK] Fastest DNS selected: %s"), speedLabel(res, ids))
	return res
}

func speedLabel(res []speedResult, ids []string) string {
	s := ""
	for _, id := range ids {
		for _, r := range res {
			if r.ID == id {
				if s != "" {
					s += ", "
				}
				s += r.Name + " (" + itoa(r.Ms) + " ms)"
			}
		}
	}
	return s
}

func itoa[T int | int64](n T) string { return strconv.FormatInt(int64(n), 10) }
