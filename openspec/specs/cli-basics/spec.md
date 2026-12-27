# cli-basics Specification

## Purpose

Met myresume kan de gebruiker beschikbare opdrachten ontdekken en de geïnstalleerde versie controleren, ook buiten een CV-werkmap.

## Requirements

### Requirement: Hulp bij het starten
De CLI MUST zonder argumenten en met `--help` of `-h` de beschikbare opdrachten en algemene opties op stdout tonen en met code 0 afsluiten.

#### Scenario: Eerste kennismaking
- **WHEN** de gebruiker `myresume` uitvoert
- **THEN** toont de hulp minstens `version` en de opties voor diagnostiek, met een succesvolle exitcode

#### Scenario: Hulp bij een opdracht
- **WHEN** de gebruiker `myresume version --help` uitvoert
- **THEN** beschrijft stdout het gebruik van de versieopdracht en blijft stderr standaard leeg

### Requirement: Herkenbare build
De opdracht `myresume version` MUST de programmanaam, versie, commit, bouwdatum, Go-versie en het doelplatform op stdout tonen en met code 0 afsluiten.

#### Scenario: Lokale build zonder releasegegevens
- **WHEN** de gebruiker een lokaal gebouwde executable zonder ingesloten releasegegevens om de versie vraagt
- **THEN** toont de CLI `myresume dev`, `unknown` voor commit en bouwdatum en de werkelijke Go-versie en combinatie van besturingssysteem en architectuur

#### Scenario: Build met releasegegevens
- **WHEN** een executable met versie `v0.1.0`, commit `abc1234` en bouwdatum `2026-12-27T12:00:00Z` de versie toont
- **THEN** verschijnen deze drie waarden ongewijzigd in de uitvoer

### Requirement: Onafhankelijk van werkmap en netwerk
Hulp en versie-informatie MUST offline werken zonder een CV, configuratiebestand of renderer te vereisen en zonder bestanden aan te maken of aan te passen.

#### Scenario: Lege werkmap
- **WHEN** de gebruiker zonder netwerk en zonder voorafgaande setup hulp en versie-informatie opvraagt in een lege map
- **THEN** slagen beide opdrachten en blijft de map leeg

### Requirement: Diagnostiek gescheiden houden
De CLI MUST diagnostiek uitsluitend op stderr schrijven en de gevraagde uitvoer op stdout behouden bij `--verbose` (`-v`), `--quiet` (`-q`) en `--no-color`.

#### Scenario: Uitgebreide uitvoer
- **WHEN** de gebruiker `myresume version -v --no-color` uitvoert
- **THEN** blijft stdout gelijk aan de gewone versie-uitvoer en vermeldt stderr de uitgevoerde opdracht zonder ANSI-kleurcodes

#### Scenario: Stille uitvoer
- **WHEN** de gebruiker `myresume --quiet version` uitvoert
- **THEN** blijft de volledige versie zichtbaar en is stderr leeg

### Requirement: Ongeldige invoer afwijzen
De CLI MUST bij ongeldige invoer met een niet-nulcode afsluiten, stdout leeg laten en één begrijpelijke fout op stderr melden, ook in stille modus.

#### Scenario: Onbekende invoer
- **WHEN** de gebruiker een onbekende opdracht, onbekende vlag of extra argument bij `version` meegeeft
- **THEN** noemt de fout de ongeldige invoer en verwijst naar de hulp

#### Scenario: Tegenstrijdige vlaggen
- **WHEN** de gebruiker `myresume version -q -v` uitvoert
- **THEN** meldt de CLI dat de twee opties elkaar uitsluiten en toont geen versie
