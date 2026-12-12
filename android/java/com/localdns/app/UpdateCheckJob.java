package com.localdns.app;

import android.app.Notification;
import android.app.NotificationChannel;
import android.app.NotificationManager;
import android.app.PendingIntent;
import android.app.job.JobInfo;
import android.app.job.JobParameters;
import android.app.job.JobScheduler;
import android.app.job.JobService;
import android.content.ComponentName;
import android.content.Context;
import android.content.Intent;
import android.os.Build;

import org.json.JSONArray;
import org.json.JSONObject;

/**
 * Arka planda ~12 saatte bir GitHub'daki sürümlere bakar; daha yeni bir sürüm çıktıysa (her sürüm için
 * yalnızca bir kez) bildirim gösterir. Dokununca uygulama Yardım › Güncelleme'yi açar. Hiçbir şey
 * kendiliğinden indirilmez. İş kalıcı değildir (açılışta izin istememek için): uygulama ya da VPN
 * her başladığında yeniden kurulur.
 */
public class UpdateCheckJob extends JobService {
    static final int JOB_ID = 7301;
    static final String CHANNEL = "updates";
    static final int NOTIF_ID = 3;
    static final String EXTRA_UPDATE = "openUpdate";
    private static final long PERIOD = 12L * 3600 * 1000;

    /** Ayarlar'da açıksa işi kurar (zaten kuruluysa dokunmaz); kapalıysa kaldırır. */
    static void schedule(Context c) {
        try {
            JobScheduler js = (JobScheduler) c.getSystemService(Context.JOB_SCHEDULER_SERVICE);
            if (js == null) return;
            if (!BuildConfigVersion.SELF_UPDATE || !LocalVpnService.prefs(c).getBoolean("updNotify", true)) {
                js.cancel(JOB_ID);
                return;
            }
            if (js.getPendingJob(JOB_ID) != null) return;
            js.schedule(new JobInfo.Builder(JOB_ID, new ComponentName(c, UpdateCheckJob.class))
                    .setRequiredNetworkType(JobInfo.NETWORK_TYPE_ANY)
                    .setPeriodic(PERIOD)
                    .build());
        } catch (RuntimeException ignored) {
        }
    }

    @Override
    public boolean onStartJob(final JobParameters p) {
        Thread t = new Thread(() -> {
            try {
                run(getApplicationContext());
            } finally {
                jobFinished(p, false);
            }
        }, "localdns-updjob");
        t.setDaemon(true);
        t.start();
        return true;
    }

    @Override
    public boolean onStopJob(JobParameters p) {
        return false; // bir sonraki dönemde yeniden denenir
    }

    static void run(Context c) {
        if (!LocalVpnService.prefs(c).getBoolean("updNotify", true)) return;
        String latest = latestNewer(Updater.check(BuildConfigVersion.NAME));
        if (latest != null) notifyNew(c, latest);
    }

    /** check() sonucundan en yeni ve kurulu sürümden yeni sürümün adı; yoksa null. */
    static String latestNewer(String json) {
        try {
            JSONObject o = new JSONObject(json);
            if (!o.optBoolean("available")) return null;
            JSONArray rs = o.optJSONArray("releases");
            for (int i = 0; rs != null && i < rs.length(); i++) {
                JSONObject r = rs.getJSONObject(i);
                if (r.optBoolean("newer") && Updater.validVersion(r.optString("version"))) return r.optString("version");
            }
        } catch (Exception ignored) {
        }
        return null;
    }

    /** Aynı sürüm için bir kez bildirir (uygulama içinden de çağrılır; uygulama açıksa gösterilmez). */
    @SuppressWarnings("deprecation")
    static void notifyNew(Context c, String version) {
        android.content.SharedPreferences pr = LocalVpnService.prefs(c);
        if (!pr.getBoolean("updNotify", true) || version.equals(pr.getString("notifiedVersion", ""))) return;
        if (MainActivity.visible) {
            pr.edit().putString("notifiedVersion", version).apply(); // kullanıcı zaten uygulamada, baloncuğu görüyor
            return;
        }
        try {
            L.load(c);
            NotificationManager nm = (NotificationManager) c.getSystemService(Context.NOTIFICATION_SERVICE);
            Notification.Builder nb;
            if (Build.VERSION.SDK_INT >= 26) {
                if (nm.getNotificationChannel(CHANNEL) == null) {
                    nm.createNotificationChannel(new NotificationChannel(CHANNEL, L.t("Güncellemeler", "Updates"),
                            NotificationManager.IMPORTANCE_DEFAULT));
                }
                nb = new Notification.Builder(c, CHANNEL);
            } else {
                nb = new Notification.Builder(c);
            }
            Intent i = new Intent(c, MainActivity.class).putExtra(EXTRA_UPDATE, true)
                    .addFlags(Intent.FLAG_ACTIVITY_NEW_TASK);
            PendingIntent pi = PendingIntent.getActivity(c, 5, i, PendingIntent.FLAG_IMMUTABLE | PendingIntent.FLAG_UPDATE_CURRENT);
            nb.setSmallIcon(R.drawable.ic_stat)
                    .setContentTitle(L.t("Yeni sürüm: LocalDNS v", "New version: LocalDNS v") + version)
                    .setContentText(L.t("Yenilikleri görmek ve güncellemek için dokunun.", "Tap to see what's new and update."))
                    .setColor(0xFFF59E0B).setAutoCancel(true).setContentIntent(pi);
            nm.notify(NOTIF_ID, nb.build());
            pr.edit().putString("notifiedVersion", version).apply();
        } catch (Exception ignored) {
        }
    }
}
