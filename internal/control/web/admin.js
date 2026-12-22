// SPDX-FileCopyrightText: © 2026 Kauto Huopio OH2LFM
// SPDX-License-Identifier: GPL-2.0-or-later

import { $, el, api, say, onSubmit } from './lib.js';

const option = (label, value) => new Option(label, value);
const field = (label, props) => el('label', {}, `${label} `, el('input', props));
const table = (heads, rows) => el('div', { className: 'scroll' }, el('table', {},
  el('thead', {}, el('tr', {}, ...heads.map((h) => el('th', {}, h)))),
  el('tbody', {}, ...rows.map((r) => el('tr', {}, ...r.map((c) => el('td', {}, c ?? '')))))));

// What the state of a radio node's update means.
const UPDATE = {
  downloading: (v) => `downloading ${v}`,
  installing: (v) => `installing ${v}`,
  ready: (v) => `${v} starts after 10 quiet minutes`,
  restarting: (v) => `restarting into ${v}`,
  trial: () => 'new, being tried',
  failed: (v) => `${v} did not work, so this is the previous version`,
};

async function run(f) {
  say('');
  try { await f(); } catch (e) { say(e.message); }
}

export async function showAdmin() {
  await run(async () => draw(await api('GET', '/api/admin')));
}

function result(...children) {
  $('result').replaceChildren(...children);
  $('result').hidden = false;
  $('result').focus();
}

function showCode(r) {
  const code = el('textarea', { readOnly: true, value: r.code, ariaLabel: 'Enrolment code' });
  const file = el('a', {
    href: `data:text/plain,${encodeURIComponent(r.code)}`, download: 'lfmconnect-enrol.txt',
  }, 'Save as a file');
  result(el('h2', {}, `Enrolment code for ${r.radio}`),
    el('p', {}, `Put this code on the new radio node. It works once, until ${new Date(r.expires).toLocaleString()}. Keep it secret until then.`),
    code, el('p', {}, file), r.qr ? el('img', { src: r.qr, alt: 'The same code as a QR code', className: 'qr' }) : null);
}

function showInvite(name, token) {
  result(el('h2', {}, `Invitation for ${name}`),
    el('p', {}, 'Send this link to the user. It works once, for 7 days, and lets them choose a password.'),
    el('textarea', { readOnly: true, value: `${location.origin}/#invite=${token}`, ariaLabel: 'Invitation link' }));
}

function draw(d) {
  const body = $('admin-body');
  const refresh = el('button', { type: 'button' }, 'Refresh');
  refresh.addEventListener('click', showAdmin);
  const parts = [el('h3', {}, 'Radio nodes'), refresh];

  parts.push(table(['Name', 'Talkgroup', 'Network', 'State', 'Interface', 'Version', ''], d.radios.map((r) => {
    const button = d.radioManager ? el('button', { type: 'button' }, r.enrolled ? 'Replace node' : 'New code') : null;
    button?.addEventListener('click', () => {
      if (button.dataset.sure || !r.enrolled) {
        run(async () => { showCode(await api('POST', '/api/admin/radios/enrol', { radio: r.id })); await showAdmin(); });
      } else {
        button.dataset.sure = '1';
        button.textContent = 'Disconnect the current node?';
      }
    });
    const version = r.update ? `${r.version} (${UPDATE[r.update.state]?.(r.update.version) ?? r.update.state})` : r.version;
    return [r.name, r.talkgroup, r.network, r.online ? 'Online' : r.enrolled ? 'Offline' : 'Waiting for enrolment', r.driver, version, button];
  })));

  if (d.radioManager) {
    const form = el('form', { className: 'card' }, el('h2', {}, 'Add a radio node'),
      field('Name', { name: 'name', required: true }),
      el('label', {}, 'Talkgroup ', el('select', { name: 'talkgroup', required: true },
        ...d.talkgroups.map((t) => option(`${t.name} (${t.network})`, t.id)))),
      el('button', { className: 'primary' }, 'Add and make a code'));
    onSubmit(form, async (v) => { showCode(await api('POST', '/api/admin/radios', v)); await showAdmin(); });
    parts.push(el('p'), d.talkgroups.length ? form : el('p', { className: 'dim' }, 'Add a talkgroup before adding a radio node.'));
  }

  if (d.clusterManager) {
    parts.push(el('h3', {}, 'Talkgroups'), table(['Name', 'Network', 'Parrot'], d.talkgroups.map((t) => {
      if (t.network !== 'TEST') return [t.name, t.network, ''];
      const button = el('button', { type: 'button', ariaLabel: `${t.parrot ? 'Remove' : 'Add'} the parrot of ${t.name}` }, t.parrot ? 'Remove' : 'Add');
      button.addEventListener('click', () => run(async () => {
        await api('POST', '/api/admin/talkgroups/parrot', { talkgroup: t.id, on: !t.parrot });
        await showAdmin();
      }));
      return [t.name, t.network, button];
    })), el('p', { className: 'dim' }, 'A parrot repeats what was said, up to 30 seconds, for testing sound. Only TEST talkgroups can have one.'));
    const tgForm = el('form', { className: 'card' }, el('h2', {}, 'Add a talkgroup'),
      field('Name', { name: 'name', required: true }),
      el('label', {}, 'Network type ', el('select', { name: 'network' }, ...d.networks.map((n) => option(n, n)))),
      el('button', { className: 'primary' }, 'Add talkgroup'));
    onSubmit(tgForm, async (v) => { await api('POST', '/api/admin/talkgroups', v); await showAdmin(); });
    parts.push(el('p'), tgForm);

    parts.push(el('h3', {}, 'Users'), table(['Handle', 'Name', 'Email', 'Phone', 'Networks', 'State', ''], d.users.map((u) => {
      const button = el('button', { type: 'button' }, u.disabled ? 'Enable' : 'Disable');
      button.addEventListener('click', () => run(async () => {
        await api('POST', '/api/admin/users/disable', { user: u.id, disabled: !u.disabled });
        await showAdmin();
      }));
      const invite = el('button', { type: 'button' }, 'New invitation');
      invite.addEventListener('click', () => {
        if (!invite.dataset.sure && !u.invited) {
          invite.dataset.sure = '1';
          invite.textContent = 'End the current password?';
          return;
        }
        run(async () => {
          const r = await api('POST', '/api/admin/users/invite', { user: u.id });
          await showAdmin();
          showInvite(u.name, r.invite);
        });
      });
      const access = el('button', { type: 'button', ariaLabel: `Change the access of ${u.handle}` }, 'Change access');
      access.addEventListener('click', () => { say(''); result(accessForm(d, u)); });
      const buttons = el('div', { className: 'buttons' }, access, u.self ? null : button, u.self || u.disabled ? null : invite);
      return [u.handle, u.name, u.email, u.phone, u.networks.join(', '), u.disabled ? 'Disabled' : u.invited ? 'Invited' : 'Active', buttons];
    })));
    parts.push(el('p'), userForm(d));

    parts.push(el('h3', {}, 'Active sign-ins'), table(['User', 'Device', 'Signed in', 'Ends', 'State', ''], d.sessions.map((x) => {
      const button = x.self ? null : el('button', { type: 'button', ariaLabel: `End the sign-in of ${x.handle} on ${x.device}` }, 'End now');
      button?.addEventListener('click', () => run(async () => {
        await api('POST', '/api/admin/sessions/end', { id: x.id });
        await showAdmin();
      }));
      return [x.handle, x.device, new Date(x.created).toLocaleString(), new Date(x.expires).toLocaleString(),
        x.self ? 'This sign-in' : x.online ? 'Connected' : 'Not connected', button];
    })));

    parts.push(el('h3', {}, 'Latest events'), table(['Time', 'Who', 'What', 'Details'],
      d.audit.map((a) => [new Date(a.time).toLocaleString(), a.actor, a.action, a.detail])));
  }
  body.replaceChildren(...parts);
}

