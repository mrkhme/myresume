# Proposal

## Why

Een eerste CV heeft geen mappen voor varianten of afbeeldingen nodig. Toch maakt `myresume init` ze aan en kan een bestand met de naam `assets` de initialisatie blokkeren.

## What Changes

- **BREAKING** `init` maakt geen `resumes/`, `assets/` of submappen daarvan meer aan, ook niet bij herhaling of met `--setup`.
- Laat bestaande bestanden en mappen op die paden ongemoeid. Behoud `templates/`, de YAML-bestanden en de voorbeeldbuild.
- Geen migratie, opschoning of wijziging aan validatie en publicatie van bestaande CV’s.

## Capabilities

### New Capabilities

Geen.

### Modified Capabilities

- `workspace` beperkt de vereiste startmappen en het aanvullen van bestaande werkmappen.

## Impact

Pas `internal/workspace`, de bijbehorende tests en de gebruiksvoorbeelden aan. Scripts die in de optionele mappen schrijven, moeten die voortaan zelf aanmaken. Geen afhankelijkheid van `add-runtime-image`.
