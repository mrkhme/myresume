# Ontwerp Markdown

## Context

`resume.Load` leest één object. `render.Snapshot` kent het bronpad en geeft beide templates een functiemap. Het schema beschrijft `basics.summary` als korte tekst met inline opmaak. Dat veld is een string.

## Goals / Non-Goals

Bewaar de onbewerkte tekst voor andere uitvoer. Leid geen gegevens af uit koppen en laat Markdown geen lokale of externe bestanden laden.

## Decisions

- Gebruik voor een optionele kop dezelfde strikte YAML-lezer. Plaats de rest in `basics.summary` zodat bestaande templates de tekst kunnen tonen. Dit voorkomt een nieuw veld en behoudt de overige CV-gegevens.
- Gebruik voor Markdown een Go-parser met een beperkte set toegestane elementen. Escape tekst en controleer HTTPS-doelen vóór het genereren van links. Alleen de gegenereerde opmaak gaat als vertrouwde HTML naar het template. Een reguliere expressie voor opmaak zou geneste constructies verkeerd verwerken.
- Laat alleen het ingebouwde template de profieltekst van een .md automatisch opmaken op basis van het bronpad. In eigen templates bepaalt de auteur de velden via `markdown`.
- De statische export kan de bestaande renderer blijven gebruiken. Batchvalidatie gebruikt Markdown alleen voor geconfigureerde bronnen. Geen van deze uitbreidingen is vereist.

## Risks / Trade-offs

- Lange profielteksten met blokopmaak gaan verder dan de aanbeveling in de schemabeschrijving. Documenteer dat andere lezers de opmaak als gewone tekst kunnen tonen.
- Een horizontale lijn aan het begin kan voor een kop worden aangezien. Reserveer de eerste losse regel `---` voor de kop en documenteer de betekenis.
