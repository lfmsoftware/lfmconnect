// SPDX-FileCopyrightText: © 2026 Kauto Huopio OH2LFM
// SPDX-License-Identifier: GPL-2.0-or-later

import { $, el, api, say, onSubmit, mhz, channelName } from './lib.js';
import { dateTime, decimal, T } from './lang.js';
import { canPasskey, passkeyLogin } from './keys.js';
import { controlSection, passkeySection } from './cluster.js';

const option = (label, value) => new Option(label, value);
export const field = (label, props) => el('label', {}, `${label} `, el('input', props));
export const table = (heads, rows) => el('div', { className: 'scroll' }, el('table', {},
  el('thead', {}, el('tr', {}, ...heads.map((h) => el('th', {}, h)))),
  el('tbody', {}, ...rows.map((r) => el('tr', {}, ...r.map((c) => el('td', {}, c ?? '')))))));

// What the state of a radio node's update means.
const UPDATE = {
  downloading: (v) => T`downloading ${v}`,
  installing: (v) => T`installing ${v}`,
  ready: (v) => T`${v} is installed and starts when all radios have been quiet for 10 minutes`,
  restarting: (v) => T`restarting into ${v}`,
  trial: (v) => T`trying ${v}`,
  failed: (v) => T`${v} did not work, so this is the previous version again`,
};

export async function run(f) {
  say('');
  try { await f(); } catch (e) { say(e.message); }
}

export async function showAdmin() {
  await run(async () => {
    let d;
    try {
      d = await api('GET', '/api/admin');
    } catch (e) {
      if (!e.data?.passkey) throw e;
      askPasskey(e.message);
      return;
    }
    draw(d);
  });
}

// askPasskey is shown to a manager who has a passkey but signed in without it.
function askPasskey(why) {
  const button = el('button', { type: 'button', className: 'primary', disabled: !canPasskey() }, T('Use your passkey'));
  button.addEventListener('click', () => run(async () => { await passkeyLogin(); await showAdmin(); }));
  $('result').hidden = true;
  $('admin-body').replaceChildren(el('section', { className: 'card narrow' }, el('h2', {}, T('Management')), el('p', {}, why), button));
}

export function result(...children) {
  $('result').replaceChildren(...children);
  $('result').hidden = false;
  $('result').focus();
}

function showCode(r) {
  const code = el('textarea', { readOnly: true, value: r.code, ariaLabel: T('Enrolment code') });
  const file = el('a', {
    href: `data:text/plain,${encodeURIComponent(r.code)}`, download: 'lfmconnect-enrol.txt',
  }, T('Save as a file'));
  result(el('h2', {}, T`Enrolment code for ${r.node}`),
    el('p', {}, T`Put this code on the new radio node. It works once, until ${dateTime(r.expires)}. Keep it secret until then.`),
    code, el('p', {}, file), r.qr ? el('img', { src: r.qr, alt: T('The same code as a QR code'), className: 'qr' }) : null);
}

function showInvite(name, token) {
  result(el('h2', {}, T`Invitation for ${name}`),
    el('p', {}, T('Send this link to the user. It works once, for 7 days, and lets them choose a password and set up an authenticator app.')),
    el('textarea', { readOnly: true, value: `${location.origin}/#invite=${token}`, ariaLabel: T('Invitation link') }));
}

