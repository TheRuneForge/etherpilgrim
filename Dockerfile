FROM golang:1.26-alpine AS build

WORKDIR /src
COPY go.mod ./
COPY cmd ./cmd
RUN CGO_ENABLED=0 GOOS=linux go build -trimpath -ldflags="-s -w" -o /out/etherpilgrim ./cmd/etherpilgrim

FROM ubuntu:26.04

RUN apt-get update \
    && DEBIAN_FRONTEND=noninteractive apt-get install -y --no-install-recommends xl2tpd ppp iproute2 nftables ca-certificates \
    && rm -rf /var/lib/apt/lists/* \
    && mkdir -p /etc/xl2tpd /etc/ppp /run/xl2tpd

COPY --from=build /out/etherpilgrim /usr/local/bin/etherpilgrim

ENV HEALTH_ADDR=:8080
EXPOSE 8080
STOPSIGNAL SIGTERM

ENTRYPOINT ["/usr/local/bin/etherpilgrim"]
