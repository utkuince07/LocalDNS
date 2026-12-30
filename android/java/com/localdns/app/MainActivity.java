package com.localdns.app;

import android.Manifest;
import android.app.Activity;
import android.content.Intent;
import android.content.pm.PackageManager;
import android.graphics.Color;
import android.net.VpnService;
import android.os.Build;
import android.os.Bundle;
import android.view.Window;
import android.webkit.JavascriptInterface;
import android.webkit.WebSettings;
import android.webkit.WebView;

import org.json.JSONException;
import org.json.JSONObject;

/** Arayüz: assets/app.html (WebView) + küçük bir JS köprüsü ("LD"). */
public class MainActivity extends Activity {
    static final String EXTRA_CONNECT = "connect";
    static final String TILE_ALIAS = "com.localdns.app.ConnectFromTile";
    private final LockedClient client = new LockedClient();
    private static final int REQ_VPN = 1;
    private static final int REQ_EXPORT = 3;
    private static final int REQ_IMPORT = 4;
    private WebView web;
    private String pendingMode = null;

    @Override
    protected void onCreate(Bundle b) {
        super.onCreate(b);
        L.load(this);
        web = new WebView(this);
        applyBars();
        WebSettings s = web.getSettings();
        s.setJavaScriptEnabled(true);
        s.setDomStorageEnabled(true);
        s.setAllowFileAccess(false);
        s.setAllowContentAccess(false);
        s.setAllowFileAccessFromFileURLs(false);
        s.setAllowUniversalAccessFromFileURLs(false);
        s.setTextZoom(100);
        web.setWebViewClient(client); // yalnızca kendi sayfamız açılır; köprü başka sayfaya verilmez
        web.addJavascriptInterface(new Bridge(this), "LD");
        web.loadUrl("file:///android_asset/app.html");
        setContentView(web);
        web.requestFocus(); // TV kumandasının ok tuşları sayfaya gelsin
        if (Build.VERSION.SDK_INT >= 33
                && checkSelfPermission(Manifest.permission.POST_NOTIFICATIONS) != PackageManager.PERMISSION_GRANTED) {
            requestPermissions(new String[]{Manifest.permission.POST_NOTIFICATIONS}, 2);
        }
        UpdateCheckJob.schedule(this);
        boolean fromTile = getIntent() != null && getIntent().getBooleanExtra(EXTRA_CONNECT, false);
        handleIntent(getIntent());
        // "Uygulama açılınca bağlan": yalnızca Ayarlar'da açıksa; kapalıysa kullanıcı elle bağlanır
        if (b == null && !fromTile && LocalVpnService.prefs(this).getBoolean("autoConnect", false)
                && ("off".equals(LocalVpnService.state) || "error".equals(LocalVpnService.state))) {
            connect(LocalVpnService.savedMode(this));
        }
    }

    private static String pdName = "";
    private static long pdAt = 0;

    /** Telefonun "Özel DNS" ayarında elle girilmiş sunucu adı (ör. dns.adguard.com); yoksa "". 5 sn önbellekli. */
    static String privateDns(android.content.Context c) {
        if (Build.VERSION.SDK_INT < 28) return "";
        long now = System.currentTimeMillis();
        if (now - pdAt < 5000) return pdName;
        pdAt = now;
        String n = "";
        try {
            android.net.ConnectivityManager cm = (android.net.ConnectivityManager) c.getSystemService(android.content.Context.CONNECTIVITY_SERVICE);
            android.net.LinkProperties lp = cm.getLinkProperties(cm.getActiveNetwork());
            if (lp != null && lp.isPrivateDnsActive() && lp.getPrivateDnsServerName() != null) n = lp.getPrivateDnsServerName();
        } catch (RuntimeException ignored) {
        }
        if (n.length() > 100 || !n.matches("[A-Za-z0-9.-]*")) n = "";
        pdName = n;
        return n;
    }

    /** Gece modu açık mı (tema "Sistem" seçiliyse arayüz buna uyar). */
    boolean night() {
        return (getResources().getConfiguration().uiMode & android.content.res.Configuration.UI_MODE_NIGHT_MASK)
                == android.content.res.Configuration.UI_MODE_NIGHT_YES;
    }

