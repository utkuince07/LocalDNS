package com.localdns.app;

import android.content.Context;
import android.net.LocalServerSocket;
import android.net.LocalSocket;
import android.net.LocalSocketAddress;
import android.os.ParcelFileDescriptor;

import java.io.BufferedReader;
import java.io.FileDescriptor;
import java.io.IOException;
import java.io.InputStreamReader;
import java.io.OutputStream;
import java.util.TimeZone;

/**
 * Go motorunu (lib/ABI/liblocaldns.so, aslında çalıştırılabilir bir ikili) ayrı süreç olarak çalıştırır,
 * VPN'in TUN dosya tanıtıcısını soyut bir unix soketi üzerinden ona verir ve her saniye yazdığı durum
 * satırını (JSON) okur.
 */
final class Engine {
    interface Listener {
        void onExit(Engine e, String reason);
    }

    interface Alerts {
        void onAlert(String title, String text, boolean bad);
    }

    private final Alerts alerts;

    private long alertSeen = -1; // motorun son uyarı numarası (ilk durum satırındaki eski uyarı gösterilmez)

    private final Listener listener;
    private Process proc;
    private OutputStream stdin;
    private volatile String status = "{}";
    private volatile String siteTest = "";
    private volatile String doctor = "";
    private volatile String fatal = null;
    private volatile boolean stopping = false;

    Engine(Listener l, Alerts a) {
        listener = l;
        alerts = a;
    }

    String status() {
        return status;
    }

    String siteTest() {
        return siteTest;
    }

    String doctor() {
        return doctor;
    }

    /** Motora tek satırlık komut gönderir (ör. site testi). */
    synchronized boolean command(String line) {
        if (stdin == null || line.indexOf('\n') >= 0 || line.indexOf('\r') >= 0) return false;
        try {
            stdin.write((line + "\n").getBytes("UTF-8"));
            stdin.flush();
            return true;
        } catch (IOException e) {
            return false;
        }
    }

    void start(Context ctx, ParcelFileDescriptor tun, String mode) throws IOException {
        // Tahmin edilemez soket adı (başka uygulamalar önceden bağlanmaya çalışmasın)
        byte[] rnd = new byte[16];
        new java.security.SecureRandom().nextBytes(rnd);
        StringBuilder sb = new StringBuilder("localdns-");
        for (byte b : rnd) sb.append(String.format("%02x", b));
        final String name = sb.toString();
        LocalServerSocket srv = new LocalServerSocket(name); // soyut ad alanı
        try {
            String exe = ctx.getApplicationInfo().nativeLibraryDir + "/liblocaldns.so";
            int tz = TimeZone.getDefault().getOffset(System.currentTimeMillis()) / 1000;
            android.content.SharedPreferences pr = LocalVpnService.prefs(ctx);
            ProcessBuilder pb = new ProcessBuilder(exe, "-sock", name, "-mode", mode, "-tz", String.valueOf(tz),
                    "-dns", pr.getString("dns", "cloudflare"), "-dns-custom", pr.getString("dnsCustom", ""),
                    "-adblock", LocalVpnService.adblock(ctx), "-adallow", pr.getString("adAllow", ""),
                    "-threat=" + LocalVpnService.threat(ctx), "-dns-auto=" + pr.getBoolean("dnsAuto", false),
                    "-lang", "tr".equals(pr.getString("lang", "tr")) ? "tr" : "en", "-isp", ispDns(ctx));
            env(ctx, pb);
            pb.redirectErrorStream(true);
            proc = pb.start();
            stdin = proc.getOutputStream(); // açık kaldığı sürece motor çalışır; uygulama ölürse motor da kapanır
            watchIsp(ctx);
            final Process p = proc;
            Thread reader = new Thread(() -> readLoop(p), "localdns-engine");
            reader.setDaemon(true);
            reader.start();

            // Motor bağlanmazsa accept() sonsuza dek beklemesin: 10 sn sonra kendimiz bağlanıp uyandırırız
            final boolean[] connected = {false};
            Thread watchdog = new Thread(() -> {
                try {
                    Thread.sleep(10000);
                } catch (InterruptedException ignored) {
                    return;
                }
                synchronized (connected) {
                    if (connected[0]) return;
                }
                try (LocalSocket poke = new LocalSocket()) {
                    poke.connect(new LocalSocketAddress(name));
                } catch (IOException ignored) {
                }
            });
            watchdog.setDaemon(true);
            watchdog.start();

            LocalSocket s = srv.accept();
            synchronized (connected) {
                connected[0] = true;
            }
            watchdog.interrupt();
            try {
                // Bağlanan taraf kendi uygulamamız değilse VPN arayüzünü asla verme
                if (s.getPeerCredentials().getUid() != android.os.Process.myUid())
                    throw new IOException("Yabancı bir uygulama motor soketine bağlandı");
                if (!isAlive()) throw new IOException(fatal != null ? fatal : "Motor başlatılamadı");
                s.setFileDescriptorsForSend(new FileDescriptor[]{tun.getFileDescriptor()});
                s.getOutputStream().write(1);
                s.getOutputStream().flush();
                s.setSoTimeout(10000);
                if (s.getInputStream().read() != 1) throw new IOException("Motor VPN arayüzünü alamadı");
            } finally {
                s.close();
            }
        } catch (IOException e) {
            stop();
            throw e;
        } finally {
            srv.close();
        }
    }

