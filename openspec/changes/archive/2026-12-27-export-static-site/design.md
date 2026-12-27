# Ontwerp statische website

## Context

De webweergave maakt nu zelfstandige data-URL’s met lokale rasterafbeeldingen en CSS. De opdracht build kan daarnaast PDF’s aanmaken.

## Goals / Non-Goals

Maak gewone bestanden die na verplaatsing bruikbaar blijven. Bied geen algemene crawler of synchronisatie van bestaande websites.

## Decisions

- Gebruik de bestaande templatefuncties met een optionele verzameling voor sitebestanden. Hergebruik pad- en typecontroles en lever genummerde relatieve URL’s op basis van het gedetecteerde type. Dit voorkomt bronpaden en naamconflicten. Achteraf HTML ontleden zou de oorspronkelijke herkomst verliezen.
- Maak de nieuwe doelmap pas na het renderen exclusief aan en schrijf index.html als laatste. Ruim eigen bestanden op bij een schrijffout. Een bestaande map vervangen kan niet-gerelateerde bestanden wissen.
- Verwijs in documentatie naar de bestaande afspraken rond vertrouwde templates en zelfstandige CSS. De opdracht verwerkt alleen expliciete helpers. Zij kan een eigen template met externe scripts niet offline maken.

## Risks / Trade-offs

- Herhaald gebruik van dezelfde bron kan dubbele bestanden opleveren. Geef prioriteit aan eenvoud voor één klein CV.
- Nieuwe bronformaten zoals Markdown lopen automatisch via dezelfde lezer. Test de aansluiting zodra beide wijzigingen aanwezig zijn.
