package com.localdns.app;

import java.io.ByteArrayOutputStream;
import java.io.IOException;
import java.io.InputStream;
import java.net.HttpURLConnection;
import java.net.URL;

import org.json.JSONArray;
import org.json.JSONException;
import org.json.JSONObject;

/** GitHub'daki son sürümü denetler; yenilik listesini sürüm açıklamasından alır. */
final class Updater {
    static final String API = "https://api.github.com/repos/utkuince07/LocalDNS/releases/latest";
    static final String APK = "https://github.com/utkuince07/LocalDNS/releases/latest/download/LocalDNS.apk";

    static String check(String cur) {
        JSONObject o = new JSONObject();
        try {
            o.put("current", cur);
            HttpURLConnection c = (HttpURLConnection) new URL(API).openConnection();
            c.setConnectTimeout(10000);
            c.setReadTimeout(15000);
            c.setRequestProperty("Accept", "application/vnd.github+json");
            c.setRequestProperty("User-Agent", "LocalDNS");
            try {
                int code = c.getResponseCode();
                if (code != 200) throw new IOException("HTTP " + code);
                JSONObject r = new JSONObject(read(c.getInputStream()));
                String latest = r.optString("tag_name").replaceFirst("^v", "");
                o.put("latest", latest);
                o.put("available", newer(latest, cur));
                JSONArray notes = new JSONArray();
                for (String l : r.optString("body").replace("\r", "").split("\n")) {
                    l = l.trim();
                    if (l.isEmpty() || l.startsWith("#") || l.startsWith("**Full Changelog")) continue;
                    l = l.replaceFirst("^[-*•]\\s*", "");
                    if (!l.isEmpty() && notes.length() < 40) notes.put(l);
                }
                o.put("notes", notes);
            } finally {
                c.disconnect();
            }
        } catch (IOException | JSONException | RuntimeException e) {
            try {
                o.put("error", "Güncelleme denetlenemedi: " + e.getMessage());
            } catch (JSONException ignored) {
            }
        }
        return o.toString();
    }

    private static String read(InputStream in) throws IOException {
        try (InputStream is = in) {
            ByteArrayOutputStream out = new ByteArrayOutputStream();
            byte[] buf = new byte[8192];
            int n;
            while ((n = is.read(buf)) > 0) {
                out.write(buf, 0, n);
                if (out.size() > (1 << 20)) throw new IOException("yanıt çok büyük");
            }
            return out.toString("UTF-8");
        }
    }

    /** a, b'den yeni mi? (2.0.10 > 2.0.9) */
    static boolean newer(String a, String b) {
        String[] x = a.split("\\."), y = b.split("\\.");
        for (int i = 0; i < Math.max(x.length, y.length); i++) {
            int p = i < x.length ? num(x[i]) : 0, q = i < y.length ? num(y[i]) : 0;
            if (p != q) return p > q;
        }
        return false;
    }

    private static int num(String s) {
        String d = s.replaceAll("[^0-9]", "");
        try {
            return d.isEmpty() ? 0 : Integer.parseInt(d);
        } catch (NumberFormatException e) {
            return 0;
        }
    }
}
