// SPDX-FileCopyrightText: © 2026 Kauto Huopio OH2LFM
// SPDX-License-Identifier: GPL-2.0-or-later

// Makes the diagrams of the Finnish documents. Run it from the top folder:
//
//   NODE_PATH=$(npm root -g) node docs/fi/tools/pictures/diagrams.js
//
// The SVGs of the English front page and manual are translated text by text. An
// English text that is not in the list stops the program. The diagrams of the
// design documents have no English SVG, so they are drawn here.
const fs = require("fs");
const { chromium } = require("playwright");
const { setDPI } = require("./png.js");

const fi = {
  "Android app": "Android-sovellus",
  "Audio port": "Ääniportti",
  "Browser or phone": "Selain tai puhelin",
  CONTROL: "OHJAUS",
  "Card drivers": "Korttien ajurit",
  "Control node": "Ohjaussolmu",
  "Control node A": "Ohjaussolmu A",
  "Control node B": "Ohjaussolmu B",
  "Control node C": "Ohjaussolmu C",
  "Control node: lfm-control": "Ohjaussolmu: lfm-control",
  "HTTP, loopback only": "HTTP, vain paikallisesti",
  "HTTPS + WebSocket": "HTTPS + WebSocket",
  Hub: "Jakaja",
  "Makes its own private key": "Tekee oman yksityisen avaimen",
  "More control nodes": "Lisää ohjaussolmuja",
  "New radio node": "Uusi radiosolmu",
  "One cluster: any control node can take over, or run alone":
    "Yksi klusteri: mikä tahansa ohjaussolmu voi ottaa toisen tehtävät tai toimia yksin",
  "Opus audio": "Opus-ääni",
  "Opus audio, every 20 ms": "Opus-ääni, 20 ms:n välein",
  "Opus audio, spurt S": "Opus-ääni, lähetysjakso S",
  PEOPLE: "IHMISET",
  "PLANNED, NOT BUILT YET": "SUUNNITTEILLA, EI VIELÄ TEHTY",
  "PTT off": "PTT pois",
  "PTT on": "PTT päälle",
  "RADIO SITES": "RADIOPAIKAT",
  RADIOS: "RADIOT",
  Radio: "Radio",
  "Radio node": "Radiosolmu",
  "Radio node 1": "Radiosolmu 1",
  "Radio node 2": "Radiosolmu 2",
  "Radio node 3": "Radiosolmu 3",
  "Radio node manager": "Radiosolmujen ylläpito",
  "Radio node: lfm-node": "Radiosolmu: lfm-node",
  Radios: "Radiot",
  "Raspberry Pi or small PC": "Raspberry Pi tai pieni PC",
  "Saves node.json, deletes the code": "Tallentaa node.jsonin, poistaa koodin",
  "Setup browser": "Käyttöönotto",
  "Setup wizard": "Käyttöönotto-ohjelma",
  Store: "Tallennus",
  "Stores only a hash of the token": "Tallentaa vain tunnisteen tiivisteen",
  "TCP 443": "TCP 443",
  "TCP 8444": "TCP 8444",
  "TCP 8444, UDP 8443": "TCP 8444, UDP 8443",
  "TCP 8445": "TCP 8445",
  "Tick fresh? Card alive? Time left?": "Merkki tuore? Kortti kunnossa? Aikaa jäljellä?",
  "Tick fresh? Right to talk? Floor free?": "Merkki tuore? Puheoikeus? Puhevuoro vapaa?",
  "Token right, unused, in time? Then signs": "Tunniste oikea, käyttämätön, voimassa? Allekirjoittaa",
  "Transmit guards": "Lähetyksen suojat",
  "UDP 8443": "UDP 8443",
  "User presses the button": "Käyttäjä painaa painiketta",
  "User releases; 120 ms later": "Käyttäjä vapauttaa; 120 ms:n päästä",
  "Web address": "Verkko-osoite",
  "Web dispatcher": "Verkkosivu",
  WebSocket: "WebSocket",
  "WebSockets and UDP": "WebSocketit ja UDP",
  "a dispatcher in the pocket": "päivystyspääte taskussa",
  "add a radio node": "lisää radiosolmu",
  "another site,": "toinen paikka,",
  "any modern browser": "mikä tahansa uusi selain",
  "at another site": "toisessa paikassa",
  "at one site": "yhdessä paikassa",
  "audio, PTT, squelch": "ääni, PTT, kohinasalpa",
  "beat 500": "beat 500",
  "beat: spurt 0": "beat: jakso 0",
  "beat: tick 73, spurt S": "beat: merkki 73, jakso S",
  "browser page": "päivystäjän selaimessa",
  "calls out, works behind NAT": "yhdistää ulos, toimii NATissa",
  "code carried over in a file (single use, 7 days)": "koodi viedään tiedostona (kertakäyttöinen, 7 päivää)",
  "connection in use": "käytössä oleva yhteys",
  "connects again with the certificate": "yhdistää uudelleen varmenteella",
  "connects; checks the CA hash from the code": "yhdistää; vertaa CA:n tiivistettä koodiin",
  "decides who may talk": "päättää, kuka saa puhua",
  "decoded audio": "purettu ääni",
  encrypted: "salattu",
  "enrolment code: lfm1.…": "liittämiskoodi: lfm1.…",
  "in step": "ajan tasalla",
  "in the cloud": "pilvessä",
  "keeps an audit log": "pitää tapahtumalokia",
  "node certificate, 2 years": "solmun varmenne, 2 vuotta",
  "on a cable or Wi-Fi": "kaapeli tai Wi-Fi",
  "once, through SSH": "kerran, SSH:n kautta",
  "one UDP port for everyone": "yksi UDP-portti kaikille",
  "one or more, each with a card": "yksi tai useampi, omat kortit",
  "pages, sign-in, live connection": "sivut, kirjautuminen, jatkuva yhteys",
  "phone core in Go": "Go-kielinen ydin",
  "planned, not built yet": "suunnitteilla",
  "ptt off": "ptt pois",
  "ptt on, talkgroup, tick 500": "ptt päälle, puheryhmä, merkki 500",
  "routes talkgroup audio": "välittää puheryhmien äänen",
  "second connection of a radio node, ready to take over": "radiosolmun toinen yhteys, valmiina ottamaan tehtävän",
  "setup, control, audio": "käynnistys, ohjaus, ääni",
  "signed change log, audit log": "allekirjoitettu muutosloki, tapahtumaloki",
  "signs users in": "kirjaa käyttäjät sisään",
  "state: mine = true": "state: mine = true",
  "talk rules, sends audio on": "puhumisen säännöt, äänen jakelu",
  "the control node": "ohjaussolmuun",
  "the node always calls": "aina solmu yhdistää",
  "through an interface card": "liitäntäkortin kautta",
  "tick 500 (every 200 ms)": "merkki 500 (200 ms:n välein)",
  "token + certificate request": "tunniste + varmennepyyntö",
  "Other control nodes": "Muut ohjaussolmut",
  "founds or joins a cluster, once": "klusterin perustaminen tai liittyminen",
  "if the cluster has several": "jos klusterissa on useita",
  "with its radios": "radioineen",
  "Tactical radio networks,": "Taktiset radioverkot,",
  "from anywhere": "mistä tahansa",
  "Listen, talk and manage radios over the network,": "Kuuntele, puhu ja hallitse radioita verkon yli",
  "from a web browser or an Android phone.": "selaimella tai Android-puhelimella.",
};

