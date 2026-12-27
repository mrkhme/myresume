# resume-export Specification

## Purpose

De gebruiker kiest welke lokale bestanden de build maakt en kan een CV offline als PDF delen.

## Requirements

### Requirement: Formaat en template kiezen
`build` MUST de werkmapinstellingen toepassen en alleen expliciete `--format` en `--template` voorrang geven. De formaten html en pdf zijn afzonderlijk en kommagescheiden toegestaan. Alleen de gevraagde bestanden mogen veranderen.

#### Scenario: HTML zonder installatie
- **WHEN** iemand `build --format html --template modern` zonder Chromium uitvoert
- **THEN** ontstaat index.html met modern en blijft een bestaande PDF gelijk

#### Scenario: Standaardbuild
- **WHEN** iemand na setup een geldig voorbeeld met standaardinstellingen bouwt
- **THEN** ontstaan dist/index.html en dist/resume.pdf zonder netwerkverzoeken

#### Scenario: Alleen PDF
- **WHEN** de configuratie alleen pdf vraagt en er een print.html naast index.html staat
- **THEN** ontstaat resume.pdf met de printweergave en blijft index.html in de uitvoermap ongemoeid

### Requirement: Ontbrekende renderer
Als de build PDF moet maken en Chromium ontbreekt, MUST de opdracht met een niet-nulcode en installatiehulp stoppen vóór het schrijven.

#### Scenario: Eerste aanroep
- **WHEN** iemand vóór installatie een standaardbuild probeert
- **THEN** verwijst stderr naar `myresume setup` en blijven bestaande bestanden ongewijzigd
