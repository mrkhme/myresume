# Spec Delta

## MODIFIED Requirements

### Requirement: Eén CV bouwen
`myresume build [bestand]` MUST de werkmapconfiguratie laden en precies één YAML- of JSON-bron offline valideren tegen JSON Resume 1.11.0. Een expliciet pad vervangt alleen de bron. Zonder argument geldt `resume.default`.

#### Scenario: Los bestand
- **WHEN** iemand zonder configuratie of standaardbron `myresume build ander.json --format html` uitvoert met een geldig CV
- **THEN** ontstaat `resume.html` met het opgegeven CV

#### Scenario: Andere werkmap
- **WHEN** iemand `build -c cv/config.yaml ander.yaml --format html` uitvoert met uitvoermap `web` en een ontbrekende standaardbron
- **THEN** gebruikt de CLI `ander.yaml` uit de aanroepmap en schrijft naar `cv/web/resume.html` met het geconfigureerde template

#### Scenario: Ongeldige argumenten
- **WHEN** iemand een leeg pad of meerdere bestanden opgeeft
- **THEN** stopt de opdracht met een fout vóór het schrijven

#### Scenario: Zelfstandig profiel
- **WHEN** iemand `build cv.md --format html` voor een zelfstandig Markdown-profiel uitvoert met een bestaande pagina en een geldige standaardbron
- **THEN** faalt de build zonder de standaardbron te gebruiken of de pagina te wijzigen

### Requirement: HTML-uitvoer
Als HTML is gekozen MUST de opdracht `resume.html` in `output.directory` genereren, de map zo nodig aanmaken en bij succes met code 0 eindigen.

#### Scenario: HTML zonder renderer
- **WHEN** iemand zonder Chromium of netwerk `build --format html` uitvoert op een geldig CV
- **THEN** ontstaat HTML en blijft een eventuele bestaande PDF ongewijzigd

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
