# workspace Specification

## Purpose

Met een expliciet doelpad kan een gebruiker een lokale CV-werkmap inrichten en eigen bestanden en instellingen behouden.

## Requirements

### Requirement: Expliciet doel
De opdracht `myresume init` MUST precies één niet-leeg doelpad vereisen en ongeldige argumenten vóór iedere schrijfactie afwijzen.

#### Scenario: Doel ontbreekt of is dubbel opgegeven
- **WHEN** de gebruiker `myresume init`, `myresume init ""` of `myresume init a b` uitvoert
- **THEN** eindigt het proces met een foutcode, blijft stdout leeg en toont stderr het gebruik met verplicht doelpad
- **AND** verandert er niets op schijf

#### Scenario: Huidige map
- **WHEN** de gebruiker `myresume init .` uitvoert
- **THEN** wordt de huidige map zelf de werkmap

### Requirement: Lokale startbestanden
De CLI MUST een nieuwe werkmap offline kunnen aanmaken met `config.yaml`, `master-resume.yaml`, `resumes/`, `templates/`, `assets/images/`, `assets/logos/` en `dist/`. De CLI MUST hierbij geen gebruikersomgeving, Git-repository of publicatie aanmaken.

#### Scenario: Nieuwe map met spaties
- **WHEN** de gebruiker zonder setup `myresume init "mijn cv/persoonlijk"` uitvoert
- **THEN** ontstaan de ontbrekende bovenliggende mappen en startbestanden, is het masterbestand geldige YAML met een leeg basics-object en eindigt de opdracht met code 0

#### Scenario: Fictief voorbeeld
- **WHEN** de gebruiker `myresume init ./demo --example` in een nieuwe map uitvoert
- **THEN** bevat het masterbestand een fictieve naam en werkervaring en blijven de publicaties leeg

### Requirement: Bestaande gegevens behouden
Initialisatie MUST alleen ontbrekende onderdelen toevoegen en bestaande bestanden nooit overschrijven, ook niet met `--example`.

#### Scenario: Opnieuw uitvoeren
- **WHEN** iemand na eigen wijzigingen `init . --example` uitvoert in een werkmap zonder `dist/`
- **THEN** wordt de ontbrekende map aangemaakt en blijven de configuratie, het CV, de eigen `.gitignore` en andere bestanden byte voor byte behouden

#### Scenario: Conflicterend pad
- **WHEN** een vereist mappad al een bestand is of een vereist bestandspad al een map is
- **THEN** stopt de opdracht met een foutcode en het conflicterende pad op stderr voordat de CLI iets aanmaakt

### Requirement: Minimale configuratie
De werkmapconfiguratie MUST standaard versie 1, bron `master-resume.yaml`, template `modern`, templatemap `templates`, HTML en PDF in `dist`, server `127.0.0.1:8080`, caching aan en nul publicaties gebruiken.

#### Scenario: Geen configuratie of alleen een versienummer
- **WHEN** de standaardconfiguratie ontbreekt of alleen `version: 1` bevat
- **THEN** gelden alle standaardwaarden zonder dat het laden bestanden aanmaakt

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
De werkmap MUST relatieve configuratiepaden vanaf de configuratiemap en relatieve CLI-paden vanaf de aanroepmap bepalen. Absolute paden MUST hun bestemming behouden.

#### Scenario: Externe werkmap
- **WHEN** de aanroep vanuit de bovenliggende map configuratie `cv/config.yaml` kiest met bron `resumes/dev.yaml`
- **THEN** wijst de bron naar `cv/resumes/dev.yaml` en een expliciet CLI-pad `ander.yaml` naar het bestand in de bovenliggende map

### Requirement: Optionele einddatum per publicatie
De configuratielezer MUST per publicatie een optioneel veld `expires` accepteren met een geldige kalenderdatum in de vorm `YYYY-MM-DD`. De opgegeven dag telt in UTC volledig mee. Zonder dit veld geldt geen einddatum. Een opgegeven lege of ongeldige datum MUST een fout opleveren met bestandsnaam, publicatie-index en veldnaam.

#### Scenario: Geldige schrikkeldag
- **WHEN** de eerste publicatie `expires: "2028-02-29"` heeft en de tweede geen einddatum heeft
- **THEN** geldt de einddatum alleen voor de eerste publicatie

#### Scenario: Ongeldige invoer
- **WHEN** de eerste publicatie een lege datum, een tijdstip of `"2027-02-29"` opgeeft
- **THEN** stopt het laden met een fout die het configuratiebestand en `publications[0].expires` noemt