// accessFields asks what a user may use. With a user, it shows their access now.
function accessFields(d, u = { networks: [], grants: [] }) {
  const grants = u.grants.filter((g) => ['listen', 'talk', 'channel'].includes(g.right));
  const can = (right) => grants.some((g) => g.right === right);
  const role = can('channel') ? 'dispatcher' : can('listen') && !can('talk') ? 'listener' : 'operator';
  const select = (name, value, options) => {
    const s = el('select', { name }, ...options);
    if (options.some((o) => o.value === value)) s.value = value;
    return s;
  };
  return [
    field('RHA68 handle, needed for RHA68', { name: 'rha68Handle', value: u.rha68Handle ?? '' }),
    field('Amateur radio callsign, if any', { name: 'callsign', value: u.callsign ?? '' }),
    el('fieldset', {}, el('legend', {}, 'Network types'), ...d.networks.map((n) =>
      el('label', { className: 'inline' },
        el('input', { type: 'checkbox', name: 'networks', value: n, checked: u.networks.includes(n) }), n))),
    el('label', {}, 'Role ', select('role', role, [
      option('Operator: listen and talk', 'operator'),
      option('Dispatcher: also change channels', 'dispatcher'),
      option('Listener: listen only', 'listener')])),
    el('label', {}, 'Where ', select('scope', grants[0]?.scope, [
      option('All talkgroups of the chosen network types', 'cluster'),
      ...d.talkgroups.map((t) => option(`Only ${t.name} (${t.network})`, `talkgroup:${t.id}`))])),
  ];
}

function accessForm(d, u) {
  const cancel = el('button', { type: 'button' }, 'Cancel');
  cancel.addEventListener('click', () => { $('result').hidden = true; });
  const form = el('form', {}, el('h2', {}, `Access of ${u.handle}`),
    el('p', { className: 'dim' }, 'Management rights stay as they are.'), ...accessFields(d, u),
    el('div', { className: 'buttons' }, el('button', { className: 'primary' }, 'Save access'), cancel));
  onSubmit(form, async (v) => {
    await api('POST', '/api/admin/users/access', { ...v, user: u.id, networks: new FormData(form).getAll('networks') });
    $('result').hidden = true;
    await showAdmin();
  });
  return form;
}

function userForm(d) {
  const form = el('form', { className: 'card' }, el('h2', {}, 'Add a user'),
    field('Name', { name: 'name', required: true }),
    field('Email', { name: 'email', type: 'email', required: true }),
    field('Phone', { name: 'phone', type: 'tel', required: true }),
    field('Cluster handle, shown to other dispatchers', { name: 'handle', required: true }),
    ...accessFields(d),
    el('button', { className: 'primary' }, 'Add and make an invitation'));
  onSubmit(form, async (v) => {
    v.networks = new FormData(form).getAll('networks');
    const r = await api('POST', '/api/admin/users', v);
    await showAdmin();
    showInvite(v.name, r.invite);
  });
  return form;
}
