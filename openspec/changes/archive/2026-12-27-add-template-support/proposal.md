# Proposal

## Why

Gebruikers willen vóór de build weten welk template gekozen wordt. De webpagina en de PDF moeten ook zonder server toegang hebben tot dezelfde lokale bronnen.

## What Changes

- Voeg `templates list` toe met naam, versie en herkomst van de effectieve templates.
- Ondersteun optionele `print.html` en lokale afbeeldingen en stijlen in web- en printtemplates.
- Houd versiebeheer op afstand, installatie en het kopiëren van losse mappen buiten deze wijziging.

## Capabilities

### New Capabilities

- `resume-templates` — ontdek templates en verwerk lokale bestanden voor scherm en afdruk.

### Modified Capabilities

Geen.

## Impact

Bouw voort op de zoekvolgorde van `add-html-build`. Lever de weergaven en bronpaden aan `add-serve` en `add-pdf-build`. Gebruik de bestaande configuratielezer.
