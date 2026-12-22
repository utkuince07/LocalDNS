//go:build ignore

// Linux için tek dosya (LocalDNS-linux.run): Windows'taki .exe gibi indirilip açılır. Başında küçük bir kabuk
// betiği, arkasında x86_64 (amd64) ve ARM64 programları durur. Betik işlemciye uyan programı çıkarır ve çalıştırır.
//
//	go run packaging/mkrun.go <sürüm> <amd64 programı> <arm64 programı> <çıktı>
//
// Biçim (uygulamanın güncelleyicisi de okur, bkz. runpkg.go): ilk 4096 bayt betiktir ve içinde
// "# LOCALDNS-RUN 1 <sürüm> amd64 <uzunluk> <sha256> arm64 <uzunluk> <sha256>" satırı vardır. Programlar 4096.
// bayttan başlayarak sırayla (önce amd64) eklenir.
package main

import (
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"os"
	"strings"
)

const headSize = 4096

const script = `#!/bin/sh
# LocalDNS @V@ - Linux (x86_64 + ARM64, tek dosya)
# Açmak için / To run:   sudo sh LocalDNS-linux.run
# LOCALDNS-RUN 1 @V@ amd64 @LA@ @SA@ arm64 @LB@ @SB@
#
# Bu dosya hem normal (x86_64) hem ARM64 işlemci için LocalDNS'i taşır. İşlemciye uyan program ilk açılışta
# /var/lib/LocalDNS/run altına (root değilse ~/.cache/localdns altına) çıkarılır ve oradan çalışır.
set -e
V=@V@
case "${LOCALDNS_ARCH:-$(uname -m)}" in
  x86_64 | amd64) skip=4096; len=@LA@; sum=@SA@ ;;
  aarch64 | arm64) skip=$((4096 + @LA@)); len=@LB@; sum=@SB@ ;;
  *) echo "LocalDNS: desteklenmeyen işlemci / unsupported CPU: $(uname -m) (x86_64, aarch64)" >&2; exit 1 ;;
esac
self=$(readlink -f "$0" 2>/dev/null || echo "$0")
sha() { if command -v sha256sum >/dev/null 2>&1; then sha256sum "$1" | cut -d' ' -f1; fi; }
# çıkar ve doğrula: extract <hedef>
extract() {
  tail -c +$((skip + 1)) "$self" | head -c "$len" > "$1"
  got=$(sha "$1")
  if [ -n "$got" ] && [ "$got" != "$sum" ]; then
    rm -f "$1"; echo "LocalDNS: dosya bozuk, yeniden indir / the file is corrupt, download it again" >&2; exit 1
  fi
  chmod 755 "$1"
}
# Yalnızca çıkar (kurulum betiği, Homebrew): LOCALDNS_EXTRACT=/hedef/localdns sh LocalDNS-linux.run
if [ -n "${LOCALDNS_EXTRACT:-}" ]; then extract "$LOCALDNS_EXTRACT.new.$$"; mv -f "$LOCALDNS_EXTRACT.new.$$" "$LOCALDNS_EXTRACT"; exit 0; fi
if [ "$(id -u)" = 0 ]; then dir=/var/lib/LocalDNS/run; else dir=${XDG_CACHE_HOME:-$HOME/.cache}/localdns; fi
mkdir -p "$dir"; chmod 700 "$dir"
bin=$dir/localdns
# a, b'den yeniyse 0 (sürüm: 2.0.44)
newer() { awk -v a="$1" -v b="$2" 'BEGIN{n=split(a,x,".");split(b,y,".");for(i=1;i<=3;i++){if(x[i]+0>y[i]+0)exit 0;if(x[i]+0<y[i]+0)exit 1}exit 1}'; }
cur=$(cat "$dir/localdns.version" 2>/dev/null || echo 0)
# Uygulama içinden daha yeni bir sürüm kurulduysa (eski .run dosyası açılsa da) o çalışır
if [ -x "$bin" ] && newer "$cur" "$V"; then exec "$bin" "$@"; fi
if [ ! -x "$bin" ] || [ "$cur" != "$V" ] || [ "$(sha "$bin")" != "$sum" ]; then
  extract "$bin.new.$$"; mv -f "$bin.new.$$" "$bin"
  echo "$V" > "$dir/localdns.version"
fi
exec "$bin" "$@"
`

func main() {
	if len(os.Args) != 5 {
		fmt.Fprintln(os.Stderr, "kullanım: go run packaging/mkrun.go <sürüm> <amd64> <arm64> <çıktı>")
		os.Exit(2)
	}
	v := os.Args[1]
	a, err := os.ReadFile(os.Args[2])
	check(err)
	b, err := os.ReadFile(os.Args[3])
	check(err)
	if string(a[:4]) != "\x7fELF" || string(b[:4]) != "\x7fELF" {
		check(fmt.Errorf("ELF programı değil"))
	}
	sa, sb := sha256.Sum256(a), sha256.Sum256(b)
	h := strings.NewReplacer("@V@", v, "@LA@", fmt.Sprint(len(a)), "@LB@", fmt.Sprint(len(b)),
		"@SA@", hex.EncodeToString(sa[:]), "@SB@", hex.EncodeToString(sb[:])).Replace(script)
	if len(h) > headSize-2 {
		check(fmt.Errorf("betik %d bayt, en çok %d olabilir", len(h), headSize-2))
	}
	// Betik "exec" ya da "exit" ile biter; arkasındaki dolgu ve programlar kabuk tarafından hiç okunmaz
	h += "#" + strings.Repeat(" ", headSize-len(h)-2) + "\n"
	out := append([]byte(h), a...)
	out = append(out, b...)
	check(os.WriteFile(os.Args[4], out, 0o755))
	fmt.Printf("Hazır: %s (%d MB)\n", os.Args[4], len(out)>>20)
}

func check(err error) {
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}
