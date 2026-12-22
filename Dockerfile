# Slutsteget kör som root av nödvändighet (PPP, rutter och nftables).
# hadolint global ignore=DL3002
FROM golang:1.26-alpine@sha256:4d2cf55d41880773be5cf6ad35fbdd53d3555d44e476a7892594482eac973bbe AS build

WORKDIR /src
COPY go.mod ./
COPY cmd ./cmd
RUN CGO_ENABLED=0 GOOS=linux go build -trimpath -ldflags="-s -w" -o /out/etherpilgrim ./cmd/etherpilgrim

FROM alpine:3.25@sha256:deacde40308b959536d03736c06b3d40e090189155a25fe244ec5c606cf9dc2e

# Basimagen uppgraderas för att få säkerhetsrättningar. Paketversioner låses
# inte, eftersom Alpine tar bort gamla versioner ur sina paketkällor.
# hadolint ignore=DL3018
RUN apk upgrade --no-cache && apk add --no-cache ca-certificates iproute2 nftables ppp xl2tpd && mkdir -p /etc/xl2tpd /etc/ppp /run/xl2tpd # nosemgrep

COPY --from=build /out/etherpilgrim /usr/local/bin/etherpilgrim

STOPSIGNAL SIGTERM

HEALTHCHECK --interval=30s --timeout=5s --start-period=20s --retries=3 \
    CMD ["/usr/local/bin/etherpilgrim", "healthcheck"]

# Klienten måste köra som root för PPP, rutter och nftables.
#trivy:ignore:DS-0002
USER 0:0
ENTRYPOINT ["/usr/local/bin/etherpilgrim"]
