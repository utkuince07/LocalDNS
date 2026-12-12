package com.localdns.app;

import android.content.Context;

/** Uygulama dili (Ayarlar › Görünüm): bildirimler ve hata metinleri için. */
final class L {
    static volatile boolean en = false;

    /** Arayüz dilleri (app.html'deki LANGS). Bildirimler Türkçe ya da İngilizcedir; diğer dillerde İngilizce. */
    static final String[] LANGS = {"tr", "en", "es", "de", "fr", "pt", "it", "ru", "ar", "zh", "ja", "ko", "hi", "bn", "id", "vi"};

    static boolean valid(String l) {
        for (String x : LANGS) if (x.equals(l)) return true;
        return false;
    }

    static void set(String l) {
        en = !"tr".equals(l);
    }

    static void load(Context c) {
        set(LocalVpnService.prefs(c).getString("lang", "tr"));
    }

    static String t(String tr, String english) {
        return en ? english : tr;
    }
}
