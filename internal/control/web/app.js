// SPDX-FileCopyrightText: © 2026 Kauto Huopio OH2LFM
// SPDX-License-Identifier: GPL-2.0-or-later

import { $, el, api, say, onSubmit, mhz, channelName } from './lib.js';
import { dateTime, language, onLanguage, T, translate } from './lang.js';
import { showAdmin } from './admin.js';
import { canPasskey, passkeyLogin } from './keys.js';
import * as nodes from './nodes.js';
import { addPlayer, micReady, micTrack, removePlayer, setQuiet, setTalking, setVolume, startSound, stopSound, tone } from './sound.js';

const views = ['login', 'invite', 'authenticator', 'start', 'talk', 'admin'];
function show(view) {
  for (const v of views) $(v).hidden = v !== view;
  $('to-admin').hidden = !(view === 'talk' && state?.manager) || nodes.away();
  $('to-talk').hidden = view !== 'admin';
  $('logout').hidden = ['login', 'invite', 'authenticator'].includes(view);
}

let state = null; // the newest state from the control node
let ws = null;
let pc = null;
let running = false;
let pageVersion = null; // the control node's version when the page connected first
let lastTick = 0;
let tickAt = 0;
let silentAt = 0; // when the control node last said anything on this connection
// The connected talkgroups, which get the user's voice. After a reload it is
// never more than one, so that nobody talks to several without choosing them.
const selected = new Set([localStorage.getItem('selected')].filter(Boolean));
// Someone who loses a connected talkgroup cannot talk until they choose one
// again. Otherwise the next press would go to people they did not choose. An
// empty text is kept for this, so that a reload does not end it.
let mustChoose = localStorage.getItem('selected') === '';
const tiles = new Map();

// ---- Connection ----

async function start() {
  say('');
  await startSound(() => {
    // The microphone went away or changed, so nobody would hear the user.
    release();
    render();
  });
  running = true;
  show('talk');
  connect();
}

// connect keeps trying. attempt tells whether this try is still the latest one.
let attempt = 0;
async function connect() {
  const mine = ++attempt;
  const current = () => running && attempt === mine;
  setLink(() => T('Connecting…'));
  let url;
  try {
    url = await nodes.address();
  } catch (e) {
    if (!current()) return;
    if (e.signedOut) signedOut();
    else retry();
    return;
  }
  if (!current()) return;
  const socket = new WebSocket(url);
  ws = socket;
  socket.onmessage = (ev) => {
    if (ws === socket) receive(JSON.parse(ev.data));
  };
  socket.onopen = () => { silentAt = performance.now(); };
  socket.onclose = () => lost(socket);
  setTimeout(() => socket.readyState === WebSocket.CONNECTING && lost(socket), 6000);
}

// lost ends a connection. The browser may take long to notice that the control
// node is gone, so the page does not wait for it.
function lost(socket) {
  if (ws !== socket) return;
  ws = null;
  socket.close();
  dropped();
  if (running) retry();
}

async function retry() {
  nodes.notReached();
  const mine = ++attempt;
  setLink(nodes.lostText);
  await new Promise((r) => { setTimeout(r, 1000 + Math.random() * 1000); });
  if (!running || attempt !== mine) return;
  if (!nodes.away()) {
    try {
      const s = await api('GET', '/api/session', undefined, {}, 6000);
      if (!running || attempt !== mine) return;
      if (!s.signedIn) { signedOut(); return; }
    } catch {
      if (running && attempt === mine) retry(); // still offline
      return;
    }
  }
  connect();
}

function signedOut() {
  stop();
  show('login');
  say(T('You have been signed out.'));
}

function dropped() {
  release();
  pc?.close();
  pc = null;
  tickAt = 0;
  silentAt = 0;
  if (state) for (const tg of state.talkgroups) { tg.talker = ''; tg.mine = false; }
  render();
}

function stop() {
  running = false;
  attempt += 1;
  release();
  const socket = ws;
  ws = null;
  socket?.close();
  nodes.forget();
  nodes.showLost(false);
  pc?.close();
  pc = null;
  finishRelease();
  stopSound();
  state = null;
  for (const t of tiles.values()) t.root.remove();
  tiles.clear();
  setLink(() => '');
  $('me').textContent = '';
}

const send = (m) => { if (ws?.readyState === WebSocket.OPEN) ws.send(JSON.stringify(m)); };