// Drawing for the design documents, in the colours of the English pictures.
const ink = "#141413", grey = "#52514E", line = "#C1C1B8", blue = "#2A78D6";
const font = 'font-family="Inter, Arial, sans-serif"';
const esc = (s) => s.replace(/&/g, "&amp;").replace(/</g, "&lt;");
const text = (x, y, s, { size = 10, weight = 400, fill = grey, anchor = "middle" } = {}) =>
  `<text x="${x}" y="${y}" ${font} font-size="${size}" font-weight="${weight}" fill="${fill}" text-anchor="${anchor}">${esc(s)}</text>`;
const frame = (x, y, w, h, main) =>
  `<rect x="${x}" y="${y}" width="${w}" height="${h}" rx="7" fill="${main ? "#E5EEF9" : "none"}" stroke="${main ? blue : line}" stroke-width="${main ? 1.8 : 1}"/>`;
function box(x, y, w, h, head, rows = [], main = false) {
  const top = y + h / 2 - (rows.length * 14.2) / 2 + 4;
  return frame(x, y, w, h, main) + text(x + w / 2, top, head, { size: rows.length ? 11.6 : 11.4, weight: rows.length ? 600 : 400, fill: ink }) +
    rows.map((r, i) => text(x + w / 2, top + 14.6 + i * 14.2, r)).join("");
}
const path = (d, ends = "") => `<path d="${d}" fill="none" stroke="${line}" stroke-width="1.1"${ends.includes("s") ? ' marker-start="url(#a)"' : ""}${ends.includes("e") ? ' marker-end="url(#a)"' : ""}/>`;
const picture = (w, h, title, body) =>
  `<svg xmlns="http://www.w3.org/2000/svg" width="${w}" height="${h}" viewBox="0 0 ${w} ${h}">
<!-- SPDX-FileCopyrightText: © 2026 Kauto Huopio OH2LFM
     SPDX-License-Identifier: GPL-2.0-or-later -->
<defs><marker id="a" viewBox="0 0 10 10" refX="9" refY="5" markerWidth="6" markerHeight="6" orient="auto-start-reverse"><path d="M0 0L10 5L0 10z" fill="${line}"/></marker></defs>
<rect width="100%" height="100%" fill="#fff"/>
${title ? text(21, 30, title, { size: 13.4, weight: 600, fill: ink, anchor: "start" }) : ""}
${body}
</svg>
`;

