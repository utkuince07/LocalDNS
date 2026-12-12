//go:build !android && !androidlinux

package main

import (
	"encoding/json"
	"os"
	"regexp"
	"sort"
	"strings"
	"testing"
)

var i18nMarks = regexp.MustCompile(`</?[a-zA-Z0-9]+|%\d`)

func marks(s string) string {
	m := i18nMarks.FindAllString(s, -1)
	sort.Strings(m)
	return strings.Join(m, ",")
}

// Her dil dosyası: aynı anahtarlar; yer tutucular (%1) ve HTML etiketleri korunmuş
func TestI18nFiles(t *testing.T) {
	var ref map[string]string
	for _, c := range uiLangs[2:] {
		b, err := i18nFS.ReadFile("i18n/" + c + ".json")
		if err != nil {
			t.Fatalf("%s: %v", c, err)
		}
		var m map[string]string
		if err := json.Unmarshal(b, &m); err != nil {
			t.Fatalf("%s: %v", c, err)
		}
		if ref == nil {
			ref = m
		} else if len(m) != len(ref) {
			t.Errorf("%s: %d anahtar, beklenen %d", c, len(m), len(ref))
		}
		for k, v := range m {
			if _, ok := ref[k]; !ok {
				t.Errorf("%s: fazla anahtar %q", c, k)
			}
			if strings.TrimSpace(v) == "" && strings.TrimSpace(k) != "" {
				t.Errorf("%s: boş çeviri %q", c, k)
			}
			if !strings.HasPrefix(k, "<") && marks(k) != marks(v) && !strings.HasPrefix(k, "@") {
				t.Errorf("%s: %q -> %q yer tutucu/etiket farklı", c, k, v)
			}
		}
	}
	// Arayüzlerdeki dil listesi Go'daki listeyle aynı olmalı
	for _, f := range []string{"ui.html", "android/assets/app.html"} {
		s, _ := os.ReadFile(f)
		for _, c := range uiLangs {
			if !strings.Contains(string(s), `['`+c+`','`) && !strings.Contains(string(s), `["`+c+`","`) {
				t.Errorf("%s: LANGS içinde %s yok", f, c)
			}
		}
	}
}
