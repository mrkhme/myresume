## Why

De validatietaak veronderstelt een globale OpenSpec-installatie. Ontwikkelaars willen dezelfde tools per checkout kunnen gebruiken.

## What Changes

Maak OpenSpec, Ponytail en RTK beschikbaar via `./install.ps1`. Voeg een projectskill voor compacte uitvoer met RTK toe. Bundel de ontwikkelhandleiding en roadmap in `docs/`.

## Capabilities

### New Capabilities

- `developer-tools`: projectgebonden installatie en validatie.

## Impact

Deze installatie vereist Node.js, npm en PowerShell. De Go-build blijft onafhankelijk.
