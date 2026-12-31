// SPDX-FileCopyrightText: © 2026 Kauto Huopio OH2LFM
// SPDX-License-Identifier: GPL-2.0-or-later

// The microphone, the speaker and the volume levels of this computer.
//
// The microphone goes through a level control into one track that lasts as long
// as the user listens. Another microphone can therefore be chosen, or plugged
// in, without a new connection to the control node.
import { $, el, say } from './lib.js';
import { onLanguage, T } from './lang.js';

const load = (key, fallback) => localStorage.getItem(key) ?? fallback;
const canChooseSpeaker = 'setSinkId' in HTMLMediaElement.prototype;
const players = new Map(); // talkgroup ID to { audio, volume, muted }

let ctx = null;
let level = null; // the microphone level control
let toNetwork = null;
let raw = null; // the microphone's own track
let notices = null; // plays the talk tones and the microphone test
let noticePlayer = null;
let lost = () => {};
let opening = 0;
let speaker = ''; // the speaker in use; empty means the computer's default
let testing = false;
let quiet = false;

export const micReady = () => raw !== null;
export const micTrack = () => toNetwork?.stream.getAudioTracks()[0] ?? null;

// setTalking is the only thing that lets the microphone out of the browser.
export function setTalking(on) {
  const t = micTrack();
  if (t) t.enabled = on;
}

// setQuiet silences every talkgroup while the user talks to several of them.
// Otherwise the microphone could pick up one talkgroup from the speaker and
// carry it into another one, even of another network type.
export function setQuiet(on) {
  if (quiet === on) return;
  quiet = on;
  applyVolumes();
}

// startSound must be called from a click. onLost is called when the microphone
// in use disappears or is about to be changed.
export async function startSound(onLost) {
  lost = onLost;
  ctx = new AudioContext();
  ctx.addEventListener('statechange', (ev) => {
    if (ev.target === ctx && ctx.state !== 'running') ctx.resume().catch(() => {});
  });
  level = new GainNode(ctx, { gain: Number($('mic-level').value) });
  toNetwork = new MediaStreamAudioDestinationNode(ctx, { channelCount: 1 });
  level.connect(toNetwork);
  setTalking(false);
  const out = new MediaStreamAudioDestinationNode(ctx);
  notices = out;
  noticePlayer = el('audio', { autoplay: true, srcObject: out.stream });
  applyVolumes();
  await openMic();
  await useSpeaker();
}

export function stopSound() {
  opening++;
  showProblem(null);
  raw?.stop();
  raw = null;
  if (noticePlayer) noticePlayer.srcObject = null;
  noticePlayer = null;
  ctx?.close();
  ctx = level = toNetwork = notices = null;
  players.clear();
  quiet = false;
}

// Why there is no microphone. It stays on the page until there is one, because
// the talk buttons do not work without it.
let problem = null;
function noMicText({ name, message }) {
  if (name === 'NotAllowedError' && /system/i.test(message)) return T('This computer does not let the browser use the microphone. Allow it in the computer’s privacy settings, for desktop apps too.');
  if (name === 'NotAllowedError') return T('Your browser does not let this page use the microphone. Choose the icon beside the web address and allow the microphone.');
  if (name === 'NotFoundError') return T('No microphone was found. Connect one, and check that it is switched on in the computer’s sound settings.');
  if (name === 'NotReadableError' || name === 'AbortError') return T('The microphone does not start. Close other programs that may be using it, connect it again, or choose another one under Sound settings. Also check the computer’s privacy settings.');
  return T('The browser could not open the microphone.');
}
function showProblem(e) {
  problem = e;
  $('no-mic').hidden = !e;
  $('no-mic-text').textContent = e ? noMicText(e) : '';
}
onLanguage(() => showProblem(problem));
$('mic-again').addEventListener('click', () => ctx && openMic());

// The browser tells when the user allows the microphone in its settings.
navigator.permissions?.query({ name: 'microphone' }).then((p) => {
  p.addEventListener('change', () => { if (p.state === 'granted' && ctx && !raw) openMic(); });
}).catch(() => {}); // not every browser can tell

