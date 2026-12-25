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
import android.content.res.Configuration;
import android.content.res.Resources;
import android.media.AudioManager;
import android.os.Binder;
import android.os.Build;
import android.os.Handler;
import android.os.IBinder;
import android.os.Looper;
import android.os.PowerManager;
import android.os.SystemClock;
import android.text.format.DateFormat;
import android.text.format.DateUtils;

import org.json.JSONArray;
import org.json.JSONException;
import org.json.JSONObject;

import java.text.SimpleDateFormat;
import java.util.Date;
import java.util.Locale;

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
    private final Runnable letGo = this::release;
    private final Runnable warnAboutEnd = this::warnAboutEnd;
    private SharedPreferences settings;
    private Vault vault;
    private NotificationManager notifications;
    private Context words; // has the texts in the language in use
    private PowerManager.WakeLock awake;
    private Screen screen;
    private Client client;
    private Sound sound;
    private String shownText;

    // What the screen shows.
    long link = Phone.LinkOffline;
    JSONObject state = new JSONObject();
    Talk talk = Talk.IDLE;
    /** Whether the latest press works without holding the button. */
    boolean stickyTurn;
    // The end of the turn by the phone's own clock, and the length of the whole turn.
    private long endsAt;
    private long limit;
    private boolean warned;
    private int shownLeft;
    String talkgroup = ""; // where the user talks
    String message = "";

    @Override
    public void onCreate() {
        settings = getSharedPreferences("settings", MODE_PRIVATE);
        vault = new Vault(settings);
        notifications = getSystemService(NotificationManager.class);
        useLanguage();
        awake = getSystemService(PowerManager.class)
                .newWakeLock(PowerManager.PARTIAL_WAKE_LOCK, "lfmconnect:listening");
        awake.setReferenceCounted(false);
    }

    /** The texts come from here, also for getString. */
    @Override
    public Resources getResources() {
        return words == null ? super.getResources() : words.getResources();
    }

    /** The language of the phone may have changed. */
    @Override
    public void onConfigurationChanged(Configuration now) {
        super.onConfigurationChanged(now);
        useLanguage();
    }

    /** The user's choice, as a change to the phone's own configuration, or null without one. */
    static Configuration chosenLanguage(Context context) {
        String chosen = context.getSharedPreferences("settings", MODE_PRIVATE).getString("language", "");
        if (chosen.isEmpty()) return null;
        Configuration change = new Configuration();
        change.setLocale(Locale.forLanguageTag(chosen));
        return change;
    }

    /** Changes to the other language. The screen must be made again after this. */
    void changeLanguage() {
        String other = getString(R.string.language).equals("fi") ? "en" : "fi";
        settings.edit().putString("language", other).apply();
        message = ""; // it is in the old language
        useLanguage();
    }

    private void useLanguage() {
        Configuration change = chosenLanguage(this);
        words = change == null ? null : getBaseContext().createConfigurationContext(change);
        // A channel that exists only gets its new name.
        notifications.createNotificationChannel(new NotificationChannel(
                "listening", getString(R.string.channel_listening), NotificationManager.IMPORTANCE_LOW));
        notifications.createNotificationChannel(new NotificationChannel(
                "alerts", getString(R.string.channel_alerts), NotificationManager.IMPORTANCE_HIGH));
        if (client != null) client.setLanguage(getString(R.string.language));
        changed();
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

    /** Whether one press starts to talk and the next one stops. */
    boolean sticky() {
        return settings.getBoolean("sticky", false);
    }

    /** The talkgroup in the newest state, or null. */
    JSONObject talkgroup(String id) {
        JSONArray groups = state.optJSONArray("talkgroups");
        for (int i = 0; groups != null && i < groups.length(); i++) {
            JSONObject tg = groups.optJSONObject(i);
            if (tg != null && tg.optString("id").equals(id)) return tg;
        }
        return null;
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
        try {
            events.source = Phone.newClient(address, events);
        } catch (Exception e) {
            throw new Exception(Phone.translate(getString(R.string.language), e.getMessage()), e);
        }
        events.source.setLanguage(getString(R.string.language));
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
        Locale locale = getResources().getConfiguration().getLocales().get(0);
        String time = DateFormat.is24HourFormat(this) ? "Hm" : "hma";
        message = getString(R.string.sign_in_ends,
                new SimpleDateFormat(DateFormat.getBestDateTimePattern(locale, "EEEEdMMMM" + time), locale)
                        .format(new Date(settings.getLong("expires", 0))));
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
        message = ""; // it was about the talkgroups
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
        stickyTurn = sticky();
        endsAt = 0;
        warned = false;
        if (!sound.beginTalk()) {
            message = getString(R.string.in_call);
            talk = Talk.SPENT;
            sound.refusalTone();
            readyAgain();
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
        int left = secondsLeft();
        if (left < 0) return;
        if (!warned && endsAt - SystemClock.elapsedRealtime() <= Math.min(10_000, limit / 3)) {
            warned = true;
            sound.warningTone();
        }
        if (left != shownLeft) changed();
        shownLeft = left;
    }

    /** The time left of the user's turn, or -1 when the control node has not told it. */
    int secondsLeft() {
        if (talk != Talk.TALKING || endsAt == 0) return -1;
        return (int) Math.max(0, (endsAt - SystemClock.elapsedRealtime() + 999) / 1000);
    }

    /** After a cut, nobody lets go of a sticky button, so it is ready again after a second. */
    private void readyAgain() {
        if (stickyTurn) main.postDelayed(letGo, 1000);
    }

    void release() {
        if (!listening() || talk == Talk.IDLE) return;
        talk = Talk.IDLE;
        main.removeCallbacks(holdButton);
        main.removeCallbacks(letGo);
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
        readyAgain();
    }

    private void cut(int why) {
        spent(getString(why) + " " + getString(stickyTurn ? R.string.again_sticky : R.string.again));
    }

    private void interrupted() {
        if (!listening()) return;
        client.release();
        cut(R.string.cut);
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
        if (listening()) applyVolume(client, id);
    }

    boolean muted(String id) {
        return settings.getBoolean("muted." + id, false);
    }

    void setMuted(String id, boolean on) {
        settings.edit().putBoolean("muted." + id, on).apply();
        if (listening()) applyVolume(client, id);
        changed();
    }

    private void applyVolume(Client c, String id) {
        c.setVolume(id, muted(id) ? 0 : volume(id));
    }

    private void applyVolumes(Client c) {
        for (String key : settings.getAll().keySet()) {
            if (key.startsWith("volume.") || key.startsWith("muted.")) {
                applyVolume(c, key.substring(key.indexOf('.') + 1));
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
            long now = SystemClock.elapsedRealtime();
            post(() -> {
                try {
                    state = new JSONObject(json);
                } catch (JSONException e) {
                    throw new IllegalStateException(e); // the core has read it already
                }
                JSONObject tg = talkgroup(talkgroup);
                if (tg != null && tg.optBoolean("mine") && tg.has("talkLeftMs")) {
                    endsAt = now + tg.optLong("talkLeftMs");
                    limit = tg.optLong("talkLimit") * 1000;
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
            post(() -> {
                JSONObject tg = talkgroup(talkgroup);
                cut(tg != null && tg.optBoolean("limitReached") ? R.string.time_up : R.string.cut);
            });
        }

        @Override
        public void refused(String reason) {
            post(() -> message = getString(R.string.not_possible, reason));
        }

        @Override
        public void sessionChanged(String session) {
            post(() -> vault.save(session));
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
