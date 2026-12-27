## MODIFIED Requirements

### Requirement: Afdruk kiezen
Voor PDF met een HTML-template MUST de gekozen templatemap bij aanwezigheid `print.html` gebruiken en anders de webweergave. Een build van alleen HTML MUST een defect afdruktemplate negeren. Een Markdown-template MUST voor PDF altijd de webweergave van het Markdown-document gebruiken.

#### Scenario: Eigen afdruk
- **WHEN** de werkmaptemplate een aparte afdruk bevat
- **THEN** gebruikt de afdruk het eigen bestand en blijft de webweergave gebaseerd op `index.html`

#### Scenario: Geen afdrukbestand
- **WHEN** het gekozen template alleen een webweergave bevat
- **THEN** gebruikt de afdruk dezelfde HTML inclusief printstijlen

#### Scenario: Markdown met losse afdrukbestanden
- **WHEN** naast index.md een defecte print.html en een eigen style.css staan
- **THEN** gebruikt de PDF uitsluitend de ingebouwde opmaak van de Markdown-weergave

## ADDED Requirements

### Requirement: Markdown-template uitvoeren
Een Markdown-template MUST het volledige gevalideerde document met originele veldnamen krijgen en `index.md` met eventuele definities uit `components/*.md` als UTF-8 CommonMark verwerken. Het ingebouwde `modern-md` MUST lege secties en onbekende velden overslaan en gewone koppen, alinea's en lijsten gebruiken zonder YAML-kop, eigen syntaxis of ingesloten HTML.

#### Scenario: Meegeleverd voorbeeld
- **WHEN** iemand het voorbeeld met `--template modern-md --format md` bouwt
- **THEN** bevat resume.md Alex Example als kop, Software Engineer, Example Studio en Developer zonder lege secties

#### Scenario: Eigen bouwblok
- **WHEN** een eigen index.md via een definitie uit components/work.md een extra veld bij een werkervaring opneemt
- **THEN** verschijnt het veld op de gekozen plek en werkt dezelfde inhoud ook rechtstreeks in een platte index.md

### Requirement: Veilige conversie van Markdown
Bij conversie naar HTML en PDF MUST de renderer CommonMark-opmaak behouden, ruwe HTML inactief houden, uitsluitend absolute HTTPS-links activeren en geen afbeeldingen of externe bronnen laden.

#### Scenario: Onvertrouwde profieltekst
- **WHEN** het profiel vetgedrukte tekst, een script, een afbeelding, een JavaScript-link en een HTTPS-link bevat
- **THEN** blijft de nadruk zichtbaar, werkt alleen de HTTPS-link en worden geen scripts uitgevoerd of bronnen opgehaald