let source = null;
async function openMic() {
  const mine = ++opening;
  raw?.stop();
  raw = null;
  source?.disconnect();
  source = null;
  const wanted = load('mic', '');
  const ask = (deviceId) => navigator.mediaDevices.getUserMedia({
    audio: { deviceId, echoCancellation: true, noiseSuppression: true, autoGainControl: true, channelCount: 1 },
  });
  let stream = null;
  let missing = false;
  let failure = null;
  try {
    stream = await ask(wanted ? { exact: wanted } : undefined);
  } catch (e) {
    if (wanted && e.name !== 'NotAllowedError') { // the default may still work
      missing = true;
      stream = await ask(undefined).catch((e2) => { failure = e2; return null; });
    } else {
      failure = e;
    }
  }
  if (mine !== opening || !ctx) { // another choice was made meanwhile
    stream?.getTracks().forEach((t) => t.stop());
    return;
  }
  showProblem(failure);
  if (stream) {
    raw = stream.getAudioTracks()[0];
    const track = raw;
    track.addEventListener('ended', () => {
      if (raw !== track) return;
      lost();
      openMic(); // falls back to the computer's default
    });
    source = ctx.createMediaStreamSource(stream);
    source.connect(level);
    if (missing) say(T`The microphone you chose is not available. Now using: ${raw.label}.`);
  }
  lost(); // shows whether talking is possible now
  await listDevices();
}

async function useSpeaker() {
  if (!canChooseSpeaker || !ctx) return;
  const wanted = load('speaker', '');
  const found = (await devices('audiooutput')).some((d) => d.deviceId === wanted);
  const next = found ? wanted : '';
  try {
    await Promise.all(outputs().map((a) => a.setSinkId(next)));
    if (wanted && !found && speaker) say(T('The speaker you chose is not available. Now using the default speaker.'));
    speaker = next;
  } catch {
    speaker = '';
    await Promise.all(outputs().map((a) => a.setSinkId('').catch(() => {})));
    say(T('The speaker you chose cannot be used. Now using the default speaker.'));
  }
}

const outputs = () => [noticePlayer, ...[...players.values()].map((p) => p.audio)].filter(Boolean);

async function devices(kind) {
  const all = await navigator.mediaDevices.enumerateDevices().catch(() => []);
  // Chrome also lists the default device under a second name.
  return all.filter((d) => d.kind === kind && d.deviceId && d.deviceId !== 'default' && d.deviceId !== 'communications');
}

async function listDevices() {
  const fill = (select, list, wanted, usual, name) => {
    const options = [new Option(usual, ''), ...list.map((d, i) => new Option(d.label || name(i + 1), d.deviceId))];
    if (wanted && !list.some((d) => d.deviceId === wanted)) options.push(new Option(T('Your choice (not connected)'), wanted));
    select.replaceChildren(...options);
    select.value = wanted;
  };
  const [mics, speakers] = await Promise.all([devices('audioinput'), devices('audiooutput')]);
  fill($('mic'), mics, load('mic', ''), T('Default microphone'), (n) => T`Microphone ${n}`);
  fill($('speaker'), speakers, load('speaker', ''), T('Default speaker'), (n) => T`Speaker ${n}`);
}
onLanguage(() => ctx && listDevices());

navigator.mediaDevices?.addEventListener('devicechange', async () => {
  if (!ctx) return;
  const wanted = load('mic', '');
  const back = wanted && raw?.getSettings().deviceId !== wanted && (await devices('audioinput')).some((d) => d.deviceId === wanted);
  if (!raw || back) await openMic();
  await useSpeaker();
  await listDevices();
});

// ---- Volume ----

// addPlayer sets up the sound of one talkgroup.
export function addPlayer(id, audio) {
  const p = { audio, volume: Number(load(`volume.${id}`, 1)), muted: load(`muted.${id}`, '') === 'yes' };
  players.set(id, p);
  applyVolumes();
  if (canChooseSpeaker && speaker) audio.setSinkId(speaker).catch(() => {});
  return p;
}

export function removePlayer(id) { players.delete(id); }

export function setVolume(id, volume, muted) {
  const p = players.get(id);
  Object.assign(p, { volume, muted });
  localStorage.setItem(`volume.${id}`, volume);
  localStorage.setItem(`muted.${id}`, muted ? 'yes' : '');
  applyVolumes();
}

function applyVolumes() {
  const all = Number($('volume').value);
  for (const p of players.values()) {
    p.audio.volume = all * p.volume;
    p.audio.muted = p.muted || quiet;
  }
  if (noticePlayer) noticePlayer.volume = all;
}

