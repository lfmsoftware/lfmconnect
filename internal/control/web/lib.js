// SPDX-FileCopyrightText: © 2026 Kauto Huopio OH2LFM
// SPDX-License-Identifier: GPL-2.0-or-later

// Small helpers shared by the pages.
import { decimal, language, T } from './lang.js';

export const $ = (id) => document.getElementById(id);

// el makes an element. Text is always set as text, never as HTML.
export function el(tag, props = {}, ...children) {
  const e = document.createElement(tag);
  for (const [k, v] of Object.entries(props)) {
    if (k in e) e[k] = v; else e.setAttribute(k, v);
  }
  e.append(...children.filter((c) => c !== null && c !== undefined));
  return e;
}

export async function api(method, path, body, headers = {}, patience = 60000) {
  let res;
  try {
    res = await fetch(path, {
      method,
      // The control node writes its messages in this language.
      headers: { 'Accept-Language': language, ...(body ? { 'Content-Type': 'application/json' } : {}), ...headers },
      body: body ? JSON.stringify(body) : undefined,
      signal: AbortSignal.timeout(patience),
    });
  } catch {
    throw new Error(T('The control node cannot be reached. Check your connection.'));
  }
  const data = await res.json().catch(() => ({}));
  if (!res.ok) throw Object.assign(new Error(data.error || T('Something went wrong. Try again.')), { data });
  return data;
}

// mhz writes a frequency in hertz as MHz, with 3 to 6 decimals.
export const mhz = (hz) => decimal((hz / 1e6).toFixed(6).replace(/0{1,3}$/, ''));

// channelName puts the tactical name of a channel first, if it has one, and
// always tells the official name.
export const channelName = (c) => (c.tacticalName ? `${c.tacticalName} (${c.name})` : c.name);

export function say(text) {
  $('message').textContent = text || '';
  $('message').hidden = !text;
}

// onSubmit runs f with the form's values and shows any error.
export function onSubmit(form, f) {
  form.addEventListener('submit', async (ev) => {
    ev.preventDefault();
    const button = form.querySelector('button:not([type=button])');
    button.disabled = true;
    say('');
    try {
      await f(Object.fromEntries(new FormData(form)), form);
    } catch (e) {
      say(e.message);
    } finally {
      button.disabled = false;
    }
  });
}
