// SPDX-FileCopyrightText: © 2026 Kauto Huopio OH2LFM
// SPDX-License-Identifier: GPL-2.0-or-later

package io.github.khuopio.lfmconnect.app;

import android.annotation.SuppressLint;
import android.media.AudioAttributes;
import android.media.AudioFocusRequest;
import android.media.AudioFormat;
import android.media.AudioManager;
import android.media.AudioRecord;
import android.media.AudioTrack;
import android.media.MediaRecorder;
import android.media.ToneGenerator;
import android.os.Handler;
import android.os.SystemClock;
import android.util.Log;

import java.util.Arrays;
import java.util.concurrent.ExecutorService;
import java.util.concurrent.Executors;

import io.github.khuopio.lfmconnect.phone.Client;

/** Connects the shared core to the phone's loudspeaker and microphone. */
final class Sound {
    private static final String TAG = "LFMconnect";
    private static final int RATE = 48000;
    private static final int FRAME_BYTES = RATE / 50 * 2; // 20 ms of 16-bit mono

    private final Client client;
    private final AudioManager manager;
    private final Runnable interrupted;
    private final Runnable micFailed;
    private final Handler main;
    private final AudioAttributes attributes = new AudioAttributes.Builder()
            .setUsage(AudioAttributes.USAGE_MEDIA)
            .setContentType(AudioAttributes.CONTENT_TYPE_SPEECH)
            .build();
    private final AudioFocusRequest focus;
    private final ExecutorService mic = Executors.newSingleThreadExecutor();
    private final Thread speaker = new Thread(this::play, "speaker");
    private final ToneGenerator tones;

    private volatile boolean running = true;
    private volatile boolean silenced;
    private int users;

    /**
     * @param interrupted runs on the main thread when a phone call or another app takes the sound
     * @param micFailed   runs on the main thread when the microphone cannot be opened
     */
    Sound(Client client, AudioManager manager, Handler main, Runnable interrupted, Runnable micFailed) {
        this.client = client;
        this.manager = manager;
        this.main = main;
        this.interrupted = interrupted;
        this.micFailed = micFailed;
        // Other apps pause their music and speech while there is radio traffic.
        focus = new AudioFocusRequest.Builder(AudioManager.AUDIOFOCUS_GAIN_TRANSIENT)
                .setAudioAttributes(attributes)
                .setOnAudioFocusChangeListener(this::focusChanged, main)
                .build();
        ToneGenerator t = null;
        try {
            t = new ToneGenerator(AudioManager.STREAM_MUSIC, 60);
        } catch (RuntimeException e) {
            Log.w(TAG, "no tones", e); // the screen still shows what happens
        }
        tones = t;
    }

    void start() {
        speaker.start();
    }

    void stop() {
        running = false;
        mic.shutdown();
        if (tones != null) tones.release();
    }

    void permitTone() {
        if (tones != null) tones.startTone(ToneGenerator.TONE_PROP_BEEP, 80);
    }

    void refusalTone() {
        if (tones != null) tones.startTone(ToneGenerator.TONE_PROP_NACK, 300);
    }

    // ---- Sharing the sound with other apps ----

    /** Reserves the sound for playing or talking. Returns false during a phone call. */
    private synchronized boolean reserve() {
        users++;
        silenced = manager.requestAudioFocus(focus) != AudioManager.AUDIOFOCUS_REQUEST_GRANTED;
        return !silenced;
    }

    private synchronized void free() {
        if (--users == 0) manager.abandonAudioFocusRequest(focus);
    }

    private void focusChanged(int change) {
        silenced = change != AudioManager.AUDIOFOCUS_GAIN;
        if (silenced) interrupted.run();
    }

    // ---- Loudspeaker ----

    private void play() {
        android.os.Process.setThreadPriority(android.os.Process.THREAD_PRIORITY_URGENT_AUDIO);
        AudioTrack track = null;
        while (running) {
            if (!client.waitAudio(500)) continue;
            // During a phone call the audio is dropped, so that nothing old is
            // played afterwards.
            reserve();
            long nextFrame = SystemClock.elapsedRealtime();
            byte[] frame;
            while (running && (frame = client.readAudio()) != null && frame.length > 0) {
                if (silenced) Arrays.fill(frame, (byte) 0);
                if (track == null) track = openTrack();
                if (track != null && track.write(frame, 0, frame.length) < 0) {
                    track.release(); // for example when a headset was unplugged
                    track = null;
                }
                nextFrame += 20;
                if (track == null) {
                    // Without a loudspeaker, keep the pace by the clock.
                    SystemClock.sleep(Math.max(0, nextFrame - SystemClock.elapsedRealtime()));
                }
            }
            if (track != null) {
                track.stop(); // the core has ended with silence, so nothing is lost
                track.release();
                track = null;
            }
            free();
        }
    }

    private AudioTrack openTrack() {
        int channel = AudioFormat.CHANNEL_OUT_MONO;
        int encoding = AudioFormat.ENCODING_PCM_16BIT;
        int size = Math.max(AudioTrack.getMinBufferSize(RATE, channel, encoding), 3 * FRAME_BYTES);
        try {
            AudioTrack track = new AudioTrack.Builder()
                    .setAudioAttributes(attributes)
                    .setAudioFormat(new AudioFormat.Builder()
                            .setSampleRate(RATE).setChannelMask(channel).setEncoding(encoding).build())
                    .setBufferSizeInBytes(size)
                    .build();
            track.play();
            return track;
        } catch (RuntimeException e) {
            Log.w(TAG, "no loudspeaker", e);
            return null;
        }
    }

    // ---- Microphone ----

    private boolean talking;

    /** Must be called before talking. Returns false during a phone call. */
    boolean beginTalk() {
        talking = reserve();
        if (!talking) free();
        return talking;
    }

    void endTalk() {
        if (talking) free();
        talking = false;
    }

    /** Sends the microphone until the core wants no more. The caller has checked the permission. */
    void openMic() {
        mic.execute(this::record);
    }

    @SuppressLint("MissingPermission")
    private void record() {
        android.os.Process.setThreadPriority(android.os.Process.THREAD_PRIORITY_URGENT_AUDIO);
        int channel = AudioFormat.CHANNEL_IN_MONO;
        int encoding = AudioFormat.ENCODING_PCM_16BIT;
        int size = Math.max(AudioRecord.getMinBufferSize(RATE, channel, encoding), 4 * FRAME_BYTES);
        AudioRecord recorder = null;
        try {
            recorder = new AudioRecord(MediaRecorder.AudioSource.VOICE_COMMUNICATION, RATE, channel, encoding, size);
            recorder.startRecording();
            byte[] frame = new byte[FRAME_BYTES];
            do {
                int n = recorder.read(frame, 0, frame.length);
                if (n != frame.length) throw new IllegalStateException("microphone returned " + n);
            } while (running && client.writeMic(frame));
        } catch (RuntimeException e) {
            Log.w(TAG, "no microphone", e);
            main.post(micFailed);
        } finally {
            if (recorder != null) recorder.release();
        }
    }
}
