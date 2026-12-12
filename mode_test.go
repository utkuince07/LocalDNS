package main

import (
	"strings"
	"testing"
)

func TestModes(t *testing.T) {
	for _, m := range []string{"oyun", "hepsi", ""} {
		if validMode(m) {
			t.Fatalf("%q geçerli bir mod olmamalı", m)
		}
	}
	if !validMode("discord") || !validMode("web") || !hasDiscord("web") {
		t.Fatal("mod listesi yanlış")
	}
	// Tek mod: eski "discord" değeri de birleşik moda çevrilir
	for _, m := range []string{"discord", "web", "", "olmayan"} {
		if normMode(m) != "web" {
			t.Fatalf("normMode(%q) = %q", m, normMode(m))
		}
	}
	d := strings.Join(domainsFor("discord"), ",")
	if !strings.Contains(d, "discord.com") || !isOverridden("cdn.discordapp.com") || isOverridden("example.com") {
		t.Fatalf("Discord adresleri yanlış: %s", d)
	}
	if w := domainsFor("web"); len(w) != 1 || w[0] != "." {
		t.Fatalf("Web modu tek \".\" kuralı kullanmalı: %v", w)
	}
}
