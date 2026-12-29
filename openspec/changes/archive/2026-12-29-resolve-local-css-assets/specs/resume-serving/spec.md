# Spec Delta

## MODIFIED Requirements

### Requirement: Gericht verversen
Met `--watch` MUST de server configuratie, gepubliceerde CV's, templates, lokale stylesheets en afbeeldingen bewaken, inclusief de lettertypen en rasterafbeeldingen waarnaar scherm- en afdrukstylesheets verwijzen. Alleen gewijzigde publicaties MUST opnieuw worden voorbereid en hun PDF-cache verliezen. Verwijderde routes MUST verdwijnen.

#### Scenario: Gedeeltelijke wijziging
- **WHEN** de afbeelding van één van twee publicaties verandert
- **THEN** vernieuwt alleen de betrokken pagina en ontstaat bij de volgende download alleen voor die pagina een nieuwe PDF

#### Scenario: Ongeldige configuratie
- **WHEN** de bewaakte configuratie ongeldige routes bevat
- **THEN** zijn publicaties tijdelijk niet beschikbaar en herstelt de server bij een geldige configuratie

#### Scenario: Eén ongeldig CV
- **WHEN** een wijziging in één bewaakt CV de validatie laat mislukken
- **THEN** geven de betrokken routes tijdelijk 503 en blijven de andere publicaties en hun PDF-cache beschikbaar

#### Scenario: Gewijzigde CSS-bron
- **WHEN** een gebruikt font of een achtergrond wijzigt terwijl het stylesheet gelijk blijft
- **THEN** wordt ook bij gelijke bestandsgrootte alleen de betrokken publicatie vernieuwd en haar PDF-cache gewist

#### Scenario: Herstel na ontbrekend lettertype
- **WHEN** het gebruikte lettertype van één actieve publicatie met ingeschakelde downloads verdwijnt en later terugkomt
- **THEN** geven haar pagina en download tijdelijk 503 en herstellen ze na de volgende geslaagde controle zonder herstart
