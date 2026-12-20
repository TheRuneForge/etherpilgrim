FROM golang:1.27-alpine AS build

WORKDIR /src
COPY go.mod ./
COPY cmd ./cmd
RUN CGO_ENABLED=0 GOOS=linux go build -trimpath -ldflags="-s -w" -o /out/etherpilgrim ./cmd/etherpilgrim

FROM alpine:3.25

RUN apk add --no-cache ca-certificates iproute2 nftables ppp xl2tpd && mkdir -p /etc/xl2tpd /etc/ppp /run/xl2tpd

COPY --from=build /out/etherpilgrim /usr/local/bin/etherpilgrim

ENV HEALTH_ADDR=:8080
EXPOSE 8080
STOPSIGNAL SIGTERM

ENTRYPOINT ["/usr/local/bin/etherpilgrim"]
