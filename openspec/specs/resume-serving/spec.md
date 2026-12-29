# resume-serving Specification

## Purpose

Met een lokale server kan een gebruiker meerdere CV's publiceren op vaste paden en iedere versie aanbieden als HTML en PDF.

## Requirements

### Requirement: Alleen expliciete publicaties
`myresume serve` MUST op het effectieve adres luisteren en alleen GET en HEAD op effectieve publicatiepaden en hun toegestane downloadpaden ondersteunen. Dubbele, ongeldige en conflicterende routes MUST het starten verhinderen. Zonder bestandsargument MUST de server de geconfigureerde publicaties gebruiken. Alleen bij ontbrekende `publications` geldt dan de standaardbron met standaardtemplate op `/`, tenzij expliciet overschreven.

#### Scenario: Gescheiden publicaties
- **WHEN** een gebruiker met alleen `/dev` en een UUID-pad start
- **THEN** toont elk pad zijn eigen CV en geven `/`, `/download`, `/resume.yaml` en `/config.yaml` een 404

#### Scenario: Conflicterende download
- **WHEN** de gebruiker tegelijk `/` en `/download` publiceert
- **THEN** stopt de opdracht met een fout vóór het luisteren

#### Scenario: Alleen een cv
- **WHEN** iemand met alleen een geldig `resume.yaml` en zonder Chromium `serve` start
- **THEN** toont `http://127.0.0.1:8080/` het cv en geven `/resume.yaml` en `/config.yaml` een 404
- **AND** blijft HTML beschikbaar nadat `/download` een 503 heeft gegeven

#### Scenario: Bewust leeg
- **WHEN** de configuratie `publications: []` bevat en geen bestand is opgegeven
- **THEN** geven zowel `/` als `/download` een 404

### Requirement: Vaste weergave per publicatie
De server MUST bij het starten de web- en printweergaven voorbereiden en voor ingeschakelde downloads een PDF pas bij de eerste aanvraag op het publicatiepad plus `/download` genereren. De server MUST geslaagde PDF's per publicatie hergebruiken zolang `server.cache` aan staat en downloads ingeschakeld blijven. Zonder `--watch` MUST wijzigingen aan bronbestanden pas bij herstart zichtbaar worden.

#### Scenario: Eerste download na wijziging
- **WHEN** iemand na een wijziging zonder bestandsbewaking tweemaal `/dev/download` opvraagt met caching aan
- **THEN** ontvangt diegene tweemaal dezelfde PDF als bijlage met een .pdf-naam van de oorspronkelijke versie na één renderopdracht

#### Scenario: Ontbrekende renderer
- **WHEN** Chromium ontbreekt bij een aanvraag op de ingeschakelde route `/download` voor de homepage
- **THEN** geeft de server 503, meldt lokaal `myresume setup` en blijft HTML beschikbaar zonder knop of download van software

### Requirement: Gericht verversen
Met `--watch` MUST de server configuratie, gepubliceerde CV's, templates, lokale stylesheets en afbeeldingen bewaken, inclusief de lettertypen en rasterafbeeldingen waarnaar scherm- en afdrukstylesheets verwijzen. Alleen gewijzigde publicaties MUST opnieuw worden voorbereid en hun PDF-cache verliezen. Verwijderde routes MUST verdwijnen.

#### Scenario: Gedeeltelijke wijziging
- **WHEN** de afbeelding van één van twee publicaties verandert
- **THEN** vernieuwt alleen de betrokken pagina en ontstaat bij de volgende download alleen voor die pagina een nieuwe PDF

#### Scenario: Ongeldige configuratie
- **WHEN** de bewaakte configuratie ongeldige routes bevat
- **THEN** zijn publicaties tijdelijk niet beschikbaar en herstelt de server bij een geldige configuratie

#### Scenario: Eén ongeldig CV
- **WHEN** een wijziging in één bewaakt CV de validatie laat mislukken
- **THEN** geven de betrokken routes tijdelijk 503 en blijven de andere publicaties en hun PDF-cache beschikbaar

#### Scenario: Gewijzigde CSS-bron
- **WHEN** een gebruikt font of een achtergrond wijzigt terwijl het stylesheet gelijk blijft
- **THEN** wordt ook bij gelijke bestandsgrootte alleen de betrokken publicatie vernieuwd en haar PDF-cache gewist