async function receive(m) {
  silentAt = performance.now();
  if (m.tick) {
    lastTick = m.tick;
    const first = !tickAt;
    tickAt = performance.now();
    if (first) {
      nodes.reached();
      setLink(() => (nodes.away() ? T`Connected to ${nodes.here()}` : T('Connected')));
      render();
    }
    send({ beat: m.tick });
  } else if (m.pass) {
    nodes.setPass(m.pass);
  } else if (m.state) {
    const before = new Map((state?.talkgroups || []).map((t) => [t.id, t]));
    state = m.state;
    // A page from before an update may not fit the new software. The user
    // chooses when to reload, because the sound stops until they start again.
    nodes.setNodes(state.controlNodes);
    if (!nodes.away()) {
      pageVersion ??= state.version;
      $('updated').hidden = state.version === pageVersion;
    }
    $('added').hidden = !nodes.added();
    showToken(state.downloadToken);
    $('recommend').hidden = !state.noAuthenticator || later || nodes.away();
    if (pressed) {
      if (!pressed.granted && state.talkgroups.some((t) => t.mine)) {
        const mine = state.talkgroups.filter((t) => t.mine);
        pressed.granted = true;
        pressed.limit = Math.min(...mine.map((t) => t.talkLimit)) * 1000;
        pressed.ends = performance.now() + Math.min(...mine.map((t) => t.talkLeftMs));
        tone('permit');
      }
      // Cut off: a time limit, or someone with priority.
      const cut = state.talkgroups.filter((t) => !t.mine && before.get(t.id)?.mine && pressed.ids.includes(t.id));
      if (cut.length) {
        tone('denied');
        const again = pressed.sticky ? T('Press again to talk.') : T('Release the button and press again to talk.');
        const why = cut.some((t) => t.limitReached) ? T('Your talk time ended.') : T('Your transmission was cut off.');
        if (!notReached(cut.map((t) => t.id))) say(`${why} ${again}`);
        else say(T`Your transmission was cut off in ${names(cut.map((t) => t.id))}. The others still hear you.`);
      }
    }
    render();
  } else if (m.offer) {
    sendPlace(); // the control node forgets both when the connection ends
    sendLanguage();
    await answer(m.offer);
  } else if (m.denied) {
    const id = m.denied.talkgroup;
    if (id && pressed?.ids.includes(id) && notReached([id])) {
      say(T`Your call does not reach ${names([...pressed.missed])}.`);
      render();
      return;
    }
    if (id) { tone('denied'); render(); }
    say(T`Not possible: ${m.denied.reason}.`);
  }
}

async function answer(sdp) {
  pc?.close();
  const conn = new RTCPeerConnection();
  pc = conn;
  conn.ontrack = (ev) => {
    const id = ev.streams[0]?.id;
    const t = tiles.get(id);
    if (!t) return;
    t.audio.srcObject = new MediaStream([ev.track]);
    t.audio.play().catch(() => say(T('The browser blocked the sound. Click anywhere on the page.')));
  };
  await conn.setRemoteDescription({ type: 'offer', sdp });
  const talkBack = conn.getTransceivers()[0];
  talkBack.direction = 'sendonly'; // silence, except while the user talks
  await talkBack.sender.replaceTrack(micTrack());
  await conn.setLocalDescription(await conn.createAnswer());
  if (conn.iceGatheringState !== 'complete') {
    await new Promise((done) => {
      conn.addEventListener('icegatheringstatechange', () => conn.iceGatheringState === 'complete' && done());
      setTimeout(done, 2000);
    });
  }
  if (pc !== conn) return;
  send({ answer: conn.localDescription.sdp });
  conn.onconnectionstatechange = () => {
    if (pc === conn && conn.connectionState === 'failed' && ws) lost(ws);
  };
}

function sendPlace() { send({ place: $('place').value }); }
function sendLanguage() { send({ language }); }

// Five seconds without a word is the end of a connection.
setInterval(() => {
  if (ws && silentAt && performance.now() - silentAt > 5000) lost(ws);
}, 1000);

let linkText = () => '';
function setLink(text) {
  linkText = text;
  $('link').textContent = text();
}

setInterval(() => {
  if (tickAt && performance.now() - tickAt > 1500) {
    // The control node has stopped answering. Do not pretend to transmit.
    release();
    setLink(() => T('Connection problem…'));
    tickAt = 0;
    render();
  }
  showTimeLeft();
}, 250);

