// SPDX-FileCopyrightText: © 2026 Kauto Huopio OH2LFM
// SPDX-License-Identifier: GPL-2.0-or-later

// Which control node the page uses. The control nodes send the list of all of
// them. When the one in use is gone, the page goes on to the next one, and comes
// back to the first one when the others fail too.
import { $, el } from './lib.js';
import { T } from './lang.js';

const own = location.origin;
const triesBeforeMoving = 2;

let list = []; // {name, web, main, online}
let at = own;
let pass = ''; // continues the sign-in on another control node
let failures = 0;
let refused = 0; // how many in a row did not accept the pass

export const away = () => at !== own;
export const several = () => list.length > 1;
const nameOf = (web) => list.find((n) => n.web === web)?.name ?? new URL(web).host;
export const here = () => nameOf(at);

// setNodes takes a new list into use. The service worker reads the saved copy
// for its page for when this control node does not answer.
let saved = '';
export function setNodes(nodes = []) {
  list = nodes;
  const text = JSON.stringify(nodes.map(({ name, web }) => ({ name, web })));
  if (text === saved) return;
  saved = text;
  globalThis.caches?.open('nodes').then((c) => c.put('/control-nodes.json', new Response(text))).catch(() => {});
}
export function setPass(p) { pass = p; }
export function forget() { pass = ''; at = own; failures = 0; refused = 0; }

// blocked lists the control nodes that the browser does not let this page use,
// because they were added after the page was opened.
let known = null;
export function added() {
  known ??= new Set(list.map((n) => n.web));
  return list.some((n) => n.web !== own && !known.has(n.web));
}

// address returns where to connect now. It fails with signedOut set when the
// sign-in is over everywhere.
export async function address() {
  if (!away()) return `wss://${location.host}/ws`;
  let res;
  try {
    res = await fetch(`${at}/api/pass`, {
      method: 'POST', headers: { 'Content-Type': 'application/json' }, body: JSON.stringify({ pass }), signal: AbortSignal.timeout(6000),
    });
  } catch (e) {
    refused = 0;
    throw e;
  }
  if (res.status === 401 && ++refused >= list.length - 1) throw Object.assign(new Error(), { signedOut: true });
  if (!res.ok) throw new Error(String(res.status));
  const { ticket } = await res.json();
  return `${at.replace(/^https/, 'wss')}/ws?ticket=${ticket}`;
}

export function reached() {
  failures = 0;
  refused = 0;
  showLost(false);
}

// notReached notes a failure, and goes on to the next control node after two.
export function notReached() {
  failures += 1;
  showLost(true);
  if (failures < triesBeforeMoving || !pass || !several()) return;
  failures = 0;
  const webs = list.map((n) => n.web);
  at = webs[(webs.indexOf(at) + 1) % webs.length];
}

// showLost offers the other control nodes as links.
export function showLost(lost) {
  const others = list.filter((n) => n.web !== own);
  $('lost').hidden = !lost || !others.length;
  $('lost-nodes').replaceChildren(...others.map((n) => el('li', {}, el('a', { href: `${n.web}/` }, n.name), ` ${new URL(n.web).host}`)));
}

// recall gets the list that the page saved last time.
export async function recall() {
  try {
    list = await (await caches.match('/control-nodes.json')).json();
  } catch { /* there is none */ }
}

navigator.serviceWorker?.register('sw.js').catch(() => {});

export const lostText = () => (several() ? T`Trying ${here()}…` : T('Offline, reconnecting…'));
