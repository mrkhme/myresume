# Proposal

## Why

RM-048 maakt een CV direct leesbaar in een terminal of teksteditor. De gebruiker kiest tussen twee soorten kaders en kan dezelfde uitlijning behouden bij afdrukken en delen.

## What Changes

- Voeg twee vaste ingebouwde templates van type `txt` toe. `unicode` gebruikt kadertekens zoals ┌─┐ en `ascii` gebruikt +, - en |. Beide bewaren namen en andere CV-tekst in UTF-8.
- Gebruik één indeling van 80 kolommen met uitgelijnde tabellen, lijsten en regelomloop. Laat lege secties weg.
- Laat een rechtstreekse build van een teksttemplate zonder formaat alleen TXT maken. Ondersteun expliciet `txt`, `html`, `pdf` en `md`, ook samen in een benoemde build.
- Serveer op de slug altijd de platte tekst als `text/plain; charset=utf-8`. De gebruikelijke PDF-download blijft afzonderlijk beschikbaar indien ingeschakeld.

```sh
myresume build --template unicode
myresume build --template ascii --format txt,html,pdf,md
```

```yaml
builds:
  - name: terminal
    template: unicode
    formats: [txt, md]
publications:
  - slug: /cv.txt
    resume: resume.yaml
    template: ascii
```

Geen `--style`, `--stdout`, bewerkbare TXT-templates, DOCX-uitvoer of aanpassing aan `site`. Het CLI-overzicht uit RM-104 blijft apart.

## Capabilities

### New Capabilities

Geen.

### Modified Capabilities

- `resume-templates` bepaalt de twee vaste weergaven en hun inhoud.
- `resume-export` regelt de formaatkeuze en afgeleide bestanden.
- `resume-serving` levert tekst op de publicatieroute en houdt PDF gescheiden.

## Impact

Raakt de renderer, formaatvalidatie, CLI, server, tests en documentatie. Bestaande builds behouden hun formaten. De templates gebruiken de bestaande selectievolgorde. RM-071 levert de YAML-naam `slug`. Stem de HTML-specifieke bediening van RM-072 en RM-059 af op tekstpublicaties. Er is geen afhankelijkheid van nieuwe CLI-vlaggen of van RM-104.
