# Design

## Context

De HTML-build zoekt al naar de eerste beschikbare `index.html`. De server moet ook nieuw aangemaakte bestanden met hogere voorrang en wijzigingen in lokale media kunnen herkennen.

## Goals / Non-Goals

Gebruik één zoekvolgorde voor lijst en uitvoer. Vermijd een extra HTTP-bestandsserver en het ontleden van willekeurige CSS en HTML.

## Decisions

- Laat `render.Prepare` HTML, printgegevens en geraadpleegde paden inclusief ontbrekende kandidaten teruggeven. Laat `PrepareHTML` de afdruk overslaan. Zoek `print.html` alleen naast het gekozen bestand.
- Gebruik getypeerde data-URL's met base64 voor lokale CSS en afbeeldingen. Controleer het bestandstype van rasterafbeeldingen, vermijd netwerkpaden en accepteer voor stijlen alleen CSS-bestanden. Het ingebouwde template gebruikt `image` voor de profielfoto.
- Lees voor het overzicht alleen de mapstructuur en optionele platte tekst in `VERSION`. Toon de versie van het meegeleverde template los van de programmaversie.

## Risks / Trade-offs

- De pagina wordt groter door ingesloten bronnen. De server kan daardoor dezelfde versie aan PDF en HTML leveren.
- De eigenaar bepaalt welke bestanden gedeeld worden. Documenteer het vertrouwen in lokale invoer en templates.
