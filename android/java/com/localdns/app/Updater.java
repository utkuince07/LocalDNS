package com.localdns.app;

import java.io.ByteArrayOutputStream;
import java.io.IOException;
import java.io.InputStream;
import java.net.HttpURLConnection;
import java.net.URL;

import org.json.JSONArray;
import org.json.JSONException;
import org.json.JSONObject;

/** Kullanıcı "Güncellemeleri denetle"ye basınca GitHub'daki sürümleri yenilikleriyle listeler; hiçbir şey kendiliğinden indirilmez. */
final class Updater {
    static final String API = "https://api.github.com/repos/utkuince07/LocalDNS/releases?per_page=20";
    static final String DL = "https://github.com/utkuince07/LocalDNS/releases/download/v";

    static boolean validVersion(String v) {
        return v != null && v.matches("\\d+\\.\\d+\\.\\d+");
    }

    static String apkUrl(String v) {
        return DL + v + "/LocalDNS.apk";
    }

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
                JSONArray rs = new JSONArray(read(c.getInputStream()));
                JSONArray out = new JSONArray();
                boolean available = false;
                for (int i = 0; i < rs.length(); i++) {
                    JSONObject r = rs.getJSONObject(i);
                    String tag = r.optString("tag_name");
                    if (r.optBoolean("draft") || r.optBoolean("prerelease") || !tag.startsWith("v")) continue;
                    String v = tag.substring(1);
                    if (!validVersion(v)) continue; // biçimi bozuk etiketler (ör. v2.02) listelenmez
                    boolean hasApk = false;
                    JSONArray as = r.optJSONArray("assets");
                    for (int j = 0; as != null && j < as.length(); j++) {
                        if ("LocalDNS.apk".equals(as.getJSONObject(j).optString("name"))) hasApk = true;
                    }
                    JSONArray notes = new JSONArray();
                    for (String l : r.optString("body").replace("\r", "").split("\n")) {
                        l = l.trim();
                        if (l.isEmpty() || l.startsWith("#") || l.startsWith("**Full Changelog")) continue;
                        l = l.replaceFirst("^[-*•]\\s*", "");
                        if (!l.isEmpty() && notes.length() < 40) notes.put(l);
                    }
                    boolean nw = newer(v, cur);
                    available |= nw;
                    String date = r.optString("published_at");
                    out.put(new JSONObject().put("version", v).put("date", date.length() >= 10 ? date.substring(0, 10) : "")
                            .put("notes", notes).put("newer", nw).put("current", v.equals(cur)).put("apk", hasApk));
                }
                o.put("releases", out);
                o.put("available", available);
            } finally {
                c.disconnect();
            }
        } catch (IOException | JSONException | RuntimeException e) {
            try {
                o.put("error", "Güncellemeler denetlenemedi: " + e.getMessage());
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
