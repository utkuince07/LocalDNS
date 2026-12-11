package com.localdns.app;

import android.content.Context;

/** Uygulama dili (Ayarlar › Görünüm): bildirimler ve hata metinleri için. */
final class L {
    static volatile boolean en = false;

    static void load(Context c) {
        en = "en".equals(LocalVpnService.prefs(c).getString("lang", "tr"));
    }

    static String t(String tr, String english) {
        return en ? english : tr;
    }
}
