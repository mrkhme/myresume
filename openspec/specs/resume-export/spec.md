# resume-export Specification

## Purpose

De gebruiker kiest welke lokale bestanden de build maakt en kan een CV offline als PDF delen.

## Requirements

### Requirement: Formaat en template kiezen
`build` MUST de werkmapinstellingen toepassen en alleen expliciete `--format` en `--template` voorrang geven. De formaten html en pdf zijn afzonderlijk en kommagescheiden toegestaan. Alleen de gevraagde bestanden mogen veranderen.

#### Scenario: HTML zonder installatie
- **WHEN** iemand `build --format html --template modern` zonder Chromium uitvoert
- **THEN** ontstaat index.html met modern en blijft een bestaande PDF gelijk

#### Scenario: Standaardbuild
- **WHEN** iemand na setup een geldig voorbeeld met standaardinstellingen bouwt
- **THEN** ontstaan dist/index.html en dist/resume.pdf zonder netwerkverzoeken

#### Scenario: Alleen PDF
- **WHEN** de configuratie alleen pdf vraagt en er een print.html naast index.html staat
- **THEN** ontstaat resume.pdf met de printweergave en blijft index.html in de uitvoermap ongemoeid

### Requirement: Ontbrekende renderer
Als de build PDF moet maken en Chromium ontbreekt, MUST de opdracht met een niet-nulcode en installatiehulp stoppen vóór het schrijven.

#### Scenario: Eerste aanroep
- **WHEN** iemand vóór installatie een standaardbuild probeert
- **THEN** verwijst stderr naar `myresume setup` en blijven bestaande bestanden ongewijzigd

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
