package com.localdns.app;

import android.app.Notification;
import android.app.NotificationChannel;
import android.app.NotificationManager;
import android.app.PendingIntent;
import android.content.Context;
import android.content.Intent;
import android.content.SharedPreferences;
import android.content.pm.PackageManager;
import android.net.VpnService;
import android.os.Build;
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
    private static final int NOTIF_ID = 1;

    // Arayüzün okuduğu durum
    static volatile String state = "off"; // off | connecting | on | error
    static volatile String mode = "discord";
    static volatile long since = 0;
    static volatile String error = "";
    static volatile Engine engine;

    private ParcelFileDescriptor tun;
    private final Object lock = new Object();

    static SharedPreferences prefs(Context c) {
        return c.getSharedPreferences("localdns", MODE_PRIVATE);
    }

    static String savedMode(Context c) {
        String m = prefs(c).getString("mode", "discord");
        return "all".equals(m) ? "all" : "discord";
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
        if (ACTION_STOP.equals(action)) {
            showNotification("Bağlantı kesiliyor…", false);
            new Thread(() -> {
                teardown();
                state = "off";
                finish();
            }).start();
            return START_NOT_STICKY;
        }
        // ACTION_START ya da sistemin "her zaman açık VPN" ile başlatması (intent'siz)
        final String m = intent != null && intent.getStringExtra(EXTRA_MODE) != null
                ? intent.getStringExtra(EXTRA_MODE) : savedMode(this);
        state = "connecting";
        mode = m;
        error = "";
        showNotification("Bağlanıyor…", false);
        ToggleTile.refresh(this);
        new Thread(() -> connect(m), "localdns-connect").start();
        return START_NOT_STICKY;
    }

    private void connect(String m) {
        synchronized (lock) {
            teardown();
            try {
                if ("discord".equals(m) && !discordInstalled(this)) {
                    throw new Exception("Discord uygulaması bu telefonda bulunamadı. \"Tüm uygulamalar\" modunu deneyin.");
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
                if ("discord".equals(m) && adblock(this).isEmpty()) b.addAllowedApplication(DISCORD);
                else b.addDisallowedApplication(getPackageName());
                if (Build.VERSION.SDK_INT >= 29) b.setMetered(false);
                b.setBlocking(true);
                tun = b.establish();
                if (tun == null) throw new Exception("VPN izni yok. Uygulamadan yeniden bağlanın.");
                Engine e = new Engine((dead, reason) -> onEngineExit(dead, reason));
                e.start(this, tun, m);
                engine = e;
                since = System.currentTimeMillis();
                state = "on";
                showNotification("Bağlı · " + ("discord".equals(m) ? "Discord uygulaması" : "Tüm uygulamalar"), true);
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
        synchronized (lock) {
            if (dead != engine) return;
            engine = null;
            closeTun();
            error = reason;
            state = "error";
        }
        finish();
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
        if (Build.VERSION.SDK_INT >= 24) stopForeground(STOP_FOREGROUND_REMOVE);
        else stopForeground(true);
        stopSelf();
        ToggleTile.refresh(this);
    }

    @Override
    public void onRevoke() {
        // Kullanıcı başka bir VPN açtı ya da ayarlardan kapattı
        teardown();
        error = "VPN başka bir uygulama ya da ayarlar tarafından kapatıldı.";
        state = "error";
        finish();
    }

    @Override
    public void onDestroy() {
        teardown();
        if ("on".equals(state) || "connecting".equals(state)) state = "off";
        ToggleTile.refresh(this);
        super.onDestroy();
    }

    private PendingIntent openAppIntent() {
        Intent i = new Intent(this, MainActivity.class).addFlags(Intent.FLAG_ACTIVITY_NEW_TASK);
        return PendingIntent.getActivity(this, 0, i, PendingIntent.FLAG_IMMUTABLE | PendingIntent.FLAG_UPDATE_CURRENT);
    }

    @SuppressWarnings("deprecation")
    private void showNotification(String text, boolean withStop) {
        NotificationManager nm = (NotificationManager) getSystemService(NOTIFICATION_SERVICE);
        Notification.Builder nb;
        if (Build.VERSION.SDK_INT >= 26) {
            if (nm.getNotificationChannel(CHANNEL) == null) {
                NotificationChannel ch = new NotificationChannel(CHANNEL, "Bağlantı durumu", NotificationManager.IMPORTANCE_LOW);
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
            nb.addAction(new Notification.Action.Builder(null, "Bağlantıyı kes", stop).build());
        }
        startForeground(NOTIF_ID, nb.build());
    }
}
