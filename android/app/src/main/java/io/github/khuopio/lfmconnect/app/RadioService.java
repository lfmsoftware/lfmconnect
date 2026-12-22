// SPDX-FileCopyrightText: © 2026 Kauto Huopio OH2LFM
// SPDX-License-Identifier: GPL-2.0-or-later

package io.github.khuopio.lfmconnect.app;

import android.Manifest;
import android.annotation.SuppressLint;
import android.app.Notification;
import android.app.NotificationChannel;
import android.app.NotificationManager;
import android.app.PendingIntent;
import android.app.Service;
import android.content.Context;
import android.content.Intent;
import android.content.SharedPreferences;
import android.content.pm.PackageManager;
import android.content.pm.ServiceInfo;
import android.media.AudioManager;
import android.os.Binder;
import android.os.Build;
import android.os.Handler;
import android.os.IBinder;
import android.os.Looper;
import android.os.PowerManager;
import android.text.format.DateUtils;

import org.json.JSONArray;
import org.json.JSONException;
import org.json.JSONObject;

import io.github.khuopio.lfmconnect.phone.Client;
import io.github.khuopio.lfmconnect.phone.Listener;
import io.github.khuopio.lfmconnect.phone.Phone;

/**
 * Keeps the connection and the sound running, also when the screen is off or another app is
 * open. The screen (MainActivity) shows what this service knows. Everything except the core's
 * callbacks runs on the main thread.
 */
public final class RadioService extends Service {
    /** What the talk button is doing. */
    enum Talk { IDLE, ASKING, TALKING, SPENT }

    interface Screen {
        void changed();
    }

    final class Access extends Binder {
        RadioService service() {
            return RadioService.this;
        }
    }

    private static final int LISTENING = 1;
    private static final int ALERT = 2;
    private static final long HOLD_EVERY = 150;

    private final Handler main = new Handler(Looper.getMainLooper());
    private final Runnable holdButton = this::hold;
    private final Runnable warnAboutEnd = this::warnAboutEnd;
    private SharedPreferences settings;
    private Vault vault;
    private NotificationManager notifications;
    private PowerManager.WakeLock awake;
    private Screen screen;
    private Client client;
    private Sound sound;
    private String shownText;

    // What the screen shows.
    long link = Phone.LinkOffline;
    JSONObject state = new JSONObject();
    Talk talk = Talk.IDLE;
    String talkgroup = ""; // where the user talks
    String message = "";

    @Override
    public void onCreate() {
        settings = getSharedPreferences("settings", MODE_PRIVATE);
        vault = new Vault(settings);
        notifications = getSystemService(NotificationManager.class);
        notifications.createNotificationChannel(new NotificationChannel(
                "listening", getString(R.string.channel_listening), NotificationManager.IMPORTANCE_LOW));
        notifications.createNotificationChannel(new NotificationChannel(
                "alerts", getString(R.string.channel_alerts), NotificationManager.IMPORTANCE_HIGH));
        awake = getSystemService(PowerManager.class)
                .newWakeLock(PowerManager.PARTIAL_WAKE_LOCK, "lfmconnect:listening");
        awake.setReferenceCounted(false);
    }

    @Override
    public IBinder onBind(Intent intent) {
        return new Access();
    }

    @Override
    public int onStartCommand(Intent intent, int flags, int startId) {
        shownText = null; // Android expects the notification again after each start
        show(statusText());
        if (!listening()) stopNow(); // it was stopped while it was starting
        return START_NOT_STICKY;
    }

    @Override
    public void onDestroy() {
        stopNow();
    }

    void setScreen(Screen s) {
        screen = s;
    }

    /** Whether a tone tells that the user can talk. The refusal tones cannot be turned off. */
    boolean permitTone() {
        return settings.getBoolean("permitTone", true);
    }

    /** Plays the tone once when it is turned on, so that the user knows it. */
    void setPermitTone(boolean on) {
        settings.edit().putBoolean("permitTone", on).apply();
        if (on && listening()) sound.permitTone();
    }

    SharedPreferences settings() {
        return settings;
    }

    boolean listening() {
        return client != null;
    }

    /** Continues the sign-in from last time, if there is one. The app must be visible. */
    void resume() {
        if (listening()) return;
        String token = vault.load();
        if (token.isEmpty()) return;
        try {
            Client c = prepare(settings.getString("address", ""));
            c.setSession(token);
            c.trustCertificate(settings.getString("certificate", ""));
            listen(c);
        } catch (Exception e) {
            vault.clear();
        }
    }

