# Een PDF importeren

Gebruik een lokaal PDF-bestand en kies een nieuwe bestandsnaam.

```sh
myresume import cv.pdf -o nieuw.yaml
myresume validate nieuw.yaml
```

Controleer ook de inhoud van het resultaat. Bij twee banen met datums
rechts op dezelfde hoogte gebruikt de lezer de posities om de juiste
periode te vinden, zelfs als alle datums achteraan in de PDF staan.
Losstaande datums blijven als `# REVIEW: ` met paginanummer in de YAML.
Controleer bij kolommen, ontbrekende opsommingstekens of bijzondere
lettertypen ook de indeling van de tekst.

## Grenzen

- Tekstimport werkt offline zonder Chromium, Poppler of Tesseract.
- Het bestand mag maximaal 20 MiB, 50 pagina’s en 20.000 tekens per
  pagina bevatten. De PDF-lezer krijgt 30 seconden en maximaal 256 MiB
  lineair WebAssembly-geheugen. Sla een versleuteld bestand zelf eerst
  op als een leesbare PDF.
- Een lege pagina wordt overgeslagen. Een pagina met inhoud zonder
  bruikbare tekstlaag stopt de import, ook midden in het document.
  Gebruik voor scans `myresume import cv.pdf -o nieuw.yaml --ocr`.
  Een scan naast leesbare tekst op dezelfde pagina kan onopgemerkt blijven.

## Keuze van de lezer

De onderzochte Go-lezer ledongthuc/pdf kon bij de broncontrole het
uitpakken van streams onvoldoende begrenzen en kon diagnostiek rechtstreeks
naar de terminal sturen. De import gebruikt daarom de meegeleverde
WebAssembly-versie van PDFium via [go-pdfium](https://github.com/klippa-app/go-pdfium)
(MIT) en [wazero](https://github.com/tetratelabs/wazero) (Apache 2.0).
De lezer krijgt de bytes in het geheugen, geen aangekoppeld bestandssysteem
en geen uitvoerkanaal naar de terminal. Controleer bij distributie ook
de [licentietekst van PDFium](https://pdfium.googlesource.com/pdfium/+/refs/heads/main/LICENSE)
en de vermeldingen van de meegebouwde bibliotheken.

De proef met de lezer bouwde zonder CGO voor Windows amd64 en voor Linux
en macOS op amd64 en arm64. De tests in `internal/importer/pdf_test.go`
gebruiken synthetische PDF’s met accenten, anders geordende datums,
een lege pagina, een afbeelding en een beveiligingswoordenboek.
Voer ze uit met `go test ./internal/importer -run TestPDF`.
