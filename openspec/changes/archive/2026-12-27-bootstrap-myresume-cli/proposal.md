# Proposal

## Why

De Go-module en ontwikkeltaken bestaan, maar er is nog geen uitvoerbare CLI. Een eerste werkende opdracht maakt de installatie controleerbaar en geeft volgende opdrachten een gedeelde aanpak voor hulp, logging en foutafhandeling.

## What Changes

- Bouw één lokaal uitvoerbaar programma met opdrachthulp en `myresume version`.
- Toon versie, commit, bouwdatum, Go-versie en platform, ook bij lokale builds zonder releasegegevens.
- Scheid opdrachtuitvoer en diagnostiek. Ondersteun uitgebreide en stille uitvoer en duidelijke fouten voor ongeldige invoer.
- Test de opdrachten geïsoleerd en met de gebouwde executable, zonder CV-bestanden of browser.

## Capabilities

### New Capabilities

- `cli-basics`: aanroepen van myresume, hulp, versie-informatie, uitvoer en procesresultaat.

### Modified Capabilities

## Impact

De implementatie voegt de eerste Go-packages toe onder `cmd/myresume` en `internal/`, met Cobra en Viper als directe afhankelijkheden. De bestaande VS Code-taken kunnen dan bouwen en testen. Werkmapconfiguratie, CV-verwerking, installatie van Chromium, server en releaseautomatisering volgen in afzonderlijke changes.
