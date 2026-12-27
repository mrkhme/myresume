# Tasks

## 1. Werkmapcontrole

- [x] 1.1 Deel de formaatkeuze met build en test automatische en expliciete keuzes met en zonder Chromium.
- [x] 1.2 Registreer doctor met offline controles en rapport. Test configuratie, omgeving, bron, template, privacy, uitvoerkanalen, exitcodes en ongewijzigde bestanden in geïsoleerde werkmappen.
- [x] 1.3 Beschrijf de gecontroleerde onderdelen en beperkingen in README en opdrachthulp. Controleer het voorbeeld en `myresume doctor --help`.

## 2. Integratie

- [x] 2.1 Draai `go test ./...` en `openspec validate add-doctor-command --strict`. Bouw met `go build -o bin/ ./cmd/myresume` en controleer dat `./bin/myresume version` op het doelplatform `dev` toont.
