# Tasks

## 1. Ingebouwde ontwerpen

- [x] 1.1 Maak en registreer `modern-docx` en `classic-docx` met eigen Word-stijlen en dezelfde veldselectie. Test met `go test ./internal/render` de secties, geneste lijsten, ontbrekende waarden, stijlverschillen, verborgen gegevens en de gelijkwaardige uitvoer van beide lokale kopieën.
- [x] 1.2 Werk CLI-hulp, het uitgecommentarieerde Word-voorbeeld in `internal/workspace/config.yaml`, README en `docs/TEMPLATES.md` bij. Controleer met `go test ./internal/workspace ./internal/cli` dat `init` geen DOCX genereert, dat beide ontwerpen in de lijst staan en dat kopiëren, direct bouwen en benoemde builds de verwachte bestanden opleveren.

## 2. Eindcontrole

- [ ] 2.1 Draai `go test ./...`, bouw met `go build -o bin/ ./cmd/myresume` en controleer dat `./bin/myresume.exe version` op Windows of `./bin/myresume version` elders `dev` toont. Genereer met beide ontwerpen een kort en meerpagina-CV. Open de resultaten in Word, wijzig tekst, sla op en heropen zonder herstelmelding. Controleer afbreking, uitlijning en bewerkbare lijsten en leg de uitkomst vast in `docs/DOCX.md`.
