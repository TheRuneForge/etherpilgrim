# REPO.md

Fakta, struktur och lokala kommandon för repositoryt. Agentregler finns i `AGENTS.md` och läggs inte till eller åsidosätts här.

## Om repositoryt

etherpilgrim är en liten L2TP-klient i Go, paketerad i en Docker-container. Klienten använder xl2tpd och PPP för vanlig L2TP. L2TP/IPsec ingår inte.

- Språk: Go enligt `go.mod` (Go 1.26). Inga beroenden utöver standardbiblioteket.
- Containerbygget använder `golang:1.26-alpine` och `alpine:3.25`.
- Standardbranch: `main`.

## Struktur

| Sökväg | Innehåll |
|---|---|
| `cmd/etherpilgrim/main.go` | Konfiguration, klientstart, rutter, nftables-regler och hälsokontroll. |
| `cmd/etherpilgrim/main_test.go` | Enhets- och konfigurationstester. |
| `go.mod` | Go-modul och språkversion. |
| `Dockerfile`, `.dockerignore` | Alpine-baserat Go-byggsteg, Alpine 3.25-runtime med APK-paket och byggkontext. |
| `compose.yaml` | Container, miljövariabler, capabilities, PPP-enhet och hälsokontroll. |
| `renovate.json` | Renovate-konfiguration för beroendeuppdateringar. |
| `.github/workflows/` | Tester och bygge (`test.yml`), release-please, Dependabot-automerge och `actions.lock`. |
| `README.md`, `SECURITY.md`, `LICENSE` | Projektdokumentation, säkerhetsrapportering och licens. |

## Lokala kontroller

`test.yml` kör format, vet, tester med race detector, Compose-kontroll och containerbygge på PR:er mot `main`, även när de markeras redo för granskning. Lokalt körs kontrollerna från repositoryts rot:

```sh
test -z "$(gofmt -l .)"
go test -count=1 ./...
go test -race -count=1 ./...
go vet ./...
go build ./cmd/etherpilgrim
docker compose config --quiet
docker build --tag etherpilgrim:local .
```

Go-kontrollerna kräver ingen aktiv L2TP-server. Compose-kontrollen kräver Docker Compose v2 och att obligatoriska miljövariabler är tillgängliga. Containerbygget kräver åtkomst till de basimages och paketkällor som `Dockerfile` anger.

### Skannrar

Repositoryt definierar inga workflows för säkerhets-, beroende- eller hemlighetsskanning. Skanning som körs på GitHub är inställningar utanför repositoryt och beskrivs inte här.

## Verktygskedja

CI installerar Go enligt `go.mod`. Lokalt krävs Go 1.26 och Docker med Compose v2.

Ubuntu 26.04 LTS egna paketkällor ska räcka för att köra och utveckla projektet (`golang-go`, `docker.io`, `docker-compose-v2`, `docker-buildx`). LTS går före senaste version, så Renovate och Dependabot håller Go under 1.27.

## Konfiguration och säkerhet

- Lägg anslutningsuppgifter i en lokal `.env` bredvid `compose.yaml`. Filen är ignorerad av Git och ska inte checkas in.
- Compose kräver `L2TP_SERVER`, `L2TP_USERNAME` och `L2TP_PASSWORD`.
- `KILLSWITCH_ENABLED` är `true` som standard. När skyddet är aktivt krävs en numerisk IPv4-adress i `L2TP_SERVER`.
- Containern använder `NET_ADMIN` och `/dev/ppp` för PPP och nftables och släpper övriga capabilities. Ge inte ytterligare behörigheter utan ett konkret behov.
- Healthcheck använder klientens healthcheck-kommando. Klienten har ingen HTTP-port; `xl2tpd` lyssnar på UDP 1701.
- Projektet ändrar inte värdsystemets rutter eller brandväggsregler.

## Versioner, releaser och beroenden

- Beroendeuppdateringar hanteras av Renovate (`renovate.json`). Dependabot är konfigurerad i `.github/dependabot.yml` och `dependabot-automerge.yml` hanterar dess PR:er.
- `.github/workflows/actions.lock` skapas av `gh actions-lock` och redigeras inte för hand.
- Releaser förbereds av release-please (`release-please.yml`, `release-please-config.json`, `.release-please-manifest.json`). Manifestet och `CHANGELOG.md` uppdateras av release-please.
