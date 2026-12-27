# Spec Delta

## MODIFIED Requirements

### Requirement: Lokale startbestanden
De CLI MUST zonder installatie offline een werkmap kunnen maken met `config.yaml`, `resume.yaml`, `resumes/`, `templates/`, `assets/images/` en `assets/logos/`. Een nieuwe werkmap MUST meteen een voorbeeldbuild krijgen. Alleen met `--setup` mag init Chromium installeren. Init maakt geen Git-repository en start geen server.

#### Scenario: Nieuwe map met spaties
- **WHEN** iemand zonder Chromium `myresume init "mijn cv/persoonlijk"` uitvoert
- **THEN** ontstaan de bovenliggende mappen en startbestanden met een zelfstandige `resume.html` in de doelmap en eindigt de opdracht met code 0
- **AND** blijven `dist/`, `master-resume.yaml`, `index.html` en `resume.pdf` afwezig

#### Scenario: Fictief voorbeeld
- **WHEN** iemand `myresume init .` uitvoert in een lege map
- **THEN** bevat `resume.yaml` een geldig fictief cv van John Doe met profiel, twee banen, opleidingen, vaardigheden en talen
- **AND** toont de pagina zijn naam, werkervaring en opleidingen

#### Scenario: PDF beschikbaar
- **WHEN** iemand een nieuwe werkmap initialiseert met een intacte installatie of met geslaagde `--setup`
- **THEN** verschijnen zowel `resume.html` als `resume.pdf` in de doelmap

#### Scenario: Ongeldige opties
- **WHEN** iemand `init . --example` of `init . --empty` uitvoert
- **THEN** weigert de CLI de optie vóór enige schrijfactie

### Requirement: Bestaande gegevens behouden
Initialisatie MUST alleen ontbrekende onderdelen toevoegen en bestaande bestanden nooit overschrijven, ook niet met `--setup`. De voorbeeldbuild MUST alleen plaatsvinden als beide YAML-bestanden nieuw zijn en mag enkel ontbrekende uitvoer toevoegen.

#### Scenario: Opnieuw uitvoeren
- **WHEN** iemand na eigen wijzigingen `init .` uitvoert in een werkmap zonder `resumes/`
- **THEN** wordt de ontbrekende map aangemaakt en blijven de configuratie, het CV, bestaande HTML en PDF, de eigen `.gitignore` en andere bestanden byte voor byte behouden

#### Scenario: Conflicterend pad
- **WHEN** een vereist mappad al een bestand is of een vereist bestandspad al een map is
- **THEN** stopt de opdracht met een foutcode en het conflicterende pad op stderr voordat de CLI iets aanmaakt

### Requirement: Minimale configuratie
De werkmapconfiguratie MUST standaard versie 1, bron `resume.yaml`, template `modern`, templatemap `templates`, uitvoermap `.`, automatische formaten, server `127.0.0.1:8080`, caching aan en de standaardbron op `/` gebruiken.

#### Scenario: Leesbare startconfiguratie
- **WHEN** init een nieuw configuratiebestand schrijft
- **THEN** staan deze instellingen expliciet in YAML met één publicatie op `/` voor `resume.yaml` met `modern`
- **AND** licht commentaar de automatische keuze toe met een uitgecommentarieerd voorbeeld `formats: [html, pdf]`

#### Scenario: Geen configuratie of alleen een versienummer
- **WHEN** de standaardconfiguratie ontbreekt of alleen `version: 1` bevat
- **THEN** gelden alle standaardwaarden zonder dat het laden bestanden aanmaakt

#### Scenario: Expliciete instelling
- **WHEN** de gebruiker `server.cache` op false zet
- **THEN** blijft caching uit en behouden de overige opties hun standaardwaarden
