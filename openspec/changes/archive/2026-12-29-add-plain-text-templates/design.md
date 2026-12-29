# Design

## Context

De configuratie vereist per build een template en formaten. De CLI plant bestandsnamen vóór het renderen. De renderer kent lokale en ingebouwde templates en levert een momentopname per CV. De server gebruikt nu HTML voor de pagina en een aparte printweergave voor PDF.

## Goals / Non-Goals

Houd de formattering op één plek. Behoud de bestaande CLI, naamgeving, lokale voorrang en validatie. De twee vaste teksttemplates introduceren geen lokale `index.txt`, stijloptie of eigen bestandsformaat voor CV-invoer.

## Decisions

### Eén indeling met twee tekenreeksen

Gebruik de gevalideerde JSON Resume-velden rechtstreeks. Toon naam en functie, contact en profielen, samenvatting, doel, werk, vrijwilligerswerk, opleiding, onderscheidingen, certificaten, publicaties, vaardigheden, talen, interesses, referenties en projecten. Behoud de volgorde binnen groepen. Sla lege waarden, foto’s, `meta`, `custom` en onbekende velden over. Gebruik de bestaande Markdown-parser voor opgemaakte profieltekst en toon links met hun bestemming.

Verkort voorbeeld voor dezelfde gegevens in beide stijlen

```text
SKILLS
┌────────────────┬──────────────────────────────┐
│ Languages      │ Go, Python, JavaScript       │
│ Infrastructure │ Docker, Kubernetes, Git      │
└────────────────┴──────────────────────────────┘

SKILLS
+----------------+------------------------------+
| Languages      | Go, Python, JavaScript       |
| Infrastructure | Docker, Kubernetes, Git      |
+----------------+------------------------------+
```

Gebruik 80 schermkolommen inclusief randen en tussenruimte. Breek eerst op woordgrenzen en zo nodig tussen volledige tekenclusters. Gebruik spaties voor uitlijning. Neutraliseer besturingstekens vóór breedtemeting. Houd bij vervolgregels de kolom en lijstinspringing vast. Tel schermcellen in plaats van bytes. Beoordeel bij implementatie of een bestaande Go-bibliotheek nodig is voor samengestelde en brede tekens.

### Selectie en uitvoer

- Registreer `unicode` en `ascii` als ingebouwd type `txt`. Baseer formaatkeuze op het werkelijk gevonden type vóór het plannen van uitvoerpaden. Zo behoudt een gelijknamige lokale HTML-template haar eigen automatische keuze. Beperk de uitzondering op `template init --from` tot de vaste tekstweergaven.
- Laat de bestaande controle voor configuratie, `build add`, `doctor` en `build` dezelfde combinaties toelaten. Behoud de verplichte template en de bestaande bestandsstam. Een TXT-build zonder PDF heeft geen installatieadvies voor een ontbrekend uitvoerformaat nodig.
- Maak één UTF-8-tekst met LF-regels en een afsluitende regelovergang. Gebruik voor HTML een veilig geëncodeerd `pre`-element met monospacelettertype. Gebruik een passende printbreedte en de bestaande Chromium-route voor PDF. Kies voor Markdown een codeblok met een afbakening langer dan elke reeks backticks in de tekst.
- Scheid het publicatieformaat van de HTML-eis van `site`. Gebruik de tekst voor GET en HEAD en uitsluitend de printweergave voor PDF. Laat schermdecoratie van RM-072 en RM-059 alleen op HTML werken. Houd MIME-type en schermbytes bij elkaar bij herladen. Zorg dat serverstatus en tips geen HTML of knop beloven voor een tekstpublicatie.

## Risks / Trade-offs

- Een terminal met een afwijkend lettertype of andere breedteregels kan symbolen anders uitlijnen. Controleer de voorbeelden met een monospacelettertype en test ook tekens van twee cellen.
- De lopende DOCX-wijziging beschrijft kopieerbare ingebouwde templates. Houd bij het samenvoegen van de specificaties de uitzondering voor vaste teksttemplates en alle bestaande DOCX-scenario’s in stand. Beperk de knopregel uit RM-072 daarbij tot geserveerde HTML.
- Tekst ondersteunt geen script voor live reload. Een nieuw verzoek ziet de bijgewerkte versie. De server hoeft daarvoor geen extra route aan te bieden.