#### Scenario: Herstel na ontbrekend lettertype
- **WHEN** het gebruikte lettertype van één actieve publicatie met ingeschakelde downloads verdwijnt en later terugkomt
- **THEN** geven haar pagina en download tijdelijk 503 en herstellen ze na de volgende geslaagde controle zonder herstart

### Requirement: Beschikbaarheid tot en met de einddatum
De server MUST bij aanvang van ieder verzoek met een geldige routetabel vanaf 00:00 UTC op de dag na `expires` de pagina en de download als onbekende routes behandelen (404). Dit geldt ook zonder `--watch`. Een verlopen route MUST geen CV-inhoud, PDF-bijlage of renderopdracht opleveren. De bestaande validatie van bronnen en routeconflicten blijft gelden.

#### Scenario: PDF in de cache
- **WHEN** op 31 maart 2027 om 23:59 UTC een PDF van een publicatie met `expires: "2027-03-31"` is gedownload en op 1 april om 00:00 UTC dezelfde pagina en download via GET en HEAD worden opgevraagd
- **THEN** geven beide routes 404 zonder herstart of bestandswijziging en blijft een tweede publicatie zonder einddatum bereikbaar

#### Scenario: Verlopen bij opstarten
- **WHEN** de homepage al is verlopen bij het starten en Chromium ontbreekt
- **THEN** geven zowel `/` als `/download` 404 zonder poging om een PDF te maken

#### Scenario: Einddatum wijzigen
- **WHEN** de beheerder met `--watch` de einddatum vervroegt naar gisteren en later verlengt tot morgen
- **THEN** verdwijnen en herstellen beide routes na elke bijbehorende herlaadactie terwijl de PDF-cache van andere publicaties intact blijft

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

### Requirement: Tekstpublicaties
De server MUST op het publicatiepad van een teksttemplate de exacte TXT-uitvoer als `text/plain; charset=utf-8` leveren, onafhankelijk van de slug en Chromium. De downloadknop en het verversingsscript gelden uitsluitend voor HTML-pagina’s. Voor tekst MUST de bestaande regels voor verlopen routes, bewaking en de afzonderlijke PDF-download blijven gelden.

#### Scenario: Tekst op een willekeurige slug
- **WHEN** een bezoeker een actieve `ascii`-publicatie op `/retro` met GET en HEAD opvraagt
- **THEN** levert GET dezelfde bytes als de overeenkomstige TXT-build zonder bijlage, HTML-omhulsel, downloadknop of script
- **AND** geeft HEAD hetzelfde inhoudstype en dezelfde lengte in bytes zonder antwoordtekst

#### Scenario: Tekst en HTML naast elkaar
- **WHEN** een tekstpublicatie en een HTML-publicatie met ingeschakelde downloads en Chromium naast elkaar draaien
- **THEN** toont alleen de HTML-publicatie een knop en levert het eigen downloadpad van de tekstpublicatie op aanvraag de PDF met dezelfde tekstindeling

#### Scenario: Download niet beschikbaar
- **WHEN** de actieve tekstpublicatie downloads uitschakelt of Chromium ontbreekt
- **THEN** blijft de tekst beschikbaar en geeft het downloadpad respectievelijk 404 bij uitgeschakelde downloads of 503 bij ingeschakelde downloads zonder Chromium

#### Scenario: Bewaakte tekst
- **WHEN** onder `--watch` een wijziging van het CV succesvol is verwerkt
- **THEN** ontvangt het volgende verzoek de nieuwe tekst en blijft de eerder geopende tekst zonder automatische browserverversing staan

### Requirement: Eén tijdelijk CV
`serve [file]` MUST hoogstens één niet-leeg bestandsargument accepteren. Bij een expliciet bestand MUST alleen dat CV worden geserveerd, relatief aan de aanroepmap, standaard op `/` met de effectieve standaardtemplate en serverinstellingen. Dit is een nieuwe tijdelijke publicatie zonder einddatum. `--slug` MUST het volledige publicatiepad kiezen volgens de bestaande padregels en vereist precies één effectieve publicatie.

