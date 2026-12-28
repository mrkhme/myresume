## MODIFIED Requirements

### Requirement: Lokale template aanmaken
`myresume template init <naam>` MUST zonder `--from` en zonder CV een minimale template in `templates.directory` aanmaken zonder `print.html` of wijzigingen aan de configuratie. De optie `--type` MUST `html` (standaard, met aparte `style.css`), `md` (uitsluitend Markdown-bestanden) en `docx` (alleen `index.docx`) accepteren. De opdracht MUST precies één geldige templatenaam vereisen en een bestaand doel ongemoeid laten.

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

#### Scenario: Minimale Word-template
- **WHEN** iemand zonder CV `myresume template init brief --type docx` uitvoert, met of zonder `--flat`
- **THEN** bevat de nieuwe map alleen een in Word bewerkbaar `index.docx` met een naamveld en een voorbeeld van een herhaalbaar blok
- **AND** met een geldig CV werkt `myresume build --template brief --format docx` direct

### Requirement: Eenduidig templatetype
De CLI MUST het type afleiden van het hoofdbestand in de templatemap. De hoofdbestanden `index.html`, `index.md` en `index.docx` geven respectievelijk `html`, `md` en `docx`. De mapnaam bepaalt het type niet. Bij meerdere hoofdbestanden MUST de CLI de kandidaat afwijzen met een fout die de map en alle betrokken bestanden noemt. Mappen zonder hoofdbestand MUST de CLI overslaan.

#### Scenario: Vrije naam
- **WHEN** `templates/brief/` alleen `index.md` bevat en `templates/oud-md/` alleen `index.html`
- **THEN** herkent de CLI `brief` als `md` en `oud-md` als `html`

#### Scenario: Dubbel hoofdbestand
- **WHEN** `template list` in de werkmap beide hoofdbestanden vindt onder `templates/brief/`
- **THEN** faalt de opdracht met vermelding van `brief`, `index.html` en `index.md`

#### Scenario: Word-template in de werkmap
- **WHEN** de werkmap `brief/index.docx` zonder versie bevat en de gebruikersmap `brief/index.html`
- **THEN** toont `template list` alleen `brief docx - workspace` voor deze naam en selecteert de build dezelfde werkmaptemplate

#### Scenario: Meerdere typen met DOCX
- **WHEN** naast `index.docx` ook `index.md` of `index.html` staat
- **THEN** melden zowel `template list` als de build de map en de conflicterende namen zonder terugval op een andere bron

### Requirement: Ingebouwde template exporteren
`myresume template init <naam> --from <bron>` MUST zonder CV of configuratiewijziging een zelfstandige lokale kopie in `templates.directory` aanmaken. Alleen de ingebouwde bron bepaalt het type. Een HTML- of Markdown-kopie MUST standaard losse componenten gebruiken en met `--flat` alle definities in het hoofdbestand opnemen. Beide varianten MUST de inhoud en de scherm- en afdrukweergave behouden. Een DOCX-kopie MUST alleen het ongewijzigde bestand `index.docx` bevatten.

#### Scenario: HTML met alle secties
- **WHEN** iemand `myresume template init zakelijk --from modern` uitvoert terwijl lokaal een Markdown-template met de naam modern bestaat
- **THEN** bevat `templates/zakelijk/` de ingebouwde HTML-opmaak met `index.html`, `style.css` en bewerkbare secties in `components/`, waaronder werkervaring en projecten

#### Scenario: Platte HTML in een aangepaste map
- **WHEN** iemand `myresume template init brief --from modern --flat` uitvoert met `templates.directory` ingesteld op `ontwerpen`
- **THEN** bevat `ontwerpen/brief/` alleen `index.html` en `style.css`

#### Scenario: Markdown met en zonder componenten
- **WHEN** iemand `myresume template init compact --from modern-md` en `myresume template init kort --from modern-md --flat` uitvoert
- **THEN** bevat compact een `index.md` en losse Markdown-componenten in `components/` en bevat kort alleen `index.md`
- **AND** beide leveren dezelfde Markdown als de ingebouwde bron

#### Scenario: Ongeldige export
- **WHEN** de bron leeg, onbekend of uitsluitend lokaal is, `--type` expliciet is opgegeven, de doelnaam ontbreekt, meervoudig of ongeldig is of het doel al bestaat
- **THEN** stopt de opdracht met een foutcode zonder bestanden aan te maken of te wijzigen

#### Scenario: Ingebouwde Word-template kopiëren
- **WHEN** iemand met `--from` een ingebouwde DOCX-bron kiest die ook als lokale template bestaat
- **THEN** bevat de nieuwe map met en zonder `--flat` een bytegelijke, zelfstandig bewerkbare kopie van de ingebouwde `index.docx`
