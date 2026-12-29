# workspace Specification

## Purpose

Met een expliciet doelpad kan een gebruiker een lokale CV-werkmap inrichten en eigen bestanden en instellingen behouden.

## Requirements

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

### Requirement: Validatie van werkmapinstellingen
De configuratielezer MUST een expliciet gekozen ontbrekend bestand, ongeldige YAML, onbekende sleutels, niet-ondersteunde versies, ongeldige poorten en onvolledige publicaties afwijzen met een herleidbare fout.

#### Scenario: Typefout
- **WHEN** het bestand `server.prot` bevat
- **THEN** vermeldt de fout het bestand en het onbekende veld

#### Scenario: Publicatie zonder CV
- **WHEN** een publicatie wel een pad maar geen bronbestand noemt
- **THEN** identificeert de fout de publicatie en het ontbrekende veld `resume`

### Requirement: Voorrang per instelling
De configuratie MUST per waarde de eerste expliciete keuze gebruiken in de volgorde CLI, MYRESUME-omgevingsvariabele, publicatie, werkmap en standaardwaarde, zonder bestanden te wijzigen.

#### Scenario: Template tijdelijk wijzigen
- **WHEN** een publicatie een eigen template heeft en `MYRESUME_TEMPLATES_DEFAULT` is ingesteld
- **THEN** wint de omgevingsvariabele tenzij een expliciete CLI-keuze is meegegeven

### Requirement: Paden per bron
De werkmap MUST relatieve paden uit lokale en expliciet gekozen configuraties vanaf de configuratiemap en relatieve CLI-paden vanaf de aanroepmap bepalen. Bij automatisch gekozen globale instellingen MUST de CLI relatieve bron-, publicatie- en uitvoerpaden vanaf de aanroepmap bepalen en templatepaden vanaf de gebruikersconfiguratie. Absolute paden MUST bij het laden hun bestemming behouden.

#### Scenario: Externe werkmap
- **WHEN** de aanroep vanuit de bovenliggende map configuratie `cv/config.yaml` kiest met bron `resumes/dev.yaml`
- **THEN** wijst de bron naar `cv/resumes/dev.yaml` en een expliciet CLI-pad `ander.yaml` naar het bestand in de bovenliggende map

#### Scenario: Automatisch gekozen gebruikersconfiguratie
- **WHEN** de globale configuratie als bron `cv.yaml`, publicatiebron `resumes/dev.yaml`, uitvoermap `out` en templatemap `ontwerpen` opgeeft
- **THEN** gebruiken bron, publicatie en uitvoer de huidige map als basis en staan de templates in `~/.myresume/ontwerpen/`
- **AND** twee aanroepmappen delen zo templates en houden elk hun eigen bronnen en uitvoer

### Requirement: Optionele einddatum per publicatie
De configuratielezer MUST per publicatie een optioneel veld `expires` accepteren met een geldige kalenderdatum in de vorm `YYYY-MM-DD`. De opgegeven dag telt in UTC volledig mee. Zonder dit veld geldt geen einddatum. Een opgegeven lege of ongeldige datum MUST een fout opleveren met bestandsnaam, publicatie-index en veldnaam.

#### Scenario: Geldige schrikkeldag
- **WHEN** de eerste publicatie `expires: "2028-02-29"` heeft en de tweede geen einddatum heeft
- **THEN** geldt de einddatum alleen voor de eerste publicatie

#### Scenario: Ongeldige invoer
- **WHEN** de eerste publicatie een lege datum, een tijdstip of `"2027-02-29"` opgeeft
- **THEN** stopt het laden met een fout die het configuratiebestand en `publications[0].expires` noemt

### Requirement: Benoemde builds configureren
Elk geladen configuratiebestand MUST een niet-lege lijst `builds` bevatten. Elke build MUST uitsluitend bestaan uit een unieke niet-lege `name`, een niet-lege `template`, een niet-lege lijst `formats` met verschillende ondersteunde formaten en optioneel `filename` als niet-lege veilige bestandsstam zonder pad. De CLI MUST `output.formats` afwijzen en bij fouten het bestand en het veldpad noemen.

#### Scenario: Oude of lege configuratie
- **WHEN** een bestand geen `builds`, een lege lijst of de oude sleutel `output.formats` bevat
- **THEN** stopt het laden met een gerichte fout zonder het bestand te wijzigen

#### Scenario: Ongeldige tweede build
- **WHEN** de tweede build een bestaande naam herhaalt, `resume` toevoegt of `filename: ../cv` opgeeft
- **THEN** noemt de fout respectievelijk `builds[1].name`, `builds[1].resume` of `builds[1].filename`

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

### Requirement: Slug als publicatiepad
Een expliciete publicatie MUST precies één van de velden `slug` en `path` bevatten. Beide MUST dezelfde bestaande regels voor het volledige URL-pad volgen. Nieuwe configuraties met expliciete publicaties MUST `slug` gebruiken. Laden MUST bestaande configuraties ongemoeid laten.

#### Scenario: Nieuwe werkmap
- **WHEN** `myresume init .` een lokale configuratie met een homepage maakt
- **THEN** bevat de publicatie `slug: /` en geen `path`

#### Scenario: Bestaand adres
- **WHEN** een gebruiker `path: /team/dev` vervangt door `slug: /team/dev`
- **THEN** blijven het CV en de ingeschakelde download bereikbaar op dezelfde adressen `/team/dev` en `/team/dev/download`

#### Scenario: Dubbele of ontbrekende keuze
- **WHEN** de eerste publicatie beide velden of geen van beide bevat
- **THEN** noemt de fout het configuratiebestand en `publications[0]` met respectievelijk beide veldnamen of het ontbrekende veld `slug`

#### Scenario: Ongeldige slug
- **WHEN** de eerste publicatie `slug: developer` zonder voorloopslash bevat
- **THEN** wijst de configuratielezer `publications[0].slug` af

### Requirement: PDF-download per publicatie instellen
De configuratie MUST standaard downloads inschakelen. Zowel `server.download` als `publications[i].download` MUST optionele booleans zijn. Een expliciete publicatiekeuze gaat voor op de YAML-serverwaarde. De impliciete homepage erft de serverwaarde. De bestaande voorrang van expliciete omgevingsinstellingen blijft gelden.

#### Scenario: Uitzondering op de serverwaarde
- **WHEN** `server.download: false` geldt en alleen de tweede van twee publicaties `download: true` heeft
- **THEN** zijn downloads alleen voor de tweede publicatie ingeschakeld

#### Scenario: Standaard aan
- **WHEN** de serverwaarde ontbreekt en alleen de eerste publicatie `download: false` heeft
- **THEN** zijn uitsluitend de downloads van de eerste publicatie uitgeschakeld

#### Scenario: Impliciete homepage
- **WHEN** `publications` ontbreekt en `server.download: false` geldt
- **THEN** blijft de standaardpublicatie op `/` bestaan met downloads uitgeschakeld

#### Scenario: Ongeldig type
- **WHEN** een YAML-downloadinstelling een tekstwaarde, getal of null bevat
- **THEN** stopt het laden met de bestandsnaam en het exacte veldpad in de foutmelding
