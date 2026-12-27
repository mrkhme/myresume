# myresume

[![CI](https://github.com/mrkhme/myresume/actions/workflows/ci.yml/badge.svg?branch=main)](https://github.com/mrkhme/myresume/actions/workflows/ci.yml)

Met myresume beheer je CV's in YAML of JSON. Controleer een CV, maak
Markdown, HTML en PDF of publiceer meerdere versies tegelijk op een lokale server.

## Eerste installatie zonder Go

1. Log in bij GitHub en open [CI voor main](https://github.com/mrkhme/myresume/actions/workflows/ci.yml?query=branch%3Amain+event%3Apush).
2. Open de laatste geslaagde **push** op `main`. Noteer de commit en download
   onder **Artifacts** het bestand voor jouw systeem. Downloads blijven 14 dagen beschikbaar.
3. Pak de zip uit in een lege map en open daar je terminal.
   Laat de bestanden bij elkaar voor de controle van de checksum.

| Systeem | Artifact |
| --- | --- |
| Windows x64 | `myresume-windows-amd64` |
| Linux x64 | `myresume-linux-amd64` |
| Linux ARM64 | `myresume-linux-arm64` |
| macOS Apple Silicon | `myresume-darwin-arm64` |
| macOS Intel | `myresume-darwin-amd64` |

De volgende opdrachten controleren de checksum en installeren alleen voor je
eigen account. Ze vervangen een eerdere handmatige installatie op dezelfde
locatie. Vergelijk de commit uit `version` met die van de gekozen run.

### Windows · PowerShell

```powershell
$ErrorActionPreference = 'Stop'
if ((Get-FileHash .\myresume.exe -Algorithm SHA256).Hash -ne ((Get-Content .\SHA256SUMS -Raw).Split(' ')[0])) { throw 'Checksum wijkt af' }
$dir = Join-Path $HOME '.local\bin'
New-Item -ItemType Directory -Force -Path $dir | Out-Null
Copy-Item .\myresume.exe -Destination $dir -Force
& "$dir\myresume.exe" version
```

Voeg de map `%USERPROFILE%\.local\bin` eenmalig toe aan je gebruikersvariabele
`Path` en open een nieuwe terminal. Voor alleen de huidige sessie volstaat
`$env:Path = "$HOME\.local\bin;$env:Path"`.

### Linux · Bash

De tar.gz in de zip bewaart de uitvoerrechten. Voer dit uit in de uitgepakte map.

```bash
tar -xzf myresume-linux-*.tar.gz && sha256sum -c SHA256SUMS && install -Dm755 myresume "$HOME/.local/bin/myresume" && "$HOME/.local/bin/myresume" version
```

### macOS · Bash of zsh

```bash
tar -xzf myresume-darwin-*.tar.gz && shasum -a 256 -c SHA256SUMS && mkdir -p "$HOME/.local/bin" && install -m 755 myresume "$HOME/.local/bin/myresume" && "$HOME/.local/bin/myresume" version
```

Op Linux en macOS maakt `export PATH="$HOME/.local/bin:$PATH"` de opdracht
direct beschikbaar. Zet die regel zo nodig ook in `~/.bashrc` of `~/.zshrc`.

## In één regel installeren met Go

Met [Go 1.27 of hoger](https://go.dev/dl/) kun je de broncode van `main`
rechtstreeks installeren. Deze route bouwt zelf en kan dus een nieuwere
commit ophalen dan de laatste geslaagde CI-run. Een lokale build toont
`dev` en `unknown` voor de commit en bouwdatum.

**Bash**

```bash
GOBIN="$HOME/.local/bin" go install github.com/mrkhme/myresume/cmd/myresume@main && "$HOME/.local/bin/myresume" version
```

**PowerShell**

```powershell
& { $old = $env:GOBIN; try { $env:GOBIN = "$HOME\.local\bin"; go install github.com/mrkhme/myresume/cmd/myresume@main; if ($LASTEXITCODE -eq 0) { & "$env:GOBIN\myresume.exe" version } } finally { $env:GOBIN = $old } }
```

## Een werkmap beginnen

Kies één van deze opdrachten. Geef altijd een doelmap op. Gebruik een
aparte persoonlijke map buiten de broncode van de applicatie.

```sh
myresume init ./my-cv
myresume init .
myresume init ./demo --example
```

De eerste opdracht maakt een werkmap met `config.yaml` en
`master-resume.yaml`. Open het masterbestand en vul je gegevens in.
De tweede opdracht vult de huidige map aan. De derde maakt een voorbeeld
met fictieve gegevens. Ook met `--example` blijven bestaande bestanden
ongewijzigd. Je kunt `init` herhalen om ontbrekende mappen terug te zetten.

De werkmap bevat ook `resumes/`, `templates/`, `assets/images/`,
`assets/logos/` en `dist/`. Initialisatie werkt offline, maakt geen
Git-repository aan en publiceert niets. Werk je in een bestaande Git-repository,
controleer dan zelf de `.gitignore` voordat je persoonlijke gegevens toevoegt.

## Een CV controleren

Vanuit de werkmap controleer je standaard `master-resume.yaml`.
Met een bestandspad kun je ook een los CV controleren.

```sh
myresume validate
myresume validate master-resume.yaml
myresume validate developer.json
myresume validate -c andere-map/config.yaml
myresume validate --all
```

Met `--all` controleer je de standaardbron, alle publicatiebronnen en
alle YAML- en JSON-bestanden in `resumes/` en de submappen naast de
configuratie. De scan slaat symbolische koppelingen over. Elk pad komt
eenmaal aan bod. Bij fouten zie je alle meldingen samen op stderr.
Combineer `--all` niet met een bestandsargument.

Zonder bestandsargument kiest `--config` (`-c`) de werkmapconfiguratie.
Daarin wijst `resume.default` naar het CV, relatief aan het configuratiebestand.
Een expliciet bestandspad is relatief aan de huidige map en slaat de
werkmapconfiguratie over.

De controle gebruikt altijd het ingebouwde JSON Resume-schema 1.11.0
en werkt offline, zonder setup. Gebruik één object per bestand
(`.yaml`, `.yml` of `.json`) met unieke sleutels. Extra velden zijn
toegestaan waar het schema dat toelaat. In YAML mag je
`startDate: 2020-03-04` gebruiken. Zet een los jaartal tussen
aanhalingstekens, zoals `endDate: "2024"`, anders leest YAML een getal.

Met `--quiet` vervalt de succesmelding. Fouten verschijnen op stderr
en geven exitcode 1. Het CV blijft ongewijzigd.

## Een CV genereren

```sh
myresume init demo --example
cd demo
myresume build --format html
```

Open `dist/index.html` in je browser. HTML werkt zonder installatie van een
renderer. Voer voor PDF eenmalig `myresume setup` uit met internettoegang.

```sh
myresume setup
myresume build
myresume template list
myresume build master-resume.yaml --format pdf --template modern
```

Standaard schrijft `build` zowel `dist/index.html` als `dist/resume.pdf`.
Elke build vervangt de gekozen bestanden. Een expliciete bron vervangt alleen
het standaard-CV. De opdracht leest nog steeds de werkmapconfiguratie.
Kies per aanroep `--format html`, `--format pdf` of `--format html,pdf`.
Als PDF gevraagd is en Chromium ontbreekt, stopt de build vóór het schrijven.
Zie [Chromium](docs/CHROMIUM.md) en [templates](docs/TEMPLATES.md).

Maak met `myresume template init zakelijk` een eigen template met losse
HTML-bouwblokken. Voeg `--flat` toe voor één HTML-bestand. De CSS staat
in beide gevallen in `style.css`.

Met `myresume site --output website` exporteer je één CV naar een nieuwe
map met `index.html` en de lokale bestanden die het template via de
hulpfuncties gebruikt. Zie [statische export](docs/SITE.md).

### Markdown exporteren

Kies een Markdown-template voor een bewerkbare `dist/resume.md`. De eerste
twee voorbeelden werken zonder Chromium. Gebruik voor het tweede een eigen
JSON-bestand. Voor PDF is eerst `myresume setup` nodig.

```sh
myresume build master-resume.yaml --template modern-md --format md
myresume build cv.json --template modern-md --format md,html
myresume build --template modern-md --format md,html,pdf
```

Je kunt ook `templates.default: modern-md` en `output.formats: [md]` instellen
via de geneste sleutels in de configuratie hieronder. Met een HTML-template
zoals `modern` geeft `md` een fout. Gebruik voor `site` en `serve` HTML-templates.

Gebruik je nog een `.md` als CV-bron? Bewaar het origineel, neem de YAML-kop
zonder scheidingsregels over in `cv.yaml` en zet de tekst onder `summary`.

```yaml
basics:
  name: Alex Example
  summary: |
    Ik ontwikkel **websites** en schrijf *documentatie*.
```

Pas de bronpaden in de configuratie, publicaties en scripts aan. Controleer
met `myresume validate --all` en [werk oude templates bij](docs/TEMPLATES.md).

## Configuratie

Een nieuwe `config.yaml` bevat alleen `version: 1`. De configuratielezer
vult de overige waarden aan. Dit zijn de standaardinstellingen.

```yaml
version: 1
resume:
  default: master-resume.yaml
templates:
  default: modern
  directory: templates
output:
  directory: dist
  formats: [html, pdf]
server:
  host: 127.0.0.1
  port: 8080
  cache: true
publications: []
```

## Twee CV's lokaal publiceren

Maak twee zelfstandige kopieën van het voorbeeld in `resumes/dev.yaml` en
`resumes/public.yaml`. Pas per bestand de gegevens aan die je wilt delen.
Vervang `publications: []` in de configuratie door het volgende blok.

```yaml
publications:
  - path: /developer
    resume: resumes/dev.yaml
    template: modern
  - path: /public
    resume: resumes/public.yaml
```

Met bijvoorbeeld `expires: "2027-03-31"` naast `path` blijft de publicatie
tot en met die dag beschikbaar in UTC. Daarna geven de pagina en de
PDF-download beide een 404.

Start `myresume serve` en open [het eerste CV](http://127.0.0.1:8080/developer)
of [het tweede CV](http://127.0.0.1:8080/public). Voeg `/download` toe voor
de PDF. De server leest wijzigingen na een herstart of tijdens het draaien
met `myresume serve --watch`. Met `--port 9000` kies je tijdelijk een andere
poort. Iedereen die de server kan bereiken kan de publicaties bekijken.
Zie [servergedrag en caching](docs/SERVE.md).

De lezer kiest per instelling eerst een expliciete CLI-waarde, daarna
een omgevingsvariabele zoals `MYRESUME_TEMPLATES_DEFAULT`, de publicatie,
de werkmap en ten slotte de standaardwaarde. Voor `MYRESUME_OUTPUT_FORMATS`
scheid je formaten met komma's. Relatieve bestandspaden in de YAML beginnen
bij de configuratiemap. Relatieve CLI- en omgevingspaden beginnen bij de
map waar je de opdracht start.

`init` gebruikt altijd de vaste startstructuur en leest bestaande configuratie
niet in. Hulp en versie-informatie blijven ook bij ongeldige YAML beschikbaar.

## Gebruiken en bijwerken

```sh
myresume --help
myresume version
myresume version --verbose
myresume version --check
```

Alleen `version --check` vraagt GitHub naar de laatste geslaagde CI-build
op `main`. Bij een nieuwere commit krijg je een link naar de downloads.
Een build zonder herkenbare commit toont alleen de laatst bekende build.
De controle installeert niets. Zonder `--check` werkt `version` offline.

Herhaal voor een update dezelfde installatiemethode. Sluit op Windows eerst
een eventueel draaiende kopie. Er is nog geen officiële release, WinGet- of
APT-pakket. De CLI downloadt zelf geen updates.

De [ontwikkelhandleiding](docs/DEVELOPMENT.md) beschrijft hoe je met de GitHub CLI
een geslaagde build selecteert, de tests draait en zelf een binary bouwt.
