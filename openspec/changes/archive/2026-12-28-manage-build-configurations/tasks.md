# Tasks

## 1. Builds bekijken en toevoegen

- [x] 1.1 Voeg na `support-named-builds` het subcommando `build list` toe. Test in `internal/cli` de kolommen, volgorde, berekende en expliciete namen, `-q`, `-c`, ontbrekende configuratie en gebruik zonder Chromium of gegenereerde bestanden.
- [x] 1.2 Voeg in `internal/config` één build veilig toe aan de bestaande YAML. Test met `go test ./internal/config` het behoud van opmerkingen, regeleinden, toegangsrechten, relatieve paden en overige instellingen. Controleer dat tijdelijke waarden niet worden opgeslagen en fouten of tussentijdse wijzigingen geen inhoud verloren laten gaan.
- [x] 1.3 Koppel `build add` aan de gedeelde validatie. Test met `go test ./internal/cli` verplichte argumenten, meerdere formaten, optionele `--filename`, ongeldige combinaties, dubbele namen en uitvoerconflicten. Controleer dat de rechtstreekse build van `list.yaml` blijft werken.
- [x] 1.4 Werk de CLI-hulp en README bij. Controleer of de voorbeelden voor toevoegen, opvragen en selecteren dezelfde buildnaam en uitvoernaam gebruiken.

## 2. Integratie

- [x] 2.1 Draai `go test ./...` en bouw vanaf de projectroot met `go build -o bin/ ./cmd/myresume`. Controleer dat `./bin/myresume.exe version` op Windows of `./bin/myresume version` elders `dev` meldt. Voer in een tijdelijke nieuwe werkmap achtereenvolgens `build add tekst --template modern-md --format md`, `build list` en `build --name tekst` uit. Alleen de laatste opdracht mag `resume-modern-md.md` aanmaken.
