# Spec Delta

## MODIFIED Requirements

### Requirement: Template kiezen
Voor de gekozen naam uit `templates.default` of `--template` MUST de eerste map met een hoofdbestand (`index.html` of `index.md`) winnen in de volgorde `templates.directory`, `~/.myresume/templates`, meegeleverd. Een onbekende naam, beide hoofdbestanden, een onleesbaar of ongeldig gekozen bestand of een niet-ondersteunde combinatie van type en uitvoerformaat MUST een fout geven zonder terugval op een andere template.

#### Scenario: Lokale aanpassing
- **WHEN** de werkmap en de gebruikersmap beide een eigen `modern/index.html` bevatten
- **THEN** gebruikt de build de werkmapversie en na verwijdering daarvan de gebruikersversie

#### Scenario: Onduidelijke lokale keuze
- **WHEN** de werkmap zowel `modern/index.html` als `modern/index.md` bevat en iemand `build --template modern` uitvoert
- **THEN** meldt de CLI de dubbele keuze zonder de ingebouwde versie te gebruiken of uitvoer te schrijven
