// SPDX-FileCopyrightText: © 2026 Kauto Huopio OH2LFM
// SPDX-License-Identifier: GPL-2.0-or-later

// Takes the Finnish pictures of the web page from a real control node with
// simulated radios and example names. Nothing in it can reach a radio.
//
//   make build VERSION=v0.14.0
//   NODE_PATH=$(npm root -g) node docs/fi/tools/pictures/screens.js [bin]
//
// It needs Playwright with Chromium, and the ports 8443 to 8445 free.
// The pictures of the Android app are taken by hand; see docs/fi/README.md.

const { chromium } = require('playwright');
const cp = require('child_process');
const crypto = require('crypto');
const fs = require('fs');
const os = require('os');
const path = require('path');
const { setDPI } = require('./png.js');

const root = path.resolve(__dirname, '../../../..');
const bin = path.resolve(process.argv[2] || path.join(root, 'bin'));
const guides = path.join(root, 'docs/fi/guides/images');
const work = fs.mkdtempSync(path.join(os.tmpdir(), 'lfm-pictures-'));
const address = 'https://localhost:8443/';
const password = 'esimerkkisalasana 1';
const programs = [];

const sleep = (ms) => new Promise((done) => { setTimeout(done, ms); });

async function until(what, f) {
  for (let i = 0; i < 100; i++) {
    const v = await f();
    if (v) return v;
    await sleep(200);
  }
  throw new Error(`gave up waiting for ${what}`);
}

function start(program, args) {
  const log = path.join(work, `${programs.length}.log`);
  const out = fs.openSync(log, 'a');
  programs.push(cp.spawn(path.join(bin, program), args, { cwd: work, stdio: ['ignore', out, out] }));
  return log;
}

function oneTimeCode(secret, offset = 0) {
  const letters = 'ABCDEFGHIJKLMNOPQRSTUVWXYZ234567';
  const bits = [...secret.replace(/[\s=]/g, '')].map((c) => letters.indexOf(c).toString(2).padStart(5, '0')).join('');
  const key = Buffer.from(bits.match(/.{8}/g).map((b) => parseInt(b, 2)));
  const time = Buffer.alloc(8);
  time.writeBigUInt64BE(BigInt(Math.floor(Date.now() / 30000) + offset));
  const h = crypto.createHmac('sha1', key).update(time).digest();
  return String((h.readUInt32BE(h[19] & 15) & 0x7fffffff) % 1e6).padStart(6, '0');
}

async function fill(form, values) {
  for (const [name, value] of Object.entries(values)) await form.locator(`[name=${name}]`).fill(value);
}

// save writes a picture with the resolution that gives it the same size in the
// A4 documents as the English one.
function save(name, png, dpi, folder = guides) {
  fs.writeFileSync(path.join(folder, `${name}.png`), dpi ? setDPI(png, dpi) : png);
  console.log(name);
}

