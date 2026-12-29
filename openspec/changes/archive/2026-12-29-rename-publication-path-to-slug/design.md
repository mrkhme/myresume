# Design

## Context

De YAML-lezer zet het publicatiepad in `Publication.Path`. De server gebruikt die waarde voor routering, conflicten en downloadadressen.

## Goals / Non-Goals

Wijzig de publieke veldnaam. Laat bestandspaden, URL’s en de impliciete homepage ongewijzigd.

## Decisions

- Controleer op aanwezigheid van beide sleutels vóór het uitlezen van de publicatie. Gebruik bij ongeldige waarden de aangetroffen sleutel in de foutmelding. Geef bij ontbreken `slug` als vereiste sleutel aan.
- Gebruik intern dezelfde padwaarde zodat bestaande validatie en de routekeuze van RM-072 blijven werken. De gedeelde startconfiguratie zonder publicatielijst blijft intact.
- Gebruik voortaan `slug` in nieuwe voorbeelden. Een bestaande gebruiker kan uitsluitend de sleutel hernoemen. Automatische herschrijving zou onnodig bestaande bestanden raken.

## Risks / Trade-offs

Oudere binaries herkennen `slug` niet. Houd bij gedeeld gebruik met oudere versies `path` aan tot alle installaties zijn bijgewerkt.
