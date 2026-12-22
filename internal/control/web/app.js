import { $, el, api, say, onSubmit } from './lib.js';
import { showAdmin } from './admin.js';

const views = ['login', 'invite', 'start', 'talk', 'admin'];
function show(view) {
  for (const v of views) $(v).hidden = v !== view;
  $('to-admin').hidden = !(view === 'talk' && state?.manager);
  $('to-talk').hidden = view !== 'admin';
  $('logout').hidden = view === 'login' || view === 'invite';
}

let state = null; // the newest state from the control node
let ws = null;
let pc = null;
let mic = null; // the microphone's audio track
let audio = null; // plays the talk tones
let running = false;
let lastTick = 0;
let tickAt = 0;
let selected = localStorage.getItem('selected');
const tiles = new Map();

// ---- Connection ----

async function start() {
  say('');
  audio = new AudioContext();
  try {
    const stream = await navigator.mediaDevices.getUserMedia({
      audio: { echoCancellation: true, noiseSuppression: true, autoGainControl: true, channelCount: 1 },
    });
    mic = stream.getAudioTracks()[0];
    mic.enabled = false;
  } catch {
    say('The microphone is not available, so you can listen but not talk. Allow it in your browser and reload the page to talk.');
  }
  running = true;
  show('talk');
  connect();
}

function connect() {
  setLink('Connecting…');
  const socket = new WebSocket(`wss://${location.host}/ws`);
  ws = socket;
  socket.onmessage = (ev) => {
    if (ws === socket) receive(JSON.parse(ev.data));
  };
  socket.onclose = async () => {
    if (ws !== socket) return;
    dropped();
    if (!running) return;
    await new Promise((r) => setTimeout(r, 1000 + Math.random() * 1000));
    if (!running || ws !== socket) return;
    try {
      if (!(await api('GET', '/api/session')).signedIn) {
        stop();
        show('login');
        say('You have been signed out.');
        return;
      }
    } catch { /* still offline, so try again */ }
    connect();
  };
}

function dropped() {
  release();
  pc?.close();
  pc = null;
  tickAt = 0;
  if (state) for (const tg of state.talkgroups) { tg.talker = ''; tg.mine = false; }
  setLink(running ? 'Offline, reconnecting…' : '');
  render();
}

function stop() {
  running = false;
  release();
  ws?.close();
  ws = null;
  pc?.close();
  pc = null;
  mic?.stop();
  mic = null;
  state = null;
  for (const t of tiles.values()) t.root.remove();
  tiles.clear();
  setLink('');
  $('me').textContent = '';
}

const send = (m) => { if (ws?.readyState === WebSocket.OPEN) ws.send(JSON.stringify(m)); };

async function receive(m) {
  if (m.tick) {
    lastTick = m.tick;
    if (!tickAt) setLink('Connected');
    tickAt = performance.now();
    send({ beat: m.tick });
  } else if (m.state) {
    const before = new Map((state?.talkgroups || []).map((t) => [t.id, t]));
    state = m.state;
    for (const tg of state.talkgroups) {
      if (tg.mine && !before.get(tg.id)?.mine) tone('permit');
      if (!tg.mine && before.get(tg.id)?.mine && pressed === tg.id) {
        // Cut off: a time limit, or someone with priority.
        endPress();
        tone('denied');
        say('Your transmission was cut off. Release the button and press again to talk.');
      }
    }
    render();
  } else if (m.offer) {
    sendPlace(); // the control node forgets it when the connection ends
    await answer(m.offer);
  } else if (m.denied) {
    if (m.denied.talkgroup) { endPress(); tone('denied'); }
    say(`Not possible: ${m.denied.reason}.`);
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
    t.audio.play().catch(() => say('The browser blocked the sound. Click anywhere on the page.'));
  };
  await conn.setRemoteDescription({ type: 'offer', sdp });
  const talkBack = conn.getTransceivers()[0];
  talkBack.direction = mic ? 'sendonly' : 'inactive';
  if (mic) await talkBack.sender.replaceTrack(mic);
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
    if (pc === conn && conn.connectionState === 'failed') ws?.close();
  };
}

function sendPlace() { send({ place: $('place').value }); }

function setLink(text) { $('link').textContent = text; }

setInterval(() => {
  if (tickAt && performance.now() - tickAt > 1500) {
    // The control node has stopped answering. Do not pretend to transmit.
    release();
    setLink('Connection problem…');
    tickAt = 0;
  }
}, 250);

// ---- Talking ----

let pressed = null; // the talkgroup whose talk button is held
let releasing = null;

