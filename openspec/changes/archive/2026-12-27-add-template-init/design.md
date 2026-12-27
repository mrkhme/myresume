# Design

## Context

De CLI gebruikt Cobra en leest de lokale templatemap via de bestaande configuratielader. De renderer verwerkt web en afdruk afzonderlijk. De server vergelijkt de inhoud van bekende bestanden.

## Goals / Non-Goals

Beide varianten delen dezelfde bron voor inhoud en opmaak. De gekozen bestandsstructuur is na het aanmaken vrij te wijzigen. Er is geen nieuwe configuratiesleutel of blijvende renderoptie nodig.

## Decisions

- Gebruik voor `init` dezelfde naamcontrole als voor de renderer. Maak de bovenliggende map zo nodig aan en reserveer de doelmap exclusief met `os.Mkdir`. Zo kan een tweede aanroep geen bestaande template aanvullen of overschrijven.
- Lever de minimale HTML-fragmenten en CSS mee via Go embed. Gebruik de fragmenten direct in de platte pagina of omgeven door benoemde Go-templatedefinities in de componentbestanden. Dit voorkomt onderhoud van twee voorbeelden. Koppel de stylesheet in beide gevallen via `<link rel="stylesheet" href="{{style "style.css"}}">` voor de bestaande afhandeling van build en site.
- Lees alleen directe HTML-bestanden uit de componentenmap van de gekozen template, in vaste volgorde. Parseer hun definities met dezelfde helpers per weergave. Houd de ingangspagina expliciet als uitvoerpunt en lees voor alleen HTML geen afdrukpagina.
- Registreer de componentbestanden als afhankelijkheden. Vergelijk bij bewaking ook de lijst van bestandsnamen per template, want inhoudscontrole op bekende paden mist toevoegingen. Gebruik de bestaande verversing per publicatie.

## Risks / Trade-offs

- Een fout in een gedeeld bouwblok raakt beide weergaven. Vermeld het bestand in de foutmelding en test herstel onder `--watch`.
- Een lokale naam kan een ingebouwde template overschaduwen. Documenteer de bestaande zoekvolgorde bij het voorbeeld.

## Migration Plan

Vervang in scripts `myresume templates list` door `myresume template list`. De oude naam krijgt geen alias. Bestaande templates zonder componentenmap blijven bruikbaar. Bij terugkeer naar een oudere versie werken platte templates en de oude opdracht.
