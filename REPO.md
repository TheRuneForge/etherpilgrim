# REPO.md

Fakta, struktur och lokala kommandon för repositoryt. Agentregler finns i `AGENTS.md`.

## Om repositoryt

etherpilgrim är en liten L2TP-klient i Go, paketerad i en Ubuntu-baserad Docker-container. Den tidiga implementationen använder xl2tpd och PPP för vanlig L2TP; L2TP/IPsec ingår inte.

- Språk: Go.
- Modul: `github.com/TheRuneForge/etherpilgrim`.
- Go-version enligt `go.mod`: 1.26.
- Standardbranch: `main`.
- Containerbygge och körning: `Dockerfile` och `compose.yaml`.

## Struktur

| Sökväg | Innehåll |
|---|---|
| `cmd/etherpilgrim/main.go` | Klientens kommandon och implementation. |
| `cmd/etherpilgrim/main_test.go` | Go-tester. |
| `go.mod` | Go-modul och verktygsversion. |
| `Dockerfile` | Ubuntu-baserat containerbygge med APT-paket. |
| `compose.yaml` | Container, miljövariabler, capabilities och healthcheck. |
| `.github/workflows/` | Dependabot-auto-merge och Actions Lock. |
| `README.md`, `SECURITY.md`, `LICENSE` | Projektdokumentation, säkerhetsrapportering och licens. |

## Lokala kontroller

Kör från repositoryts rot:

```sh
test -z "$(gofmt -l .)"
go test ./...
go test -race ./...
go vet ./...
go build ./cmd/etherpilgrim
docker compose config --quiet
docker build -t etherpilgrim:local .
```

Bygg- och Compose-kontrollerna kräver Docker eller kompatibel container-runtime. Go-testerna kräver inte att tunneln ansluts till en riktig L2TP-server.

## Konfiguration och säkerhet

- Lägg anslutningsuppgifter i en lokal `.env` bredvid `compose.yaml`. Filen ska inte checkas in.
- Compose kräver `L2TP_SERVER`, `L2TP_USERNAME` och `L2TP_PASSWORD`.
- Containern använder `NET_ADMIN` och `/dev/ppp` för att konfigurera PPP och installera nftables-baserad kill switch. Ge inte ytterligare behörigheter utan ett konkret behov.
- `KILLSWITCH_ENABLED` är `true` som standard. När den är aktiv krävs en numerisk IPv4-adress i `L2TP_SERVER`; DNS är blockerat tills tunneln är uppe.
- Healthcheck använder klientens `healthcheck`-kommando. Port 8080 exponeras inte av exempelkonfigurationen.
- Projektet ändrar inte automatiskt värdsystemets routes eller brandväggsregler.
