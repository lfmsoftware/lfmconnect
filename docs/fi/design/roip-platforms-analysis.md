[English](../../design/roip-platforms-analysis.md) | **Suomi**

# LFMconnect: avoimen lähdekoodin RoIP-alustat – rakentaako itse vai käyttääkö valmista?

Versio 0.3 · 22.12.2026 · Kauto Huopio OH2LFM

© 2026 Kauto Huopio OH2LFM. Lisenssi: GNU General Public License, versio 2 tai uudempi (GPL-2.0-or-later).

*Suomennos englanninkielisen asiakirjan versiosta 0.3. Englanninkielinen asiakirja on ensisijainen.*

## Yhteenveto

Ytimen rakentaminen puhtaalta pöydältä on oikea ratkaisu. Mikään nykyinen avoimen lähdekoodin RoIP-alusta (radio over IP, radioliikenne IP-verkon yli) ei täytä kuin enintään noin puolet vaatimuksista, ja puuttuva puolikas on juuri se vaikea osa: käyttäjäkohtaiset oikeudet, verkkotyyppien erottaminen toisistaan, päivystäjän käyttöliittymä muille kuin tekniikan ammattilaisille ja ohjaussolmut, joista jokainen toimii myös yksin.

Vakiintuneet alustat ovat vahvoja **radion päässä**: kohinasalvan käsittelyssä, toistinlogiikassa, DTMF:ssä sekä simpleksi- ja dupleksiliikenteen ajoituksissa. Mikään niiden ohjelmistoissa ei estä käyttöä RHA68-verkossa. Rajoitukset ovat niiden rakenteessa ja lisensseissä: ne olettavat käyttäjien olevan radioamatöörejä, luottavat solmuihin eivätkä käyttäjiin, rakentuvat yhden keskuksen ympärille ja perustuvat vanhempaan koodiin. Ne ovat GPL-lisensoituja kuten LFMconnect, joten niiden koodia voi tutkia ja GPL-versioiden sopiessa yhteen myös käyttää uudelleen.

**Suositus:** rakennetaan ohjaus, ääniydin, oikeudet ja käyttöliittymät alusta asti nykyaikaisista osista (WebRTC, Opus, kontit). Radion päässä käytetään SvxLinkin koodia siltä osin kuin se sopii (GPL-2.0-or-later, yhteensopiva LFMconnectin GPL:n kanssa) ja AllStarLinkiä esikuvana (pelkkä GPL-2.0; koska LFMconnect on GPL-2.0-or-later, koodit voisi yhdistää, mutta vasta kun asiasta on kysytty, sillä lopputulosta saa levittää vain GPLv2:n ehdoin).

## Vertaillut alustat

Taulukossa jokaista alustaa verrataan tämän hankkeen päävaatimuksiin. Merkintä (varmistettava) tarkoittaa, että lisenssi- tai ohjelmointikielitieto perustuu yleistietoon eikä sitä ole tarkistettu hankkeen omilta sivuilta.

