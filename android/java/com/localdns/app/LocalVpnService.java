package com.localdns.app;

import android.app.Notification;
import android.app.NotificationChannel;
import android.app.NotificationManager;
import android.app.PendingIntent;
import android.content.Context;
import android.content.Intent;
import android.content.SharedPreferences;
import android.content.pm.PackageManager;
import android.net.ConnectivityManager;
import android.net.Network;
import android.net.NetworkCapabilities;
import android.net.VpnService;
import android.os.Build;
import android.os.Handler;
import android.os.Looper;
import android.os.ParcelFileDescriptor;

/**
 * Telefonda kalan yerel "VPN". Trafik hiçbir sunucuya gitmez: paketler aynı telefondaki LocalDNS motoruna
 * verilir, motor DNS'i güvenli DNS ile çözer, HTTPS bağlantılarında ClientHello'yu böler, sesi olduğu gibi aktarır.
 */
public class LocalVpnService extends VpnService {
    static final String ACTION_START = "com.localdns.app.START";
    static final String ACTION_STOP = "com.localdns.app.STOP";
    static final String EXTRA_MODE = "mode";
    static final String DISCORD = "com.discord";
    private static final String CHANNEL = "vpn";
    private static final String ALERTS = "alerts";
    private static final int NOTIF_ID = 1;
    private static final int ALERT_ID = 2;
    // Motor beklenmedik biçimde durursa kendiliğinden yeniden bağlanma denemeleri
    private int restarts = 0;
    private long lastRestart = 0;
    private volatile boolean userStop = false;

    // Arayüzün okuduğu durum
    static volatile String state = "off"; // off | connecting | on | paused | error
    static volatile String mode = "discord";
    static volatile long since = 0;
    static volatile String error = "";
    static volatile Engine engine;

    private ParcelFileDescriptor tun;
    private final Object lock = new Object();
    private final Handler ui = new Handler(Looper.getMainLooper());

    // Ağa göre bağlanma: "wifi" | "cell"; kapalıysa ""
    private ConnectivityManager.NetworkCallback netCb;
    private volatile String netNow = "";
    private final Runnable netCheck = this::applyNet;

    // Canlı bildirim: bağlıyken birkaç saniyede bir engellenen sayılarıyla güncellenir
    private String lastNote = "";
    private final Runnable tick = this::tickRun;

    private void tickRun() {
        if (!"on".equals(state)) return;
        String t = liveText();
        if (!t.equals(lastNote)) showNotification(t, true);
        ui.postDelayed(tick, 5000);
    }

    /** Varsayılan ağ değişince haber verir (adsız sınıf yerine: d8 adsız iç sınıflarda takılıyor). */
    static final class NetWatch extends ConnectivityManager.NetworkCallback {
        private final LocalVpnService s;

        NetWatch(LocalVpnService s) {
            this.s = s;
        }

        @Override
        public void onCapabilitiesChanged(Network n, NetworkCapabilities c) {
            s.netChanged(classify(c));
        }

        @Override
        public void onLost(Network n) {
            s.netChanged("none");
        }
    }

    static String netMode(Context c) {
        String n = prefs(c).getString("netMode", "off");
        return "wifi".equals(n) || "cell".equals(n) ? n : "";
    }

    static SharedPreferences prefs(Context c) {
        return c.getSharedPreferences("localdns", MODE_PRIVATE);
    }

    static String savedMode(Context c) {
        return cleanMode(prefs(c).getString("mode", "discord"));
    }

    static String cleanMode(String m) {
        return "all".equals(m) || "apps".equals(m) ? m : "discord";
    }

    /** "Seçtiğim uygulamalar" modunda VPN'den geçen paketler. */
    static java.util.List<String> apps(Context c) {
        java.util.List<String> out = new java.util.ArrayList<>();
        for (String p : prefs(c).getString("apps", "").split(",")) {
            p = p.trim();
            if (!p.isEmpty() && !out.contains(p)) out.add(p);
        }
        return out;
    }

    static boolean threat(Context c) {
        return prefs(c).getBoolean("threat", false);
    }

    static String modeLabel(String m) {
        return "all".equals(m) ? L.t("Tüm uygulamalar", "All apps")
                : "apps".equals(m) ? L.t("Seçtiğim uygulamalar", "Selected apps") : L.t("Discord uygulaması", "Discord app");
    }

