# Proposal

## Why

Na `init` is vaak al een cv beschikbaar. Bij `build` en `serve` blijft onduidelijk welke instellingen gelden en hoe je een PDF krijgt.

## What Changes

- Geef een enthousiaste start met de echte resultaten, bewerken, opnieuw bouwen en live bekijken.
- Toon Engelse blokken met effectieve instellingen, publicaties, PDF-status en de vaste instructie om `/download` toe te voegen.
- Meld wijzigingen en herstel tijdens `--watch` en geef technische details met `--verbose`.
- Wissel relevante tips af in de terminal. Behoud stdout en respecteer `--quiet`.
- Geen registratie van de herkomst per instelling, tipgeschiedenis, nieuwe vlaggen of veranderingen aan rendering en routes.

## Capabilities

### New Capabilities

### Modified Capabilities

- `cli-basics` krijgt aanvullende eisen voor diagnostiek, begeleiding en informatie tijdens gebruik.

## Impact

Raakt CLI, werkmapresultaten, templatekeuze, servermeldingen, tests en README. Onafhankelijk van `add-doctor-command`, `add-template-init-from` en `add-runtime-image`. Stem gedeelde CLI-bestanden en documentatie af bij implementatie.
