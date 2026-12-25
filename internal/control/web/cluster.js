// SPDX-FileCopyrightText: © 2026 Kauto Huopio OH2LFM
// SPDX-License-Identifier: GPL-2.0-or-later

// The parts of the management page about control nodes and passkeys.
import { api, el, onSubmit, say } from './lib.js';
import { dateTime, T } from './lang.js';
import { canPasskey, newPasskey, recoverySign, signWith, unbase64 } from './keys.js';
import { field, result, run, showAdmin, sure, table } from './admin.js';

const post = (what, body) => api('POST', `/api/admin/control/${what}`, body);

// ---- Control nodes ----

export function controlSection(d) {
  const c = d.control;
  const rows = c.nodes.map((n) => {
    const roles = [n.main ? T('Main control node') : '', n.self ? T('This one') : ''].filter(Boolean).join(', ');
    return [el('span', {}, n.name, el('br'), el('span', { className: 'dim' }, roles)),
      el('span', {}, el('a', { href: `${n.web}/` }, n.web), el('br'), el('span', { className: 'dim' }, T`Radio nodes: ${n.address}`)),
      n.online ? T('Connected') : T('Not connected'), n.version, el('code', { className: 'dim' }, n.fingerprint),
      n.main ? null : sure(T('Remove'), T('Remove this control node for good?'), async () => {
        const answer = await signWith(await post('challenge', { remove: n.name }));
        await post('remove', { name: n.name, answer });
        await showAdmin();
      })];
  });
  const parts = [el('h3', {}, T('Control nodes')),
    table([T('Name'), T('Addresses'), T('State'), T('Version'), T('Fingerprint'), ''], rows)];
  if (d.canChange) {
    parts.push(c.join ? joinCard(c.join) : addCard(d));
  } else {
    if (c.problem) parts.push(el('p', { className: 'message' }, T`No connection to the main control node: ${c.problem}`));
    if (c.nodes.length > 1) parts.push(takeOverButton());
  }
  return parts;
}

function addCard(d) {
  const add = el('button', { type: 'button', className: 'primary' }, T('Make a join code'));
  add.addEventListener('click', () => run(async () => {
    const r = await post('invite', {});
    await showAdmin();
    result(el('h2', {}, T('Join code for a new control node')),
      el('p', {}, T`Install LFMconnect on the new server, open its setup page, choose “Another control node for a cluster” and paste this code. It works for one control node, until ${dateTime(r.expires)}. Keep it secret until then.`),
      el('textarea', { readOnly: true, value: r.code, ariaLabel: T('Join code') }),
      el('p', {}, T('The new control node then shows up under “Control nodes” on this page, and you approve it with your passkey.')));
  }));
  return el('section', { className: 'card' }, el('h2', {}, T('Add a control node')),
    el('p', {}, T('The new control node gets a copy of the whole configuration, and carries traffic also when this one is gone. This one stays the main control node, where changes are made.')),
    d.passkeys.length ? null : el('p', {}, el('strong', {}, T('First add a passkey for yourself, below. It approves the new control node.'))), add);
}

// joinCard follows the new control node until it has been approved.
function joinCard(join) {
  const card = el('section', { className: 'card' });
  const cancel = el('button', { type: 'button' }, T('Cancel the join code'));
  cancel.addEventListener('click', () => run(async () => { await post('cancel', {}); await showAdmin(); }));
  const show = (j) => {
    if (!j.name) {
      card.replaceChildren(el('h2', {}, T('Add a control node')),
        el('p', { role: 'status' }, T`Waiting for the new control node to use the join code, until ${dateTime(j.expires)}.`), cancel);
      return;
    }
    const approve = el('button', { type: 'button', className: 'primary' }, T('Approve with your passkey'));
    approve.addEventListener('click', () => run(async () => {
      const answer = await signWith(await post('challenge', { approve: j.fingerprint }));
      await post('approve', { fingerprint: j.fingerprint, answer });
      await showAdmin();
      say(T`${j.name} is now in the cluster.`);
    }));
    card.replaceChildren(el('h2', {}, T`${j.name} wants to join`),
      el('p', {}, T`Web address: ${j.web}`, el('br'), T`Address for radio nodes: ${j.address}`, el('br'), T`Version: ${j.version}`),
      el('p', {}, T('Approve it only if its setup page shows exactly this fingerprint:')),
      el('p', {}, el('code', { className: 'fingerprint' }, j.fingerprint)),
      el('p', { className: 'dim' }, T('It gets everything in the configuration, also the password hashes and the keys of the authenticator apps. These addresses cannot be changed later.')),
      el('div', { className: 'buttons' }, approve, cancel));
  };
  show(join);
  follow(card, join, show);
  return card;
}

