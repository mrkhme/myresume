# Proposal

## Why

Een geïmporteerd CV kan aan het schema voldoen terwijl een periode of functie nog onduidelijk is. Bij een lang CV zijn de controleopmerkingen van RM-106 gemakkelijk te missen.

## What Changes

- Toon in `myresume edit <bestand>` hoeveel controleopmerkingen nog in de YAML staan en laat de gebruiker er met het toetsenbord naartoe springen.
- De gebruiker corrigeert de tekst en verwijdert afgehandelde opmerkingen zelf. Opslaan blijft expliciet.
- Geen toegang tot het oorspronkelijke Word- of PDF-bestand, automatische correcties of apart beoordelingsbestand.

## Capabilities

### New Capabilities

- `resume-import-review` helpt gebruikers openstaande importopmerkingen in YAML te vinden en af te handelen.

### Modified Capabilities

## Impact

Vereist `import-docx-resume` voor de markering en `prototype-local-editor` (RM-105) voor het lokale venster. Raakt de editorweergave en YAML-verwerking voor het voorbeeld. Importeren blijft ook zonder grafische omgeving werken.
