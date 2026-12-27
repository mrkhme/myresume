# Proposal

## Why

Bewerkbare Word-uitvoer vraagt om een keuze tussen tekststructuur, vormgeving en installatiegemak. Een kleine proef kan die keuze onderbouwen voordat de CLI een nieuw formaat belooft.

## What Changes

- Vergelijk directe generatie vanuit CV-data met conversie van bestaande HTML via Pandoc.
- Lever een lokale, reproduceerbare proef met fictieve gegevens en een beoordelingsverslag.
- Houd productcode, CLI, sjabloonkeuze, serverroutes en distributie ongewijzigd.

## Capabilities

### New Capabilities

Geen. Deze verkenning levert uitsluitend testmateriaal en documentatie.

### Modified Capabilities

## Impact

Een geïsoleerde Go-test en documentatie. Geen afhankelijkheid van Markdown, snapshots, Docker of de statische export. Productie-export krijgt na beoordeling een eigen voorstel.
