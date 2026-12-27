# Tasks

## 1. Startpunt en hulp

- [ ] 1.1 Voeg Cobra toe en maak de procesingang en een testbare opdrachtboom met eigen uitvoerkanalen. Controleer dat `go build -o bin/ ./cmd/myresume` slaagt.
- [ ] 1.2 Implementeer hulp en foutafhandeling. Test zonder argumenten, met `-h`, met `--help` en met een onbekende opdracht of vlag. Controleer stdout, stderr en resultaatcode per geval.
- [ ] 1.3 Werk de instructies voor de eerste build in DEVELOPMENT.md bij en voer de gedocumenteerde helpopdracht uit.

## 2. Versie-informatie

- [ ] 2.1 Implementeer `version` met lokale standaardwaarden en runtimegegevens. Test alle velden, opdrachthulp en afwijzing van extra argumenten.
- [ ] 2.2 Koppel de drie linkervariabelen en documenteer een voorbeeldbuild. Bouw een tweede binary met de voorbeeldgegevens uit de specificatie en controleer de waarden in stdout.

## 3. Diagnostiek

- [ ] 3.1 Voeg Viper en de algemene opties toe. Test korte en lange vlaggen, de onderlinge uitsluiting van verbose en quiet en twee opeenvolgende aanroepen zonder gedeelde instellingen.
- [ ] 3.2 Koppel slog aan stderr. Test dat stdout bij alle modi gelijk blijft, dat stille modus fouten behoudt en dat `--no-color` uitvoer zonder ANSI-codes geeft.
- [ ] 3.3 Beschrijf de opties in de ingebouwde hulp en verifieer dat `myresume --help` de beschikbare vlaggen en `version` noemt.

## 4. Integratie

- [ ] 4.1 Voer de gebouwde CLI buiten de repository uit in een lege tijdelijke map. Controleer offline hulp, versie, werkelijke procescodes en ongewijzigde mapinhoud zonder setup.
- [ ] 4.2 Controleer dat `gofmt -l cmd internal` niets meldt en dat `go mod tidy -diff`, `go mod verify`, `go vet ./...` en `go test ./...` slagen.
