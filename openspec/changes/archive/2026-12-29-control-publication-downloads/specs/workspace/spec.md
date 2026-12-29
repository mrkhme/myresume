# Spec Delta

## ADDED Requirements

### Requirement: PDF-download per publicatie instellen
De configuratie MUST standaard downloads inschakelen. Zowel `server.download` als `publications[i].download` MUST optionele booleans zijn. Een expliciete publicatiekeuze gaat voor op de YAML-serverwaarde. De impliciete homepage erft de serverwaarde. De bestaande voorrang van expliciete omgevingsinstellingen blijft gelden.

#### Scenario: Uitzondering op de serverwaarde
- **WHEN** `server.download: false` geldt en alleen de tweede van twee publicaties `download: true` heeft
- **THEN** zijn downloads alleen voor de tweede publicatie ingeschakeld

#### Scenario: Standaard aan
- **WHEN** de serverwaarde ontbreekt en alleen de eerste publicatie `download: false` heeft
- **THEN** zijn uitsluitend de downloads van de eerste publicatie uitgeschakeld

#### Scenario: Impliciete homepage
- **WHEN** `publications` ontbreekt en `server.download: false` geldt
- **THEN** blijft de standaardpublicatie op `/` bestaan met downloads uitgeschakeld

#### Scenario: Ongeldig type
- **WHEN** een YAML-downloadinstelling een tekstwaarde, getal of null bevat
- **THEN** stopt het laden met de bestandsnaam en het exacte veldpad in de foutmelding
