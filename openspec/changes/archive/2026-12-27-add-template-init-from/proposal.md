# Proposal

## Why

Wie de vormgeving van een ingebouwde template wil aanpassen, kan nu alleen met een minimale template beginnen. Een lokale kopie geeft direct een werkend uitgangspunt met alle secties en stijlen.

## What Changes

- Maak met `myresume template init <naam> --from <bron>` een zelfstandige kopie van `modern` of `modern-md`.
- Exporteer standaard losse componenten. Met `--flat` komen ze in het hoofdbestand. HTML houdt in beide gevallen een aparte stylesheet.
- Leid het type af van de ingebouwde bron en weiger een expliciete `--type`. Behoud zonder `--from` het huidige gedrag.
- Laat lokale en externe bronnen, synchronisatie en het overschrijven van doelen buiten scope.

## Capabilities

### New Capabilities

Geen.

### Modified Capabilities

- `resume-templates` krijgt een extra manier om lokale templates aan te maken.

## Impact

De wijziging raakt de CLI, de ingebouwde templatebestanden, de renderer, tests en templatehandleiding. Er zijn geen nieuwe afhankelijkheden. De wijziging kan onafhankelijk van `simplify-workspace-initialization` en `add-runtime-image` worden uitgevoerd.
