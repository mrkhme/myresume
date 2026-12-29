# Spec Delta

## ADDED Requirements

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

## MODIFIED Requirements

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
