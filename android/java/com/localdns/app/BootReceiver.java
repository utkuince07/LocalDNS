package com.localdns.app;

import android.content.BroadcastReceiver;
import android.content.Context;
import android.content.Intent;
import android.net.VpnService;

/**
 * Telefon açılınca bağlanır; yalnızca Ayarlar'daki "Telefon açılınca bağlan" anahtarı açıksa.
 * Anahtar kapalıysa hiçbir şey yapmaz, kullanıcı uygulamadan elle bağlanır.
 */
public final class BootReceiver extends BroadcastReceiver {
    @Override
    public void onReceive(Context ctx, Intent intent) {
        String a = intent.getAction();
        if (!Intent.ACTION_BOOT_COMPLETED.equals(a)) return;
        if (!LocalVpnService.prefs(ctx).getBoolean("autoBoot", false)) return;
        if (!"off".equals(LocalVpnService.state) && !"error".equals(LocalVpnService.state)) return;
        if (VpnService.prepare(ctx) != null) return; // VPN izni henüz verilmemiş: önce uygulamadan bir kez bağlanılmalı
        try {
            LocalVpnService.start(ctx, LocalVpnService.savedMode(ctx));
        } catch (Exception ignored) {
        }
    }
}
