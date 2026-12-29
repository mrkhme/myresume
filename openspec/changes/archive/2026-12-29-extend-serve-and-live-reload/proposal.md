# Proposal

## Why

Een ander CV of een andere template bekijken vraagt nu vaak om een tijdelijke configuratiewijziging. Ook na een geslaagde herlaadactie van `serve --watch` moet de gebruiker de browser handmatig verversen.

## What Changes

- RM-098 breidt `myresume serve [file]` uit met `--template`, `--slug`, `--host`, `--download`, `--cache` en `--open`. De bestaande opties `--config`, `--port` en `--watch` blijven werken.
- Een expliciet bestand levert één tijdelijke publicatie op. Zonder bestand blijft de geconfigureerde lijst gelden. Geen opdracht schrijft instellingen terug.
- Weglaten van `--download` en `--cache` behoudt de effectieve instellingen, standaard beide aan. Een losse vlag zet de optie aan, `=false` zet haar uit.
- RM-059 laat `--watch` ook de geopende pagina verversen na een geslaagde wijziging. `--open` opent de standaardbrowser eenmalig en werkt onafhankelijk van bewaking.

```sh
myresume serve --open --watch
myresume serve developer.yaml --template modern --slug /developer --download=false --cache=false --host 127.0.0.1 --port 8081 --open --watch
```

Geen aparte live-reloadoptie, browserextensie, nieuwe configuratiesleutels of wijzigingen aan statische uitvoer.

## Capabilities

### New Capabilities

Geen.

### Modified Capabilities

- `resume-serving` beschrijft tijdelijke publicaties, voorrang van opties, openen van de browser en verversen per publicatie.

## Impact

Raakt `internal/cli`, `internal/server`, tests, CLI-hulp, README en `docs/SERVE.md`. Bouwt voort op de downloadinstelling van RM-072. De CLI-optie `--slug` werkt met het effectieve pad, onafhankelijk van de YAML-naam in RM-071. De bewaking neemt nieuwe afhankelijkheden uit RM-097 mee zodra de renderer ze registreert.
