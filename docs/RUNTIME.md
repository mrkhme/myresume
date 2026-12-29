# Docker-image voor de server

Dit is een kandidaat voor Linux/amd64. De eerste PDF lukt nog niet op de
geteste host. Publicatie blijft geblokkeerd. De gewone `Dockerfile` blijft
de ontwikkelomgeving.

## Lokaal bouwen en testen

Gebruik een Linux-host met een lokale Docker-engine, Bash en curl. De
bind-mount en de poortproef gebruiken bestanden en loopback op die host.
De browser heeft werkende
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

### Proef van 28 december 2026

Op Linux/amd64 met Docker 29.3.0, AppArmor en het standaardprofiel voor
seccomp slaagden de build en de installatie onder UID 10001. Zonder netwerk
stopte een afzonderlijke installatieproef de build zoals verwacht. Bij de
proef op een externe Docker-engine stond de fictieve werkmap in een
alleen-lezen gekoppeld Docker-volume. Zowel offline als via de lokale
poortkoppeling gaf `/dev` de verwachte HTML en `/config.yaml` een 404.
De SHA-256 van beide bestanden bleef gelijk. `/dev/download` gaf 503.
De geïnstalleerde browser meldde bij een directe start `No usable sandbox!`.
De herbouw met de nieuwe buildconfiguratie stopte tijdens setup wegens
onvoldoende schijfruimte op de Docker-host. Herhaal de volledige proef
op een geschikte host vóór vrijgave.

Een tweede proef gebruikte een alleen-lezen bind-mount en de actuele
Linux-binary als aparte alleen-lezen koppeling in het bestaande image.
Er was nog 525 MB vrij op de Docker-host. De offline client en curl op
de host bevestigden beide de HTML, de 404 en de 503. De bestandscontroles
slaagden. `unshare -Ur true` als UID 10001 gaf `Operation not permitted`.
De proef controleert ook bij een mislukte eerste PDF de hostroutes en
eindigt dan met een fout. Een volledige nieuwe imagebuild blijft nodig.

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
of een handmatige start met leesrechten. Een gepubliceerde GitHub-release
start de vrijgavecontrole. Een releaseproces kan de workflow ook direct
voor dezelfde commit aanroepen met `release_tag` en de rechten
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

**Beoordeling van 28 december 2026**

Voor [Chrome Headless Shell 159.0.8154.112 voor linux64](https://storage.googleapis.com/chrome-for-testing-public/159.0.8154.112/linux64/chrome-headless-shell-linux64.zip)
met ZIP-SHA-256 `698e182d4e1144476a76e1453057a7cd8b4a5532270ff8813942df620b02a802`
is de uitkomst **herdistributie niet aangetoond, publicatie geblokkeerd**.
Het meegeleverde `ABOUT` verwijst naar de Chrome-voorwaarden. De
[aanvullende Chrome-voorwaarden](https://www.google.com/chrome/terms/)
onderscheiden uitvoerbare code en opensourcebroncode. De
[Google-voorwaarden](https://policies.google.com/terms?hl=nl&gl=nl)
beperken distributie en erkennen voorrang van toepasselijke opensourcelicenties.
`LICENSE.headless_shell` noemt onder meer voorwaarden voor verspreiding van
Chromium in binaire vorm. Daaruit blijkt onvoldoende dat het volledige
Google-archief in een publiek containerimage mag worden verspreid.
Voor vrijgave moet een beheerder de grondslag voor het volledige archief
en de vereiste vermeldingen vastleggen en goedkeuren. Test de controle
lokaal met `bash .github/scripts/test-runtime-release.sh`.

De publicatiejob test de releasebuild vóór het inloggen bij GHCR. De
jobsamenvatting vermeldt `ghcr.io/<eigenaar>/<repository>:<versie>` en de
digest. Na de push haalt `verify-pull` de releasetag op een schone runner
op met leesrechten. De job vergelijkt de digest en de image-ID met de
gepubliceerde en geteste versie en herhaalt de proef op digest. Controleer die uitkomst
voordat je de versie gebruikt. Voor herstel
gebruik je in het startcommando een eerder geteste verwijzing in de vorm
`ghcr.io/<eigenaar>/<repository>@sha256:<digest>`.
