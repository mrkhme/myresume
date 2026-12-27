# cli-basics Specification

## Purpose

Met myresume kan de gebruiker beschikbare opdrachten ontdekken en de geïnstalleerde versie controleren, ook buiten een CV-werkmap.

## Requirements

### Requirement: Hulp bij het starten
De CLI MUST zonder argumenten en met `--help` of `-h` de beschikbare opdrachten en algemene opties op stdout tonen en met code 0 afsluiten.

#### Scenario: Eerste kennismaking
- **WHEN** de gebruiker `myresume` uitvoert
- **THEN** toont de hulp minstens `version` en de opties voor diagnostiek, met een succesvolle exitcode

#### Scenario: Hulp bij een opdracht
- **WHEN** de gebruiker `myresume version --help` uitvoert
- **THEN** beschrijft stdout het gebruik van de versieopdracht en blijft stderr standaard leeg

### Requirement: Herkenbare build
De opdracht `myresume version` MUST de programmanaam, versie, commit, bouwdatum, Go-versie en het doelplatform op stdout tonen en met code 0 afsluiten.

#### Scenario: Lokale build zonder releasegegevens
- **WHEN** de gebruiker een lokaal gebouwde executable zonder ingesloten releasegegevens om de versie vraagt
- **THEN** toont de CLI `myresume dev`, `unknown` voor commit en bouwdatum en de werkelijke Go-versie en combinatie van besturingssysteem en architectuur

#### Scenario: Build met releasegegevens
- **WHEN** een executable met versie `v0.1.0`, commit `abc1234` en bouwdatum `2026-12-27T12:00:00Z` de versie toont
- **THEN** verschijnen deze drie waarden ongewijzigd in de uitvoer

### Requirement: Onafhankelijk van werkmap en netwerk
Hulp en versie-informatie MUST offline werken zonder een CV, configuratiebestand of renderer te vereisen en zonder bestanden aan te maken of aan te passen.

#### Scenario: Lege werkmap
- **WHEN** de gebruiker zonder netwerk en zonder voorafgaande setup hulp en versie-informatie opvraagt in een lege map
- **THEN** slagen beide opdrachten en blijft de map leeg

### Requirement: Diagnostiek gescheiden houden
De CLI MUST diagnostiek uitsluitend op stderr schrijven en de gevraagde uitvoer op stdout behouden bij `--verbose` (`-v`), `--quiet` (`-q`) en `--no-color`.

#### Scenario: Uitgebreide uitvoer
- **WHEN** de gebruiker `myresume version -v --no-color` uitvoert
- **THEN** blijft stdout gelijk aan de gewone versie-uitvoer en vermeldt stderr de uitgevoerde opdracht zonder ANSI-kleurcodes

#### Scenario: Stille uitvoer
- **WHEN** de gebruiker `myresume --quiet version` uitvoert
- **THEN** blijft de volledige versie zichtbaar en is stderr leeg

### Requirement: Ongeldige invoer afwijzen
De CLI MUST bij ongeldige invoer met een niet-nulcode afsluiten, stdout leeg laten en één begrijpelijke fout op stderr melden, ook in stille modus.

#### Scenario: Onbekende invoer
- **WHEN** de gebruiker een onbekende opdracht, onbekende vlag of extra argument bij `version` meegeeft
- **THEN** noemt de fout de ongeldige invoer en verwijst naar de hulp

#### Scenario: Tegenstrijdige vlaggen
- **WHEN** de gebruiker `myresume version -q -v` uitvoert
- **THEN** meldt de CLI dat de twee opties elkaar uitsluiten en toont geen versie

### Requirement: Leesbare actieblokken
De CLI MUST bij `init`, `build` en `serve` compacte uitgelijnde Engelse blokken op stderr tonen met een vriendelijke bevestiging na succes. Alle extra feedback MUST bestaande stdout en exitcodes behouden, persoonlijke cv-waarden en UUID-routes afschermen en met `--quiet` alleen fouten melden.

#### Scenario: Stille build
- **WHEN** `build -q` slaagt
- **THEN** blijven beide uitvoerkanalen leeg

