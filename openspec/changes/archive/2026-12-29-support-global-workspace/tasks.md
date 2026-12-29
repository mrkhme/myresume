# Tasks

## 1. Configuratie kiezen

- [x] 1.1 Stem de werkmapspecificatie af op de wijzigingen voor optionele mappen en benoemde builds. Controleer met geïsoleerde gebruikersmappen dat lokale startbestanden, voorbeeldnamen en geldige builds behouden blijven.
- [x] 1.2 Implementeer selectie en padbasissen in `internal/config`. Test expliciete, lokale, globale en ontbrekende configuratie, foutgevallen, absolute paden en voorrang van vlaggen en omgeving met `go test ./internal/config`. Documenteer de zoekvolgorde in README.md.
- [x] 1.3 Controleer met CLI-tests dat build, validate inclusief `--all`, doctor en serve inclusief `--watch` de juiste bestanden gebruiken. Test ontbrekende, expliciete en lege publicaties en beschrijf ze in docs/SERVE.md. Controleer dat buildbeheer geen impliciete globale wijzigingen doet.

## 2. Initialisatie en templates

- [x] 2.1 Pas `internal/workspace` en de startconfiguratie aan. Test met `go test ./internal/workspace` de twee locaties, aangepaste bron, herhaling, behoud van uitvoer, padconflicten en ontsnapping via absolute paden, oudermappen en koppelingen vóór setup.
- [x] 2.2 Ondersteun `init [directory]` met passende hulp en feedback. Test zonder doel de lokale blokkade, een tweede CV, HTML met en zonder PDF en `--setup`. Controleer ook `init .`, expliciete doelen en ongeldige argumenten met `go test ./internal/cli`. Werk README.md en de beschrijving van RM-043 bij.
- [x] 2.3 Controleer de bestaande template-export en pas waar nodig de padkeuze en melding aan. Test globale, lokale en expliciete bestemmingen, absolute succesmelding en behoud bij conflicten. Verifieer het voorbeeld in docs/TEMPLATES.md.

## 3. Integratie

- [x] 3.1 Draai `go test ./...` en `openspec validate --all --strict`. Bouw vanaf de projectroot met `go build -o bin/ ./cmd/myresume` en controleer dat `./bin/myresume version` (Windows `./bin/myresume.exe version`) `dev` meldt.
- [x] 3.2 Probeer met de dev-binary twee tijdelijke CV-mappen en één geïsoleerde gebruikersmap. Controleer gedeelde template-export, gescheiden CV's en uitvoer, ongewijzigde bestanden bij herhaling en zelfstandige lokale configuratie. Vink RM-043 na geslaagde controles af.