async function main() {
  const log = start('lfm-control', ['-name', 'cn1.lfmconnect.example.com', '-data', 'control']);
  const link = await until('the setup link', () => (fs.readFileSync(log, 'utf8').match(/http:\/\/[^\s"]+#[^\s"]+/) || [])[0]);
  const browser = await chromium.launch({
    args: ['--use-fake-ui-for-media-stream', '--use-fake-device-for-media-stream', '--autoplay-policy=no-user-gesture-required'],
  });
  const open = async (width, height, scale = 2) => {
    const context = await browser.newContext({
      ignoreHTTPSErrors: true, locale: 'fi-FI', timezoneId: 'Europe/Helsinki', permissions: ['microphone'],
      viewport: { width, height }, deviceScaleFactor: scale,
    });
    const page = await context.newPage();
    page.setDefaultTimeout(12000);
    page.on('pageerror', (e) => console.error('page:', e.message));
    return page;
  };

  // ---- A new cluster ----

  const maija = await open(1100, 900);
  await maija.goto(link);
  await maija.click('#choose-new');
  const manager = maija.locator('#manager');
  await fill(manager, {
    cluster: 'Esimerkin pelastus', name: 'Maija Esimerkki', email: 'maija@example.com', phone: '+358 40 000 0001',
    handle: 'maija', rha68Handle: 'Alfa 1', password, again: password,
  });
  await manager.locator('[value=TEST]').check();
  await manager.locator('button.primary').click();
  await maija.waitForSelector('#parts .part');
  await maija.setViewportSize({ width: 520, height: 900 });
  save('setup-recovery-key', await maija.locator('#recovery .card, #recovery').last().screenshot(), 240);
  await maija.setViewportSize({ width: 1100, height: 900 });
  const parts = await maija.locator('#parts code').allTextContents();
  const secret = await maija.locator('#secret').textContent();
  await maija.click('#saved');
  await fill(maija.locator('#finish'), { a: parts[0], b: parts[1], code: oneTimeCode(secret, -1) });
  await maija.click('#finish button');
  await maija.waitForSelector('#done:not([hidden])');

  await until('the web address', async () => {
    try { await maija.goto(address); return true; } catch { return false; }
  });
  await fill(maija.locator('#login'), { name: 'maija', password, code: oneTimeCode(secret) });
  await maija.click('#login button.primary');
  await maija.click('#start-button');
  await maija.waitForSelector('#to-admin:not([hidden])');
  const api = (method, url, body) => maija.evaluate(async (a) => (await import('/lib.js')).api(...a), [method, url, body]);

  const talkgroups = {};
  for (const [name, network] of [['Pelastus 1', 'RHA68'], ['Testiverkko', 'TEST']]) {
    talkgroups[name] = (await api('POST', '/api/admin/talkgroups', { name, network })).id;
  }
  await api('POST', '/api/admin/talkgroups/parrot', { talkgroup: talkgroups.Testiverkko, on: true });

  // ---- The management page ----

  const admin = maija.locator('#admin-body');
  const result = maija.locator('#result');
  const refresh = async () => { await admin.getByRole('button', { name: 'Päivitä' }).first().click(); await sleep(500); };
  const table = (heading) => maija.locator('#admin-body h3', { hasText: heading }).locator('xpath=following-sibling::table[1] | following-sibling::*[1]//table').first();
  await maija.click('#to-admin');
  await admin.locator('h3').first().waitFor();

  save('parrot-setting', await table('Puheryhmät').screenshot(), 384);
  const newTalkgroup = maija.locator('form.card', { hasText: 'Lisää puheryhmä' });
  await fill(newTalkgroup, { name: 'Pelastus 1' });
  save('add-talkgroup', await newTalkgroup.screenshot(), 340);

  const newNode = maija.locator('form.card', { hasText: 'Lisää radiosolmu' });
  await fill(newNode, { name: 'Mäki' });
  await newNode.locator('button').click();
  await result.locator('textarea').waitFor();
  await sleep(500);
  save('enrolment-code', await result.screenshot(), 380);
  fs.writeFileSync(path.join(work, 'code1'), await result.locator('textarea').inputValue());
  start('lfm-node', ['-data', 'node1', '-enrol', 'code1', '-sim-parrot']);
  await until('the radio node', async () => (await api('GET', '/api/admin')).nodes.every((n) => n.online && n.cards.length));
  await refresh();

  await maija.getByRole('button', { name: 'Lisää radio', exact: true }).click();
  const form = result.locator('form');
  await fill(form, { name: 'Mäki' });
  await form.locator('[name=talkgroup]').selectOption({ label: 'Pelastus 1 (RHA68)' });
  save('add-radio', await result.screenshot(), 380);
  await form.locator('button.primary').click();
  const radio = await until('the radio', async () => (await api('GET', '/api/admin')).nodes[0].radios.find((r) => r.online));
  await sleep(1500);
  await api('POST', '/api/admin/radios/test', { radio: radio.id });
  await sleep(1500);
  save('radio-setup', await result.screenshot(), 380);
  const channel = (number, name, tacticalName, rx, tx, power) => ({
    number, name, tacticalName, rx, tx, power, modulation: 'fm-25', rxTone: 0, txTone: 0,
  });
  const describe = (channels) => api('POST', '/api/admin/radios/details', {
    radio: radio.id, details: { model: 'Motorola CM360', channelChange: 'lines', channels, current: 0 },
  });
  const changes = (await api('GET', '/api/admin')).choices.channelChanges;
  if (!changes.some((c) => c.id === 'lines')) throw new Error(`channel changes: ${JSON.stringify(changes)}`);
  await describe([channel(1, 'RHA CH12', 'SAR OPS 1', 71625000, 71625000, 10000), channel(3, 'RHA CH18', '', 68375000, 0, 0)]);
  await refresh();
  await maija.locator('.node button', { hasText: /^Tiedot$/ }).click();
  save('radio-details', await result.screenshot(), 400);
  await result.getByRole('button', { name: 'Sulje' }).click();
  save('radio-nodes', await maija.locator('.node').first().screenshot(), 380);

  // ---- Users ----

  const people = {
    liisa: ['Liisa Esimerkki', 'Charlie 3', '+358 40 000 0003', false, 'Vuoroesimies'],
    pekka: ['Pekka Esimerkki', 'Bravo 2', '+358 40 000 0002', true, 'Asema 2, pöytä 1'],
  };
  const pages = {};
  for (const [handle, [name, rha68Handle, phone, required, place]] of Object.entries(people)) {
    const newUser = maija.locator('form.card', { hasText: 'Lisää käyttäjä' });
    await fill(newUser, { name, email: `${handle}@example.com`, phone, handle, rha68Handle });
    await newUser.locator('[value=RHA68]').check();
    await newUser.locator('[name=role]').selectOption('dispatcher');
    if (required) await newUser.locator('[name=requireAuthenticator]').check();
    await sleep(200);
    if (required) save('add-user', await newUser.screenshot(), 380);
    await newUser.locator('[value=TEST]').check();
    await newUser.locator('button.primary').click();
    await result.locator('h2', { hasText: name }).waitFor();
    const invitation = (await result.locator('textarea').inputValue()).split('#')[1];
    if (required) {
      await result.locator('textarea').evaluate((t) => { t.value = 'https://lfmconnect.example.com/#invite=VAIN-ESIMERKKI'; });
      save('invitation', await result.screenshot(), 340);
    }

    const page = await open(1000, 900);
    pages[handle] = page;
    await page.goto(`${address}#${invitation}`);
    await fill(page.locator('#invite'), { password, again: password });
    await page.click('#invite button');
    await sleep(700);
    if (required) {
      if (await page.locator('#authenticator-password').isVisible()) {
        await fill(page.locator('#authenticator-password'), { password });
        await page.click('#authenticator-password button');
      }
      await page.waitForSelector('#authenticator-code:not([hidden])');
      await page.setViewportSize({ width: 520, height: 1200 });
      await sleep(500);
      save('authenticator-setup', await page.locator('#authenticator').screenshot(), 278);
      await page.setViewportSize({ width: 1000, height: 900 });
      await fill(page.locator('#authenticator-code'), { code: oneTimeCode(await page.locator('#authenticator-secret').textContent()) });
      await page.click('#authenticator-code button');
    } else {
      await page.click('#authenticator-later');
      await fill(page.locator('#login'), { name: handle, password });
      await page.click('#login button.primary');
    }
    await page.click('#start-button');
    await page.waitForSelector('#tiles > *');
    await sleep(500);
    if (await page.locator('#recommend-later').isVisible()) await page.click('#recommend-later');
    await page.fill('#place', place);
    await page.locator('#place').blur();
  }
  await refresh();
  const row = (heading, text) => table(heading).locator('tr', { hasText: text });
  await row('Käyttäjät', 'pekka').getByRole('button', { name: 'Uusi kutsulinkki' }).click();
  save('new-invitation', await table('Käyttäjät').screenshot(), 340);
  await row('Käyttäjät', 'liisa').locator('button', { hasText: 'Muuta oikeuksia' }).click();
  await result.locator('[value=TEST]').uncheck();
  await result.locator('[name=requireAuthenticator]').check();
  save('change-access', await result.screenshot(), 380);
  await result.getByRole('button', { name: 'Peruuta' }).click();
  save('active-sign-ins', await table('Voimassa olevat kirjautumiset').screenshot(), 340);

  await row('Puheryhmät', 'Pelastus 1').getByRole('button', { name: 'Käyttäjät' }).click();
  const member = result.locator('tr', { hasText: 'pekka' });
  await member.locator('button').click();
  await member.locator('button').click();
  await member.getByRole('button', { name: 'Palauta' }).waitFor();
  save('talkgroup-users', await result.screenshot(), 384);
  await member.locator('button').click();
  await member.getByRole('button', { name: 'Palauta' }).waitFor({ state: 'hidden' });
  await sleep(3000); // the page of pekka connects again
  await pages.pekka.locator('#tiles > *', { hasText: 'Pelastus 1' }).waitFor();

  // ---- The dispatcher's page ----

  const { pekka, liisa } = pages;
  const panel = (page, name) => page.locator('#tiles > *', { hasText: name });
  const ptt = (page, name) => panel(page, name).locator('.ptt');
  const down = async (page, name) => { await ptt(page, name).hover(); await page.mouse.down(); };
  const says = (page, name, text) => until(text, async () => (await panel(page, name).locator('.status').innerText()).includes(text));
  // shot takes the top of the page, down to the end of an element or height.
  const shot = async (page, height, last = '#tiles') => {
    const end = await page.evaluate((e) => {
      scrollTo(0, 0);
      return Math.ceil(document.querySelector(e).getBoundingClientRect().bottom + 14);
    }, last);
    const { width } = page.viewportSize();
    return page.screenshot({ fullPage: true, clip: { x: 0, y: 0, width, height: height ? Math.min(height, end) : end } });
  };
  const callFromRadio = async (page, ms, name = 'Pelastus 1') => { // the simulated radio plays back what it sent
    await down(page, name);
    await sleep(ms);
    await page.mouse.up();
    await says(page, name, 'Vastaanottaa: ');
  };

  await pekka.setViewportSize({ width: 760, height: 1000 });
  await callFromRadio(pekka, 2500);
  await sleep(300);
  save('dispatcher-receiving', await shot(pekka), 340);
  await sleep(4000);
  await down(pekka, 'Pelastus 1');
  await sleep(1500);
  save('dispatcher-talking', await shot(pekka), 340);
  await pekka.mouse.up();
  await sleep(4000);

  await down(pekka, 'Testiverkko');
  await sleep(2500);
  await pekka.mouse.up();
  await until('the parrot', async () => (await panel(pekka, 'Testiverkko').locator('.status').innerText()).includes('Papukaija'));
  await sleep(300);
  save('dispatcher-parrot', await shot(pekka), 340);
  await sleep(4000);

  await panel(pekka, 'Pelastus 1').locator('h2').click();
  await panel(pekka, 'Testiverkko').locator('.pick').click();
  await pekka.setViewportSize({ width: 1000, height: 900 });
  await pekka.mouse.move(5, 5);
  await sleep(300);
  save('dispatcher-connected', await shot(pekka, 650), 400);
  await maija.click('#to-talk');
  await down(maija, 'Testiverkko');
  await sleep(700);
  await down(pekka, 'Pelastus 1');
  await sleep(1200);
  save('dispatcher-connected-busy', await shot(pekka, 722), 400);
  await pekka.mouse.up();
  await maija.mouse.up();
  await panel(pekka, 'Pelastus 1').locator('h2').click();
  await sleep(5000);

  await pekka.click('#sound summary');
  await pekka.mouse.move(5, 5);
  await sleep(1500);
  const level = pekka.locator('#mic-level');
  await level.fill('0.5');
  await until('a green bar', () => pekka.locator('#mic-meter').evaluate((m) => m.value > 0.6 && m.value < 0.93));
  save('sound-settings', await pekka.locator('#sound').screenshot(), 330);
  await level.fill('1');
  await pekka.click('#sound summary');

  await describe([
    channel(1, 'RHA CH12', 'SAR OPS 1', 71625000, 71625000, 10000), channel(2, 'RHA CH3', 'SAR OPS 2', 68425000, 68425000, 10000),
  ]);
  await sleep(4000);
  await panel(pekka, 'Pelastus 1').locator('select').selectOption('2');
  await sleep(1200);
  await pekka.mouse.move(5, 5);
  save('dispatcher-channel', await panel(pekka, 'Pelastus 1').screenshot(), 220);
  await panel(pekka, 'Pelastus 1').locator('select').selectOption('1');
  await sleep(1000);

  // ---- The latest events ----

  await maija.click('#to-admin');
  await sleep(800);
  const events = table('Viimeisimmät tapahtumat');
  await events.evaluate((t) => {
    for (const tr of [...t.querySelectorAll('tr')].slice(14)) tr.remove();
  });
  save('events', await events.screenshot(), 340);

  // ---- A page as wide as a phone ----

  await liisa.setViewportSize({ width: 390, height: 1000 });
  await down(pekka, 'Pelastus 1');
  await says(liisa, 'Pelastus 1', 'pekka');
  await sleep(500);
  const left = await shot(liisa, 0, '#tiles > *');
  await down(liisa, 'Pelastus 1');
  await sleep(600);
  await liisa.mouse.up();
  const right = await shot(liisa, 0, '#tiles > *');
  await pekka.mouse.up();
  const beside = await open(830, 100);
  const data = (png) => `data:image/png;base64,${png.toString('base64')}`;
  await beside.setContent(`<body style="margin:0;display:flex;gap:50px;align-items:flex-start;background:#fff">
    <img width="390" src="${data(left)}"><img width="390" src="${data(right)}">`);
  await sleep(300);
  save('dispatcher-phone', await beside.screenshot({ fullPage: true }), 430);
  await sleep(4000);

  // ---- Time limits ----

  await pekka.setViewportSize({ width: 760, height: 1000 });
  await pekka.locator('#sticky').check();
  await api('POST', '/api/admin/talkgroups/limit', { talkgroup: talkgroups['Pelastus 1'], seconds: 15 });
  await sleep(500);
  await ptt(pekka, 'Pelastus 1').click();
  await until('4 seconds left', async () => (await panel(pekka, 'Pelastus 1').locator('.left').innerText()).includes('0:04'));
  await pekka.mouse.move(5, 5);
  save('dispatcher-sticky', await shot(pekka, 665), 340);
  await sleep(2000);
  await ptt(pekka, 'Pelastus 1').click();
  await sleep(20000);
  await api('POST', '/api/admin/talkgroups/limit', { talkgroup: talkgroups['Pelastus 1'], seconds: 60 });
  await sleep(500);
  await ptt(pekka, 'Pelastus 1').click();
  await sleep(25000);
  await ptt(pekka, 'Pelastus 1').click();
  await api('POST', '/api/admin/talkgroups/limit', { talkgroup: talkgroups['Pelastus 1'], seconds: 15 });
  await pekka.mouse.move(5, 5);
  await says(pekka, 'Pelastus 1', 'puheaika ylittyi');
  const tiles = await pekka.locator('#tiles').boundingBox();
  save('radio-timeout', await pekka.screenshot({ clip: { x: 0, y: tiles.y - 14, width: 760, height: 436 } }), 400);
  await pekka.locator('#sticky').uncheck();
  await api('POST', '/api/admin/talkgroups/limit', { talkgroup: talkgroups['Pelastus 1'], seconds: 60 });

  // ---- Messages at the top ----

  await pekka.setViewportSize({ width: 1000, height: 900 });
  await pekka.locator('#updated').evaluate((p) => { p.hidden = false; });
  save('page-updated', await shot(pekka, 245), 400);
  await pekka.locator('#updated').evaluate((p) => { p.hidden = true; });
  const token = async (page, hours, name, dpi) => {
    fs.writeFileSync(path.join(work, 'control/download-token.json'), JSON.stringify({ expires: new Date(Date.now() + hours * 3600e3) }));
    await page.locator('#token').waitFor({ timeout: 70000 });
    if (await page.locator('#token-steps').isVisible()) await page.locator('#token-steps summary').click();
    await page.locator('#token-text').evaluate((t) => { t.textContent = t.textContent.replace('cn1.lfmconnect.example.com', 'test'); });
    save(name, await page.locator('#token').screenshot(), dpi);
  };
  await token(maija, 100, 'token-warning', 380);
  await token(pekka, 40, 'token-warning-dispatcher', 0);
  fs.rmSync(path.join(work, 'control/download-token.json'));
  await pekka.locator('#token').waitFor({ state: 'hidden', timeout: 70000 });

  // ---- The front page ----

  talkgroups['Pelastus 2'] = (await api('POST', '/api/admin/talkgroups', { name: 'Pelastus 2', network: 'RHA68' })).id;
  const { code } = await api('POST', '/api/admin/nodes', { name: 'Satama' });
  fs.writeFileSync(path.join(work, 'code2'), code);
  start('lfm-node', ['-data', 'node2', '-enrol', 'code2', '-sim-parrot']);
  const node = await until('the second node', async () => (await api('GET', '/api/admin')).nodes.find((n) => n.name === 'Satama' && n.online && n.cards.length));
  const { id } = await api('POST', '/api/admin/radios', {
    node: node.id, name: 'Satama', talkgroup: talkgroups['Pelastus 2'],
    interface: { card: node.cards[0].id, profile: 'simulated', rxLevel: 50, txLevel: 10 },
  });
  await api('POST', '/api/admin/radios/details', {
    radio: id, details: { model: 'Motorola CM360', channelChange: 'lines', current: 0, channels: [channel(1, 'RHA CH3', 'SAR OPS 2', 68425000, 68425000, 10000)] },
  });
  await sleep(6000); // the pages connect again to get the new talkgroup
  await pekka.setViewportSize({ width: 1200, height: 1000 });
  await liisa.setViewportSize({ width: 1200, height: 1000 });
  await callFromRadio(liisa, 6000, 'Pelastus 2');
  await panel(pekka, 'Pelastus 1').locator('h2').click();
  await down(pekka, 'Pelastus 1');
  await sleep(1500);
  save('dispatcher', await shot(pekka), 0, path.join(root, 'docs/fi/images'));
  await pekka.mouse.up();
  await browser.close();
}

main().catch((e) => { console.error(e); process.exitCode = 1; }).finally(() => {
  for (const p of programs) p.kill();
  if (!process.exitCode) fs.rmSync(work, { recursive: true });
  else console.error(`logs: ${work}`);
  setTimeout(() => process.exit(), 500);
});
