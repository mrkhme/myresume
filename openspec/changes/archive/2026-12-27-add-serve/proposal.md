# Proposal

## Why

Een gebruiker moet twee zelfstandige CV's onder eigen paden kunnen aanbieden. Een vaste versie per publicatie voorkomt verschillen tussen de pagina en de PDF.

## What Changes

- Voeg `serve` toe met expliciete publicaties, een download per route en tijdelijke poortkeuze.
- Maak PDF's op aanvraag, met een optionele cache per publicatie.
- Ververs onder `--watch` alleen gewijzigde publicaties. Laat automatisch downloaden, authenticatie, TLS en browserverversing buiten deze wijziging.

## Capabilities

### New Capabilities

- `resume-serving` — lokaal HTML en PDF aanbieden en gericht verversen.

### Modified Capabilities

Geen.

## Impact

Hergebruik de werkmapconfiguratie en validatie. De server gebruikt de HTML- en printweergaven uit de templateontwikkeling en de lokale Chromium-renderer voor PDF. De CLI en tests krijgen een extra opdracht.
