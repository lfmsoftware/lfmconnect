// SPDX-FileCopyrightText: © 2026 Kauto Huopio OH2LFM
// SPDX-License-Identifier: GPL-2.0-or-later

// The page that sw.js shows when the control node does not answer.
import './lang.js';

document.getElementById('again').addEventListener('click', () => location.reload());
const saved = await caches.match('/control-nodes.json');
const others = (saved ? await saved.json() : []).filter((n) => n.web !== location.origin);
document.getElementById('others').hidden = !others.length;
document.getElementById('nodes').replaceChildren(...others.map((n) => {
  const link = document.createElement('a');
  link.href = `${n.web}/`;
  link.textContent = n.name;
  const item = document.createElement('li');
  item.append(link, ` ${new URL(n.web).host}`);
  return item;
}));
