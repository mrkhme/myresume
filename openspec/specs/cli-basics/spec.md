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
- **THEN** noemt de CLI `resume-modern.html`, bewerken van `resume.yaml`, `myresume build` en `myresume serve --watch` vanuit `my-cv`, zonder een PDF te claimen

#### Scenario: Bestaande uitvoer
- **WHEN** een bestaande `resume-modern.html` bij initialisatie behouden blijft
- **THEN** noemt de CLI dit bestand als behouden en claimt hiervoor geen nieuwe build

### Requirement: Effectieve buildinstellingen
`build` MUST per geselecteerde build de eventuele buildnaam, het gebruikte configuratiebestand of de afwezigheid daarvan, de effectieve cv-bron, templatenaam en locatiecategorie, formaten, automatische keuze en uitvoermap tonen. Alleen werkelijk geschreven bestanden mogen als resultaat verschijnen.

#### Scenario: Lokale template
- **WHEN** `build ander.yaml --format html` met een lokale versie van `modern` en een bestaande PDF slaagt
- **THEN** toont de CLI `ander.yaml`, `modern` uit de werkmap en alleen HTML als resultaat, zonder installatietip

### Requirement: Server en downloadadres
`serve` MUST na succesvol luisteren adres, configuratie, aantal publicaties, paden, templates, verloopstatus, cache, bewaking en PDF-status tonen. Bij beschikbare downloads MUST de status uitleggen dat de gebruiker `/download` aan het publicatiepad toevoegt. De CLI MUST alleen downloadadressen tonen voor actieve publicaties met ingeschakelde downloads en beschikbaar Chromium. De controle MUST zonder PDF-generatie werken.

#### Scenario: Homepage en eigen pad
- **WHEN** Chromium aanwezig is en `/` en `/developer` actief zijn met downloads ingeschakeld
- **THEN** vermeldt de status generatie op aanvraag met `/download` en `/developer/download`, ook zonder tips

#### Scenario: Geen renderer
- **WHEN** een actieve publicatie met ingeschakelde downloads zonder Chromium wordt aangeboden
- **THEN** meldt de CLI dat PDF ontbreekt en noemt `myresume setup` terwijl HTML beschikbaar blijft

#### Scenario: Geen actieve publicaties
- **WHEN** de lijst leeg is of alle publicaties verlopen zijn
- **THEN** meldt de CLI dat geen publicaties actief zijn en belooft geen downloads

#### Scenario: Gemengde instellingen
- **WHEN** Chromium aanwezig is en van de actieve publicaties `/a` en `/b` alleen de tweede downloads toestaat
- **THEN** toont de status alleen `/b/download` als downloadadres en meldt bij `/a` dat downloads uitstaan

#### Scenario: Bewust uitgeschakeld
- **WHEN** alle actieve publicaties downloads uitschakelen en Chromium ontbreekt
- **THEN** meldt de status dat downloads uitstaan zonder installatieadvies

### Requirement: Veranderingen tijdens het serveren
`serve --watch` MUST wijzigingen, toevoeging, verwijdering, verlies van PDF-cache, uitval en herstel gericht melden zonder identieke meldingen per controle te herhalen. Een gewijzigd luisteradres MUST een herstartadvies opleveren.

#### Scenario: Herstel na validatiefout
- **WHEN** één bewaakt cv ongeldig wordt en later herstelt
- **THEN** meldt de server de fout en daarna eenmaal het herstel zonder andere publicaties als vernieuwd te melden

### Requirement: Afwisselende tips
De CLI MUST alleen bij interactief succes maximaal één passende Engelse tip per opdracht tonen. Praktische hulp krijgt voorrang. Bij meerdere gelijkwaardige tips MUST de keuze kunnen wisselen zonder opgeslagen geschiedenis. Hulp, versie, fouten en stille uitvoer blijven vrij van tips. Vervolgopdrachten MUST de gekozen configuratie respecteren en mogen geen onveilige shellinvoer of afgeschermde gegevens bevatten.

#### Scenario: Automatische uitvoer zonder PDF
- **WHEN** een interactieve standaardbuild door ontbrekend Chromium alleen HTML schrijft
- **THEN** krijgt `myresume setup` voorrang boven algemene tips

#### Scenario: Gevorderd gebruik
- **WHEN** een interactieve standaardbuild met HTML en PDF slaagt
- **THEN** kan de tip onder meer wijzen op `myresume template list` of `myresume site --output website`

#### Scenario: Build toegevoegd
- **WHEN** de gebruiker interactief de build `website` toevoegt met `-c cv/config.yaml`
- **THEN** verwijst de tip naar `myresume build --name website -c cv/config.yaml`

#### Scenario: Builds bekijken
- **WHEN** `build list` interactief slaagt
- **THEN** kan de tip wisselen tussen alle builds uitvoeren en een getoonde build met `--name` kiezen
- **AND** bij een lege lijst wisselt de keuze tussen `myresume build add --help` en `myresume template list`

#### Scenario: Templates proberen
- **WHEN** `template list` interactief de HTML-template `modern` en Markdown-template `modern-md` toont
- **THEN** kan de tip wisselen tussen `myresume build --template modern --format html` en `myresume build --template modern-md --format md`
- **AND** blijft de tabel op stdout ongewijzigd en verschijnt de tip op stderr

