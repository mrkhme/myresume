# Design

## Context

De editor van RM-105 valideert YAML na een korte typpauze en bewaart de oorspronkelijke tekst voor expliciet opslaan. De omzetting naar CV-velden laat commentaar weg. De importer van RM-106 markeert twijfelgevallen met `# REVIEW: `.

## Goals / Non-Goals

Hergebruik de bestaande voorbeeldactie en teksteditor. Bewaar geen aparte afhandelstatus en stuur geen inhoud van opmerkingen naar de renderer.

## Decisions

- Bepaal regelnummers in de Go-controller bij het actuele voorbeeld. Een zoekactie op tekst alleen telt ook regels binnen meerregelige YAML-waarden. Geef daarom in een tijdelijke kopie elke kandidaatregel direct na de `#` een uniek herkenningsteken met regelnummer. Lees die kopie met de bestaande YAML-bibliotheek als knopen en verzamel alleen tekens uit commentaar. Sla deze stap over als het voorvoegsel ontbreekt. Valideer, toon en bewaar steeds de originele invoer.
- Geef alleen gesorteerde regelnummers terug. Eén toegankelijke knop met het aantal punten verplaatst de cursor naar de volgende opmerking en springt na de laatste terug naar de eerste. Een tweede weergave van mogelijk gevoelige brontekst is overbodig.
- Verberg navigatie zodra de tekst wijzigt en herstel die bij het nieuwste geldige resultaat. Houd de bestaande foutmelding, conflictcontrole en opslagroute in stand.

## Risks / Trade-offs

- Extra ontleding bij controlepunten → gebruik de bestaande typpauze en test herhaalde identieke opmerkingen, bloktekst en opmerkingen onderaan het bestand.
- Handmatig geschreven opmerkingen met dezelfde markering tellen mee → vermeld de betekenis van het voorvoegsel in de gebruikershandleiding.

## Migration Plan

Na beide vereiste changes kan de editor bestaande gemarkeerde YAML openen. Oudere versies tonen de opmerkingen als gewone tekst. Er is geen bestandsmigratie nodig.
