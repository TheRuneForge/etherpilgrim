# REPO.md

Fakta, struktur och lokala kommandon för repositoryt. Agentregler finns i
`AGENTS.md` och läggs inte till eller åsidosätts här.

## Om repositoryt

etherpilgrim är en liten L2TP-klient i Go, paketerad i en Ubuntu-baserad
Docker-container. Klienten använder xl2tpd och PPP för vanlig L2TP.
L2TP/IPsec ingår inte.

- Språk: Go.
- Modul: `github.com/TheRuneForge/etherpilgrim`.
- Go-version: 1.26.
- Standardbranch: `main`.
- Containerbygge och körning: `Dockerfile` och `compose.yaml`.

## Struktur

| Sökväg | Innehåll |
| --- | --- |
| `cmd/etherpilgrim/main.go` | Klientens konfiguration, start, rutter, nftables-regler och hälsokontroll. |
| `cmd/etherpilgrim/main_test.go` | Enhets- och konfigurationstester. |
| `go.mod` | Go-modul och språkversion. |
| `Dockerfile` | Ubuntu 26.04-bygge och runtime med APT-paket. |
| `compose.yaml` | Container, miljövariabler, capabilities, PPP-enhet och hälsokontroll. |
| `.github/workflows/` | GitHub Actions och Dependabot-konfiguration. |
| `README.md`, `SECURITY.md`, `LICENSE` | Projektdokumentation, säkerhetsrapportering och licens. |

## Lokala kontroller

Kör från repositoryts rot:

### Go

```sh
test -z "$(gofmt -l .)"
go test -count=1 ./...
go test -race -count=1 ./...
go vet ./...
go build ./cmd/etherpilgrim
```

### Container och Compose

```sh
docker compose config --quiet
docker build --tag etherpilgrim:local .
```

Docker Compose v2 krävs för Compose-kontrollen. Podman behöver en installerad
Compose-provider. Bygg med Podman på en miljö som stöder chroot-isolering:

```sh
podman build --isolation=chroot --tag etherpilgrim:local .
```

Go-kontrollerna kräver ingen aktiv L2TP-server. Containerbygget kräver åtkomst
till Ubuntu APT-arkiven.

## Verktygskedja och paket

Bygg- och runtime-stegen använder Ubuntu 26.04. Paket installeras från Ubuntu
APT och versionslåses till MAJOR.MINOR så att patchversioner och Ubuntu-revisioner följer arkivet.
Paket utan versionsserie, som ca-certificates, följer arkivets aktuella version.

| Paket | Version | Användning |
| --- | --- | --- |
| `golang-1.26-go` | `1.26.*` | Byggsteget. |
| `xl2tpd` | `1.3.*` | L2TP-klient. |
| `ppp` | `2.5.*` | PPP-länk och autentisering. |
| `iproute2` | `6.19.*` | Rutt- och gränssnittskonfiguration. |
| `nftables` | `1.1.*` | Fail-closed kill switch. |
| `ca-certificates` | Ubuntu-arkivets aktuella version | Certifikat för HTTPS och paketkällor. |

Go:s automatiska verktygskedjenedladdning är avstängd i Docker-bygget.
Verktygskedjan kommer från Ubuntu APT.

## GitHub Actions och skannrar

- `.github/workflows/dependabot-automerge.yml` hanterar Dependabot-PR:ar.
- `.github/workflows/actions.lock` låser workflow-actions till commitreferenser.
- Repositoryt innehåller inga egna test-, bygg- eller säkerhetsskannings-workflows.
- Kontrollera låsfilen lokalt med `gh actions-lock --verify-local`.


## Konfiguration och säkerhet

- Lägg anslutningsuppgifter i en lokal `.env` bredvid `compose.yaml`.
  Filen ska inte checkas in.
- Compose kräver `L2TP_SERVER`, `L2TP_USERNAME` och `L2TP_PASSWORD`.
- `KILLSWITCH_ENABLED` är `true` som standard. När skyddet är aktivt krävs
  en numerisk IPv4-adress i `L2TP_SERVER`; DNS blockeras utanför PPP.
- Containern använder `NET_ADMIN` och `/dev/ppp` för PPP och nftables.
  Ge inte ytterligare behörigheter utan ett konkret behov.
- Healthcheck använder klientens `healthcheck`-kommando. Port 8080 exponeras
  inte av exempelkonfigurationen.
- Projektet ändrar inte värdsystemets rutter eller brandväggsregler.
