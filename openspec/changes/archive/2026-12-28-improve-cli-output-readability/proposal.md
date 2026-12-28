# Proposal

## Why

De eerste regel van MyResume staat direct onder de opdracht. Bij langere overzichten lopen resultaten, vervolgstappen en tips visueel in elkaar over.

## What Changes

- Geef interactieve uitvoer één witregel aan beide kanten en groepeer de regels onder een titel. Geef een eventuele tip een eigen alinea.
- Gebruik spaarzaam 🎉 voor een eerste voorbeeld, ✓ voor succes, ✗ voor fouten, ⚠ voor waarschuwingen en 💡 voor tips.
- Behoud leesbare tekst zonder symbolen bij `--no-color` en beperkte terminalondersteuning. Laat omgeleide uitvoer en stille opdrachten ongemoeid.
- Behoud de bestaande tekst, tipkeuze, kanalen en exitcodes. Geen nieuwe kleuren, opties of meldingen.

## Capabilities

### New Capabilities

Geen.

### Modified Capabilities

- `cli-basics` krijgt regels voor interactieve witruimte, symbolen en de tekstweergave.

## Impact

De wijziging raakt de presentatie en tests in `internal/cli` en de uitleg in `README.md`. Ze staat los van de wijzigingen voor de runtime-image en de optionele werkmappen.
