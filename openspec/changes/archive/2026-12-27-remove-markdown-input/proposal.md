# Proposal

## Why

Bij import van een Markdown-bestand belandt de hele hoofdtekst in `basics.summary`. Daardoor kan een leesbaar CV met koppen en lijsten na import ongemerkt zijn structuur verliezen. YAML blijft de standaardbron en JSON blijft bruikbaar.

## What Changes

- **BREAKING** De CV-lezer weigert `.md`, ook met YAML-kop en bij geconfigureerde bronnen.
- **BREAKING** De HTML-templatefunctie `markdownSource` vervalt. Bestaande lokale templates die deze functie gebruiken moeten worden aangepast.
- De expliciete functie `markdown` blijft veilig werken met tekstvelden uit YAML en JSON.

## Capabilities

### New Capabilities

Geen.

### Modified Capabilities

- `resume-validation` beperkt CV-bronnen tot YAML en JSON voor alle opdrachten.
- `resume-build` verwijdert de aparte weergave voor geïmporteerde Markdown en het bijbehorende templatecontract.

## Impact

Raakt `internal/resume`, `internal/render`, de opdrachten validate, build, site en serve, tests en gebruikersdocumentatie. Er is geen automatische conversie. Deze wijziging staat los van `introduce-template-types` en `add-markdown-export`. Beide gaan over templates en uitvoer.
