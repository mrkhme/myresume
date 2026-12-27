# resume-serving Specification

## Purpose

Met een lokale server kan een gebruiker meerdere CV's publiceren op vaste paden en iedere versie aanbieden als HTML en PDF.

## Requirements

### Requirement: Alleen expliciete publicaties
`myresume serve` MUST luisteren op het geconfigureerde adres, waarbij een expliciete `--port` voorrang heeft. De server MUST alleen GET en HEAD op geconfigureerde paden en de bijbehorende downloadpaden ondersteunen. Dubbele, ongeldige en conflicterende routes MUST het starten verhinderen.

#### Scenario: Gescheiden publicaties
- **WHEN** een gebruiker met alleen `/dev` en een UUID-pad start
- **THEN** toont elk pad zijn eigen CV en geven `/`, `/download`, `/master-resume.yaml` en `/config.yaml` een 404

#### Scenario: Conflicterende download
- **WHEN** de gebruiker tegelijk `/` en `/download` publiceert
- **THEN** stopt de opdracht met een fout vóór het luisteren

### Requirement: Vaste weergave per publicatie
De server MUST bij het starten de web- en printweergaven voorbereiden en een PDF pas bij de eerste aanvraag op het publicatiepad plus `/download` genereren. De server MUST geslaagde PDF's per publicatie hergebruiken zolang `server.cache` aan staat. Zonder `--watch` MUST wijzigingen aan bronbestanden pas bij herstart zichtbaar worden.

#### Scenario: Eerste download na wijziging
- **WHEN** iemand na een wijziging zonder bestandsbewaking tweemaal `/dev/download` opvraagt met caching aan
- **THEN** ontvangt diegene tweemaal dezelfde PDF als bijlage met een .pdf-naam van de oorspronkelijke versie na één renderopdracht

#### Scenario: Ontbrekende renderer
- **WHEN** Chromium ontbreekt bij een aanvraag op `/download` voor de homepage
- **THEN** geeft de server 503, meldt lokaal `myresume setup` en blijft HTML beschikbaar zonder download van software

### Requirement: Gericht verversen
Met `--watch` MUST de server configuratie, gepubliceerde CV's, templates, lokale stylesheets en afbeeldingen bewaken. Alleen gewijzigde publicaties MUST opnieuw worden voorbereid en hun PDF-cache verliezen. Verwijderde routes MUST verdwijnen.

#### Scenario: Gedeeltelijke wijziging
- **WHEN** de afbeelding van één van twee publicaties verandert
- **THEN** vernieuwt alleen de betrokken pagina en ontstaat bij de volgende download alleen voor die pagina een nieuwe PDF

#### Scenario: Ongeldige configuratie
- **WHEN** de bewaakte configuratie ongeldige routes bevat
- **THEN** zijn publicaties tijdelijk niet beschikbaar en herstelt de server bij een geldige configuratie

#### Scenario: Eén ongeldig CV
- **WHEN** een wijziging in één bewaakt CV de validatie laat mislukken
- **THEN** geven de betrokken routes tijdelijk 503 en blijven de andere publicaties en hun PDF-cache beschikbaar
