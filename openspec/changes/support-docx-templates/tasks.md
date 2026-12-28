# Tasks

## 1. Word-templates beheren

- [x] 1.1 Breid na `support-named-builds` de detectie, bronkeuze, afhankelijkheden en lijst uit met `index.docx`. Controleer in `go test ./internal/render ./internal/cli` de bronvolgorde, versie en conflicten tussen twee of drie hoofdbestanden.
- [x] 1.2 Voeg de minimale Word-template en binaire kopieerroute toe. Werk CLI-hulp en `docs/TEMPLATES.md` bij. Test `--type docx`, `--from` met een ingebouwde testbron, `--flat`, exclusieve opties en behoud van bestaande doelen.

## 2. Word-documenten invullen

- [x] 2.1 Implementeer begrensd lezen en schrijven van DOCX-pakketten in `internal/render`. Leg grenzen en veilig gebruik vast in `docs/DOCX.md`. Test met geldige en beschadigde ZIP- en XML-onderdelen, onveilige paden, externe relaties, actieve inhoud en overschreden limieten.
- [x] 2.2 Ondersteun veldpaden en geneste blokken voor alinea’s en tabelrijen. Documenteer de toegestane syntaxis met voorbeelden. Controleer met `go test ./internal/render` gesplitste markeringen, speciale tekens, lijsten, stijlen, ontbrekende waarden, privénote, ongeldige grenzen en begrensde herhaling.

## 3. Build en verificatie

- [x] 3.1 Koppel expliciet `docx` aan de gedeelde formaatcontrole, `doctor` en de uitvoer van directe en benoemde builds. Actualiseer hulp, tips, README en de test die `docx` als onbekend formaat gebruikt. Test met `go test ./internal/config ./internal/cli` naamgeving, selectie, afwijzing van ongeldige combinaties en publicaties, en behoud van alle bestanden bij een fout in de laatste build.
- [x] 3.2 Voer `go test ./...` uit, bouw met `go build -o bin/ ./cmd/myresume` en controleer dat `./bin/myresume.exe version` op Windows of `./bin/myresume version` elders `dev` meldt. Maak een lokale Word-template en bouw offline met de dev-binary.
- [ ] 3.3 Bewerk de template in Word en bouw opnieuw met een fictief meerpagina-CV met alinea’s, lijsten en tabelrijen. Open het resultaat zonder herstelmelding, wijzig tekst, sla op en controleer opmaak en inhoud na heropenen. Noteer de uitkomst, het platform en de Word-versie in `docs/DOCX.md`.
