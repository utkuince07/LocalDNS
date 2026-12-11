package com.localdns.app;

import android.app.PendingIntent;
import android.content.BroadcastReceiver;
import android.content.Context;
import android.content.Intent;
import android.content.pm.PackageInstaller;
import android.net.VpnService;
import android.os.Build;

import java.io.File;
import java.io.FileInputStream;
import java.io.FileOutputStream;
import java.io.IOException;
import java.io.InputStream;
import java.io.OutputStream;
import java.net.HttpURLConnection;
import java.net.URL;
import java.security.MessageDigest;

/**
 * Uygulama içi güncelleme (Windows'taki gibi): seçilen sürümün APK'sı uygulamanın kendi önbelleğine indirilir
 * (İndirilenler'e ya da tarayıcıya değil), GitHub sürümündeki SHA256SUMS.txt ile doğrulanır ve Android'in
 * PackageInstaller'ı ile kurulur. Aynı imza anahtarıyla imzalandığı için ayarlar korunur.
 *
 * Android ilk seferde "bu kaynaktan uygulama yüklemeye izin ver" ve kurulum onayı ister. Android 12 ve üstünde,
 * LocalDNS bir kez kendini güncelledikten sonra sonraki güncellemeler onay sormadan da kurulabilir.
 * Bağlıyken güncellenirse yeni sürüm açılınca bağlantı kendiliğinden yeniden kurulur.
 */
final class SelfUpdate {
    static final String ACTION_STATUS = "com.localdns.app.INSTALL_STATUS";

    // Arayüzün okuduğu durum
    static volatile String state = ""; // "" | indiriliyor | doğrulanıyor | kuruluyor | onay | hata
    static volatile String target = "";
    static volatile int progress = 0; // 0-100
    static volatile String error = "";

    static boolean busy() {
        return state.equals("indiriliyor") || state.equals("doğrulanıyor") || state.equals("kuruluyor");
    }

    static void start(final Context ctx, final String version) {
        // Yalnızca daha yeni sürüm kurulur (eski sürüme dönülmez)
        if (busy() || !Updater.validVersion(version) || !Updater.newer(version, BuildConfigVersion.NAME)) return;
        final Context app = ctx.getApplicationContext();
        target = version;
        error = "";
        progress = 0;
        state = "indiriliyor";
        Thread t = new Thread(() -> {
            File apk = new File(app.getCacheDir(), "update.apk");
            try {
                String sums = fetchText(Updater.DL + version + "/SHA256SUMS.txt");
                String want = null;
                for (String l : sums.split("\n")) {
                    String[] f = l.trim().split("\\s+");
                    if (f.length == 2 && f[1].replace("*", "").equals("LocalDNS.apk")) want = f[0].toLowerCase(java.util.Locale.ROOT);
                }
                if (want == null || !want.matches("[0-9a-f]{64}")) throw new IOException("sürümde sağlama toplamı yok");
                download(Updater.apkUrl(version), apk);
                state = "doğrulanıyor";
                if (!want.equals(sha256(apk))) throw new IOException("indirilen dosya bozuk (sağlama toplamı tutmuyor)");
                state = "kuruluyor";
                install(app, apk);
            } catch (Exception e) {
                apk.delete();
                error = e.getMessage() != null ? e.getMessage() : e.toString();
                state = "hata";
            }
        }, "localdns-selfupdate");
        t.setDaemon(true);
        t.start();
    }

    private static HttpURLConnection open(String u) throws IOException {
        HttpURLConnection c = (HttpURLConnection) new URL(u).openConnection();
        c.setConnectTimeout(15000);
        c.setReadTimeout(30000);
        c.setInstanceFollowRedirects(true);
        c.setRequestProperty("User-Agent", "LocalDNS");
        int code = c.getResponseCode();
        if (code != 200) {
            c.disconnect();
            throw new IOException("HTTP " + code);
        }
        return c;
    }

    private static String fetchText(String u) throws IOException {
        HttpURLConnection c = open(u);
        try (InputStream in = c.getInputStream()) {
            byte[] buf = new byte[65536];
            int n, total = 0;
            java.io.ByteArrayOutputStream out = new java.io.ByteArrayOutputStream();
            while ((n = in.read(buf)) > 0) {
                out.write(buf, 0, n);
                if ((total += n) > 65536) throw new IOException("yanıt çok büyük");
            }
            return out.toString("UTF-8");
        } finally {
            c.disconnect();
        }
    }

    private static void download(String u, File to) throws IOException {
        HttpURLConnection c = open(u);
        try (InputStream in = c.getInputStream(); OutputStream out = new FileOutputStream(to)) {
            long len = c.getContentLengthLong(), got = 0;
            byte[] buf = new byte[65536];
            int n;
            while ((n = in.read(buf)) > 0) {
                out.write(buf, 0, n);
                got += n;
                if (got > (200L << 20)) throw new IOException("dosya çok büyük");
                if (len > 0) progress = (int) (got * 100 / len);
            }
            progress = 100;
        } finally {
            c.disconnect();
        }
    }

