# etherpilgrim

En liten Docker-baserad L2TP-klient, skriven i Go och paketerad i en Ubuntu-baserad container.

## Status

Early implementation. The container starts an L2TP client using `xl2tpd` and PPP.
The initial implementation targets **plain L2TP with PPP credentials**. L2TP/IPsec
is not enabled yet; confirm the router's VPN security mode before using this against
a real endpoint.

## Requirements

- Docker Engine or a Docker-compatible Podman setup
- Linux host with PPP and PPP-over-L2TP kernel support
- `/dev/ppp` available on the host
- Container permissions: `NET_ADMIN` and access to `/dev/ppp`
- A container runtime/network setup that permits PPP interfaces and route changes; rootless Podman support must be verified on the target host

## Configuration

Create a `.env` file next to `compose.yaml`:

```dotenv
L2TP_SERVER=router.example.net
L2TP_USERNAME=vpn-user
L2TP_PASSWORD=change-me
```

Keep `.env` private; it is excluded from Git.

Start the client:

```sh
docker compose up --build -d
docker compose logs -f etherpilgrim
```

The health check reports healthy only while the configured PPP interface (default
`ppp0`) exists and is up. The HTTP health endpoint listens on port 8080 inside
the container and is not published to the host by the example Compose file.

En arbetslast som ska använda VPN-anslutningen kan dela klientens nätverksnamnrymd
genom att ange `network_mode: "service:etherpilgrim"`. Vid start slår klienten
upp servernamnet en gång till en IPv4-adress och använder samma adress i både
xl2tpd-konfigurationen och underlay-rutten. PPP ersätter därefter den befintliga
standardrutten, så att L2TP-paketen fortsätter använda det ursprungliga nätverket.

**Det här är inte en kill switch med fail-closed-beteende.** Innan PPP har
anslutits, eller efter att tunneln bryts, kan den underliggande standardrutten
åter bli användbar. Hälsokontrollen bevisar inte att arbetslastens trafik är
begränsad till tunneln. Driftsättningar som kräver den garantin måste upprätthålla
den separat.

## Miljövariabler

| Variabel | Krävs | Standard | Beskrivning |
| --- | --- | --- | --- |
| `L2TP_SERVER` | ja | — | Nåbar IP-adress eller värdnamn för routern |
| `L2TP_USERNAME` | ja | — | PPP-användarnamn |
| `L2TP_PASSWORD` | ja | — | PPP-lösenord |
| `L2TP_NAME` | nej | `etherpilgrim` | Lokalt xl2tpd-anslutningsnamn (högst 99 byte) |
| `PPP_INTERFACE` | nej | `ppp0` | Gränssnitt som hälsokontrollen kontrollerar |
| `PPP_MTU` | nej | `1410` | PPP MTU/MRU (576–1500) |
| `HEALTH_ADDR` | nej | `:8080` | Adress för HTTP-hälsokontrollen |

## Säkerhetsnoteringar

- Containern behöver nätverksadministratörsbehörighet för att konfigurera PPP-länken.
- Vanlig L2TP/PPP krypterar inte trafiken i sig; projektet implementerar inte IPsec.
- Inloggningsuppgifter skrivs endast till `/etc/ppp/options.etherpilgrim` i containern med rättigheten `0600`; föråldrade PAP/CHAP-hemlighetsfiler tas bort.
- Publicera inte port 8080 utanför ett betrott nätverk; den är avsedd för lokala hälsokontroller.
- Ingen Docker-socket monteras i containern.
- Projektet ändrar inte värdens routes eller brandväggsregler automatiskt.

## Development

```sh
go test ./...
go vet ./...
go build ./cmd/etherpilgrim
```

## Workflow dependency policy

GitHub's Actions policy requires `.github/workflows/actions.lock`, which records immutable
commit resolutions for workflow action references. Keep the file updated with
`gh actions-lock` whenever an action reference changes.
