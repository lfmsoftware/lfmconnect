// SPDX-FileCopyrightText: © 2026 Kauto Huopio OH2LFM
// SPDX-License-Identifier: GPL-2.0-or-later

// Passkeys and the master recovery key.
import { api } from './lib.js';
import { T } from './lang.js';
import { combine, fromText } from './shamir.js';

export const base64 = (bytes) => btoa(String.fromCharCode(...new Uint8Array(bytes)));
export const unbase64 = (text) => Uint8Array.from(atob(text), (c) => c.charCodeAt(0));

// ---- The master recovery key ----

// The fixed start of a PKCS #8 file that holds an Ed25519 private key.
const pkcs8 = [0x30, 0x2e, 0x02, 0x01, 0x00, 0x30, 0x05, 0x06, 0x03, 0x2b, 0x65, 0x70, 0x04, 0x22, 0x04, 0x20];
export const importKey = (seed) =>
  crypto.subtle.importKey('pkcs8', Uint8Array.of(...pkcs8, ...seed), 'Ed25519', true, ['sign']);

// recoverySign signs with the key that two parts make. The parts and the key
// never leave the browser.
export async function recoverySign(one, other, data) {
  const a = await fromText(one);
  const b = await fromText(other);
  if (a.number === b.number) throw new Error(T('Type two different parts.'));
  const key = await importKey(combine(a.number, a.part, b.number, b.part));
  return base64(await crypto.subtle.sign('Ed25519', key, data));
}

// ---- Passkeys ----

export const canPasskey = () => 'PublicKeyCredential' in window;

async function ask(f) {
  try {
    return await f();
  } catch (e) {
    if (e.name === 'InvalidStateError') throw new Error(T('This device already has a passkey of yours.'), { cause: e });
    if (e.name === 'SecurityError') throw new Error(T('Passkeys do not work at this address. Open the control node by its own name.'), { cause: e });
    throw new Error(T('The passkey was not used. Try again.'), { cause: e });
  }
}

// signWith asks the user to use a passkey, and returns its answer.
export async function signWith({ challenge, domain, known = [] }) {
  const got = await ask(() => navigator.credentials.get({
    publicKey: {
      challenge: unbase64(challenge), rpId: domain, userVerification: 'required',
      allowCredentials: known.map((id) => ({ type: 'public-key', id: unbase64(id) })),
    },
  }));
  return {
    id: base64(got.rawId), authData: base64(got.response.authenticatorData),
    clientData: base64(got.response.clientDataJSON), signature: base64(got.response.signature),
  };
}

export async function passkeyLogin() {
  const answer = await signWith(await api('POST', '/api/passkey/options', {}));
  await api('POST', '/api/passkey/login', { answer, device: '' });
}

// newPasskey makes a passkey and saves it. code is needed for the first one.
export async function newPasskey(name, code) {
  const o = await api('POST', '/api/admin/passkeys/options', {});
  const made = await ask(() => navigator.credentials.create({
    publicKey: {
      challenge: unbase64(o.challenge), rp: { id: o.domain, name: `LFMconnect ${o.cluster}` },
      user: { id: unbase64(o.user), name: o.handle, displayName: o.name },
      pubKeyCredParams: [-7, -8, -257].map((alg) => ({ type: 'public-key', alg })),
      authenticatorSelection: { residentKey: 'required', userVerification: 'required' },
      excludeCredentials: o.known.map((id) => ({ type: 'public-key', id: unbase64(id) })),
    },
  }));
  await api('POST', '/api/admin/passkeys', {
    id: base64(made.rawId), key: base64(made.response.getPublicKey()), authData: base64(made.response.getAuthenticatorData()),
    clientData: base64(made.response.clientDataJSON), name, code,
  });
}
