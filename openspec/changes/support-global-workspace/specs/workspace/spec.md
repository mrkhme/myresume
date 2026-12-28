## MODIFIED Requirements

### Requirement: Expliciet doel
De opdracht `myresume init` MUST nul of één niet-leeg doelpad accepteren en ongeldige argumenten vóór iedere schrijfactie afwijzen.

#### Scenario: Doel ontbreekt of is dubbel opgegeven
- **WHEN** de gebruiker `myresume init ""` of `myresume init a b` uitvoert
- **THEN** eindigt het proces met een foutcode, blijft stdout leeg en toont stderr het gebruik met optioneel doelpad
- **AND** verandert er niets op schijf

#### Scenario: Huidige map
- **WHEN** de gebruiker `myresume init .` uitvoert
- **THEN** wordt de huidige map zelf de werkmap

#### Scenario: Lokale configuratie aanwezig
- **WHEN** iemand `myresume init` of `myresume init --setup` uitvoert met een lokale `config.yaml`
- **THEN** stopt de CLI met een foutcode en verwijst stderr naar `myresume init .` zonder installatie of wijzigingen op schijf

### Requirement: Lokale startbestanden
Met een expliciet doelpad MUST de CLI zonder installatie offline een werkmap kunnen maken met `config.yaml`, `resume.yaml` en `templates/`. De CLI MUST het aanmaken van `resumes/`, `assets/` en hun submappen overslaan, ook met `--setup`. Een nieuwe werkmap MUST meteen een voorbeeldbuild krijgen. Alleen met `--setup` mag init Chromium installeren. Init maakt geen Git-repository en start geen server.

#### Scenario: Nieuwe map met spaties
- **WHEN** iemand zonder Chromium `myresume init "mijn cv/persoonlijk"` uitvoert
- **THEN** ontstaan de bovenliggende mappen en startbestanden met een zelfstandige `resume-modern.html` in de doelmap en eindigt de opdracht met code 0
- **AND** blijven `resumes/`, `assets/`, `dist/`, `master-resume.yaml`, `index.html` en `resume-modern.pdf` afwezig

#### Scenario: Fictief voorbeeld
- **WHEN** iemand `myresume init .` uitvoert in een lege map
- **THEN** bevat `resume.yaml` een geldig fictief cv van John Doe met profiel, twee banen, opleidingen, vaardigheden en talen
- **AND** toont de pagina zijn naam, werkervaring en opleidingen

#### Scenario: PDF beschikbaar
- **WHEN** iemand een nieuwe werkmap initialiseert met een intacte installatie of met geslaagde `--setup`
- **THEN** verschijnen zowel `resume-modern.html` als `resume-modern.pdf` in de doelmap

#### Scenario: Ongeldige opties
- **WHEN** iemand `init . --example` of `init . --empty` uitvoert
- **THEN** weigert de CLI de optie vóór enige schrijfactie

### Requirement: Bestaande gegevens behouden
Initialisatie MUST alleen ontbrekende vereiste onderdelen toevoegen en bestaande bestanden nooit overschrijven, ook niet met `--setup`. De voorbeeldbuild MUST bij een expliciet doel alleen plaatsvinden als beide YAML-bestanden nieuw zijn en zonder doel alleen bij een nieuw CV en mag enkel ontbrekende uitvoer toevoegen.

#### Scenario: Opnieuw uitvoeren
- **WHEN** iemand na eigen wijzigingen `init .` uitvoert in een werkmap zonder `templates/`, `resumes/` en `assets/`
- **THEN** ontstaat alleen `templates/` en blijven de configuratie, het CV, bestaande HTML en PDF, de eigen `.gitignore` en andere bestanden byte voor byte behouden

#### Scenario: Bestaande optionele paden
- **WHEN** iemand `myresume init .` uitvoert met een bestand `resumes` en een map `assets/` met een eigen afbeelding
- **THEN** slaagt de initialisatie en blijven beide bestanden byte voor byte behouden
- **AND** ontstaan er geen extra mappen onder `assets/`

#### Scenario: Conflicterend pad
- **WHEN** een vereist mappad al een bestand is of een vereist bestandspad al een map is
- **THEN** stopt de opdracht met een foutcode en het conflicterende pad op stderr voordat de CLI iets aanmaakt

### Requirement: Minimale configuratie
De werkmapconfiguratie MUST standaard versie 1, bron `resume.yaml`, template `modern`, templatemap `templates`, uitvoermap `.`, de build `default` met template `modern` in nieuwe configuratiebestanden, server `127.0.0.1:8080`, caching aan en de standaardbron op `/` gebruiken.

#### Scenario: Leesbare startconfiguratie
- **WHEN** init met expliciet doel een nieuw lokaal configuratiebestand schrijft
- **THEN** staan deze instellingen expliciet in YAML met één publicatie op `/` voor `resume.yaml` met `modern`
- **AND** bevat `builds` alleen de actieve build `default` met `formats: [html, pdf]` bij intact Chromium na eventuele setup en anders `formats: [html]`, plus een uitgecommentarieerd voorbeeld met `modern-md` en `[md]`

