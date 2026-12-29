# Ontwikkelen aan myresume

Open de map `myresume` in VS Code. Houd persoonlijke CV's in een aparte
werkmap. De applicatierepository bevat alleen fictieve voorbeelden en
testgegevens. Controleer vóór elke commit de geselecteerde wijzigingen.

## OpenSpec, Ponytail en RTK

Gebruik PowerShell 7.4 of hoger en Node.js vanaf 22.20.0 met npm.
Voer vanuit de projectmap de volgende opdrachten uit.

```powershell
./install.ps1
openspec validate --all --strict
```

Het installatiescript gebruikt `npm ci` en `tools/package-lock.json`.
Je kunt het opnieuw uitvoeren om de vastgelegde versies te herstellen.
Het script vervangt `tools/node_modules` en vernieuwt de OpenSpec- en
Ponytail-skills in `.agents/skills`. Het installeert geen Codex CLI.
Het commando `openspec` werkt in de huidige PowerShell-sessie en in nieuwe
VS Code-terminals van dit project. Gebruik in andere terminals vanuit de
projectmap `./tools/node_modules/.bin/openspec`. De VS Code-taak
**OpenSpec: valideer** gebruikt dezelfde lokale CLI.

Open een nieuwe Codex-sessie in de projectmap en roep bijvoorbeeld
`$ponytail` of `$ponytail-review` aan. Dit werkt met je gewone Codex-account.

Start Codex vanuit de hoofdmap van het vertrouwde project. Codex leest
de drie Ponytail-hooks uit `.codex/hooks.json`. Controleer ze via `/hooks`
of **Settings → Hooks** en geef alleen toestemming als je ze vertrouwt.
De hooks gebruiken Node.js via `.codex/ponytail.cjs` en bewaren hun
status in `.codex/.ponytail/`. Deze status blijft buiten Git.
Installeer Ponytail niet ook als losse Codex-plugin om dubbele hooks te voorkomen.

### Compacte uitvoer met RTK

