// SPDX-FileCopyrightText: © 2026 Kauto Huopio OH2LFM
// SPDX-License-Identifier: GPL-2.0-or-later

package io.github.khuopio.lfmconnect.app;

import android.Manifest;
import android.annotation.SuppressLint;
import android.app.Activity;
import android.app.AlertDialog;
import android.content.ComponentName;
import android.content.Context;
import android.content.ServiceConnection;
import android.content.SharedPreferences;
import android.content.pm.ActivityInfo;
import android.content.pm.PackageManager;
import android.content.res.ColorStateList;
import android.content.res.Configuration;
import android.graphics.Insets;
import android.graphics.drawable.GradientDrawable;
import android.media.AudioManager;
import android.os.Build;
import android.os.Bundle;
import android.os.IBinder;
import android.text.InputFilter;
import android.text.SpannableString;
import android.text.format.DateUtils;
import android.text.style.RelativeSizeSpan;
import android.view.HapticFeedbackConstants;
import android.view.MotionEvent;
import android.view.View;
import android.view.ViewGroup;
import android.view.WindowInsets;
import android.view.inputmethod.EditorInfo;
import android.view.inputmethod.InputMethodManager;
import android.widget.Button;
import android.widget.EditText;
import android.widget.FrameLayout;
import android.widget.LinearLayout;
import android.widget.SeekBar;
import android.widget.Switch;
import android.widget.TextView;

import org.json.JSONArray;
import org.json.JSONObject;

import java.io.IOException;
import java.io.InputStream;
import java.math.BigDecimal;
import java.util.ArrayList;
import java.util.HashMap;
import java.util.List;
import java.util.Map;
import java.util.NoSuchElementException;
import java.util.Scanner;

import io.github.khuopio.lfmconnect.app.RadioService.Talk;
import io.github.khuopio.lfmconnect.phone.Client;
import io.github.khuopio.lfmconnect.phone.Phone;

/** The only screen: signing in, and the talkgroups with one large talk button. */
public final class MainActivity extends Activity implements ServiceConnection {
    private RadioService service;
    private boolean visible;
    private boolean signingIn;
    private String selected = "";
    private final Map<String, Card> cards = new HashMap<>();

    private EditText address;
    private EditText name;
    private EditText password;
    private EditText code;
    private Button signIn;
    private LinearLayout list;
    private Button ptt;

    @Override
    protected void attachBaseContext(Context base) {
        super.attachBaseContext(base);
        Configuration change = RadioService.chosenLanguage(base);
        if (change != null) applyOverrideConfiguration(change);
    }

    @Override
    protected void onCreate(Bundle saved) {
        super.onCreate(saved);
        setContentView(R.layout.main);
        setVolumeControlStream(AudioManager.STREAM_MUSIC);
        keepClearOfSystemBars(findViewById(R.id.root));
        address = findViewById(R.id.address);
        name = findViewById(R.id.name);
        password = findViewById(R.id.password);
        code = findViewById(R.id.code);
        signIn = findViewById(R.id.sign_in);
        list = findViewById(R.id.talkgroups);
        ptt = findViewById(R.id.ptt);

        signIn.setOnClickListener(v -> signIn(""));
        code.setOnEditorActionListener((v, action, event) -> {
            if (action != EditorInfo.IME_ACTION_GO) return false;
            signIn("");
            return true;
        });
        findViewById(R.id.settings).setOnClickListener(v -> showSettings());
        findViewById(R.id.place).setOnClickListener(v -> editPlace());
        findViewById(R.id.about).setOnClickListener(v -> showAbout());
        findViewById(R.id.language).setOnClickListener(v -> changeLanguage());
        findViewById(R.id.about_signed_in).setOnClickListener(v -> showAbout());
        watchButton();
        arrange(getResources().getConfiguration());
        RadioService.open(this, this);
    }

    // The activity is not made again when the phone is turned, so that a turn
    // to talk, an open dialog and typed text stay.
    @Override
    public void onConfigurationChanged(Configuration now) {
        super.onConfigurationChanged(now);
        arrange(now);
    }

