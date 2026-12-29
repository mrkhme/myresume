# resume-export Specification

## Purpose

De gebruiker kiest welke lokale bestanden de build maakt en kan een CV offline als PDF delen.

## Requirements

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

### Requirement: Ontbrekende renderer
Als expliciet PDF is gevraagd en de beheerde Chromium-installatie ontbreekt of beschadigd is, MUST de opdracht met een niet-nulcode en installatiehulp stoppen vóór het schrijven.

#### Scenario: Eerste aanroep
- **WHEN** iemand vóór installatie `build --format html,pdf` uitvoert of via een geselecteerde build PDF vraagt
- **THEN** verwijst stderr naar `myresume setup` en blijven bestaande bestanden ongewijzigd

### Requirement: Eén verplaatsbare website
`myresume site [bestand] --output <map>` MUST één CV als `index.html` met de via `image`, `asset` en `style` gebruikte lokale bestanden onder `assets/` schrijven. De opdracht MUST de bron- en templatekeuze van build inclusief `--template` gebruiken, relatieve verwijzingen genereren en offline zonder Chromium werken. De opdracht MUST geen ongevraagde bestanden publiceren.

#### Scenario: Lokale website verplaatsen
- **WHEN** iemand een CV met een foto en een eigen template met stylesheet en gelijknamig logo exporteert en de map verplaatst
- **THEN** verwijst index.html naar alle drie de bestanden binnen de verplaatste map en ontbreken andere CV’s, configuratie, afdruktemplate en PDF

#### Scenario: Standaardbron
- **WHEN** iemand `site --output web` zonder expliciete bron uitvoert
- **THEN** bevat web de webweergave van de standaardbron, onafhankelijk van de gekozen buildformaten

### Requirement: Nieuwe doelmap
De gebruiker MUST een nieuwe doelmap opgeven, relatief aan de aanroepmap of absoluut. De CLI MUST bij ongeldige invoer, bestaande bestemming of ontbrekend lokaal bestand stoppen met een fout en zonder gedeeltelijke uitvoer. Bij succes MUST de CLI het pad naar index.html tonen tenzij `--quiet` geldt.

#### Scenario: Bescherming van een bestaande map
- **WHEN** de uitvoermap al bestaat
- **THEN** faalt de opdracht en blijft alle inhoud ongewijzigd

#### Scenario: Onvolledige bron
- **WHEN** een via `asset` gevraagde lokale afbeelding ontbreekt
- **THEN** blijft de doelmap afwezig en meldt stderr de oorzaak

### Requirement: Eén Markdown-document voor alle uitvoer
Bij een Markdown-template MUST `build` dezelfde CommonMark-tekst gebruiken voor Markdown, zelfstandige HTML en PDF. HTML en PDF MUST offline de ingebouwde opmaak gebruiken zonder eigen CSS uit de templatemap. Alleen PDF vereist Chromium. Conversiefouten MUST vóór het schrijven van de gevraagde bestanden worden gemeld.

#### Scenario: Drie formaten
- **WHEN** iemand na setup `build cv.yaml --template modern-md --format md,html,pdf` uitvoert
- **THEN** bevatten alle drie de bestanden dezelfde secties in dezelfde volgorde en verschijnt nadruk uit Markdown in HTML en PDF

#### Scenario: Alleen HTML uit JSON
- **WHEN** iemand zonder Chromium `build cv.json --template modern-md --format html` uitvoert
- **THEN** ontstaat alleen `cv-modern-md.html` met ingebouwde opmaak

#### Scenario: PDF zonder tussenbestanden
- **WHEN** iemand na setup `build --template modern-md --format pdf` uitvoert
- **THEN** verschijnt alleen `resume-modern-md.pdf` en blijven bestaande Markdown en HTML ongemoeid

#### Scenario: Ontbrekende browser
- **WHEN** iemand zonder Chromium md en pdf samen vraagt
- **THEN** verwijst de fout naar `myresume setup` en blijft ook een bestaande `resume-modern-md.md` intact

### Requirement: Automatische uitvoerformaten
Bij een rechtstreekse build met HTML- of Markdown-template zonder `--format` MUST de CLI offline HTML genereren en aanvullend PDF als de beheerde Chromium-installatie intact is. Geconfigureerde builds MUST altijd hun vaste formaten behouden. Een renderfout na succesvolle detectie MUST de build laten mislukken.

#### Scenario: Installatie na initialisatie
- **WHEN** iemand zonder Chromium een geldig cv zonder configuratiebestand bouwt en na `setup` dezelfde build herhaalt
- **THEN** ontstaat eerst alleen HTML en daarna ook PDF zonder configuratiewijziging

#### Scenario: Alleen HTML
- **WHEN** na een initialisatie met `formats: [html]` Chromium wordt geïnstalleerd en `build` wordt uitgevoerd
- **THEN** blijft een bestaande PDF ongewijzigd en ontstaat geen nieuwe PDF

### Requirement: Verplaatsbare CSS-bronnen
`myresume site` MUST de lokale lettertypen en rasterafbeeldingen uit de gebruikte webstylesheets onder `assets/` publiceren. De verwijzingen MUST relatief aan het geëxporteerde CSS-bestand werken zonder bronpaden prijs te geven. Alleen gebruikte bestanden mogen worden meegenomen.

#### Scenario: Verplaatste site
- **WHEN** de site een lettertype en twee verschillende achtergronden met dezelfde bestandsnaam gebruikt en de uitvoermap wordt verplaatst
- **THEN** laden beide afzonderlijke afbeeldingen en het font offline vanuit de nieuwe locatie en ontbreken ongebruikte bestanden en bronnen die alleen de printtemplate gebruikt

#### Scenario: Ontbrekende achtergrond
- **WHEN** een webstylesheet naar een ontbrekende afbeelding verwijst
- **THEN** meldt de opdracht de oorzaak en blijft de nieuwe doelmap afwezig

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
