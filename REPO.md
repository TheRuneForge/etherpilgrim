# REPO.md

Fakta, struktur och lokala kommandon för repositoryt. Agentregler finns i
AGENTS.md.

## Om repositoryt

etherpilgrim är en liten L2TP-klient i Go, paketerad i en Docker-container.
Klienten använder xl2tpd och PPP för vanlig L2TP. L2TP/IPsec ingår inte.

- Språk: Go.
- Modul och Go-version: enligt go.mod.
- Standardbranch: main.
- Containerbygge och körning: Dockerfile och compose.yaml.

## Struktur

| Sökväg | Innehåll |
| --- | --- |
| cmd/etherpilgrim/main.go | Konfiguration, klientstart, rutter, nftables-regler och hälsokontroll. |
| cmd/etherpilgrim/main_test.go | Enhets- och konfigurationstester. |
| go.mod | Go-modul och språkversion. |
| Dockerfile | Alpine-baserat Go-byggsteg och Ubuntu 26.04-runtime med APT-paket. |
| compose.yaml | Container, miljövariabler, capabilities, PPP-enhet och hälsokontroll. |
| .github/workflows/ | Repositoryts GitHub Actions-workflows. |
| README.md, SECURITY.md, LICENSE | Projektdokumentation, säkerhetsrapportering och licens. |

## Lokala kontroller

Kör från repositoryts rot:

```sh
test -z "$(gofmt -l .)"
go test -count=1 ./...
go test -race -count=1 ./...
go vet ./...
go build ./cmd/etherpilgrim
docker compose config --quiet
docker build --tag etherpilgrim:local .
```

Go-kontrollerna kräver ingen aktiv L2TP-server. Compose-kontrollen kräver
Docker Compose v2 och att obligatoriska miljövariabler är tillgängliga.
Containerbygget kräver åtkomst till de basimages och paketkällor som
Dockerfile anger.

## Konfiguration och säkerhet

- Lägg anslutningsuppgifter i en lokal .env bredvid compose.yaml.
  Filen ska inte checkas in.
- Compose kräver L2TP_SERVER, L2TP_USERNAME och L2TP_PASSWORD.
- KILLSWITCH_ENABLED är true som standard. När skyddet är aktivt
  krävs en numerisk IPv4-adress i L2TP_SERVER.
- Containern använder NET_ADMIN och /dev/ppp för PPP och nftables.
  Ge inte ytterligare behörigheter utan ett konkret behov.
- Healthcheck använder klientens healthcheck-kommando. Port 8080
  exponeras inte av exempelkonfigurationen.
- Projektet ändrar inte värdsystemets rutter eller brandväggsregler.