    /** Durum ve gezinme çubuklarını seçili temaya göre boyar. */
    @SuppressWarnings("deprecation")
    void applyBars() {
        String th = LocalVpnService.prefs(this).getString("theme", "dark");
        boolean light = th.equals("light") || (th.equals("system") && !night());
        int bg = Color.parseColor(light ? "#f3f5f8" : "#14171c");
        Window w = getWindow();
        w.setStatusBarColor(bg);
        w.setNavigationBarColor(bg);
        if (web != null) web.setBackgroundColor(bg);
        int f = w.getDecorView().getSystemUiVisibility();
        int lf = android.view.View.SYSTEM_UI_FLAG_LIGHT_STATUS_BAR | (Build.VERSION.SDK_INT >= 26 ? android.view.View.SYSTEM_UI_FLAG_LIGHT_NAVIGATION_BAR : 0);
        w.getDecorView().setSystemUiVisibility(light ? f | lf : f & ~lf);
    }

    @Override
    public void onConfigurationChanged(android.content.res.Configuration c) {
        super.onConfigurationChanged(c);
        applyBars();
    }

    @Override
    protected void onNewIntent(Intent intent) {
        super.onNewIntent(intent);
        handleIntent(intent);
    }

    /** Güncelleme bildirimine dokunuldu: arayüz bir sonraki durum okumasında Yardım › Güncelleme'yi açar. */
    static volatile boolean openUpd = false;

    // Yenilikler: güncellemeden sonraki ilk açılışta gösterilecek sürüm ("" = gösterme). İlk kurulumda ya da
    // eski sürüme dönüşte gösterilecek bir şey yok; pencere kapatılınca setPref("seenVersion") ile kaydedilir.
    static volatile String wnCache;

    static String whatsNew(android.content.Context c) {
        if (wnCache == null) wnCache = computeWhatsNew(c);
        return wnCache;
    }

    private static String computeWhatsNew(android.content.Context c) {
        String v = BuildConfigVersion.NAME;
        if (!Updater.validVersion(v)) return "";
        android.content.SharedPreferences pr = LocalVpnService.prefs(c);
        String seen = pr.getString("seenVersion", "");
        if (seen.equals(v)) return "";
        boolean fresh;
        try {
            android.content.pm.PackageInfo pi = c.getPackageManager().getPackageInfo(c.getPackageName(), 0);
            fresh = pi.firstInstallTime == pi.lastUpdateTime;
        } catch (Exception e) {
            fresh = true;
        }
        if (fresh || (!seen.isEmpty() && !Updater.newer(v, seen))) {
            pr.edit().putString("seenVersion", v).apply();
            return "";
        }
        return v;
    }

    private void handleIntent(Intent i) {
        if (i != null && i.getBooleanExtra(UpdateCheckJob.EXTRA_UPDATE, false)) {
            i.removeExtra(UpdateCheckJob.EXTRA_UPDATE);
            openUpd = true;
        }
        if (i == null || !i.getBooleanExtra(EXTRA_CONNECT, false)) return;
        i.removeExtra(EXTRA_CONNECT);
        // Yalnızca kendi kutucuğumuzdan (dışa kapalı ad) gelen istek bağlanır
        if (i.getComponent() != null && TILE_ALIAS.equals(i.getComponent().getClassName())) {
            connect(LocalVpnService.savedMode(this));
        }
    }

    // Önce Android'in VPN onayı (yalnızca ilk sefer), sonra hizmet
    private void connect(String mode) {
        LocalVpnService.prefs(this).edit().putString("mode", mode).apply();
        Intent consent = VpnService.prepare(this);
        if (consent != null) {
            pendingMode = mode;
            LocalVpnService.state = "connecting";
            LocalVpnService.error = "";
            try {
                startActivityForResult(consent, REQ_VPN);
            } catch (Exception e) {
                LocalVpnService.state = "error";
                LocalVpnService.error = L.t("VPN izni istenemedi: ", "Could not ask for VPN permission: ") + e.getMessage();
            }
            return;
        }
        LocalVpnService.start(this, mode);
    }

