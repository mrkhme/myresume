# Tasks

## 1. Inlezen

- [x] 1.1 Lees één lokaal bestand in `internal/resume`. Test ontbrekende bestanden, mappen, lege invoer en onbekende extensies met tijdelijke paden.
- [x] 1.2 Decodeer één JSON-object. Test geneste dubbele sleutels, extra documenten, precisie van grote getallen en een syntaxfout met positie.
- [x] 1.3 Decodeer YAML en YML. Test dubbele sleutels, meerdere documenten, niet-tekstuele sleutels, ISO-datums, tekstuele jaartallen en ongeldige waarden.
- [x] 1.4 Vergelijk twee gelijkwaardige fictieve CV's uit YAML en JSON. Controleer bij een retourconversie de typen en waarden van geneste uitbreidingen binnen en buiten `custom`.

## 2. Schema en foutmeldingen

- [x] 2.1 Neem schema 1.11.0 met licentie en herkomst op. Verifieer de blob met `git hash-object --no-filters` en test compilatie vanuit de executable zonder externe bestanden.
- [x] 2.2 Valideer de volledige boom tegen Draft-07 met formaatcontrole. Test beide init-varianten, toegestane extra velden, een numeriek vaardigheidsniveau en een onvolledige profiel-URL.
- [x] 2.3 Sorteer en ontdubbel fouten. Controleer bij twee onafhankelijke fouten de veldpaden, de oorzaak en de afwezigheid van herkenbare testwaarden, ook bij parsefouten.

## 3. CLI

- [x] 3.1 Registreer `validate [bestand]` en `--config/-c`. Test de helptekst, ongeldige argumenten, de standaardbron, omgevingsvariabele, externe configuratie en een expliciet CV zonder masterbestand.
- [x] 3.2 Test stdout, stderr en exitcodes voor succes, fout, quiet en verbose. Controleer dat een fout niet dubbel verschijnt.
- [x] 3.3 Documenteer opdrachten, ondersteunde extensies, schemaversie en datumvoorbeelden in README. Voer de voorbeelden uit in een tijdelijke werkmap.

## 4. Integratie

- [x] 4.1 Test de gebouwde executable zonder netwerk of setup met een geldige en een ongeldige invoer. Controleer dat ook een externe schemaverwijzing geen netwerkverzoek veroorzaakt en vergelijk de werkmap voor en na validatie.
- [x] 4.2 Controleer gofmt, go mod tidy -diff, go vet, go test en de drie CI-platforms. Werk alleen de geverifieerde roadmapregels bij.
