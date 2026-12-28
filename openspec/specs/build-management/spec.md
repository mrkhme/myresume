# build-management Specification

## Purpose

Gebruikers kunnen de builds van hun werkmap bekijken en een build toevoegen zonder de YAML-configuratie handmatig te bewerken.

## Requirements

### Requirement: Builds bekijken
`myresume build list` MUST op stdout in configuratievolgorde per build de naam, template, formaten en effectieve bestandsnaam zonder extensie tonen. De opdracht MUST ook met `--quiet` de tabel tonen en zonder CV-rendering, Chromium of schrijfacties werken.

#### Scenario: Automatische en expliciete naam
- **WHEN** `build list -q` voor `resumes/cv.nl.yaml` eerst een build met `modern` voor HTML en PDF en daarna een build met `modern-md` voor Markdown en `filename: profiel` vindt
- **THEN** toont de tabel `NAME`, `TEMPLATE`, `FORMATS` en `FILENAME` met respectievelijk `cv.nl-modern` en `profiel` als laatste kolom van de twee rijen

### Requirement: Build toevoegen
`myresume build add <naam> --template <template> --format <formaten> [--filename <stam>]` MUST één build achteraan in `builds` toevoegen. De CLI MUST de kommagescheiden formaten als lijst bewaren, `filename` alleen bij expliciete keuze opslaan en dezelfde regels als de build gebruiken voor naam, template, formaten en uitvoerpaden. De opdracht genereert geen CV en vereist geen geïnstalleerde PDF-renderer.

#### Scenario: Meerdere formaten
- **WHEN** iemand zonder Chromium `build add website --template modern --format html,pdf` uitvoert met vrije naam en uitvoerpaden
- **THEN** bevat de configuratie een nieuwe build `website` met `template: modern`, `formats: [html, pdf]` en zonder `filename`
- **AND** staat de build onderaan bij `build list` en is deze selecteerbaar met `build --name website`

#### Scenario: Andere werkmap
- **WHEN** `build add tekst --template modern-md --format md --filename profiel -c cv/config.yaml` slaagt
- **THEN** staat `filename: profiel` bij de nieuwe build in `cv/config.yaml` en blijft de configuratie in de aanroepmap ongewijzigd

#### Scenario: Ongeldige toevoeging
- **WHEN** een naam al bestaat, de template ontbreekt, het formaat niet bij de template past, de bestandsnaam een pad bevat of de uitvoer een bestaand builddoel zou delen
- **THEN** meldt de CLI de oorzaak op stderr met een foutcode en blijft de configuratie byte voor byte gelijk

### Requirement: Configuratie behouden
Beide opdrachten MUST een bestaande geldige werkmapconfiguratie gebruiken, standaard `config.yaml` of het via `-c` gekozen bestand. Bij toevoegen MUST bestaande opmerkingen, volgorde en instellingen intact blijven. Als veilig opslaan mislukt, MUST de opdracht falen zonder de oorspronkelijke configuratie te beschadigen.

#### Scenario: Startconfiguratie
- **WHEN** iemand in de door `init` aangemaakte configuratie een build toevoegt met tijdelijke omgevingsinstellingen
- **THEN** blijven uitgecommentarieerde voorbeelden, eigen opmerkingen, publicaties en overige instellingen behouden en worden tijdelijke waarden niet opgeslagen

#### Scenario: Ontbrekende configuratie of schrijffout
- **WHEN** het gekozen bestand ontbreekt of een toevoeging niet kan worden opgeslagen
- **THEN** meldt de opdracht het probleem op stderr met een foutcode zonder een configuratie aan te maken of gedeeltelijk te vervangen
