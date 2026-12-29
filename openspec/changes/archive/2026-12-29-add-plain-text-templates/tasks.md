# Tasks

## 1. Teksttemplates

- [x] 1.1 Registreer beide vaste templates, behoud lokale voorrang en beschrijf ze in `docs/TEMPLATES.md`. Test lijst, typekeuze, een gelijknamige lokale template en afwijzing van kopiëren zonder schrijfacties.
- [x] 1.2 Maak één formatter voor beide kaders. Vergelijk volledige voorbeelduitvoer in `go test ./internal/render` voor secties, lege waarden, uitgelijnde lijsten, regelomloop, brede en samengestelde tekens, links en weglaten van privévelden en besturingscodes.

## 2. Build en export

- [x] 2.1 Ondersteun TXT in configuratie, formaatcontrole, planning, bestandsuitvoer en CLI-hulp. Werk README en tips bij. Test directe en benoemde builds, `build add`, `build list`, `doctor`, automatische TXT-keuze en behoud van bestaande bestanden bij een ongeldige combinatie met `go test ./internal/config ./internal/cli`.
- [x] 2.2 Leid HTML, Markdown en afdruk af van dezelfde tekst. Test veilige weergave van HTML en backticks, uitvoer zonder Chromium en het ontbreken van ongevraagde bestanden. Controleer met een echte PDF van 80 kolommen dat de kaders passen en de tekst leesbaar blijft.

## 3. Publicaties

- [x] 3.1 Serveer de TXT-bytes op de slug, behoud de PDF-route en beperk knop en eventuele live reload tot HTML. Werk status en `docs/SERVE.md` bij met een curl-voorbeeld. Test GET, HEAD, gemengde publicaties, bewaking, verloop, caching en uitgeschakelde of ontbrekende PDF-functionaliteit met `go test ./internal/server ./internal/cli`.
- [x] 3.2 Controleer de afstemming met RM-072, RM-059 en de DOCX-specificatie. Verifieer dat de HTML-knop, kopieerbare templates en de beperking van `site` tot HTML-templates intact blijven.

## 4. Integratie

- [x] 4.1 Draai `openspec validate --all --strict` en `go test ./...`. Bouw met `go build -o bin/ ./cmd/myresume` en controleer dat `./bin/myresume.exe version` op Windows of `./bin/myresume version` elders `dev` meldt.