#### Scenario: Meer technische details
- **WHEN** de gebruiker `--verbose` kiest bij build of serve
- **THEN** toont stderr waar van toepassing de gekozen templatebestanden, lokale afhankelijkheden, rendertijd, Chromium-versie, bewaking en PDF-cachegebruik zonder cv-inhoud

### Requirement: Enthousiaste eerste start
`init` MUST aangemaakte en behouden bestanden onderscheiden. Bij een nieuw voorbeeld MUST de CLI vieren dat het eerste cv al klaar is, de gegenereerde bestanden noemen en uitleggen hoe je vanuit de doelmap verder werkt.

#### Scenario: Eerste cv zonder Chromium
- **WHEN** `init my-cv` alleen een HTML-voorbeeld maakt
- **THEN** noemt de CLI `resume.html`, bewerken van `resume.yaml`, `myresume build` en `myresume serve --watch` vanuit `my-cv`, zonder een PDF te claimen

#### Scenario: Bestaande uitvoer
- **WHEN** een bestaande `resume.html` bij initialisatie behouden blijft
- **THEN** noemt de CLI dit bestand als behouden en claimt hiervoor geen nieuwe build

### Requirement: Effectieve buildinstellingen
`build` MUST het gebruikte configuratiebestand of de afwezigheid daarvan, de effectieve cv-bron, templatenaam en locatiecategorie, formaten, automatische keuze en uitvoermap tonen. Alleen werkelijk geschreven bestanden mogen als resultaat verschijnen.

#### Scenario: Lokale template
- **WHEN** `build ander.yaml --format html` met een lokale versie van `modern` en een bestaande PDF slaagt
- **THEN** toont de CLI `ander.yaml`, `modern` uit de werkmap en alleen HTML als resultaat, zonder installatietip

### Requirement: Server en downloadadres
`serve` MUST na succesvol luisteren adres, configuratie, aantal publicaties, paden, templates, verloopstatus, cache, bewaking en PDF-status tonen. Bij beschikbare downloads MUST de status altijd uitleggen dat de gebruiker `/download` aan het publicatiepad toevoegt. De controle MUST zonder PDF-generatie werken.

#### Scenario: Homepage en eigen pad
- **WHEN** Chromium aanwezig is en `/` en `/developer` actief zijn
- **THEN** vermeldt de status generatie op aanvraag met `/download` en `/developer/download`, ook zonder tips

#### Scenario: Geen renderer
- **WHEN** een actieve publicatie zonder Chromium wordt aangeboden
- **THEN** meldt de CLI dat PDF ontbreekt en noemt `myresume setup` terwijl HTML beschikbaar blijft

#### Scenario: Geen actieve publicaties
- **WHEN** de lijst leeg is of alle publicaties verlopen zijn
- **THEN** meldt de CLI dat geen publicaties actief zijn en belooft geen downloads

### Requirement: Veranderingen tijdens het serveren
`serve --watch` MUST wijzigingen, toevoeging, verwijdering, verlies van PDF-cache, uitval en herstel gericht melden zonder identieke meldingen per controle te herhalen. Een gewijzigd luisteradres MUST een herstartadvies opleveren.

#### Scenario: Herstel na validatiefout
- **WHEN** één bewaakt cv ongeldig wordt en later herstelt
- **THEN** meldt de server de fout en daarna eenmaal het herstel zonder andere publicaties als vernieuwd te melden

### Requirement: Afwisselende tips
De CLI MUST alleen bij interactief succes maximaal één passende Engelse tip per opdracht tonen. Praktische hulp krijgt voorrang. Bij meerdere gelijkwaardige tips MUST de keuze kunnen wisselen zonder opgeslagen geschiedenis. Hulp, versie, fouten en stille uitvoer blijven vrij van tips.

#### Scenario: Automatische uitvoer zonder PDF
- **WHEN** een interactieve standaardbuild door ontbrekend Chromium alleen HTML schrijft
- **THEN** krijgt `myresume setup` voorrang boven algemene tips

#### Scenario: Gevorderd gebruik
- **WHEN** een interactieve standaardbuild met HTML en PDF slaagt
- **THEN** kan de tip onder meer wijzen op `myresume template list` of `myresume site --output website`
