# Spec Delta

## MODIFIED Requirements

### Requirement: Alleen expliciete publicaties
`myresume serve` MUST luisteren op het geconfigureerde adres, waarbij een expliciete `--port` voorrang heeft. De server MUST alleen GET en HEAD op effectieve publicatiepaden en de bijbehorende downloadpaden ondersteunen. Dubbele, ongeldige en conflicterende routes MUST het starten verhinderen. Alleen als `publications` ontbreekt, MUST de server de effectieve standaardbron met de standaardtemplate op `/` publiceren.

#### Scenario: Gescheiden publicaties
- **WHEN** een gebruiker met alleen `/dev` en een UUID-pad start
- **THEN** toont elk pad zijn eigen CV en geven `/`, `/download`, `/resume.yaml` en `/config.yaml` een 404

#### Scenario: Conflicterende download
- **WHEN** de gebruiker tegelijk `/` en `/download` publiceert
- **THEN** stopt de opdracht met een fout vóór het luisteren

#### Scenario: Alleen een cv
- **WHEN** iemand met alleen een geldig `resume.yaml` en zonder Chromium `serve` start
- **THEN** toont `http://127.0.0.1:8080/` het cv en geven `/resume.yaml` en `/config.yaml` een 404
- **AND** blijft HTML beschikbaar nadat `/download` een 503 heeft gegeven

#### Scenario: Bewust leeg
- **WHEN** de configuratie `publications: []` bevat
- **THEN** geven zowel `/` als `/download` een 404