// ---- Talking ----

// While the user talks: the talkgroups to talk to, whether any of them was
// granted, those that do not get the call, and when the talk time ends.
let pressed = null;
let releasing = null;
let endedAt = -Infinity; // when the control node ended or refused the latest call

// With a sticky talk button, one press starts to talk and the next one stops.
$('sticky').checked = localStorage.getItem('sticky') === '1';
$('sticky').addEventListener('change', () => {
  localStorage.setItem('sticky', $('sticky').checked ? '1' : '');
  release();
  render();
});

const names = (ids) => state.talkgroups.filter((t) => ids.includes(t.id)).map((t) => t.name).join(', ');

// press talks to every connected talkgroup. The talk button of a panel that is
// not connected talks to that talkgroup only.
function press(id) {
  if (pressed?.sticky) { release(); return; }
  // Somebody who meant to stop just as the time ran out must not start again.
  if ($('sticky').checked && performance.now() - endedAt < 1000) return;
  if (pressed || !state || !micReady() || !tickAt || mustChoose) return;
  if (id && !selected.has(id)) selectOnly(id);
  const ids = state.talkgroups.filter((t) => t.canTalk && selected.has(t.id)).map((t) => t.id);
  if (!ids.length) return;
  finishRelease();
  say('');
  pressed = { ids, sticky: $('sticky').checked, granted: false, missed: new Set() };
  setQuiet(ids.length > 1);
  setTalking(true);
  send({ ptt: { talkgroups: ids, on: true, tick: lastTick } });
  render();
}

// notReached notes talkgroups that do not get the call. It ends the press and
// returns false when none is left.
function notReached(ids) {
  for (const id of ids) pressed.missed.add(id);
  if (pressed.missed.size < pressed.ids.length) return true;
  endPress();
  return false;
}

// letGo ends the call when a button or key goes up, unless it is sticky.
function letGo() {
  if (!pressed?.sticky) release();
}

// showTimeLeft counts down, and beeps once when the end is near.
function showTimeLeft() {
  const left = pressed?.granted ? Math.max(0, pressed.ends - performance.now()) : 0;
  const near = left <= Math.min(10000, pressed?.limit / 3);
  if (pressed?.granted && near && !pressed.warned) {
    pressed.warned = true;
    tone('warning');
  }
  for (const tg of state?.talkgroups ?? []) {
    const t = tiles.get(tg.id);
    if (!t) continue;
    t.left.hidden = !(tg.mine && pressed?.granted);
    t.left.classList.toggle('near', near);
    const s = Math.ceil(left / 1000);
    const clock = `${Math.floor(s / 60)}:${String(s % 60).padStart(2, '0')}`;
    t.left.textContent = T`${clock} left`;
  }
}

function release() {
  if (!pressed) return;
  pressed = null;
  // Keep going for a moment, so that the last syllable is not cut.
  releasing = setTimeout(finishRelease, 120);
  render();
}

function finishRelease() {
  if (!releasing) return;
  clearTimeout(releasing);
  releasing = null;
  send({ ptt: { on: false, tick: 0 } });
  setTalking(false);
  setQuiet(false);
}

function endPress() {
  pressed = null;
  endedAt = performance.now();
  setTalking(false);
  setQuiet(false);
}

function selectOnly(id) {
  if (pressed || !state?.talkgroups.find((t) => t.id === id)?.canTalk) return;
  selected.clear();
  selected.add(id);
  mustChoose = false;
  localStorage.setItem('selected', id);
  render();
}

// toggle connects one more talkgroup or takes it away. One always stays.
function toggle(id) {
  if (pressed || !state?.talkgroups.find((t) => t.id === id)?.canTalk) return;
  if (mustChoose) { selectOnly(id); return; }
  if (!selected.has(id)) selected.add(id);
  else if (selected.size > 1) selected.delete(id);
  render();
}