    /** Puts the talk button below the talkgroups on a tall screen, and beside them on a wide one. */
    private void arrange(Configuration now) {
        boolean wide = now.orientation == Configuration.ORIENTATION_LANDSCAPE;
        int full = LinearLayout.LayoutParams.MATCH_PARENT;
        ((LinearLayout) findViewById(R.id.talk)).setOrientation(wide ? LinearLayout.HORIZONTAL : LinearLayout.VERTICAL);
        findViewById(R.id.talk_main).setLayoutParams(wide
                ? new LinearLayout.LayoutParams(0, full, 3) : new LinearLayout.LayoutParams(full, 0, 1));
        findViewById(R.id.talk_button).setLayoutParams(wide
                ? new LinearLayout.LayoutParams(0, full, 2)
                : new LinearLayout.LayoutParams(full, dp(196)));
    }

    private static void keepClearOfSystemBars(View root) {
        root.setOnApplyWindowInsetsListener((v, insets) -> {
            if (Build.VERSION.SDK_INT >= Build.VERSION_CODES.R) {
                Insets i = insets.getInsets(WindowInsets.Type.systemBars()
                        | WindowInsets.Type.displayCutout() | WindowInsets.Type.ime());
                v.setPadding(i.left, i.top, i.right, i.bottom);
                return WindowInsets.CONSUMED;
            }
            v.setPadding(insets.getSystemWindowInsetLeft(), insets.getSystemWindowInsetTop(),
                    insets.getSystemWindowInsetRight(), insets.getSystemWindowInsetBottom());
            return insets.consumeSystemWindowInsets();
        });
    }

    @Override
    public void onServiceConnected(ComponentName component, IBinder binder) {
        service = ((RadioService.Access) binder).service();
        service.setScreen(this::render);
        SharedPreferences s = service.settings();
        // They are filled in already after a change of language.
        if (address.length() == 0) address.setText(s.getString("address", "").replaceFirst("^https://", ""));
        if (name.length() == 0) name.setText(s.getString("name", ""));
        selected = s.getString("selected", "");
        if (visible) service.resume();
        render();
    }

    @Override
    public void onServiceDisconnected(ComponentName component) {
        service = null;
    }

    @Override
    protected void onStart() {
        super.onStart();
        visible = true;
        if (service != null) service.resume();
        render();
    }

    @Override
    protected void onPause() {
        release();
        super.onPause();
    }

    @Override
    protected void onStop() {
        visible = false;
        super.onStop();
    }

    @Override
    public void onWindowFocusChanged(boolean focused) {
        super.onWindowFocusChanged(focused);
        // The window also loses the focus for a moment when the phone is turned. A
        // sticky turn goes on, and ends in onPause() if the user leaves the app.
        if (!focused && !stickyTurn()) release();
    }

    @Override
    protected void onDestroy() {
        if (service != null) service.setScreen(null);
        unbindService(this);
        super.onDestroy();
    }

    // ---- Signing in ----

    private void signIn(String certificate) {
        if (service == null || signingIn) return;
        String user = name.getText().toString().trim();
        String secret = password.getText().toString();
        String oneTime = code.getText().toString().trim();
        if (address.getText().toString().trim().isEmpty() || user.isEmpty() || secret.isEmpty()) {
            loginMessage(getString(R.string.fill_in));
            return;
        }
        Client client;
        try {
            client = service.prepare(address.getText().toString());
        } catch (Exception e) {
            loginMessage(sentence(e.getMessage()));
            return;
        }
        client.trustCertificate(certificate);
        signingIn = true;
        service.message = "";
        render();
        new Thread(() -> {
            String error = null;
            try {
                client.login(user, secret, oneTime, Build.MODEL);
            } catch (Exception e) {
                error = sentence(e.getMessage());
            }
            String result = error;
            runOnUiThread(() -> signedIn(client, user, certificate, result));
        }).start();
    }

