# Spec Delta

## ADDED Requirements

### Requirement: Downloadknop in geserveerde HTML
De server MUST bij een actieve publicatie met ingeschakelde downloads en beschikbaar Chromium één zwevende, toetsenbordtoegankelijke link rechtsonder tonen met downloadicoon en tekst ‘Download PDF’. De link MUST naar het eigen downloadpad wijzen en bij scrollen zichtbaar blijven. Zonder Chromium of bij uitgeschakelde downloads MUST de knop ontbreken. Afdrukken, PDF’s, builds en statische sites MUST vrij blijven van deze knop.

#### Scenario: Eigen pad en homepage
- **WHEN** een bezoeker met beschikbare PDF-functie de homepage en een eigen template op `/team/cv` opent
- **THEN** verwijzen de knoppen naar respectievelijk `/download` en `/team/cv/download` zonder vooraf PDF’s te genereren
- **AND** rapporteert HEAD dezelfde inhoudslengte als GET zonder antwoordtekst

#### Scenario: Afdrukken zonder aparte printtemplate
- **WHEN** de webpagina een knop toont en de template geen eigen printweergave heeft
- **THEN** ontbreekt de knop in het afdrukvoorbeeld van de browser en in de gedownloade PDF

### Requirement: Uitgeschakelde downloadroute
Een uitgeschakeld downloadpad MUST gereserveerd blijven voor conflictcontrole en bij GET en HEAD 404 geven zonder CV-inhoud, PDF uit de cache of renderopdracht. De HTML-route MUST bereikbaar blijven zolang de publicatie geldig en actief is. Na herladen met `--watch` MUST knop en route dezelfde nieuwe instelling volgen.

#### Scenario: Gerichte intrekking
- **WHEN** van twee actieve publicaties met gecachte PDF’s de eerste via `--watch` downloads uitschakelt
- **THEN** geeft haar downloadpad 404 en toont haar opnieuw opgevraagde pagina geen knop
- **AND** blijft de tweede download uit de bestaande cache werken
- **AND** na opnieuw inschakelen met Chromium zijn knop en download voor de eerste publicatie weer beschikbaar

#### Scenario: Gereserveerd pad
- **WHEN** een publicatie op `/dev` downloads uitschakelt en een tweede publicatie `/dev/download` gebruikt
- **THEN** verhindert het routeconflict het starten

## MODIFIED Requirements

### Requirement: Vaste weergave per publicatie
De server MUST bij het starten de web- en printweergaven voorbereiden en voor ingeschakelde downloads een PDF pas bij de eerste aanvraag op het publicatiepad plus `/download` genereren. De server MUST geslaagde PDF's per publicatie hergebruiken zolang `server.cache` aan staat en downloads ingeschakeld blijven. Zonder `--watch` MUST wijzigingen aan bronbestanden pas bij herstart zichtbaar worden.

#### Scenario: Eerste download na wijziging
- **WHEN** iemand na een wijziging zonder bestandsbewaking tweemaal `/dev/download` opvraagt met caching aan
- **THEN** ontvangt diegene tweemaal dezelfde PDF als bijlage met een .pdf-naam van de oorspronkelijke versie na één renderopdracht

#### Scenario: Ontbrekende renderer
- **WHEN** Chromium ontbreekt bij een aanvraag op de ingeschakelde route `/download` voor de homepage
- **THEN** geeft de server 503, meldt lokaal `myresume setup` en blijft HTML beschikbaar zonder knop of download van software
