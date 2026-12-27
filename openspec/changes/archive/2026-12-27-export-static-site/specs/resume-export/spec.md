## ADDED Requirements

### Requirement: Eén verplaatsbare website
`myresume site [bestand] --output <map>` MUST één CV als `index.html` met de via `image`, `asset` en `style` gebruikte lokale bestanden onder `assets/` schrijven. De opdracht MUST de bron- en templatekeuze van build inclusief `--template` gebruiken, relatieve verwijzingen genereren en offline zonder Chromium werken. De opdracht MUST geen ongevraagde bestanden publiceren.

#### Scenario: Lokale website verplaatsen
- **WHEN** iemand een CV met een foto en een eigen template met stylesheet en gelijknamig logo exporteert en de map verplaatst
- **THEN** verwijst index.html naar alle drie de bestanden binnen de verplaatste map en ontbreken andere CV’s, configuratie, afdruktemplate en PDF

#### Scenario: Standaardbron
- **WHEN** iemand `site --output web` zonder expliciete bron uitvoert
- **THEN** bevat web de webweergave van de standaardbron, onafhankelijk van de gekozen buildformaten

### Requirement: Nieuwe doelmap
De gebruiker MUST een nieuwe doelmap opgeven, relatief aan de aanroepmap of absoluut. De CLI MUST bij ongeldige invoer, bestaande bestemming of ontbrekend lokaal bestand stoppen met een fout en zonder gedeeltelijke uitvoer. Bij succes MUST de CLI het pad naar index.html tonen tenzij `--quiet` geldt.

#### Scenario: Bescherming van een bestaande map
- **WHEN** de uitvoermap al bestaat
- **THEN** faalt de opdracht en blijft alle inhoud ongewijzigd

#### Scenario: Onvolledige bron
- **WHEN** een via `asset` gevraagde lokale afbeelding ontbreekt
- **THEN** blijft de doelmap afwezig en meldt stderr de oorzaak
