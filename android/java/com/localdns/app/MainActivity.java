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
    private WebView web;
    private String pendingMode = null;

    @Override
    protected void onCreate(Bundle b) {
        super.onCreate(b);
        Window w = getWindow();
        w.setStatusBarColor(Color.parseColor("#14171c"));
        w.setNavigationBarColor(Color.parseColor("#14171c"));
        web = new WebView(this);
        web.setBackgroundColor(Color.parseColor("#14171c"));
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
        if (Build.VERSION.SDK_INT >= 33
                && checkSelfPermission(Manifest.permission.POST_NOTIFICATIONS) != PackageManager.PERMISSION_GRANTED) {
            requestPermissions(new String[]{Manifest.permission.POST_NOTIFICATIONS}, 2);
        }
        handleIntent(getIntent());
    }

    @Override
    protected void onNewIntent(Intent intent) {
        super.onNewIntent(intent);
        handleIntent(intent);
    }

    private void handleIntent(Intent i) {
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
                LocalVpnService.error = "VPN izni istenemedi: " + e.getMessage();
            }
            return;
        }
        LocalVpnService.start(this, mode);
    }

    @Override
    protected void onActivityResult(int req, int res, Intent data) {
        super.onActivityResult(req, res, data);
        if (req != REQ_VPN) return;
        if (res == RESULT_OK && pendingMode != null) {
            LocalVpnService.start(this, pendingMode);
        } else {
            LocalVpnService.state = "error";
            LocalVpnService.error = "VPN izni verilmedi. LocalDNS trafiği telefondan dışarı göndermez; izin yalnızca yerel yönlendirme için gerekir.";
        }
        pendingMode = null;
    }

    @Override
    public void onBackPressed() {
        moveTaskToBack(true); // bağlantı arka planda sürer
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
                Engine e = LocalVpnService.engine;
                o.put("engine", e != null ? new JSONObject(e.status()) : new JSONObject());
                o.put("version", BuildConfigVersion.NAME);
                o.put("dns", LocalVpnService.prefs(a).getString("dns", "cloudflare"));
                o.put("dnsCustom", LocalVpnService.prefs(a).getString("dnsCustom", ""));
                o.put("adOn", LocalVpnService.prefs(a).getBoolean("adOn", false));
                o.put("adLevel", LocalVpnService.prefs(a).getString("adLevel", "normal"));
                o.put("adAllow", LocalVpnService.prefs(a).getString("adAllow", ""));
            } catch (JSONException ignored) {
            }
            return o.toString();
        }

        @JavascriptInterface
        public void start(final String mode) {
            if (!ok()) return;
            final String m = "all".equals(mode) ? "all" : "discord";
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
            String m = "all".equals(mode) ? "all" : "discord";
            LocalVpnService.prefs(a).edit().putString("mode", m).apply();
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
                return "Özel DNS adresi https:// ile başlamalı (ör. https://dns.ornek.com/dns-query)";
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

        // Site testi: motor sitenin neden açılmadığını adım adım dener (yalnızca bağlıyken)
        @JavascriptInterface
        public String siteTest(String host) {
            if (!ok()) return "";
            Engine e = LocalVpnService.engine;
            if (e == null || !"on".equals(LocalVpnService.state)) return "Önce bağlanın.";
            String h = host == null ? "" : host.trim();
            if (h.isEmpty() || h.length() > 300 || !h.matches("[A-Za-z0-9.:/?#=&%_@~+-]+")) return "Geçerli bir site adresi yazın (ör. ornek.com).";
            return e.command("test " + h + " " + ispDns()) ? "" : "Motora ulaşılamadı.";
        }

        @JavascriptInterface
        public String siteTestResult() {
            if (!ok()) return "";
            Engine e = LocalVpnService.engine;
            return e != null ? e.siteTest() : "";
        }

        // VPN dışındaki ağın (Wi‑Fi / mobil veri) DNS sunucuları: sağlayıcının DNS'i ile karşılaştırmak için
        private String ispDns() {
            StringBuilder sb = new StringBuilder();
            try {
                android.net.ConnectivityManager cm = (android.net.ConnectivityManager) a.getSystemService(android.content.Context.CONNECTIVITY_SERVICE);
                for (android.net.Network n : cm.getAllNetworks()) {
                    android.net.NetworkCapabilities c = cm.getNetworkCapabilities(n);
                    if (c == null || c.hasTransport(android.net.NetworkCapabilities.TRANSPORT_VPN)
                            || !c.hasCapability(android.net.NetworkCapabilities.NET_CAPABILITY_INTERNET)) continue;
                    android.net.LinkProperties lp = cm.getLinkProperties(n);
                    if (lp == null) continue;
                    for (java.net.InetAddress d : lp.getDnsServers()) {
                        if (!(d instanceof java.net.Inet4Address)) continue;
                        String ip = d.getHostAddress();
                        if (sb.indexOf(ip) >= 0) continue;
                        if (sb.length() > 0) sb.append(',');
                        sb.append(ip);
                    }
                }
            } catch (Exception ignored) {
            }
            return sb.length() > 0 ? sb.toString() : "-";
        }

        @JavascriptInterface
        public void checkUpdate() {
            if (!ok()) return;
            updJson = "";
            Thread t = new Thread(() -> updJson = Updater.check(BuildConfigVersion.NAME), "localdns-update");
            t.setDaemon(true);
            t.start();
        }

        @JavascriptInterface
        public String updateInfo() {
            return ok() ? updJson : "";
        }

        // Uygulama içi güncelleme: APK uygulamanın içinde indirilip doğrulanır ve kurulur.
        // Dönüş: "" başladı, "izin" = önce "bilinmeyen uygulamaları yükle" izni gerekli
        @JavascriptInterface
        public String installUpdate(final String version) {
            if (!ok() || !Updater.validVersion(version)) return "";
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
            if (!ok() || !Updater.validVersion(version)) return;
            a.runOnUiThread(() -> {
                try {
                    a.startActivity(new Intent(Intent.ACTION_VIEW, android.net.Uri.parse(Updater.apkUrl(version))));
                } catch (Exception ignored) {
                }
            });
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
