// SPDX-FileCopyrightText: © 2026 Kauto Huopio OH2LFM
// SPDX-License-Identifier: GPL-2.0-or-later

package io.github.khuopio.lfmconnect.app;

import android.content.SharedPreferences;
import android.security.keystore.KeyGenParameterSpec;
import android.security.keystore.KeyProperties;
import android.util.Base64;
import android.util.Log;

import java.nio.charset.StandardCharsets;
import java.security.GeneralSecurityException;
import java.security.Key;
import java.security.KeyStore;

import javax.crypto.Cipher;
import javax.crypto.KeyGenerator;
import javax.crypto.spec.GCMParameterSpec;

/** Keeps the sign-in, encrypted with a key that cannot leave the phone. */
final class Vault {
    private static final String KEYS = "AndroidKeyStore";
    private static final String NAME = "session";
    private static final String CIPHER = "AES/GCM/NoPadding";

    private final SharedPreferences settings;

    Vault(SharedPreferences settings) {
        this.settings = settings;
    }

    void save(String token) {
        try {
            Cipher c = Cipher.getInstance(CIPHER);
            c.init(Cipher.ENCRYPT_MODE, key());
            String text = encode(c.getIV()) + " " + encode(c.doFinal(token.getBytes(StandardCharsets.UTF_8)));
            settings.edit().putString(NAME, text).apply();
        } catch (GeneralSecurityException | java.io.IOException | RuntimeException e) {
            // The user then has to sign in again after the app has been closed.
            Log.w("LFMconnect", "could not keep the sign-in", e);
            clear();
        }
    }

    /** Returns "" when there is no sign-in. */
    String load() {
        String[] parts = settings.getString(NAME, "").split(" ");
        if (parts.length != 2) return "";
        try {
            Cipher c = Cipher.getInstance(CIPHER);
            c.init(Cipher.DECRYPT_MODE, key(), new GCMParameterSpec(128, Base64.decode(parts[0], Base64.NO_WRAP)));
            return new String(c.doFinal(Base64.decode(parts[1], Base64.NO_WRAP)), StandardCharsets.UTF_8);
        } catch (GeneralSecurityException | java.io.IOException | RuntimeException e) {
            Log.w("LFMconnect", "could not read the sign-in", e);
            clear();
            return "";
        }
    }

    void clear() {
        settings.edit().remove(NAME).remove("expires").remove("warnAt").apply();
    }

    private static String encode(byte[] b) {
        return Base64.encodeToString(b, Base64.NO_WRAP);
    }

    private static Key key() throws GeneralSecurityException, java.io.IOException {
        KeyStore store = KeyStore.getInstance(KEYS);
        store.load(null);
        Key key = store.getKey(NAME, null);
        if (key != null) return key;
        KeyGenerator g = KeyGenerator.getInstance(KeyProperties.KEY_ALGORITHM_AES, KEYS);
        g.init(new KeyGenParameterSpec.Builder(NAME, KeyProperties.PURPOSE_ENCRYPT | KeyProperties.PURPOSE_DECRYPT)
                .setBlockModes(KeyProperties.BLOCK_MODE_GCM)
                .setEncryptionPaddings(KeyProperties.ENCRYPTION_PADDING_NONE)
                .setKeySize(256)
                .build());
        return g.generateKey();
    }
}
