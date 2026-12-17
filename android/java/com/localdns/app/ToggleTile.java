package com.localdns.app;

import android.content.ComponentName;
import android.content.Context;
import android.content.Intent;
import android.net.VpnService;
import android.service.quicksettings.Tile;
import android.service.quicksettings.TileService;

/** Bildirim panelindeki hızlı ayar kutucuğu: tek dokunuşla bağlan / kes. */
public class ToggleTile extends TileService {
    private static String lastLogged = "";

    static void refresh(Context c) {
        // Durum değişimi sistem kaydına (yalnızca adb ile okunur; site adı içermez). Uçtan uca deneme bunu izler.
        String s = LocalVpnService.state;
        if (!s.equals(lastLogged)) {
            lastLogged = s;
            android.util.Log.i("LocalDNS", "durum=" + s);
        }
        StatusWidget.refresh(c);
        try {
            TileService.requestListeningState(c, new ComponentName(c, ToggleTile.class));
        } catch (Exception ignored) {
        }
    }

    @Override
    public void onStartListening() {
        update();
    }

    @Override
    @SuppressWarnings("deprecation")
    public void onClick() {
        String s = LocalVpnService.state;
        if ("on".equals(s) || "connecting".equals(s) || "paused".equals(s)) {
            LocalVpnService.stop(this);
        } else if (VpnService.prepare(this) != null) {
            // İlk sefer: VPN onayı uygulama penceresinde istenir
            Intent i = new Intent().setClassName(this, MainActivity.TILE_ALIAS)
                    .addFlags(Intent.FLAG_ACTIVITY_NEW_TASK)
                    .putExtra(MainActivity.EXTRA_CONNECT, true);
            startActivityAndCollapse(i);
        } else {
            LocalVpnService.start(this, LocalVpnService.savedMode(this));
        }
        update();
    }

    private void update() {
        Tile t = getQsTile();
        if (t == null) return;
        String s = LocalVpnService.state;
        L.load(this);
        boolean on = "on".equals(s) || "connecting".equals(s) || "paused".equals(s);
        t.setState(on ? Tile.STATE_ACTIVE : Tile.STATE_INACTIVE);
        t.setLabel("LocalDNS");
        if (android.os.Build.VERSION.SDK_INT >= 29) {
            t.setSubtitle("on".equals(s) ? L.t("Bağlı", "Connected") : "connecting".equals(s) ? L.t("Bağlanıyor…", "Connecting…")
                    : "paused".equals(s) ? L.t("Duraklatıldı", "Paused") : L.t("Kapalı", "Off"));
        }
        t.updateTile();
    }
}
