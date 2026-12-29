# Tasks

## 1. Controlepunten in de editor

- [x] 1.1 Geef voor het actuele voorbeeld de regels met controleopmerkingen terug. Test met `go test ./internal/editor` identieke opmerkingen, eindcommentaar, CRLF, meerregelige tekst en aangehaalde waarden.
- [x] 1.2 Voeg de knop met telling toe en documenteer `# REVIEW: ` in de editorhandleiding. Controleer met het toetsenbord de volgorde, terugkeer naar het eerste punt en herstel na een YAML-fout.

## 2. Import en correctie

- [x] 2.1 Importeer een synthetisch DOCX met twee twijfelgevallen. Open het resultaat met `myresume edit`, corrigeer één punt en controleer dat pas na opslaan en heropenen één punt overblijft. Controleer dat de opmerkingen ontbreken in het HTML-voorbeeld en de geëxporteerde PDF.
