[English](../client-interface.md) | **Suomi**

# Asiakasrajapinta

*Suomennos englanninkielisestä sivusta, tilanne 26.12.2026. [Englanninkielinen sivu](../client-interface.md) on ensisijainen.*

Miten asiakasohjelma, kuten päivystäjän verkkosivu tai puhelinsovellus, kirjautuu
sisään, kuuntelee ja puhuu. Tämä on versio 1. Version sisällä voidaan lisätä uusia
kenttiä ja viestityyppejä, joten asiakasohjelman on jätettävä huomiotta se, mitä se ei
tunne. Tiedostossa `internal/control/dispatcher_test.go` on pieni mutta täydellinen
Go-kielinen asiakasohjelma.

Kaikki kulkee HTTPS:llä verkko-osoitteessa. Pyyntöjen ja vastausten sisältö on JSONia.
Epäonnistunut pyyntö palauttaa 4xx- tai 5xx-tilan ja `{"error": "..."}`, jonka viestin
voi näyttää käyttäjälle. Pyynnöt, joissa on tuntemattomia kenttiä, hylätään.

### Kieli

Lähetä `Accept-Language` jokaisessa pyynnössä ja myös siinä, joka avaa WebSocketin,
esimerkiksi `Accept-Language: fi`. Ohjaussolmu kirjoittaa silloin ihmisille tarkoitetut
tekstit tällä kielellä: kentän `error`, viestin `denied` kentän `reason` ja papukaijan
nimen. Se osaa englantia ja suomea ja käyttää kaikille muille englantia. Jos käyttäjä
vaihtaa kieltä yhteyden aikana, lähetä WebSocketilla `language`. Ihmisten kirjoittamia
nimiä ei koskaan käännetä. Päättele toiminta tilasta ja muista kentistä, älä koskaan
tekstistä.

## Kirjautuminen

| Pyyntö | Sisältö | Huomautuksia |
| --- | --- | --- |
| `GET /api/session` | | `{"signedIn": true, "api": 1, "expires": "2027-01-21T10:00:00Z"}`. `api` on rajapinnan versio. `expires` puuttuu, kun käyttäjä ei ole kirjautunut |
| `POST /api/login` | `{"name", "password", "code", "device", "phone"}` | `name` on sähköposti tai käyttäjätunnus. `code` on kertakoodi tai tyhjä, jos käyttäjällä ei ole sellaista. `device` (valinnainen, 40 merkkiä) nimeää laitteen kirjautumisten luettelossa, esimerkiksi `"Pixel 8"`. `phone` (valinnainen) on puhelinsovelluksessa `true`. Asettaa istunnon evästeen ja vastaa `{"expires"}` |
| `POST /api/logout` | `{}` | |
| `POST /api/invite` | `{"token", "password"}` | Käyttää kutsulinkin. Linkki on `https://HOST/#invite=TOKEN`. Vastaa `{"handle", "mustUseAuthenticator"}` |
| `POST /api/authenticator` | `{"name", "password", "code", "device"}` | Ottaa käyttöön todennussovelluksen käyttäjälle, jolla ei ole sellaista. Ilman kenttää `code` vastaus on `{"qr", "secret"}`: kuva dataosoitteena ja sama avain tekstinä. Sovelluksen ensimmäisen koodin kanssa se tallentaa avaimen ja kirjaa käyttäjän sisään kuten `/api/login`, ellei pyynnön mukana tullut saman käyttäjän kirjautumista |

- Istunto on eväste `__Host-lfmconnect`. Se kestää 12 tuntia tai 30 päivää, jos mukana on
  `"phone": true` ja käyttäjällä ei ole hallintaoikeuksia. Se säilyy ohjaussolmun
  uudelleenkäynnistyksen yli. Lähetä se jokaisessa pyynnössä, myös WebSocketin.
- Klusterin pääkäyttäjä voi lopettaa kirjautumisen milloin tahansa. WebSocket sulkeutuu
  silloin heti, ja `GET /api/session` vastaa `"signedIn": false`. Asiakasohjelman on
  silloin lopetettava ääni ja mikrofoni, unohdettava eväste, kerrottava käyttäjälle
  selvästi, että hänet on kirjattu ulos, ja oltava yhdistämättä uudelleen, ennen kuin
  käyttäjä kirjautuu sisään. Muusta syystä, esimerkiksi verkon puuttumisen vuoksi,
  epäonnistunut pyyntö ei tarkoita, että käyttäjä on kirjattu ulos.
