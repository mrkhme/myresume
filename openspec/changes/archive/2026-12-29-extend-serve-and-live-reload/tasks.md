# Tasks

## 1. Tijdelijk serveren

- [x] 1.1 Voeg bestandskeuze, slug, host, template, download en cache toe aan de gedeelde laadstap voor starten en herladen. Werk help en `docs/SERVE.md` bij. Test standaardwaarden, expliciete booleans, voorrang, meerdere publicaties, lege lijsten, verloop, relatieve paden bij `-c` en ongewijzigde configuratie met `go test ./internal/cli ./internal/config`.
- [x] 1.2 Voeg `--open` toe en beschrijf de pagina- en adreskeuze in de README. Test met een vervangbare browserstarter de platformaanroep, veilige URL’s, wildcard en IPv6, nul of meerdere actieve publicaties, een bezette poort, mislukte browserstart en één aanroep per start.

## 2. Live reload

- [x] 2.1 Geef bewaakte HTML per versie een herkenningsteken en laat alleen de geopende gewijzigde pagina verversen. Test met `go test ./internal/server` de eerste pagina, GET en HEAD, gerichte vernieuwing, fout en herstel, ingetrokken routes, behoud van PDF-cache en afwezigheid van het script buiten bewaakte HTML.
- [x] 2.2 Werk de instructies voor `--watch` en `--open` bij. Controleer in een browser met twee CV’s dat opslaan, een validatiefout en herstel alleen de betrokken pagina verversen, zonder extra tabblad of PDF-aanvraag.

## 3. Integratie

- [x] 3.1 Draai `openspec validate --all --strict` en `go test ./...`. Bouw met `go build -o bin/ ./cmd/myresume` en controleer dat `./bin/myresume.exe version` op Windows of `./bin/myresume version` elders `dev` meldt.