// The space bar talks, except in a field that uses it. A slider does not.
const typing = (e) => e.closest?.('input:not([type=range]), select, textarea');
addEventListener('keydown', (ev) => {
  if (ev.code !== 'Space' || $('talk').hidden || typing(ev.target)) return;
  ev.preventDefault();
  if (!ev.repeat) press();
});
addEventListener('keyup', (ev) => {
  if (ev.code !== 'Space' || $('talk').hidden) return;
  if (!typing(ev.target)) ev.preventDefault();
  letGo(); // also when the user went to a field while talking
});
// A tick box or list keeps the focus after a mouse click, and would then take
// the space bar. Somebody who uses the keyboard still needs the focus there.
let byPointer = false;
addEventListener('pointerdown', () => { byPointer = true; }, true);
addEventListener('keydown', () => { byPointer = false; }, true);
$('talk').addEventListener('change', (ev) => {
  if (byPointer && ev.target.matches('input[type=checkbox], select')) ev.target.blur();
});
// A key or button release is not reported to a page in the background. A sticky
// call goes on while the user works in another window, but not out of sight.
addEventListener('blur', letGo);
document.addEventListener('visibilitychange', () => document.hidden && release());
addEventListener('pagehide', () => { release(); finishRelease(); });

// ---- Talkgroup panels ----

function makeTile(tg) {
  const t = { radios: new Map() };
  t.audio = el('audio', { autoplay: true });
  const player = addPlayer(tg.id, t.audio);
  // Only fixed texts here, because translate below would also take a typed one.
  t.name = el('h2', { id: `tg-${tg.id}` });
  t.network = el('span', { className: 'dim' });
  t.status = el('div', { className: 'status', role: 'status' });
  t.left = el('div', { className: 'left', hidden: true });
  t.ptt = el('button', { className: 'ptt', type: 'button' });
  t.ptt.addEventListener('pointerdown', (ev) => {
    if (ev.button !== 0 || ev.ctrlKey || ev.metaKey) return; // Ctrl+click connects
    t.ptt.setPointerCapture(ev.pointerId);
    press(tg.id);
  });
  for (const e of ['pointerup', 'pointercancel', 'lostpointercapture']) t.ptt.addEventListener(e, letGo);
  t.ptt.addEventListener('contextmenu', (ev) => ev.preventDefault());
  t.pick = el('button', { type: 'button', className: 'pick', title: 'Ctrl+click on the panel does the same' });
  const volume = el('input', { type: 'range', min: 0, max: 1, step: 0.05, value: player.volume });
  const mute = el('button', { type: 'button', className: 'mute' });
  t.showMute = () => {
    mute.textContent = player.muted ? T('Muted') : T('Mute');
    mute.setAttribute('aria-pressed', player.muted);
  };
  t.showMute();
  volume.addEventListener('input', () => {
    setVolume(tg.id, Number(volume.value), player.muted);
  });
  mute.addEventListener('click', () => {
    setVolume(tg.id, player.volume, !player.muted);
    t.showMute();
  });
  t.list = el('ul');
  t.noRadios = el('p', { className: 'dim' }, 'No radios');
  t.people = el('ul');
  t.root = el('article', { className: 'tile' },
    el('div', { className: 'top' }, t.name, t.pick, t.network),
    el('div', { className: 'now' }, t.status, t.left), t.ptt,
    el('div', { className: 'volume' }, el('label', {}, 'Volume ', volume), mute),
    el('h3', {}, 'Radios'), t.noRadios, t.list,
    el('h3', {}, 'Dispatcher terminals'), t.people, t.audio);
  t.root.setAttribute('aria-labelledby', t.name.id);
  translate(t.root);
  t.root.addEventListener('click', (ev) => {
    if (ev.target === t.pick || ((ev.ctrlKey || ev.metaKey) && !ev.target.closest('input, select'))) toggle(tg.id);
    else if (!ev.target.closest('button, input, select, label')) selectOnly(tg.id);
  });
  return t;
}

// channelText names a radio's channel, with its frequency or frequency pair.
function channelText(c) {
  const f = !c.tx ? T`${mhz(c.rx)} MHz, listening only` : c.tx === c.rx ? `${mhz(c.rx)} MHz` : T`receives ${mhz(c.rx)}, transmits ${mhz(c.tx)} MHz`;
  return `${channelName(c)}, ${f}`;
}

function makeRadio(r) {
  const x = { text: el('span'), channel: el('select'), channels: '' };
  x.channel.addEventListener('change', () => {
    say('');
    send({ channel: { radio: r.id, channel: Number(x.channel.value) } });
    render(); // shows the old channel until the radio confirms the new one
  });
  x.root = el('li', {}, x.text, x.channel);
  return x;
}