    @Override
    protected void onActivityResult(int req, int res, Intent data) {
        super.onActivityResult(req, res, data);
        if (req == REQ_EXPORT || req == REQ_IMPORT) {
            if (res != RESULT_OK || data == null || data.getData() == null) {
                Settings.msg = "";
                return;
            }
            final android.net.Uri uri = data.getData();
            new Thread(() -> Settings.msg = req == REQ_EXPORT ? Settings.write(this, uri) : Settings.read(this, uri)).start();
            return;
        }
        if (req != REQ_VPN) return;
        if (res == RESULT_OK && pendingMode != null) {
            LocalVpnService.start(this, pendingMode);
        } else {
            LocalVpnService.state = "error";
            LocalVpnService.error = L.t("VPN izni verilmedi. LocalDNS trafiği telefondan dışarı göndermez; izin yalnızca yerel yönlendirme için gerekir.",
                    "VPN permission was not given. LocalDNS does not send traffic off the phone; the permission is only for local routing.");
        }
        pendingMode = null;
    }

    @Override
    public void onBackPressed() {
        // Önce açık pencere / sekme kapanır (TV kumandası ve telefonun geri tuşu); yoksa uygulama arka plana gider,
        // bağlantı sürer
        if (web == null) {
            moveTaskToBack(true);
            return;
        }
        web.evaluateJavascript("window.ldBack&&ldBack()", v -> {
            if (!"true".equals(v)) moveTaskToBack(true);
        });
    }

    // Ekranda değilken WebView'in zamanlayıcıları durur ve motor az veri üretir (pil)
    static volatile boolean visible = false;

    @Override
    protected void onResume() {
        super.onResume();
        visible = true;
        if (web != null) {
            web.onResume();
            web.resumeTimers();
        }
        Engine e = LocalVpnService.engine;
        if (e != null) e.command("ui 1");
    }

    @Override
    protected void onPause() {
        visible = false;
        if (web != null) {
            web.onPause();
            web.pauseTimers();
        }
        Engine e = LocalVpnService.engine;
        if (e != null) e.command("ui 0");
        super.onPause();
    }

    @Override
    protected void onDestroy() {
        if (web != null) web.destroy();
        super.onDestroy();
    }

    static final class Bridge {
        private final MainActivity a;

        Bridge(MainActivity a) {
            this.a = a;
        }

        private boolean ok() {
            return a.client.trusted;
        }

        @JavascriptInterface
        public String state() {
            if (!ok()) return "{}";
            JSONObject o = new JSONObject();
            try {
                o.put("state", LocalVpnService.state);
                o.put("mode", LocalVpnService.state.equals("off") ? LocalVpnService.savedMode(a) : LocalVpnService.mode);
                o.put("since", LocalVpnService.since);
                o.put("err", LocalVpnService.error);
                o.put("discord", LocalVpnService.discordInstalled(a));
                o.put("engine", "@@ENGINE@@"); // aşağıda motorun satırı olduğu gibi konur
                o.put("version", BuildConfigVersion.NAME);
                o.put("dns", LocalVpnService.prefs(a).getString("dns", "cloudflare"));
                o.put("dnsCustom", LocalVpnService.prefs(a).getString("dnsCustom", ""));
                o.put("adOn", LocalVpnService.prefs(a).getBoolean("adOn", false));
                o.put("adLevel", LocalVpnService.prefs(a).getString("adLevel", "normal"));
                o.put("adAllow", LocalVpnService.prefs(a).getString("adAllow", ""));
                android.content.SharedPreferences pr = LocalVpnService.prefs(a);
                o.put("threat", pr.getBoolean("threat", false));
                o.put("dnsAuto", pr.getBoolean("dnsAuto", false));
                o.put("apps", pr.getString("apps", ""));
                o.put("theme", pr.getString("theme", "dark"));
                o.put("lang", pr.getString("lang", "tr"));
                o.put("autoConnect", pr.getBoolean("autoConnect", false));
                o.put("notify", pr.getBoolean("notify", true));
                o.put("updNotify", pr.getBoolean("updNotify", true));
                if (openUpd) {
                    openUpd = false;
                    o.put("openUpd", true);
                }
                o.put("netMode", pr.getString("netMode", "off"));
                String pd = privateDns(a);
                if (!pd.isEmpty()) o.put("privDns", pd);
                o.put("night", a.night());
                String wn = whatsNew(a);
                if (!wn.isEmpty()) o.put("whatsNew", wn);
            } catch (JSONException ignored) {
            }
            // Motorun durum satırı zaten JSON: her saniye yeniden ayrıştırıp yazmak yerine olduğu gibi eklenir
            Engine e = LocalVpnService.engine;
            String es = e != null ? e.status() : "{}";
            if (!es.startsWith("{") || !es.endsWith("}")) es = "{}";
            return o.toString().replace("\"@@ENGINE@@\"", es);
        }

