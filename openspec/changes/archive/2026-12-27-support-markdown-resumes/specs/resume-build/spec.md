## MODIFIED Requirements

### Requirement: Eén CV bouwen
`myresume build [bestand]` MUST de werkmapconfiguratie laden en precies één YAML-, JSON- of Markdown-bron offline valideren tegen JSON Resume 1.11.0. Een expliciet pad vervangt alleen de bron. Zonder argument geldt `resume.default`.

#### Scenario: Los bestand
- **WHEN** iemand zonder configuratie of masterbestand `myresume build ander.json --format html` uitvoert met een geldig CV
- **THEN** ontstaat `dist/index.html` met het opgegeven CV

#### Scenario: Andere werkmap
- **WHEN** iemand `build -c cv/config.yaml ander.yaml --format html` uitvoert met uitvoermap `web` en een ontbrekende standaardbron
- **THEN** gebruikt de CLI `ander.yaml` uit de aanroepmap en schrijft naar `cv/web/index.html` met het geconfigureerde template

#### Scenario: Ongeldige argumenten
- **WHEN** iemand een leeg pad of meerdere bestanden opgeeft
- **THEN** stopt de opdracht met een fout vóór het schrijven

#### Scenario: Zelfstandig profiel
- **WHEN** iemand zonder configuratie een geldig Markdown-bestand bouwt met `build cv.md --format html`
- **THEN** verschijnt de hoofdtekst met Markdown-opmaak in de profielsectie van het ingebouwde template

### Requirement: CV weergeven
Templates MUST het volledige gevalideerde document met originele veldnamen kunnen gebruiken. CV-tekst MUST standaard veilig als tekst verschijnen. Alleen expliciet gekozen Markdown en de hoofdtekst van een `.md`-bestand in het ingebouwde template krijgen Markdown-opmaak. Het ingebouwde `modern` MUST zelfstandig offline leesbaar zijn, ontbrekende secties weglaten en extra velden alleen tonen als het template ze expliciet gebruikt.

#### Scenario: Voorbeeld bekijken
- **WHEN** iemand in een schone omgeving na `init . --example` `build --format html` uitvoert
- **THEN** toont de pagina Alex Example, Software Engineer, Example Studio en Developer zonder lege secties of externe stijlbestanden

#### Scenario: Eigen velden
- **WHEN** een eigen template tekst uit `custom` en een extra veld bij een werkervaring opneemt
- **THEN** verschijnen beide waarden en wordt HTML in de tekst geen actieve opmaak
