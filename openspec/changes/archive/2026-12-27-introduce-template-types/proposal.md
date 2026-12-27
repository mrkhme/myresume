# Proposal

## Why

De CLI herkent alleen templates met `index.html`. Een eigen Markdown-template moet onder dezelfde templatemap kunnen staan met een vrij gekozen naam en eigen bouwblokken.

## What Changes

- Herken per map precies één hoofdbestand, `index.html` of `index.md`. Behoud de bestaande zoekvolgorde per naam.
- Voeg `--type html|md` toe aan `template init`, met HTML als standaard en `--flat` voor beide typen.
- **BREAKING** Voeg de kolom `TYPE` toe aan `template list`. Wijs mappen met beide hoofdbestanden af.

## Capabilities

### New Capabilities

Geen.

### Modified Capabilities

- `resume-templates` krijgt typeherkenning, getypeerde starters en een typekolom.
- `resume-build` kiest de effectieve template op naam over beide typen heen.

## Impact

Dit raakt `internal/cli`, `internal/render`, tests, CLI-hulp en templatedocumentatie. De werkmapindeling, `myresume init` en configuratie blijven gelijk.

Dit voorstel staat los van `remove-markdown-input`. Het levert de basis voor `add-markdown-export`, dat de Markdown-rendering en het ingebouwde template `modern-md` toevoegt. DOCX valt buiten de scope.
