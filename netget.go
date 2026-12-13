// İndirme yardımcıları: güncelleme ve engel listeleri GitHub'dan bu yolla indirilir.
package main

import (
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"strings"
	"time"
)

var dlClient = &http.Client{Timeout: 3 * time.Minute} // sistem proxy ayarlarına uyar

type progressReader struct {
	r     io.Reader
	n, of int64
	cb    func(float64)
}

func (p *progressReader) Read(b []byte) (int, error) {
	n, err := p.r.Read(b)
	p.n += int64(n)
	if p.cb != nil && p.of > 0 {
		p.cb(float64(p.n) / float64(p.of))
	}
	return n, err
}

func httpGet(link string, cb func(float64)) ([]byte, error) {
	req, _ := http.NewRequest("GET", link, nil)
	req.Header.Set("User-Agent", "LocalDNS")
	req.Header.Set("Accept", "application/vnd.github+json, */*")
	resp, err := dlClient.Do(req) // yönlendirmeleri kendisi izler
	if err != nil {
		var ue *url.Error
		if errors.As(err, &ue) {
			err = ue.Err // "Get https://...:" önekini at
		}
		return nil, err
	}
	defer resp.Body.Close()
	if resp.StatusCode != 200 {
		extra := ""
		if resp.StatusCode == 403 {
			extra = " (GitHub erişimi engellendi ya da istek sınırı doldu)"
		}
		return nil, fmt.Errorf("HTTP %d%s", resp.StatusCode, extra)
	}
	const max = 150 << 20
	b, err := io.ReadAll(io.LimitReader(&progressReader{r: resp.Body, of: resp.ContentLength, cb: cb}, max+1))
	if len(b) > max {
		return nil, errors.New("dosya çok büyük")
	}
	return b, err
}

// checkDigest: GitHub'ın bildirdiği SHA-256 özeti indirilen dosyayla uyuşuyor mu? Özet yoksa nil.
func checkDigest(data []byte, digest string) error {
	if digest == "" {
		return nil
	}
	want, ok := strings.CutPrefix(strings.ToLower(digest), "sha256:")
	if !ok {
		return nil // bilinmeyen özet türü: HTTPS'e güvenilir
	}
	sum := sha256.Sum256(data)
	if hex.EncodeToString(sum[:]) != want {
		return errors.New("indirilen dosyanın özeti GitHub'daki ile uyuşmuyor (dosya bozuk ya da değiştirilmiş)")
	}
	return nil
}

func psQuote(s string) string { return "'" + strings.ReplaceAll(s, "'", "''") + "'" }