function radioText(r) {
  if (!r.online) return T('offline');
  if (!r.deviceOk) return T('radio interface missing');
  if (r.timedOut) return T('PTT timeout, muted until the channel clears');
  if (r.transmitting) return T('transmitting');
  if (r.receiving) return T('receiving');
  return T('ready');
}

function talkerPlace(tg) {
  const place = tg.terminals.find((x) => x.talking)?.place;
  return place ? `, ${place}` : '';
}

function terminalRow(x) {
  const notes = [x.self && T('this terminal'), x.talking ? T('talking') : !x.canTalk && T('listens only')].filter(Boolean);
  return el('li', { className: x.talking ? 'talking' : '' },
    el('span', {}, el('strong', {}, x.name), x.place ? ` ${x.place}` : ''),
    el('span', { className: 'dim' }, notes.join(', ')));
}

// showToken warns about the token for downloading updates. Only a cluster manager
// gets the steps to replace it.
function showToken(t) {
  $('token').hidden = !t;
  if (!t) return;
  const when = t.expires && dateTime(t.expires, { dateStyle: 'long', timeStyle: 'short' });
  const text = !t.expired ? T`The GitHub token of ${state.node} expires on ${when}.`
    : when ? T`The GitHub token of ${state.node} expired on ${when}.` : T`GitHub no longer accepts the token of ${state.node}.`;
  // Screen readers read this out whenever it is set, so only when it is new.
  if ($('token-text').textContent !== text) $('token-text').textContent = text;
  $('token-effect').textContent = [
    t.expired ? T('Everything keeps working, but the control node cannot be updated until the token is replaced.')
      : T('After that, everything keeps working, but the control node cannot be updated until the token is replaced.'),
    t.replace ? '' : T('Please tell a cluster manager.')].join(' ');
  $('token-steps').hidden = !t.replace;
}

