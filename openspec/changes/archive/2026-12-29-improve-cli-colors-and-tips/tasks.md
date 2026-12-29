# Tasks

## 1. Volledige meldingen in kleur

- [x] 1.1 Kleur de foutmelding van de CLI en de diagnosewaarden van doctor. Test kleurgrenzen, vroege argumentfouten, afscherming, kleurondersteuning en alle terugvalgevallen met `go test ./internal/cli`. Beschrijf de werking van `NO_COLOR` en `--no-color` in de README.

## 2. Meer afwisseling in tips

- [x] 2.1 Breid de tips uit bij build add, build list, template list en validate --all. Controleer met CLI-tests de kandidaten, voorrang, lege lijsten, passende formaten, uitvoerkanalen en maximaal één tip. Voeg voorbeelden toe aan de README.
- [x] 2.2 Behoud configuratie en relevante bron in vervolgopdrachten. Test expliciete paden, afgeschermde waarden en onveilige shelltekens in bestaande en nieuwe tips met `go test ./internal/cli`.

## 3. Integratie

- [x] 3.1 Controleer de gecombineerde wijziging met `openspec validate --all --strict` en `go test ./...`. Bouw met `go build -o bin/ ./cmd/myresume` en controleer dat `./bin/myresume.exe version` op Windows of `./bin/myresume version` elders `dev` meldt.
