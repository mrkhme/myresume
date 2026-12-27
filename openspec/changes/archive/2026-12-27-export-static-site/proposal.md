# Eén CV als statische website

## Why

Een gebruiker wil één CV met bijbehorende lokale bestanden kunnen delen als een verplaatsbare map voor een browser of statische host.

## What Changes

- Voeg `myresume site [bestand] --output <map>` toe met dezelfde bron- en templatekeuze als de HTML-build.
- Schrijf index.html en uitsluitend de via templatefuncties gebruikte bestanden met relatieve paden naar een nieuwe map.
- Laat de gewone build ongemoeid. Geen server, PDF, automatische publicatie, kopie van de werkmap of verwerking van willekeurige verwijzingen in eigen HTML of CSS.

## Capabilities

### New Capabilities

Geen.

### Modified Capabilities

- `resume-export` krijgt een aparte opdracht voor statische websites.

## Impact

Hergebruik van de configuratie, lezer, validatie, renderer en uitvoercontroles. De CLI krijgt een extra opdracht. Er is geen afhankelijkheid van de wijzigingen voor Markdown of publicaties.
