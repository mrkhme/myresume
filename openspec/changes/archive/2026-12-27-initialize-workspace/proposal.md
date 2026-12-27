# Proposal

## Why

De CLI kan de installatie controleren, maar een gebruiker moet de CV-werkmap nog zelf inrichten. Eén expliciete opdracht moet een bruikbaar startpunt bieden, ook wanneer iemand al een master-CV heeft.

## What Changes

- Voeg `myresume init <map>` toe. Vereis een doel, met `.` voor de huidige map.
- Maak ontbrekende mappen, een minimale configuratie en een bewerkbaar masterbestand. Bied met `--example` fictieve voorbeeldinhoud aan.
- Laat bestaande bestanden, inclusief een eigen `.gitignore`, intact. Publiceer niets en download geen software.
- Leg de standaardwaarden, validatie, voorrang en padregels voor werkmapconfiguratie vast. Laat hulp en versie onafhankelijk van de werkmap.

## Capabilities

### New Capabilities

- `workspace`: een persoonlijke werkmap veilig aanmaken, aanvullen en de bijbehorende instellingen bepalen.

### Modified Capabilities

## Impact

Wijzigingen raken Cobra, de bestaande configuratiecode met Viper, een nieuw intern werkmappakket, tests en README. De eerste gebruikers van de configuratie voor CV-validatie, generatie en publicatie volgen in afzonderlijke changes. Er is geen migratie van persoonlijke gegevens nodig.
