package com.localdns.app;

import android.graphics.Bitmap;
import android.webkit.WebResourceRequest;
import android.webkit.WebView;
import android.webkit.WebViewClient;

/** WebView yalnızca uygulamanın kendi sayfasını gösterir; başka her adrese gitme engellenir. */
final class LockedClient extends WebViewClient {
    static final String HOME = "file:///android_asset/app.html";
    volatile boolean trusted = false;

    static boolean ours(String url) {
        return url != null && (url.equals(HOME) || url.startsWith(HOME + "#") || url.startsWith(HOME + "?"));
    }

    @Override
    public boolean shouldOverrideUrlLoading(WebView v, WebResourceRequest r) {
        return !ours(r.getUrl().toString());
    }

    @Override
    @SuppressWarnings("deprecation")
    public boolean shouldOverrideUrlLoading(WebView v, String url) {
        return !ours(url);
    }

    @Override
    public void onPageStarted(WebView v, String url, Bitmap icon) {
        trusted = ours(url);
        super.onPageStarted(v, url, icon);
    }
}
