# resume-import Specification

## Purpose

Een gebruiker kan een bestaand CV offline omzetten naar een nieuw YAML-bestand en twijfelgevallen nalopen.

## Requirements

### Requirement: Expliciete lokale import
`myresume import <bestand> -o <doel>` MUST één lokaal DOCX-bestand zonder werkmap, netwerk of externe applicatie kunnen importeren naar een nieuw .yaml- of .yml-bestand. Relatieve paden beginnen in de aanroepmap.

#### Scenario: Zelfstandig gebruik
- **WHEN** iemand zonder configuratie `myresume import cv.DOCX -o eigen.yaml` uitvoert met herkenbare inhoud
- **THEN** ontstaat één document dat `myresume validate eigen.yaml` accepteert en blijft de bron intact

#### Scenario: Fout zonder gegevensverlies
- **WHEN** de bron beschadigd is, het doel ontbreekt als argument, al bestaat of niet schrijfbaar is, of validatie faalt
- **THEN** stopt de opdracht met een niet-nulcode, lege stdout en een fout op stderr zonder CV-waarden, gewijzigd bestaand bestand of gedeeltelijk resultaat

### Requirement: Betrouwbare indeling
De import MUST in eenvoudige enkelkoloms Nederlandse en Engelse CV's herkenbare gegevens onder basics, work, education, skills en languages indelen. De import MUST volgorde, samenhang en datumnauwkeurigheid behouden en ontbrekende feiten weglaten.

#### Scenario: Twee functies
- **WHEN** onder Werkervaring twee functies met werkgevers en periodes staan, waarvan één van maart 2020 tot heden loopt
- **THEN** krijgt elke functie de eigen werkgever en periode in bronvolgorde en krijgt de lopende functie startDate "2020-03" zonder endDate

#### Scenario: Engels CV
- **WHEN** naam en e-mailadres gevolgd worden door Education, Skills en Languages met herkenbare waarden
- **THEN** komen naam en e-mailadres onder basics en de overige gegevens in de bijbehorende lijsten zonder vertaling of verzonnen niveaus

### Requirement: Zichtbare twijfel
De import MUST ongeplaatste tekst en ambigue gegevens als afzonderlijke YAML-commentaarregels met prefix `# REVIEW: ` bij het veld of onderaan bewaren. De CLI MUST bij succes doel en aantal controlepunten melden zonder inhoud, behalve bij --quiet. Zonder betrouwbaar CV-veld MUST de import falen zonder uitvoerbestand.

#### Scenario: Onduidelijke periode
- **WHEN** naast een herkenbaar contactgegeven een losse periode bij twee functies kan horen
- **THEN** blijft de periode als controlepunt beschikbaar zonder toewijzing en telt de melding dit punt mee

#### Scenario: Geen herkenning
- **WHEN** het document alleen een afbeelding of onherkenbare tekst bevat
- **THEN** volgt een fout zonder leeg CV of persoonlijke gegevens in de melding
