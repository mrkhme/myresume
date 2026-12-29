# Proposal

## Why

Bezoekers moeten nu zelf weten dat ze `/download` aan het CV-adres kunnen toevoegen. De beheerder wil ook een CV als webpagina kunnen aanbieden zonder via de server een PDF te verstrekken.

## What Changes

- RM-072 voegt rechtsonder een zwevende knop **Download PDF** met downloadicoon toe aan geserveerde CV’s waarvoor PDF beschikbaar is.
- Downloads staan standaard aan. `server.download` bepaalt de standaard voor de server. Een expliciete `download` per publicatie gaat voor op die YAML-instelling.
- Bij uitschakelen verdwijnt de knop en geeft ook een rechtstreeks verzoek naar de downloadroute 404. Dit werkt met `--watch`.
- Zonder Chromium blijft een ingeschakelde downloadroute 503 geven. De knop blijft dan verborgen.
- Print, lokale exports en statische sites blijven vrij van de knop. Andere formaten uit RM-078, toegangsbeheer en het blokkeren van afdrukken vanuit de browser vallen buiten dit voorstel.

## Capabilities

### New Capabilities

Geen.

### Modified Capabilities

- `workspace` bepaalt de effectieve downloadinstelling per publicatie.
- `resume-serving` koppelt de zichtbare knop en toegang tot de PDF aan die keuze.
- `cli-basics` toont alleen bruikbare downloadadressen en onderscheidt uitgeschakelde downloads van ontbrekend Chromium.

## Impact

Raakt configuratie, server, CLI-status, tests en gebruikersdocumentatie. Bestaande URL’s blijven gelden. De impliciete homepage werkt ook met de gedeelde werkmap. Er is geen afhankelijkheid van RM-071 of de lopende CLI-kleurwijziging.