        @JavascriptInterface
        public void start(final String mode) {
            if (!ok()) return;
            final String m = LocalVpnService.cleanMode(mode);
            a.runOnUiThread(() -> {
                    a.connect(m);
            });
        }

        @JavascriptInterface
        public void stop() {
            if (!ok()) return;
            a.runOnUiThread(() -> {
                    LocalVpnService.stop(a);
            });
        }

        @JavascriptInterface
        public void setMode(String mode) {
            if (!ok()) return;
            LocalVpnService.prefs(a).edit().putString("mode", LocalVpnService.cleanMode(mode)).apply();
        }

        // Zararlı site koruması; bağlıysa arayüz yeniden bağlanır
        @JavascriptInterface
        public void setThreat(boolean on) {
            if (ok()) LocalVpnService.prefs(a).edit().putBoolean("threat", on).apply();
        }

        // Her bağlanışta en hızlı DNS sunucularını seç
        @JavascriptInterface
        public void setDnsAuto(boolean on) {
            if (ok()) LocalVpnService.prefs(a).edit().putBoolean("dnsAuto", on).apply();
        }

        // Görünüm ve başlangıç ayarları: theme, lang, autoConnect, notify
        @JavascriptInterface
        public void setPref(String key, String value) {
            if (!ok() || key == null || value == null) return;
            android.content.SharedPreferences.Editor ed = LocalVpnService.prefs(a).edit();
            switch (key) {
                case "theme":
                    if (value.equals("dark") || value.equals("light") || value.equals("system")) {
                        ed.putString("theme", value).apply();
                        a.runOnUiThread(a::applyBars);
                    }
                    break;
                case "lang":
                    if (L.valid(value)) {
                        ed.putString("lang", value);
                        L.set(value);
                    }
                    break;
                case "autoConnect":
                case "notify":
                    ed.putBoolean(key, value.equals("true"));
                    break;
                case "updNotify":
                    ed.putBoolean(key, value.equals("true")).apply();
                    UpdateCheckJob.schedule(a);
                    return;
                case "seenVersion":
                    if (!value.equals(BuildConfigVersion.NAME)) return;
                    ed.putString(key, value);
                    wnCache = "";
                    break;
                case "netMode":
                    if (value.equals("off") || value.equals("wifi") || value.equals("cell")) ed.putString(key, value);
                    break;
                default:
                    return;
            }
            ed.apply();
        }

        // Android 13+: hızlı ayar kutucuğunu uygulamanın içinden ekleme isteği (TV'de hızlı ayar yok)
        @JavascriptInterface
        public boolean canAddTile() {
            return ok() && Build.VERSION.SDK_INT >= 33
                    && !a.getPackageManager().hasSystemFeature(PackageManager.FEATURE_LEANBACK);
        }

        @JavascriptInterface
        public void addTile() {
            if (!canAddTile()) return;
            a.runOnUiThread(() -> {
                try {
                    android.app.StatusBarManager sb = a.getSystemService(android.app.StatusBarManager.class);
                    sb.requestAddTileService(new android.content.ComponentName(a, ToggleTile.class), "LocalDNS",
                            android.graphics.drawable.Icon.createWithResource(a, R.drawable.ic_stat), a.getMainExecutor(),
                            r -> {
                                // 1: zaten ekli, 2: eklendi; 0: kullanıcı eklemedi (sessiz geçilir)
                                String m = r == 2 ? L.t("Kutucuk hızlı ayarlara eklendi.", "Tile added to quick settings.")
                                        : r == 1 ? L.t("Kutucuk zaten hızlı ayarlarda.", "The tile is already in quick settings.") : "";
                                if (!m.isEmpty()) android.widget.Toast.makeText(a, m, android.widget.Toast.LENGTH_SHORT).show();
                            });
                } catch (Exception ignored) {
                }
            });
        }

        // Android'in VPN ayarları ("Her zaman açık VPN" buradan açılır)
        @JavascriptInterface
        public void openVpnSettings() {
            if (!ok()) return;
            a.runOnUiThread(() -> {
                try {
                    a.startActivity(new Intent(android.provider.Settings.ACTION_VPN_SETTINGS));
                } catch (Exception ignored) {
                }
            });
        }

        // DNS hız ölçümü arka planda; sonuç speedResult() ile okunur
        static volatile String speedJson = "";
        static volatile boolean speedBusy = false;

