FROM ubuntu:26.04 AS build

RUN apt-get update && DEBIAN_FRONTEND=noninteractive apt-get install -y --no-install-recommends ca-certificates 'golang-1.26-go=1.26.*' && rm -rf /var/lib/apt/lists/*

ENV PATH="/usr/lib/go-1.26/bin:${PATH}" GOTOOLCHAIN=local

WORKDIR /src
COPY go.mod ./
COPY cmd ./cmd
RUN CGO_ENABLED=0 GOOS=linux go build -trimpath -ldflags="-s -w" -o /out/etherpilgrim ./cmd/etherpilgrim

FROM ubuntu:26.04

RUN apt-get update && DEBIAN_FRONTEND=noninteractive apt-get install -y --no-install-recommends ca-certificates 'xl2tpd=1.3.*' 'ppp=2.5.*' 'iproute2=6.19.*' 'nftables=1.1.*' && rm -rf /var/lib/apt/lists/* && mkdir -p /etc/xl2tpd /etc/ppp /run/xl2tpd

COPY --from=build /out/etherpilgrim /usr/local/bin/etherpilgrim

ENV HEALTH_ADDR=:8080
EXPOSE 8080
STOPSIGNAL SIGTERM

ENTRYPOINT ["/usr/local/bin/etherpilgrim"]
