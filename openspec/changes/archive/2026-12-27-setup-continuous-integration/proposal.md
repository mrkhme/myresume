# Proposal

## Why

Na een wijziging wil de gebruiker precies dezelfde commit op Windows en Linux kunnen uitproberen zonder zelf te compileren. Nu ontbreekt een gedeelde testuitslag en moet elke tester de executable lokaal bouwen.

## What Changes

- Test pull requests en wijzigingen op `main` via GitHub Actions op Linux, Windows en macOS.
- Lever downloadbare ontwikkelbuilds voor vijf platformcombinaties, met commit, bouwtijd en controlesom. Bewaar ze veertien dagen.
- Documenteer hoe een tester de laatste geslaagde push naar `main` selecteert, de build uitpakt en de versie controleert.
- Plan `myresume update` als zelfstandige vervolgstap vóór de eerste officiële release. Eerste testbuilds blijven via de browser en GitHub CLI bereikbaar.

## Capabilities

### New Capabilities

- `development-builds`: testresultaten en herleidbare downloads per geteste wijziging.

### Modified Capabilities

## Impact

Nieuwe workflow onder `.github/workflows/`, bijgewerkte ontwikkelinstructies en roadmap. De workflow gebruikt de bestaande versievelden. De CLI, releaseconfiguratie en lokale CV-werkmap blijven intact. Er worden geen tags, releases of containerimages gepubliceerd.
