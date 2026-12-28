# workspace-diagnostics Specification

## Purpose

Met één offline controle ziet de gebruiker welke voorwaarden voor de standaardbuild in orde zijn en hoe ontbrekende onderdelen te herstellen zijn.

## Requirements

### Requirement: Lokale controle van de standaardbuild
`myresume doctor` MUST zonder positionele argumenten dezelfde configuratie, omgevingsvariabelen, standaardbron, validatie, buildselectie, templates, uitvoerpaden en formaten gebruiken als `myresume build` zonder argumenten. De controle werkt offline, schrijft geen bestanden en start geen server, installatie of browser.

#### Scenario: Andere werkmap
- **WHEN** iemand `doctor -c demo/config.yaml` uitvoert met een geldig CV, template modern-md en alleen md als uitvoer
- **THEN** slaagt de controle voor die werkmap zonder uitvoerbestanden te maken of te wijzigen

#### Scenario: Ongeschikte template
- **WHEN** de tweede build met een HTML-template Markdown moet leveren
- **THEN** meldt de controle de buildnaam en de onverenigbare formaatkeuze en eindigt met code 1

### Requirement: Duidelijk rapport
De opdracht MUST op stdout een uitgelijnd Engelstalig rapport tonen met versie, configuratie of standaardinstellingen, CV-validatie, Chromium-status en per build naam (indien ingesteld), template en gekozen formaten. Ook met `--quiet` blijft het rapport zichtbaar. Een blokkerend probleem geeft code 1 en een gerichte fout op stderr. Afhankelijke controles krijgen dan de status overgeslagen en onafhankelijke controles gaan door. CV-veldwaarden blijven privé.

#### Scenario: Ongeldige bron
- **WHEN** `doctor --quiet` een ongeldig veld in het standaard-CV vindt
- **THEN** toont het rapport de mislukte validatie en de Chromium-status, slaat het de templatecontrole over en noemt stderr het veldpad zonder de waarde

#### Scenario: Ontbrekende expliciete configuratie
- **WHEN** iemand een ontbrekend bestand met `--config` kiest
- **THEN** meldt de opdracht de configuratiefout met code 1 en gebruikt geen vervangende standaardbron

### Requirement: PDF-ondersteuning beoordelen
De opdracht MUST de beheerde Chromium-installatie controleren en bij afwezigheid of beschadiging naar `myresume setup` verwijzen. Dat probleem blokkeert alleen een expliciete PDF-keuze. Als geen controle blokkeert, is de exitcode 0.

#### Scenario: Automatische uitvoer zonder Chromium
- **WHEN** de werkmap geldig is en Chromium ontbreekt bij automatische formaatkeuze
- **THEN** toont het rapport HTML als gekozen formaat, een waarschuwing over PDF en de installatieopdracht met exitcode 0

#### Scenario: PDF vereist
- **WHEN** de werkmap expliciet PDF vraagt en Chromium beschadigd is
- **THEN** meldt stderr de installatieopdracht en eindigt de controle met code 1

#### Scenario: Chromium aanwezig
- **WHEN** een intacte installatie en geldige werkmap bij automatische formaatkeuze worden gecontroleerd
- **THEN** toont het rapport HTML en PDF en bevestigt het de installatie zonder een proefrender te claimen
