# Spec Delta

## MODIFIED Requirements

### Requirement: Markdown-template uitvoeren
Een Markdown-template MUST het volledige gevalideerde document met originele veldnamen krijgen en `index.md` met eventuele definities uit `components/*.md` als UTF-8 CommonMark verwerken. Het ingebouwde `modern-md` MUST lege secties en onbekende velden overslaan en gewone koppen, alinea's en lijsten gebruiken zonder YAML-kop, eigen syntaxis of ingesloten HTML.

#### Scenario: Meegeleverd voorbeeld
- **WHEN** iemand het voorbeeld met `--template modern-md --format md` bouwt
- **THEN** bevat resume.md John Doe als kop en zijn werkervaring en opleidingen zonder lege secties

#### Scenario: Eigen bouwblok
- **WHEN** een eigen index.md via een definitie uit components/work.md een extra veld bij een werkervaring opneemt
- **THEN** verschijnt het veld op de gekozen plek en werkt dezelfde inhoud ook rechtstreeks in een platte index.md