function architecture() {
  const xs = [35, 247.5, 459.5], mid = xs.map((x) => x + 88.5), left = { anchor: "start" };
  const top = [["Selain", "Operaattorit ja päivystäjät"], ["Android- ja iOS-sovellukset", "Kenttäkäyttö, Bluetooth-PTT"], ["Mobiiliselain", "Hallinta liikkeellä"]];
  let s = `<rect x="21" y="141" width="630" height="113.5" rx="7" fill="#EDF3FB" stroke="${blue}" stroke-width="1.8"/>` +
    text(35.5, 162, "Ohjausklusteri: 1–N tasavertaista solmua, mikä tahansa toimii myös yksin", { size: 11.4, weight: 600, fill: ink, anchor: "start" });
  xs.forEach((x, i) => {
    s += box(x, 55, 177, 49, ...[top[i][0], [top[i][1]]]) + box(x, 176.5, 177, 64, `Ohjaussolmu ${"ABN"[i]}`, ["Puheryhmien miksaus, PTT", "Käyttäjät, asetukset, päivitykset"]) +
      box(x, 318, 177, 64, `Radiosolmu ${"12N"[i]}`, ["Opus-ääni, PTT:n ohjaus", "A/B-päivitykset, yhdistää itse ulos"]) +
      box(x, 415.5, 177, 35, ["Motorola CM360", "Tavallinen FM-radio", "FM-toistin, täysi dupleksi"][i]) +
      path(`M${mid[i]} 105V140`, "se") + path(`M${mid[i]} 241.5V317`, "se") + path(`M${mid[i]} 383V414.5`, "se");
  });
  s += path("M213 208.5H246.5", "se") + path("M425.5 208.5H458.5", "se") + text(229.8, 202, "synk.", { size: 9.4 }) + text(442, 202, "synk.", { size: 9.4 });
  s += text(133, 127, "WebRTC-ääni, HTTPS-rajapinta", left) + text(133, 284, "Lähtevä mTLS / WireGuard", left) + text(345, 284, "yhteys 2+ ohjaussolmuun", left) + text(133, 402.5, "Ääni, PTT, kohinasalpa, kanava", left);
  return picture(672, 479, "Jokainen radio tavoittaa käyttäjät minkä tahansa ohjaussolmun kautta", s);
}

function rights() {
  let s = box(194.5, 49.5, 283, 64, "LFMconnect-klusteri", ["Klusterin hallinta, radiosolmujen hallinta", "Antaa ristikytkentäoikeuden"], true) + path("M336 114V134.5M168 155.5V134.5H504V155.5");
  [["RHA68", 0], ["HAM", 336]].forEach(([n, d]) => {
    s += box(35.5 + d, 155.5, 265, 49.5, `Verkkotyyppi: ${n}`, ["Pääsysop kaikille sen puheryhmille"]) + path(`M${168 + d} 205V226M${93 + d} 247.5V226H${243 + d}V247.5`) +
      box(26.5 + d, 247.5, 133, 78, "Puheryhmä", ["Kuuntelu, puhuminen", "Tallenteiden toisto", "Pääsysop"]) + box(176.5 + d, 247.5, 133, 78, "Radiosolmu", ["Kanavan vaihto", "Asetukset", "Luvan haltija"]);
  });
  s += text(21, 350, "Käyttäjällä voi olla mikä tahansa yhdistelmä oikeuksia, esimerkiksi pääsysop yhdessä ryhmässä ja kuuntelija toisessa.", { anchor: "start" });
  return picture(672, 374, "Oikeus annetaan millä tahansa tasolla ja kattaa kaiken sen alla", s);
}