#### Scenario: Volledige werkmap gecontroleerd
- **WHEN** `validate --all` interactief slaagt
- **THEN** kan de tip wisselen tussen `myresume build` en `myresume doctor`

#### Scenario: Ongeschikte argumenten
- **WHEN** een naam of pad shellcode zou kunnen uitvoeren of afgeschermde gegevens zou onthullen
- **THEN** geeft de CLI een algemene tip zonder die waarde

### Requirement: Witruimte in de terminal
Wanneer stdout en stderr beide naar een terminal gaan, MUST de CLI bij zichtbare uitvoer precies één lege regel tussen opdracht en uitvoer en één vóór de volgende prompt tonen. Dit geldt ook voor hulp, versie en fouten. Actieblokken MUST één lege regel na de titel, tussen inhoudelijke groepen en vóór een eventuele tip tonen. Aansluitende scheidingen vallen samen. Bij `--quiet` of omleiding van een van beide kanalen MUST beide kanalen hun bestaande uitvoer behouden.

#### Scenario: Eerste werkmap
- **WHEN** `myresume init demo` interactief een voorbeeld maakt
- **THEN** volgen de werkmapmelding, de titel, de bestandsgegevens met werkmap en de vervolgstappen als vier alinea’s met telkens één lege regel ertussen
- **AND** staan de waarden binnen het overzicht onder elkaar en blijven opeenvolgende regels binnen elke groep bijeen

#### Scenario: Build met tip
- **WHEN** een interactieve build een tip geeft
- **THEN** vormen de instellingen en geschreven bestanden aparte groepen en staat er precies één lege regel vóór en na de tip

#### Scenario: Doorlopende uitvoer
- **WHEN** `serve --watch` start en daarna wijzigingen meldt
- **THEN** verschijnt het startoverzicht meteen met een lege regel na het laatste onderdeel en blijven opeenvolgende wijzigingsmeldingen compact

#### Scenario: Stille en omgeleide opdrachten
- **WHEN** `build -q` slaagt of een gebruiker stdout of stderr omleidt
- **THEN** blijft de stille build volledig leeg en krijgt de omgeleide opdracht op geen van beide kanalen extra witregels, symbolen of tips

### Requirement: Symbolen met tekstuele terugval
De CLI MUST bij geschikte interactieve uitvoer 🎉 voor de eerste voorbeeldbuild, ✓ voor overige succesmeldingen, ✗ voor fouten, ⚠ voor waarschuwingen en 💡 voor tips gebruiken. Elk symbool MUST de bestaande tekst aanvullen en mag hoogstens eenmaal per melding voorkomen. Bij `--no-color`, beperkte of onbekende tekenondersteuning, `--quiet` of omleiding MUST de CLI alle toegevoegde symbolen weglaten.

#### Scenario: Reguliere meldingen
- **WHEN** een geschikte terminal een eerste en daarna een herhaalde initialisatie toont
- **THEN** draagt alleen de eerste actietitel 🎉 en de tweede ✓, zonder symbolen bij de afzonderlijke bestanden of de werkmapmelding op stdout

#### Scenario: Waarschuwing en fout
- **WHEN** een geschikte terminal een waarschuwing van `doctor` of een fout bij ongeldige invoer toont
- **THEN** blijft de waarschuwing herkenbaar aan `⚠ Warning:` en de fout aan `✗ Error:`, met behoud van uitvoerkanaal en exitcode

#### Scenario: Tip met en zonder symbolen
- **WHEN** dezelfde interactieve opdracht een tip geeft in een geschikte terminal, met `--no-color` of met `TERM=dumb`
- **THEN** begint de tip respectievelijk met `💡 Tip:`, `Tip:` en `Tip:` en blijft de witruimte in alle drie gevallen gelijk

### Requirement: Volledige meldingen in kleur
De CLI MUST in een geschikte interactieve kleurenterminal de volledige foutmelding rood en de volledige waarschuwing geel tonen, inclusief eventueel symbool, label en uitleg. De kleur MUST eindigen bij de melding. Bij omleiding van een van beide kanalen, `--quiet`, `--no-color`, een niet-lege `NO_COLOR`, `TERM=dumb` of onzekere kleurondersteuning MUST de CLI kleurcodes weglaten.

#### Scenario: Fout bij onbekende opdracht
- **WHEN** de gebruiker in een geschikte kleurenterminal een onbekende opdracht invoert
- **THEN** is de hele foutmelding rood en heeft de aparte hulpregel de gewone terminalkleur
- **AND** blijven uitvoerkanaal en exitcode gelijk

#### Scenario: Diagnose
- **WHEN** `doctor` in een geschikte kleurenterminal een waarde met `Warning:` of `Failed:` toont
- **THEN** is de volledige waarde respectievelijk geel of rood en behouden de kolomnamen en overige waarden hun gewone kleur

#### Scenario: Alleen kleur uitzetten
- **WHEN** de gebruiker in dezelfde terminal `NO_COLOR=1` instelt
- **THEN** blijven tekst, symbolen en witruimte gelijk en ontbreken kleurcodes
- **AND** bij `--no-color` verdwijnen ook de symbolen
