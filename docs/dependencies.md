# Dependencies and licences

Every direct dependency that ends up in our programs, with its licence. The
rules are in [CONTRIBUTING.md](../CONTRIBUTING.md#dependencies-and-licences).

| Dependency | Used for | Licence |
| --- | --- | --- |
| Go standard library | Everything | BSD-3-Clause |
| github.com/pion/webrtc, ice, rtp | Browser audio | MIT |
| github.com/pion/opus | Opus encoding and decoding in the radio node | MIT |
| github.com/coder/websocket | Links to browsers and radio nodes | ISC |
| go.etcd.io/bbolt | Database file | MIT |
| golang.org/x/crypto | Password hashing and Let's Encrypt certificates | BSD-3-Clause |
| rsc.io/qr | QR codes | BSD-3-Clause |

The packages that these bring along are MIT or BSD too. Checked on 22 December
2026, for everything that is compiled into the two programs.

## Logo

The letters in the logo are outlines from the typeface Inter (SIL Open Font
License). No font file is included.

## Development tools

These run during development and are not part of our programs, so their licences
do not limit ours: golangci-lint, govulncheck, GitHub Actions.
