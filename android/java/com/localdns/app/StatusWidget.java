package com.localdns.app;

import android.app.PendingIntent;
import android.appwidget.AppWidgetManager;
import android.appwidget.AppWidgetProvider;
import android.content.BroadcastReceiver;
import android.content.ComponentName;
import android.content.Context;
import android.content.Intent;
import android.net.VpnService;
import android.widget.RemoteViews;

/** Ana ekran widget'ı: durum + tek dokunuşla bağlan / kes (hızlı ayar kutucuğuyla aynı davranış). */
public class StatusWidget extends AppWidgetProvider {

    static boolean active(String s) {
        return "on".equals(s) || "connecting".equals(s) || "paused".equals(s);
    }

    /** Bağlantı durumu değişince çağrılır (ToggleTile.refresh üzerinden). */
    static void refresh(Context c) {
        try {
            AppWidgetManager m = AppWidgetManager.getInstance(c);
            int[] ids = m.getAppWidgetIds(new ComponentName(c, StatusWidget.class));
            if (ids != null && ids.length > 0) draw(c, m, ids);
        } catch (Exception ignored) {
        }
    }

    @Override
    public void onUpdate(Context c, AppWidgetManager m, int[] ids) {
        draw(c, m, ids);
    }

    static void draw(Context c, AppWidgetManager m, int[] ids) {
        L.load(c);
        String s = LocalVpnService.state;
        boolean on = active(s);
        RemoteViews v = new RemoteViews(c.getPackageName(), R.layout.widget);
        v.setTextViewText(R.id.w_state, "on".equals(s) ? L.t("Bağlı", "Connected")
                : "connecting".equals(s) ? L.t("Bağlanıyor…", "Connecting…")
                : "paused".equals(s) ? L.t("Duraklatıldı", "Paused") : L.t("Kapalı", "Off"));
        v.setImageViewResource(R.id.w_dot, "on".equals(s) ? R.drawable.widget_dot_on : R.drawable.widget_dot_off);
        v.setTextViewText(R.id.w_btn, on ? L.t("Kes", "Disconnect") : L.t("Bağlan", "Connect"));
        int fl = PendingIntent.FLAG_IMMUTABLE | PendingIntent.FLAG_UPDATE_CURRENT;
        PendingIntent pi;
        if (!on && VpnService.prepare(c) != null) {
            // İlk sefer: VPN onayı uygulama penceresinde istenir
            Intent i = new Intent().setClassName(c, MainActivity.TILE_ALIAS)
                    .addFlags(Intent.FLAG_ACTIVITY_NEW_TASK)
                    .putExtra(MainActivity.EXTRA_CONNECT, true);
            pi = PendingIntent.getActivity(c, 7, i, fl);
        } else {
            pi = PendingIntent.getBroadcast(c, 7, new Intent(c, Toggle.class), fl);
        }
        v.setOnClickPendingIntent(R.id.w_root, pi);
        m.updateAppWidget(ids, v);
    }

    /** Widget'a dokununca (dışa kapalı: başka uygulamalar bağlantıyı açıp kapatamaz). */
    public static class Toggle extends BroadcastReceiver {
        @Override
        public void onReceive(Context c, Intent i) {
            if (active(LocalVpnService.state)) {
                LocalVpnService.stop(c);
            } else if (VpnService.prepare(c) == null) {
                LocalVpnService.start(c, LocalVpnService.savedMode(c));
            }
            refresh(c);
        }
    }
}