    /** Reklam engelleyici listesi: "normal" | "pro", kapalıysa "". */
    static String adblock(Context c) {
        SharedPreferences p = prefs(c);
        if (!p.getBoolean("adOn", false)) return "";
        return "pro".equals(p.getString("adLevel", "normal")) ? "pro" : "normal";
    }

    static boolean discordInstalled(Context c) {
        try {
            c.getPackageManager().getPackageInfo(DISCORD, 0);
            return true;
        } catch (PackageManager.NameNotFoundException e) {
            return false;
        }
    }

    static void start(Context c, String m) {
        prefs(c).edit().putString("mode", m).apply();
        Intent i = new Intent(c, LocalVpnService.class).setAction(ACTION_START).putExtra(EXTRA_MODE, m);
        if (Build.VERSION.SDK_INT >= 26) c.startForegroundService(i);
        else c.startService(i);
    }

    static void stop(Context c) {
        if ("off".equals(state) || "error".equals(state)) {
            state = "off";
            return;
        }
        c.startService(new Intent(c, LocalVpnService.class).setAction(ACTION_STOP));
    }

    @Override
    public int onStartCommand(Intent intent, int flags, int startId) {
        String action = intent != null ? intent.getAction() : null;
        L.load(this);
        UpdateCheckJob.schedule(this); // iş kalıcı değil: "her zaman açık VPN" ile açılışta da kurulsun
        if (ACTION_STOP.equals(action)) {
            userStop = true;
            ui.removeCallbacks(tick);
            unwatchNetwork();
            showNotification(L.t("Bağlantı kesiliyor…", "Disconnecting…"), false);
            new Thread(() -> {
                teardown();
                state = "off";
                finish();
            }).start();
            return START_NOT_STICKY;
        }
        // ACTION_START ya da sistemin "her zaman açık VPN" ile başlatması (intent'siz)
        final String m = intent != null && intent.getStringExtra(EXTRA_MODE) != null
                ? cleanMode(intent.getStringExtra(EXTRA_MODE)) : savedMode(this);
        prefs(this).edit().putString("mode", m).apply(); // bildirimden mod değiştirildiyse uygulama da görsün
        userStop = false;
        restarts = 0;
        mode = m;
        error = "";
        watchNetwork();
        String want = netMode(this);
        if (!want.isEmpty()) {
            netNow = classify(currentCaps());
            if (!netNow.isEmpty() && !"none".equals(netNow) && !want.equals(netNow)) {
                new Thread(this::pause, "localdns-pause").start();
                return START_NOT_STICKY;
            }
        }
        state = "connecting";
        showNotification(L.t("Bağlanıyor…", "Connecting…"), false);
        ToggleTile.refresh(this);
        new Thread(() -> connect(m), "localdns-connect").start();
        return START_NOT_STICKY;
    }

    // ----- Ağa göre bağlanma (Wi‑Fi adı okunmaz, konum izni gerekmez; yalnızca bağlantı türüne bakılır) -----

    private NetworkCapabilities currentCaps() {
        try {
            ConnectivityManager cm = (ConnectivityManager) getSystemService(CONNECTIVITY_SERVICE);
            Network n = cm.getActiveNetwork();
            return n != null ? cm.getNetworkCapabilities(n) : null;
        } catch (Exception e) {
            return null;
        }
    }

    /** "wifi" | "cell" | "other" | "none" */
    private static String classify(NetworkCapabilities c) {
        if (c == null) return "none";
        if (c.hasTransport(NetworkCapabilities.TRANSPORT_WIFI) || c.hasTransport(NetworkCapabilities.TRANSPORT_ETHERNET)) return "wifi";
        if (c.hasTransport(NetworkCapabilities.TRANSPORT_CELLULAR)) return "cell";
        return "other";
    }

    private void watchNetwork() {
        if (netMode(this).isEmpty() || netCb != null || Build.VERSION.SDK_INT < 24) return;
        try {
            ConnectivityManager cm = (ConnectivityManager) getSystemService(CONNECTIVITY_SERVICE);
            netCb = new NetWatch(this);
            // Uygulamanın kendisi VPN'den geçmediği için varsayılan ağı her zaman gerçek ağdır (Wi‑Fi / mobil veri)
            cm.registerDefaultNetworkCallback(netCb, ui);
        } catch (Exception e) {
            netCb = null;
        }
    }

