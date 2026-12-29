# myresume

[![CI](https://github.com/mrkhme/myresume/actions/workflows/ci.yml/badge.svg?branch=main)](https://github.com/mrkhme/myresume/actions/workflows/ci.yml)

Met myresume beheer je CV's in YAML of JSON. Controleer een CV en exporteer
het als TXT, Markdown, HTML, PDF of DOCX. Je kunt ook meerdere versies
tegelijk publiceren op een lokale server.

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

Start in een persoonlijke map buiten de broncode. Met `myresume init`
deel je `~/.myresume/config.yaml` en `~/.myresume/templates/` met andere
CV-mappen. Je CV en de uitvoer blijven standaard in de huidige map.
Bij een nieuwe bron verschijnt een HTML-voorbeeld en met Chromium ook PDF.
Gebruik voor `resume.default` bij initialisatie een pad binnen de huidige map.
Templates blijven ingebouwd totdat je ze zelf kopieert.

Geef een doelmap op voor een zelfstandige werkmap met eigen instellingen.
Staat er al een lokale `config.yaml`, gebruik dan `myresume init .`.

```sh
myresume init ./my-cv
myresume init .
myresume init ./demo --setup
```

Bij een nieuwe werkmap zonder Chromium toont `myresume init my-cv`
welke bestanden klaarstaan. Bestaande bestanden staan apart onder `Kept`.

```text
Workspace ready: my-cv

🎉 Your first CV is ready!

  Created       config.yaml, resume-modern.html, resume.yaml
  Work from     my-cv

  Edit          resume.yaml
  Rebuild       myresume build
  Live preview  myresume serve --watch
```

Ga met `cd my-cv` naar de nieuwe map. Open `resume-modern.html` om het voorbeeld
van John Doe te bekijken. Vul daarna
je gegevens in `resume.yaml` in en vernieuw de uitvoer met `myresume build`.
Bij herhaling vult `init` alleen ontbrekende onderdelen aan. Alleen als
`config.yaml` en `resume.yaml` beide nieuw zijn, maakt de CLI de ontbrekende
voorbeeldbestanden. Bestaande bestanden blijven intact.

Met `--setup` installeer of controleer je eerst Chromium voor je gebruikersaccount
en krijg je ook `resume-modern.pdf`. Mislukt de installatie, dan worden er geen
startbestanden gemaakt.

De werkmap bevat ook `templates/`. Maak `resumes/` en `assets/` zelf aan
als je ze nodig hebt. Standaard werkt `init` offline, maakt geen
Git-repository aan en publiceert niets. Werk je in een bestaande Git-repository,
controleer dan zelf de `.gitignore` voordat je persoonlijke gegevens toevoegt.

## De werkmap controleren

Voer `myresume doctor` uit in de werkmap of gebruik bijvoorbeeld
`myresume doctor -c demo/config.yaml` vanuit de bovenliggende map.
Het Engelse rapport toont de versie, configuratie, validatie van het
standaard-CV, templates, uitvoerpaden, gekozen formaten en Chromium-installatie.
De controle gebruikt dezelfde instellingen en omgevingsvariabelen als
`myresume build` zonder argumenten en bereidt de uitvoer in het geheugen voor.

De controle werkt offline, schrijft niets en start geen browser of server.
Hij test geen schrijfrechten en maakt geen proef-PDF. Zonder intacte
Chromium-installatie leveren HTML- en Markdown-templates automatisch
alleen HTML op. Voer `myresume setup` uit om PDF in te schakelen. Alleen een expliciete
PDF-keuze maakt ontbrekend Chromium een fout. Bij een fout krijg je
exitcode 1, een melding op stderr en `Skipped` bij afhankelijke controles.
Het rapport blijft ook met `--quiet` op stdout staan.

## Meldingen en tips

Als stdout en stderr beide naar een terminal gaan, scheiden witregels de
groepen. De tip staat dan apart. Windows Terminal en Unix-terminals met een
UTF-8-locale krijgen ook symbolen. In terminals met kleurondersteuning
zijn fouten rood en waarschuwingen geel. De hulpregel na een fout en de
kolomnamen van `doctor` houden de gewone terminalkleur.

Met een niet-lege omgevingsvariabele `NO_COLOR` verdwijnen alleen de kleuren.
Met `--no-color` of `TERM=dumb` verdwijnen ook de symbolen. Bij `--quiet`
of omleiding van één kanaal vervallen bovendien de extra witregels.

`init`, `build` en `serve` tonen hun overzicht op stderr. Zo kun je de
gewone uitvoer op stdout apart verwerken. Met `--quiet` (`-q`) zie je
op stderr alleen fouten. Met `--verbose` (`-v`) zie je ook technische
gegevens zoals templatebestanden, rendertijd en de gebruikte Chromium-versie.
Controleer lokale paden voordat je een log deelt.

Alleen als stdout en stderr beide naar een terminal gaan, kan na succes
één tip verschijnen. Bijvoorbeeld na `validate`, `template init` of `setup`
krijg je een passende buildopdracht. Als bij automatische uitvoer PDF
wegvalt door ontbrekend Chromium, krijgt installatieadvies voorrang.
Gelijkwaardige tips kunnen wisselen.
Bij fouten, hulp, versie-informatie en `--quiet` verschijnen geen tips.

Na `build add website --template modern --format html -c cv/config.yaml`
staat op stderr de tip `Run myresume build --name website -c cv/config.yaml`.
Na `build list` kun je een tip krijgen om één build of alle builds uit te
voeren. Na `template list` past het formaat bij de getoonde template,
bijvoorbeeld `myresume build --template modern-md --format md`.
Na `validate --all` verwijst de tip naar `myresume build` of `myresume doctor`.
Bij gevoelige waarden of onveilige shelltekens krijg je een algemene tip.

## Een bestaand CV importeren

Kies een nieuwe bestandsnaam. De import werkt lokaal zonder werkmap.

```sh
myresume import cv.docx -o nieuw.yaml
myresume validate nieuw.yaml
myresume edit nieuw.yaml
```

Hetzelfde werkt voor [PDF met een tekstlaag](docs/PDF-IMPORT.md).
Bekijk de [herkende velden](docs/RECOGNITION.md) en vergelijk functies en
datums met de bron. Validatie controleert de structuur. Onduidelijke tekst
staat in afzonderlijke `# REVIEW: `-regels. Deze kunnen persoonsgegevens
bevatten en verdwijnen bij omzetting naar JSON. [Loop ze na in de editor](docs/IMPORT-REVIEW.md)
voordat je de YAML deelt. De import overschrijft geen bestanden.

Een DOCX mag maximaal 16 MiB groot zijn met maximaal 512 onderdelen en
32 MiB uitgepakte inhoud. De lezer begrenst de XML-diepte op 128 en het
aantal elementen op 200.000. Hij volgt geen externe relaties.

Voor [scans en oudere Word-bestanden](docs/IMPORT.md) zijn extra lokale
hulpmiddelen nodig. [OpenAI-suggesties](docs/AI-IMPORT.md) zijn optioneel.
Alleen met `--ai --allow-remote-ai` worden twijfelpassages extern verwerkt.

## Een YAML-CV bewerken

```sh
myresume edit
myresume edit resumes/dev.yaml --template modern
```

De experimentele editor opent het standaard-CV of het opgegeven YAML-bestand
in een eigen venster. Links bewerk je de tekst, rechts zie je het HTML-voorbeeld.
Bij een fout blijft het laatst geldige voorbeeld staan. **Save** of Ctrl+S
(op macOS ook Cmd+S) bewaart de tekst, ook als die nog ongeldig is. Bij een
externe wijziging weigert de editor het bestand te overschrijven.

**Export PDF** maakt van de huidige geldige tekst een nieuw PDF-bestand naast
het CV. Kies een vrije bestandsnaam. De YAML blijft ongewijzigd. Alleen voor
PDF-export heb je de renderer van `myresume setup` nodig.

Het venster vereist een desktop met WebView2 op Windows, WebKit op macOS
of GTK 3 en WebKitGTK 4.1 (vanaf 2.40) op Linux. De overige opdrachten
werken zonder grafische omgeving. De Linux-binary vereist glibc.

## Een CV controleren

Vanuit de werkmap controleer je standaard `resume.yaml`.
Met een bestandspad kun je ook een los CV controleren.

```sh
myresume validate
myresume validate resume.yaml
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
Daarin wijst `resume.default` naar het CV.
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
myresume init demo
cd demo
myresume build --format html
```

Open `resume-modern.html` in je browser. HTML werkt zonder installatie van een
renderer. Voer voor PDF eenmalig `myresume setup` uit met internettoegang.

```sh
myresume setup
myresume build
myresume template list
myresume build resume.yaml --format pdf --template modern
```

Met een configuratie voert `build` alle builds in volgorde uit. Kies er één
met `myresume build --name default`. Een ander bronbestand geldt voor de
hele selectie. Zo maakt `myresume build cv.nl.yaml --name default` onder
meer `cv.nl-modern.html`. De naam bestaat uit de bron zonder laatste
extensie, een streepje en de volledige templatenaam. Met `filename: profiel`
vervang je die hele stam. Alle geselecteerde resultaten worden voorbereid
voordat het eerste bestand wordt vervangen.

Zonder configuratie of met `--template` of `--format` voer je één losse build
uit. Laat je daarbij het formaat weg, dan krijg je bij een teksttemplate
alleen TXT. HTML- en Markdown-templates leveren dan HTML en bij een intacte
Chromium-installatie ook PDF. Combineer deze vlaggen niet met `--name`.
De build van `init` legt de beschikbare formaten vast. Voeg na een latere
installatie van Chromium zelf `pdf` toe aan `formats`.

Na afloop toont `build` het gebruikte configuratiebestand of de afwezigheid
daarvan, de CV-bron, de template en de herkomst ervan, de formaten en de
uitvoermap. `automatic` duidt op automatische formaatkeuze. Onder `Written`
staan alleen bestanden van deze build. Met `-v` zie je ook of een eerdere
`resume-modern.pdf` is blijven staan. Een geslaagde `build -q` geeft geen uitvoer.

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

### Platte tekst exporteren

Met `unicode` krijg je `resume-unicode.txt` met kaders zoals ┌─┐.
`ascii` gebruikt +, - en | voor de kaders. Beide bewaren je tekst in UTF-8
en gebruiken maximaal 80 kolommen. Bekijk de uitvoer met een lettertype
met vaste tekenbreedte. Alleen PDF vereist Chromium.

```sh
myresume build --template unicode
myresume build --template ascii --format txt,html,pdf,md
myresume build add retro --template ascii --format txt,md,html --filename cv
myresume build --name retro
```

### Markdown exporteren

Kies een Markdown-template voor een bewerkbare `resume-modern-md.md`. De eerste
twee voorbeelden werken zonder Chromium. Gebruik voor het tweede een eigen
JSON-bestand. Voor PDF is eerst `myresume setup` nodig.

```sh
myresume build resume.yaml --template modern-md --format md
myresume build cv.json --template modern-md --format md,html
myresume build --template modern-md --format md,html,pdf
```

Voeg een vaste Markdown-build toe met de volgende opdrachten.
Alleen de laatste opdracht maakt `resume-modern-md.md`.

```sh
myresume build add tekst --template modern-md --format md
myresume build list
myresume build --name tekst
```

Met `--filename profiel` bij het toevoegen wordt dit `profiel.md`.
Voor beide beheeropdrachten moet de configuratie al bestaan.
Met een HTML-template
zoals `modern` geeft `md` een fout. Gebruik voor `site` een HTML-template.
Voor `serve` kun je HTML- en teksttemplates kiezen.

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

## Word-documenten

Maak met `myresume build --template classic-docx --format docx` een
bewerkbare `resume-classic-docx.docx`. Voor een versie met kleuraccenten
kun je de build `word` in de startconfiguratie activeren en
`myresume build --name word` uitvoeren. Zie [Word-templates](docs/TEMPLATES.md#word-templates).

## Configuratie

De CLI kiest één bestand. Eerst komt `--config` (`-c`), daarna
`./config.yaml` en dan `~/.myresume/config.yaml`. Ontbreken beide
automatisch gezochte bestanden, dan gelden de ingebouwde waarden.
Een fout in het gekozen bestand stopt de opdracht. Instellingen worden
niet samengevoegd. Voor `build list` en `build add` is een lokaal of
expliciet gekozen bestand nodig.

Met alleen `resume.yaml` werken `validate`, `build` en `serve`. Elk
configuratiebestand vereist een niet-lege lijst `builds`. Verwijder bij een
upgrade `output.formats` en neem die formaten over in de build hieronder.
Gebruik `filename: resume` om de oude uitvoernamen te behouden. De CLI
migreert bestaande bestanden niet automatisch. Een expliciet gekozen
configuratiebestand (`-c`) moet bestaan. Ongeldige configuratie geeft een fout.

Zonder `publications` toont `myresume serve` de standaardbron met de gekozen
template op [de homepage](http://127.0.0.1:8080/). De startconfiguratie
hieronder legt die route expliciet vast. Pas de publicatie ook aan als je een
andere bron of template wilt tonen. Gebruik `publications: []` om alle routes
uit te schakelen.

```yaml
version: 1
resume:
  default: resume.yaml
templates:
  default: modern
  directory: templates
output:
  directory: .
builds:
  - name: default
    template: modern
    formats: [html]
server:
  host: 127.0.0.1
  port: 8080
  cache: true
publications:
  - slug: /
    resume: resume.yaml
    template: modern
```

## Twee CV's lokaal publiceren

Maak eerst de map `resumes/` aan. Kopieer het voorbeeld naar `resumes/dev.yaml` en
`resumes/public.yaml`. Pas per bestand de gegevens aan die je wilt delen.
Vervang de hele lijst `publications` in de configuratie door het volgende blok.

```yaml
publications:
  - slug: /developer
    resume: resumes/dev.yaml
    template: modern
  - slug: /public
    resume: resumes/public.yaml
    download: false
```

Vul bij `slug` het volledige URL-pad in, inclusief de eerste slash.
Bestaande configuraties met `path` blijven werken. Je kunt de sleutel
hernoemen naar `slug` zonder het adres te wijzigen. Gebruik per publicatie
één van beide namen. Houd `path` aan zolang je ook oudere versies gebruikt.

Met bijvoorbeeld `expires: "2027-03-31"` naast `slug` blijft de publicatie
tot en met die dag beschikbaar in UTC. Daarna geven de pagina en de
PDF-download beide een 404.

Start `myresume serve --open --watch`. Met `--open` opent de standaardbrowser
eenmaal de actieve homepage of anders het eerste actieve CV in de lijst.
In dit voorbeeld is dat [de ontwikkelaarsversie](http://127.0.0.1:8080/developer). Open ook
[het tweede CV](http://127.0.0.1:8080/public). Wijzig je één CV, dan
ververst met `--watch` alleen de bijbehorende HTML-pagina. Hiervoor moet
JavaScript aanstaan. Beide opties werken ook los van elkaar.

De browser gebruikt het luisteradres en de poort van de server. Bij
`0.0.0.0` of `::` gebruikt hij het lokale adres `127.0.0.1` of `[::1]`.
Zonder actieve pagina of als openen mislukt, blijft de server draaien.

Bekijk tijdelijk één bestand zonder de configuratie te wijzigen.

```sh
myresume serve resumes/dev.yaml --host 127.0.0.1 --port 9000 --download=false --open
```

Dit maakt één nieuwe publicatie op `/` zonder einddatum. Iedereen die de
server kan bereiken kan het CV bekijken. Lees meer over
[tijdelijke instellingen en toegang](docs/SERVE.md).

Na het starten zie je het luisteradres, de configuratie, het aantal
publicaties en per pad de template en geldigheid. Ook zie je of de PDF-cache
en bewaking aanstaan. UUID's worden in meldingen afgeschermd.

PDF-downloads staan standaard aan. Met Chromium verschijnt op HTML-pagina’s rechtsonder
**Download PDF**. De server maakt de PDF pas bij de eerste aanvraag, voor
`/developer` via `/developer/download` en voor de homepage via `/download`.
Zonder Chromium blijven HTML en tekst beschikbaar en geeft de downloadroute 503.
Herstart de server na `myresume setup` om de knop te zien.

In het voorbeeld verbergt `download: false` de knop op `/public` en geeft
`/public/download` een 404. Met `server.download` kies je de standaard voor
alle publicaties. Een expliciete `download` per publicatie heeft voorrang.
`MYRESUME_SERVER_DOWNLOAD` overschrijft beide instellingen. De vlag
`--download` of `--download=false` heeft de hoogste voorrang.

Met `--watch` meldt de server toevoegingen, wijzigingen, verwijderingen,
gewiste PDF-cache, uitval en herstel zodra de situatie verandert.
Een nieuw luisteradres geldt na een herstart. Voeg `-v` toe voor details
over de bewaking, rendertijd en het gebruik van de PDF-cache.

De lezer kiest per instelling eerst een expliciete CLI-waarde, daarna
een omgevingsvariabele zoals `MYRESUME_TEMPLATES_DEFAULT`, de publicatie,
de werkmap en ten slotte de standaardwaarde. `MYRESUME_OUTPUT_FORMATS` vervalt.
De template van een benoemde build staat vast. Relatieve bestandspaden in de YAML beginnen
bij de configuratiemap. Bij automatisch gekozen gebruikersinstellingen geldt
dat alleen voor templates. CV's, publicatiebronnen en uitvoer beginnen dan
bij de huidige map. Relatieve CLI- en omgevingspaden beginnen bij de
map waar je de opdracht start.

`init <map>` gebruikt de vaste startstructuur en leest bestaande configuratie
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
