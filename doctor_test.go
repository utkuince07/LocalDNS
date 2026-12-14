package main

import (
	"testing"
	"time"
)

func TestDoctorNotConnected(t *testing.T) {
	if !startDoctor(false, false, nil) {
		t.Fatal("başlamadı")
	}
	var r docReport
	for i := 0; i < 100; i++ {
		if r = doctorView(); r.Done {
			break
		}
		time.Sleep(20 * time.Millisecond)
	}
	if !r.Done || r.Kind != "bad" || len(r.Steps) != len(docHosts)+3 || r.Steps[0].Status != "bad" || r.Summary == "" {
		t.Fatalf("beklenmeyen sonuç: %+v", r)
	}
	for _, s := range r.Steps[1:] {
		if s.Status != "info" {
			t.Fatalf("bağlı değilken adım %s = %s", s.ID, s.Status)
		}
	}
	docRun.Lock() // bitti: kilit serbest olmalı
	docRun.Unlock()
}

func TestDocVerdict(t *testing.T) {
	for kind, want := range map[string]string{"ok": "ok", "dns": "ok", "sni": "ok", "dpi": "bad", "ip": "bad", "nodns": "bad"} {
		if st, _ := docVerdict(siteReport{Kind: kind}); st != want {
			t.Errorf("%s: %s, beklenen %s", kind, st, want)
		}
	}
	if st, _ := docVerdict(siteReport{Error: "x"}); st != "bad" {
		t.Error("hata bad olmalı")
	}
}
