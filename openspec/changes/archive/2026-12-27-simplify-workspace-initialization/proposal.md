# Proposal

## Why

Na initialisatie ontbreekt een bruikbaar voorbeeld en zonder configuratie toont de server geen cv. Eén set standaardinstellingen maakt een nieuwe werkmap meteen bruikbaar, ook zonder Chromium.

## What Changes

- **BREAKING** Vervang `master-resume.yaml` door `resume.yaml` met John Doe, werkervaring en opleidingen. Verwijder `--example` en voeg geen lege modus toe.
- Schrijf een toegelichte configuratie en bouw meteen een voorbeeld. Behoud bestaande bestanden bij herhaling.
- **BREAKING** Gebruik ook zonder configuratie de lokale publicatie op `/` en bouw `resume.html` in de werkmap in plaats van `dist/index.html`.
- Genereer automatisch ook `resume.pdf` als Chromium beschikbaar is. Respecteer expliciete formaten.
- Bied `init <map> --setup` naast `setup` voor installatie per gebruiker.

## Capabilities

### New Capabilities

### Modified Capabilities

- `workspace` regelt startbestanden, voorbeeldbuild en standaardwaarden.
- `resume-validation` controleert de nieuwe standaardbron.
- `resume-serving` gebruikt een standaardpublicatie bij ontbrekende instellingen.
- `resume-build` wijzigt de HTML-bestandsnaam en voorbeeldweergave.
- `resume-export` kiest de formaten bij elke build.
- `pdf-renderer` staat installatie via beide expliciete opdrachten toe.
- `resume-templates` toont hetzelfde voorbeeld in Markdown.

## Impact

Wijzig CLI, configuratie, werkmap, renderercontrole, tests, help en documentatie. Geen migratie, nieuwe afhankelijkheid of wijziging aan templatebestandsnamen en website-export. Het voorstel kan onafhankelijk van `add-runtime-image` worden uitgevoerd. Dat image blijft het zelfstandige `setup` gebruiken.
