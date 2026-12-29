# Spec Delta

## MODIFIED Requirements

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

## ADDED Requirements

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