        @JavascriptInterface
        public void speedTest() {
            if (!ok() || speedBusy) return;
            speedBusy = true;
            speedJson = "";
            new Thread(() -> {
                String r = Engine.speedTest(a);
                speedJson = r.isEmpty() ? "{\"speed\":[],\"error\":\"" + L.t("Ölçülemedi.", "Could not measure.") + "\"}" : r;
                speedBusy = false;
            }, "localdns-speed").start();
        }

        @JavascriptInterface
        public String speedResult() {
            return ok() ? speedJson : "";
        }

        // Yüklü uygulamalar (simgeleriyle), "Seçtiğim uygulamalar" modu için; arka planda hazırlanır
        static volatile String appsJson = "";

        @JavascriptInterface
        public void listApps() {
            if (!ok()) return;
            appsJson = "";
            new Thread(() -> appsJson = AppList.json(a), "localdns-apps").start();
        }

        @JavascriptInterface
        public String appsResult() {
            if (!ok()) return "";
            // Sayfa listeyi bir kez alıp kendisi saklar; simgeli büyük metin burada bellekte tutulmaz
            String r = appsJson;
            if (!r.isEmpty()) appsJson = "";
            return r;
        }

        @JavascriptInterface
        public void setApps(String csv) {
            if (!ok()) return;
            StringBuilder sb = new StringBuilder();
            for (String p : (csv == null ? "" : csv).split(",")) {
                p = p.trim();
                if (p.isEmpty() || !p.matches("[A-Za-z0-9_.]{1,200}") || p.equals(a.getPackageName())) continue;
                if (sb.length() > 8000) break;
                if (sb.length() > 0) sb.append(',');
                sb.append(p);
            }
            LocalVpnService.prefs(a).edit().putString("apps", sb.toString()).apply();
        }

        // İstatistik: motorun kaydettiği günlük sayılar ve en çok engellenen / korunan siteler
        @JavascriptInterface
        public String history() {
            if (!ok()) return "{}";
            java.io.File f = new java.io.File(a.getFilesDir(), "LocalDNS/istatistik.json");
            try {
                if (f.length() > 4 << 20) return "{}";
                byte[] b = new byte[(int) f.length()];
                try (java.io.FileInputStream in = new java.io.FileInputStream(f)) {
                    int n = 0;
                    while (n < b.length) {
                        int r = in.read(b, n, b.length - n);
                        if (r < 0) break;
                        n += r;
                    }
                }
                return new String(b, "UTF-8");
            } catch (Exception e) {
                return "{}";
            }
        }

        @JavascriptInterface
        public void resetHistory() {
            if (!ok()) return;
            Engine e = LocalVpnService.engine;
            if (e != null) e.command("histreset");
            //noinspection ResultOfMethodCallIgnored
            new java.io.File(a.getFilesDir(), "LocalDNS/istatistik.json").delete();
        }

        // Ayar dosyası: Android'in dosya seçicisiyle kaydedilir / açılır (Windows ile aynı biçim)
        @JavascriptInterface
        public void exportSettings() {
            if (!ok()) return;
            Settings.msg = "…";
            a.runOnUiThread(() -> {
                Intent i = new Intent(Intent.ACTION_CREATE_DOCUMENT).addCategory(Intent.CATEGORY_OPENABLE)
                        .setType("application/json").putExtra(Intent.EXTRA_TITLE, Settings.fileName());
                try {
                    a.startActivityForResult(i, REQ_EXPORT);
                } catch (Exception ex) {
                    Settings.msg = "!" + L.t("Dosya seçici açılamadı.", "Could not open the file picker.");
                }
            });
        }

        @JavascriptInterface
        public void importSettings() {
            if (!ok()) return;
            Settings.msg = "…";
            a.runOnUiThread(() -> {
                Intent i = new Intent(Intent.ACTION_OPEN_DOCUMENT).addCategory(Intent.CATEGORY_OPENABLE)
                        .setType("*/*").putExtra(Intent.EXTRA_MIME_TYPES, new String[]{"application/json", "text/plain", "application/octet-stream"});
                try {
                    a.startActivityForResult(i, REQ_IMPORT);
                } catch (Exception ex) {
                    Settings.msg = "!" + L.t("Dosya seçici açılamadı.", "Could not open the file picker.");
                }
            });
        }

