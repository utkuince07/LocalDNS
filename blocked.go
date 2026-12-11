// Son engellenenler: Loglar sekmesinde gösterilir; bir satıra dokunarak o siteye tek seferde izin verilir.
package main

import (
	"errors"
	"sync"
	"time"
)

type blockedItem struct {
	Name   string `json:"name"`
	Threat bool   `json:"threat"` // zararlı site listesinden
	Count  int    `json:"count"`
	T      int64  `json:"t"`
}

const blockedKeep = 30

var (
	blockedMu  sync.Mutex
	blockedRec []blockedItem // en yenisi başta, her ad bir kez
)

// noteRecentBlock: engellenen adı listenin başına alır (aynı ad tekrar gelirse sayısı artar)
func noteRecentBlock(name string, threat bool) {
	blockedMu.Lock()
	defer blockedMu.Unlock()
	it := blockedItem{Name: name, Threat: threat, Count: 1, T: time.Now().UnixMilli()}
	for i, b := range blockedRec {
		if b.Name == name {
			it.Count = b.Count + 1
			blockedRec = append(blockedRec[:i], blockedRec[i+1:]...)
			break
		}
	}
	blockedRec = append([]blockedItem{it}, blockedRec...)
	if len(blockedRec) > blockedKeep {
		blockedRec = blockedRec[:blockedKeep]
	}
}

func recentBlocked() []blockedItem {
	blockedMu.Lock()
	defer blockedMu.Unlock()
	return append([]blockedItem{}, blockedRec...)
}

// forgetBlocked: izin verilen ad (ve alt adları) listeden çıkar
func forgetBlocked(host string) {
	blockedMu.Lock()
	defer blockedMu.Unlock()
	out := blockedRec[:0]
	for _, b := range blockedRec {
		if !suffixMatch(b.Name, []string{host}) {
			out = append(out, b)
		}
	}
	blockedRec = out
}

// allowList: izin verilenlere bir ad ekler; yeni listeyi döndürür
func allowList(cur []string, host string) ([]string, string, error) {
	n := normalizeAllow([]string{host})
	if len(n) == 0 {
		return cur, "", errors.New(tr("Geçerli bir site adı değil.", "Not a valid site name."))
	}
	h := n[0]
	for _, x := range cur {
		if x == h {
			return cur, h, nil
		}
	}
	return normalizeAllow(append(append([]string{}, cur...), h)), h, nil
}

// allowHost: bir siteye izin verir (reklam engelleyici ve zararlı site koruması için ortak liste).
// Yeniden bağlanmak gerekmez; önbellek temizlenir, site hemen açılır.
func allowHost(host string) error {
	cfgMu.Lock()
	list, h, err := allowList(cfg.AdAllow, host)
	if err == nil {
		cfg.AdAllow = list
	}
	cfgMu.Unlock()
	if err != nil {
		return err
	}
	setAllow(list)
	forgetBlocked(h)
	flushCache()
	flushSystemDNS()
	saveConfig()
	applog("[OK] %s", tr("İzin verildi: ", "Allowed: ")+h)
	return nil
}
