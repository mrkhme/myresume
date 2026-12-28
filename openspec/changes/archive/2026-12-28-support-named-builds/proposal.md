# Proposal

## Why

Eén CV kan meerdere versies nodig hebben met elk een eigen template en uitvoerformaten (RM-099). De huidige build kiest één template en gebruikt vaste bestandsnamen die eerdere resultaten kunnen overschrijven (RM-058).

## What Changes

- **BREAKING** Vervang `output.formats` in configuratiebestanden door een verplichte, niet-lege lijst `builds`. Elke build heeft een unieke `name`, een `template`, een lijst `formats` en eventueel `filename`.
- Voer alle builds uit of kies er één met `--name`. Behoud eenmalige builds met `--template` of `--format`, ook zonder configuratie. Alle builds delen één bron.
- **BREAKING** Schrijf standaard `<bronstam>-<templatenaam>.<formaat>` of met een eigen naam `<filename>.<formaat>`. Controleer alle geselecteerde builds vóór het schrijven.
- Laat `init` de beschikbare formaten vastleggen. Toon de effectieve instellingen per build, ook bij `doctor`.

## Capabilities

### New Capabilities

Geen.

### Modified Capabilities

- `workspace` valideert de lijst en levert een bruikbare startconfiguratie.
- `resume-build` bepaalt de selectie, bron, bestemmingen en foutafhandeling.
- `resume-export` onderscheidt vaste formaten van automatische keuzes.
- `resume-templates` gebruikt de nieuwe uitvoernaam voor het Markdown-voorbeeld.
- `workspace-diagnostics` controleert alle geconfigureerde builds.
- `cli-basics` toont de juiste bestanden en buildnamen.

## Impact

Raakt configuratie, CLI, initialisatie, tests, voorbeeldbestanden en documentatie. Verwerk `skip-optional-init-directories` eerst. Dit voorstel vormt de basis voor `manage-build-configurations` en `support-docx-templates`. Het Word-voorbeeld volgt met `add-builtin-docx-templates`. Publicaties blijven zelfstandig. Afzonderlijke bronnen per build, automatische migratie en nieuwe formaten vallen erbuiten.
