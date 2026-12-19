# REPO.md

Fakta om den aktuella repositoryrevisionen och kontroller som faktiskt kan
köras. Agentregler finns i `AGENTS.md`.

## Repositoryts aktuella innehåll

README beskriver projektet som en L2TP-klient i en Docker-container. Den här
revisionen innehåller däremot inte projektets implementation. Det finns ingen
Go-modul, Go-källkod, Dockerfile eller Compose-fil i det spårade filträdet.
Dessa delar ska därför betraktas som saknade i den här revisionen, inte som
befintliga eller verifierade funktioner.

## Spårade filer

| Sökväg | Innehåll |
| --- | --- |
| `.github/workflows/actions.lock` | Låsta referenser till GitHub Actions. |
| `.github/workflows/dependabot-automerge.yml` | Dependabot-automatisering. |
| `.gitignore` | Git-undantag. |
| `AGENTS.md` | Instruktioner för AI-agenter. |
| `LICENSE` | Licens. |
| `README.md` | Kort projektbeskrivning och policy för Actions-låsfilen. |
| `REPO.md` | Denna repositoryguide. |
| `SECURITY.md` | Säkerhetsrapportering. |
| `renovate.json` | Renovate-konfiguration. |

## Lokala kontroller

Den här revisionen saknar körbar projektkod och projektets byggfiler. Det finns
därför inga Go-tester, Go-byggen eller Docker-/Compose-kontroller att köra.
Lägg inte till eller dokumentera sådana kommandon förrän motsvarande filer
finns i repositoryt.

För dokumentations- och konfigurationsändringar kan följande kontroll köras
från repositoryts rot:

```sh
git diff --check
```

Detta kontrollerar whitespace-fel i den aktuella diffen; det verifierar inte
projektfunktionalitet eller säkerhetsbeteende.

## Saknat underlag

Följande behövs innan projektets implementation kan granskas eller byggas:

- Go-modul (`go.mod`) och Go-källkod.
- `Dockerfile` för containerbygget.
- `compose.yaml` för containerkonfigurationen.
- Faktiska tester och dokumenterade kommandon för dessa komponenter.

README:s beskrivning av L2TP-klienten är projektets avsedda ändamål, inte bevis
för att funktionaliteten finns i den här revisionen. Påståenden om killswitch,
PPP, nftables, behörigheter, nätverk eller healthcheck kan inte verifieras mot
någon implementation i det aktuella filträdet.
