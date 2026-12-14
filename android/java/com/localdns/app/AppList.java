package com.localdns.app;

import android.content.Context;
import android.content.Intent;
import android.content.pm.PackageManager;
import android.content.pm.ResolveInfo;
import android.graphics.Bitmap;
import android.graphics.Canvas;
import android.graphics.drawable.Drawable;
import android.util.Base64;

import org.json.JSONArray;
import org.json.JSONObject;

import java.io.ByteArrayOutputStream;
import java.text.Collator;
import java.util.ArrayList;
import java.util.HashSet;
import java.util.List;
import java.util.Locale;

/** "Seçtiğim uygulamalar" modu için: ana ekranda simgesi olan uygulamalar, adları ve küçük simgeleriyle. */
final class AppList {
    static String json(Context c) {
        PackageManager pm = c.getPackageManager();
        Intent main = new Intent(Intent.ACTION_MAIN).addCategory(Intent.CATEGORY_LAUNCHER);
        List<ResolveInfo> all = new ArrayList<>(pm.queryIntentActivities(main, 0));
        // Android TV: uygulamalar TV başlatıcısında (LEANBACK_LAUNCHER) görünür
        all.addAll(pm.queryIntentActivities(new Intent(Intent.ACTION_MAIN).addCategory("android.intent.category.LEANBACK_LAUNCHER"), 0));
        HashSet<String> seen = new HashSet<>();
        List<String[]> rows = new ArrayList<>();
        for (ResolveInfo ri : all) {
            String pkg = ri.activityInfo.packageName;
            if (pkg.equals(c.getPackageName()) || !seen.add(pkg)) continue;
            String label;
            try {
                label = String.valueOf(pm.getApplicationLabel(pm.getApplicationInfo(pkg, 0)));
            } catch (Exception e) {
                label = String.valueOf(ri.loadLabel(pm));
            }
            String icon = "";
            try {
                icon = png(pm.getApplicationIcon(pkg));
            } catch (Exception ignored) {
            }
            rows.add(new String[]{pkg, label, icon});
        }
        final Collator col = Collator.getInstance(new Locale("tr", "TR"));
        rows.sort((x, y) -> col.compare(x[1], y[1]));
        JSONArray out = new JSONArray();
        try {
            for (String[] r : rows) out.put(new JSONObject().put("pkg", r[0]).put("name", r[1]).put("icon", r[2]));
            return new JSONObject().put("apps", out).toString();
        } catch (Exception e) {
            return "{\"apps\":[]}";
        }
    }

    private static String png(Drawable d) {
        int px = 72;
        Bitmap b = Bitmap.createBitmap(px, px, Bitmap.Config.ARGB_8888);
        Canvas cv = new Canvas(b);
        d.setBounds(0, 0, px, px);
        d.draw(cv);
        ByteArrayOutputStream bo = new ByteArrayOutputStream();
        b.compress(Bitmap.CompressFormat.PNG, 100, bo);
        b.recycle();
        return Base64.encodeToString(bo.toByteArray(), Base64.NO_WRAP);
    }
}