`./install.ps1` hergebruikt RTK 1.4.0 op PATH. Ontbreekt die versie, dan
downloadt het script de [vastgelegde release](https://github.com/rtk-ai/rtk/releases/tag/v1.4.0),
controleert de SHA-256 en installeert RTK in `tools/node_modules/.bin`.
De download ondersteunt Windows x64 en Linux en macOS op x64 en arm64.
Een bestaande installatie buiten het project blijft ongewijzigd.

Vraag in Codex bijvoorbeeld `$rtk vat de Go-testresultaten samen`.
De projectskill staat in [SKILL.md](../.agents/skills/rtk/SKILL.md).
Je kunt de opdrachten ook zelf uitvoeren.

```powershell
rtk --version
rtk git status
rtk go test ./...
```

Het script activeert geen automatische RTK-hook. Je kunt de melding
over `rtk init -g` negeren. Gebruik gewone Git- en Go-opdrachten voor
volledige uitvoer.

## Voorbeelden genereren

Bouw de dev-binary in de repository. Kies daarna zelf de map voor de
voorbeelden, bijvoorbeeld een lege map buiten de repository.

```powershell
go build -o bin/ ./cmd/myresume
$voorbeelden = (Resolve-Path ./tools/generate-examples.ps1).Path
Set-Location -LiteralPath 'D:\Temp'
& $voorbeelden
```

Onder `./myresume-examples/` vind je twee zelfstandige werkmappen met
`resume.yaml`, `config.yaml` en benoemde builds. In `builtin` staan de
resultaten van de zes ingebouwde templates. In `full-config/templates`
staan elf bewerkbare varianten, inclusief de CSS van de HTML-templates.
De uitvoer staat naast het CV. Het script gebruikt je bestaande Chromium.
Ontbreekt die, dan krijg je de overige formaten en exitcode 1.

Voer `& $voorbeelden` opnieuw uit om de uitvoer te vernieuwen met je eigen
aanpassingen. Behoud de lokale paden en de buildnamen `rm027-builtin-ascii`
en `rm027-local-html` waaraan het script de mappen herkent.

**Met `& $voorbeelden -Force` verwijder je beide voorbeeldmappen inclusief
eigen bestanden en wijzigingen** en maak je ze opnieuw aan. Onbekende
werkmappen en links worden geweigerd. Test dit vanuit de repository met
`./tools/test-generate-examples.ps1` in een tijdelijk profiel zonder Chromium.

## Go en tests

Gebruik Go 1.27 met de laatste patch. Bouw vanuit de repository en open
de hulp. Onder Windows is de bestandsnaam `myresume.exe`.

```sh
go build -o bin/ ./cmd/myresume
./bin/myresume --help
```

Zonder releasegegevens toont `./bin/myresume version` de versie `dev`.
Test de drie linkervariabelen met een aparte voorbeeldbuild in Bash of
PowerShell. Vervang op Windows de uitvoernaam in beide regels door
`bin/example.exe` (met `./` bij het uitvoeren).

```sh
go build -o bin/example -ldflags "-X main.version=v0.1.0 -X main.commit=abc1234 -X main.date=2026-12-27T12:00:00Z" ./cmd/myresume
./bin/example version
```

Controleer de module en de ontwikkelomgeving met Docker.

```sh
go mod verify
go mod tidy -diff
docker build --target dev -t myresume:dev .
docker run --rm --network none myresume:dev
docker run --rm --network none myresume:dev go test -race -count=1 ./...
```

In VS Code vind je de taken via **Tasks → Run Task**. De standaardbuild
schrijft naar `bin/`. De standaardtest voert `go test ./...` uit. Voor de
racecontrole is een geschikte C-compiler nodig. Gebruik die controle in
ieder geval op Linux. Voer na bronwijzigingen ook `go vet ./...` uit.

## Een testbuild ophalen

Open [CI op GitHub](https://github.com/mrkhme/myresume/actions/workflows/ci.yml)
en kies een geslaagde **push** op **main**. Controleer de commit en download
onder **Artifacts** de build voor je systeem. Log in bij GitHub voor de
download. Pak de zip uit in een lege map. De Unix-versies bevatten nog
een tar.gz om het uitvoerrecht te behouden.

De workflow test op Windows, Linux (met racecontrole) en macOS. De vijf
downloads worden op Linux gebouwd voor Windows amd64, Linux amd64 en arm64
en macOS (darwin) amd64 en arm64. Een succesvolle crossbuild bewijst op
zichzelf geen werking op die architectuur. Artifacts verlopen na 14 dagen.

Met een ingelogde GitHub CLI kun je de laatste geslaagde push als volgt
ophalen. `gh run download` pakt de buitenste zip uit. Stop bij een verlopen
download of een afwijkende checksum. De checksum controleert het bestand.
Controleer ook de herkomst van de run en vergelijk de volledige commit
in `version` met de geselecteerde SHA.

### Windows amd64 (PowerShell)

```powershell
$repo = 'mrkhme/myresume'
$run = gh run list -R $repo -w ci.yml -b main -e push -s success -L 1 --json databaseId,headSha | ConvertFrom-Json
if (!$run.databaseId) { throw 'Geen geslaagde push gevonden' }
$dir = New-Item -ItemType Directory -Path (Join-Path $env:TEMP ([guid]::NewGuid()))
gh run download $run.databaseId -R $repo -n myresume-windows-amd64 -D $dir.FullName
if ($LASTEXITCODE) { throw 'Download mislukt' }
$exe = Join-Path $dir.FullName 'myresume.exe'
$expected = (Get-Content (Join-Path $dir.FullName 'SHA256SUMS') -Raw).Split(' ')[0]
if ((Get-FileHash $exe -Algorithm SHA256).Hash -ne $expected) { throw 'Checksum wijkt af' }
$run.headSha
& $exe version
& $exe --help
```

### Linux amd64 (Bash)

```bash
set -euo pipefail
repo=mrkhme/myresume
read -r id sha < <(gh run list -R "$repo" -w ci.yml -b main -e push -s success -L 1 \
  --json databaseId,headSha --jq '.[0] | select(. != null) | [.databaseId,.headSha] | @tsv')
test -n "$id" && test -n "$sha" || exit 1
dir=$(mktemp -d)
gh run download "$id" -R "$repo" -n myresume-linux-amd64 -D "$dir"
cd "$dir"
tar -xzf myresume-linux-amd64.tar.gz
sha256sum -c SHA256SUMS
echo "$sha"
./myresume version
./myresume --help
```

Gebruik voor Linux arm64 `myresume-linux-arm64` in beide bestandsnamen.
Voor macOS kies je `myresume-darwin-amd64` of `myresume-darwin-arm64`
en controleer je de checksum met `shasum -a 256 -c SHA256SUMS`.

## Projectopzet

Volg de [Go-richtlijnen](https://go.dev/doc/modules/layout). Houd
`cmd/myresume/main.go` klein en plaats interne packages onder `internal/`.
Maak packages aan als er concrete functionaliteit is. Houd Cobra bij de
CLI en Viper bij de configuratie. Geef de overige code getypeerde waarden.
Gebruik kleine interfaces bij de aanroeper voor vervangbare onderdelen
zoals de PDF-renderer. Leg voor elk nieuw uitvoerformaat vast welke
invoer en welk gedrag bestaande templates mogen verwachten.

Voeg dependencies toe bij het eerste gebruik. De voorkeurslijst is
[Cobra](https://pkg.go.dev/github.com/spf13/cobra),
[Viper](https://pkg.go.dev/github.com/spf13/viper),
[YAML v4](https://pkg.go.dev/go.yaml.in/yaml/v4),
[jsonschema v6](https://pkg.go.dev/github.com/santhosh-tekuri/jsonschema/v6),
[chromedp](https://pkg.go.dev/github.com/chromedp/chromedp) en
[fsnotify](https://pkg.go.dev/github.com/fsnotify/fsnotify).
Gebruik de standaardbibliotheek voor HTML-templates, HTTP, JSON, logging,
embedded bestanden en tests. Valideer de volledige invoer vóór omzetting
naar structs en test dat extra velden een retourconversie overleven.

## Commits en versies

Selecteer de relevante bestanden in **Source Control** en kies **Generate
Commit Message** met GitHub Copilot. Controleer de Nederlandse tekst en
het type vóór het committen. De instructies staan in
[`.github/commit-instructions.md`](../.github/commit-instructions.md).
Bij squash-merges moet ook het uiteindelijke bericht dit formaat volgen.

Gebruik [Conventional Commits](https://www.conventionalcommits.org/en/v1.0.0/)
en [SemVer](https://semver.org/). Een fix verhoogt de patchversie, een
feature de minorversie en een incompatibele wijziging de majorversie.
Beschouw CLI-gedrag, configuratie, templatevelden en HTTP-routes als
publieke afspraken. De voorgestelde startversie is `v0.1.0`.

De [Release Please-configuratie](../release-please-config.json) is voorbereiding.
CI levert tijdelijke testbuilds zonder tags of releases. Bij de latere
releaseautomatisering hoort een release-PR met gecontroleerde changelog.
Gebruik de resulterende tag als bron voor alle distributies.
Start GoReleaser vanuit dezelfde
workflow na het aanmaken van de release, zodat publicatie niet afhankelijk
is van een tweede workflow die op een automatisch aangemaakte tag triggert.
Zie de [roadmap](ROADMAP.md) voor de distributiekanalen en controles.
