package com.localdns.app;

import android.content.Context;
import android.content.SharedPreferences;
import android.net.Uri;

import org.json.JSONArray;
import org.json.JSONObject;

import java.io.ByteArrayOutputStream;
import java.io.InputStream;
import java.io.OutputStream;
import java.text.SimpleDateFormat;
import java.util.Date;
import java.util.Locale;

/**
 * Ayarları dışa / içe aktarma. Windows ile aynı dosya biçimi ({"app":"LocalDNS","format":1,...}); bir platformda
 * olmayan ayarlar (Windows'taki ses düzeltmesi, Android'deki uygulama listesi) diğerinde yok sayılır.
 */
final class Settings {
    static volatile String msg = "";

    static String fileName() {
        return "LocalDNS-ayarlar-" + new SimpleDateFormat("yyyy-MM-dd", Locale.ROOT).format(new Date()) + ".json";
    }

    private static JSONArray list(String csv) {
        JSONArray a = new JSONArray();
        for (String x : csv.split(",")) if (!x.trim().isEmpty()) a.put(x.trim());
        return a;
    }

    static String write(Context c, Uri uri) {
        SharedPreferences p = LocalVpnService.prefs(c);
        try {
            JSONObject o = new JSONObject()
                    .put("app", "LocalDNS").put("format", 1)
                    .put("mode", LocalVpnService.savedMode(c))
                    .put("dns", list(p.getString("dns", "cloudflare")))
                    .put("dnsCustom", p.getString("dnsCustom", ""))
                    .put("dnsAuto", p.getBoolean("dnsAuto", false))
                    .put("adBlock", p.getBoolean("adOn", false))
                    .put("adLevel", p.getString("adLevel", "normal"))
                    .put("adAllow", list(p.getString("adAllow", "")))
                    .put("threat", p.getBoolean("threat", false))
                    .put("autoConnect", p.getBoolean("autoConnect", false))
                    .put("notify", p.getBoolean("notify", true))
                    .put("updNotify", p.getBoolean("updNotify", true))
                    .put("netMode", p.getString("netMode", "off"))
                    .put("theme", p.getString("theme", "dark"))
                    .put("lang", p.getString("lang", "tr"))
                    .put("apps", list(p.getString("apps", "")));
            try (OutputStream out = c.getContentResolver().openOutputStream(uri, "wt")) {
                if (out == null) throw new Exception();
                out.write(o.toString(2).getBytes("UTF-8"));
            }
            return L.t("Ayarlar kaydedildi.", "Settings saved.");
        } catch (Exception e) {
            return "!" + L.t("Dosya yazılamadı.", "Could not write the file.");
        }
    }

    static String read(Context c, Uri uri) {
        JSONObject o;
        try (InputStream in = c.getContentResolver().openInputStream(uri)) {
            if (in == null) throw new Exception();
            ByteArrayOutputStream bo = new ByteArrayOutputStream();
            byte[] buf = new byte[8192];
            int n;
            while ((n = in.read(buf)) > 0) {
                bo.write(buf, 0, n);
                if (bo.size() > 1 << 20) throw new Exception();
            }
            o = new JSONObject(bo.toString("UTF-8"));
            if (!"LocalDNS".equals(o.optString("app"))) throw new Exception();
        } catch (Exception e) {
            return "!" + L.t("Bu bir LocalDNS ayar dosyası değil.", "This is not a LocalDNS settings file.");
        }
        SharedPreferences.Editor ed = LocalVpnService.prefs(c).edit();
        String m = o.optString("mode");
        if (!m.isEmpty()) ed.putString("mode", LocalVpnService.cleanMode(m)); // eski "discord" ve Windows modları -> "all"
        String custom = "";
        JSONArray d = o.optJSONArray("dns");
        if (d != null) {
            StringBuilder sb = new StringBuilder();
            for (int i = 0; i < d.length(); i++) {
                String id = d.optString(i);
                if ((id.equals("cloudflare") || id.equals("google") || id.equals("quad9") || id.equals("adguard")) && sb.indexOf(id) < 0)
                    sb.append(sb.length() > 0 ? "," : "").append(id);
            }
            String cu = o.optString("dnsCustom", "");
            if (!cu.startsWith("https://") || cu.length() > 300 || cu.matches(".*\\s.*")) cu = "";
            if (sb.length() == 0 && cu.isEmpty()) sb.append("cloudflare");
            ed.putString("dns", sb.toString()).putString("dnsCustom", cu);
            custom = cu;
        }
        if (o.has("dnsAuto")) ed.putBoolean("dnsAuto", o.optBoolean("dnsAuto"));
        if (o.has("adBlock")) ed.putBoolean("adOn", o.optBoolean("adBlock"));
        if (o.has("adLevel")) ed.putString("adLevel", "pro".equals(o.optString("adLevel")) ? "pro" : "normal");
        JSONArray al = o.optJSONArray("adAllow");
        if (al != null) {
            StringBuilder sb = new StringBuilder();
            for (int i = 0; i < al.length() && sb.length() < 2000; i++) {
                String h = al.optString(i).trim().toLowerCase(Locale.ROOT);
                if (h.isEmpty() || h.length() > 253 || !h.matches("[a-z0-9.:/?#=&%_@~+-]+")) continue;
                sb.append(sb.length() > 0 ? "," : "").append(h);
            }
            ed.putString("adAllow", sb.toString());
        }
        if (o.has("threat")) ed.putBoolean("threat", o.optBoolean("threat"));
        if (o.has("autoConnect")) ed.putBoolean("autoConnect", o.optBoolean("autoConnect"));
        if (o.has("notify")) ed.putBoolean("notify", o.optBoolean("notify"));
        if (o.has("updNotify")) ed.putBoolean("updNotify", o.optBoolean("updNotify"));
        String nm = o.optString("netMode");
        if (nm.equals("off") || nm.equals("wifi") || nm.equals("cell")) ed.putString("netMode", nm);
        String th = o.optString("theme");
        if (th.equals("dark") || th.equals("light") || th.equals("system")) ed.putString("theme", th);
        String lg = o.optString("lang");
        if (L.valid(lg)) {
            ed.putString("lang", lg);
            L.set(lg);
        }
        JSONArray ap = o.optJSONArray("apps");
        if (ap != null) {
            StringBuilder sb = new StringBuilder();
            for (int i = 0; i < ap.length() && sb.length() < 8000; i++) {
                String pk = ap.optString(i).trim();
                if (pk.matches("[A-Za-z0-9_.]{1,200}") && !pk.equals(c.getPackageName())) sb.append(sb.length() > 0 ? "," : "").append(pk);
            }
            ed.putString("apps", sb.toString());
        }
        ed.apply();
        UpdateCheckJob.schedule(c);
        // Başkasından gelen dosya DNS'i kendi sunucusuna yönlendirebilir: kullanıcı hangi sunucunun kullanılacağını görsün
        if (!custom.isEmpty()) return "+" + L.t("Ayarlar içe aktarıldı. DNS sunucusu artık: ", "Settings imported. DNS server is now: ") + custom;
        return "+" + L.t("Ayarlar içe aktarıldı.", "Settings imported.");
    }
}
