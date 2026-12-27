# Proposal

## Why

Een gebruiker moet nu ieder CV afzonderlijk controleren en kan ongepubliceerde varianten missen.

## What Changes

- Voeg optioneel `validate --all` toe voor de standaardbron, varianten onder `resumes/` en publicatiebronnen.
- Meld alle fouten samen. Losse validatie en `build` behouden hun gedrag.

## Capabilities

### New Capabilities


### Modified Capabilities
- `resume-validation` staat de nieuwe modus toe en begrenst de bestandsselectie.

## Impact

Cobra, `internal/cli/validate.go`, tests en README. Markdown kan afzonderlijk landen. De scan blijft beperkt tot YAML en JSON.