    /**
     * VPN dışındaki ağın (Wi‑Fi / mobil veri) DNS sunucuları, virgülle. Motor bunlarla engelli siteleri algılar ve
     * engelsiz sitelerde sağlayıcının yakındaki (CDN) sunucusunu kullanır. Bulunamazsa "".
     */
    static String ispDns(Context ctx) {
        StringBuilder sb = new StringBuilder();
        try {
            android.net.ConnectivityManager cm = (android.net.ConnectivityManager) ctx.getSystemService(Context.CONNECTIVITY_SERVICE);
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
        return sb.toString();
    }

    // Ağ değişince (Wi‑Fi <-> mobil veri) motora yeni sağlayıcı DNS'i bildirilir
    private android.net.ConnectivityManager.NetworkCallback ispCb;
    private Context ispCtx;

    static final class IspWatch extends android.net.ConnectivityManager.NetworkCallback {
        private final Engine e;
        private final Context ctx;
        private String last = null;

        IspWatch(Engine e, Context ctx) {
            this.e = e;
            this.ctx = ctx;
        }

        @Override
        public void onLinkPropertiesChanged(android.net.Network n, android.net.LinkProperties lp) {
            String now = ispDns(ctx);
            if (now.equals(last)) return;
            if (last != null) e.command("isp " + now);
            last = now;
        }
    }

    private void watchIsp(Context ctx) {
        if (android.os.Build.VERSION.SDK_INT < 24) return;
        try {
            android.net.ConnectivityManager cm = (android.net.ConnectivityManager) ctx.getSystemService(Context.CONNECTIVITY_SERVICE);
            ispCtx = ctx.getApplicationContext();
            ispCb = new IspWatch(this, ispCtx);
            // Uygulamanın kendisi VPN'den geçmediği için varsayılan ağı gerçek ağdır
            cm.registerDefaultNetworkCallback(ispCb);
        } catch (Exception e) {
            ispCb = null;
        }
    }

    private void unwatchIsp() {
        if (ispCb == null || ispCtx == null) return;
        try {
            ((android.net.ConnectivityManager) ispCtx.getSystemService(Context.CONNECTIVITY_SERVICE)).unregisterNetworkCallback(ispCb);
        } catch (Exception ignored) {
        }
        ispCb = null;
    }

    private static void env(Context ctx, ProcessBuilder pb) {
        pb.environment().put("LOCALAPPDATA", ctx.getFilesDir().getAbsolutePath());
        pb.environment().put("TMPDIR", ctx.getCacheDir().getAbsolutePath());
        pb.environment().put("SSL_CERT_DIR", "/apex/com.android.conscrypt/cacerts:/system/etc/security/cacerts");
    }

    /**
     * DNS hız ölçümü: motoru VPN'siz, yalnızca ölçüm için çalıştırır (uygulamanın kendisi VPN'den geçmez,
     * böylece telefonun gerçek ağından ölçülür). Dönüş: {"speed":[...]} satırı ya da hata için "".
     */
    static String speedTest(Context ctx) {
        try {
            android.content.SharedPreferences pr = LocalVpnService.prefs(ctx);
            ProcessBuilder pb = new ProcessBuilder(ctx.getApplicationInfo().nativeLibraryDir + "/liblocaldns.so",
                    "-speedtest", "-dns-custom", pr.getString("dnsCustom", ""));
            env(ctx, pb);
            pb.redirectErrorStream(true);
            Process p = pb.start();
            String out = "";
            try (BufferedReader r = new BufferedReader(new InputStreamReader(p.getInputStream(), "UTF-8"))) {
                String line;
                while ((line = r.readLine()) != null) {
                    if (line.startsWith("{\"speed\"")) out = line;
                }
            }
            p.waitFor();
            return out;
        } catch (Exception e) {
            return "";
        }
    }

    private void checkAlert(String line) {
        try {
            org.json.JSONObject a = new org.json.JSONObject(line).optJSONObject("alert");
            long id = a != null ? a.optLong("id", 0) : 0;
            if (alertSeen < 0) {
                alertSeen = id;
                return;
            }
            if (id > alertSeen) {
                alertSeen = id;
                if (alerts != null) alerts.onAlert(a.optString("title"), a.optString("text"), a.optBoolean("bad"));
            }
        } catch (org.json.JSONException ignored) {
        }
    }

    private void readLoop(Process p) {
        String reason = null;
        try (BufferedReader r = new BufferedReader(new InputStreamReader(p.getInputStream(), "UTF-8"))) {
            String line;
            while ((line = r.readLine()) != null) {
                if (line.startsWith("{\"fatal\"")) {
                    try {
                        fatal = new org.json.JSONObject(line).optString("fatal");
                    } catch (org.json.JSONException ignored) {
                    }
                    reason = fatal;
                } else if (line.startsWith("{\"sitetest\"")) {
                    siteTest = line;
                } else if (line.startsWith("{\"doctor\"")) {
                    doctor = line;
                } else if (line.startsWith("{")) {
                    status = line;
                    checkAlert(line);
                }
            }
        } catch (IOException ignored) {
        }
        try {
            int code = p.waitFor();
            if (reason == null) reason = "Motor durdu (kod " + code + ")";
        } catch (InterruptedException ignored) {
        }
        if (!stopping && listener != null) listener.onExit(this, reason);
    }

    boolean isAlive() {
        if (proc == null) return false;
        try {
            proc.exitValue();
            return false;
        } catch (IllegalThreadStateException e) {
            return true;
        }
    }

    void stop() {
        stopping = true;
        unwatchIsp();
        if (proc == null) return;
        try {
            if (stdin != null) stdin.close(); // motor kendini temiz kapatır
        } catch (IOException ignored) {
        }
        final Process p = proc;
        Thread t = new Thread(() -> {
            try {
                Thread.sleep(1500);
            } catch (InterruptedException ignored) {
            }
            p.destroy();
        });
        t.setDaemon(true);
        t.start();
    }
}
