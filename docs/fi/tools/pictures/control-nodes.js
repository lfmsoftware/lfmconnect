// SPDX-FileCopyrightText: © 2026 Kauto Huopio OH2LFM
// SPDX-License-Identifier: GPL-2.0-or-later

// Takes the Finnish pictures of passkeys and of several control nodes, from
// two real control nodes on one computer and with example names.
//
//   make build VERSION=v0.14.0
//   NODE_PATH=$(npm root -g) node docs/fi/tools/pictures/control-nodes.js [bin]
//
// It needs Playwright with Chromium, openssl, the right to use port 443, and
// these lines in /etc/hosts:
//
//   127.0.0.1 lfmconnect.example.com cn1.lfmconnect.example.com
//   127.0.0.2 cn2.lfmconnect.example.com

const { chromium } = require('playwright');
const cp = require('child_process');
const crypto = require('crypto');
const fs = require('fs');
const os = require('os');
const path = require('path');
const { setDPI } = require('./png.js');

const root = path.resolve(__dirname, '../../../..');
const bin = path.resolve(process.argv[2] || path.join(root, 'bin'));
const work = fs.mkdtempSync(path.join(os.tmpdir(), 'lfm-pictures-'));
const domain = 'lfmconnect.example.com';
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

// start starts a control node and returns the link to its setup page.
function start(name, ip, domains, setup, media) {
  const log = path.join(work, `${name}.log`);
  const out = fs.openSync(log, 'a');
  programs.push(cp.spawn(path.join(bin, 'lfm-control'), [
    '-name', `${name}.${domain}`, '-data', name, '-domains', domains, '-node-host', `${name}.${domain}:8444`,
    '-web', `${ip}:443`, '-nodes', `${ip}:8444`, '-setup', `127.0.0.1:${setup}`, '-media-port', `${media}`,
    '-tls-cert', 'cert.pem', '-tls-key', 'key.pem',
  ], { cwd: work, stdio: ['ignore', out, out] }));
  return until('the setup link', () => (fs.readFileSync(log, 'utf8').match(/http:\/\/[^\s"]+#[^\s"]+/) || [])[0]);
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

function save(name, png, dpi) {
  fs.writeFileSync(path.join(root, 'docs/fi/guides/images', `${name}.png`), setDPI(png, dpi));
  console.log(name);
}

async function main() {
  cp.execFileSync('openssl', ['req', '-x509', '-newkey', 'ec', '-pkeyopt', 'ec_paramgen_curve:P-256', '-nodes', '-days', '2',
    '-subj', `/CN=${domain}`, '-addext', `subjectAltName=DNS:${domain},DNS:*.${domain}`, '-keyout', 'key.pem', '-out', 'cert.pem'],
  { cwd: work, stdio: 'ignore' });
  const browser = await chromium.launch({
    args: ['--no-proxy-server', '--ignore-certificate-errors', '--use-fake-ui-for-media-stream', '--use-fake-device-for-media-stream'],
  });
  const open = async (width = 1200) => {
    const context = await browser.newContext({
      ignoreHTTPSErrors: true, locale: 'fi-FI', timezoneId: 'Europe/Helsinki', permissions: ['microphone'],
      viewport: { width, height: 900 }, deviceScaleFactor: 2,
    });
    const page = await context.newPage();
    page.setDefaultTimeout(12000);
    page.on('pageerror', (e) => console.error('page:', e.message));
    return page;
  };
  // passkeys gives a page a device that makes passkeys and always says yes.
  const passkeys = async (page) => {
    const session = await page.context().newCDPSession(page);
    await session.send('WebAuthn.enable');
    const { authenticatorId } = await session.send('WebAuthn.addVirtualAuthenticator', {
      options: {
        protocol: 'ctap2', transport: 'internal', hasResidentKey: true, hasUserVerification: true,
        isUserVerified: true, automaticPresenceSimulation: true,
      },
    });
    return (method, more = {}) => session.send(`WebAuthn.${method}`, { authenticatorId, ...more });
  };
  // part takes the management page from one heading to the next one given.
  const part = async (page, from, to) => page.screenshot({
    fullPage: true,
    clip: await page.evaluate(([a, b]) => {
      const heading = (text) => [...document.querySelectorAll('#admin-body h3')].find((h) => h.textContent === text);
      const top = heading(a).getBoundingClientRect();
      const bottom = b ? heading(b).getBoundingClientRect().top : document.querySelector('#admin-body').getBoundingClientRect().bottom + 16;
      return { x: top.left - 12, y: top.top + scrollY - 12, width: top.width + 24, height: bottom - top.top };
    }, [from, to]),
  });

  // ---- The first control node ----

  const link1 = await start('cn1', '127.0.0.1', `${domain},cn1.${domain}`, 8445, 18443);
  const setup = await open();
  await setup.goto(link1);
  await setup.click('#choose-new');
  await fill(setup.locator('#manager'), {
    cluster: 'Esimerkin pelastus', name: 'Maija Esimerkki', email: 'maija@example.com', phone: '+358 40 000 0001',
    handle: 'maija', rha68Handle: 'Alfa 1', password, again: password,
  });
  await setup.click('#manager button.primary');
  await setup.waitForSelector('#parts .part');
  const parts = await setup.locator('#parts code').allTextContents();
  const secret = await setup.locator('#secret').textContent();
  await setup.click('#saved');
  await fill(setup.locator('#finish'), { a: parts[0], b: parts[1], code: oneTimeCode(secret, -1) });
  await setup.click('#finish button');
  await setup.waitForSelector('#done:not([hidden])');

  // ---- Passkeys ----

  const maija = await open();
  const device = await passkeys(maija);
  await until('the web address', () => maija.goto(`https://${domain}/`).catch(() => null));
  await fill(maija.locator('#login'), { name: 'maija', password, code: oneTimeCode(secret) });
  await maija.click('#login button.primary');
  await maija.click('#start-button');
  await maija.click('#to-admin');
  const newPasskey = maija.locator('form', { hasText: 'Lisää pääsyavain' }).last();
  await fill(newPasskey, { name: 'Kannettava tietokone', code: oneTimeCode(secret, 1) });
  await newPasskey.locator('button').click();
  await maija.getByRole('button', { name: 'Käytä pääsyavainta' }).click();
  await newPasskey.waitFor();
  const { credentials } = await device('getCredentials');
  await device('clearCredentials'); // as if on another device
  await fill(newPasskey, { name: 'Suojausavain kassakaapissa' });
  await newPasskey.locator('button').click();
  await maija.locator('td', { hasText: 'Suojausavain kassakaapissa' }).waitFor();
  await device('clearCredentials');
  for (const credential of credentials) await device('addCredential', { credential });
  await maija.evaluate(() => { document.getElementById('result').hidden = true; });
  save('passkeys', await part(maija, 'Pääsyavaimesi'), 384);

  // ---- The second control node ----

  await maija.getByRole('button', { name: 'Tee liittymiskoodi' }).click();
  const code = await maija.locator('#result textarea').inputValue();
  const join = await open();
  await join.goto(await start('cn2', '127.0.0.2', `cn2.${domain}`, 8446, 28443));
  await join.click('#choose-join');
  await join.fill('#join textarea', code);
  await join.click('#join button.primary');
  await join.waitForSelector('#waiting:not([hidden])');
  await join.setViewportSize({ width: 520, height: 900 });
  await sleep(300);
  const left = await join.locator('#waiting').screenshot();
  const wants = maija.locator('section.card', { hasText: 'haluaa liittyä' }).last();
  await wants.waitFor({ timeout: 30000 });
  await maija.setViewportSize({ width: 640, height: 900 });
  await sleep(300);
  const right = await wants.screenshot();
  await maija.setViewportSize({ width: 1200, height: 900 });
  const beside = await open(1100);
  const picture = (png) => `<img height="${png.readUInt32BE(20) / 2}" src="data:image/png;base64,${png.toString('base64')}">`;
  await beside.setContent(`<body style="margin:0;background:#fff"><div style="display:inline-flex;gap:30px;align-items:flex-start">${picture(left)}${picture(right)}</div>`);
  await sleep(300);
  save('control-node-approve', await beside.locator('div').screenshot(), 360);

  await maija.getByRole('button', { name: 'Hyväksy pääsyavaimella' }).click();
  await join.waitForSelector('#joined:not([hidden])');
  await sleep(4000);
  await maija.getByRole('button', { name: 'Päivitä' }).first().click();
  await sleep(500);
  await maija.evaluate(() => { for (const id of ['message', 'result']) document.getElementById(id).hidden = true; });
  save('control-nodes', await part(maija, 'Ohjaussolmut', 'Viimeisimmät tapahtumat'), 384);

  // ---- The other one becomes the main one ----

  programs[0].kill('SIGKILL');
  const other = await open();
  const copy = await passkeys(other);
  for (const credential of credentials) await copy('addCredential', { credential });
  await other.goto(`https://cn2.${domain}/`);
  await other.click('#passkey');
  await other.click('#start-button');
  await other.click('#to-admin');
  await other.getByRole('button', { name: 'Tee tästä pääohjaussolmu' }).click();
  save('take-over', await other.locator('#result').screenshot(), 380);
  await fill(other.locator('#result'), { a: parts[1], b: parts[2] });
  await other.click('#result button.primary');
  await other.getByText('Tämä on nyt pääohjaussolmu.').waitFor();
  await browser.close();
}

main().catch((e) => { console.error(e); process.exitCode = 1; }).finally(() => {
  for (const p of programs) p.kill();
  if (!process.exitCode) fs.rmSync(work, { recursive: true });
  else console.error(`logs: ${work}`);
  setTimeout(() => process.exit(), 500);
});
