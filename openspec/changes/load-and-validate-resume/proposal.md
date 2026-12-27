# Proposal

## Why

Na `myresume init` kan een gebruiker een CV bewerken, maar nog niet controleren of het door andere JSON Resume-tools gelezen kan worden. Vroege feedback per veld helpt problemen oplossen voordat een CV wordt gegenereerd of gepubliceerd.

## What Changes

- Voeg `myresume validate [bestand]` toe voor één YAML- of JSON-bestand. Zonder argument gebruikt de CLI de bestaande werkmapinstellingen. Met `--config` of `-c` kan de gebruiker een ander configuratiebestand kiezen.
- Controleer de volledige inhoud offline tegen JSON Resume 1.11.0. Behoud toegestane uitbreidingen op hun oorspronkelijke plaats.
- Geef bij fouten de bestandsnaam en een bruikbare locatie. Schrijf geen CV-gegevens terug en neem geen CV-inhoud op in diagnostiek.

## Capabilities

### New Capabilities

- `resume-validation`: één CV selecteren, zonder gegevensverlies inlezen en tegen het meegeleverde schema controleren.

### Modified Capabilities

## Impact

Hergebruik de bestaande CLI en werkmapconfiguratie. Voeg een intern CV-pakket, schemavalidatie, een vastgelegd schema met licentie, fictieve testbestanden en documentatie toe. De specificaties voor werkmappen en de CLI blijven geldig. Conversie, Markdown, batchvalidatie, rendering en serverfunctionaliteit vallen buiten deze change.
