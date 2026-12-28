## Purpose

Een gebruiker kan een CV offline in een zelf ontworpen Word-template invullen en de opmaak en inhoud daarna in Word bewerken.

## ADDED Requirements

### Requirement: Expliciete Word-uitvoer
Een directe of benoemde build MUST een DOCX-template uitsluitend met expliciet formaat `docx` accepteren. De CLI MUST hetzelfde gevalideerde CV en dezelfde naamregels gebruiken als andere builds en offline werken zonder Word, Chromium of externe converter. Andere templatetypen MUST `docx` weigeren.

#### Scenario: Direct bouwen
- **WHEN** iemand `myresume build cv.json --template brief --format docx` uitvoert met een lokale `brief/index.docx`
- **THEN** ontstaat uitsluitend `cv-brief.docx` in de uitvoermap en blijft de template ongewijzigd

#### Scenario: Twee builds met één bron
- **WHEN** de configuratie een HTML-build en een build met `name: word`, `template: brief`, `formats: [docx]` en `filename: sollicitatie` bevat
- **THEN** accepteert `doctor` de geldige DOCX-build zonder Chromium en maakt `build --name word` alleen `sollicitatie.docx`
- **AND** bij `build` zonder selectie gebruiken beide builds dezelfde bron

#### Scenario: Onverenigbare selectie
- **WHEN** iemand voor een DOCX-template automatische uitvoer, HTML, PDF of Markdown vraagt, of voor een HTML- of Markdown-template DOCX vraagt
- **THEN** mislukt de selectie vóór het schrijven met vermelding van de template en de onverenigbare keuze
- **AND** `site` en `serve` accepteren een DOCX-template evenmin als webweergave

### Requirement: Bewerkbare Word-tekst
De renderer MUST veldpaden uit het gevalideerde document in de hoofdtekst en tabelcellen als gewone tekst invullen, ook als Word de markering binnen één alinea over meerdere tekstfragmenten verdeelt. Alleen expliciet gekozen waarden mogen in het pakket terechtkomen. Bewaar stijlen, alinea’s, lijsten, tabellen en lokale afbeeldingen.

#### Scenario: Gesplitste veldnaam
- **WHEN** Word `{{.basics.name}}` binnen één alinea heeft gesplitst en de naam `Zoë & Jan <Go>` bevat
- **THEN** verschijnt de naam eenmaal als bewerkbare tekst met de opmaak van het eerste fragment en blijft omringende tekst intact
- **AND** het document opent zonder herstelmelding en behoudt wijzigingen na opslaan en heropenen in Word

#### Scenario: Eigen tekstvelden
- **WHEN** een template `{{.custom.public}}` opneemt met regeleinden, Markdown en XML-tekens, maar geen verwijzing naar `custom.private`
- **THEN** blijven de regeleinden zichtbaar en de tekens letterlijk, zonder actieve opmaak of privénote in enig onderdeel van het document

### Requirement: Voorwaarden en herhalingen
De renderer MUST `if`, `with`, `range` en `end` in Go-templatesyntaxis ondersteunen met geneste blokken. Een blok begrenst complete alinea’s of complete rijen van dezelfde tabel. Elke grens staat in een eigen alinea of in de eerste cel van een eigen rij met verder lege cellen. De grensalinea’s en grensrijen verdwijnen. Ontbrekende optionele waarden leveren lege tekst op.

#### Scenario: Optionele sectie
- **WHEN** `{{with .basics}}` een alinea met `{{.name}}` omsluit en `{{if .work}}` een kop en `{{range .work}}` met werkalinea’s omsluit, elk met een eigen `{{end}}`
- **THEN** verschijnt de naam in de context van basics en volgen de banen in bronvolgorde met hun oorspronkelijke alineaopmaak
- **AND** zonder werkervaring verdwijnen ook de kop en de bijbehorende alinea’s

#### Scenario: Herhaalde tabelrij
- **WHEN** tussen de grensrijen `{{range .skills}}` en `{{end}}` een rij met `{{.name}}` en `{{.level}}` staat onder een vaste koprij
- **THEN** krijgt elke vaardigheid één opgemaakte rij en blijft bij een lege lijst alleen de koprij staan

### Requirement: Ongeldige of onveilige invoer
De CLI MUST ongeldige DOCX-pakketten, gevaarlijke inhoud en ongeldige templateconstructies vóór het schrijven afwijzen. Ze MUST zonder netwerktoegang werken en de verwerking van archieven en herhalingen begrenzen. Meld op stderr de template en oorzaak zonder CV-waarden. Behoud alle bestaande resultaten van de geselecteerde builds.

#### Scenario: Fout in het laatste blok
- **WHEN** een van meerdere geselecteerde templates een ontbrekende `{{end}}`, een grens tussen verschillende tabellen of een onbekende functie bevat
- **THEN** stopt de opdracht met een foutcode zonder enig resultaat te schrijven en noemt de fout het ongeldige onderdeel

#### Scenario: Onveilig pakket
- **WHEN** een pakket ongeldige XML, een ontbrekend hoofddocument, dubbele of ontsnappende paden, macro’s, ingesloten uitvoerbare objecten, externe relaties of te grote gedecomprimeerde inhoud bevat
- **THEN** weigert de CLI het pakket zonder bestanden uit te pakken, externe inhoud op te halen of persoonlijke gegevens te tonen