function press(id) {
  const tg = state?.talkgroups.find((t) => t.id === id);
  if (pressed || !tg?.canTalk || !mic || !tickAt) return;
  finishRelease();
  say('');
  select(id);
  pressed = id;
  mic.enabled = true;
  send({ ptt: { talkgroup: id, on: true, tick: lastTick } });
  render();
}

function release() {
  if (!pressed) return;
  const id = pressed;
  pressed = null;
  // Keep going for a moment, so that the last syllable is not cut.
  releasing = { id, timer: setTimeout(finishRelease, 120) };
  render();
}

function finishRelease() {
  if (!releasing) return;
  clearTimeout(releasing.timer);
  send({ ptt: { talkgroup: releasing.id, on: false, tick: 0 } });
  releasing = null;
  if (mic && !pressed) mic.enabled = false;
}

function endPress() {
  pressed = null;
  if (mic) mic.enabled = false;
}

function select(id) {
  selected = id;
  localStorage.setItem('selected', id);
  render();
}

const typing = (e) => e.closest?.('input, select, textarea');
addEventListener('keydown', (ev) => {
  if (ev.code !== 'Space' || $('talk').hidden || typing(ev.target)) return;
  ev.preventDefault();
  if (!ev.repeat && selected) press(selected);
});
addEventListener('keyup', (ev) => {
  if (ev.code !== 'Space' || $('talk').hidden || typing(ev.target)) return;
  ev.preventDefault();
  release();
});
// A key or button release is not reported to a page in the background.
addEventListener('blur', release);
document.addEventListener('visibilitychange', () => document.hidden && release());
addEventListener('pagehide', () => { release(); finishRelease(); });

function tone(kind) {
  if (!audio) return;
  const notes = kind === 'permit' ? [[880, 0, 0.08]] : [[330, 0, 0.12], [330, 0.18, 0.12]];
  for (const [freq, at, length] of notes) {
    const osc = audio.createOscillator();
    const gain = audio.createGain();
    osc.frequency.value = freq;
    gain.gain.value = 0.12;
    osc.connect(gain).connect(audio.destination);
    osc.start(audio.currentTime + at);
    osc.stop(audio.currentTime + at + length);
  }
}

// ---- Talkgroup panels ----

function makeTile(tg) {
  const t = { radios: new Map() };
  const saved = Number(localStorage.getItem(`volume.${tg.id}`) ?? 1);
  t.audio = el('audio', { autoplay: true, volume: saved });
  t.name = el('h2', { id: `tg-${tg.id}` });
  t.network = el('span', { className: 'dim' });
  t.status = el('div', { className: 'status', role: 'status' });
  t.ptt = el('button', { className: 'ptt', type: 'button' });
  t.ptt.addEventListener('pointerdown', (ev) => {
    if (ev.button !== 0) return;
    t.ptt.setPointerCapture(ev.pointerId);
    press(tg.id);
  });
  for (const e of ['pointerup', 'pointercancel', 'lostpointercapture']) t.ptt.addEventListener(e, release);
  t.ptt.addEventListener('contextmenu', (ev) => ev.preventDefault());
  const volume = el('input', { type: 'range', min: 0, max: 1, step: 0.05, value: saved });
  volume.addEventListener('input', () => {
    t.audio.volume = Number(volume.value);
    localStorage.setItem(`volume.${tg.id}`, volume.value);
  });
  t.list = el('ul');
  t.noRadios = el('p', { className: 'dim' }, 'No radios');
  t.people = el('ul');
  t.root = el('article', { className: 'tile' },
    el('div', { className: 'top' }, t.name, t.network),
    t.status, t.ptt,
    el('label', { className: 'volume' }, 'Volume ', volume),
    el('h3', {}, 'Radios'), t.noRadios, t.list,
    el('h3', {}, 'Dispatcher terminals'), t.people, t.audio);
  t.root.setAttribute('aria-labelledby', t.name.id);
  t.root.addEventListener('click', () => select(tg.id));
  return t;
}

function makeRadio(r) {
  const x = { text: el('span'), channel: el('select', { ariaLabel: `Channel of ${r.name}` }), channels: 0 };
  x.channel.addEventListener('change', () => {
    say('');
    send({ channel: { radio: r.id, channel: Number(x.channel.value) } });
    render(); // shows the old channel until the radio confirms the new one
  });
  x.root = el('li', {}, x.text, x.channel);
  return x;
}

function radioText(r) {
  if (!r.online) return 'offline';
  if (!r.deviceOk) return 'radio interface missing';
  if (r.transmitting) return 'transmitting';
  if (r.receiving) return 'receiving';
  return 'ready';
}

