# Proposal

## Why

RM-043 maakt het mogelijk om per map een zelfstandig CV te beheren met gedeelde instellingen en templates. Nu vereist elk nieuw project een expliciet doelpad en een eigen configuratie om persoonlijke voorkeuren vast te leggen.

## What Changes

- **BREAKING** `myresume init` zonder argument maakt ontbrekende gebruikersinstellingen in `~/.myresume/` en een voorbeeld-CV in de huidige map. Bij een lokale `config.yaml` stopt de opdracht vóór elke wijziging met een verwijzing naar `myresume init .`.
- Kies één configuratie via `--config`, lokaal, globaal of ingebouwde waarden. Houd CV, publicatiebronnen en uitvoer per map gescheiden. Behoud het gedrag van `init <map>`.
- Maak bij een nieuwe bron een HTML-voorbeeld en bij beschikbaar Chromium ook PDF. Behoud bestaande bestanden. Laat de globale startconfiguratie de standaardpublicatie aan de server over.
- Houd templates ingebouwd. Exporteer alleen op verzoek naar de actieve templatemap en toon het volledige doelpad.

## Capabilities

### New Capabilities

Geen.

### Modified Capabilities

- `workspace` regelt configuratiekeuze, padbasissen, veilige initialisatie en voorbeeldbestanden.
- `resume-templates` bepaalt de exportlocatie en bevestiging.

## Impact

Raakt `internal/config`, `internal/workspace`, CLI-opdrachten, tests en documentatie. Bouw voort op `skip-optional-init-directories` en `support-named-builds`. Behoud de afzonderlijke keuze van bestaande beheerbestanden in `manage-build-configurations`. Geen configuratiemigratie, centrale CV-opslag, automatische template-export of nieuwe afhankelijkheden.
