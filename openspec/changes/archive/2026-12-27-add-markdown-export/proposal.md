# Proposal

## Why

Een gebruiker wil vanuit hetzelfde YAML- of JSON-cv een leesbaar Markdown-document delen, bewerken en als HTML of PDF bekijken. Eén Markdown-template kan de volgorde en inhoud van alle drie bepalen.

## What Changes

- Lever `modern-md` mee en verwerk ook eigen `index.md` en Markdown-bouwblokken.
- Ondersteun `md`, `html` en `pdf` afzonderlijk of samen met één Markdown-template. Behoud de bestaande formaten voor HTML-templates.
- Gebruik CommonMark en een ingebouwde opmaak voor HTML en PDF. Eigen CSS voor Markdown, import, DOCX en uitbreiding van publicatieopdrachten vallen buiten dit voorstel.

## Capabilities

### New Capabilities

Geen.

### Modified Capabilities

- `resume-export` regelt de formaatkeuze, uitvoerbestanden en conversie.
- `resume-templates` beschrijft de Markdown-weergave en de afdrukkeuze per type.

## Impact

Vereist eerst `introduce-template-types` voor selectie en initialisatie. De export werkt onafhankelijk van `remove-markdown-input`. De aanpassingen raken de CLI, configuratievalidatie, renderer, tests en handleidingen. Goldmark en Chromium zijn al aanwezig.
