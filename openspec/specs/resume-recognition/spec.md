# resume-recognition Specification

## Purpose

De import houdt gegevens uit meertalige CV's en samengestelde indelingen bij de juiste functie of opleiding.

## Requirements

### Requirement: Tweetalige secties en periodes

De importer MUST binnen één CV Nederlandse en Engelse sectievarianten en maandnamen kunnen combineren. Datums MUST hun oorspronkelijke precisie behouden en lopende functies krijgen geen verzonnen einddatum.

#### Scenario: Verschillende talen in één CV
- **WHEN** een CV onder ‘Loopbaan’ een functie met ‘mrt. 2020 – present’ en onder ‘Academic background’ een opleiding met ‘September 2015 – 2019’ bevat
- **THEN** krijgt de functie startDate "2020-03" zonder endDate en de opleiding startDate "2015-09" en endDate "2019"

### Requirement: Ruimtelijke samenhang behouden

De importer MUST gegevens binnen dezelfde tabelrij of zelfstandige kolom bij elkaar houden. Bij onvoldoende bewijs voor een koppeling MUST de import de onzekere tekst als controlepunt bewaren zonder deze aan een willekeurig veld toe te wijzen.

#### Scenario: Periodes in aparte cellen
- **WHEN** twee banen in afzonderlijke tabelrijen staan met de bijbehorende periodes in een tweede cel per rij
- **THEN** bevat elke werkervaring uitsluitend de periode uit haar eigen rij in de volgorde van het document

#### Scenario: Zijbalk
- **WHEN** een kolom ‘Skills’ naast ‘Werkervaring’ staat en de regels op dezelfde hoogte staan
- **THEN** blijven de vaardigheden en functiebeschrijvingen gescheiden in skills en work

#### Scenario: Losse datum
- **WHEN** twee herkenbare functies slechts één losse periode zonder eenduidige koppeling hebben
- **THEN** blijft de periode als YAML-opmerking ter controle bewaard en ontbreekt die bij beide functies
- **AND** de CLI telt dit controlepunt mee zonder de tekst te tonen