// limitSelect sets the talk time limit of a talkgroup or a radio.
function limitSelect(label, now, none, f) {
  const values = [15, 30, 60, 90, 120, 180];
  if (now && !values.includes(now)) values.push(now);
  const text = (s) => (s % 60 ? T`${s} seconds` : s === 60 ? T('1 minute') : T`${s / 60} minutes`);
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
  const refresh = el('button', { type: 'button' }, T('Refresh'));
  refresh.addEventListener('click', showAdmin);
  refresh.dataset.anywhere = '1';
  const parts = [d.canChange ? null : notMain(d), el('h3', {}, T('Radio nodes')), refresh, ...d.nodes.map((n) => nodeCard(d, n))];

  if (d.radioManager) {
    const form = el('form', { className: 'card' }, el('h2', {}, T('Add a radio node')),
      field(T('Name, for example the site'), { name: 'name', required: true }),
      el('button', { className: 'primary' }, T('Add and make a code')));
    onSubmit(form, async (v) => { showCode(await api('POST', '/api/admin/nodes', v)); await showAdmin(); });
    parts.push(el('p'), form);
  }

  if (d.clusterManager) {
    parts.push(el('h3', {}, T('Talkgroups')), table([T('Name'), T('Network'), T('Talk time limit'), T('Parrot'), ''], d.talkgroups.map((t) => {
      const limit = limitSelect(T`Talk time limit of ${t.name}`, t.talkLimit || 60, '',
        (seconds) => api('POST', '/api/admin/talkgroups/limit', { talkgroup: t.id, seconds }));
      const rename = el('button', { type: 'button', ariaLabel: T`Rename ${t.name}` }, T('Rename'));
      rename.addEventListener('click', () => { say(''); result(renameForm(t)); });
      const members = el('button', { type: 'button', ariaLabel: T`Users of ${t.name}` }, T('Users'));
      members.dataset.anywhere = '1';
      members.addEventListener('click', () => { say(''); showMembers(d, t.id); });
      const actions = el('div', { className: 'buttons' }, members, rename, sure(T('Delete'), T`Delete ${t.name} for good?`, async () => {
        await api('POST', '/api/admin/talkgroups/remove', { talkgroup: t.id });
        $('result').hidden = true;
        await showAdmin();
      }));
      if (t.network !== 'TEST') return [t.name, t.network, limit, '', actions];
      const button = el('button', { type: 'button', ariaLabel: t.parrot ? T`Remove the parrot of ${t.name}` : T`Add a parrot to ${t.name}` }, t.parrot ? T('Remove') : T('Add'));
      button.addEventListener('click', () => run(async () => {
        await api('POST', '/api/admin/talkgroups/parrot', { talkgroup: t.id, on: !t.parrot });
        await showAdmin();
      }));
      return [t.name, t.network, limit, button, actions];
    })), el('p', { className: 'dim' }, T('The talk time limit ends a dispatcher’s call, and mutes a radio that receives for longer until its channel clears. A radio in the talkgroup can have a shorter limit of its own; the smallest one counts.')),
    el('p', { className: 'dim' }, T('A parrot repeats what was said, up to 30 seconds, for testing sound. Only TEST talkgroups can have one.')));
    const tgForm = el('form', { className: 'card' }, el('h2', {}, T('Add a talkgroup')),
      field(T('Name'), { name: 'name', required: true }),
      el('label', {}, T('Network type'), ' ', el('select', { name: 'network' }, ...d.networks.map((n) => option(n, n)))),
      el('button', { className: 'primary' }, T('Add talkgroup')));
    onSubmit(tgForm, async (v) => { await api('POST', '/api/admin/talkgroups', v); await showAdmin(); });
    parts.push(el('p'), tgForm);

    parts.push(el('h3', {}, T('Users')), table([T('Handle'), T('Name'), T('Email'), T('Phone'), T('Networks'), T('Authenticator app'), T('State'), ''], d.users.map((u) => {
      const button = el('button', { type: 'button' }, u.disabled ? T('Enable') : T('Disable'));
      if (d.control.blocked.includes(u.id) || (!u.disabled && !u.grants.some((g) => g.right === 'cluster_manager'))) button.dataset.anywhere = '1';
      button.addEventListener('click', () => run(async () => {
        await api('POST', '/api/admin/users/disable', { user: u.id, disabled: !u.disabled });
        await showAdmin();
      }));
      const invite = el('button', { type: 'button' }, T('New invitation'));
      invite.addEventListener('click', () => {
        if (!invite.dataset.sure && !u.invited) {
          invite.dataset.sure = '1';
          invite.textContent = u.authenticator ? T('End the password and authenticator app?') : T('End the current password?');
          return;
        }
        run(async () => {
          const r = await api('POST', '/api/admin/users/invite', { user: u.id });
          await showAdmin();
          showInvite(u.name, r.invite);
        });
      });
      const access = el('button', { type: 'button', ariaLabel: T`Change the access of ${u.handle}` }, T('Change access'));
      access.addEventListener('click', () => { say(''); result(accessForm(d, u)); });
      const buttons = el('div', { className: 'buttons' }, access, u.self ? null : button, u.self || u.disabled ? null : invite);
      return [u.handle, u.name, u.email, u.phone, u.networks.join(', '), appState(u), d.control.blocked.includes(u.id) ? T('Blocked here') : u.disabled ? T('Disabled') : u.invited ? T('Invited') : T('Active'), buttons];
    })));
    parts.push(el('p'), userForm(d));

    parts.push(el('h3', {}, T('Active sign-ins')), table([T('User'), T('Device'), T('Signed in'), T('Ends'), T('State'), ''], d.sessions.map((x) => {
      const button = x.self ? null : el('button', { type: 'button', ariaLabel: T`End the sign-in of ${x.handle} on ${x.device}` }, T('End now'));
      if (button) button.dataset.anywhere = '1';
      button?.addEventListener('click', () => run(async () => {
        await api('POST', '/api/admin/sessions/end', { id: x.id });
        await showAdmin();
      }));
      return [x.handle, x.device, dateTime(x.created), dateTime(x.expires),
        x.self ? T('This sign-in') : x.online ? T('Connected') : T('Not connected'), button];
    })));

    parts.push(...controlSection(d));
    parts.push(el('h3', {}, T('Latest events')), table([T('Time'), T('Who'), T('What'), T('Details')],
      d.audit.map((a) => [dateTime(a.time), a.actor, a.action, a.detail])));
  }
  parts.push(...passkeySection(d));
  body.replaceChildren(...parts.filter(Boolean));
  if (!d.canChange) {
    for (const f of body.querySelectorAll('form')) f.remove();
    for (const e of body.querySelectorAll('button, select, input')) if (!e.dataset.anywhere) e.disabled = true;
  }
}

