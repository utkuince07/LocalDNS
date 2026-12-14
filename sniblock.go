// SNI engeli öğrenme: DNS'i temiz görünen (sağlayıcı ile güvenli DNS aynı adresi veren) ama adına (SNI) bakılarak
// kesilen siteler. Bu sitelere bağlantı "olduğu gibi" denenince sağlayıcının DPI'ı paketi düşürür ve çoğu zaman o
// adrese bir süre BÜTÜN bağlantıları keser; aynı anda onlarca bağlantı açan video oynatıcıları bu yüzden açılmaz.
// Bir kez öğrenilince sitenin bütün alt adları (ör. *.phncdn.com) baştan bölünerek ve tünelden açılır.
package main

import (
	"sync"
	"time"
)

// Bir kez görülen engel birkaç gün hatırlanır (ogrenilen.json); her başarılı bölünmüş bağlantıda süre yenilenir.
const sniBlockTTL = 3 * 24 * time.Hour

var (
	sniBlockMu sync.Mutex
	sniBlockFm = map[string]time.Time{} // alan adı ailesi -> son görülme
	sniDirty   bool
)

// markSNIBlocked: bu adın ailesi adına bakılarak engelleniyor
func markSNIBlocked(name string) {
	fam := family(name)
	if fam == "" || isLocalName(name) {
		return
	}
	sniBlockMu.Lock()
	_, had := sniBlockFm[fam]
	if !had && len(sniBlockFm) > 2000 {
		sniBlockFm = map[string]time.Time{}
	}
	sniBlockFm[fam] = time.Now()
	sniDirty = true
	sniBlockMu.Unlock()
	if !had {
		applog("[i] %s adına (SNI) bakılarak engelleniyor: bundan sonra bütün adresleri tünelden açılacak", fam)
	}
}

// sniBlocked: bu adın ailesinin SNI engeli öğrenildi mi
func sniBlocked(name string) bool {
	fam := family(name)
	sniBlockMu.Lock()
	defer sniBlockMu.Unlock()
	t, ok := sniBlockFm[fam]
	if !ok {
		return false
	}
	if time.Since(t) > sniBlockTTL {
		delete(sniBlockFm, fam)
		return false
	}
	return true
}

func sniBlockedNames() []string {
	sniBlockMu.Lock()
	defer sniBlockMu.Unlock()
	out := []string{}
	for f := range sniBlockFm {
		out = append(out, f)
	}
	return out
}

// touchSNI: bu ailede bölünmüş bağlantı yine başarılı: hatırlama süresi yenilensin (saatte bir yeter)
func touchSNI(name string) {
	fam := family(name)
	sniBlockMu.Lock()
	if t, ok := sniBlockFm[fam]; ok && time.Since(t) > time.Hour {
		sniBlockFm[fam] = time.Now()
		sniDirty = true
	}
	sniBlockMu.Unlock()
}

// plainDropped: "olduğu gibi" deneme sunucuya ulaşıp cevapsız kaldı ya da kesildi mi (DPI işareti)
func plainDropped(failed []attempt) bool {
	for _, a := range failed {
		if a.mode == "plain" && !a.dial && a.err != nil {
			return true
		}
	}
	return false
}
