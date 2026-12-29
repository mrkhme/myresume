# Spec Delta

## MODIFIED Requirements

### Requirement: Formaat en template kiezen
`build` MUST per benoemde build de eigen template en formaten gebruiken. Directe builds gebruiken `--template` of `templates.default` en `--format` of automatische uitvoer. HTML ondersteunt html en pdf, Markdown ook md en tekst daarnaast txt. Formaten zijn kommagescheiden op de CLI en een lijst in `builds[].formats`. Alleen gevraagde bestanden mogen wijzigen. Een onverenigbare keuze MUST vóór het schrijven falen.

#### Scenario: HTML zonder installatie
- **WHEN** iemand `build --format html --template modern` zonder Chromium uitvoert
- **THEN** ontstaat resume-modern.html met modern en blijft een bestaande PDF gelijk

#### Scenario: Standaardbuild
- **WHEN** iemand na `init demo --setup` de nieuwe standaardbuild uitvoert
- **THEN** ontstaan resume-modern.html en resume-modern.pdf in de werkmap zonder netwerkverzoeken

#### Scenario: Alleen PDF
- **WHEN** een build met de lokale template modern alleen pdf vraagt en er een print.html naast index.html staat
- **THEN** ontstaat resume-modern.pdf met de printweergave en blijft resume-modern.html in de uitvoermap ongemoeid

#### Scenario: Alleen Markdown via configuratie
- **WHEN** iemand zonder Chromium met een build met `template: modern-md` en alleen `formats: [md]` bouwt
- **THEN** verschijnt alleen resume-modern-md.md in de ingestelde uitvoermap

#### Scenario: HTML-template met Markdown-uitvoer
- **WHEN** iemand `build --template modern --format html,md` uitvoert
- **THEN** meldt de CLI dat modern geen md ondersteunt en blijven alle bestanden ongewijzigd

#### Scenario: Formaat past niet
- **WHEN** iemand TXT bij een HTML-, Markdown- of Word-template vraagt of DOCX bij een teksttemplate
- **THEN** faalt de opdracht vóór het schrijven van enig geselecteerd resultaat

## ADDED Requirements

### Requirement: Eén tekstweergave voor vier formaten
Een rechtstreekse build van een teksttemplate zonder expliciet formaat MUST uitsluitend TXT opleveren. HTML MUST de tekst veilig voorgeformatteerd weergeven, Markdown in een intact codeblok en PDF met behoud van kolommen en regels. Alleen PDF vereist Chromium. Benoemde tekstbuilds MUST dezelfde formaatregels volgen bij toevoegen, controleren en bouwen.

#### Scenario: Automatische tekstuitvoer
- **WHEN** iemand `myresume build --template unicode` voor `resume.yaml` uitvoert met of zonder Chromium
- **THEN** ontstaat alleen `resume-unicode.txt`

#### Scenario: Benoemde build zonder Chromium
- **WHEN** iemand `build add retro --template ascii --format txt,md,html --filename cv` gebruikt en `build --name retro` uitvoert zonder Chromium
- **THEN** ontstaan `cv.txt`, `cv.md` en `cv.html` met dezelfde leesbare tabel en accepteert `doctor` deze build

#### Scenario: Veilige omzetting
- **WHEN** een tekstveld HTML-tags of een reeks backticks bevat
- **THEN** blijft de waarde tekst in de HTML-export en kan ze het Markdown-codeblok niet beëindigen

#### Scenario: Afdruk
- **WHEN** iemand met Chromium `build --template unicode --format txt,html,pdf,md` uitvoert
- **THEN** tonen alle vier bestanden dezelfde inhoud en blijven ook de rechterkaders zichtbaar in de PDF zonder afgekorte regels
