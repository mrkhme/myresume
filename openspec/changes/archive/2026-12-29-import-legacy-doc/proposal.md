# Proposal

## Why

Oudere CV's in het binaire Word-formaat (.doc) vragen binnen RM-106 om een andere lezer dan DOCX. Via een lokale conversie kunnen ze dezelfde controles en herkenning gebruiken.

## What Changes

- Accepteer een lokaal .doc-bestand bij `myresume import cv.doc -o nieuw.yaml` als een geschikte lokale LibreOffice-installatie beschikbaar is.
- Verwerk het tijdelijke DOCX via de bestaande import. Meld dat bij conversie informatie verloren kan gaan.
- Houd de bron en bestaande resultaten intact. Lever geen aparte conversieopdracht, automatische installatie of ondersteuning voor beveiligde documenten.

## Capabilities

### New Capabilities

- `legacy-doc-import`: lokale verwerking van binaire Word-CV's met een optionele converter.

### Modified Capabilities

## Impact

Vereist [import-docx-resume](../2026-12-29-import-docx-resume/proposal.md). Alleen de DOC-route van de CLI gebruikt LibreOffice. De gewone CV-lezer, validatie en builds blijven gelijk.
