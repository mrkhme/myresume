# Proposal

## Why

Bij CV's met tabellen, zijbalken of wisselende sectiekoppen kan een periode bij de verkeerde functie terechtkomen. Ook geldige YAML kan deze fout bevatten. RM-106 vraagt daarom om controle van de inhoudelijke koppelingen.

## What Changes

- Herken aanvullende Nederlandse en Engelse koppen en datumvormen, ook binnen één document.
- Gebruik tabelrijen en kolommen om functies, werkgevers, opleidingen en periodes bij elkaar te houden.
- Bewaar dubbelzinnige fragmenten voor handmatige controle. Beperk de uitbreiding tot de bestaande CV-secties en lokale herkenning.

## Capabilities

### New Capabilities

- `resume-recognition`: herkenning van samengestelde indelingen en taalvarianten bij CV-import.

### Modified Capabilities

## Impact

Vereist [import-docx-resume](../2026-12-29-import-docx-resume/proposal.md). De herkenning werkt op de gedeelde documentblokken. [import-pdf-resume](../2026-12-29-import-pdf-resume/proposal.md) kan dezelfde herkenning gebruiken zodra die lezer beschikbaar is. Geen nieuwe opdracht, OCR, AI of wijziging in het CV-schema.