function renameForm(t) {
  const cancel = el('button', { type: 'button', onclick: () => { $('result').hidden = true; } }, T('Cancel'));
  const form = el('form', {}, el('h2', {}, T`Rename ${t.name}`),
    field(T('New name'), { name: 'name', required: true, value: t.name }),
    el('p', { className: 'dim' }, T('Users, radios and settings stay as they are.')),
    el('div', { className: 'buttons' }, el('button', { className: 'primary' }, T('Save')), cancel));
  onSubmit(form, async (v) => {
    await api('POST', '/api/admin/talkgroups/rename', { talkgroup: t.id, name: v.name });
    $('result').hidden = true;
    await showAdmin();
  });
  return form;
}

// showMembers lists the users of a talkgroup, to remove them one by one.
function showMembers(d, id) {
  const t = d.talkgroups.find((x) => x.id === id);
  const change = (m, member) => async () => {
    await api('POST', '/api/admin/talkgroups/member', { user: m.user, talkgroup: id, member });
    const fresh = await api('GET', '/api/admin');
    draw(fresh);
    showMembers(fresh, id);
  };
  const rows = (t.members ?? []).map((m) => {
    const u = d.users.find((x) => x.id === m.user);
    const button = m.removed ? sure(T('Let back in'), '', change(m, true)) : sure(T('Remove'), T`Remove ${u.handle} from ${t.name}?`, change(m, false));
    button.ariaLabel = m.removed ? T`Let ${u.handle} back into ${t.name}` : T`Remove ${u.handle} from ${t.name}?`;
    button.disabled = !d.canChange;
    const may = m.removed ? T('Removed') : m.rights.includes('channel') ? T('Listens, talks and changes channels')
      : m.rights.includes('talk') ? T('Listens and talks') : T('Listens only');
    return [u.handle, u.name, u.disabled ? `${may} · ${T('Disabled')}` : may, button];
  });
  result(el('h2', {}, T`Users of ${t.name}`),
    rows.length ? table([T('Handle'), T('Name'), T('Access'), ''], rows) : el('p', {}, T('No user has access to this talkgroup.')),
    el('p', { className: 'dim' }, T('Removing works at once, even during a call, and concerns only this talkgroup. To give access, choose Change access in the Users table.')),
    el('button', { type: 'button', onclick: () => { $('result').hidden = true; } }, T('Close')));
}