    private void unwatchNetwork() {
        ui.removeCallbacks(netCheck);
        if (netCb == null) return;
        try {
            ((ConnectivityManager) getSystemService(CONNECTIVITY_SERVICE)).unregisterNetworkCallback(netCb);
        } catch (Exception ignored) {
        }
        netCb = null;
    }

    private void netChanged(String now) {
        netNow = now;
        ui.removeCallbacks(netCheck);
        ui.postDelayed(netCheck, 3000); // ağ değişirken gidip gelmesin
    }

    private void applyNet() {
        String want = netMode(this);
        String now = netNow;
        if (userStop || want.isEmpty() || "none".equals(now)) return;
        String s = state;
        if (want.equals(now)) {
            if ("paused".equals(s)) {
                restarts = 0;
                state = "connecting";
                showNotification(L.t("Bağlanıyor…", "Connecting…"), false);
                ToggleTile.refresh(this);
                final String m = mode;
                new Thread(() -> connect(m), "localdns-connect").start();
            }
        } else if ("on".equals(s) || "connecting".equals(s)) {
            new Thread(this::pause, "localdns-pause").start();
        }
    }

    private String pausedText() {
        return "wifi".equals(netMode(this))
                ? L.t("Duraklatıldı · Wi‑Fi'ye bağlanınca açılır", "Paused · turns on when you join Wi‑Fi")
                : L.t("Duraklatıldı · mobil veriye geçince açılır", "Paused · turns on when you switch to mobile data");
    }

    /** Tüneli kapatır ama hizmet açık kalır; uygun ağa geçilince yeniden bağlanır. */
    private void pause() {
        synchronized (lock) {
            if (userStop) return;
            teardown();
            ui.removeCallbacks(tick);
            state = "paused";
            since = 0;
        }
        showNotification(pausedText(), true);
        ToggleTile.refresh(this);
    }

    // ----- Canlı bildirim -----

    private String liveText() {
        StringBuilder sb = new StringBuilder(L.t("Bağlı · ", "Connected · ")).append(modeLabel(mode));
        Engine e = engine;
        if (e == null) return sb.toString();
        try {
            org.json.JSONObject o = new org.json.JSONObject(e.status());
            org.json.JSONObject ad = o.optJSONObject("adblock");
            org.json.JSONObject th = o.optJSONObject("threat");
            if (ad != null && ad.optBoolean("on")) {
                sb.append(" · ").append(ad.optLong("blocked")).append(L.t(" reklam engellendi", " ads blocked"));
            }
            if (th != null && th.optBoolean("on") && th.optLong("blocked") > 0) {
                sb.append(" · ").append(th.optLong("blocked")).append(L.t(" zararlı", " threats"));
            }
        } catch (org.json.JSONException ignored) {
        }
        return sb.toString();
    }