| Alusta | Mikä se on | Lisenssi | Puheryhmät | Dupleksitoistimet | Käyttäjäkohtaiset oikeudet | Päivystäjän verkkokäyttöliittymä | Itsenäinen, varmennettu ydin |
|---|---|---|---|---|---|---|---|
| [SvxLink](https://github.com/sm0svx/svxlink) ja SvxReflector | C++:lla tehty puhepalvelujärjestelmä: simpleksi- ja toistinlogiikka solmussa, keskitetty reflektori reitittää puheryhmät | GPL-2.0-or-later (tarkistettu) | Kyllä, numeroidut puheryhmät reflektorissa | Kyllä, kypsä toistinlogiikka | Ei; solmut tunnistautuvat, käyttäjät eivät | Ei; Qtel on EchoLink-työpöytäohjelma, ja muiden tekemät valvontasivut näyttävät vain tilan | Ei; yksi reflektori on yksi keskus |
| [AllStarLink 3](https://github.com/AllStarLink/ASL3) (app_rpt Asteriskin päällä) | Asteriskin päälle rakennettu toistinohjain ja linkitysjärjestelmä; kypsät ajurit USB-liitännöille | Pelkkä GPL-2.0 (app_rpt ja Asterisk, tarkistettu) | Ei; solmut linkitetään toisiin solmuihin tai keskuksiin | Kyllä, sen keskeinen vahvuus | Ei; solmutason pääsy ja DTMF-koodit | Tila- ja solmunohjaussivut (Allmon3), ei päivystyspöytää | Ei; solmuja ja keskuksia, julkinen verkko riippuu keskitetystä solmurekisteristä |
| Mumble-palvelin ja [talkkonnect](https://www.github.com/talkkonnect) | Yleinen puhekeskustelu (Opus, kanavat, pääsylistat) sekä käyttöliittymätön Go-ohjelma, joka toimii radioyhdyskäytävänä | Mumble BSD-3 (varmistettava); talkkonnect MPL-2.0 | Kanavat toimivat puheryhmien tapaan | Ei radiologiikkaa: ei kohinahännän käsittelyä, jälkipitoa eikä puhevuorojen hallintaa | Kyllä, kanavien pääsylistat ja varmenteet | Ei; Mumble-ohjelmat tietokoneelle ja puhelimeen | Ei; yksi palvelin verkkoa kohti |
| OpenRepeater | Verkkopohjainen hallintasivusto, jolla määritetään SvxLink Raspberry Pi:llä | GPL (varmistettava) | SvxLinkin kautta | SvxLinkin kautta | Vain ylläpitäjän kirjautuminen | Hallintasivut, ei päivystystä | Ei |
| DVSwitch | Yhdistää digitaalisia radioamatööritekniikoita (DMR, D-STAR, YSF, P25, NXDN) | Useita avoimia lisenssejä (varmistettava) | Käyttää digitaalisten verkkojen puheryhmiä | Ei koske | Ei | Ei | Ei |
| EchoLink, FRN, Zello | Suosittuja RoIP-palveluja | Suljettu | Vaihtelee | Vaihtelee | Vaihtelee | Vaihtelee | Ei |

**Miten taulukkoa luetaan:** jokainen avoin alusta kattaa joko radion tai käyttäjän puolen, ei koskaan molempia. Yksikään ei tarjoa päivystyspöytää, verkkotyyppien erottelua tai ydintä, jossa jokainen solmu voi toimia yksin.

## Rajoitukset muissa kuin radioamatööriverkoissa, kuten RHA68:ssa

Mikään avoimista alustoista ei teknisesti estä RHA68-radion käyttöä. USB-liitännällä kytketty CM360 toimii SvxLinkin tai AllStarLinkin kanssa aivan kuten radioamatööriradio. Rajoitukset ovat alustojen oletuksissa.

| Rajoitus | Missä se näkyy | Miksi sillä on merkitystä RHA68:ssa |
|---|---|---|
| Tehty luvan saaneille radioamatööreille | Kutsumerkkiin perustuvat solmutunnukset, sähkötys- tai puhetunnistukset, julkiset verkot (AllStarLink, EchoLink), jotka vaativat tarkistetun radioamatööriluvan | Yksityisessä käytössä tämän voi välttää: AllStarLinkin [yksityiset solmut](https://allstarlink.github.io/adv-topics/privatenodes) toimivat ilman julkista verkkoa. Radioamatöörikäytön oletukset on silti kytkettävä pois kaikkialta |
| Solmuihin luotetaan, käyttäjiä ei mallinneta | Pääsy annetaan solmulle tai DTMF-koodilla, ei nimetylle henkilölle | Käyttäjä- ja puheryhmäkohtaiset oikeudet kuunnella, puhua, vaihtaa kanavaa ja toistaa tallenteita pitäisi rakentaa päälle |
| Verkkotyyppejä ei tunneta | Mikä tahansa solmu voi linkittyä mihin tahansa solmuun | Se, ettei radioamatööriliikenne pääse RHA68-radioon, olisi käsin tehtyjen asetusten eikä järjestelmän varassa |
| Yksi keskus | Yksi SvxReflector, yksi Mumble-palvelin tai yksi AllStarLink-keskus verkkoa kohti | Ristiriidassa sen säännön kanssa, että jokaisen ohjaussolmun on toimittava myös yksin |
| Ei päivystyspöytää | Käyttöliittymät on tehty teknikoille: asetustiedostoja, DTMF:ää ja tilasivuja | Vapaaehtoiset päivystäjät tarvitsevat yksinkertaisen verkkosivun, jossa on puhepainike |
| Ei kanavanvaihtoa | Alustat kytkevät ääntä, eivät radion kanavia | CM360:n kanavanvalinta lisälaiteliittimen kautta on joka tapauksessa itse tehtävä ominaisuus |
| GPL-versiot eivät täsmää | SvxLink ja AllStarLink (varmistettava) | SvxLinkin koodia voi käyttää GPLv3-hankkeessa. AllStarLinkin ja Asteriskin koodin (pelkkä GPL-2.0) voi yhdistää, koska LFMconnect on GPL-2.0-or-later, mutta yhdistettyä ohjelmaa saa levittää vain GPLv2:n ehdoin, joten hankkeessa kysytään ensin |
| Vanhempi koodi | Asteriskin C-kieliset kanava-ajurit, SvxLinkin TCL-tapahtumaskriptit | Vaikeampi koventaa, testata ja päivittää etänä kuin pieni, nykyaikainen solmuohjelma |

## Mitä käytetään uudelleen ja mitä rakennetaan itse

Itse rakennetaan se, missä hanke eroaa muista. Muualla käytetään koeteltuja osia, joiden lisenssi sallii sen.

| Alue | Tapa | Perustelu |
|---|---|---|
| Ohjaus, oikeudet, verkkotyyppien erottelu | Rakennetaan | Millään alustalla ei ole näitä, ja ne ovat hankkeen ydin |
| Ääniydin (puheryhmän mikseri, mix-minus, puhevuorojen hallinta) | Rakennetaan sallivasti lisensoitujen mediakirjastojen päälle (esimerkiksi Pion tai LiveKit WebRTC:hen ja libopus äänelle) | Verkkotyypit ja oikeudet on valvottava mikserin sisällä |
| Päivystäjän verkkokäyttöliittymä ja myöhemmin mobiilisovellukset | Rakennetaan WebRTC:llä | Muille kuin tekniikan ammattilaisille ei ole mitään käyttökelpoista valmista |
| Radion pään logiikka (COS-signaalin värähtelyn suodatus, kohinahännän leikkaus, jälkipito, lähetysaikaraja, DTMF-tulkinta, CTCSS-suodatus) | Rakennetaan; SvxLinkin koodia käytetään siltä osin kuin se sopii, ja AllStarLink on esikuvana | Vuosikymmenten kenttäkokemus; lisenssien yhteensopivuus ratkaisee, mitä voi kopioida suoraan |
| USB-radioliitäntöjen tuki | Linuxin tavallinen äänituki sekä CM108/CM119-piirin HID GPIO PTT:lle ja COS:lle | Samat liitännät kuin AllStarLinkissä, dokumentoituja ja helposti saatavia |
| Solmun käyttöjärjestelmä ja päivitykset | Käytetään valmista (RAUC tai Mender, muuttumaton levykuva) | Ratkaistu ongelma |
| Yhteydet radioamatööriverkkoihin | Myöhemmin valinnaisena, erillisenä yhdyskäytävänä (esimerkiksi SvxReflectoriin), vain HAM-tyypin puheryhmissä | Pitää radioamatööriliikenteen erillään RHA68-verkoista |

**Puhtaalta pöydältä aloittamisen hinta.** Suurin osa piilevistä vaikeuksista on radion päässä: äänitasojen, kohinasalvan ajoituksen ja toistimen käytöksen saaminen kohdalleen vaatii kenttäkokeita. Riski pysyy pienenä, kun prototyyppivaiheeseen varataan muutama viikko koepöytä- ja kenttäkokeita CM360:llä ja kun luetaan, miten SvxLink ja AllStarLink ratkaisevat samat ongelmat.

## Lähteet

- [SvxLink-hanke GitHubissa](https://github.com/sm0svx/svxlink) ja sen [julkaisut](https://github.com/sm0svx/svxlink/releases)

- [AllStarLink 3 GitHubissa](https://github.com/AllStarLink/ASL3)

- [AllStarLink: yksityiset solmut](https://allstarlink.github.io/adv-topics/privatenodes)

- [AllStarLink: radion kytkentä ja USB-liitännät](https://allstarlink.github.io/adv-topics/radio-connections)

- [talkkonnect GitHubissa](https://www.github.com/talkkonnect)

Taulukoiden merkintä ”varmistettava” tarkoittaa, että lisenssitieto perustuu yleistietoon. Tarkista se hankkeen omasta lisenssitiedostosta ennen kuin luotat siihen.
