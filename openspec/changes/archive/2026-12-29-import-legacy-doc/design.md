# Design

## Context

De DOCX-import levert herkenning en veilige YAML-uitvoer. Voor het starten van een lokaal programma bestaat in `internal/chromium/pdf.go` al een patroon met een tijdelijk profiel, aparte werkmap en tijdlimiet.

## Goals / Non-Goals

Beperk de wijziging tot de stap vóór de DOCX-lezer. Houd LibreOffice buiten de installatie van myresume en buiten alle andere opdrachten.

## Decisions

- Gebruik lokaal LibreOffice voor het binaire Word-formaat. Een eigen binaire parser zou tabellen, kopteksten en tekstvakken opnieuw moeten ontsluiten. Vergelijk de conversie met een origineel DOCX met die elementen.
- Controleer bronformaat en grootte vooraf en dwing het binaire Word-invoerfilter af. Gebruik in een privémap een kopie met vaste naam. Start de lokaal gevonden converter zonder shell via een begrensd proces met een [eigen profiel](https://help.libreoffice.org/latest/en-US/text/shared/guide/start_parameters.html) en het [DOCX-filter](https://help.libreoffice.org/latest/en-US/text/shared/guide/convertfilters.html) `Office Open XML Text`.
- Toets vóór vrijgave per platform of de converter met geblokkeerde macro's en externe updates, afgeschermde bestanden en zonder netwerk kan draaien. Een apart profiel en `--headless` alleen bieden onvoldoende bescherming. Sta DOC-conversie uitsluitend toe bij bewezen isolatie en controleer de vereisten bij elke start.
- Stop bij fouten of annulering ook onderliggende processen. Accepteer alleen het verwachte reguliere uitvoerbestand binnen de privémap, zonder symlinks. Pas alle DOCX-limieten toe en ruim de map vóór publicatie op. Geef uitsluitend eigen foutmeldingen door.

## Risks / Trade-offs

- Verschillen tussen converterversies → leg de geteste combinaties vast en controleer kopteksten en tekstvakken apart op verlies.
- Ontbrekende isolatie op een platform → weiger daar DOC-import met advies over handmatig opslaan als DOCX.
