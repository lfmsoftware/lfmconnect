// SPDX-FileCopyrightText: © 2026 Kauto Huopio OH2LFM
// SPDX-License-Identifier: GPL-2.0-or-later

// The service worker does one thing: when the page is opened and its control
// node does not answer, it shows offline.html, which lists the other control
// nodes. Everything else always comes from the control node, so that the page
// never gets older than the software that it talks to.
const files = ['/offline.html', '/offline.js', '/style.css', '/lang.js', '/fi.js', '/logo.svg', '/icon.png'];
const cacheName = 'offline-1';

addEventListener('install', (ev) => {
  ev.waitUntil((async () => {
    const cache = await caches.open(cacheName);
    await cache.addAll(files.map((f) => new Request(f, { cache: 'reload' })));
    await skipWaiting();
  })());
});
addEventListener('activate', (ev) => { ev.waitUntil(clients.claim()); });

// How long the control node may take before the list is shown.
const patience = 8000;

addEventListener('fetch', (ev) => {
  const url = new URL(ev.request.url);
  if (ev.request.method !== 'GET' || url.origin !== location.origin) return;
  if (ev.request.mode === 'navigate') {
    ev.respondWith((async () => {
      try {
        return await fetch(ev.request, { signal: AbortSignal.timeout(patience) });
      } catch {
        return (await caches.match('/offline.html', { cacheName })) ?? Response.error();
      }
    })());
  } else if (files.includes(url.pathname)) {
    ev.respondWith(fetch(ev.request).then(async (res) => {
      // Keep the copies as new as the control node.
      if (res.ok) await (await caches.open(cacheName)).put(url.pathname, res.clone());
      return res;
    }).catch(async () => (await caches.match(url.pathname, { cacheName })) ?? Response.error()));
  }
});
