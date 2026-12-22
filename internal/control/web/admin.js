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
  ready: (v) => `${v} is installed and starts when all radios have been quiet for 10 minutes`,
  restarting: (v) => `restarting into ${v}`,
  trial: (v) => `trying ${v}`,
  failed: (v) => `${v} did not work, so this is the previous version again`,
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
  result(el('h2', {}, `Enrolment code for ${r.node}`),
    el('p', {}, `Put this code on the new radio node. It works once, until ${new Date(r.expires).toLocaleString()}. Keep it secret until then.`),
    code, el('p', {}, file), r.qr ? el('img', { src: r.qr, alt: 'The same code as a QR code', className: 'qr' }) : null);
}

function showInvite(name, token) {
  result(el('h2', {}, `Invitation for ${name}`),
    el('p', {}, 'Send this link to the user. It works once, for 7 days, and lets them choose a password.'),
    el('textarea', { readOnly: true, value: `${location.origin}/#invite=${token}`, ariaLabel: 'Invitation link' }));
}

// limitSelect sets the talk time limit of a talkgroup or a radio.
function limitSelect(label, now, none, f) {
  const values = [15, 30, 60, 90, 120, 180];
  if (now && !values.includes(now)) values.push(now);
  const text = (s) => (s % 60 ? `${s} seconds` : s === 60 ? '1 minute' : `${s / 60} minutes`);
  const select = el('select', { ariaLabel: label }, ...(none ? [option(none, 0)] : []),
    ...values.sort((a, b) => a - b).map((s) => option(text(s), s)));
  select.value = now;
  select.addEventListener('change', () => run(async () => {
    try {
      await f(Number(select.value));
    } finally {
      await showAdmin();
    }
  }));
  return select;
}

