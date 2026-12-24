// SPDX-FileCopyrightText: © 2026 Kauto Huopio OH2LFM
// SPDX-License-Identifier: GPL-2.0-or-later

import { $, el, api, say, onSubmit } from './lib.js';
import { T } from './lang.js';
import { split, combine, toText, fromText } from './shamir.js';

const headers = { 'X-Setup-Token': location.hash.slice(1) };
const post = (step, body) => api('POST', `/api/setup/${step}`, body, headers);
const show = (id) => {
  for (const s of ['manager', 'recovery', 'finish', 'done']) $(s).hidden = s !== id;
  scrollTo(0, 0);
};
const base64 = (bytes) => btoa(String.fromCharCode(...bytes));
const unbase64 = (text) => Uint8Array.from(atob(text), (c) => c.charCodeAt(0));

// The fixed start of a PKCS #8 file that holds an Ed25519 private key.
const pkcs8 = [0x30, 0x2e, 0x02, 0x01, 0x00, 0x30, 0x05, 0x06, 0x03, 0x2b, 0x65, 0x70, 0x04, 0x22, 0x04, 0x20];
const importKey = (seed) =>
  crypto.subtle.importKey('pkcs8', Uint8Array.of(...pkcs8, ...seed), 'Ed25519', true, ['sign']);

let challenge;

onSubmit($('manager'), async (v, form) => {
  if (v.password !== v.again) throw new Error(T('The passwords are not the same.'));
  delete v.again;
  v.networks = new FormData(form).getAll('networks');
  const seed = crypto.getRandomValues(new Uint8Array(32));
  let jwk;
  try {
    jwk = await crypto.subtle.exportKey('jwk', await importKey(seed));
  } catch {
    throw new Error(T('This browser cannot make the recovery key. Use a current version of Firefox, Chrome, Edge or Safari.'));
  }
  const login = await post('manager', v);
  $('qr').src = login.qr;
  $('secret').textContent = login.secret;
  const publicKey = unbase64(jwk.x.replace(/-/g, '+').replace(/_/g, '/'));
  challenge = unbase64((await post('recovery', { publicKey: base64(publicKey) })).challenge);

  $('parts').replaceChildren();
  for (const [i, part] of split(seed).entries()) {
    $('parts').append(el('div', { className: 'part' },
      el('strong', {}, T`${v.cluster}: recovery key part ${i + 1} of 3`), el('br'),
      el('code', {}, await toText(i + 1, part))));
  }
  show('recovery');
});

$('print').addEventListener('click', () => print());
$('saved').addEventListener('click', () => {
  // The test must use the saved copy, so the parts disappear from the page.
  $('parts').replaceChildren();
  show('finish');
});

onSubmit($('finish'), async (v) => {
  const a = await fromText(v.a);
  const b = await fromText(v.b);
  if (a.number === b.number) throw new Error(T('Type two different parts.'));
  const key = await importKey(combine(a.number, a.part, b.number, b.part));
  const signature = new Uint8Array(await crypto.subtle.sign('Ed25519', key, challenge));
  const r = await post('finish', { signature: base64(signature), code: v.code });
  if (r.address) $('next').append(T('Sign in at this address:'), ' ', el('a', { href: r.address }, r.address));
  else $('next').textContent = T('Sign in at the control node’s web address.');
  show('done');
});

if (!headers['X-Setup-Token']) say(T('Open the full setup link from the control node’s log.'));
