# Tasks

## 1. Configuratie en initialisatie

- [x] 1.1 Vervang `output.formats` in `internal/config` door verplichte `builds` in aanwezige configuraties. Werk configuratievoorbeelden en testgegevens bij. Test ontbrekende configuratie, oude velden, ongeldige lijstitems, dubbele namen, padveiligheid en onafhankelijke publicaties met `go test ./internal/config`.
- [x] 1.2 Pas de startconfiguratie, padcontroles, voorbeeldbuild en uitleg van `init` aan. Test met en zonder Chromium, na setup en bij herhaling op overeenkomst tussen de actieve formaten en `resume-modern.*`, behoud van bestaande bestanden en afwezigheid van optionele mappen met `go test ./internal/workspace ./internal/cli -run 'Init|Repeat|Conflicts'`.

## 2. Selectie en uitvoer

- [x] 2.1 Ondersteun alle builds, `--name` en eenmalige builds in `internal/cli`. Deel selectie, naamgeving en controles met `doctor`. Test voorrang van bronpaden, incompatibele vlaggen, ontbrekende namen, configuratie zonder renderer en losse CV’s met `go test ./internal/cli -run 'Build|Doctor'`.
- [x] 2.2 Bereid alle gekozen uitvoer vóór het schrijven voor, bescherm invoer en meld effectieve instellingen en resultaten per build. Test dubbele doelen, eigen bestandsnamen, ontbrekende Chromium bij geselecteerde PDF, defecte tweede template, privégegevens, tips en `--quiet` met `go test ./internal/cli`.
- [x] 2.3 Werk CLI-hulp, README, templatehandleiding en getroffen werkmapvoorbeelden bij. Controleer voorbeelden voor de volledige lijst, `--name`, bestandsargumenten en directe `--format` en `--template` tegen de verwachte uitvoernamen.

## 3. Integratie

- [x] 3.1 Draai `go test ./...`, bouw vanaf de projectroot met `go build -o bin/ ./cmd/myresume` en verifieer `dev` met `./bin/myresume.exe version` op Windows of `./bin/myresume version` elders. Controleer in een tijdelijke werkmap dat `init`, `doctor`, `build` en `build --name default` dezelfde doelen gebruiken.
