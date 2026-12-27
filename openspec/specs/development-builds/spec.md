# development-builds Specification

## Purpose

Ontwikkelaars kunnen een geteste wijziging op verschillende systemen uitproberen en controleren welke bronversie zij draaien.

## Requirements

### Requirement: Wijzigingen automatisch toetsen
De workflow MUST op elke push naar `main` en bij het openen, heropenen of bijwerken van een pull request naar `main` automatisch de controles uitvoeren.

#### Scenario: Geslaagde wijziging
- **WHEN** een commit op main komt of ter beoordeling wordt aangeboden
- **THEN** toont GitHub de uitslag voor formattering, modules, statische analyse, kwetsbaarheidscontrole en de tests op Windows, Linux en macOS, inclusief racecontrole op Linux

#### Scenario: Controle mislukt
- **WHEN** een van de vereiste controles faalt
- **THEN** markeert GitHub de run als mislukt en worden geen ontwikkelbuilds van die run aangeboden

### Requirement: Downloadbare ontwikkelbuilds
Een geslaagde run MUST gedurende veertien dagen aparte downloads aanbieden voor Windows amd64, Linux amd64 en arm64 en macOS amd64 en arm64, zonder een tag, release of pakketpublicatie te maken.

#### Scenario: Linux testen
- **WHEN** een tester de Linux-download voor de eigen architectuur uitpakt
- **THEN** bevat het archief een uitvoerbare `myresume` die zonder Go-installatie of setup de hulp en versie kan tonen

#### Scenario: Windows testen
- **WHEN** een tester de Windows-download uitpakt
- **THEN** kan de tester direct `myresume.exe version` uitvoeren

### Requirement: Herkomst en integriteit controleren
Elke download MUST een SHA-256-controlesom voor het geleverde programma bevatten. De versie-uitvoer MUST de ontwikkelversie, volledige geteste commit, UTC-bouwtijd en het juiste platform vermelden.

#### Scenario: Dezelfde wijziging vergelijken
- **WHEN** de tester de Windows- en Linux-build van dezelfde run controleert
- **THEN** komen de afzonderlijke controlesommen overeen met hun eigen bestanden en tonen beide builds dezelfde commit en versie `dev-<korte SHA>`

#### Scenario: Testbuild kiezen
- **WHEN** een nieuwere pull request naast een eerdere geslaagde push naar main bestaat
- **THEN** selecteert de gedocumenteerde downloadprocedure voor main uitsluitend de geslaagde push en vermeldt ze hoe de gebruiker de commit controleert
