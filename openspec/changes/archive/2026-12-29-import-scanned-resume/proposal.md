# Proposal

## Why

Een scan zonder tekstlaag blijft bij gewone PDF-import onleesbaar. Gebruikers moeten zulke pagina’s lokaal kunnen herkennen en de uitkomst gericht kunnen controleren.

## What Changes

- Bied `myresume import scan.pdf -o nieuw.yaml --ocr` aan voor gescande PDF’s.
- Pas OCR alleen toe op pagina’s die tekstherkenning vereisen en markeer de herkende gegevens voor controle.
- Geef gerichte hulp als lokale software of taalgegevens ontbreken. Geen automatische installatie, clouddienst, losse afbeeldingsbestanden of handschriftherkenning.

## Capabilities

### New Capabilities

- `scanned-resume-import`: op verzoek scanpagina’s in een PDF lokaal uitlezen en met tekstpagina’s combineren.

### Modified Capabilities

## Impact

Onderdeel van RM-106. Vereist [import-pdf-resume](../2026-12-29-import-pdf-resume/proposal.md) voor paginaselectie en leesvolgorde en daarmee [import-docx-resume](../2026-12-29-import-docx-resume/proposal.md) voor herkenning en uitvoer. Alleen de OCR-route vraagt lokaal geïnstalleerde hulpmiddelen.