    /** Makes a client for signing in. The caller signs in on another thread. */
    Client prepare(String address) throws Exception {
        Events events = new Events();
        events.source = Phone.newClient(address, events);
        return events.source;
    }

    /** Keeps a new sign-in and starts listening. The app must be visible. */
    void signedIn(Client c) {
        long now = System.currentTimeMillis();
        long expires = c.sessionExpires() * 1000;
        // A manager's sign-in lasts only 12 hours, so a day would be too early.
        long lead = expires - now > 2 * DateUtils.DAY_IN_MILLIS ? DateUtils.DAY_IN_MILLIS : DateUtils.HOUR_IN_MILLIS;
        vault.save(c.session());
        settings.edit().putString("address", c.address())
                .putLong("expires", expires).putLong("warnAt", expires - lead).apply();
        notifications.cancel(ALERT);
        listen(c);
    }

    private void warnAboutEnd() {
        if (!listening()) return;
        message = getString(R.string.sign_in_ends, DateUtils.formatDateTime(this, settings.getLong("expires", 0),
                DateUtils.FORMAT_SHOW_DATE | DateUtils.FORMAT_SHOW_TIME | DateUtils.FORMAT_SHOW_WEEKDAY));
        alert(message);
        changed();
    }

    /** Starts listening with a client that has signed in. The app must be visible. */
    @SuppressLint("WakelockTimeout") // it is held until the user signs out
    private void listen(Client c) {
        client = c;
        message = "";
        applyVolumes(c);
        c.setPlace(place());
        sound = new Sound(c, getSystemService(AudioManager.class), main, this::interrupted, this::micFailed);
        sound.start();
        awake.acquire();
        startForegroundService(new Intent(this, RadioService.class));
        c.start();
        long warnAt = settings.getLong("warnAt", 0);
        if (warnAt > 0) main.postDelayed(warnAboutEnd, Math.max(0, warnAt - System.currentTimeMillis()));
        changed();
    }

    void signOut() {
        Client c = client;
        vault.clear();
        stopNow();
        changed();
        if (c == null) return;
        new Thread(() -> {
            try {
                c.logout();
            } catch (Exception ignored) {
                // Offline. The control node ends the session by itself in time.
            }
        }).start();
    }

    private void stopNow() {
        Client c = client;
        main.removeCallbacks(warnAboutEnd);
        if (c != null) {
            release();
            client = null;
            sound.stop();
            new Thread(c::stop).start(); // waits for the connection to close
        }
        sound = null;
        state = new JSONObject();
        link = Phone.LinkOffline;
        talk = Talk.IDLE;
        shownText = null;
        if (awake.isHeld()) awake.release();
        stopForeground(STOP_FOREGROUND_REMOVE);
        stopSelf();
    }

    // ---- Talking ----

    void press(String id) {
        if (!listening() || talk != Talk.IDLE) return;
        message = "";
        talkgroup = id;
        if (!sound.beginTalk()) {
            message = getString(R.string.in_call);
            talk = Talk.SPENT;
            sound.refusalTone();
            changed();
            return;
        }
        talk = Talk.ASKING;
        client.press(id);
        sound.openMic();
        main.postDelayed(holdButton, HOLD_EVERY);
        changed();
    }

    /** Runs on the main thread on purpose: if the screen freezes, the core ends the turn. */
    private void hold() {
        if (!listening() || talk != Talk.ASKING && talk != Talk.TALKING) return;
        client.hold();
        main.postDelayed(holdButton, HOLD_EVERY);
    }

    void release() {
        if (!listening() || talk == Talk.IDLE) return;
        talk = Talk.IDLE;
        main.removeCallbacks(holdButton);
        client.release();
        sound.endTalk();
        changed();
    }

    private void spent(String text) {
        if (talk != Talk.ASKING && talk != Talk.TALKING) return;
        talk = Talk.SPENT;
        message = text;
        main.removeCallbacks(holdButton);
        sound.endTalk();
        sound.refusalTone();
    }

    private void interrupted() {
        if (!listening()) return;
        client.release();
        spent(getString(R.string.cut));
        changed();
    }

    private void micFailed() {
        if (!listening()) return;
        client.release();
        spent(getString(R.string.mic_failed));
        changed();
    }

    // ---- Settings of the user ----

    void setChannel(String radio, int channel) {
        if (!listening()) return;
        message = "";
        client.setChannel(radio, channel);
        changed();
    }

