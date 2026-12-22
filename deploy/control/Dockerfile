# SPDX-FileCopyrightText: © 2026 Kauto Huopio OH2LFM
# SPDX-License-Identifier: GPL-2.0-or-later
#
# The control node as a container. Build it from the top folder:
#   docker build -f deploy/control/Dockerfile -t lfm-control .
FROM --platform=$BUILDPLATFORM golang:1.27-trixie AS build
WORKDIR /src
COPY go.mod go.sum ./
RUN go mod download
COPY . .
ARG TARGETOS TARGETARCH VERSION=dev
RUN CGO_ENABLED=0 GOOS=$TARGETOS GOARCH=$TARGETARCH go build -trimpath \
    -ldflags "-s -w -X github.com/lfmsoftware/lfmconnect/internal/version.Version=$VERSION" \
    -o /lfm-control ./cmd/lfm-control && \
    GOOS=$TARGETOS GOARCH=$TARGETARCH deploy/licences.sh ./cmd/lfm-control >/licences.txt

# Nothing but the program, the licences and the public CA list, which it needs to
# reach Let's Encrypt.
FROM scratch
LABEL org.opencontainers.image.licenses="GPL-2.0-or-later"
COPY LICENSE /LICENSE
COPY --from=build /licences.txt /licences/libraries.txt
COPY --from=build /usr/share/doc/ca-certificates/copyright /licences/ca-certificates.txt
COPY --from=build /etc/ssl/certs/ca-certificates.crt /etc/ssl/certs/
# Updates for radio nodes, if the release has them. Their signatures are checked
# by the nodes.
COPY deploy/control/node-updates/ /node-updates/
# The server's own commands, for servers that were installed with older ones.
COPY deploy/control/server/ /server/
COPY --from=build /lfm-control /lfm-control
USER 10001:10001
ENV LFM_DATA=/data LFM_NODE_UPDATES=/node-updates
ENTRYPOINT ["/lfm-control"]
