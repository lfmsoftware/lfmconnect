[English](../../README.md) | **Suomi**

# LFMconnectin asiakirjat suomeksi

Englanninkieliset asiakirjat ovat ensisijaisia. Jos suomennos ja englanninkielinen
teksti eroavat, englanninkielinen on oikea.

| Asiakirja | Versio | A4-asiakirja | Alkuperäinen |
| --- | --- | --- | --- |
| [Päivystäjän ohje](guides/dispatcher.md) | 0.33 | [PDF](<guides/pdf/LFMconnect päivystäjän ohje v0.33.pdf>) | [Englanniksi](../guides/dispatcher.md) |
| [Puheryhmän ylläpitäjän ohje](guides/talkgroup-admin.md) | 0.9 | [PDF](<guides/pdf/LFMconnect puheryhmän ylläpitäjän ohje v0.9.pdf>) | [Englanniksi](../guides/talkgroup-admin.md) |
| [Klusterin pääkäyttäjän ohje](guides/cluster-manager.md) | 0.22 | [PDF](<guides/pdf/LFMconnect klusterin pääkäyttäjän ohje v0.22.pdf>) | [Englanniksi](../guides/cluster-manager.md) |
| [Ohjaussolmun ylläpitäjän ohje](guides/control-node-admin.md) | 0.27 | [PDF](<guides/pdf/LFMconnect ohjaussolmun ylläpitäjän ohje v0.27.pdf>) | [Englanniksi](../guides/control-node-admin.md) |
| [Ohjaussolmun asentaminen](guides/installing-control-node.md) | 0.2 | [PDF](<guides/pdf/LFMconnectin ohjaussolmun asentaminen v0.2.pdf>) | [Englanniksi](../guides/installing-control-node.md) |
| [Radiosolmujen ylläpitäjän ohje](guides/radio-node-admin.md) | 0.19 | [PDF](<guides/pdf/LFMconnect radiosolmujen ylläpitäjän ohje v0.19.pdf>) | [Englanniksi](../guides/radio-node-admin.md) |
| [Ensimmäinen koe oikealla radiolla](first-radio-test.md) | 0.4 | [PDF](<guides/pdf/LFMconnect ensimmäinen koe oikealla radiolla v0.4.pdf>) | [Englanniksi](../first-radio-test.md) |
| [Tekninen käsikirja](manual/technical-manual.md) | 0.35 | [PDF](<manual/pdf/LFMconnect tekninen käsikirja v0.35.pdf>) | [Englanniksi](../manual/technical-manual.md) |
| [Yleissuunnitelma (luonnos)](design/concept-plan.md) | 0.34 | [PDF](<design/pdf/LFMconnect yleissuunnitelma v0.34.pdf>) | [Englanniksi](../design/concept-plan.md) |
| [Avoimen lähdekoodin RoIP-alustat](design/roip-platforms-analysis.md) | 0.3 | [PDF](<design/pdf/LFMconnect avoimen lähdekoodin RoIP-alustat v0.3.pdf>) | [Englanniksi](../design/roip-platforms-analysis.md) |
| [Radioliitännän vaihtoehdot](design/radio-interface-considerations.md) | 0.10 | [PDF](<design/pdf/LFMconnect radioliitännän vaihtoehdot v0.10.pdf>) | [Englanniksi](../design/radio-interface-considerations.md) |
| [Radiosolmun tietokoneen valinta](design/radio-node-computer-considerations.md) | 0.3 | [PDF](<design/pdf/LFMconnect radiosolmun tietokoneen valinta v0.3.pdf>) | [Englanniksi](../design/radio-node-computer-considerations.md) |
| [ESP32-S3-radiosolmun toteutettavuusselvitys](design/esp32-s3-feasibility-study.md) | 0.1b | [PDF](<design/pdf/LFMconnect ESP32-S3-radiosolmun toteutettavuusselvitys v0.1b.pdf>) | [Englanniksi](../design/esp32-s3-feasibility-study.md) |
| [Ohjaussolmun koventaminen](design/control-node-hardening.md) | 0.2 | [PDF](<design/pdf/LFMconnect ohjaussolmun koventaminen v0.2.pdf>) | [Englanniksi](../design/control-node-hardening.md) |

Muut sivut, joilla ei ole versionumeroa:
[projektin etusivu](../../README.fi.md),
[testiympäristö](test-setup.md),
[asiakasrajapinta](client-interface.md),
[riippuvuudet ja lisenssit](dependencies.md),
[kehittämiseen osallistuminen](../../CONTRIBUTING.fi.md),
[tietoturvaongelmasta ilmoittaminen](../../SECURITY.fi.md),
[ohjaussolmun asennus](../../deploy/control/README.fi.md),
[radiosolmun asennus](../../deploy/node/README.fi.md),
[radiosolmun levykuvat](../../deploy/node/image/README.fi.md),
[Android-sovellus](../../android/README.fi.md) ja
[radiosolmu ESP32-S3:lla](../../firmware/esp32-s3/README.fi.md).

Suomenkieliset termit ovat [termiluettelossa](../finnish-terms.md).

## Versiot

- Suomenkielisellä asiakirjalla on sama versionumero kuin englanninkielisellä, josta se on
  suomennettu. Jos englanninkielinen on uudempi, suomennos on siltä osin jäljessä.
- Jos vain suomennosta korjataan, numeron perään tulee kirjain, esimerkiksi 0.23b.
- Sivuilla, joilla ei ole versionumeroa, on päivä, jonka tilannetta ne vastaavat.

## Maintaining these pages

This part is in English, for everyone who changes the documents.

- **English is the master.** Change the English document first. The Finnish one may
  follow in a later pull request, so an English change never has to wait for it.
- **`python3 docs/fi/tools/check.py`** lists the Finnish documents that are behind, and
  compares the headings, tables, lists, commands and links of the others with the
  English ones.
- **`python3 docs/fi/tools/pdf.py`** makes the PDFs of all documents that have a new
  version. It needs pandoc, and Playwright for Node.js with Chromium.
- **`docs/fi/tools/pictures/`** makes the diagrams, and the screenshots of the web page
  from a real control node with simulated radios. The pictures of the Android app are
  taken by hand on an emulator, with the same example names.
- Button names come from `internal/control/web/fi.js` and
  `android/app/src/main/res/values-fi/strings.xml`. If one changes there, change it here.