- Pyynnön `/api/login` tila 401 tarkoittaa vääriä tietoja, 429 liian monta yritystä ja 503
  sitä, että liian moni kirjautuu sisään juuri nyt.
- Pyynnön `/api/login` tila 403, jonka mukana on `"setUpAuthenticator": true`, tarkoittaa,
  että salasana on oikein, mutta käyttäjän on ensin otettava käyttöön todennussovellus. Tee
  se pyynnöllä `/api/authenticator` tai näytä viesti, joka ohjaa käyttäjän verkkosivulle.
- `POST /api/passkey/options` ja `POST /api/passkey/login` ovat verkkosivun pääsyavaimia
  varten. Pääkäyttäjä, jolla on pääsyavain, voi kirjautua ilman sitä mutta ei voi silloin
  käyttää hallinnan pyyntöjä.
- Asiakasohjelman, joka ei ole verkkosivu, ei pidä lähettää `Origin`-otsaketta.

## Jatkuva yhteys

Avaa WebSocket osoitteessa `wss://HOST/ws`. Tila 401 tarkoittaa, että istunto on
päättynyt. Kaikki viestit ovat JSON-tekstiä, jossa on tasan yksi alla olevista kentistä.

Ohjaussolmulta:

| Kenttä | Merkitys |
| --- | --- |
| `state` | Koko nykyinen tila. Se korvaa edellisen |
| `offer` | WebRTC-tarjous (SDP), joka lähetetään kerran ensimmäisen `state`-viestin jälkeen |
| `tick` | Numero, joka lähetetään 200 ms:n välein |
| `pass` | Teksti, jolla kirjautuminen jatkuu toisessa ohjaussolmussa, katso [alempana](#useita-ohjaussolmuja). Lähetetään silloin tällöin, kun ohjaussolmuja on useita. Säilytä uusin yhtä salassa kuin eväste |
| `denied` | `{"talkgroup", "reason"}`: pyyntö hylättiin. `talkgroup` puuttuu, jos pyyntö ei koskenut puhumista |

Asiakasohjelmalta:

| Kenttä | Merkitys |
| --- | --- |
| `answer` | WebRTC-vastaus (SDP), jossa ovat kaikki ICE-ehdokkaat |
| `beat` | Uusin `tick`. Lähetä se heti jokaisen merkin jälkeen, aina |
| `ptt` | `{"talkgroup", "on", "tick"}`: paina (`on: true` ja uusin merkki) tai vapauta. Kentän `talkgroup` sijasta voi käyttää luetteloa `talkgroups` |
| `channel` | `{"radio", "channel"}`: vaihda radion kanavaa, laskettuna 1:stä alkaen |
| `language` | `"en"` tai `"fi"`: tekstien kieli tästä eteenpäin, jos käyttäjä vaihtaa sitä yhteyden aikana |
| `signOut` | `true`: lopeta kirjautuminen. Asiakasohjelmalle, joka tuli lipulla (`ticket`). Muut käyttävät pyyntöä `/api/logout` |
| `place` | Teksti: tämän päätteen sijainti tai tehtävä, esimerkiksi `"Station 2"` tai `"Shift leader"` |

Ohjaussolmu sulkee yhteyden, kun viestejä ei ole tullut 5 sekuntiin. Se sulkee sen myös,
kun käyttäjän oikeudet muuttuvat: heti, kun jotakin poistetaan, ja jos jotakin lisätään,
silloin, kun kukaan ei puhu. Yhdistä kummassakin tapauksessa uudelleen sekunnin tai kahden
kuluttua ja tarkista ensin `/api/session`.

### Tila

```json
{
  "cluster": "Example", "node": "cn1", "version": "v0.1.1", "handle": "anna", "manager": false,
  "talkgroups": [{
    "id": "f3df6defedd9", "name": "Rescue 1", "network": "RHA68", "canTalk": true,
    "talker": "boss (Alfa 1)", "mine": false, "byRadio": false, "talkLimit": 60,
    "radios": [{
      "id": "0a1b2c3d4e5f", "name": "Hilltop", "online": true,
      "receiving": false, "transmitting": true, "deviceOk": true,
      "channel": 1, "channels": 7, "canChannel": false,
      "current": {"number": 1, "name": "RHA CH3", "tacticalName": "SAR OPS 1", "rx": 68425000, "tx": 68425000},
      "channelList": [
        {"number": 1, "name": "RHA CH3", "tacticalName": "SAR OPS 1", "rx": 68425000, "tx": 68425000},
        {"number": 2, "name": "RHA CH1", "rx": 68100000}
      ]
    }],
    "terminals": [
      {"id": "7a6b5c4d3e2f", "name": "anna (Bravo 2)", "place": "Station 2", "canTalk": true, "self": true},
      {"id": "1f2e3d4c5b6a", "name": "boss (Alfa 1)", "place": "Shift leader", "canTalk": true, "talking": true}
    ]
  }]
}
```

- `node` ja `version` ovat ohjaussolmun nimi ja sen ohjelmistoversio.
- `noAuthenticator` on tosi, kun käyttäjä kirjautuu pelkällä salasanalla. Suosittele hänelle
  todennussovellusta. Muuten kenttä puuttuu.
- `downloadToken` lähetetään, kun palvelimen GitHub-avain (token) päivitysten lataamiseen on
  vaihdettava: klusterin pääkäyttäjille 7 päivää ennen aikaa `expires` ja kaikille 2 päivää
  ennen sitä. `replace` on tosi klusterin pääkäyttäjälle, jolle voi näyttää, mitä tehdä.
  Pyydä muita kertomaan pääkäyttäjälle. `expired` on epätosi kyseiseen päivään asti.
  `expires` puuttuu, jos GitHub hylkää avaimen eikä päivämäärä ole tiedossa.
- `talker` on puhujan käyttäjätunnus sekä hänen RHA68-tunnuksensa tai
  radioamatöörikutsunsa, jos hänellä on sellainen. Kenttä puuttuu, kun kukaan ei puhu.
- `mine` on tosi, kun tämä yhteys puhuu. Sama käyttäjä toisella laitteella lasketaan
  joksikuksi muuksi.
- `talkLimit` kertoo sekunteina, kuinka kauan puheenvuoro puheryhmään voi nyt kestää. Se on
  jo valmiiksi puheryhmän ja sen radioiden pienin raja. Kun `mine` on tosi, se on
  käyttäjän oman vuoron raja.
- `talkLeftMs` lähetetään vain, kun `mine` on tosi: montako millisekuntia vuorosta oli
  jäljellä, kun tila lähetettiin.
- `limitReached` on tosi, kun aikaraja päätti tämän yhteyden viimeisimmän vuoron
  puheryhmässä, seuraavaan painallukseen asti. Muun katkaisun jälkeen kenttä puuttuu.
- Radion `timedOut` on tosi, kun radio on mykistetty, koska se on vastaanottanut rajaa
  `talkLimit` pidempään. Kenttä poistuu, kun radion kanava vapautuu. Näytä puheryhmässä
  ”Radio NIMI: puheaika ylittyi”, kun siellä ei puhu kukaan. `receiving` pysyy totena ja
  `talker` puuttuu.
- Radion `current` on käytössä oleva kanava, jos ylläpitäjä on kuvannut sen. `rx` ja `tx`
  ovat hertseinä. `tx` puuttuu kanavalta, joka on vain kuunteluun ja jolla radio ei lähetä.
  Kun `channels` on 1, radio pysyy kanavalla, joka siihen on käsin valittu: näytä silloin
  `current` eikä `channel`, äläkä tarjoa valintaa.
- Kanavan `name` on sen virallinen nimi. `tacticalName` on se, miksi kanavaa tällä radiolla
  nyt kutsutaan, ja se puuttuu, jos sellaista ei ole. Näytä taktinen nimi ensin ja aina myös
  virallinen: ”SAR OPS 1 (RHA CH3)”.
- `channelList` sisältää kuvatut kanavat, jotka voi valita. Jos se on olemassa, tarjoa vain
  niitä, koska ohjaussolmu hylkää muut. Kenttä puuttuu, kun mitään ei ole kuvattu tai kortti
  ei voi vaihtaa kanavaa. Tarjoa silloin kanavia 1:stä arvoon `channels`.
- `terminals` luettelee puheryhmään nyt yhteydessä olevat päivystyspäätteet, myös
  puhelinsovellukset. `self` merkitsee tämän yhteyden. `place`, `talking` ja `self`
  puuttuvat, kun ne ovat tyhjiä tai epätosia.
- `network` on `RHA68`, `HAM` tai `TEST`. Tyyppejä voi tulla lisää.
- Tyypin `TEST` puheryhmässä voi olla papukaija, joka toistaa jokaisen puheenvuoron puolen
  sekunnin kuluttua, enintään 30 sekuntia. Se on luettelossa `terminals` tunnisteella
  `parrot` eikä vaadi asiakasohjelmalta mitään erityistä.

### Useita ohjaussolmuja

Tilan `controlNodes` luettelee klusterin ohjaussolmut, pääohjaussolmu ensimmäisenä. Kenttä
puuttuu, kun ohjaussolmuja on vain yksi.

```json
"controlNodes": [
  {"name": "cn1", "web": "https://lfmconnect.example.com", "main": true, "self": true, "online": true},
  {"name": "cn2", "web": "https://cn2.lfmconnect.example.com", "online": true}
]
```

Säilytä uusin luettelo ja käytä yhtä ohjaussolmua kerrallaan. Kun yhteys käytössä olevaan
on epäonnistunut kahdesti peräkkäin, siirry seuraavaan:

1. Lähetä sen `web`-osoitteeseen `POST /api/pass`, jossa on `{"pass": "..."}`, ilman
   evästettä. Se vastaa `{"ticket"}`.
2. Avaa `wss://HOST/ws?ticket=TICKET` 30 sekunnin kuluessa. Lippu toimii kerran.
3. Jos sekin epäonnistuu, jatka seuraavaan. Aloita viimeisen jälkeen alusta siitä
   ohjaussolmusta, jossa käyttäjä kirjautui sisään, ja käytä evästettä.

Pyynnön `/api/pass` tila 401 tarkoittaa, että tekstiä `pass` ei hyväksytä. Se toimii 24
tuntia lähettämisestään. Puhelinsovelluksen ei pidä silloin unohtaa kirjautumista, koska se
voi edelleen olla voimassa siellä, missä se tehtiin. Älä koskaan lähetä evästettä toiseen
ohjaussolmuun äläkä siirtymisen jälkeen paina puhepainiketta käyttäjän puolesta.

### Sijainti tai tehtävä

Käyttäjä kirjoittaa tämän tekstin päätteelleen, ja kaikki samoissa puheryhmissä näkevät sen.
Anna kentälle nimi ”Sijainti tai tehtävä”. Säilytä teksti laitteessa ja lähetä `place`
jokaisen uuden yhteyden jälkeen ja aina, kun käyttäjä muuttaa sitä, koska ohjaussolmu
unohtaa sen yhteyden päättyessä. Tyhjä teksti poistaa sen. Yli 40 merkin teksti katkaistaan.
Älä täytä sitä laitteen sijainnista.

## Ääni

- Tarjouksessa on yksi ääniosa mikrofonin lähettämiseen. Se on ensimmäisenä, ja sen jälkeen
  tulee yksi osa kunkin puheryhmän vastaanottoon. Vastaanotetun raidan WebRTC-virran
  tunniste on puheryhmän `id`.
- Ääni on Opusta 48 kHz:n näytteenottotaajuudella ja 20 ms:n paketteina. Lähetä monona.
- Kerää kaikki ICE-ehdokkaat ennen vastauksen lähettämistä. Ehdokkaita ei vaihdeta
  myöhemmin, eikä STUN- tai TURN-palvelinta tarvita.
- Ohjaussolmu ei välitä mikrofonista, ellei asiakasohjelma puhu. Asiakasohjelman on silti
  pidettävä mikrofoni hiljaa muulloin kuin käyttäjän puhuessa.

## Puhuminen

1. Kun käyttäjä painaa painiketta, lähetä `ptt`, jossa on `on: true` ja uusin merkki. Yli
   0,8 sekuntia vanha merkki hylätään.
2. Odota tilaa `state`, jossa puheryhmällä on `mine: true`. Soita lupaääni ja näytä, että
   käyttäjä puhuu. Jos tulee `denied`, soita estoääni.
3. Vastaa edelleen merkkeihin. Jos vastaukset loppuvat 0,7 sekunniksi, vuoro päättyy.
4. Kun käyttäjä vapauttaa painikkeen, lähetä `ptt`, jossa on `on: false`. Odota ensin noin
   120 ms, jotta viimeinen tavu ei katkea.
5. Jos `mine` muuttuu epätodeksi painikkeen ollessa pohjassa, vuoro katkaistiin. Kerro siitä
   käyttäjälle, ja jos `limitReached` osoittaa ajan loppuneen, kerro sekin. Käyttäjän on
   vapautettava painike ja painettava uudelleen. Älä paina hänen puolestaan.

### Aikaraja ja lukittuva painike

Ohjaussolmu päättää jokaisen vuoron sen aikarajaan. Laske aikaa alaspäin arvosta
`talkLeftMs` laitteen omalla kellolla, näytä jäljellä oleva aika ja varoita kahdella
lyhyellä äänellä (660 Hz, 80 ms, 80 ms:n välein) 10 sekuntia ennen loppua tai, jos raja on
alle 30 sekuntia, kun siitä on jäljellä kolmasosa. Kun puhutaan moneen puheryhmään, kaikilla
vuoroilla on sama raja.

Asiakasohjelma voi tarjota lukittuvaa painiketta: yksi painallus aloittaa puheen ja seuraava
lopettaa sen. Se on pois päältä, kunnes käyttäjä ottaa sen käyttöön. Viesteissä mikään ei
muutu: asiakasohjelma lähettää toisella painalluksella `on: false` ja vastaa siihen asti
merkkeihin. Lukitun puheenvuoron on päätyttävä, kun sovellus tai sivu ei enää ole näkyvissä.
Jätä painallukset huomiotta 1 sekunnin ajan katkaisun jälkeen, koska lopettamista tarkoittanut
käyttäjä aloittaisi muuten uuden vuoron.

### Useita puheryhmiä yhtä aikaa

Käyttäjä voi puhua yhdellä painalluksella useaan puheryhmään, myös eri verkkotyyppeihin.
Luettele ne kaikki kentässä `talkgroups`. Kukin on oma vuoronsa:

- Ohjaussolmu lähettää viestin `denied` jokaisesta puheryhmästä, johon käyttäjä ei nyt voi
  puhua. Puhe menee muihin. Näytä, mihin se ei mene.
- Yksi vuoro voi katketa muiden jatkuessa.
- Vapautus päättää ne kaikki.

Ohjaussolmu lähettää niihin vain mikrofonin äänen eikä koskaan välitä ääntä puheryhmästä
toiseen. Asiakasohjelman on hoidettava oma osansa: älä toista vastaanotettua ääntä, kun
käyttäjä puhuu useaan puheryhmään. Muuten mikrofoni voisi viedä yhden verkon ääntä toiseen.

Säännöt, joita jokaisen asiakasohjelman on noudatettava:

- Vapauta, kun sovellus menettää painikkeen, esimerkiksi kun tulee puhelu, kuulokemikrofoni
  irtoaa tai näkymä vaihtuu.
- Jos merkkiä ei ole tullut 1,5 sekuntiin, lopeta puhe ja näytä, että yhteydessä on ongelma.
- Älä koskaan näytä käyttäjää puhuvana ilman arvoa `mine: true`.
- Kun käyttäjä menettää puheryhmän, jossa hän puhuu, koska se poistettiin tai hänen
  oikeutensa muuttuivat, älä koskaan valitse hänelle toista. Toista muita edelleen, äläkä
  anna puhua, ennen kuin käyttäjä on valinnut puheryhmän.
