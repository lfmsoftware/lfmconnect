// SPDX-FileCopyrightText: © 2026 Kauto Huopio OH2LFM
// SPDX-License-Identifier: GPL-2.0-or-later

import { $, el, api, say, onSubmit } from './lib.js';
import { T } from './lang.js';
import { split, toText } from './shamir.js';
import { base64, importKey, recoverySign, unbase64 } from './keys.js';

const headers = { 'X-Setup-Token': location.hash.slice(1) };
const post = (step, body) => api('POST', `/api/setup/${step}`, body, headers);
const show = (id) => {
  for (const s of ['choose', 'join', 'waiting', 'joined', 'manager', 'recovery', 'finish', 'done']) $(s).hidden = s !== id;
  scrollTo(0, 0);
};

$('choose-new').addEventListener('click', () => show('manager'));
$('choose-join').addEventListener('click', () => show('join'));
$('join-back').addEventListener('click', () => { say(''); show('choose'); });

// The control node asks the main one each time this page does.
onSubmit($('join'), async (v, form) => {
  let r = await post('join', v);
  $('fingerprint').textContent = r.fingerprint;
  $('waiting-text').textContent = T`${r.name} has asked to join the cluster ${r.cluster}.`;
  show('waiting');
  let failed = 0;
  while (!r.joined) {
    await new Promise((done) => { setTimeout(done, 2000); });
    try {
      r = await post('join', v);
      say('');
      failed = 0;
    } catch (e) {
      say(e.message);
      failed += 1;
      if (failed > 10) { show('join'); return; } // more than a short break
    }
  }
  form.reset();
  $('joined-next').append(T('Users can sign in at this address:'), ' ', el('a', { href: r.address }, r.address));
  show('joined');
});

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
  const signature = await recoverySign(v.a, v.b, challenge);
  const r = await post('finish', { signature, code: v.code });
  if (r.address) $('next').append(T('Sign in at this address:'), ' ', el('a', { href: r.address }, r.address));
  else $('next').textContent = T('Sign in at the control node’s web address.');
  show('done');
});

if (!headers['X-Setup-Token']) say(T('Open the full setup link from the control node’s log.'));
