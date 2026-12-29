# Proposal

## Why

RM-071 gebruikt het woord slug voor het adres dat gebruikers nu al zelf opgeven. Eén herkenbare naam in de configuratie en voorbeelden volstaat.

## What Changes

- Gebruik `slug` als veldnaam voor het volledige publicatiepad, bijvoorbeeld `slug: /cv/developer`.
- Blijf bestaande configuraties met `path` lezen. Weiger beide namen samen binnen één publicatie.
- Behoud de voorloopslash, geneste paden, UUID’s, de homepage en de bestaande routevalidatie. Er komt geen automatische generatie.

## Capabilities

### New Capabilities

Geen.

### Modified Capabilities

- `workspace` accepteert de nieuwe naam en gebruikt deze in nieuwe configuraties en foutmeldingen bij ontbrekende invoer.

## Impact

Pas de YAML-lezer, de lokale startconfiguratie, voorbeelden en tests aan. Bestaande bestanden en gedeelde links blijven bruikbaar. RM-072 gebruikt hetzelfde publicatiepad en kan onafhankelijk worden uitgevoerd.
