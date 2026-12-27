# Proposal

## Why

Gebruikers willen vóór de eerste build weten of hun werkmap en PDF-installatie bruikbaar zijn. Nu moeten ze meerdere opdrachten uitvoeren en soms bestanden genereren om een probleem te vinden.

## What Changes

- Voeg `myresume doctor` toe met een offline rapport over de versie, configuratie, standaardbron, template, gekozen formaten en Chromium.
- Geef gericht hersteladvies en onderscheid optionele PDF-ondersteuning van een vereiste installatie.
- Laat bestanden ongemoeid. Start geen browser of server en voer geen reparaties uit.

## Capabilities

### New Capabilities
- `workspace-diagnostics` controleert de lokale voorwaarden voor de standaardbuild.

### Modified Capabilities

## Impact

Raakt de CLI, tests en README. Hergebruikt de bestaande configuratie, validatie, templatevoorbereiding en installatiecontrole. Geen nieuwe afhankelijkheden. Kan onafhankelijk van `improve-cli-feedback` worden uitgevoerd.
