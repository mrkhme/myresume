# Proposal

## Why

Onduidelijke tekst uit RM-106 kan handmatige indeling vragen. Een optioneel model kan voorstellen waar zo'n passage hoort terwijl de gebruiker de bron kan controleren.

## What Changes

- Laat `myresume import … --ai` uitsluitend onzekere passages aan een expliciet gekozen provider voorleggen.
- Vereis afzonderlijke toestemming per opdracht voor externe verwerking. Behoud de offline route als standaard.
- Accepteer alleen controleerbare verwijzingen naar brontekst. Laat een gebruiker suggesties beoordelen in YAML.
- Geen eigen providerbeheer, vrije tekstgeneratie, automatische correctie of koppeling aan een editor.

## Capabilities

### New Capabilities
- `resume-import-assistance` geeft optionele, herleidbare indelingssuggesties.

### Modified Capabilities

## Impact

Vereist `import-docx-resume` en providerselectie uit RM-085. Gebruik RM-086 zodra configuratie daaruit komt. De providerinterface is nog niet vastgesteld. De implementatie wacht op expliciete selectie en onderscheid tussen lokale en externe verwerking.
