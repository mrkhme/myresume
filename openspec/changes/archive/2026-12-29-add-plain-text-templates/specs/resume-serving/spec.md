# Spec Delta

## ADDED Requirements

### Requirement: Tekstpublicaties
De server MUST op het publicatiepad van een teksttemplate de exacte TXT-uitvoer als `text/plain; charset=utf-8` leveren, onafhankelijk van de slug en Chromium. De downloadknop en het verversingsscript gelden uitsluitend voor HTML-pagina’s. Voor tekst MUST de bestaande regels voor verlopen routes, bewaking en de afzonderlijke PDF-download blijven gelden.

#### Scenario: Tekst op een willekeurige slug
- **WHEN** een bezoeker een actieve `ascii`-publicatie op `/retro` met GET en HEAD opvraagt
- **THEN** levert GET dezelfde bytes als de overeenkomstige TXT-build zonder bijlage, HTML-omhulsel, downloadknop of script
- **AND** geeft HEAD hetzelfde inhoudstype en dezelfde lengte in bytes zonder antwoordtekst

#### Scenario: Tekst en HTML naast elkaar
- **WHEN** een tekstpublicatie en een HTML-publicatie met ingeschakelde downloads en Chromium naast elkaar draaien
- **THEN** toont alleen de HTML-publicatie een knop en levert het eigen downloadpad van de tekstpublicatie op aanvraag de PDF met dezelfde tekstindeling

#### Scenario: Download niet beschikbaar
- **WHEN** de actieve tekstpublicatie downloads uitschakelt of Chromium ontbreekt
- **THEN** blijft de tekst beschikbaar en geeft het downloadpad respectievelijk 404 bij uitgeschakelde downloads of 503 bij ingeschakelde downloads zonder Chromium

#### Scenario: Bewaakte tekst
- **WHEN** onder `--watch` een wijziging van het CV succesvol is verwerkt
- **THEN** ontvangt het volgende verzoek de nieuwe tekst en blijft de eerder geopende tekst zonder automatische browserverversing staan
