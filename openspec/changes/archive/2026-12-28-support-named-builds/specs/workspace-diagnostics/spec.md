## MODIFIED Requirements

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
