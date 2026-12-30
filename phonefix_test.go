package main

import "testing"

func TestPhoneSiteFix(t *testing.T) {
	defer func() { phonePrivDNS.Store(false); lastSiteFix = "" }()
	for _, c := range []struct {
		kind        string
		asked, priv bool
		fix         string
	}{
		{"nodns", true, false, "dnsauto"}, {"dpi", true, false, "relearn"}, {"ip", false, true, ""},
		{"sni", false, true, "privatedns"}, {"sni", false, false, ""}, {"ok", true, true, ""},
	} {
		phonePrivDNS.Store(c.priv)
		r := siteReport{Kind: c.kind}
		phoneSiteFix(&r, c.asked)
		if r.Fix != c.fix || (r.Fix != "") != (r.FixLabel != "") {
			t.Errorf("%+v: düzeltme %q (%q)", c, r.Fix, r.FixLabel)
		}
		if c.fix != "relearn" && applySiteFix("relearn") == nil {
			t.Errorf("%+v: önerilmeyen düzeltme kabul edildi", c)
		}
	}
}
