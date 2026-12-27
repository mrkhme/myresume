# Proposal

## Why

Templatebouwers moeten nu zelf de eerste bestanden maken. Met een werkend voorbeeld kunnen ze direct een CV opmaken en dezelfde bouwblokken gebruiken voor scherm en afdruk.

## What Changes

- **BREAKING** Hernoem `myresume templates list` naar `myresume template list` met dezelfde uitvoer.
- Voeg `myresume template init <naam>` toe voor een minimale lokale template met HTML-bouwblokken. Met `--flat` staat alle HTML in `index.html`.
- Beide varianten krijgen een aparte `style.css` en laten de configuratie ongemoeid. Ze genereren geen `print.html`.
- Laad bouwblokken automatisch voor web en afdruk en volg wijzigingen met `--watch`.
- Kopiëren van bestaande templates en extra ingebouwde ontwerpen vallen buiten dit voorstel.

## Capabilities

### New Capabilities

Geen.

### Modified Capabilities

- `resume-templates` krijgt de nieuwe commandonaam, initialisatie en herbruikbare HTML-componenten.

## Impact

Scripts met de oude opdracht moeten overstappen. De wijziging raakt de CLI, renderer, bestandsbewaking, tests en gebruikersdocumentatie. De map `templates/` en de configuratiesleutels blijven gelijk. Er zijn geen nieuwe externe afhankelijkheden.
