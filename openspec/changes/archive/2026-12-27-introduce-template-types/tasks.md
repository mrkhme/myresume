# Tasks

## 1. Types herkennen en tonen

- [x] 1.1 Deel de typeherkenning tussen inventarisatie en selectie in `internal/render`. Test bronprioriteit, vrije namen, ontbrekende en dubbele hoofdbestanden, bewaakte paden en foutafhandeling zonder terugval bij een onbruikbare keuze.
- [x] 1.2 Voeg `TYPE` toe aan `template list`, pas CLI-hulp en `docs/TEMPLATES.md` aan en verifieer de kolomvolgorde, versies en één regel per naam in de CLI-tests.

## 2. Templates aanmaken

- [x] 2.1 Voeg `--type html|md` en de Markdown-bouwblokken toe aan `template init`. Test beide typen met en zonder `--flat`, inclusief de HTML-standaard, gelijke weergave per type en ongewijzigde bestanden bij een ongeldig type of bestaand doel.
- [x] 2.2 Beschrijf de nieuwe opties in CLI-hulp en `docs/TEMPLATES.md`. Controleer in een lege werkmap dat de voorbeelden alleen de genoemde bestanden maken en dat `template list` beide typen herkent.

## 3. Integratie

- [x] 3.1 Voer `go test ./...` uit en controleer dat bestaande HTML-builds en publicaties met lokale en ingebouwde templates blijven werken.