function render() {
  if (!state) return;
  $('cluster').textContent = state.cluster;
  $('node').textContent = `${state.node} ${state.version}`;
  $('me').textContent = state.handle;
  $('to-admin').hidden = $('talk').hidden || !state.manager || nodes.away();
  $('empty').hidden = state.talkgroups.length > 0;
  $('hint').textContent = `${$('sticky').checked ? T('Press a talk button to talk, and again to stop.') : T('Hold a talk button to talk.')} ${T('The space bar talks to every talkgroup marked CONNECTED. Ctrl+click on a panel, or its Connect button, connects more than one.')}`;
  $('hint').hidden = !state.talkgroups.some((t) => t.canTalk);
  const ids = new Set(state.talkgroups.map((t) => t.id));
  for (const [id, t] of tiles) if (!ids.has(id)) { t.root.remove(); tiles.delete(id); removePlayer(id); }
  const open = state.talkgroups.filter((t) => t.canTalk);
  if ([...selected].some((id) => !open.some((t) => t.id === id))) {
    selected.clear();
    mustChoose = true;
    localStorage.setItem('selected', '');
  }
  if (!selected.size && !mustChoose && open.length) {
    selected.add(open[0].id);
    localStorage.setItem('selected', open[0].id);
  }
  const connected = open.filter((t) => selected.has(t.id));
  $('connected').hidden = mustChoose ? !open.length : connected.length < 2;
  $('connected').textContent = mustChoose ? T('You can no longer talk in the talkgroup that you were connected to. You still hear the talkgroups below. To talk again, choose Connect on one of them.') : T`Connected to ${connected.length} talkgroups: ${connected.map((t) => `${t.name} (${t.network})`).join(', ')}. All of them hear you, but they do not hear each other. You hear nothing while you talk.`;

  for (const tg of state.talkgroups) {
    let t = tiles.get(tg.id);
    if (!t) {
      t = makeTile(tg);
      tiles.set(tg.id, t);
      $('tiles').append(t.root);
    }
    t.name.textContent = tg.name;
    t.network.textContent = tg.network;
    let kind = '';
    let text = T('Idle');
    if (!tickAt && !lastTick) text = T('Connecting…');
    else if (ws?.readyState !== WebSocket.OPEN) text = T('Offline');
    else if (tg.mine) { kind = 'transmitting'; text = T('You are talking'); }
    else if (pressed?.missed.has(tg.id) && !tg.talker) { kind = 'busy'; text = T('Your call does not get here'); }
    else if (tg.talker && pressed?.ids.includes(tg.id)) { kind = 'busy'; text = T`Busy: ${tg.talker}${talkerPlace(tg)}`; }
    else if (tg.talker) { kind = 'receiving'; text = T`Receiving: ${tg.talker}${talkerPlace(tg)}`; }
    else if (tg.radios.some((r) => r.timedOut)) {
      kind = 'busy';
      text = tg.radios.filter((r) => r.timedOut).map((r) => T`Radio ${r.name} PTT timeout`).join(', ');
    }
    t.root.className = `tile ${kind}${selected.has(tg.id) ? ' selected' : ''}`;
    t.status.textContent = text;
    t.ptt.hidden = !tg.canTalk;
    t.ptt.disabled = !micReady() || mustChoose;
    const several = connected.length > 1 && selected.has(tg.id);
    const sticky = $('sticky').checked;
    t.ptt.textContent = !micReady() ? T('No microphone') : pressed?.sticky ? T('Press to stop talking') : tg.mine ? T('Release to listen')
      : several ? (sticky ? T`Press to talk to ${connected.length} talkgroups` : T`Hold to talk to ${connected.length} talkgroups`)
        : sticky ? T('Press to talk') : T('Hold to talk');
    t.showMute();
    t.pick.hidden = !tg.canTalk;
    t.pick.textContent = selected.has(tg.id) ? T('CONNECTED') : T('Connect');
    t.pick.setAttribute('aria-label', `${tg.name}: ${t.pick.textContent}`);
    t.pick.setAttribute('aria-pressed', selected.has(tg.id));

    const seen = new Set();
    for (const r of tg.radios) {
      seen.add(r.id);
      let x = t.radios.get(r.id);
      if (!x) {
        x = makeRadio(r);
        t.radios.set(r.id, x);
        t.list.append(x.root);
      }
      x.channel.ariaLabel = T`Channel of ${r.name}`;
      x.text.textContent = `${r.name}: ${radioText(r)}`;
      // A radio with one channel here stays on the one set on it by hand.
      const choose = r.online && r.canChannel && r.channels > 1;
      if (r.online && r.current) x.text.textContent += choose ? `, ${channelText(r.current)}` : T`, channel ${r.current.number}: ${channelText(r.current)}`;
      else if (r.online && r.channels > 1 && !choose) x.text.textContent += T`, channel ${r.channel}`;
      const list = r.channelList?.map((c) => [c.number, `${c.number}: ${channelName(c)}`])
        ?? Array.from({ length: r.channels }, (_, i) => [i + 1, T`Channel ${i + 1}`]);
      if (!list.some(([n]) => n === r.channel)) list.unshift([r.channel, T`Channel ${r.channel}, not described`]);
      if (x.channels !== JSON.stringify(list)) {
        x.channels = JSON.stringify(list);
        x.channel.replaceChildren(...list.map(([n, name]) => new Option(name, n)));
      }
      x.channel.hidden = !choose;
      x.channel.disabled = r.transmitting;
      x.channel.value = r.channel;
    }
    for (const [id, x] of t.radios) if (!seen.has(id)) { x.root.remove(); t.radios.delete(id); }
    t.noRadios.hidden = tg.radios.length > 0;
    t.people.replaceChildren(...tg.terminals.map(terminalRow));
  }
  showTimeLeft();
}

// ---- Signing in ----

onSubmit($('login'), async (v, form) => {
  try {
    await api('POST', '/api/login', v);
  } catch (e) {
    if (!e.data?.setUpAuthenticator) throw e;
    form.reset();
    await showAuthenticator({ name: v.name, password: v.password, must: true });
    return;
  }
  form.reset();
  later = false;
  show('start');
});

// ---- Authenticator app ----

let later = false; // the user has put it off until the next sign-in
let setup = null; // whose app is being set up: name, password, must

// showAuthenticator asks for the password only if the page does not have it.
async function showAuthenticator(who) {
  setup = who;
  showWhy();
  $('authenticator-later').hidden = who.must;
  $('authenticator-password').hidden = Boolean(who.password);
  $('authenticator-code').hidden = true;
  show('authenticator');
  if (who.password) await showSecret();
}

function showWhy() {
  $('authenticator-why').textContent = setup.must
    ? T('Your cluster manager requires you to use an authenticator app on your phone. Then nobody can sign in as you with only your password.')
    : T('We strongly recommend an authenticator app on your phone. Then nobody can sign in as you with only your password.');
}

