# Proposal

## Why

Bij de lokale PDF-proef waren alle 36 waarden van het voorbeeld-CV vindbaar, maar platte tekst zette datums onderaan de pagina. Een gebruiker wil na import de juiste periodes bij elke baan en opleiding zien.

## What Changes

- Accepteer lokale tekst-PDF's via `myresume import cv.pdf -o nieuw.yaml` en gebruik de positie van tekst bij het bepalen van de leesvolgorde.
- Laat twijfelgevallen controleren en meld pagina’s die OCR nodig hebben. OCR zelf valt onder [import-scanned-resume](../2026-12-29-import-scanned-resume/proposal.md).
- Houd PDF-export, wachtwoordontgrendeling en het reconstrueren van de vormgeving buiten dit voorstel.

## Capabilities

### New Capabilities

- `pdf-resume-import`: tekst uit PDF-pagina’s in samenhang importeren en onleesbare pagina’s signaleren.

### Modified Capabilities

## Impact

Onderdeel van RM-106. Vereist [import-docx-resume](../2026-12-29-import-docx-resume/proposal.md) voor de CLI, veldherkenning en veilige YAML-uitvoer. Voegt een lokale PDF-lezer toe. De Chromium-installatie en de bronformaten van `validate` blijven gelijk.
