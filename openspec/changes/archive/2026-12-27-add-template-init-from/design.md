# Design

## Context

`internal/cli/templates.go` geeft standaard het type HTML door. In `internal/render` gebruikt `modern-md` al de losse Markdown-bouwblokken van de starter. De ingebouwde `modern` bestaat uit één HTML-bestand met CSS, secties en gedeelde Go-templatedefinities.

## Goals / Non-Goals

Gebruik één bron per ontwerp voor rendering en export. Behoud de minimale HTML-starter en de normale zoekvolgorde bij builds. Een export vereist geen parser voor willekeurige templates.

## Decisions

1. Controleer met Cobra welke opties expliciet zijn opgegeven. Zo blokkeert de standaardwaarde van `--type` geen Markdown-export en valt een lege `--from=` niet terug op de starter. Zoek de bron rechtstreeks in de ingebouwde lijst. De normale zoekfunctie kan een lokale naamgenoot kiezen.
2. Hergebruik de naamcontrole en exclusieve doelcreatie uit `render.Init` na validatie van de opties en bron. Laat de bestaande Markdown-generator beide exportvormen verzorgen. Een tweede Markdown-bron zou apart onderhoud vergen.
3. Splits `modern` bij ontwikkeling op in een HTML-basis, secties, gedeelde definities en CSS. Bouw hieruit met de bestaande aanpak voor bouwblokken de platte of modulaire variant. Houd gedeelde definities zoals `dates` precies eenmaal beschikbaar. Zo hoeft export geen HTML te ontleden.
4. Gebruik bij ingebouwde rendering de platte vorm met ingesloten CSS omdat er geen lokale templatemap is. Schrijf bij beide lokale vormen dezelfde CSS naar `style.css` en gebruik de bestaande functie `style`. Hierdoor blijven wijzigingen aan de lokale CSS zichtbaar.

## Risks / Trade-offs

- Een vergeten sectie kan ook in de ingebouwde weergave verdwijnen. Leg vooraf het bestaande gedrag vast met onder meer projecten, datums, foto's en afdrukstijlen.
- Witruimte rond componenten kan Markdown veranderen. Vergelijk de tekst ook bij ontbrekende secties.

## Migration Plan

Bestaande lokale templates en configuraties blijven intact. Een export blijft zelfstandig bruikbaar als de ingebouwde bron later wijzigt.