    private void connect(String m) {
        synchronized (lock) {
            teardown();
            try {
                if ("discord".equals(m) && !discordInstalled(this)) {
                    throw new Exception(L.t("Discord uygulaması bu telefonda bulunamadı. \"Tüm uygulamalar\" modunu deneyin.",
                            "The Discord app was not found on this phone. Try the \"All apps\" mode."));
                }
                java.util.List<String> chosen = new java.util.ArrayList<>();
                if ("apps".equals(m)) {
                    for (String p : apps(this)) {
                        if (p.equals(getPackageName())) continue;
                        try {
                            getPackageManager().getPackageInfo(p, 0);
                            chosen.add(p);
                        } catch (PackageManager.NameNotFoundException ignored) {
                        }
                    }
                    if (chosen.isEmpty()) throw new Exception(L.t("Önce Ayarlar'dan VPN'den geçecek uygulamaları seçin.",
                            "First choose the apps that should use the VPN in Settings."));
                }
                Builder b = new Builder()
                        .setSession("LocalDNS")
                        .setMtu(1500)
                        .addAddress("10.111.0.1", 32)
                        .addRoute("0.0.0.0", 0)
                        .addDnsServer("10.111.0.2")
                        .setConfigureIntent(openAppIntent());
                try {
                    b.addAddress("fd00:111::1", 128).addRoute("::", 0);
                } catch (IllegalArgumentException ignored) {
                }
                // Discord modu: yalnızca Discord uygulaması. Reklam engelleyici açıksa bütün uygulamaların DNS'i için
                // hepsi VPN'e alınır; motor Discord dışındaki bağlantıları bölmeden olduğu gibi aktarır.
                // Seçtiğim uygulamalar modu: yalnızca seçilenler (filtreler de yalnızca onlarda çalışır).
                if ("apps".equals(m)) {
                    for (String p : chosen) b.addAllowedApplication(p);
                } else if ("discord".equals(m) && adblock(this).isEmpty() && !threat(this)) b.addAllowedApplication(DISCORD);
                else b.addDisallowedApplication(getPackageName());
                if (Build.VERSION.SDK_INT >= 29) b.setMetered(false);
                b.setBlocking(true);
                tun = b.establish();
                if (tun == null) throw new Exception(L.t("VPN izni yok. Uygulamadan yeniden bağlanın.", "No VPN permission. Connect again from the app."));
                Engine e = new Engine(this::onEngineExit, this::alert);
                e.start(this, tun, m);
                if (!MainActivity.visible) e.command("ui 0"); // uygulama ekranda değilse motor az veri üretsin
                engine = e;
                since = System.currentTimeMillis();
                state = "on";
                showNotification(liveText(), true);
                ui.removeCallbacks(tick);
                ui.postDelayed(tick, 5000);
            } catch (Exception ex) {
                teardown();
                error = ex.getMessage() != null ? ex.getMessage() : ex.toString();
                state = "error";
                finish();
            }
        }
        ToggleTile.refresh(this);
    }

    private void onEngineExit(Engine dead, String reason) {
        final String m;
        synchronized (lock) {
            if (dead != engine) return;
            engine = null;
            ui.removeCallbacks(tick);
            closeTun();
            m = mode;
            // Uzun süre sorunsuz çalıştıysa sayaç sıfırlanır; arka arkaya en çok 3 kez yeniden denenir
            long now = System.currentTimeMillis();
            if (now - lastRestart > 5 * 60_000) restarts = 0;
            if (!userStop && restarts < 3) {
                restarts++;
                lastRestart = now;
                state = "connecting";
                error = "";
            } else {
                error = reason;
                state = "error";
            }
        }
        if ("connecting".equals(state)) {
            alert(L.t("Bağlantı koptu", "Connection lost"), L.t("LocalDNS yeniden bağlanıyor…", "LocalDNS is reconnecting…"), true);
            showNotification(L.t("Yeniden bağlanıyor…", "Reconnecting…"), false);
            ToggleTile.refresh(this);
            new Thread(() -> {
                try {
                    Thread.sleep(2000L * restarts);
                } catch (InterruptedException ignored) {
                }
                if (!userStop) connect(m);
            }, "localdns-reconnect").start();
            return;
        }
        alert(L.t("Bağlantı kesildi", "Disconnected"), reason, true);
        finish();
    }

    /** Bağlantı uyarısı (kapandı / geri geldi). Ayarlar'daki "Bağlantı uyarıları" kapalıysa gösterilmez. */
    @SuppressWarnings("deprecation")
    void alert(String title, String text, boolean bad) {
        if (!prefs(this).getBoolean("notify", true)) return;
        try {
            NotificationManager nm = (NotificationManager) getSystemService(NOTIFICATION_SERVICE);
            Notification.Builder nb;
            if (Build.VERSION.SDK_INT >= 26) {
                if (nm.getNotificationChannel(ALERTS) == null) {
                    nm.createNotificationChannel(new NotificationChannel(ALERTS, L.t("Bağlantı uyarıları", "Connection alerts"),
                            NotificationManager.IMPORTANCE_DEFAULT));
                }
                nb = new Notification.Builder(this, ALERTS);
            } else {
                nb = new Notification.Builder(this);
            }
            nb.setSmallIcon(R.drawable.ic_stat).setContentTitle(title).setContentText(text)
                    .setColor(bad ? 0xFFF26D6D : 0xFF2DD4BF).setAutoCancel(true).setContentIntent(openAppIntent());
            nm.notify(ALERT_ID, nb.build());
        } catch (Exception ignored) {
        }
    }

    private void closeTun() {
        if (tun != null) {
            try {
                tun.close();
            } catch (Exception ignored) {
            }
            tun = null;
        }
    }

