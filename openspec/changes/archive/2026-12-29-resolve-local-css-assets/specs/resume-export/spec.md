# Spec Delta

## ADDED Requirements

### Requirement: Verplaatsbare CSS-bronnen
`myresume site` MUST de lokale lettertypen en rasterafbeeldingen uit de gebruikte webstylesheets onder `assets/` publiceren. De verwijzingen MUST relatief aan het geëxporteerde CSS-bestand werken zonder bronpaden prijs te geven. Alleen gebruikte bestanden mogen worden meegenomen.

#### Scenario: Verplaatste site
- **WHEN** de site een lettertype en twee verschillende achtergronden met dezelfde bestandsnaam gebruikt en de uitvoermap wordt verplaatst
- **THEN** laden beide afzonderlijke afbeeldingen en het font offline vanuit de nieuwe locatie en ontbreken ongebruikte bestanden en bronnen die alleen de printtemplate gebruikt

#### Scenario: Ontbrekende achtergrond
- **WHEN** een webstylesheet naar een ontbrekende afbeelding verwijst
- **THEN** meldt de opdracht de oorzaak en blijft de nieuwe doelmap afwezig
