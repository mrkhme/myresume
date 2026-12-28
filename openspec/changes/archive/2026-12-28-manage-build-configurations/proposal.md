# Proposal

## Why

Wie meerdere builds gebruikt, wil de uitvoernamen vooraf kunnen zien en een build kunnen toevoegen zonder zelf YAML te bewerken. Een fout bij het toevoegen mag geen instellingen of opmerkingen kosten.

## What Changes

- Toon met `myresume build list` alle geconfigureerde builds in volgorde, inclusief de effectieve bestandsnaam zonder extensie.
- Voeg met `myresume build add <naam> --template <template> --format <formaten> [--filename <stam>]` één gevalideerde build toe aan de gekozen configuratie.
- Houd de bestaande instellingen en opmerkingen intact. Geen CV genereren, builds wijzigen of verwijderen, of aparte bron per build instellen.

## Capabilities

### New Capabilities

- `build-management` omvat het bekijken en veilig uitbreiden van de lijst `builds` vanuit de CLI.

### Modified Capabilities

Geen.

## Impact

Vereist `support-named-builds` voor het configuratiemodel, de validatie en de naamgeving. DOCX volgt via `support-docx-templates` en gebruikt dezelfde regels. De wijziging raakt `internal/cli`, `internal/config`, hun tests en de README.
