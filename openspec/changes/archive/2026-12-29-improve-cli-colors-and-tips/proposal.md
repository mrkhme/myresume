# Proposal

## Why

Fouten en waarschuwingen vallen tussen de gewone terminalregels weinig op. Na het toevoegen van een build of het bekijken van een lijst ontbreekt vaak een bruikbare volgende stap.

## What Changes

- RM-089 geeft de hele foutmelding een rode kleur en de hele waarschuwing een gele kleur, inclusief symbool, label en uitleg. Zonder kleur blijft dezelfde informatie leesbaar.
- RM-103 breidt de Engelse tips uit bij `build add`, `build list`, `template list` en `validate --all`. Per geslaagde interactieve opdracht verschijnt hoogstens één tip. Gelijkwaardige opties wisselen elkaar af.
- De CLI bewaart geen tipgeschiedenis. Kleurthema’s, extra instellingen en wijzigingen aan bestanden die de CLI genereert vallen buiten dit voorstel.

## Capabilities

### New Capabilities

Geen.

### Modified Capabilities

- `cli-basics` regelt de kleur van terminalmeldingen en de keuze van passende vervolgopdrachten.

## Impact

De wijziging raakt de feedback en opdrachtuitvoer in `internal/cli`, de bijbehorende tests en de uitleg in de README. Uitvoerkanalen, exitcodes en omgeleide uitvoer blijven gelijk. Er zijn geen nieuwe afhankelijkheden nodig.