    private void signedIn(Client client, String user, String certificate, String error) {
        signingIn = false;
        if (service == null || isDestroyed()) return;
        if (error == null) {
            service.settings().edit().putString("name", user).putString("certificate", certificate).apply();
            password.setText("");
            code.setText("");
            service.signedIn(client);
            getSystemService(InputMethodManager.class).hideSoftInputFromWindow(code.getWindowToken(), 0);
            askPermissions();
            return;
        }
        service.message = error;
        render();
        String unknown = client.untrustedCertificate();
        if (BuildConfig.DEBUG && !unknown.isEmpty()) {
            new AlertDialog.Builder(this)
                    .setTitle(R.string.certificate_title)
                    .setMessage(getString(R.string.certificate_text, unknown))
                    .setPositiveButton(R.string.certificate_accept, (d, w) -> signIn(unknown))
                    .setNegativeButton(R.string.cancel, null)
                    .show();
        }
    }

    private void loginMessage(String text) {
        service.message = text;
        render();
    }

    private void changeLanguage() {
        if (service == null || signingIn) return;
        release();
        service.changeLanguage();
        recreate();
    }

    private void showAbout() {
        new AlertDialog.Builder(this)
                .setTitle(getString(R.string.about_title, BuildConfig.VERSION_NAME))
                .setMessage(R.string.about_text)
                .setPositiveButton(R.string.close, null)
                .setNeutralButton(R.string.licences, (d, w) -> showLicences())
                .show();
    }

    /** Shows the licences of LFMconnect and of the work of others in it. The build collects them. */
    private void showLicences() {
        String text;
        try (InputStream in = getAssets().open("licences.txt"); Scanner s = new Scanner(in, "UTF-8")) {
            text = s.useDelimiter("\\A").next();
        } catch (IOException | NoSuchElementException e) {
            text = e.toString();
        }
        new AlertDialog.Builder(this)
                .setTitle(R.string.licences)
                .setMessage(text)
                .setPositiveButton(R.string.close, null)
                .show();
    }

    /** Turns the core's error text into a sentence. */
    private static String sentence(String text) {
        if (text == null || text.isEmpty()) return "";
        String end = text.endsWith(".") ? "" : ".";
        return Character.toUpperCase(text.charAt(0)) + text.substring(1) + end;
    }

    private void askPermissions() {
        List<String> wanted = new ArrayList<>();
        wanted.add(Manifest.permission.RECORD_AUDIO);
        if (Build.VERSION.SDK_INT >= Build.VERSION_CODES.TIRAMISU) {
            wanted.add(Manifest.permission.POST_NOTIFICATIONS);
        }
        wanted.removeIf(p -> checkSelfPermission(p) == PackageManager.PERMISSION_GRANTED);
        if (!wanted.isEmpty()) requestPermissions(wanted.toArray(new String[0]), 1);
    }

    // ---- Talking ----

    @SuppressLint("ClickableViewAccessibility") // it must be held, so a click has no meaning
    private void watchButton() {
        ptt.setOnTouchListener((v, event) -> {
            switch (event.getActionMasked()) {
                case MotionEvent.ACTION_DOWN:
                    v.setPressed(true);
                    // Turning the screen would take the button from under the finger and end the turn.
                    setRequestedOrientation(ActivityInfo.SCREEN_ORIENTATION_LOCKED);
                    if (stickyTurn()) stopSticky();
                    else press();
                    return true;
                case MotionEvent.ACTION_UP:
                case MotionEvent.ACTION_CANCEL:
                    v.setPressed(false);
                    setRequestedOrientation(ActivityInfo.SCREEN_ORIENTATION_UNSPECIFIED);
                    if (!stickyTurn()) release();
                    return true;
                default:
                    return true;
            }
        });
    }

    private void press() {
        if (service == null || service.link != Phone.LinkConnected || !canTalk(selected)) return;
        if (checkSelfPermission(Manifest.permission.RECORD_AUDIO) != PackageManager.PERMISSION_GRANTED) {
            service.message = getString(R.string.mic_needed);
            requestPermissions(new String[] {Manifest.permission.RECORD_AUDIO}, 1);
            render();
            return;
        }
        service.press(selected);
    }

    /** Whether a turn is under way that ends with the next press. */
    private boolean stickyTurn() {
        return service != null && service.talk != Talk.IDLE && service.stickyTurn;
    }

