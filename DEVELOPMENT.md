# Ontwikkelen aan myresume

Open de map `myresume` in VS Code. Houd persoonlijke CV's in een aparte
werkmap. De applicatierepository bevat alleen fictieve voorbeelden en
testgegevens. Controleer vóór elke commit de geselecteerde wijzigingen.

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
[`.github/commit-instructions.md`](.github/commit-instructions.md).
Bij squash-merges moet ook het uiteindelijke bericht dit formaat volgen.

Gebruik [Conventional Commits](https://www.conventionalcommits.org/en/v1.0.0/)
en [SemVer](https://semver.org/). Een fix verhoogt de patchversie, een
feature de minorversie en een incompatibele wijziging de majorversie.
Beschouw CLI-gedrag, configuratie, templatevelden en HTTP-routes als
publieke afspraken. De voorgestelde startversie is `v0.1.0`.

De [Release Please-configuratie](release-please-config.json) is voorbereiding.
Er draait nog geen publicatieworkflow. Bij de start van CI hoort een
release-PR met een gecontroleerde changelog. Gebruik de resulterende
tag als bron voor alle distributies. Start GoReleaser vanuit dezelfde
workflow na het aanmaken van de release, zodat publicatie niet afhankelijk
is van een tweede workflow die op een automatisch aangemaakte tag triggert.
Zie de [roadmap](ROADMAP.md) voor de distributiekanalen en controles.