async function follow(card, join, show) {
  let shown = JSON.stringify(join);
  do {
    await new Promise((done) => { setTimeout(done, 2500); });
    if (document.hidden) continue;
    try {
      const { control } = await api('GET', '/api/admin');
      if (!card.isConnected) return;
      if (!control.join || control.nodes.some((n) => n.name === control.join.name)) { await showAdmin(); return; }
      if (JSON.stringify(control.join) !== shown) { shown = JSON.stringify(control.join); show(control.join); }
    } catch { /* tries again */ }
  } while (card.isConnected);
}

function takeOverButton() {
  const button = el('button', { type: 'button' }, T('Make this the main control node'));
  button.dataset.anywhere = '1';
  button.addEventListener('click', () => {
    say('');
    const part = (name, label) => el('label', {}, label, ' ', el('textarea', { name, autocomplete: 'off', spellcheck: false, required: true }));
    const cancel = el('button', { type: 'button', onclick: () => result(el('p', {}, T('Nothing was changed.'))) }, T('Cancel'));
    const form = el('form', {}, el('h2', {}, T('Make this the main control node')),
      el('p', {}, T('Do this only when the main control node is gone for good, or for longer than you can wait. Changes that were made there and have not reached this control node are lost. If the old one comes back, it follows this one.')),
      el('p', {}, T('You need two of the three parts of the master recovery key. They stay in this browser.')),
      part('a', T('One part')), part('b', T('Another part')),
      el('div', { className: 'buttons' }, el('button', { className: 'primary' }, T('Take over')), cancel));
    onSubmit(form, async (v) => {
      const { statement, term } = await post('challenge', { takeOver: true });
      await post('takeover', { term, signature: await recoverySign(v.a, v.b, unbase64(statement)) });
      form.reset();
      await showAdmin();
      result(el('p', {}, T('This is the main control node now.')));
    });
    result(form);
  });
  return el('p', {}, button);
}

// ---- Passkeys ----

export function passkeySection(d) {
  const parts = [el('h3', {}, T('Your passkeys')),
    el('p', { className: 'dim' }, T('A passkey is in your phone, computer or security key, and cannot be copied by a false page. When you have one, this management page opens only with it. Add two, so that you still get in if you lose one.'))];
  if (d.passkeys.length) {
    parts.push(table([T('Name'), T('Added'), ''], d.passkeys.map((p) => [p.name, dateTime(p.added),
      sure(T('Remove'), T('Remove this passkey?'), async () => {
        await api('POST', '/api/admin/passkeys/remove', { id: p.id });
        await showAdmin();
      })])));
  }
  if (!canPasskey()) {
    parts.push(el('p', {}, T('This browser cannot use passkeys.')));
    return parts;
  }
  const form = el('form', { className: 'card' }, el('h2', {}, T('Add a passkey')),
    field(T('Name, for example the device'), { name: 'name', maxLength: 40, required: true }),
    d.passkeys.length ? null : field(T('One-time code from your authenticator app'), { name: 'code', inputMode: 'numeric', autocomplete: 'one-time-code', maxLength: 7, required: true }),
    el('button', { className: 'primary' }, T('Add a passkey')));
  onSubmit(form, async (v) => {
    await newPasskey(v.name, v.code ?? '');
    await showAdmin(); // asks for the new passkey, if this sign-in was with a password
  });
  parts.push(form);
  return parts;
}