    /** Ends a sticky turn. Just after a cut, the user may have meant to stop, so nothing starts. */
    private void stopSticky() {
        if (service.talk != Talk.SPENT) release();
    }

    private void release() {
        if (service != null) service.release();
    }

    private boolean canTalk(String id) {
        JSONObject tg = talkgroup(id);
        return tg != null && tg.optBoolean("canTalk");
    }

    private JSONObject talkgroup(String id) {
        return service.talkgroup(id);
    }

    private void select(String id) {
        // Choosing another talkgroup must not move a turn that is under way.
        if (service == null || service.talk != Talk.IDLE) return;
        keepSelected(id);
        render();
    }

    private void keepSelected(String id) {
        selected = id;
        service.settings().edit().putString("selected", id).apply();
    }

    // ---- Showing ----

    private Talk shownTalk = Talk.IDLE;

    private void render() {
        if (service == null) return;
        boolean listening = service.listening();
        findViewById(R.id.login).setVisibility(listening ? View.GONE : View.VISIBLE);
        findViewById(R.id.talk).setVisibility(listening ? View.VISIBLE : View.GONE);
        setMessage(findViewById(listening ? R.id.message : R.id.login_message), service.message);
        signIn.setEnabled(!signingIn);
        signIn.setText(signingIn ? R.string.signing_in : R.string.sign_in);
        if (!listening) {
            list.removeAllViews();
            cards.clear();
            return;
        }

        String cluster = service.state.optString("cluster");
        String handle = service.state.optString("handle");
        ((TextView) findViewById(R.id.cluster)).setText(cluster.isEmpty() ? getString(R.string.app_name) : cluster);
        int link = service.link == Phone.LinkConnected ? R.string.link_connected
                : service.link == Phone.LinkConnecting ? R.string.link_connecting
                : service.link == Phone.LinkProblem ? R.string.link_problem : R.string.link_offline;
        setText(findViewById(R.id.link), handle.isEmpty() ? getString(link) : handle + " · " + getString(link));

        String place = service.place();
        setText(findViewById(R.id.place),
                place.isEmpty() ? getString(R.string.place_unset) : getString(R.string.place_set, place));

        JSONArray groups = service.state.optJSONArray("talkgroups");
        boolean arrived = groups != null;
        if (groups == null) groups = new JSONArray(); // nothing has arrived yet
        else if (groups.length() == 0) setMessage(findViewById(R.id.message), getString(R.string.empty));
        if (!service.settings().contains("selected")) {
            // The first time, one talkgroup is ready for talking.
            if (groups.length() > 0) keepSelected(groups.optJSONObject(0).optString("id"));
        } else if (arrived && !selected.isEmpty() && talkgroup(selected) == null) {
            // It was deleted, or the user was removed from it. The next press must
            // not go to people the user did not choose, so the user chooses again.
            keepSelected("");
        }
        renderCards(groups);
        renderButton();
    }

    private void renderCards(JSONArray groups) {
        Map<String, Card> gone = new HashMap<>(cards);
        for (int i = 0; i < groups.length(); i++) {
            JSONObject tg = groups.optJSONObject(i);
            String id = tg.optString("id");
            gone.remove(id);
            Card card = cards.get(id);
            if (card == null) {
                card = new Card(id);
                cards.put(id, card);
                list.addView(card.root);
            }
            card.show(tg);
        }
        for (Map.Entry<String, Card> e : gone.entrySet()) {
            list.removeView(e.getValue().root);
            cards.remove(e.getKey());
        }
    }