export function tone(kind) {
  if (!ctx) return;
  const notes = { permit: [[880, 0, 0.08]], warning: [[660, 0, 0.08], [660, 0.16, 0.08]], denied: [[330, 0, 0.12], [330, 0.18, 0.12]] }[kind];
  for (const [frequency, at, length] of notes) {
    const osc = new OscillatorNode(ctx, { frequency });
    osc.connect(new GainNode(ctx, { gain: 0.12 })).connect(notices);
    osc.start(ctx.currentTime + at);
    osc.stop(ctx.currentTime + at + length);
  }
}

// ---- Sound settings ----

$('mic-level').value = load('mic-level', 1);
$('volume').value = load('volume', 1);
$('mic-level').addEventListener('input', (ev) => {
  localStorage.setItem('mic-level', ev.target.value);
  if (level) level.gain.value = Number(ev.target.value);
});
$('volume').addEventListener('input', (ev) => {
  localStorage.setItem('volume', ev.target.value);
  applyVolumes();
});
$('mic').addEventListener('change', (ev) => {
  localStorage.setItem('mic', ev.target.value);
  say('');
  lost();
  openMic();
});
$('speaker').addEventListener('change', async (ev) => {
  localStorage.setItem('speaker', ev.target.value);
  say('');
  await useSpeaker();
  tone('permit');
});

$('speaker').disabled = !canChooseSpeaker;
$('no-speaker').hidden = canChooseSpeaker;
// Firefox lists a speaker only after the user has picked it in its own window.
const pick = navigator.mediaDevices?.selectAudioOutput;
$('more-speakers').hidden = !pick;
$('more-speakers').addEventListener('click', async () => {
  try {
    const d = await navigator.mediaDevices.selectAudioOutput();
    localStorage.setItem('speaker', d.deviceId);
    await useSpeaker();
    await listDevices();
    tone('permit');
  } catch { /* the user closed the window without choosing */ }
});

$('test-speaker').addEventListener('click', () => tone('denied'));

// The microphone test records on this computer only.
$('test-mic').addEventListener('click', async () => {
  if (!ctx || testing) return;
  if (!raw) { // try again; if it fails, the page tells why
    await openMic();
    if (!raw) return;
  }
  testing = true;
  const button = $('test-mic');
  const label = button.firstChild; // the same text node stays, so that lang.js can translate it
  button.disabled = true;
  try {
    const here = new MediaStreamAudioDestinationNode(ctx, { channelCount: 1 });
    level.connect(here);
    const recorder = new MediaRecorder(here.stream);
    const parts = [];
    recorder.ondataavailable = (ev) => parts.push(ev.data);
    const stopped = new Promise((done) => { recorder.onstop = done; });
    recorder.start();
    label.data = T('Speak now…');
    await new Promise((r) => setTimeout(r, 3000));
    recorder.stop();
    await stopped;
    if (!ctx) return;
    level.disconnect(here);
    label.data = T('Playing back…');
    const buffer = await ctx.decodeAudioData(await new Blob(parts).arrayBuffer());
    const playback = new AudioBufferSourceNode(ctx, { buffer });
    playback.connect(notices);
    playback.start();
    await new Promise((r) => setTimeout(r, buffer.duration * 1000));
  } catch {
    say(T('The microphone test did not work in this browser.'));
  } finally {
    testing = false;
    button.disabled = false;
    label.data = T('Test microphone');
  }
});

// The meter runs only while the settings are open.
let meter = null;
$('sound').addEventListener('toggle', () => {
  clearInterval(meter);
  if (!$('sound').open) return;
  let analyser = null;
  let of = null;
  const samples = new Float32Array(2048);
  meter = setInterval(() => {
    if (of !== level) {
      of = level;
      analyser = level ? new AnalyserNode(ctx, { fftSize: 2048 }) : null;
      level?.connect(analyser);
    }
    let peak = 0;
    if (analyser && raw) {
      analyser.getFloatTimeDomainData(samples);
      for (const s of samples) peak = Math.max(peak, Math.abs(s));
    }
    // From -60 dB to full scale.
    $('mic-meter').value = peak ? Math.max(0, 1 + Math.log10(peak) / 3) : 0;
  }, 50);
});
