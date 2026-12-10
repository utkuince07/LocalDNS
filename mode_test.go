package main

import (
	"strings"
	"testing"
)

func TestHepsiMode(t *testing.T) {
	if !validMode("hepsi") || validMode("tümü") {
		t.Fatal("mod listesi yanlış")
	}
	if !hasDiscord("hepsi") || !hasDiscord("discord") || hasDiscord("oyun") || hasDiscord("web") {
		t.Fatal("hasDiscord yanlış")
	}
	old := getUserDomains()
	defer setDomains(old)
	setDomains([]string{"riotgames.com"})
	d := strings.Join(domainsFor("hepsi"), ",")
	if !strings.Contains(d, "discord.com") || !strings.Contains(d, "riotgames.com") {
		t.Fatalf("Hepsi modu adresleri eksik: %s", d)
	}
}