        // "" = işlem yok, "…" = sürüyor, "!metin" = hata, "+metin" = içe aktarıldı (arayüz yeniden bağlanır), "metin" = bitti
        @JavascriptInterface
        public String settingsMsg() {
            return ok() ? Settings.msg : "";
        }

        // DNS sağlayıcıları (virgülle) ve isteğe bağlı özel DoH adresi; boş dönerse kaydedildi, değilse hata metni
        @JavascriptInterface
        public String setDns(String ids, String custom) {
            if (!ok()) return "";
            StringBuilder sb = new StringBuilder();
            for (String id : (ids == null ? "" : ids).split(",")) {
                id = id.trim();
                if (id.equals("cloudflare") || id.equals("google") || id.equals("quad9") || id.equals("adguard")) {
                    if (sb.indexOf(id) < 0) sb.append(sb.length() > 0 ? "," : "").append(id);
                }
            }
            String c = custom == null ? "" : custom.trim();
            if (!c.isEmpty() && (!c.startsWith("https://") || c.length() > 300 || c.matches(".*\\s.*")))
                return L.t("Özel DNS adresi https:// ile başlamalı (ör. https://dns.ornek.com/dns-query)",
                        "A custom DNS address must start with https:// (e.g. https://dns.example.com/dns-query)");
            if (sb.length() == 0 && c.isEmpty()) sb.append("cloudflare");
            LocalVpnService.prefs(a).edit().putString("dns", sb.toString()).putString("dnsCustom", c).apply();
            return "";
        }

        // Güncelleme denetimi arka planda; sonuç updateInfo() ile okunur (arayüz donmasın)
        static volatile String updJson = "";

        // Reklam engelleyici ayarı; bağlıysa arayüz yeniden bağlanır
        @JavascriptInterface
        public void setAdblock(boolean on, String level, String allow) {
            if (!ok()) return;
            String l = "pro".equals(level) ? "pro" : "normal";
            StringBuilder sb = new StringBuilder();
            for (String h : (allow == null ? "" : allow).split("[,;\\s]+")) {
                h = h.trim().toLowerCase(java.util.Locale.ROOT);
                if (h.isEmpty() || h.length() > 253 || !h.matches("[a-z0-9.:/?#=&%_@~+-]+")) continue;
                if (sb.length() > 2000) break;
                if (sb.length() > 0) sb.append(',');
                sb.append(h);
            }
            LocalVpnService.prefs(a).edit().putBoolean("adOn", on).putString("adLevel", l)
                    .putString("adAllow", sb.toString()).apply();
        }

        // Loglar › Son engellenenler › "İzin ver": izin listesine ekler; bağlıysa motor yeniden bağlanmadan uygular
        @JavascriptInterface
        public String allow(String host) {
            if (!ok()) return "";
            String h = host == null ? "" : host.trim().toLowerCase(java.util.Locale.ROOT);
            if (h.isEmpty() || h.length() > 253 || !h.matches("[a-z0-9.-]+")) return "!" + L.t("Geçersiz adres.", "Invalid address.");
            android.content.SharedPreferences pr = LocalVpnService.prefs(a);
            StringBuilder sb = new StringBuilder(pr.getString("adAllow", ""));
            boolean have = false;
            for (String x : sb.toString().split(",")) if (x.trim().equals(h)) have = true;
            if (!have) {
                if (sb.length() + h.length() > 2200) return "!" + L.t("İzin listesi dolu.", "The allow list is full.");
                if (sb.length() > 0) sb.append(',');
                sb.append(h);
                pr.edit().putString("adAllow", sb.toString()).apply();
            }
            Engine e = LocalVpnService.engine;
            if (e != null) e.command("allow " + sb);
            return "+" + L.t(h + " için izin verildi.", h + " is now allowed.");
        }

        // Sorun raporu için cihaz bilgisi (kişisel bilgi yok)
        @JavascriptInterface
        public String deviceInfo() {
            if (!ok()) return "{}";
            JSONObject o = new JSONObject();
            try {
                o.put("android", Build.VERSION.RELEASE);
                o.put("api", Build.VERSION.SDK_INT);
                o.put("model", Build.MANUFACTURER + " " + Build.MODEL);
                o.put("abi", Build.SUPPORTED_ABIS.length > 0 ? Build.SUPPORTED_ABIS[0] : "");
                o.put("version", BuildConfigVersion.NAME);
            } catch (JSONException ignored) {
            }
            return o.toString();
        }

