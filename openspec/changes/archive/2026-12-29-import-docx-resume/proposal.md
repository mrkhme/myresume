# Proposal

## Why

RM-106 moet iemand met een bestaand Word-CV een bruikbaar eerste YAML-bestand geven. Een geldige structuur alleen biedt geen zekerheid dat de juiste werkgever bij de juiste periode staat.

## What Changes

- Introduceer `myresume import cv.docx -o nieuw.yaml` voor lokale, enkelkoloms Nederlandse en Engelse CV's.
- Herken persoonsgegevens, werk, opleidingen, vaardigheden en talen. Bewaar twijfel en ongeplaatste tekst als controlepunten in YAML.
- Controleer het geschreven formaat vooraf tegen JSON Resume 1.11.0 en bescherm bestaande bestanden.
- Laat opmaakreproductie, complexe indelingen, PDF, DOC, OCR, AI en de editor buiten deze change.

## Capabilities

### New Capabilities
- `resume-import` verwerkt een lokaal document tot een controleerbaar YAML-CV.

### Modified Capabilities

## Impact

Zelfstandig startpunt voor RM-106. Hergebruik de CLI, YAML-bibliotheek en validator. De import vereist geen Word, RM-049, editor of DOCX-export. De bestaande opdrachten blijven uitsluitend hun huidige CV-bronnen accepteren.