    String place() {
        return settings.getString("place", "");
    }

    void setPlace(String text) {
        settings.edit().putString("place", text).apply();
        if (listening()) client.setPlace(text);
        changed();
    }

    int volume(String id) {
        return settings.getInt("volume." + id, 100);
    }

    void setVolume(String id, int percent) {
        settings.edit().putInt("volume." + id, percent).apply();
        if (listening()) client.setVolume(id, percent);
    }

    private void applyVolumes(Client c) {
        for (String key : settings.getAll().keySet()) {
            if (key.startsWith("volume.")) {
                String id = key.substring("volume.".length());
                c.setVolume(id, volume(id));
            }
        }
    }

    // ---- What the core reports ----

    /** Passes the core's callbacks to the main thread, and drops those of an earlier client. */
    private final class Events implements Listener {
        private Client source;

        private void post(Runnable r) {
            main.post(() -> {
                if (!listening() || client != source) return;
                r.run();
                changed();
            });
        }

        @Override
        public void linkChanged(long l) {
            post(() -> link = l);
        }

        @Override
        public void stateChanged(String json) {
            post(() -> {
                try {
                    state = new JSONObject(json);
                } catch (JSONException e) {
                    throw new IllegalStateException(e); // the core has read it already
                }
            });
        }

        @Override
        public void talkPermitted() {
            post(() -> {
                if (talk != Talk.ASKING) return;
                talk = Talk.TALKING;
                if (permitTone()) sound.permitTone();
            });
        }

        @Override
        public void talkRefused(String reason) {
            post(() -> spent(getString(R.string.not_possible, reason)));
        }

        @Override
        public void talkCut() {
            post(() -> spent(getString(R.string.cut)));
        }

        @Override
        public void refused(String reason) {
            post(() -> message = getString(R.string.not_possible, reason));
        }

        @Override
        public void signedOut() {
            post(() -> {
                vault.clear();
                stopNow();
                message = getString(R.string.signed_out);
                // The user may believe that the phone is still listening.
                alert(message);
            });
        }
    }

    private void changed() {
        if (listening()) show(statusText());
        if (screen != null) screen.changed();
    }

    // ---- Notifications ----

    private String statusText() {
        if (link == Phone.LinkConnecting) return getString(R.string.link_connecting);
        if (link == Phone.LinkProblem) return getString(R.string.link_problem);
        if (link != Phone.LinkConnected) return getString(R.string.link_offline);
        JSONArray groups = state.optJSONArray("talkgroups");
        for (int i = 0; groups != null && i < groups.length(); i++) {
            JSONObject tg = groups.optJSONObject(i);
            if (tg != null && !tg.optString("talker").isEmpty()) {
                return getString(R.string.notification_talker, tg.optString("name"), tg.optString("talker"));
            }
        }
        return getString(R.string.link_connected);
    }

    private Notification.Builder notification(String channel, String text) {
        PendingIntent open = PendingIntent.getActivity(this, 0,
                new Intent(this, MainActivity.class), PendingIntent.FLAG_IMMUTABLE);
        return new Notification.Builder(this, channel)
                .setSmallIcon(R.drawable.ic_radio)
                .setContentTitle(getString(R.string.app_name))
                .setContentText(text)
                .setStyle(new Notification.BigTextStyle().bigText(text))
                .setVisibility(Notification.VISIBILITY_PRIVATE)
                .setContentIntent(open);
    }

    private void show(String text) {
        if (text.equals(shownText)) return;
        shownText = text;
        Notification n = notification("listening", text).setOngoing(true).setOnlyAlertOnce(true).build();
        if (Build.VERSION.SDK_INT >= Build.VERSION_CODES.Q) {
            startForeground(LISTENING, n, ServiceInfo.FOREGROUND_SERVICE_TYPE_MEDIA_PLAYBACK);
        } else {
            startForeground(LISTENING, n);
        }
    }

    private void alert(String text) {
        if (Build.VERSION.SDK_INT >= Build.VERSION_CODES.TIRAMISU
                && checkSelfPermission(Manifest.permission.POST_NOTIFICATIONS) != PackageManager.PERMISSION_GRANTED) {
            return;
        }
        notifications.notify(ALERT, notification("alerts", text).setAutoCancel(true).build());
    }

    static void open(Context context, android.content.ServiceConnection connection) {
        context.bindService(new Intent(context, RadioService.class), connection, BIND_AUTO_CREATE);
    }
}
