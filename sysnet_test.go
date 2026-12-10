package main

import (
	"os"
	"reflect"
	"strings"
	"testing"
)

func TestNrptNames(t *testing.T) {
	got := nrptNames([]string{"discord.com", " Discord.GG. ", "discord.com", ""})
	want := []string{".discord.com", "discord.com", ".discord.gg", "discord.gg"}
	if !reflect.DeepEqual(got, want) {
		t.Fatalf("nrptNames = %v, istenen %v", got, want)
	}
	if got := nrptNames([]string{"."}); !reflect.DeepEqual(got, []string{"."}) {
		t.Fatalf("Web modu: %v", got)
	}
	if got := nrptNames(nil); len(got) != 0 {
		t.Fatalf("boş liste: %v", got)
	}
	// Discord listesi tek kurala sığar mı, sığmazsa bölünür mü
	names := nrptNames(discordDomains)
	for _, c := range chunkNames(names, nrptMaxPerRule) {
		if len(c) > nrptMaxPerRule {
			t.Fatalf("kural %d ad içeriyor", len(c))
		}
	}
	big := make([]string, 120)
	for i := range big {
		big[i] = "x"
	}
	ch := chunkNames(big, 50)
	if len(ch) != 3 || len(ch[0]) != 50 || len(ch[2]) != 20 {
		t.Fatalf("bölme yanlış: %d parça", len(ch))
	}
}

// Öz-denetim adı DNS sunucumuza gelirse 127.0.0.2 döner ve sayılır; diğer adlar etkilenmez.
func TestCheckNameAnswer(t *testing.T) {
	defer checkName.Store("")
	n := newCheckName([]string{"discord.com"})
	if !strings.HasSuffix(n, ".discord.com") || !isCheckName(n) {
		t.Fatalf("ad: %s", n)
	}
	if web := newCheckName([]string{"."}); !strings.HasSuffix(web, ".discord.com") {
		t.Fatalf("Web modu adı: %s", web)
	}
	n = newCheckName([]string{"discord.com"})
	before := checkHits.Load()
	out := answer(buildQuery(n))
	if checkHits.Load() != before+1 {
		t.Fatal("öz-denetim sorusu sayılmadı")
	}
	ips := parseA(out)
	if len(ips) != 1 || ips[0] != "127.0.0.2" {
		t.Fatalf("cevap: %v", ips)
	}
	// AAAA: boş cevap, yine sayılır
	q := buildQuery(n)
	q[len(q)-3] = 28
	if out := answer(q); len(parseA(out)) != 0 || len(out) <= 12 || out[3]&0x0f != 0 {
		t.Fatal("AAAA boş olmalı")
	}
	if checkHits.Load() != before+2 {
		t.Fatal("AAAA sorusu sayılmadı")
	}
}

func TestPacBackupFormat(t *testing.T) {
	dataDir = t.TempDir()
	if err := os.MkdirAll(secureDir(), 0o755); err != nil {
		t.Fatal(err)
	}
	// PowerShell 5'in yazdığı biçim (BOM ile)
	if err := os.WriteFile(pacBackupPath(), []byte("\ufeff{\r\n    \"Value\":  \"http://wpad/x.pac\",\r\n    \"Flags\":  13\r\n}"), 0o644); err != nil {
		t.Fatal(err)
	}
	b, err := readPacBackup()
	if err != nil || b.Value != "http://wpad/x.pac" || b.Flags == nil || *b.Flags != 13 {
		t.Fatalf("okunamadı: %+v %v", b, err)
	}
	// Çok eski sürüm: yalnızca Value
	_ = os.WriteFile(pacBackupPath(), []byte(`{"Value":""}`), 0o644)
	if b, err := readPacBackup(); err != nil || b.Flags != nil {
		t.Fatalf("eski yedek: %+v %v", b, err)
	}
	f := 5
	if err := writePacBackup(pacBackup{Value: "", Flags: &f}); err != nil {
		t.Fatal(err)
	}
	if b, err := readPacBackup(); err != nil || b.Flags == nil || *b.Flags != 5 {
		t.Fatalf("Go yedeği: %+v %v", b, err)
	}
	if !isOurPac("http://127.0.0.1:8053/proxy.pac?v=1") || isOurPac("http://wpad/x.pac") {
		t.Fatal("isOurPac")
	}
	// İşaret dosyası: Go biçimi eski sayılmaz, PowerShell biçimi sayılır
	_ = os.WriteFile(nrptMarkPath(), []byte(nrptMarkerPrefix+"\ndiscord.com"), 0o644)
	if legacyRules() {
		t.Fatal("v2 işareti eski sayıldı")
	}
	_ = os.WriteFile(nrptMarkPath(), []byte("discord.com,discord.gg"), 0o644)
	if !legacyRules() {
		t.Fatal("PowerShell işareti eski sayılmadı")
	}
}
