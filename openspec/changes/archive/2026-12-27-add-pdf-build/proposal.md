# Proposal

## Why

Na de eerste HTML-build moet de gebruiker hetzelfde CV lokaal als PDF kunnen delen en het formaat per opdracht kiezen.

## What Changes

- Laat `build` de ingestelde formaten gebruiken zodra de PDF-engine beschikbaar is. Voeg `--format` en `--template` toe.
- Schrijf `resume.pdf` naast `index.html`. Geef een fout met installatiehulp als PDF is gevraagd zonder Chromium.
- Beperk de wijziging tot lokale export. Installatie, templates en server hebben eigen changes.

## Capabilities

### New Capabilities

- `resume-export` — formaatkeuze en lokale PDF-export van één CV.

### Modified Capabilities

Geen bestaande hoofdtekst verandert. Stem vóór archivering de tijdelijke HTML-beperking in de nog open change `add-html-build` af op deze uitbreiding.

## Impact

Gebruikt de CLI van `add-html-build`, de ingebedde printweergave en de engine uit `add-chromium`. De standaardbuild vraagt voortaan ook PDF.
