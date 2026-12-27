# Spec Delta

## ADDED Requirements

### Requirement: Eenduidig templatetype
De CLI MUST het type afleiden van het hoofdbestand in de templatemap. Alleen `index.html` geeft type `html` en alleen `index.md` geeft type `md`. De mapnaam bepaalt het type niet. Bij beide hoofdbestanden MUST de CLI de kandidaat afwijzen met een fout die de map en beide bestanden noemt. Mappen zonder hoofdbestand MUST de CLI overslaan.

#### Scenario: Vrije naam
- **WHEN** `templates/brief/` alleen `index.md` bevat en `templates/oud-md/` alleen `index.html`
- **THEN** herkent de CLI `brief` als `md` en `oud-md` als `html`

#### Scenario: Dubbel hoofdbestand
- **WHEN** `template list` in de werkmap beide hoofdbestanden vindt onder `templates/brief/`
- **THEN** faalt de opdracht met vermelding van `brief`, `index.html` en `index.md`

## MODIFIED Requirements

### Requirement: Beschikbare templates
`myresume template list` MUST zonder CV per effectieve templatenaam één regel op stdout geven met de kolommen `NAME TYPE VERSION SOURCE`, gesorteerd op naam. De bronvolgorde is werkmap, gebruikersmap en ingebouwd, ongeacht het type. Een ontbrekend lokaal `VERSION`-bestand geeft versie `-`.

#### Scenario: Lokale versie
- **WHEN** de werkmap en de gebruikersmap beide een eigen `modern/index.html` bevatten en het lokale `VERSION`-bestand tekst `2.0` bevat
- **THEN** toont de lijst voor modern alleen de werkmapversie als `modern html 2.0 workspace`

#### Scenario: Andere typen onder dezelfde naam
- **WHEN** de werkmap `brief/index.md` zonder versie bevat en de gebruikersmap `brief/index.html`
- **THEN** toont de lijst voor brief alleen `brief md - workspace`

#### Scenario: Oude opdracht
- **WHEN** de gebruiker `myresume templates list` uitvoert
- **THEN** meldt de CLI een onbekende opdracht en eindigt met een foutcode

### Requirement: Lokale template aanmaken
`myresume template init <naam>` MUST zonder CV een minimale template in `templates.directory` aanmaken zonder `print.html` of wijzigingen aan de configuratie. De optie `--type` MUST `html` (standaard, met aparte `style.css`) en `md` (uitsluitend Markdown-bestanden) accepteren. De opdracht MUST precies één geldige templatenaam vereisen en een bestaand doel ongemoeid laten.

#### Scenario: Standaard met bouwblokken
- **WHEN** de gebruiker `myresume template init zakelijk` uitvoert met de standaardinstellingen
- **THEN** bevat `templates/zakelijk/` een `index.html`, een `style.css` en in `components/` de gebruikte bestanden `header.html`, `summary.html`, `work.html`, `education.html` en `skills.html`
- **AND** de template is direct te kiezen met `--template zakelijk`

#### Scenario: Alle HTML in één bestand
- **WHEN** de gebruiker `myresume template init brief --flat` uitvoert met `templates.directory` ingesteld op `ontwerpen`
- **THEN** bevat `ontwerpen/brief/` uitsluitend `index.html` en `style.css`
- **AND** hetzelfde CV heeft dezelfde inhoud en vormgeving als bij de standaardvariant

#### Scenario: Markdown met bouwblokken
- **WHEN** de gebruiker `myresume template init compact --type md` uitvoert met de standaardinstellingen
- **THEN** bevat `templates/compact/` alleen `index.md` en in `components/` de gebruikte bestanden `header.md`, `summary.md`, `work.md`, `education.md` en `skills.md`

#### Scenario: Markdown in één bestand
- **WHEN** de gebruiker `myresume template init compact --type md --flat` uitvoert
- **THEN** bevat de nieuwe map alleen `index.md` met dezelfde inhoud en opmaak als de variant met bouwblokken voor hetzelfde CV

#### Scenario: Ongeldig of bestaand doel
- **WHEN** een naam ontbreekt, meerdere namen zijn opgegeven, de naam een pad is, het type onbekend is of het doel al bestaat
- **THEN** stopt de opdracht met een foutcode zonder bestanden aan te maken of te wijzigen
