# Docker-image voor de server

Dit is een kandidaat voor Linux/amd64. De Docker-proef en de beoordeling van
herdistributie staan nog open. Er is geen gepubliceerde versie vereist voor
de lokale proef. De gewone `Dockerfile` blijft de ontwikkelomgeving.

## Lokaal bouwen en testen

Gebruik een Linux-host met Docker, Bash en curl. De browser heeft werkende
sandboxondersteuning nodig, inclusief toestemming voor de benodigde Linux-
naamruimten. De build haalt pakketten en Go-modules op en voert als
gebruiker 10001 `myresume setup` uit. Bij een fout stopt de build.

```bash
docker build -f Dockerfile.runtime -t myresume:runtime .
bash .github/scripts/test-runtime.sh
```

De proef bouwt een aparte testclient met curl en pdftotext en start de server
zonder extern netwerk. De client deelt de netwerknaamruimte van de server.
De proef controleert de gebruiker, browser, alleen-lezen koppeling, HTML,
de inhoud van de eerste PDF, de afscherming van de configuratie en de
ongewijzigde bestanden. Daarna test hij de lokale poortkoppeling met een
vrije hostpoort. Bij een mislukte PDF-proef controleer je de hostinstellingen
voor de Chromium-sandbox. Houd de sandbox actief en gebruik geen
geprivilegieerde container.

## Een eigen werkmap gebruiken

Voer dit uit vanuit een [werkmap met publicaties](SERVE.md). Controleer eerst
dat gebruiker 10001 de benodigde bestanden mag lezen. Gebruik vertrouwde
templates en paden die binnen de container bestaan.

```bash
docker run --rm --mount "type=bind,src=$PWD,dst=/data,readonly" \
  -e MYRESUME_SERVER_HOST=0.0.0.0 -p 127.0.0.1:8080:8080 myresume:runtime
```

De server luistert binnen de container op alle interfaces. Docker publiceert
de poort op loopback van de host. Houd rekening met toegang vanuit andere
containers op hetzelfde netwerk. De server biedt geen authenticatie of TLS.
Pas bij een afwijkende serverpoort de tweede poort in de koppeling aan.
De werkmap blijft alleen-lezen. Tijdelijke uitvoer en het gebruikersprofiel
hebben wel schrijfbare opslag nodig.

## Voorwaarden voor vrijgave

De workflow `.github/workflows/runtime.yml` test bij relevante pull requests
of een handmatige start met leesrechten. Het toekomstige releaseproces kan
de workflow voor dezelfde commit aanroepen met `release_tag` en de rechten
`contents: read` en `packages: write`. Alleen de publicatiejob vraagt
schrijfrechten. Publicatie vereist een bestaande stabiele GitHub-release
zoals `v0.1.0`, een geslaagde proef en twee door beheerders ingestelde
repositoryvariabelen.

- `RUNTIME_BROWSER_EVIDENCE` bevat de HTTPS-link naar het goedgekeurde
  distributiebesluit, met toegestane verspreidingsvorm en eventuele voorwaarden.
- `RUNTIME_BROWSER_APPROVAL` bevat `<versie>:linux64:<sha256-van-het-zipbestand>`.
  Neem beide waarden na de beoordeling over uit
  [de platformtabel](../internal/chromium/setup.go). De bron van
  [Chrome Headless Shell](CHROMIUM.md) is het archief
  `https://storage.googleapis.com/chrome-for-testing-public/<versie>/linux64/chrome-headless-shell-linux64.zip`.

Laat beide variabelen leeg tot de beoordeling is afgerond. De workflow
controleert de aanwezigheid en versiegebonden waarde. De beheerder beoordeelt
de inhoud van het besluit. Bij een andere browserversie of controlesom moet
de beoordeling opnieuw plaatsvinden.

De publicatiejob test de releasebuild vóór het inloggen bij GHCR. De
jobsamenvatting vermeldt `ghcr.io/<eigenaar>/<repository>:<versie>` en de
digest. Na de push haalt de job het image op via de digest en herhaalt de
proef. Controleer die uitkomst voordat je de versie gebruikt. Voor herstel
gebruik je in het startcommando een eerder geteste verwijzing in de vorm
`ghcr.io/<eigenaar>/<repository>@sha256:<digest>`.
