# Design

## Context

`config.Load` levert opgeloste paden en templates per publicatie. Het HTML- en templatewerk levert zelfstandige web- en printgegevens. De Chromium-module biedt een lokale omzetting naar PDF.

## Goals / Non-Goals

Gebruik één HTTP-listener en één onveranderlijke set weergaven per versie. Bewaar geen CV's op schijf voor HTTP. Host- en poortwijzigingen vragen een herstart.

## Decisions

- Gebruik een exacte routetabel met afzonderlijke downloadroutes. Controleer alle paden vooraf om conflicten en toegang tot de werkmap te voorkomen.
- Laat HTTP-verzoeken een momentopname lezen. Vergrendel PDF-generatie per publicatie. Cache alleen succes, zodat een beheerder later setup kan uitvoeren.
- Lees onder `--watch` periodiek de configuratie en vergelijk bestandsinhoud van bekende afhankelijkheden, inclusief ontbrekende templatekandidaten. Behoud ongewijzigde weergaven en vervang de routetabel in één stap.
- Weiger bij ongeldige herconfiguratie tijdelijk alle routes om ingetrokken gegevens niet te blijven publiceren. Probeer bij de volgende controle opnieuw.

## Risks / Trade-offs

- Bewaking kost lokale I/O. Deze is optioneel en beperkt tot bekende bronnen.
- Een UUID is geen beveiliging. Documenteer het lokale standaardadres en de gevolgen van luisteren op andere adressen.