    private void renderButton() {
        JSONObject tg = talkgroup(selected);
        boolean choose = selected.isEmpty() && !cards.isEmpty();
        setText(findViewById(R.id.target), choose ? getString(R.string.choose_help) : tg == null ? "" : tg.optString("name"));
        boolean usable = service.link == Phone.LinkConnected && canTalk(selected);
        int text = service.sticky() ? R.string.ptt_press : R.string.ptt_hold;
        String more = "";
        int color = R.color.accent;
        switch (service.talk) {
            case ASKING:
                text = R.string.ptt_wait;
                color = R.color.busy;
                break;
            case TALKING:
                text = R.string.ptt_talk;
                if (service.stickyTurn) more = "\n" + getString(R.string.ptt_stop);
                int left = service.secondsLeft();
                if (left >= 0) more += (more.isEmpty() ? "\n" : " · ") + DateUtils.formatElapsedTime(left);
                color = R.color.talking;
                break;
            case SPENT:
                text = service.stickyTurn ? R.string.ptt_wait : R.string.ptt_release;
                color = R.color.disabled;
                break;
            default:
                if (usable) break;
                text = service.link != Phone.LinkConnected ? R.string.ptt_no_link
                        : choose ? R.string.ptt_choose : R.string.ptt_listen_only;
                color = R.color.disabled;
        }
        SpannableString label = new SpannableString(getString(text) + more);
        label.setSpan(new RelativeSizeSpan(0.7f), label.length() - more.length(), label.length(), 0);
        ptt.setText(label);
        // Otherwise the screen turns off during a sticky turn, and that ends it.
        ptt.setKeepScreenOn(service.talk == Talk.ASKING || service.talk == Talk.TALKING);
        ptt.setBackgroundTintList(ColorStateList.valueOf(getColor(color)));
        if (service.talk != shownTalk) {
            shownTalk = service.talk;
            if (shownTalk == Talk.TALKING) ptt.performHapticFeedback(HapticFeedbackConstants.VIRTUAL_KEY);
            if (shownTalk == Talk.SPENT) ptt.performHapticFeedback(HapticFeedbackConstants.LONG_PRESS);
        }
    }

    private static void setMessage(TextView view, String text) {
        setText(view, text);
        view.setVisibility(text.isEmpty() ? View.GONE : View.VISIBLE);
    }

    /** Leaves equal text alone, so that a screen reader does not repeat it. */
    private static void setText(TextView view, String text) {
        if (!text.contentEquals(view.getText())) view.setText(text);
    }

    private int dp(int n) {
        return Math.round(n * getResources().getDisplayMetrics().density);
    }

    /** One talkgroup in the list. */
    private final class Card {
        final View root = getLayoutInflater().inflate(R.layout.talkgroup, list, false);
        private final TextView title = root.findViewById(R.id.tg_name);
        private final TextView network = root.findViewById(R.id.tg_network);
        private final TextView status = root.findViewById(R.id.tg_status);
        private final LinearLayout radios = root.findViewById(R.id.tg_radios);
        private final TextView terminals = root.findViewById(R.id.tg_terminals);
        private final SeekBar volume = root.findViewById(R.id.tg_volume);
        private final Button mute = root.findViewById(R.id.tg_mute);

        Card(String id) {
            root.setOnClickListener(v -> select(id));
            volume.setProgress(service.volume(id));
            volume.setOnSeekBarChangeListener(new SeekBar.OnSeekBarChangeListener() {
                @Override
                public void onProgressChanged(SeekBar bar, int percent, boolean byUser) {
                    if (byUser && service != null) service.setVolume(id, percent);
                }

                @Override
                public void onStartTrackingTouch(SeekBar bar) { }

                @Override
                public void onStopTrackingTouch(SeekBar bar) { }
            });
            mute.setOnClickListener(v -> {
                if (service != null) service.setMuted(id, !service.muted(id));
            });
        }

