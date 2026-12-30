#!/usr/bin/env bash
# LocalDNS.apk'yı üretir (Gradle'sız). Gerekenler: Go, JDK 17+, curl, unzip, zip, internet
# (ilk seferde Android araçları dl.google.com'dan indirilir).
#
# İmza: KEYSTORE_FILE + KEYSTORE_PASS (+ isteğe bağlı KEY_ALIAS, varsayılan "localdns") verilirse o anahtar
# kullanılır. Verilmezse android/localdns.keystore rastgele bir şifreyle bir kez oluşturulur (git'e girmez).
# Güncellemelerin eski sürümün üzerine kurulabilmesi için hep AYNI anahtar kullanılmalıdır.
set -euo pipefail
cd "$(dirname "$0")"
ROOT=$(pwd)
SDK=${ANDROID_SDK:-$HOME/android-sdk}
BT=${ANDROID_BT:-$SDK/build-tools}            # F-Droid: $ANDROID_HOME/build-tools/34.0.0
JAR=${ANDROID_JAR:-$SDK/platform/android.jar}  # F-Droid: $ANDROID_HOME/platforms/android-34/android.jar
VERSION=${APP_VERSION:-2.0.0}  # ör. etiket v2.1.0 -> 2.1.0
# Sürüm kodu sürüm adından: 2.1.3 -> 2001003 (her sürümde büyür, F-Droid de aynı kodu üretir)
IFS=. read -r V1 V2 V3 <<< "$VERSION"
CODE=${APP_CODE:-$(( ${V1:-0} * 1000000 + ${V2:-0} * 1000 + ${V3:-0} ))}
# STORE=1: mağaza (F-Droid) derlemesi: uygulama içi güncelleme kapalı, imzasız APK (out/LocalDNS-unsigned.apk)
[ "$CODE" -ge 1 ] || CODE=1
STORE=${STORE:-0}