        @JavascriptInterface
        public boolean copy(final String text) {
            if (!ok() || text == null || text.length() > 200_000) return false;
            a.runOnUiThread(() -> {
                try {
                    android.content.ClipboardManager cm = (android.content.ClipboardManager) a.getSystemService(android.content.Context.CLIPBOARD_SERVICE);
                    cm.setPrimaryClip(android.content.ClipData.newPlainText("LocalDNS", text));
                } catch (Exception ignored) {
                }
            });
            return true;
        }

        // Site testi: motor sitenin neden açılmadığını adım adım dener (yalnızca bağlıyken)
        @JavascriptInterface
        public String siteTest(String host) {
            return ok() ? runSiteTest(host, "") : "";
        }

        private String runSiteTest(String host, String extra) {
            Engine e = LocalVpnService.engine;
            if (e == null || !"on".equals(LocalVpnService.state)) return L.t("Önce bağlanın.", "Connect first.");
            String h = host == null ? "" : host.trim();
            if (h.isEmpty() || h.length() > 300 || !h.matches("[A-Za-z0-9.:/?#=&%_@~+-]+")) return L.t("Geçerli bir site adresi yazın (ör. ornek.com).", "Type a valid site address (e.g. example.com).");
            return e.command("test " + h + " " + ispDns() + extra) ? "" : L.t("Motora ulaşılamadı.", "Could not reach the engine.");
        }

        // Site testinin önerdiği düzeltme: uygulanır ve test yeniden yapılır (yalnızca önerilen düzeltme kabul edilir)
        @JavascriptInterface
        public String siteFix(String fix, String host) {
            if (!ok() || !fixName(fix)) return "";
            return runSiteTest(host, " " + fix);
        }

        private static boolean fixName(String f) {
            return "dnsauto".equals(f) || "relearn".equals(f);
        }

        // Discord sorun giderme sihirbazı: motor Discord adreslerini sırayla dener (yalnızca bağlıyken)
        @JavascriptInterface
        public String doctor() {
            return ok() ? runDoctor("") : "";
        }

        @JavascriptInterface
        public String doctorFix(String fix) {
            return ok() && fixName(fix) ? runDoctor(" " + fix) : "";
        }

        // Telefonun ağ ayarları ("Özel DNS" orada; doğrudan açan bir ekran yok)
        @JavascriptInterface
        public void openNetSettings() {
            openSettings(new Intent(android.provider.Settings.ACTION_WIRELESS_SETTINGS));
        }

        // Discord'un "Uygulama bilgileri" sayfası: "Durmaya zorla" orada (başka bir uygulama Discord'u kapatamaz)
        @JavascriptInterface
        public void openDiscordInfo() {
            openSettings(new Intent(android.provider.Settings.ACTION_APPLICATION_DETAILS_SETTINGS,
                    android.net.Uri.parse("package:" + LocalVpnService.DISCORD)));
        }

        private void openSettings(final Intent i) {
            if (!ok()) return;
            a.runOnUiThread(() -> {
                try {
                    a.startActivity(i);
                } catch (Exception ignored) {
                }
            });
        }

        private String runDoctor(String extra) {
            Engine e = LocalVpnService.engine;
            if (e == null || !"on".equals(LocalVpnService.state)) return L.t("Önce bağlanın.", "Connect first.");
            return e.command("doctor " + ispDns() + extra) ? "" : L.t("Motora ulaşılamadı.", "Could not reach the engine.");
        }

        @JavascriptInterface
        public String doctorResult() {
            if (!ok()) return "";
            Engine e = LocalVpnService.engine;
            return e != null ? e.doctor() : "";
        }

        @JavascriptInterface
        public String siteTestResult() {
            if (!ok()) return "";
            Engine e = LocalVpnService.engine;
            return e != null ? e.siteTest() : "";
        }

        // VPN dışındaki ağın (Wi‑Fi / mobil veri) DNS sunucuları: sağlayıcının DNS'i ile karşılaştırmak için
        private String ispDns() {
            String s = Engine.ispDns(a);
            return (s.isEmpty() ? "-" : s) + (privateDns(a).isEmpty() ? " 0" : " 1"); // Özel DNS seçili mi
        }