function audio() {
  const s = box(26.5, 55, 177, 49, "Toistin A", ["Täysi dupleksi, aina auki"]) + box(468.5, 55, 177, 49, "Toistin B", ["Täysi dupleksi, aina auki"]) +
    box(238.5, 118.5, 195, 64, "Puheryhmä Pohjoinen", ["Jokaiselle miksaus ilman omaa ääntä", "Vuorottelu puolidupleksille"], true) +
    box(26.5, 196.5, 177, 49, "Motorola CM360", ["Puolidupleksi, vuorottelee"]) + box(468.5, 196.5, 177, 49, "Päivystäjä (selain)", ["PTT, kuuntelee monta ryhmää"]) +
    path("M204.5 79.5H283V117.5", "se") + path("M467.5 79.5H389V117.5", "se") + path("M204.5 221H283V183.5", "se") + path("M467.5 221H389V183.5", "se");
  return picture(672, 274, "Jokainen jäsen kuulee puheryhmässä kaikki muut paitsi itsensä", s);
}

function roadmap() {
  const phases = [
    ["1 Prototyyppi", ["Ohjaussolmu, 2 päätettä", "1 radiosolmu + CM360", "Verkkosivu, jossa PTT", "Radioajurin rajapinta", "Kohinasalpa, kanavalinjat"]],
    ["2 Pilotti, v1.0.0", ["2+ ohjaussolmua", "Vikatilanteet testattu", "2+ oikeaa radiosolmua", "Turvallinen lähetys, hälyt.", "Varmuuskopiot, varmenteet"]],
    ["3 v1.0.0:n jälkeen", ["iPhone-sovellus", "Ristikytkentä, DTMF", "Tallennus, kuuntelu", "CTCSS vastaanotossa", "SSO, ulkoinen murtotesti"]],
    ["4 Laajennus", ["Dupleksitoistimet", "DMR-radioiden ajurit", "SIP-yhdyskäytävä", "Lisää radiomalleja"]],
  ];
  let s = path("M21 200H650", "e");
  phases.forEach(([head, rows], i) => {
    const x = 21 + i * 161;
    s += frame(x, 49.5, 147, 124, i === 0) + text(x + 73.5, 70.5, head, { size: 11.6, weight: 600, fill: ink }) +
      rows.map((r, n) => text(x + 9, 93.5 + n * 16, r, { size: 9.5, fill: ink, anchor: "start" })).join("");
  });
  ["Viive ja PTT todennettu", "v1.0.0:n vaatimukset täyttyvät", "Ulkoinen murtotesti läpäisty"].forEach((g, i) => {
    const x = 175 + i * 161;
    s += `<path d="M${x - 8.5} 200L${x} 191.5L${x + 8.5} 200L${x} 208.5z" fill="${blue}"/>` + text(x, 226.5, g, { size: 9.4 });
  });
  return picture(672, 251, "Neljä vaihetta; v1.0.0 valmistuu pilotin lopussa", s);
}

function board() {
  const f = 'font-family="DejaVu Sans, Arial, sans-serif"', c = "#0B1F3A", a = "#46607F";
  const t = (x, y, s, size = 13, bold = false, anchor = "middle") => `<text x="${x}" y="${y}" ${f} font-size="${size}"${bold ? ' font-weight="bold"' : ""} fill="${c}" text-anchor="${anchor}">${esc(s)}</text>`;
  const b = (x, y, w, h, fill = "#fff") => `<rect x="${x}" y="${y}" width="${w}" height="${h}" rx="8" fill="${fill}" stroke="${c}" stroke-width="1.5"/>`;
  const l = (d, ends = "e") => `<path d="${d}" fill="none" stroke="${a}" stroke-width="2" marker-end="url(#b)"${ends === "se" ? ' marker-start="url(#b)"' : ""}/>`;
  return `<svg xmlns="http://www.w3.org/2000/svg" width="1000" height="400" viewBox="0 0 1000 400">
<!-- SPDX-FileCopyrightText: © 2026 Kauto Huopio OH2LFM
     SPDX-License-Identifier: GPL-2.0-or-later -->
<defs><marker id="b" viewBox="0 0 10 10" refX="9" refY="5" markerWidth="7.5" markerHeight="7.5" orient="auto-start-reverse"><path d="M0 0L10 5L0 10z" fill="${a}"/></marker></defs>
<rect width="100%" height="100%" fill="#fff"/>
<rect x="190" y="20" width="620" height="360" rx="12" fill="#F3F6FB" stroke="#9DB0C8"/>
${t(210, 48, "LFMconnect-piirilevy (ehdotus)", 15, true, "start")}${t(210, 360, "Virta: 10–15 V radion virtalähteestä", 13, false, "start")}
${b(20, 165, 130, 70)}${t(85, 195, "Ohjaussolmu", 15)}${t(85, 216, "ei muutoksia")}
${b(230, 165, 130, 70)}${t(295, 195, "Kiinteä verkko", 15)}${t(295, 216, "W5500-piiri")}
${b(410, 95, 160, 165, "#FFD23F")}${t(490, 150, "ESP32-S3", 15, true)}${t(490, 174, "yhteys, salaus,")}${t(490, 192, "puheen koodaus,")}${t(490, 210, "PTT-säännöt,")}${t(490, 228, "päivitykset")}
${b(620, 95, 130, 70)}${t(685, 127, "Äänikoodekki", 15)}${t(685, 147, "molemmat suunnat", 12)}
${b(620, 180, 130, 70)}${t(685, 205, "PTT-suoja", 15)}${t(685, 224, "pois, ellei piiri", 12)}${t(685, 240, "lähetä pulsseja", 12)}
${b(620, 270, 130, 70)}${t(685, 300, "Erotetut linjat", 15)}${t(685, 320, "salpa, kanava", 12)}
${b(850, 80, 130, 275)}${t(915, 210, "Radio", 15, true)}${t(915, 232, "kuten CM360")}
${l("M151 200H229", "se")}${l("M361 200H409", "se")}${l("M571 130H619", "se")}${l("M571 210H619")}${l("M618 305H530V262")}
${l("M751 130H848", "se")}${l("M752 210H848")}${l("M848 305H754")}
${t(780, 120, "puhe")}${t(780, 200, "PTT")}${t(781, 295, "salpa")}
</svg>
`;
}

