# Design

## Context

De configuratielezer kent al `output.formats` en `templates.default`. Chromium wordt alleen via setup geïnstalleerd.

## Goals / Non-Goals

Gebruik één gevalideerd document per opdracht en één uitvoermap. Geen tweede configuratielezer, conversiedienst of automatisch installatiepad.

## Decisions

- Geef alleen expliciete vlaggen als overrides door aan `config.Load`. Hergebruik de kommagescheiden formaatlijst van de omgevingsvariabele.
- Maak HTML via de renderer. Gebruik voor PDF de printversie uit dezelfde snapshot. Maak alle gevraagde bytes vóór schrijven zodat een ontbrekende renderer de vorige HTML laat staan.
- Vervang ieder doel afzonderlijk via een tijdelijk bestand. Controleer vooraf op overlap met invoerbestanden, inclusief templatebestanden.

## Risks / Trade-offs

Een schrijffout bij het tweede bestand kan twee verschillende versies opleveren. Geef een fout en rapporteer geen succes. De bestandsvervanging biedt geen transactie over meerdere bestanden.