    private static String sha256(File f) throws Exception {
        MessageDigest md = MessageDigest.getInstance("SHA-256");
        try (InputStream in = new FileInputStream(f)) {
            byte[] buf = new byte[65536];
            int n;
            while ((n = in.read(buf)) > 0) md.update(buf, 0, n);
        }
        StringBuilder sb = new StringBuilder();
        for (byte b : md.digest()) sb.append(String.format("%02x", b));
        return sb.toString();
    }

    private static void install(Context app, File apk) throws IOException {
        PackageInstaller pi = app.getPackageManager().getPackageInstaller();
        PackageInstaller.SessionParams p = new PackageInstaller.SessionParams(PackageInstaller.SessionParams.MODE_FULL_INSTALL);
        p.setAppPackageName(app.getPackageName());
        p.setSize(apk.length());
        if (Build.VERSION.SDK_INT >= 31) p.setRequireUserAction(PackageInstaller.SessionParams.USER_ACTION_NOT_REQUIRED);
        // Bağlıysa yeni sürüm açılınca yeniden bağlansın
        LocalVpnService.prefs(app).edit().putBoolean("reconnectAfterUpdate", "on".equals(LocalVpnService.state)).apply();
        int id = pi.createSession(p);
        PackageInstaller.Session s = pi.openSession(id);
        try {
            try (OutputStream out = s.openWrite("LocalDNS.apk", 0, apk.length()); InputStream in = new FileInputStream(apk)) {
                byte[] buf = new byte[65536];
                int n;
                while ((n = in.read(buf)) > 0) out.write(buf, 0, n);
                s.fsync(out);
            }
            Intent i = new Intent(app, InstallReceiver.class).setAction(ACTION_STATUS);
            int fl = PendingIntent.FLAG_UPDATE_CURRENT | (Build.VERSION.SDK_INT >= 31 ? PendingIntent.FLAG_MUTABLE : 0);
            s.commit(PendingIntent.getBroadcast(app, id, i, fl).getIntentSender());
        } catch (IOException | RuntimeException e) {
            s.abandon();
            throw e;
        } finally {
            s.close();
            apk.delete();
        }
    }

    /** Kurulum sonucu: onay gerekiyorsa sistemin onay ekranı açılır; hata olursa arayüze yazılır. */
    public static final class InstallReceiver extends BroadcastReceiver {
        @Override
        public void onReceive(Context ctx, Intent intent) {
            int st = intent.getIntExtra(PackageInstaller.EXTRA_STATUS, PackageInstaller.STATUS_FAILURE);
            if (st == PackageInstaller.STATUS_PENDING_USER_ACTION) {
                Intent confirm = intent.getParcelableExtra(Intent.EXTRA_INTENT);
                if (confirm != null) {
                    state = "onay";
                    confirm.addFlags(Intent.FLAG_ACTIVITY_NEW_TASK);
                    try {
                        ctx.startActivity(confirm);
                    } catch (Exception e) {
                        error = "Kurulum onayı açılamadı: " + e.getMessage();
                        state = "hata";
                    }
                }
            } else if (st == PackageInstaller.STATUS_SUCCESS) {
                state = ""; // yeni sürüm bu süreci kapatır
            } else {
                LocalVpnService.prefs(ctx).edit().remove("reconnectAfterUpdate").apply();
                String msg = intent.getStringExtra(PackageInstaller.EXTRA_STATUS_MESSAGE);
                error = st == PackageInstaller.STATUS_FAILURE_ABORTED ? "Kurulum iptal edildi."
                        : st == PackageInstaller.STATUS_FAILURE_CONFLICT || st == PackageInstaller.STATUS_FAILURE_INCOMPATIBLE
                        ? "Kurulamadı: imza ya da sürüm uyuşmuyor." + (msg != null ? " (" + msg + ")" : "")
                        : st == PackageInstaller.STATUS_FAILURE_STORAGE ? "Kurulamadı: telefonda yer yok."
                        : "Kurulamadı" + (msg != null ? ": " + msg : ".");
                state = "hata";
            }
        }
    }

    /** Yeni sürüm kurulunca: güncellemeden önce bağlıysa yeniden bağlan. */
    public static final class UpdatedReceiver extends BroadcastReceiver {
        @Override
        public void onReceive(Context ctx, Intent intent) {
            if (!Intent.ACTION_MY_PACKAGE_REPLACED.equals(intent.getAction())) return;
            android.content.SharedPreferences pr = LocalVpnService.prefs(ctx);
            boolean again = pr.getBoolean("reconnectAfterUpdate", false);
            pr.edit().remove("reconnectAfterUpdate").apply();
            if (again && VpnService.prepare(ctx) == null) {
                try {
                    LocalVpnService.start(ctx, LocalVpnService.savedMode(ctx));
                } catch (Exception ignored) {
                }
            }
        }
    }
}