function translate(file, width) {
  let missing = [];
  let svg = fs.readFileSync(file, "utf8").replace(/(<text x="([\d.]+)"[^>]*font-size="([\d.]+)"([^>]*)>)([^<]*)(<\/text>)/g, (_, tag, x, size, rest, en, end) => {
    const t = fi[en];
    if (t === undefined) missing.push(en);
    return tag + t + end;
  });
  if (missing.length) throw new Error(`${file}: no Finnish text for ${JSON.stringify(missing)}`);
  // The white or yellow field behind a text of a sequence diagram fits the text.
  return svg.replace(/<rect x="([\d.]+)" (y="[\d.]+") width="([\d.]+)" (height="(?:15|27)"[^>]*\/>\n<text x=")([\d.]+)("[^>]*>)([^<]*)/g, (all, x, y, w, mid, cx, after, t) => {
    const need = width(t) + (mid.includes('"27"') ? 24 : 6);
    const c = Math.min(Math.max(+cx, need / 2 + 6), 1074 - need / 2);
    return `<rect x="${(c - need / 2).toFixed(1)}" ${y} width="${need.toFixed(1)}" ${mid}${c.toFixed(1)}${after}${t}`;
  });
}

(async () => {
  const browser = await chromium.launch();
  const page = await browser.newPage();
  const widths = await page.evaluate((all) => {
    const c = document.createElement("canvas").getContext("2d");
    c.font = "12px DejaVu Sans, Arial, sans-serif";
    return Object.fromEntries(all.map((t) => [t, c.measureText(t).width]));
  }, Object.values(fi));
  const width = (t) => widths[t];
  const pictures = [
    ["design/images/system-architecture", architecture(), 2, 0], ["design/images/rights-tree", rights(), 2, 0],
    ["design/images/talkgroup-audio", audio(), 2, 0], ["design/images/roadmap", roadmap(), 2, 0], ["design/images/esp32-s3-board", board(), 2, 0],
    ...["overview", "enrolment", "talking"].map((n) => [`manual/images/${n}`, translate(`docs/manual/images/${n}.svg`, width), 2, 0]),
    ...["banner", "concept", "future-cluster"].map((n) => [`images/${n}`, translate(`docs/images/${n}.svg`, width), 2, 0]),
  ];
  for (const [name, svg, scale, dpi] of pictures) {
    const [, w, h] = svg.match(/width="(\d+)" height="(\d+)"/);
    const p = await browser.newPage({ viewport: { width: +w, height: +h }, deviceScaleFactor: scale });
    await p.setContent(`<style>body{margin:0}svg{display:block}</style>${svg}`);
    const png = await p.screenshot({ omitBackground: true });
    fs.writeFileSync(`docs/fi/${name}.svg`, svg);
    fs.writeFileSync(`docs/fi/${name}.png`, dpi ? setDPI(png, dpi) : png);
    await p.close();
  }
  await browser.close();
})();
