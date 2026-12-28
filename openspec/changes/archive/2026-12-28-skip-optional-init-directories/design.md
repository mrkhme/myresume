# Design

## Context

`workspace.Init` gebruikt dezelfde mappenlijst voor de voorafgaande controles en het aanmaken van mappen.

## Goals / Non-Goals

Beperk beide stappen tot de doelmap en `templates/`. Behoud de controles op vereiste bestanden en de volgorde van setup en voorbeeldbuild.

## Decisions

Haal de optionele paden uit de gedeelde lijst. Alleen het aanmaken overslaan zou een bestand of verbroken symlink op een ongebruikt pad nog steeds als conflict behandelen. Door deze paden geheel over te slaan volgt `init` daar ook geen links. Een conflict op `templates/` blijft vóór de eerste schrijfactie een fout opleveren.

## Risks / Trade-offs

Scripts kunnen uitgaan van bestaande mappen → vermeld in de publicatievoorbeelden dat gebruikers `resumes/` zelf aanmaken.

## Migration Plan

Bestaande werkmappen vereisen geen migratie. Bij terugdraaien vult de oude versie ontbrekende mappen weer aan bij de volgende initialisatie.
