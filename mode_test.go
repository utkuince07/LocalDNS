package main

import (
	"strings"
	"testing"
)

func TestDiscordOnly(t *testing.T) {
	for _, m := range []string{"oyun", "web", "hepsi", ""} {
		if validMode(m) {
			t.Fatalf("%q artık geçerli bir mod olmamalı", m)
		}
	}
	if !validMode("discord") || !hasDiscord("discord") {
		t.Fatal("discord modu geçerli olmalı")
	}
	d := strings.Join(domainsFor("discord"), ",")
	if !strings.Contains(d, "discord.com") || !isOverridden("cdn.discordapp.com") || isOverridden("example.com") {
		t.Fatalf("Discord adresleri yanlış: %s", d)
	}
}
