# Tasks

## 1. Interactieve uitvoer

- [x] 1.1 Regel in `internal/cli` de witruimte per aanroep en de keuze tussen symbolen en tekst. Test hulp, versie, fouten, `--verbose`, `--quiet`, `--no-color`, beperkte en onbekende terminals en afzonderlijke omleiding van stdout en stderr. Controleer beide kanalen op exacte uitvoer en exitcodes.
- [x] 1.2 Pas actieblokken, succesmeldingen, waarschuwingen, fouten en tips aan. Test de gecombineerde terminalweergave van eerste en herhaalde `init`, `build`, `doctor` en `serve --watch` op uitlijning, symbolen, witregels met en zonder tip, directe uitvoer en afscherming van privégegevens.
- [x] 1.3 Werk de vlaghulp en ‘Meldingen en tips’ in `README.md` bij. Controleer met `go test ./internal/cli` en de hulptekst dat `--no-color` de symbolen uitschakelt en de interactieve witruimte behoudt.

## 2. Integratie

- [x] 2.1 Voer `go test ./...` uit en bouw vanaf de projectroot met `go build -o bin/ ./cmd/myresume`. Controleer dat `./bin/myresume.exe version` op Windows of `./bin/myresume version` elders `dev` meldt. Vergelijk in een tijdelijke werkmap de interactieve uitvoer van `init` en `build` met het ontwerp en controleer de tekstweergave met `--no-color`.