async function showSecret() {
  let r;
  try {
    r = await api('POST', '/api/authenticator', { name: setup.name, password: setup.password });
  } catch (e) {
    // The password may have been typed wrong, or too many people are signing in.
    setup.password = '';
    $('authenticator-password').hidden = false;
    throw e;
  }
  $('authenticator-qr').src = r.qr;
  $('authenticator-secret').textContent = r.secret;
  $('authenticator-password').hidden = true;
  $('authenticator-code').hidden = false;
  $('authenticator-code').elements.code.focus();
}

// endAuthenticator forgets the password and the key, and goes on.
function endAuthenticator(view) {
  setup = null;
  $('authenticator-password').reset();
  $('authenticator-code').reset();
  $('authenticator-qr').removeAttribute('src');
  $('authenticator-secret').textContent = '';
  show(running ? 'talk' : view);
}

onSubmit($('authenticator-password'), async (v) => {
  setup.password = v.password;
  await showSecret();
});
onSubmit($('authenticator-code'), async (v) => {
  await api('POST', '/api/authenticator', { name: setup.name, password: setup.password, code: v.code });
  endAuthenticator('start');
  say(T('Your authenticator app is ready. You need a new code from it the next time you sign in.'));
});
$('authenticator-later').addEventListener('click', () => {
  say('');
  later = true;
  endAuthenticator('login');
  $('recommend').hidden = true;
  if (!running) say(T('Your password is saved. Sign in with your email or cluster handle.'));
});
$('recommend-later').addEventListener('click', () => { later = true; $('recommend').hidden = true; });
$('recommend-setup').addEventListener('click', () => {
  release();
  say('');
  showAuthenticator({ name: state.handle, password: '', must: false });
});

const inviteToken = location.hash.startsWith('#invite=') ? location.hash.slice(8) : '';
onSubmit($('invite'), async (v, form) => {
  if (v.password !== v.again) throw new Error(T('The passwords are not the same.'));
  const r = await api('POST', '/api/invite', { token: inviteToken, password: v.password });
  form.reset();
  history.replaceState(null, '', '/');
  await showAuthenticator({ name: r.handle, password: v.password, must: r.mustUseAuthenticator });
});

$('place').value = localStorage.getItem('place') ?? '';
$('place').addEventListener('change', () => {
  localStorage.setItem('place', $('place').value);
  sendPlace();
});
$('place').addEventListener('keydown', (ev) => ev.key === 'Enter' && ev.target.blur());
$('start-button').addEventListener('click', start);
$('to-admin').addEventListener('click', () => { release(); show('admin'); showAdmin(); });
for (const id of ['reload', 'reload-added']) $(id).addEventListener('click', () => location.reload());
$('passkey').hidden = !canPasskey();
$('passkey').addEventListener('click', async () => {
  say('');
  try {
    await passkeyLogin();
    later = false;
    show('start');
  } catch (e) { say(e.message); }
});
// Chrome and Edge report when the page can be installed. Other browsers have
// their own menu for it, if any.
let installer = null;
addEventListener('beforeinstallprompt', (ev) => {
  ev.preventDefault();
  installer = ev;
  $('install').hidden = false;
});
$('install').addEventListener('click', () => {
  $('install').hidden = true; // the browser allows one question for each event
  installer?.prompt();
  installer = null;
});
addEventListener('appinstalled', () => { $('install').hidden = true; });
$('to-talk').addEventListener('click', () => { say(''); show('talk'); render(); });
$('logout').addEventListener('click', async () => {
  const away = nodes.away();
  if (away) send({ signOut: true }); // the page's own control node does not answer
  stop();
  show('login');
  if (away) return;
  try { await api('POST', '/api/logout', {}); } catch (e) { say(e.message); }
});

onLanguage(() => {
  $('link').textContent = linkText();
  sendLanguage();
  if (setup) showWhy();
  if (state) showToken(state.downloadToken);
  render();
  if (!$('admin').hidden) showAdmin();
});

if (inviteToken) {
  show('invite');
} else {
  try {
    show((await api('GET', '/api/session')).signedIn ? 'start' : 'login');
  } catch (e) {
    show('login');
    say(e.message);
    await nodes.recall();
    nodes.showLost(true);
  }
}