    private void teardown() {
        synchronized (lock) {
            Engine e = engine;
            engine = null;
            if (e != null) e.stop();
            closeTun();
        }
    }

    private void finish() {
        ui.removeCallbacks(tick);
        unwatchNetwork();
        if (Build.VERSION.SDK_INT >= 24) stopForeground(STOP_FOREGROUND_REMOVE);
        else stopForeground(true);
        stopSelf();
        ToggleTile.refresh(this);
    }

    @Override
    public void onRevoke() {
        // Kullanıcı başka bir VPN açtı ya da ayarlardan kapattı
        userStop = true;
        unwatchNetwork();
        teardown();
        error = L.t("VPN başka bir uygulama ya da ayarlar tarafından kapatıldı.", "The VPN was turned off by another app or by Settings.");
        state = "error";
        finish();
    }

    @Override
    public void onDestroy() {
        ui.removeCallbacks(tick);
        unwatchNetwork();
        teardown();
        if ("on".equals(state) || "connecting".equals(state) || "paused".equals(state)) state = "off";
        ToggleTile.refresh(this);
        super.onDestroy();
    }

    private PendingIntent openAppIntent() {
        Intent i = new Intent(this, MainActivity.class).addFlags(Intent.FLAG_ACTIVITY_NEW_TASK);
        return PendingIntent.getActivity(this, 0, i, PendingIntent.FLAG_IMMUTABLE | PendingIntent.FLAG_UPDATE_CURRENT);
    }

    @SuppressWarnings("deprecation")
    private PendingIntent modeIntent(String m, int req) {
        Intent i = new Intent(this, LocalVpnService.class).setAction(ACTION_START).putExtra(EXTRA_MODE, m);
        int f = PendingIntent.FLAG_IMMUTABLE | PendingIntent.FLAG_UPDATE_CURRENT;
        return Build.VERSION.SDK_INT >= 26 ? PendingIntent.getForegroundService(this, req, i, f) : PendingIntent.getService(this, req, i, f);
    }

    private static String shortMode(String m) {
        return "all".equals(m) ? L.t("Tümü", "All") : "apps".equals(m) ? L.t("Seçtiklerim", "Selected") : "Discord";
    }

    private void showNotification(String text, boolean withStop) {
        lastNote = text;
        NotificationManager nm = (NotificationManager) getSystemService(NOTIFICATION_SERVICE);
        Notification.Builder nb;
        if (Build.VERSION.SDK_INT >= 26) {
            if (nm.getNotificationChannel(CHANNEL) == null) {
                NotificationChannel ch = new NotificationChannel(CHANNEL, L.t("Bağlantı durumu", "Connection status"), NotificationManager.IMPORTANCE_LOW);
                ch.setShowBadge(false);
                nm.createNotificationChannel(ch);
            }
            nb = new Notification.Builder(this, CHANNEL);
        } else {
            nb = new Notification.Builder(this).setPriority(Notification.PRIORITY_LOW);
        }
        nb.setSmallIcon(R.drawable.ic_stat)
                .setContentTitle("LocalDNS")
                .setContentText(text)
                .setColor(0xFF2DD4BF)
                .setOngoing(true)
                .setShowWhen(false)
                .setContentIntent(openAppIntent());
        if (withStop) {
            PendingIntent stop = PendingIntent.getService(this, 1,
                    new Intent(this, LocalVpnService.class).setAction(ACTION_STOP),
                    PendingIntent.FLAG_IMMUTABLE | PendingIntent.FLAG_UPDATE_CURRENT);
            nb.addAction(new Notification.Action.Builder(null, L.t("Kes", "Disconnect"), stop).build());
            // Bildirimden mod değiştirme (diğer iki mod); duraklatılmışken gösterilmez
            if ("on".equals(state)) {
                int req = 10;
                for (String m : new String[]{"discord", "all", "apps"}) {
                    if (m.equals(mode)) continue;
                    if ("apps".equals(m) && apps(this).isEmpty()) continue;
                    if ("discord".equals(m) && !discordInstalled(this)) continue;
                    nb.addAction(new Notification.Action.Builder(null, shortMode(m), modeIntent(m, req++)).build());
                }
            }
        }
        startForeground(NOTIF_ID, nb.build());
    }
}