        @JavascriptInterface
        public void checkUpdate() {
            if (!ok() || !BuildConfigVersion.SELF_UPDATE) return;
            updJson = "";
            Thread t = new Thread(() -> {
                String j = Updater.check(BuildConfigVersion.NAME);
                updJson = j;
                // Uygulamada görülen sürüm için sonradan ayrıca bildirim gelmesin
                String v = UpdateCheckJob.latestNewer(j);
                if (v != null) UpdateCheckJob.notifyNew(a, v);
            }, "localdns-update");
            t.setDaemon(true);
            t.start();
        }

        // Material You (Android 12+): duvar kağıdından gelen vurgu rengi. "koyu tema rengi,açık tema rengi" ya da ""
        @JavascriptInterface
        public String sysAccent() {
            if (!ok() || Build.VERSION.SDK_INT < 31) return "";
            return String.format("#%06x,#%06x", a.getColor(android.R.color.system_accent1_200) & 0xffffff,
                    a.getColor(android.R.color.system_accent1_600) & 0xffffff);
        }

        // Dokunsal geri bildirim (kısa titreşim); izin gerektirmez, kullanıcı titreşimi kapattıysa sessizdir
        @JavascriptInterface
        public void haptic() {
            if (!ok()) return;
            a.runOnUiThread(() -> {
                if (a.web != null) a.web.performHapticFeedback(android.view.HapticFeedbackConstants.VIRTUAL_KEY);
            });
        }

        // F-Droid gibi mağaza derlemeleri: güncellemeyi mağaza yapar, uygulama içi güncelleme yoktur
        @JavascriptInterface
        public boolean store() {
            return !BuildConfigVersion.SELF_UPDATE;
        }

        @JavascriptInterface
        public String updateInfo() {
            return ok() ? updJson : "";
        }

        // Uygulama içi güncelleme: APK uygulamanın içinde indirilip doğrulanır ve kurulur.
        // Dönüş: "" başladı, "izin" = önce "bilinmeyen uygulamaları yükle" izni gerekli
        @JavascriptInterface
        public String installUpdate(final String version) {
            if (!ok() || !BuildConfigVersion.SELF_UPDATE || !Updater.validVersion(version)) return "";
            if (Build.VERSION.SDK_INT >= 26 && !a.getPackageManager().canRequestPackageInstalls()) return "izin";
            SelfUpdate.start(a, version);
            return "";
        }

        @JavascriptInterface
        public String updateProgress() {
            if (!ok()) return "{}";
            JSONObject o = new JSONObject();
            try {
                o.put("state", SelfUpdate.state).put("target", SelfUpdate.target)
                        .put("progress", SelfUpdate.progress).put("error", SelfUpdate.error);
            } catch (JSONException ignored) {
            }
            return o.toString();
        }

        // "Bu kaynaktan yüklemeye izin ver" ayarı (yalnızca LocalDNS için)
        @JavascriptInterface
        public void openInstallSettings() {
            if (!ok() || Build.VERSION.SDK_INT < 26) return;
            a.runOnUiThread(() -> {
                try {
                    a.startActivity(new Intent(android.provider.Settings.ACTION_MANAGE_UNKNOWN_APP_SOURCES,
                            android.net.Uri.parse("package:" + a.getPackageName())));
                } catch (Exception ignored) {
                }
            });
        }

        // Eski yol (tarayıcıyla indirme): uygulama içi kurulum çalışmazsa yedek
        @JavascriptInterface
        public void openUpdate(final String version) {
            if (!ok() || !BuildConfigVersion.SELF_UPDATE || !Updater.validVersion(version)) return;
            a.runOnUiThread(() -> {
                try {
                    a.startActivity(new Intent(Intent.ACTION_VIEW, android.net.Uri.parse(Updater.apkUrl(version))));
                } catch (Exception ignored) {
                }
            });
        }

        // Yalnızca LocalDNS'in GitHub hata kaydı adresi açılır
        @JavascriptInterface
        public boolean openIssue(String url) {
            if (!ok() || url == null || url.length() > 8000
                    || !url.startsWith("https://github.com/utkuince07/LocalDNS/issues/new?")) return false;
            try {
                a.startActivity(new Intent(Intent.ACTION_VIEW, android.net.Uri.parse(url)));
                return true;
            } catch (Exception e) {
                return false;
            }
        }

        @JavascriptInterface
        public void openDiscord() {
            if (!ok()) return;
            a.runOnUiThread(() -> {
                    Intent i = a.getPackageManager().getLaunchIntentForPackage(LocalVpnService.DISCORD);
                    if (i != null) a.startActivity(i);
            });
        }
    }
}