        void show(JSONObject tg) {
            String id = tg.optString("id");
            setText(title, tg.optString("name"));
            setText(network, tg.optString("network"));
            volume.setContentDescription(getString(R.string.volume_of, tg.optString("name")));
            boolean silent = service.muted(id);
            setText(mute, getString(silent ? R.string.muted : R.string.mute));
            mute.setContentDescription(getString(silent ? R.string.muted_of : R.string.mute_of, tg.optString("name")));
            mute.setTextColor(getColor(silent ? R.color.on_accent : R.color.text));
            mute.setBackgroundTintList(ColorStateList.valueOf(getColor(silent ? R.color.busy : R.color.border)));

            String talker = tg.optString("talker");
            String text = getString(R.string.idle);
            int color = R.color.dim;
            String muted = mutedRadios(tg.optJSONArray("radios"));
            if (service.link != Phone.LinkConnected) {
                text = getString(R.string.offline);
            } else if (tg.optBoolean("mine")) {
                text = getString(R.string.you_talk);
                color = R.color.talking;
            } else if (!talker.isEmpty() && service.talk != Talk.IDLE && id.equals(service.talkgroup)) {
                text = getString(R.string.busy, talker);
                color = R.color.busy;
            } else if (!talker.isEmpty()) {
                text = getString(R.string.receiving, talker);
                color = R.color.receiving;
            } else if (!muted.isEmpty()) {
                text = muted;
                color = R.color.busy;
            }
            setText(status, text);
            status.setTextColor(getColor(color));

            boolean chosen = id.equals(selected);
            root.setSelected(chosen);
            int edge = color != R.color.dim ? color : chosen ? R.color.accent : R.color.border;
            GradientDrawable box = (GradientDrawable) root.getBackground().mutate();
            box.setStroke(dp(chosen ? 3 : 1), getColor(edge));

            JSONArray rs = tg.optJSONArray("radios");
            int n = rs == null ? 0 : rs.length();
            while (radios.getChildCount() > n) radios.removeViewAt(n);
            while (radios.getChildCount() < n) getLayoutInflater().inflate(R.layout.radio, radios, true);
            for (int i = 0; i < n; i++) showRadio((ViewGroup) radios.getChildAt(i), rs.optJSONObject(i));

            // Without a connection, nobody knows who is there.
            setMessage(terminals, service.link == Phone.LinkConnected ? terminalLines(tg.optJSONArray("terminals")) : "");
        }

        /** The radios that received for too long, and are muted until their channel clears. */
        private String mutedRadios(JSONArray rs) {
            StringBuilder names = new StringBuilder();
            for (int i = 0; rs != null && i < rs.length(); i++) {
                JSONObject r = rs.optJSONObject(i);
                if (!r.optBoolean("timedOut")) continue;
                if (names.length() > 0) names.append(", ");
                names.append(getString(R.string.radio_timeout, r.optString("name")));
            }
            return names.toString();
        }

        private String terminalLines(JSONArray ts) {
            StringBuilder lines = new StringBuilder();
            for (int i = 0; ts != null && i < ts.length(); i++) {
                JSONObject t = ts.optJSONObject(i);
                String line = t.optString("name");
                String place = t.optString("place");
                if (!place.isEmpty()) line = getString(R.string.terminal_place, line, place);
                if (t.optBoolean("self")) line = getString(R.string.terminal_self, line);
                if (lines.length() > 0) lines.append('\n');
                lines.append(line);
            }
            return lines.toString();
        }

        private void showRadio(ViewGroup row, JSONObject r) {
            boolean online = r.optBoolean("online") && service.link == Phone.LinkConnected;
            int text = !online ? R.string.radio_offline
                    : !r.optBoolean("deviceOk") ? R.string.radio_no_interface
                    : r.optBoolean("transmitting") ? R.string.radio_transmitting
                    : r.optBoolean("timedOut") ? R.string.radio_muted
                    : r.optBoolean("receiving") ? R.string.radio_receiving : R.string.radio_ready;
            setText(row.findViewById(R.id.radio_text),
                    getString(R.string.radio_line, r.optString("name"), getString(text)));
            Button channel = row.findViewById(R.id.radio_channel);
            JSONObject current = r.optJSONObject("current");
            // A radio with one channel here stays on the one set on it by hand.
            boolean several = r.optInt("channels") > 1;
            channel.setVisibility(online && (several || current != null) ? View.VISIBLE : View.GONE);
            setText(channel, current != null ? channelText(current) : getString(R.string.channel, r.optInt("channel")));
            boolean canChange = several && r.optBoolean("canChannel") && !r.optBoolean("transmitting");
            channel.setEnabled(canChange);
            channel.setTextColor(getColor(canChange ? R.color.accent : R.color.dim));
            channel.setOnClickListener(v -> chooseChannel(r));
        }
    }