# 1) Android araçları (build-tools 34 + platform 34), yalnızca bir kez
if [ ! -x "$BT/aapt2" ] || [ ! -f "$JAR" ]; then
  mkdir -p "$SDK" && cd "$SDK"
  curl -fsSLO https://dl.google.com/android/repository/build-tools_r34-linux.zip
  curl -fsSLO https://dl.google.com/android/repository/platform-34-ext7_r03.zip
  unzip -q -o build-tools_r34-linux.zip && unzip -q -o platform-34-ext7_r03.zip
  rm -rf build-tools platform && mv android-14 build-tools && mv android-34 platform && rm -f ./*.zip
  cd "$ROOT"
fi

OUT=$ROOT/out
rm -rf "$OUT" && mkdir -p "$OUT"/{res,classes,apk/lib/arm64-v8a,apk/lib/armeabi-v7a}

# 2) Motor (Go). arm64: GOOS=android; 32-bit ARM: statik linux ikilisi (Android'de çalışır, cgo gerekmez)
(cd .. && GOOS=android GOARCH=arm64 CGO_ENABLED=0 go build -trimpath -ldflags "-s -w" -o "$OUT/apk/lib/arm64-v8a/liblocaldns.so" .)
(cd .. && GOOS=linux GOARCH=arm GOARM=7 CGO_ENABLED=0 go build -tags androidlinux -trimpath -ldflags "-s -w" -o "$OUT/apk/lib/armeabi-v7a/liblocaldns.so" .)
# E2E_X86=1: emülatörde deneme için x86_64 motoru da eklenir (sürümlerde yok)
if [ "${E2E_X86:-0}" = 1 ]; then
  mkdir -p "$OUT/apk/lib/x86_64"
  (cd .. && GOOS=linux GOARCH=amd64 CGO_ENABLED=0 go build -tags androidlinux -trimpath -ldflags "-s -w" -o "$OUT/apk/lib/x86_64/liblocaldns.so" .)
fi

# 3) Kaynaklar + manifest. Arayüz çevirileri (../i18n/*.json) assets/i18n/<kod>.js olarak eklenir.
cp -r assets "$OUT/assets" && mkdir -p "$OUT/assets/i18n"
for f in ../i18n/*.json; do
  c=$(basename "$f" .json)
  { printf 'LDL("%s",' "$c"; cat "$f"; printf ');'; } > "$OUT/assets/i18n/$c.js"
done
"$BT/aapt2" compile --dir res -o "$OUT/res.zip"
# TEST_ID=1: deneme paketi "LocalDNS Deneme" adıyla, asıl uygulamayı silmeden yanına kurulur
# (aapt2 adı değiştirirken targetActivity'yi tam ada çevirmez; elle yazılmazsa Android paketi kurmaz)
MAN=AndroidManifest.xml; REN=()
if [ "${TEST_ID:-0}" = 1 ]; then
  MAN=$OUT/AndroidManifest.xml; sed -e 's/android:label="LocalDNS"/android:label="LocalDNS Deneme"/' \
    -e 's/targetActivity="\./targetActivity="com.localdns.app./' AndroidManifest.xml > "$MAN"
  REN=(--rename-manifest-package com.localdns.deneme)
fi
"$BT/aapt2" link "${REN[@]}" -o "$OUT/base.apk" -I "$JAR" --manifest "$MAN" -A "$OUT/assets" "$OUT/res.zip" \
  --java "$OUT/gen" --min-sdk-version 24 --target-sdk-version 33 --version-code $CODE --version-name $VERSION

# 4) Java -> dex (sürüm adı arayüzde görünsün diye koda yazılır)
mkdir -p "$OUT/gen/com/localdns/app"
SELF=true; [ "$STORE" = 1 ] && SELF=false
printf 'package com.localdns.app;\n\nfinal class BuildConfigVersion {\n    static final String NAME = "%s";\n    static final boolean SELF_UPDATE = %s;\n}\n' "$VERSION" "$SELF" \
  > "$OUT/gen/com/localdns/app/BuildConfigVersion.java"
find java "$OUT/gen" -name '*.java' > "$OUT/sources.txt"
javac -nowarn -Xlint:-options -source 8 -target 8 -encoding UTF-8 -bootclasspath "$JAR" -classpath "$BT/core-lambda-stubs.jar" -d "$OUT/classes" @"$OUT/sources.txt"
"$BT/d8" --release --min-api 24 --lib "$JAR" --output "$OUT/apk" $(find "$OUT/classes" -name '*.class')

# 5) Paketle, hizala, imzala
cp "$OUT/base.apk" "$OUT/unsigned.apk"
(cd "$OUT/apk" && zip -q -r "$OUT/unsigned.apk" classes.dex lib)
"$BT/zipalign" -f -p 4 "$OUT/unsigned.apk" "$OUT/aligned.apk"
if [ "$STORE" = 1 ]; then
  cp "$OUT/aligned.apk" "$OUT/LocalDNS-unsigned.apk"
  echo "Hazır (imzasız, mağaza derlemesi): $OUT/LocalDNS-unsigned.apk"
  exit 0
fi
ALIAS=${KEY_ALIAS:-localdns}
if [ -n "${KEYSTORE_FILE:-}" ]; then
  KS=$KEYSTORE_FILE
  : "${KEYSTORE_PASS:?KEYSTORE_FILE verildiyse KEYSTORE_PASS de gerekir}"
else
  KS=$ROOT/localdns.keystore
  PASSF=$ROOT/localdns.keystore.pass
  if [ ! -f "$KS" ]; then
    head -c 24 /dev/urandom | base64 | tr -d '/+=' > "$PASSF"
    keytool -genkeypair -keystore "$KS" -storepass "$(cat "$PASSF")" -keypass "$(cat "$PASSF")" -alias "$ALIAS" \
      -keyalg RSA -keysize 2048 -validity 10000 -dname "CN=LocalDNS" >/dev/null 2>&1
    echo "Yeni imza anahtarı: $KS (şifresi $PASSF içinde). İkisini de güvenli bir yerde saklayın."
  fi
  KEYSTORE_PASS=$(cat "$PASSF")
fi
export KEYSTORE_PASS
"$BT/apksigner" sign --ks "$KS" --ks-pass env:KEYSTORE_PASS --key-pass env:KEYSTORE_PASS --ks-key-alias "$ALIAS" \
  --out "$ROOT/../LocalDNS.apk" "$OUT/aligned.apk"
"$BT/apksigner" verify "$ROOT/../LocalDNS.apk"
rm -f "$ROOT/../LocalDNS.apk.idsig"
echo "Hazır: $(cd .. && pwd)/LocalDNS.apk"
