# Proposal

## Why

Wie een bewerkbaar CV wil versturen, moet direct een verzorgd document kunnen maken zonder eerst in Word een template te ontwerpen. Twee voorbeelden laten zien hoe je dezelfde velden voor verschillende lezers opmaakt.

## What Changes

- Lever `modern-docx` met kleuraccenten en `classic-docx` met een sobere zwart-witopmaak mee in de executable.
- Maak beide beschikbaar via `template list`, `build` en `template init <naam> --from <bron>`. Een kopie bevat de bewerkbare placeholders.
- Voeg aan de standaardconfiguratie een uitgecommentarieerde Word-build toe. De eerste build blijft ongewijzigd.
- Gebruik dezelfde zichtbare CV-velden voor beide ontwerpen. Voeg geen eigen conversieroute of Word-installatieplicht toe.

## Capabilities

### New Capabilities

Geen.

### Modified Capabilities

- `resume-templates` beschrijft de twee ingebouwde Word-ontwerpen en hun inhoud.

## Impact

Vereist [support-docx-templates](../support-docx-templates/proposal.md) en daarmee [support-named-builds](../support-named-builds/proposal.md). Werkt onafhankelijk van `build add` en `build list`. Raakt de ingebouwde bestanden en registratie in `internal/render`, de voorbeeldconfiguratie in `internal/workspace`, CLI-hulp, tests en documentatie.