    private void showSettings() {
        if (service == null) return;
        View view = getLayoutInflater().inflate(R.layout.settings, list, false);
        AlertDialog dialog = new AlertDialog.Builder(this)
                .setTitle(R.string.settings)
                .setView(view)
                .setPositiveButton(R.string.close, null)
                .create();
        Switch tone = view.findViewById(R.id.permit_tone);
        tone.setChecked(service.permitTone());
        tone.setOnCheckedChangeListener((v, on) -> {
            if (service != null) service.setPermitTone(on);
        });
        Switch sticky = view.findViewById(R.id.sticky);
        sticky.setChecked(service.sticky());
        sticky.setOnCheckedChangeListener((v, on) -> {
            if (service == null) return;
            service.settings().edit().putBoolean("sticky", on).apply();
            render();
        });
        view.findViewById(R.id.settings_place).setOnClickListener(v -> {
            dialog.dismiss();
            editPlace();
        });
        view.findViewById(R.id.settings_language).setOnClickListener(v -> {
            dialog.dismiss();
            changeLanguage();
        });
        view.findViewById(R.id.settings_about).setOnClickListener(v -> {
            dialog.dismiss();
            showAbout();
        });
        view.findViewById(R.id.sign_out).setOnClickListener(v -> {
            dialog.dismiss();
            if (service != null) service.signOut();
        });
        dialog.show();
    }

    private void editPlace() {
        if (service == null) return;
        EditText field = new EditText(this);
        field.setSingleLine();
        field.setText(service.place());
        field.setHint(R.string.place);
        field.setFilters(new InputFilter[] {new InputFilter.LengthFilter(40)}); // the control node's limit
        FrameLayout box = new FrameLayout(this);
        box.setPadding(dp(20), dp(8), dp(20), 0);
        box.addView(field);
        new AlertDialog.Builder(this)
                .setTitle(R.string.place)
                .setMessage(R.string.place_help)
                .setView(box)
                .setPositiveButton(R.string.save, (d, w) -> {
                    if (service != null) service.setPlace(field.getText().toString().trim());
                })
                .setNegativeButton(R.string.cancel, null)
                .show();
    }

    /** A channel's tactical name, if it has one, and always its official name. */
    private String channelName(JSONObject channel) {
        String name = channel.optString("name");
        String tactical = channel.optString("tacticalName");
        return tactical.isEmpty() ? name : getString(R.string.channel_tactical, tactical, name);
    }

    /** A channel's names, with its frequency or frequency pair. */
    private String channelText(JSONObject channel) {
        String name = channelName(channel);
        long rx = channel.optLong("rx");
        long tx = channel.optLong("tx");
        if (tx == 0) return getString(R.string.channel_listen_only, name, mhz(rx));
        if (tx == rx) return getString(R.string.channel_simplex, name, mhz(rx));
        return getString(R.string.channel_duplex, name, mhz(rx), mhz(tx));
    }

    /** At least three decimals, and more only when the frequency needs them. */
    private String mhz(long hertz) {
        BigDecimal f = BigDecimal.valueOf(hertz, 6).stripTrailingZeros();
        String text = (f.scale() < 3 ? f.setScale(3) : f).toPlainString();
        return getString(R.string.language).equals("fi") ? text.replace('.', ',') : text;
    }

    private void chooseChannel(JSONObject radio) {
        // The control node refuses channels that are missing from the list.
        JSONArray described = radio.optJSONArray("channelList");
        int n = described != null ? described.length() : radio.optInt("channels");
        String[] names = new String[n];
        int[] numbers = new int[n];
        int now = -1;
        for (int i = 0; i < n; i++) {
            JSONObject c = described == null ? null : described.optJSONObject(i);
            numbers[i] = c == null ? i + 1 : c.optInt("number");
            names[i] = c == null ? getString(R.string.channel, i + 1)
                    : getString(R.string.channel_choice, numbers[i], channelName(c));
            if (numbers[i] == radio.optInt("channel")) now = i;
        }
        new AlertDialog.Builder(this)
                .setTitle(getString(R.string.channel_of, radio.optString("name")))
                .setSingleChoiceItems(names, now, (d, which) -> {
                    if (service != null) service.setChannel(radio.optString("id"), numbers[which]);
                    d.dismiss();
                })
                .setNegativeButton(R.string.cancel, null)
                .show();
    }
}
