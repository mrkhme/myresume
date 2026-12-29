# Tasks

## 1. Voorbeelden genereren

- [x] 1.1 Maak `tools/generate-examples.ps1` met de bestaande CLI. Controleer vanuit een tijdelijke aanroepmap met spaties de lokale configuraties, zes ingebouwde templates, elf lokale varianten, CSS en alle verwachte uitvoerbestanden met Chromium.
- [x] 1.2 Test met een tijdelijk profiel zonder Chromium dat alle overige formaten ontstaan, de exitcode ongelijk aan nul is, het profiel ongewijzigd blijft en de aanroepmap wordt hersteld.
- [x] 1.3 Beschrijf het gebruik in `docs/DEVELOPMENT.md` en controleer de opdracht vanuit een map buiten de repository.

## 2. Herhalen en opnieuw beginnen

- [x] 2.1 Behoud bestaande invoer bij herhaling. Test met aangepast CV, configuratie en CSS dat de uitvoer verandert, de invoer intact blijft en geen dubbele builds ontstaan.
- [x] 2.2 Implementeer `-Force` en documenteer het verlies van eigen wijzigingen. Test in tijdelijke mappen dat alleen de twee herkende werkmappen opnieuw ontstaan en een bestand ernaast behouden blijft.
- [x] 2.3 Voeg negatieve tests toe voor een onbekend tweede doel, een link of junction en omgeleide schrijfpaden. Controleer dat beide werkmappen en externe bestanden intact blijven bij weigering.
