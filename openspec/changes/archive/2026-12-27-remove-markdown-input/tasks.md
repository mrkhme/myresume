# Tasks

## 1. CV-bronnen

- [x] 1.1 Verwijder de Markdown-lezer en pas de extensiemelding aan. Test in internal/resume dat .md en .MD met en zonder kop falen zonder veldwaarden te tonen en dat YAML, YML en JSON geldig blijven.
- [x] 1.2 Zet bestaande site-tests om naar YAML. Test weigering bij validate, validate --all met geconfigureerde bron, build, site en serve. Controleer dat de mapscan losse .md-bestanden negeert en dat er geen uitvoer verandert bij een geweigerde bron.
- [x] 1.3 Werk CLI-hulp, README en documentatie bij met een migratievoorbeeld. Valideer het resulterende YAML-bestand en controleer de geconfigureerde publicatie.

## 2. HTML-templates

- [x] 2.1 Verwijder `markdownSource` uit de functiemap, modern en de starter. Test platte weergave, veilige expliciete Markdown-opmaak en een fout bij een verouderd lokaal template.
- [x] 2.2 Beschrijf in docs/TEMPLATES.md de aanpassing van platte en samengestelde lokale templates. Bouw beide voorbeelden met YAML en controleer hun profielweergave.

## 3. Integratie

- [x] 3.1 Draai `go test ./...` en controleer dat de volledige suite slaagt.
