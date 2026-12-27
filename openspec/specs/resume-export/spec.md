# resume-export Specification

## Purpose

De gebruiker kiest welke lokale bestanden de build maakt en kan een CV offline als PDF delen.

## Requirements

### Requirement: Formaat en template kiezen
`build` MUST de werkmapinstellingen toepassen en alleen expliciete `--format` en `--template` voorrang geven. Eén HTML-template ondersteunt html en pdf, één Markdown-template md, html en pdf. De formaten zijn afzonderlijk en kommagescheiden toegestaan en als lijst in `output.formats`. Alleen de gevraagde bestanden mogen veranderen. Bij een onverenigbare keuze MUST de opdracht vóór het schrijven met een fout stoppen.

#### Scenario: HTML zonder installatie
- **WHEN** iemand `build --format html --template modern` zonder Chromium uitvoert
- **THEN** ontstaat index.html met modern en blijft een bestaande PDF gelijk

#### Scenario: Standaardbuild
- **WHEN** iemand na setup een geldig voorbeeld met standaardinstellingen bouwt
- **THEN** ontstaan dist/index.html en dist/resume.pdf zonder netwerkverzoeken

#### Scenario: Alleen PDF
- **WHEN** de configuratie alleen pdf vraagt en er een print.html naast index.html staat
- **THEN** ontstaat resume.pdf met de printweergave en blijft index.html in de uitvoermap ongemoeid

#### Scenario: Alleen Markdown via configuratie
- **WHEN** iemand zonder Chromium met `templates.default: modern-md` en `output.formats: [md]` bouwt
- **THEN** verschijnt alleen `resume.md` in de ingestelde uitvoermap

#### Scenario: HTML-template met Markdown-uitvoer
- **WHEN** iemand `build --template modern --format html,md` uitvoert
- **THEN** meldt de CLI dat modern geen md ondersteunt en blijven alle bestanden ongewijzigd

### Requirement: Ontbrekende renderer
Als de build PDF moet maken en Chromium ontbreekt, MUST de opdracht met een niet-nulcode en installatiehulp stoppen vóór het schrijven.

#### Scenario: Eerste aanroep
- **WHEN** iemand vóór installatie een standaardbuild probeert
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
Bij een Markdown-template MUST `build` dezelfde CommonMark-tekst gebruiken voor `resume.md`, zelfstandige `index.html` en `resume.pdf`. HTML en PDF MUST offline de ingebouwde opmaak gebruiken zonder eigen CSS uit de templatemap. Alleen PDF vereist Chromium. Conversiefouten MUST vóór het schrijven van de gevraagde bestanden worden gemeld.

#### Scenario: Drie formaten
- **WHEN** iemand na setup `build cv.yaml --template modern-md --format md,html,pdf` uitvoert
- **THEN** bevatten alle drie de bestanden dezelfde secties in dezelfde volgorde en verschijnt nadruk uit Markdown in HTML en PDF

#### Scenario: Alleen HTML uit JSON
- **WHEN** iemand zonder Chromium `build cv.json --template modern-md --format html` uitvoert
- **THEN** ontstaat alleen index.html met ingebouwde opmaak

#### Scenario: PDF zonder tussenbestanden
- **WHEN** iemand na setup `build --template modern-md --format pdf` uitvoert
- **THEN** verschijnt alleen resume.pdf en blijven bestaande Markdown en HTML ongemoeid

#### Scenario: Ontbrekende browser
- **WHEN** iemand zonder Chromium md en pdf samen vraagt
- **THEN** verwijst de fout naar `myresume setup` en blijft ook een bestaande resume.md intact
