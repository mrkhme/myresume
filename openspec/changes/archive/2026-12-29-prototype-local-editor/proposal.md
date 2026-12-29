# Proposal

## Why

RM-105 onderzoekt of je een YAML-CV naast het opgemaakte resultaat kunt bewerken in één klein Go-programma. Het grootste risico is dat een ontbrekende grafische bibliotheek ook bestaande CLI-opdrachten verhindert.

## What Changes

- Beproef `myresume edit [bestand]` in één executable met een native venster en de systeem-WebView. Toon YAML met syntaxiskleuren naast een live HTML-voorbeeld.
- Houd bewerken, expliciet opslaan en PDF-export via een knop gescheiden.
- Toets eerst op vijf platformdoelen of de CLI zelfstandig blijft werken. Meet de extra bestandsgrootte met 2 MiB als streefwaarde per doel.
- Beperk de proef tot één CV en een HTML-template. Een algemene API, wijzigingen aan `serve`, een eigen browserengine, een losse editorinstallatie en een volledige beheerinterface vallen buiten de proef.

## Capabilities

### New Capabilities

- `resume-editing` beschrijft lokaal bewerken en het gedrag bij ontbrekende grafische voorzieningen.

### Modified Capabilities

Geen.

## Impact

De proef raakt de CLI, YAML-invoer uit geheugen, de bestaande HTML- en PDF-rendering en mogelijk de buildstraat. De huidige downloadformaten en CLI-contracten blijven geldig. De proef kan onafhankelijk van RM-093, DOCX en het runtime-image starten. Controleer bij het runtime-image dezelfde afhankelijkheden voordat een nieuwe build wordt verspreid.
