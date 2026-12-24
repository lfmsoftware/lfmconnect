// SPDX-FileCopyrightText: © 2026 Kauto Huopio OH2LFM
// SPDX-License-Identifier: GPL-2.0-or-later

// The language of the page. The texts in the pages and programs are English,
// and are also the keys of the other languages' lists, such as fi.js. A text
// that is missing from a list is shown in English.
import { fi } from './fi.js';

const lists = { en: {}, fi };
const names = { en: 'English', fi: 'Suomi' };

const supported = (tag) => tag.toLowerCase().split('-')[0] in lists;
const chosen = localStorage.getItem('language');

// language follows the browser until the user has chosen one.
export let language = chosen in lists ? chosen
  : (navigator.languages.find(supported) ?? 'en').toLowerCase().split('-')[0];

const lookUp = (text) => lists[language][text] ?? text;

// T translates a text. As T`Access of ${name}` it looks for "Access of {1}" and
// then fills in the values, which may be in another order in the translation.
export function T(text, ...values) {
  if (typeof text === 'string') return lookUp(text);
  const key = text.reduce((all, part, i) => `${all}{${i}}${part}`);
  return lookUp(key).replace(/\{(\d+)\}/g, (_, n) => values[n - 1]);
}

// locale is for dates. For English, it keeps the user's own kind if they have one.
export const locale = () => (language === 'fi' ? 'fi-FI'
  : navigator.languages.find((l) => /^en\b/i.test(l)) ?? 'en-GB');

export const dateTime = (when, options) => new Date(when).toLocaleString(locale(), options);

// decimal writes a number that has a decimal point in the way of the language.
export const decimal = (text) => (language === 'fi' ? text.replace('.', ',') : text);

// ---- Fixed texts ----

let fixed = []; // functions that write a fixed text again, or return false when it is gone

// translate finds the English texts in part of the page, translates them, and
// keeps them up to date when the language changes. It must only get fixed
// texts, never something that a user has typed. It leaves parts with a lang
// attribute alone.
export function translate(root) {
  const add = (node, english, write) => {
    const [, before, text, after] = /^(\s*)([^]*?)(\s*)$/.exec(english);
    if (!text) return;
    const key = text.replace(/\s+/g, ' ');
    const show = () => node.isConnected && (write(before + lookUp(key) + after), true);
    write(before + lookUp(key) + after);
    fixed.push(show);
  };
  const walk = (node) => {
    if (node.nodeType === Node.TEXT_NODE) add(node, node.data, (s) => { node.data = s; });
    if (node.nodeType !== Node.ELEMENT_NODE || (node !== document.body && node.lang)) return;
    for (const name of ['title', 'placeholder', 'alt', 'aria-label']) {
      if (node.hasAttribute(name)) add(node, node.getAttribute(name), (s) => node.setAttribute(name, s));
    }
    node.childNodes.forEach(walk);
  };
  walk(root);
}

// ---- Changing the language ----

const listeners = [];

// onLanguage calls f after the user has changed the language.
export function onLanguage(f) { listeners.push(f); }

const button = document.getElementById('language');
function showChoice() {
  document.documentElement.lang = language;
  const other = language === 'fi' ? 'en' : 'fi';
  button.textContent = names[other];
  button.lang = other;
}
button.addEventListener('click', () => {
  language = button.lang;
  localStorage.setItem('language', language);
  showChoice();
  fixed = fixed.filter((show) => show());
  for (const f of listeners) f();
});
showChoice();
translate(document.body);
