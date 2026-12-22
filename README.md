# etherpilgrim

En liten Docker-baserad L2TP-klient, skriven i Go och paketerad i en Alpine-baserad runtime-container.

## Status

Tidig implementation. Containern startar en L2TP-klient med `xl2tpd` och PPP.
Den första versionen stöder **vanlig L2TP med PPP-uppgifter**. L2TP/IPsec ingår
inte. Kontrollera routerns VPN-läge innan klienten ansluts till en riktig server.

## Krav

- Docker Engine eller en kompatibel Podman-installation.
- Linux-värd med stöd för PPP och PPP över L2TP i kärnan.
- Enheten `/dev/ppp` tillgänglig på värden.
- Behörigheten `NET_ADMIN` och åtkomst till `/dev/ppp` för containern.
- En container-runtime och nätverkskonfiguration som tillåter PPP-gränssnitt
  och ruttändringar. Stöd för rootless Podman måste verifieras på målmiljön.
- nftables i containern. Kill switch använder en separat tabell i containerns
  nätverksnamnrymd.

## Konfiguration

Skapa en privat `.env`-fil bredvid `compose.yaml`:

```dotenv
L2TP_SERVER=192.0.2.1
L2TP_USERNAME=vpn-user
L2TP_PASSWORD=change-me
# Kill switch är aktiverad som standard.
KILLSWITCH_ENABLED=true
```

Filen `.env` är undantagen från Git. Lägg inte in riktiga uppgifter i
repositoryt.

Starta klienten:

```sh
docker compose up --build -d
docker compose logs -f etherpilgrim
```

Hälsokontrollen rapporterar friskt endast när det konfigurerade PPP-gränssnittet
(standard `ppp0`) finns och är aktivt samt alla IPv4-standardrutter använder PPP-gränssnittet. Status
visas med `docker compose ps`.

En arbetslast som ska använda VPN-anslutningen kan dela klientens
nätverksnamnrymd med `network_mode: "service:etherpilgrim"`. Klienten tar bort den
befintliga standardrutten vid start, och PPP lägger till en ny när tunneln är
uppe. En separat /32-route håller trafiken till L2TP-servern på den
ursprungliga nätverksvägen. Utan tunnel finns därför ingen IPv4-standardrutt,
även när kill switch är avstängd.
Klienten förutsätter en ny nätverksnamnrymd vid varje start, som Docker Compose
ger. Överlever namnrymden en omstart, till exempel i en pod, saknas
standardrutten redan. Ruttändringarna gäller bara IPv4. Med avstängd kill switch
kan IPv6-trafik därför gå utanför tunneln. När kill switch är aktiverad
måste servern anges som en numerisk IPv4-adress. Värdnamn kan endast användas
när kill switch uttryckligen har stängts av.

## Kill switch

Kill switch är aktiverad som standard
(`KILLSWITCH_ENABLED=true`). Den installeras innan L2TP-klienten startar och
använder en separat nftables-tabell i containerns nätverksnamnrymd.

Utgående trafik tillåts endast via loopback, det konfigurerade PPP-gränssnittet
eller till L2TP-serverns IPv4-adress på UDP-port 1701. All annan utgående IPv4-
och IPv6-trafik blockeras. Om PPP-gränssnittet försvinner blockeras
arbetslastens trafik i stället för att falla tillbaka till det underliggande nätverket.
DNS-trafik blockeras också på alla gränssnitt utom PPP, inklusive Docker DNS
på loopback. Använd en DNS-server som är nåbar via VPN-tunneln.

När kill switch är aktiverad måste `L2TP_SERVER` vara en IPv4-adress. Det
förhindrar DNS-uppslag utanför VPN innan brandväggen har installerats.

Stäng endast av kill switch när det uttryckligen behövs:

```dotenv
KILLSWITCH_ENABLED=false
```

Kill switch gäller även andra containrar som delar klientens nätverksnamnrymd
via `network_mode: "service:etherpilgrim"`. Starta sådana arbetslaster först
när klienten är frisk. Ge dem inte `NET_ADMIN`, eftersom den behörigheten kan
användas för att ändra brandväggsreglerna. Ta även bort `NET_RAW`, som Docker ger
som standard, med `cap_drop: [NET_RAW]`. Råa paketsocketar kan annars gå förbi
reglerna.

Skyddet gäller utgående trafik från den delade nätverksnamnrymden. Det ändrar
inte värdens brandvägg eller trafik i andra nätverksnamnrymder.

## Miljövariabler

| Variabel | Krävs | Standard | Beskrivning |
| --- | --- | --- | --- |
| `L2TP_SERVER` | ja | — | Routerns IPv4-adress. Värdnamn endast när kill switch är avstängd. |
| `L2TP_USERNAME` | ja | — | PPP-användarnamn. |
| `L2TP_PASSWORD` | ja | — | PPP-lösenord. |
| `L2TP_NAME` | nej | `etherpilgrim` | Lokalt xl2tpd-anslutningsnamn, högst 99 byte. |
| `PPP_INTERFACE` | nej | `ppp0` | PPP-gränssnitt som hälsokontrollen kontrollerar. |
| `PPP_MTU` | nej | `1410` | PPP MTU/MRU, 576–1500. |
| `KILLSWITCH_ENABLED` | nej | `true` | Blockera all utgående trafik utom loopback, PPP och L2TP till servern. |

## Säkerhetsnoteringar

- Containern behöver `NET_ADMIN` för att konfigurera PPP och installera kill
  switch-reglerna.
- Vanlig L2TP/PPP krypterar inte trafiken i sig. Projektet implementerar inte
  IPsec.
- Inloggningsuppgifter skrivs endast till
  `/etc/ppp/options.etherpilgrim` i containern med rättigheten `0600`.
  Föråldrade PAP/CHAP-hemlighetsfiler tas bort.
- Ingen Docker-socket monteras i containern.
- Projektet ändrar inte värdens rutter eller brandväggsregler automatiskt.

## Utveckling

```sh
gofmt -w cmd/etherpilgrim
go test ./...
go test -race ./...
go vet ./...
go build ./cmd/etherpilgrim
```

## GitHub Actions

`.github/workflows/actions.lock` innehåller låsta commitreferenser för
GitHub Actions. Uppdatera filen med `gh actions-lock` när en actionreferens
ändras.