function talkerPlace(tg) {
  const place = tg.terminals.find((x) => x.talking)?.place;
  return place ? `, ${place}` : '';
}

function terminalRow(x) {
  const notes = [x.self && 'this terminal', x.talking ? 'talking' : !x.canTalk && 'listens only'].filter(Boolean);
  return el('li', { className: x.talking ? 'talking' : '' },
    el('span', {}, el('strong', {}, x.name), x.place ? ` ${x.place}` : ''),
    el('span', { className: 'dim' }, notes.join(', ')));
}

function render() {
  if (!state) return;
  $('cluster').textContent = state.cluster;
  $('me').textContent = state.handle;
  $('to-admin').hidden = $('talk').hidden || !state.manager;
  $('empty').hidden = state.talkgroups.length > 0;
  $('hint').hidden = !state.talkgroups.some((t) => t.canTalk);
  const ids = new Set(state.talkgroups.map((t) => t.id));
  for (const [id, t] of tiles) if (!ids.has(id)) { t.root.remove(); tiles.delete(id); }
  if (!ids.has(selected)) selected = state.talkgroups[0]?.id ?? null;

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
    let text = 'Idle';
    if (!tickAt && !lastTick) text = 'Connecting…';
    else if (ws?.readyState !== WebSocket.OPEN) text = 'Offline';
    else if (tg.mine) { kind = 'transmitting'; text = 'You are talking'; }
    else if (tg.talker && pressed === tg.id) { kind = 'busy'; text = `Busy: ${tg.talker}${talkerPlace(tg)}`; }
    else if (tg.talker) { kind = 'receiving'; text = `Receiving: ${tg.talker}${talkerPlace(tg)}`; }
    t.root.className = `tile ${kind}${tg.id === selected ? ' selected' : ''}`;
    t.status.textContent = text;
    t.ptt.hidden = !tg.canTalk;
    t.ptt.disabled = !mic;
    t.ptt.textContent = tg.mine ? 'Release to listen' : 'Hold to talk';

    const seen = new Set();
    for (const r of tg.radios) {
      seen.add(r.id);
      let x = t.radios.get(r.id);
      if (!x) {
        x = makeRadio(r);
        t.radios.set(r.id, x);
        t.list.append(x.root);
      }
      x.text.textContent = `${r.name}: ${radioText(r)}` + (r.online && !r.canChannel ? `, channel ${r.channel}` : '');
      if (x.channels !== r.channels) {
        x.channels = r.channels;
        x.channel.replaceChildren(...Array.from({ length: r.channels }, (_, i) => new Option(`Channel ${i + 1}`, i + 1)));
      }
      x.channel.hidden = !r.online || !r.canChannel || !r.channels;
      x.channel.disabled = r.transmitting;
      x.channel.value = r.channel;
    }
    for (const [id, x] of t.radios) if (!seen.has(id)) { x.root.remove(); t.radios.delete(id); }
    t.noRadios.hidden = tg.radios.length > 0;
    t.people.replaceChildren(...tg.terminals.map(terminalRow));
  }
}

// ---- Signing in ----

onSubmit($('login'), async (v, form) => {
  await api('POST', '/api/login', v);
  form.reset();
  show('start');
});

const inviteToken = location.hash.startsWith('#invite=') ? location.hash.slice(8) : '';
onSubmit($('invite'), async (v, form) => {
  if (v.password !== v.again) throw new Error('The passwords are not the same.');
  await api('POST', '/api/invite', { token: inviteToken, password: v.password });
  form.reset();
  history.replaceState(null, '', '/');
  show('login');
  say('Your password is saved. Sign in with your email or cluster handle.');
});

$('place').value = localStorage.getItem('place') ?? '';
$('place').addEventListener('change', () => {
  localStorage.setItem('place', $('place').value);
  sendPlace();
});
$('place').addEventListener('keydown', (ev) => ev.key === 'Enter' && ev.target.blur());
$('start-button').addEventListener('click', start);
$('to-admin').addEventListener('click', () => { release(); show('admin'); showAdmin(); });
$('to-talk').addEventListener('click', () => { say(''); show('talk'); render(); });
$('logout').addEventListener('click', async () => {
  stop();
  show('login');
  try { await api('POST', '/api/logout', {}); } catch (e) { say(e.message); }
});

if (inviteToken) {
  show('invite');
} else {
  try {
    show((await api('GET', '/api/session')).signedIn ? 'start' : 'login');
  } catch (e) {
    show('login');
    say(e.message);
  }
}