#### Scenario: Geen configuratie of alleen een versienummer
- **WHEN** zowel de lokale als de globale configuratie ontbreekt
- **THEN** gelden de standaardwaarden met automatische formaatkeuze zonder dat het laden bestanden aanmaakt
- **AND** een aanwezig bestand met alleen `version: 1` geeft een fout over ontbrekende `builds`

#### Scenario: Expliciete instelling
- **WHEN** de gebruiker `server.cache` op false zet
- **THEN** blijft caching uit en behouden de overige opties hun standaardwaarden

### Requirement: Paden per bron
De werkmap MUST relatieve paden uit lokale en expliciet gekozen configuraties vanaf de configuratiemap en relatieve CLI-paden vanaf de aanroepmap bepalen. Bij automatisch gekozen globale instellingen MUST de CLI relatieve bron-, publicatie- en uitvoerpaden vanaf de aanroepmap bepalen en templatepaden vanaf de gebruikersconfiguratie. Absolute paden MUST bij het laden hun bestemming behouden.

#### Scenario: Externe werkmap
- **WHEN** de aanroep vanuit de bovenliggende map configuratie `cv/config.yaml` kiest met bron `resumes/dev.yaml`
- **THEN** wijst de bron naar `cv/resumes/dev.yaml` en een expliciet CLI-pad `ander.yaml` naar het bestand in de bovenliggende map

#### Scenario: Automatisch gekozen gebruikersconfiguratie
- **WHEN** de globale configuratie als bron `cv.yaml`, publicatiebron `resumes/dev.yaml`, uitvoermap `out` en templatemap `ontwerpen` opgeeft
- **THEN** gebruiken bron, publicatie en uitvoer de huidige map als basis en staan de templates in `~/.myresume/ontwerpen/`
- **AND** twee aanroepmappen delen zo templates en houden elk hun eigen bronnen en uitvoer

## ADDED Requirements

### Requirement: Eén actieve configuratie
Bij het laden van werkmapinstellingen MUST de CLI één bestand kiezen in de volgorde expliciet `--config`, lokale `./config.yaml`, globale `~/.myresume/config.yaml`. Alleen een ontbrekende impliciete kandidaat mag worden overgeslagen. Zonder bestand MUST de CLI ingebouwde waarden gebruiken zonder initialisatie. De bestaande voorrang van vlaggen en omgevingsvariabelen blijft gelden.

#### Scenario: Geen overerving
- **WHEN** globaal poort 9090 staat en een geldige lokale configuratie geen poort vermeldt
- **THEN** gebruikt de CLI 8080 en bij een expliciete configuratie met poort 7070 gebruikt ze 7070

#### Scenario: Configuratiefout
- **WHEN** een expliciet bestand ontbreekt of een gekozen bestand onleesbaar of ongeldig is
- **THEN** noemt de fout het pad en gebruikt de CLI geen volgende kandidaat

### Requirement: Initialisatie met gedeelde instellingen
Zonder doel en zonder lokale configuratie MUST `init` ontbrekende globale instellingen en de actieve templatemap aanmaken en lokaal de ontbrekende bron uit `resume.default` vullen met het fictieve CV. De CLI MUST templates ingebouwd laten en alleen met `--setup` Chromium installeren. Een nieuwe globale configuratie MUST de lokale startwaarden en buildkeuze gebruiken en `publications` weglaten.

#### Scenario: Eerste gebruik
- **WHEN** iemand in een lege map zonder gebruikersconfiguratie of Chromium `myresume init` uitvoert
- **THEN** ontstaan globaal `~/.myresume/config.yaml` en een lege `~/.myresume/templates/` en lokaal alleen `resume.yaml` en `resume-modern.html`
- **AND** gebruikt `serve` op `/` de effectieve standaardbron en standaardtemplate, een expliciete lijst bepaalt de routes en `publications: []` schakelt ze uit

#### Scenario: Onveilig bronpad
- **WHEN** de globale bron een absoluut pad is of via oudermappen of een symbolische link buiten de huidige map zou worden aangemaakt
- **THEN** weigert initialisatie de aanmaak vóór setup of schrijfacties met een foutcode en het betrokken pad

### Requirement: Voorbeeld zonder doelpad
Bij een nieuwe bron MUST de CLI in de uitvoermap HTML en bij beschikbaar Chromium ook PDF genereren met de bestaande naamgeving voor voorbeelden.

#### Scenario: Nieuw CV met bestaande voorkeuren
- **WHEN** de globale bron `cv.yaml` is en iemand in een tweede lege map `init --setup` met succes uitvoert met de standaardtemplate en uitvoermap
- **THEN** ontstaan `cv.yaml`, `cv-modern.html` en `cv-modern.pdf` en blijven de gebruikersconfiguratie en de eerste map intact

#### Scenario: Bestaand CV
- **WHEN** de bron al bestaat en een voorbeeldbestand ontbreekt
- **THEN** blijft de bron intact en volgt geen voorbeeldbuild
