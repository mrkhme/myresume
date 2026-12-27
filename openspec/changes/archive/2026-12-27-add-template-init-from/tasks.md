# Tasks

## 1. Ingebouwde bronnen en lokale export

- [x] 1.1 Leg de huidige weergave van `modern` vast in renderertests, splits de bron in secties, gedeelde definities en CSS en controleer dat projecten, datums, foto's en afdrukstijlen behouden blijven.
- [x] 1.2 Voeg export vanuit de ingebouwde bronnen toe aan `internal/render`. Test de vier bestandsstructuren, vergelijk HTML-inhoud en stijlen en controleer identieke Markdown bij volledige en ontbrekende secties. Test ook dat lokale bewerkingen de ingebouwde bron ongemoeid laten.

## 2. CLI en gebruik

- [x] 2.1 Voeg `--from` toe aan `template init` en werk de help bij. Test beide bronnen met en zonder `--flat`, een lokale naamgenoot, een aangepaste doelmap zonder CV en behoud van configuratie en bestaand gedrag.
- [x] 2.2 Test dat een lege, onbekende of uitsluitend lokale bron, expliciete `--type`, ongeldige argumenten en bestaande doelen een fout opleveren zonder bestanden te wijzigen.
- [x] 2.3 Documenteer de vier varianten in `docs/TEMPLATES.md`. Voer de voorbeelden uit, bouw met de nieuwe templates en vink het roadmap-item na verificatie af.

## 3. Integratie

- [x] 3.1 Controleer het gecombineerde resultaat met `go test ./...` en `openspec validate --all --strict`.
