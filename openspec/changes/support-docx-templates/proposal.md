# Proposal

## Why

Wie een bewerkbaar CV in Word nodig heeft, wil zelf in Word bepalen welke velden verschijnen en hoe alinea’s en tabellen eruitzien. De bestaande DOCX-proef genereert vaste voorbeeldtekst en kan nog geen eigen Word-document invullen.

## What Changes

- Herken `index.docx` als hoofdbestand. Maak een minimale template met `myresume template init brief --type docx` en ondersteun het kopiëren van ingebouwde DOCX-bronnen met `--from`.
- Vul een gevalideerd YAML- of JSON-CV offline in met veldverwijzingen, voorwaarden en herhalingen voor alinea’s en tabelrijen. Behoud de bewerkbare Word-opmaak.
- Ondersteun expliciet `docx` bij een directe of benoemde build met een DOCX-template. Weiger ongeldige documenten en onverenigbare formaten vóór het schrijven.
- Geen conversie van of naar HTML, Markdown of PDF, geen publicatie via `serve` of `site` en geen nieuwe ingebouwde ontwerpen in deze wijziging.

## Capabilities

### New Capabilities

- `docx-rendering` bepaalt hoe een Word-template veilig een bewerkbaar CV oplevert.

### Modified Capabilities

- `resume-templates` breidt typeherkenning, aanmaken en kopiëren uit met DOCX.

## Impact

Deze wijziging bouwt voort op de formaatkeuze, bestandsnamen en gedeelde invoer van `support-named-builds`. Ze raakt `internal/render`, `internal/config`, `internal/cli`, tests en de template- en builddocumentatie. De CLI heeft geen Word, Chromium of externe converter nodig. `add-builtin-docx-templates` kan hierna ontwerpen toevoegen.
