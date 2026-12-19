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
- Standardläget använder en fail-closed kill switch med nftables i containerns nätverksnamnrymd.
- A container runtime/network setup that permits PPP interfaces and route changes; rootless Podman support must be verified on the target host

## Configuration

Create a `.env` file next to `compose.yaml`:

```dotenv
L2TP_SERVER=192.0.2.1
L2TP_USERNAME=vpn-user
L2TP_PASSWORD=change-me
# Kill switch är aktiverad som standard; ange false för att stänga av den.
KILLSWITCH_ENABLED=true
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
genom att ange `network_mode: "service:etherpilgrim"`. PPP ersätter den
befintliga standardrutten, medan en separat /32-route håller L2TP-paketen på det
ursprungliga nätverket. Med aktiverad kill switch anges servern som IPv4-adress;
DNS-baserade servernamn kan endast användas när kill switch är avstängd.

## Kill switch

Kill switch är aktiverad som standard (`KILLSWITCH_ENABLED=true`). Den installeras
innan L2TP-klienten startar och använder en separat nftables-tabell i containerns
nätverksnamnrymd. Utgående trafik tillåts endast via loopback, det konfigurerade
PPP-gränssnittet eller till L2TP-serverns IPv4-adress på UDP-port 1701. All annan
utgående IPv4- och IPv6-trafik blockeras. Om PPP-gränssnittet försvinner blockeras
arbetslastens trafik i stället för att falla tillbaka till underlay-nätverket.
DNS-trafik blockeras också på alla gränssnitt utom PPP, inklusive Docker DNS på
loopback. Konfigurera arbetslastens DNS-server med en IP-adress som är nåbar via
VPN-tunneln.

När kill switch är aktiverad måste `L2TP_SERVER` vara en IPv4-adress. Det krävs
för att tunneln ska kunna starta utan att göra ett DNS-uppslag utanför VPN.

Inaktivera endast om det uttryckligen önskas:

```dotenv
KILLSWITCH_ENABLED=false
```

Kill switch gäller även andra containrar som delar klientens nätverksnamnrymd via
`network_mode: "service:etherpilgrim"`. Starta sådana arbetslaster först när
klienten är frisk/ansluten. Ge dem inte `NET_ADMIN`, eftersom den behörigheten
kan användas för att ändra brandväggsreglerna.

## Miljövariabler

| Variabel | Krävs | Standard | Beskrivning |
| --- | --- | --- | --- |
| `L2TP_SERVER` | ja | — | Routerns IPv4-adress (värdnamn endast om kill switch är avstängd) |
| `L2TP_USERNAME` | ja | — | PPP-användarnamn |
| `L2TP_PASSWORD` | ja | — | PPP-lösenord |
| `L2TP_NAME` | nej | `etherpilgrim` | Lokalt xl2tpd-anslutningsnamn (högst 99 byte) |
| `PPP_INTERFACE` | nej | `ppp0` | Gränssnitt som hälsokontrollen kontrollerar |
| `PPP_MTU` | nej | `1410` | PPP MTU/MRU (576–1500) |
| `HEALTH_ADDR` | nej | `:8080` | Adress för HTTP-hälsokontrollen |
| `KILLSWITCH_ENABLED` | nej | `true` | Blockera all utgående trafik utom loopback, PPP och L2TP till servern |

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
