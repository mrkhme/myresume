# Publicaties automatisch laten verlopen

## Why

Na een sollicitatie moet de beheerder nu zelf het CV en de download offline halen. Een einddatum maakt de beschikbaarheid vooraf begrensd, ook wanneer de server zonder bestandsbewaking draait.

## What Changes

- Accepteer per publicatie een optionele laatste zichtbare dag, bijvoorbeeld `expires: "2027-03-31"` (UTC).
- Geef vanaf de volgende dag op beide routes 404, ook voor een eerder gegenereerde PDF.
- Laat publicaties zonder einddatum, lokale builds en eerder gedownloade bestanden ongemoeid. Authenticatie en statische hosting vallen buiten deze wijziging.

## Capabilities

### New Capabilities

Geen.

### Modified Capabilities

- `workspace` valideert de optionele einddatum per publicatie.
- `resume-serving` toetst beide routes aan de einddatum bij ieder verzoek.

## Impact

Raakt `internal/config`, `internal/server`, hun tests en `docs/SERVE.md`. Geen voorafgaande wijziging nodig. Een eventuele statische export kan deze controle na publicatie niet uitvoeren en moet dat bij export van tijdelijke publicaties expliciet afhandelen.
