## MODIFIED Requirements

### Requirement: Lokale startbestanden
De CLI MUST zonder installatie offline een werkmap kunnen maken met `config.yaml`, `resume.yaml` en `templates/`. De CLI MUST het aanmaken van `resumes/`, `assets/` en hun submappen overslaan, ook met `--setup`. Een nieuwe werkmap MUST meteen een voorbeeldbuild krijgen. Alleen met `--setup` mag init Chromium installeren. Init maakt geen Git-repository en start geen server.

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

### Requirement: Minimale configuratie
De werkmapconfiguratie MUST standaard versie 1, bron `resume.yaml`, template `modern`, templatemap `templates`, uitvoermap `.`, de build `default` met template `modern` in nieuwe configuratiebestanden, server `127.0.0.1:8080`, caching aan en de standaardbron op `/` gebruiken.

#### Scenario: Leesbare startconfiguratie
- **WHEN** init een nieuw configuratiebestand schrijft
- **THEN** staan deze instellingen expliciet in YAML met één publicatie op `/` voor `resume.yaml` met `modern`
- **AND** bevat `builds` alleen de actieve build `default` met `formats: [html, pdf]` bij intact Chromium na eventuele setup en anders `formats: [html]`, plus een uitgecommentarieerd voorbeeld met `modern-md` en `[md]`

#### Scenario: Geen configuratie of alleen een versienummer
- **WHEN** het standaardconfiguratiebestand ontbreekt
- **THEN** gelden de standaardwaarden met automatische formaatkeuze zonder dat het laden bestanden aanmaakt
- **AND** een aanwezig bestand met alleen `version: 1` geeft een fout over ontbrekende `builds`

#### Scenario: Expliciete instelling
- **WHEN** de gebruiker `server.cache` op false zet
- **THEN** blijft caching uit en behouden de overige opties hun standaardwaarden

## ADDED Requirements

### Requirement: Benoemde builds configureren
Elk geladen configuratiebestand MUST een niet-lege lijst `builds` bevatten. Elke build MUST uitsluitend bestaan uit een unieke niet-lege `name`, een niet-lege `template`, een niet-lege lijst `formats` met verschillende ondersteunde formaten en optioneel `filename` als niet-lege veilige bestandsstam zonder pad. De CLI MUST `output.formats` afwijzen en bij fouten het bestand en het veldpad noemen.

#### Scenario: Oude of lege configuratie
- **WHEN** een bestand geen `builds`, een lege lijst of de oude sleutel `output.formats` bevat
- **THEN** stopt het laden met een gerichte fout zonder het bestand te wijzigen

#### Scenario: Ongeldige tweede build
- **WHEN** de tweede build een bestaande naam herhaalt, `resume` toevoegt of `filename: ../cv` opgeeft
- **THEN** noemt de fout respectievelijk `builds[1].name`, `builds[1].resume` of `builds[1].filename`