function draw(d) {
  const body = $('admin-body');
  const refresh = el('button', { type: 'button' }, 'Refresh');
  refresh.addEventListener('click', showAdmin);
  const parts = [el('h3', {}, 'Radio nodes'), refresh, ...d.nodes.map((n) => nodeCard(d, n))];

  if (d.radioManager) {
    const form = el('form', { className: 'card' }, el('h2', {}, 'Add a radio node'),
      field('Name, for example the site', { name: 'name', required: true }),
      el('button', { className: 'primary' }, 'Add and make a code'));
    onSubmit(form, async (v) => { showCode(await api('POST', '/api/admin/nodes', v)); await showAdmin(); });
    parts.push(el('p'), form);
  }

  if (d.clusterManager) {
    parts.push(el('h3', {}, 'Talkgroups'), table(['Name', 'Network', 'Talk time limit', 'Parrot'], d.talkgroups.map((t) => {
      const limit = limitSelect(`Talk time limit of ${t.name}`, t.talkLimit || 60, '',
        (seconds) => api('POST', '/api/admin/talkgroups/limit', { talkgroup: t.id, seconds }));
      if (t.network !== 'TEST') return [t.name, t.network, limit, ''];
      const button = el('button', { type: 'button', ariaLabel: `${t.parrot ? 'Remove' : 'Add'} the parrot of ${t.name}` }, t.parrot ? 'Remove' : 'Add');
      button.addEventListener('click', () => run(async () => {
        await api('POST', '/api/admin/talkgroups/parrot', { talkgroup: t.id, on: !t.parrot });
        await showAdmin();
      }));
      return [t.name, t.network, limit, button];
    })), el('p', { className: 'dim' }, 'The talk time limit ends a dispatcher\'s call, and mutes a radio that receives for longer until its channel clears. A radio in the talkgroup can have a shorter limit of its own; the smallest one counts.'),
    el('p', { className: 'dim' }, 'A parrot repeats what was said, up to 30 seconds, for testing sound. Only TEST talkgroups can have one.'));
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

// sure makes a button ask before it does something that is hard to undo.
function sure(label, question, f) {
  const button = el('button', { type: 'button' }, label);
  button.addEventListener('click', () => {
    if (!question || button.dataset.sure) {
      run(f);
      return;
    }
    button.dataset.sure = '1';
    button.textContent = question;
  });
  return button;
}

function nodeCard(d, n) {
  const used = n.radios.map((r) => r.interface?.card);
  const state = n.online ? 'Online' : n.enrolled ? 'Offline' : 'Waiting for enrolment';
  const rows = n.radios.map((r) => {
    const x = r.interface;
    const card = x ? n.cards.find((c) => c.id === x.card) : null;
    const what = !x ? 'Not set up' : !n.online ? '' : card ? card.name : 'Card not found';
    return [r.name, `${r.talkgroup} (${r.network})`, r.online ? 'Connected' : 'Not connected', what,
      d.radioManager ? limitSelect(`Talk time limit of ${r.name}`, r.talkLimit, 'As the talkgroup', async (seconds) => {
        await api('POST', '/api/admin/radios/limit', { radio: r.id, seconds });
      }) : r.talkLimit ? `${r.talkLimit} seconds` : 'As the talkgroup',
      d.radioManager ? el('div', { className: 'buttons' },
        el('button', { type: 'button', ariaLabel: `Set up ${r.name}`, onclick: () => showInterface(d, n, r) }, 'Set up'),
        sure('Remove', 'Remove this radio?', async () => {
          await api('POST', '/api/admin/radios/remove', { radio: r.id });
          await showAdmin();
        })) : null];
  });
  const free = n.cards.filter((c) => !used.includes(c.id));
  const parts = [el('h2', {}, n.name),
    el('p', { className: 'dim' }, [state, n.computer, n.version && `version ${n.version}`].filter(Boolean).join(' · ')),
    n.update ? el('p', {}, `Update: ${UPDATE[n.update.state]?.(n.update.version) ?? n.update.state}`) : null,
    n.radios.length ? table(['Radio', 'Talkgroup', 'State', 'Interface card', 'Talk time limit', ''], rows)
      : el('p', {}, 'No radio has been set up, so this node cannot transmit.')];
  if (free.length) {
    parts.push(el('p', {}, 'Cards that no radio uses:'), el('ul', {}, ...free.map((c) =>
      el('li', {}, c.name + (c.problem ? `: cannot be used, because ${c.problem}` : '')))));
  } else if (n.online && !n.radios.length) {
    parts.push(el('p', { className: 'dim' }, 'The node has found no interface card. Connect one and choose Refresh.'));
  }
  if (d.radioManager) {
    const add = n.online ? el('button', { type: 'button', className: 'primary', onclick: () => showInterface(d, n, null) }, 'Add a radio') : null;
    const report = n.online ? el('button', { type: 'button', onclick: () => run(() => saveReport(n)) }, 'Save a report') : null;
    parts.push(el('div', { className: 'buttons' }, add, report,
      sure(n.enrolled ? 'Replace node' : 'New code', n.enrolled ? 'Disconnect the current node?' : '', async () => {
        showCode(await api('POST', '/api/admin/nodes/enrol', { node: n.id }));
        await showAdmin();
      }),
      n.radios.length ? null : sure('Remove node', 'Remove this node?', async () => {
        await api('POST', '/api/admin/nodes/remove', { node: n.id });
        await showAdmin();
      })));
  }
  return el('section', { className: 'card node', ariaLabel: n.name }, ...parts);
}

async function saveReport(n) {
  const { report } = await api('GET', `/api/admin/nodes/report?node=${encodeURIComponent(n.id)}`);
  const link = el('a', { href: URL.createObjectURL(new Blob([report], { type: 'text/plain' })), download: 'lfmconnect-node-report.txt' });
  link.click();
  setTimeout(() => URL.revokeObjectURL(link.href), 60000);
}

const range = (label, name, value) => {
  const out = el('output', {}, `${value} %`);
  const input = el('input', { type: 'range', name, min: 0, max: 100, value });
  input.addEventListener('input', () => { out.textContent = `${input.value} %`; });
  return el('label', {}, `${label} `, input, out);
};
const check = (label, name, checked) => el('label', { className: 'inline' }, el('input', { type: 'checkbox', name, checked: Boolean(checked) }), label);

// showInterface adds a radio to a node, or changes the interface of radio r.
function showInterface(d, n, r) {
  say('');
  const now = r?.interface ?? { rxLevel: 50, txLevel: 10 };
  const taken = n.radios.filter((x) => x.id !== r?.id).map((x) => x.interface?.card);
  const cards = n.cards.filter((c) => !taken.includes(c.id) && !c.problem)
    .map((c) => option(c.name + (c.byPort ? ', by its USB port' : ''), c.id));
  if (now.card && !n.cards.some((c) => c.id === now.card)) cards.push(option('The card set up earlier, not found now', now.card));
  if (!cards.length) {
    result(el('h2', {}, 'No free interface card'), el('p', {}, 'Connect a card to the node, choose Refresh and try again.'));
    return;
  }
  const card = el('select', { name: 'card' }, ...cards);
  if (now.card) card.value = now.card;
  const kind = el('select', { name: 'profile' });
  const kinds = () => {
    const simulated = card.value === 'simulated';
    kind.replaceChildren(...d.profiles.filter((p) => (p.id === 'simulated') === simulated)
      .map((p) => option(p.name + (p.tested ? '' : ' (not tested yet)'), p.id)));
    if ([...kind.options].some((o) => o.value === now.profile)) kind.value = now.profile;
  };
  card.addEventListener('change', kinds);
  kinds();

  const live = el('p', { role: 'status' }, 'Waiting for readings…');
  const meter = el('meter', { min: -60, max: 0, high: -6, value: -60, ariaLabel: 'Received sound' });
  const test = r ? sure('Test transmission', 'Transmit a tone for 5 seconds?', async () => {
    delete test.dataset.sure;
    test.textContent = 'Test transmission';
    await api('POST', '/api/admin/radios/test', { radio: r.id });
  }) : null;
  const close = el('button', { type: 'button' }, 'Close');
  const form = el('form', {},
    el('h2', {}, r ? `Set up ${r.name}` : `Add a radio to ${n.name}`),
    r ? null : field('Name of the radio', { name: 'name', required: true }),
    r ? null : el('label', {}, 'Talkgroup ', el('select', { name: 'talkgroup', required: true },
      ...d.talkgroups.map((t) => option(`${t.name} (${t.network})`, t.id)))),
    el('label', {}, 'Interface card ', card), el('label', {}, 'Kind ', kind),
    range('Receive level', 'rxLevel', now.rxLevel), check('Boost a weak receive signal', 'rxBoost', now.rxBoost),
    range('Transmit level', 'txLevel', now.txLevel),
    el('label', {}, 'While the radio receives, its squelch line is ', el('select', { name: 'squelchHigh' },
      option('low (usual)', ''), option('high', '1'))),
    check('The radio can receive while it transmits, like a repeater', 'duplex', now.duplex),
    r ? el('div', {}, el('h3', {}, 'Now'), live, meter,
      el('p', { className: 'dim' }, 'Set the receive level so that normal speech peaks at about −12 dB. Save to try a change.')) : null,
    el('div', { className: 'buttons' }, el('button', { className: 'primary' }, r ? 'Save' : 'Add radio'), test, close));
  form.elements.squelchHigh.value = now.squelchHigh ? '1' : '';
  close.addEventListener('click', () => { form.remove(); $('result').hidden = true; });
  onSubmit(form, async (v) => {
    const settings = {
      card: v.card, profile: v.profile, rxLevel: Number(v.rxLevel), txLevel: Number(v.txLevel),
      rxBoost: Boolean(v.rxBoost), squelchHigh: Boolean(v.squelchHigh), duplex: Boolean(v.duplex),
    };
    let id = r?.id;
    if (r) await api('POST', '/api/admin/radios/interface', { radio: r.id, interface: settings });
    else ({ id } = await api('POST', '/api/admin/radios', { node: n.id, name: v.name, talkgroup: v.talkgroup, interface: settings }));
    const fresh = await api('GET', '/api/admin');
    draw(fresh);
    const node = fresh.nodes.find((x) => x.id === n.id);
    showInterface(fresh, node, node.radios.find((x) => x.id === id));
  });
  result(form);
  if (r) follow(n, r, form, live, meter);
}

// follow shows a radio's readings for as long as its form is on the page.
async function follow(n, r, form, live, meter) {
  while (form.isConnected && !$('result').hidden && !document.hidden) {
    try {
      const s = (await api('GET', `/api/admin/nodes/live?node=${encodeURIComponent(n.id)}`)).radios.find((x) => x.id === r.id);
      const state = !s ? 'The node is starting the radio.' : s.problem ? `Problem: ${s.problem}.` : !s.deviceOk ? 'The interface card is not connected.'
        : `Squelch ${s.squelch ? 'open' : 'closed'}${s.transmitting ? ', TRANSMITTING' : ''}. Received sound ${Math.round(s.level)} dB, peak ${Math.round(s.peak)} dB.`;
      live.textContent = state;
      meter.value = s?.deviceOk ? s.peak : -60;
    } catch (e) {
      live.textContent = e.message;
    }
    await new Promise((done) => { setTimeout(done, 400); });
  }
  if (form.isConnected && document.hidden) document.addEventListener('visibilitychange', () => follow(n, r, form, live, meter), { once: true });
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