// notMain explains what can be done on a control node that is not the main one.
function notMain(d) {
  const main = d.control?.nodes.find((n) => n.main);
  return el('div', { className: 'message' },
    el('strong', {}, main ? T`Changes are made on the main control node, ${main.name}.` : T('Changes are made on the main control node.')), ' ',
    main ? el('a', { href: `${main.web}/` }, T('Open it')) : null, ' ',
    d.clusterManager ? T('Here you can still disable a user, for example when the main control node cannot be reached. The main control node then disables the user everywhere.') : null);
}

// sure makes a button ask before it does something that is hard to undo.
export function sure(label, question, f) {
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
  const state = n.control ? T`Online, connected to ${n.control}` : n.online ? T('Online') : n.enrolled ? T('Offline') : T('Waiting for enrolment');
  const rows = n.radios.map((r) => {
    const x = r.interface;
    const card = x ? n.cards.find((c) => c.id === x.card) : null;
    const what = !x ? T('Not set up') : !n.online ? '' : card ? card.name : T('Card not found');
    const now = r.details.channels?.find((c) => c.number === r.channel);
    return [r.details.model ? el('span', {}, r.name, el('br'), el('span', { className: 'dim' }, r.details.model)) : r.name,
      `${r.talkgroup} (${r.network})`, !r.online ? T('Not connected') : r.udp ? T('Connected') : T('Connected without UDP'), what,
      now ? `${now.number}: ${channelName(now)}` : r.channel ? T`Channel ${r.channel}` : T('Not known'),
      d.radioManager ? limitSelect(T`Talk time limit of ${r.name}`, r.talkLimit, T('As the talkgroup'), async (seconds) => {
        await api('POST', '/api/admin/radios/limit', { radio: r.id, seconds });
      }) : r.talkLimit ? T`${r.talkLimit} seconds` : T('As the talkgroup'),
      d.radioManager ? el('div', { className: 'buttons' },
        el('button', { type: 'button', ariaLabel: T`Set up ${r.name}`, onclick: () => showInterface(d, n, r) }, T('Set up')),
        el('button', { type: 'button', ariaLabel: T`Details of ${r.name}`, onclick: () => showDetails(d, r) }, T('Details')),
        sure(T('Remove'), T('Remove this radio?'), async () => {
          await api('POST', '/api/admin/radios/remove', { radio: r.id });
          await showAdmin();
        })) : null];
  });
  const free = n.cards.filter((c) => !used.includes(c.id));
  const parts = [el('h2', {}, n.name),
    el('p', { className: 'dim' }, [state, n.computer, n.version && T`version ${n.version}`].filter(Boolean).join(' · ')),
    n.update ? el('p', {}, T`Update: ${UPDATE[n.update.state]?.(n.update.version) ?? n.update.state}`) : null,
    n.radios.length ? table([T('Radio'), T('Talkgroup'), T('State'), T('Interface card'), T('Channel'), T('Talk time limit'), ''], rows)
      : el('p', {}, T('No radio has been set up, so this node cannot transmit.'))];
  if (free.length) {
    parts.push(el('p', {}, T('Cards that no radio uses:')), el('ul', {}, ...free.map((c) =>
      el('li', {}, c.problem ? T`${c.name}: cannot be used, because ${c.problem}` : c.name))));
  } else if (n.online && !n.radios.length) {
    parts.push(el('p', { className: 'dim' }, T('The node has found no interface card. Connect one and choose Refresh.')));
  }
  if (d.radioManager) {
    const add = n.online ? el('button', { type: 'button', className: 'primary', onclick: () => showInterface(d, n, null) }, T('Add a radio')) : null;
    const report = n.online && !n.control ? el('button', { type: 'button', onclick: () => run(() => saveReport(n)) }, T('Save a report')) : null;
    if (report) report.dataset.anywhere = '1';
    parts.push(el('div', { className: 'buttons' }, add, report,
      sure(n.enrolled ? T('Replace node') : T('New code'), n.enrolled ? T('Disconnect the current node?') : '', async () => {
        showCode(await api('POST', '/api/admin/nodes/enrol', { node: n.id }));
        await showAdmin();
      }),
      n.radios.length ? null : sure(T('Remove node'), T('Remove this node?'), async () => {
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
    .map((c) => option(c.byPort ? T`${c.name}, by its USB port` : c.name, c.id));
  if (now.card && !n.cards.some((c) => c.id === now.card)) cards.push(option(T('The card set up earlier, not found now'), now.card));
  if (!cards.length) {
    result(el('h2', {}, T('No free interface card')), el('p', {}, T('Connect a card to the node, choose Refresh and try again.')));
    return;
  }
  const card = el('select', { name: 'card' }, ...cards);
  if (now.card) card.value = now.card;
  const kind = el('select', { name: 'profile' });
  const kinds = () => {
    const simulated = card.value === 'simulated';
    kind.replaceChildren(...d.profiles.filter((p) => (p.id === 'simulated') === simulated)
      .map((p) => option(p.tested ? p.name : T`${p.name} (not tested yet)`, p.id)));
    if ([...kind.options].some((o) => o.value === now.profile)) kind.value = now.profile;
  };
  card.addEventListener('change', kinds);
  kinds();

  const live = el('p', { role: 'status' }, n.control ? T`The radio node is connected to ${n.control}. Open the management page there for readings and tests.` : T('Waiting for readings…'));
  const meter = el('meter', { min: -60, max: 0, high: -6, value: -60, ariaLabel: T('Received sound') });
  const test = r && !n.control ? sure(T('Test transmission'), T('Transmit a tone for 5 seconds?'), async () => {
    delete test.dataset.sure;
    test.textContent = T('Test transmission');
    await api('POST', '/api/admin/radios/test', { radio: r.id });
  }) : null;
  const close = el('button', { type: 'button' }, T('Close'));
  const form = el('form', {},
    el('h2', {}, r ? T`Set up ${r.name}` : T`Add a radio to ${n.name}`),
    r ? null : field(T('Name of the radio'), { name: 'name', required: true }),
    r ? null : el('label', {}, T('Talkgroup'), ' ', el('select', { name: 'talkgroup', required: true },
      ...d.talkgroups.map((t) => option(`${t.name} (${t.network})`, t.id)))),
    el('label', {}, T('Interface card'), ' ', card), el('label', {}, T('Kind'), ' ', kind),
    range(T('Receive level'), 'rxLevel', now.rxLevel), check(T('Boost a weak receive signal'), 'rxBoost', now.rxBoost),
    range(T('Transmit level'), 'txLevel', now.txLevel),
    el('label', {}, T('While the radio receives, its squelch line is'), ' ', el('select', { name: 'squelchHigh' },
      option(T('low (usual)'), ''), option(T('high'), '1'))),
    check(T('The radio can receive while it transmits, like a repeater'), 'duplex', now.duplex),
    r ? el('div', {}, el('h3', {}, T('Now')), live, meter,
      el('p', { className: 'dim' }, T('Set the receive level so that normal speech peaks at about −12 dB. Save to try a change.'))) : null,
    el('div', { className: 'buttons' }, el('button', { className: 'primary' }, r ? T('Save') : T('Add radio')), test, close));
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
  if (r && !n.control) follow(n, r, form, live, meter);
}

// hertz reads a frequency typed in MHz, with a decimal point or comma.
function hertz(text, what) {
  const t = text.trim().replace(',', '.');
  if (!/^\d+(\.\d{1,6})?$/.test(t)) throw new Error(T`${what}: write the frequency in MHz, for example 68.425.`);
  return Math.round(Number(t) * 1e6);
}

// showDetails describes the radio itself and its channels.
function showDetails(d, r) {
  say('');
  const now = r.details;
  const plan = d.choices.plans[r.network] ?? [];
  const select = (name, value, options) => {
    const s = el('select', { name }, ...options);
    s.value = value;
    return s;
  };
  const list = el('div', { className: 'channels' });
  const current = el('select', { name: 'current' });
  const cards = () => [...list.children];
  const number = (c) => c.querySelector('[name=number]').value;
  const showCurrent = () => {
    const was = current.value;
    current.replaceChildren(option(T('Not known'), 0), ...cards().filter(number)
      .map((c) => option(`${number(c)}: ${channelName({
        name: c.querySelector('[name=channelName]').value, tacticalName: c.querySelector('[name=tacticalName]').value,
      })}`, number(c))));
    current.value = was;
    if (current.selectedIndex < 0) current.value = 0;
  };

  const tones = (name, value) => select(name, value, [option(T('None'), 0), ...d.choices.tones.map((t) => option(`${decimal((t / 10).toFixed(1))} Hz`, t))]);
  const addChannel = (c) => {
    const listen = c.rx && !c.tx;
    const receive = field(T('Receive, MHz'), { name: 'rx', required: true, inputMode: 'decimal', value: c.rx ? mhz(c.rx) : '' });
    const transmit = field(T('Transmit, MHz'), {
      name: 'tx', inputMode: 'decimal', placeholder: T('Same as receive'), value: c.tx && c.tx !== c.rx ? mhz(c.tx) : '',
    });
    const only = check(T('Only for listening, never transmits'), 'listenOnly', listen);
    const kind = select('modulation', c.modulation, d.choices.modulations.map((m) => option(m.name, m.id)));
    const rxTone = tones('rxTone', c.rxTone ?? 0);
    const txTone = tones('txTone', c.txTone ?? 0);
    const power = field(T('Transmit power, W'), { name: 'power', inputMode: 'decimal', placeholder: T('Not known'), value: c.power ? decimal(String(c.power / 1000)) : '' });
    const remove = el('button', { type: 'button' }, T('Remove channel'));
    const root = el('fieldset', {}, el('legend', {}, T('Channel')),
      field(T('Number'), { name: 'number', type: 'number', min: 1, max: 9999, required: true, value: c.number }),
      field(T('Official name'), { name: 'channelName', required: true, maxLength: 40, value: c.name ?? '' }),
      field(T('Tactical name, if any'), { name: 'tacticalName', maxLength: 40, placeholder: T('Like SAR OPS 1'), value: c.tacticalName ?? '' }),
      receive, transmit, el('label', {}, T('Modulation'), ' ', kind), power,
      el('label', {}, T('Receive CTCSS'), ' ', rxTone), el('label', {}, T('Transmit CTCSS'), ' ', txTone), only, remove);
    // Fields that mean nothing for this channel cannot be filled in.
    const show = () => {
      const silent = only.querySelector('input').checked;
      const fm = d.choices.modulations.find((m) => m.id === kind.value)?.tones;
      transmit.querySelector('input').disabled = silent;
      transmit.querySelector('input').placeholder = silent ? '' : T('Same as receive');
      power.querySelector('input').disabled = silent;
      power.querySelector('input').placeholder = silent ? '' : T('Not known');
      rxTone.disabled = !fm;
      txTone.disabled = !fm || silent;
    };
    root.addEventListener('input', () => { show(); showCurrent(); });
    remove.addEventListener('click', () => { root.remove(); showCurrent(); });
    show();
    list.append(root);
    return root;
  };
  for (const c of now.channels ?? []) addChannel(c);
  showCurrent();
  current.value = now.current ?? 0;

  const next = () => Math.max(0, ...cards().map((c) => Number(number(c)))) + 1;
  const append = (c) => {
    const root = addChannel(c);
    showCurrent();
    root.querySelector('[name=channelName]').focus();
  };
  const add = el('button', { type: 'button', onclick: () => append({ number: next(), modulation: d.choices.modulations[0].id }) }, T('Add a channel'));
  const fromPlan = plan.length ? el('select', { ariaLabel: T`Add an ${r.network} channel` }, option(T`Add an ${r.network} channel…`, ''),
    ...plan.map((p) => option(`${p.number}: ${mhz(p.frequency)} MHz, ${p.use}`, p.number))) : null;
  fromPlan?.addEventListener('change', () => {
    const p = plan.find((x) => x.number === Number(fromPlan.value));
    fromPlan.value = '';
    if (p) append({ number: next(), name: `RHA CH${p.number}`, rx: p.frequency, tx: p.frequency, modulation: 'fm-25' });
  });
  const close = el('button', { type: 'button', onclick: () => { form.remove(); $('result').hidden = true; } }, T('Close'));
  const form = el('form', {}, el('h2', {}, T`Details of ${r.name}`),
    el('p', {}, T('Write down here how the radio itself has been programmed. This does not program the radio or change its frequency or power.')),
    field(T('Type of radio, for example Motorola CM360'), { name: 'model', maxLength: 40, value: now.model ?? '' }),
    el('label', {}, T('How the radio can change channel'), ' ', select('channelChange', now.channelChange ?? '',
      [option(T('Not known'), ''), ...d.choices.channelChanges.map((c) => option(c.name, c.id))])),
    el('p', { className: 'dim' }, r.selectable ? T`This interface card can choose channels 1 to ${r.selectable}. Dispatchers can choose only the ones listed here, if there are any.`
      : r.online ? T('This interface card cannot change channel, so the radio stays on the channel set on it by hand.')
        : T('The radio is not connected, so it is not known whether its interface card can change channel.')),
    el('h3', {}, T('Channels')),
    el('p', { className: 'dim' }, T('The official name stays the same everywhere. The tactical name belongs to this radio only, and dispatchers see both.')), list,
    el('div', { className: 'buttons' }, add, fromPlan),
    plan.length ? el('p', { className: 'dim' }, T('The RHA68 frequencies come from Traficom regulation 15 AW/2026 M, section 11.3. Check there who may use a channel, with what power and where.')) : null,
    r.selectable ? null : el('label', {}, T('The radio is now on channel'), ' ', current),
    el('div', { className: 'buttons' }, el('button', { className: 'primary' }, T('Save')), close));
  onSubmit(form, async () => {
    const channels = cards().map((c) => {
      const v = (name) => c.querySelector(`[name=${name}]`);
      const on = (name) => (v(name).disabled ? '' : v(name).value.trim());
      const n = Number(v('number').value);
      const rx = hertz(v('rx').value, T`Channel ${n}`);
      const watts = on('power').replace(',', '.');
      if (watts && !/^\d+(\.\d+)?$/.test(watts)) throw new Error(T`Channel ${n}: write the power in watts, for example 10.`);
      return {
        number: n, name: v('channelName').value, tacticalName: v('tacticalName').value, rx,
        tx: v('listenOnly').checked ? 0 : on('tx') ? hertz(on('tx'), T`Channel ${n}`) : rx,
        rxTone: Number(on('rxTone')), txTone: Number(on('txTone')), modulation: v('modulation').value, power: Math.round(Number(watts) * 1000),
      };
    });
    const f = form.elements;
    await api('POST', '/api/admin/radios/details', {
      radio: r.id,
      details: { model: f.model.value, channelChange: f.channelChange.value, channels, current: r.selectable ? now.current ?? 0 : Number(current.value) },
    });
    const fresh = await api('GET', '/api/admin');
    draw(fresh);
    form.remove();
    result(el('p', {}, T`The details of ${r.name} are saved.`));
  });
  result(form);
}

// follow shows a radio's readings for as long as its form is on the page.
async function follow(n, r, form, live, meter) {
  while (form.isConnected && !$('result').hidden && !document.hidden) {
    try {
      const s = (await api('GET', `/api/admin/nodes/live?node=${encodeURIComponent(n.id)}`)).radios.find((x) => x.id === r.id);
      const state = !s ? T('The node is starting the radio.') : s.problem ? T`Problem: ${s.problem}.` : !s.deviceOk ? T('The interface card is not connected.')
        : [s.squelch ? T('Squelch open.') : T('Squelch closed.'), s.transmitting ? T('TRANSMITTING.') : '',
          T`Received sound ${Math.round(s.level)} dB, peak ${Math.round(s.peak)} dB.`].filter(Boolean).join(' ');
      live.textContent = state;
      meter.value = s?.deviceOk ? s.peak : -60;
    } catch (e) {
      live.textContent = e.message;
    }
    await new Promise((done) => { setTimeout(done, 400); });
  }
  if (form.isConnected && document.hidden) document.addEventListener('visibilitychange', () => follow(n, r, form, live, meter), { once: true });
}

// authenticatorField decides whether the user may sign in with a password only.
function authenticatorField(u) {
  const manager = u.grants.some((g) => ['cluster_manager', 'radio_node_manager'].includes(g.right));
  const box = check(T('Must use an authenticator app to sign in'), 'requireAuthenticator', u.requireAuthenticator);
  box.querySelector('input').disabled = manager;
  const effect = manager ? T('Always required for a user with management rights.')
    : [T('Strongly recommended for every role. Without the tick, the user is only advised to use one.'),
      u.id && !u.authenticator ? T('If you tick it now, the user is signed out at once and sets up the app when they next sign in on the web page.') : ''].join(' ');
  return [box, el('p', { className: 'dim' }, effect)];
}

// ruleOf leaves the rule out where the form cannot change it.
const ruleOf = (form) => {
  const box = form.elements.requireAuthenticator;
  return box.disabled ? {} : { requireAuthenticator: box.checked };
};

// accessFields asks what a user may use. With a user, it shows their access now.
function accessFields(d, u = { networks: [], grants: [] }) {
  const grants = u.grants.filter((g) => ['listen', 'talk', 'channel'].includes(g.right));
  const can = (right) => grants.some((g) => g.right === right);
  const role = can('channel') ? 'dispatcher' : can('listen') && !can('talk') ? 'listener' : 'operator';
  const notIn = d.talkgroups.filter((t) => u.notIn?.includes(t.id)).map((t) => t.name);
  const select = (name, value, options) => {
    const s = el('select', { name }, ...options);
    if (options.some((o) => o.value === value)) s.value = value;
    return s;
  };
  return [
    field(T('RHA68 handle, needed for RHA68'), { name: 'rha68Handle', value: u.rha68Handle ?? '' }),
    field(T('Amateur radio callsign, if any'), { name: 'callsign', value: u.callsign ?? '' }),
    el('fieldset', {}, el('legend', {}, T('Network types')), ...d.networks.map((n) =>
      el('label', { className: 'inline' },
        el('input', { type: 'checkbox', name: 'networks', value: n, checked: u.networks.includes(n) }), n))),
    el('label', {}, T('Role'), ' ', select('role', role, [
      option(T('Operator: listen and talk'), 'operator'),
      option(T('Dispatcher: also change channels'), 'dispatcher'),
      option(T('Listener: listen only'), 'listener')])),
    el('label', {}, T('Where'), ' ', select('scope', u.id && !grants.length ? 'none' : grants[0]?.scope, [
      option(T('All talkgroups of the chosen network types'), 'cluster'),
      ...d.talkgroups.map((t) => option(T`Only ${t.name} (${t.network})`, `talkgroup:${t.id}`)),
      ...(u.id ? [option(T('No talkgroups'), 'none')] : [])])),
    notIn.length ? el('p', { className: 'dim' }, T`Removed from ${notIn.join(', ')}. This stays so with all talkgroups. To let the user back in, choose Users in the Talkgroups table.`) : null,
    ...authenticatorField(u),
  ];
}

// appState tells whether a user has an authenticator app, and must have one.
const appState = (u) => (u.authenticator ? u.requireAuthenticator ? T('In use, required') : T('In use')
  : u.requireAuthenticator ? T('Required, not set up yet') : T('Not in use'));

function accessForm(d, u) {
  const cancel = el('button', { type: 'button' }, T('Cancel'));
  cancel.addEventListener('click', () => { $('result').hidden = true; });
  const form = el('form', {}, el('h2', {}, T`Access of ${u.handle}`),
    el('p', { className: 'dim' }, T('Management rights stay as they are.')), ...accessFields(d, u),
    el('div', { className: 'buttons' }, el('button', { className: 'primary' }, T('Save access')), cancel));
  onSubmit(form, async (v) => {
    await api('POST', '/api/admin/users/access', { ...v, ...ruleOf(form), user: u.id, networks: new FormData(form).getAll('networks') });
    $('result').hidden = true;
    await showAdmin();
  });
  return form;
}

function userForm(d) {
  const form = el('form', { className: 'card' }, el('h2', {}, T('Add a user')),
    field(T('Name'), { name: 'name', required: true }),
    field(T('Email'), { name: 'email', type: 'email', required: true }),
    field(T('Phone'), { name: 'phone', type: 'tel', required: true }),
    field(T('Cluster handle, shown to other dispatchers'), { name: 'handle', required: true }),
    ...accessFields(d),
    el('button', { className: 'primary' }, T('Add and make an invitation')));
  onSubmit(form, async (v) => {
    v.networks = new FormData(form).getAll('networks');
    const r = await api('POST', '/api/admin/users', { ...v, ...ruleOf(form) });
    await showAdmin();
    showInvite(v.name, r.invite);
  });
  return form;
}
