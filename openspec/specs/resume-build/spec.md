# resume-build Specification

## Purpose

Met één lokale opdracht kan een gebruiker een gevalideerd CV offline omzetten naar een HTML-pagina voor de browser.

## Requirements

### Requirement: Eén CV bouwen
`myresume build [bestand]` MUST de werkmapconfiguratie laden en precies één YAML- of JSON-bron offline valideren tegen JSON Resume 1.11.0. Een expliciet pad vervangt alleen de bron. Zonder argument geldt `resume.default`.

#### Scenario: Los bestand
- **WHEN** iemand zonder configuratie of standaardbron `myresume build ander.json --format html` uitvoert met een geldig CV
- **THEN** ontstaat `ander-modern.html` met het opgegeven CV

#### Scenario: Andere werkmap
- **WHEN** iemand `build -c cv/config.yaml ander.yaml --format html` uitvoert met uitvoermap `web` en een ontbrekende standaardbron
- **THEN** gebruikt de CLI `ander.yaml` uit de aanroepmap en schrijft naar `cv/web/ander-modern.html` bij de standaardtemplate `modern`

#### Scenario: Ongeldige argumenten
- **WHEN** iemand een leeg pad of meerdere bestanden opgeeft
- **THEN** stopt de opdracht met een fout vóór het schrijven

#### Scenario: Zelfstandig profiel
- **WHEN** iemand `build cv.md --format html` voor een zelfstandig Markdown-profiel uitvoert met een bestaande pagina en een geldige standaardbron
- **THEN** faalt de build zonder de standaardbron te gebruiken of de pagina te wijzigen

### Requirement: HTML-uitvoer
Als HTML is gekozen MUST de opdracht het gekozen bestand met extensie `.html` in `output.directory` genereren, de map zo nodig aanmaken en bij succes met code 0 eindigen.

#### Scenario: HTML zonder renderer
- **WHEN** iemand zonder Chromium of netwerk `build --format html` uitvoert op een geldig CV
- **THEN** ontstaat HTML en blijft een eventuele bestaande PDF ongewijzigd

### Requirement: Template kiezen
Voor de gekozen naam uit de build, `templates.default` of `--template` MUST de eerste map met een hoofdbestand van een ondersteund type winnen in de volgorde `templates.directory`, `~/.myresume/templates`, meegeleverd. Een onbekende naam, meerdere hoofdbestanden, een onleesbaar of ongeldig gekozen bestand of een niet-ondersteunde combinatie van type en uitvoerformaat MUST een fout geven zonder terugval op een andere template.

#### Scenario: Lokale aanpassing
- **WHEN** de werkmap en de gebruikersmap beide een eigen `modern/index.html` bevatten
- **THEN** gebruikt de build de werkmapversie en na verwijdering daarvan de gebruikersversie

#### Scenario: Onduidelijke lokale keuze
- **WHEN** de werkmap zowel `modern/index.html` als `modern/index.md` bevat en iemand `build --template modern` uitvoert
- **THEN** meldt de CLI de dubbele keuze zonder de ingebouwde versie te gebruiken of uitvoer te schrijven

### Requirement: CV weergeven
Templates MUST het volledige gevalideerde document met originele veldnamen kunnen gebruiken. In HTML-templates MUST CV-tekst standaard veilig als tekst verschijnen. Daar geeft alleen expliciet gebruik van `markdown` een veld Markdown-opmaak. De functie `markdownSource` MUST ontbreken. Het ingebouwde `modern` MUST zelfstandig offline leesbaar zijn, ontbrekende secties weglaten en extra velden alleen tonen als het template ze expliciet gebruikt.

#### Scenario: Voorbeeld bekijken
- **WHEN** iemand in een schone omgeving na `init .` `build --format html` uitvoert
- **THEN** toont de pagina John Doe, zijn werkervaring en opleidingen zonder lege secties of externe stijlbestanden

