# Proposal

## Why

Na een templatewijziging wil ik de bestanden direct kunnen bekijken en bewerken. Nu moet ik daarvoor telkens dezelfde werkmappen, templates en builds instellen.

## What Changes

- Laat `tools/generate-examples.ps1` onder de huidige map zelfstandige voorbeelden maken met het meegeleverde CV, alle ingebouwde templates en de lokale varianten van `template init`.
- Gebruik bestaande CLI-opdrachten voor configuratie, CSS, templates en alle bijbehorende uitvoerformaten. Gebruik de bestaande Chromium-installatie.
- Vernieuw de uitvoer met behoud van eigen aanpassingen. Met `-Force` kan de gebruiker de gegenereerde werkmappen opnieuw laten aanmaken.
- Geen rapport, nieuwe CV-bronnen, installatie of wijziging van de CLI.

## Capabilities

### New Capabilities

Geen.

### Modified Capabilities

- `developer-tools` beschrijft het lokaal genereren en veilig vernieuwen van voorbeelden.

## Impact

RM-027 raakt het PowerShell-script, de bijbehorende controles en de ontwikkelhandleiding. De Word-voorbeelden vereisen de CLI-functionaliteit uit [support-docx-templates](../support-docx-templates/proposal.md) en [add-builtin-docx-templates](../add-builtin-docx-templates/proposal.md).