#### Scenario: Voorbeeld naast een werkmap
- **WHEN** iemand `serve dev.yaml -c cv/config.yaml --template modern --slug /team/dev` uitvoert met twee geconfigureerde publicaties op andere paden
- **THEN** verschijnt alleen het opgegeven CV uit de aanroepmap op `/team/dev` met de gekozen template en blijven de oude routes afwezig

#### Scenario: Alleen het adres wijzigen
- **WHEN** iemand zonder bestandsargument `--slug /demo` bij één publicatie gebruikt
- **THEN** vervangt dit alleen het pad en blijven bron, einddatum en downloadkeuze behouden

#### Scenario: Onduidelijk pad
- **WHEN** iemand zonder bestand `--slug` bij nul of meerdere publicaties opgeeft of een ongeldig pad kiest
- **THEN** stopt de opdracht met een gerichte fout vóór het luisteren

### Requirement: Tijdelijke serverinstellingen
Expliciete `--host`, `--port`, `--template`, `--download` en `--cache` MUST voorrang hebben op omgeving en configuratie. De template- en downloadkeuze gelden voor alle effectieve publicaties. Weggelaten opties MUST de bestaande voorrang behouden. Alle tijdelijke keuzes MUST ook bij herladen gelden zonder bestanden te wijzigen.

#### Scenario: Geen booleans meegegeven
- **WHEN** de server zonder download- en cachevlag start
- **THEN** gelden de bestaande instellingen inclusief afzonderlijke downloadkeuzes, met downloaden en caching standaard aan waar niets is ingesteld

#### Scenario: Tijdelijk overschrijven
- **WHEN** iemand `serve --download --cache=false --template modern --watch` gebruikt
- **THEN** zijn ook afzonderlijk uitgezette downloads ingeschakeld voor actieve publicaties, gebruikt elke publicatie modern en wordt geen PDF hergebruikt, ook na herladen
- **AND** met `--download=false` ontbreken alle downloadknoppen en geven de downloadpaden 404

#### Scenario: Eigen luisteradres
- **WHEN** iemand `serve --host 127.0.0.1 --port 8081` uitvoert met een ander geconfigureerd adres
- **THEN** luistert de server alleen op 127.0.0.1 en poort 8081

### Requirement: Standaardbrowser openen
Met `--open` MUST de CLI na succesvol luisteren eenmaal de actieve homepage openen of anders de eerste actieve publicatie in configuratievolgorde. Zonder actieve pagina of bij een mislukte browserstart MUST de server blijven draaien. Zonder `--open` MUST de CLI geen browser starten.

#### Scenario: Eerste actieve pagina
- **WHEN** de eerste publicatie verlopen is, de tweede op `/dev` actief is en er geen homepage is
- **THEN** opent `--open --watch` de pagina op `/dev` eenmaal en opent een wijziging geen extra tabblad

#### Scenario: Geen browser beschikbaar
- **WHEN** het openen mislukt
- **THEN** blijft de server bereikbaar en verschijnt buiten stille modus een waarschuwing zonder privé-URL

### Requirement: Automatisch verversen bij bewaking
Met `--watch` MUST een geopende HTML-pagina met JavaScript automatisch verversen zodra voor die publicatie een nieuwe versie succesvol gereed is. Dit MUST onafhankelijk van `--open`, Chromium en PDF-downloads werken. De controle MUST geen PDF genereren. Zonder bewaking en in afdrukken, builds en statische sites MUST de verversingscode ontbreken.

#### Scenario: Twee geopende CV’s
- **WHEN** alleen de bron, template of een bewaakt bestand van één CV verandert
- **THEN** ververst alleen de betrokken pagina eenmaal na de geslaagde verwerking en blijft een ongewijzigde pagina staan

#### Scenario: Fout en herstel
- **WHEN** een wijziging tijdelijk een 503 veroorzaakt of de verbinding wegvalt
- **THEN** blijft de laatst geopende pagina staan en ververst zij zodra een nieuwe geldige versie beschikbaar is
- **AND** blijven nieuwe bezoekers tijdens een validatiefout de bestaande 503 ontvangen

#### Scenario: Ingetrokken publicatie
- **WHEN** de bewaakte route verdwijnt of verloopt
- **THEN** blijft de server 404 geven, stopt de automatische controle en opent de browser geen andere publicatie