#### Scenario: Eigen velden
- **WHEN** een eigen template tekst uit `custom` en een extra veld bij een werkervaring opneemt
- **THEN** verschijnen beide waarden en wordt HTML in de tekst geen actieve opmaak

#### Scenario: Opmaak van profieltekst
- **WHEN** de profieltekst in YAML of JSON twee sterretjes voor en na Go bevat
- **THEN** toont modern de sterretjes letterlijk en toont een HTML-template met `{{markdown .basics.summary}}` het woord vet

#### Scenario: Oud lokaal template
- **WHEN** iemand een HTML-template met `{{if markdownSource}}` gebruikt
- **THEN** meldt de build een templatefout en blijft de vorige pagina behouden

### Requirement: Fouten zonder gedeeltelijk resultaat
Bij fouten MUST de CLI een niet-nulcode geven, stdout leeg laten en de oorzaak zonder persoonlijke veldwaarden op stderr melden. Een mislukte build MUST de vorige pagina behouden en geen gedeeltelijke pagina achterlaten.

#### Scenario: Ongeldig CV
- **WHEN** een CV een ongeldige waarde voor `skills[0].level` bevat
- **THEN** noemt de fout het bronpad en veldpad en blijft de vorige pagina intact

#### Scenario: Defect lokaal template
- **WHEN** het lokale template tijdens het renderen faalt
- **THEN** meldt de CLI de templatefout zonder terug te vallen op een andere versie of de bestaande pagina te vervangen

### Requirement: Builds selecteren
Met een configuratie MUST `build [bestand]` alle builds in lijstvolgorde uitvoeren en met `--name <naam>` uitsluitend de genoemde build. Het bronargument geldt voor de hele selectie. Zonder configuratiebestand of bij een expliciete `--template` of `--format` MUST één rechtstreekse build plaatsvinden. Een onbekende of lege naam of combinatie van `--name` met deze vlaggen MUST vóór het schrijven falen.

#### Scenario: Gedeelde invoer
- **WHEN** iemand `build cv.nl.yaml` uitvoert met de builds website en markdown
- **THEN** gebruiken beide builds uitsluitend `cv.nl.yaml` en verschijnen de resultaten in de ingestelde volgorde

#### Scenario: Eén selectie
- **WHEN** iemand zonder Chromium `build --name markdown` uitvoert terwijl alleen website PDF vraagt
- **THEN** slaagt uitsluitend de Markdown-build zonder Chromium te vereisen

#### Scenario: Ongeldige selectie
- **WHEN** iemand een onbekende naam opgeeft of `--name website --format html` gebruikt
- **THEN** volgt een fout op stderr met een niet-nulcode zonder bestanden te veranderen

### Requirement: Uitvoer per build
Elke build MUST in `output.directory` per gevraagd formaat `<bronstam>-<volledige templatenaam>.<formaat>` maken. De bronstam is de bestandsnaam zonder laatste extensie. Een ingestelde `filename` MUST de hele standaardstam vervangen. De CLI MUST alle geselecteerde builds vóór de eerste schrijfactie controleren en renderen. Bij dubbele doelen, conflicten met invoer, ongeldige combinaties of renderfouten MUST alle bestaande bestanden behouden blijven.

#### Scenario: Volledige templatenaam
- **WHEN** de build voor `resumes/cv.nl.yaml` met `modern-md` Markdown genereert
- **THEN** heet het resultaat `cv.nl-modern-md.md`

#### Scenario: Afwijkende uitvoernaam
- **WHEN** een build met `filename: sollicitatie` HTML en PDF maakt
- **THEN** ontstaan `sollicitatie.html` en `sollicitatie.pdf`

#### Scenario: Botsing of defect in een volgende build
- **WHEN** de tweede geselecteerde build hetzelfde doel gebruikt als de eerste of de tweede template niet kan renderen
- **THEN** meldt stderr de betrokken buildnaam en oorzaak, bij botsing ook beide namen en het doelpad, en wordt geen enkel resultaat geschreven
