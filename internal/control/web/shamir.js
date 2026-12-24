// SPDX-FileCopyrightText: © 2026 Kauto Huopio OH2LFM
// SPDX-License-Identifier: GPL-2.0-or-later

// Shamir's secret sharing over GF(256): any two of three parts give back the
// key, and one part alone reveals nothing about it.

import { T } from './lang.js';

function mul(a, b) {
  let r = 0;
  for (; b; b >>= 1) {
    if (b & 1) r ^= a;
    a = (a << 1) ^ (a & 0x80 ? 0x11b : 0);
  }
  return r;
}

function inverse(a) {
  let r = a; // a^254 is the inverse of a
  for (let i = 0; i < 6; i++) r = mul(mul(r, r), a);
  return mul(r, r);
}

// split returns parts 1, 2 and 3 of a secret.
export function split(secret) {
  const slope = crypto.getRandomValues(new Uint8Array(secret.length));
  return [1, 2, 3].map((x) => secret.map((s, i) => s ^ mul(slope[i], x)));
}

// combine gives back the secret from parts number x1 and x2.
export function combine(x1, p1, x2, p2) {
  const d = inverse(x1 ^ x2);
  return p1.map((a, i) => mul(mul(a, x2) ^ mul(p2[i], x1), d));
}

const alphabet = 'ABCDEFGHIJKLMNOPQRSTUVWXYZ234567';

async function checksum(bytes) {
  return new Uint8Array(await crypto.subtle.digest('SHA-256', bytes)).slice(0, 2);
}

// toText writes a part so that it can be copied by hand: the part's number,
// the data and a checksum, in groups of four characters.
export async function toText(number, part) {
  const body = Uint8Array.of(number, ...part);
  const all = Uint8Array.of(...body, ...(await checksum(body)));
  let bits = 0, n = 0, out = '';
  for (const b of all) {
    bits = (bits << 8) | b;
    for (n += 8; n >= 5; n -= 5) out += alphabet[(bits >> (n - 5)) & 31];
    bits &= 0xff;
  }
  if (n) out += alphabet[(bits << (5 - n)) & 31];
  return out.match(/.{1,4}/g).join(' ');
}

export async function fromText(text) {
  const clean = text.toUpperCase().replace(/0/g, 'O').replace(/1/g, 'I').replace(/8/g, 'B').replace(/[^A-Z2-7]/g, '');
  const bytes = [];
  let bits = 0, n = 0;
  for (const c of clean) {
    bits = ((bits << 5) | alphabet.indexOf(c)) & 0xfff;
    n += 5;
    if (n >= 8) { bytes.push((bits >> (n - 8)) & 0xff); n -= 8; }
  }
  const all = Uint8Array.from(bytes);
  const body = all.slice(0, -2);
  const sum = await checksum(body);
  if (all.length !== 35 || sum[0] !== all[33] || sum[1] !== all[34] || body[0] < 1 || body[0] > 3) {
    throw new Error(T('A part of the recovery key has a typing mistake. Check it against the paper.'));
  }
  return { number: body[0], part: body.slice(1) };
}
