# Design

## Context

`render.List` en `Snapshot.lookup` zoeken nu elk naar `index.html`. De tweede functie bewaart ook onderzochte paden voor wijzigingsdetectie. `render.Init` maakt HTML uit ingebouwde bouwblokken.

## Goals / Non-Goals

**Goals**

De lijst en de renderer gebruiken dezelfde typeherkenning. De starter werkt in beide indelingen met dezelfde CV-velden.

**Non-Goals**

Geen register van renderers, typegebonden configuratie of Markdown-export in deze stap.

## Decisions

1. Deel in `internal/render` de controle op de twee mogelijke hoofdbestanden per kandidaat. Een extra manifest of naamsuffix zou kunnen afwijken van de werkelijke bestanden. Geef type en pad door en neem het type op in `render.Info`. Controleer bij het inventariseren alleen bestandskenmerken. Voer geen templatecode uit.
2. Behoud de prioriteit per naam. Zo verwijzen lijst en build altijd naar dezelfde map. Bewaar bij het zoeken beide onderzochte paden voor wijzigingsdetectie, ook als een bestand nog ontbreekt. Geef bij een ontbrekende renderer een duidelijke fout vóór verwerking als HTML. De volgende wijziging `add-markdown-export` kan op het herkende type selecteren.
3. Breid `render.Init` uit met een vooraf gevalideerd type. Hergebruik het bestaande exclusief aanmaken en de vaste volgorde van de vijf bouwblokken. Bewaar de Markdown-bronnen afzonderlijk in de ingebouwde starterbestanden. Gebruik gewone Go-templatevelden en `define` en `template` voor de Markdown-bouwblokken, met lege regels tussen secties. Genereer de platte variant uit dezelfde bron om dubbel onderhoud te vermijden.

## Risks / Trade-offs

- Een hogere map kan een ander type met dezelfde naam overschaduwen. De typekolom en bron maken de keuze zichtbaar.
- Verschillen in witruimte kunnen Markdown-lijsten of koppen verstoren. Vergelijk beide starters met hetzelfde fictieve CV en ontbrekende secties via Go `text/template`.

## Migration Plan

Bestaande HTML-templates met één hoofdbestand blijven bruikbaar. Splits een map met beide hoofdbestanden in twee afzonderlijk benoemde mappen en pas scripts aan de extra lijstkolom aan. Bij terugkeer naar de eerdere versie blijven de Markdown-mappen buiten de lijst.
