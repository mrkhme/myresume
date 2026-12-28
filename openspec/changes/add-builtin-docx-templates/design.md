# Design

## Context

De huidige registratie in `internal/render/list.go` koppelt ingebouwde namen aan type, versie en bron. `InitFrom` kiest de ingebouwde bron rechtstreeks. De eerdere proef in `tools/docx` controleert vier tekstalinea’s, maar bewijst nog geen paginaopmaak of bewerkbaarheid in Word.

## Goals / Non-Goals

Beide documenten moeten na kopiëren bruikbaar blijven met dezelfde invulregels als een eigen `index.docx`. Het verschil zit in de Word-stijlen en de indeling. De gebruiker hoeft geen speciale velden in de CV-bron toe te voegen. Foto’s en externe bronnen zijn geen vereiste voor deze ontwerpen.

## Decisions

- Neem per ontwerp één opgeschoonde `index.docx` op in het bestaande ingebouwde bestandssysteem. Registreer beide met type `docx` en een eigen versie. Gebruik dezelfde bestanden voor export en rendering om verschillen tussen de ingebouwde en de gekopieerde versie te voorkomen.
- Gebruik Word-stijlen voor naam, functietitel, sectiekop, functie, datum, alinea en lijst. Modern krijgt links uitgelijnde naam en donkerblauwe accenten. Classic krijgt een gecentreerde naam en dunne zwarte lijnen onder de sectiekoppen. Gebruik normale tekst, tabstops en alinea-afstanden zodat de leesvolgorde ook bij lange namen intact blijft.
- Houd sectiekoppen bij de volgende alinea en laat lange beschrijvingen vrij doorlopen. Gebruik echte opsommingen voor `work[].highlights`. Test voorwaardelijke secties, geneste herhalingen en de laatste baan zonder einddatum.
- Begin met dezelfde velden als het voorbeeld in `internal/workspace/resume.yaml`, aangevuld met telefoonnummer en website wanneer aanwezig. Leg de opgenomen velden vast bij de voorbeelden. Neem geen volledige brondocumenten, revisies, opmerkingen, auteursgegevens of onzichtbare voorbeeldtekst op.
- Gebruik voor de uitgecommentarieerde build de naam `word`. Laat `filename` weg zodat de gebruiker de standaardnaam ziet. Gebruik voor Classic ook een voorbeeld van een rechtstreekse build.

## Risks / Trade-offs

- Opmaak kan anders afbreken bij andere lettertypen → test korte en lange fictieve CV’s in Word en controleer leesvolgorde en bij elkaar horende alinea’s in plaats van exacte paginanummers.
- Een DOCX is lastig te beoordelen in een tekstdiff → vergelijk de zichtbare inhoud en relevante stijlen per ontwerp en controleer alle pakketonderdelen op achtergebleven testgegevens.
