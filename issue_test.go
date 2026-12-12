package main

import (
	"net/url"
	"strings"
	"testing"
)

func TestIssueURL(t *testing.T) {
	var b strings.Builder
	b.WriteString("LocalDNS sorun raporu\n\nSürüm: 2.0.25\n\nSon kayıtlar:\n")
	for i := 0; i < 400; i++ {
		b.WriteString("12:00:00  satır " + itoa(i) + " xxxxxxxxxxxxxxxxxxxx\n")
	}
	u := issueURL("Windows", b.String())
	if len(u) > 7000 || !strings.HasPrefix(u, issueBase+"?") {
		t.Fatalf("adres: %d", len(u))
	}
	q, _ := url.ParseQuery(strings.TrimPrefix(u, issueBase+"?"))
	l := q.Get("log")
	if q.Get("platform") != "Windows" || q.Get("template") != "hata.yml" {
		t.Fatal(q)
	}
	if !strings.Contains(l, "Sürüm: 2.0.25") || !strings.Contains(l, "satır 399") || strings.Contains(l, "satır 0 ") {
		t.Fatalf("özet ya da en yeni satırlar kayboldu:\n%s", l[:200])
	}
}
