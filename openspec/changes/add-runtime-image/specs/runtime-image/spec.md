## Purpose

Met een afzonderlijk serverimage kunnen beheerders hun eigen werkmap koppelen en offline HTML en PDF aanbieden.

## ADDED Requirements

### Requirement: Gecontroleerde installatie bij de build
Het runtimeimage MUST de gecontroleerde browser tijdens de build met `myresume setup` installeren als dezelfde gewone gebruiker die later de server start. Het image MUST geen persoonlijke CV-gegevens bevatten.

#### Scenario: Beschadigde browserdownload
- **WHEN** de controlesom tijdens setup afwijkt
- **THEN** mislukt de build en ontstaat geen publiceerbaar image

### Requirement: Offline server
De standaardopdracht MUST als gebruiker zonder rootrechten met een alleen-lezen werkmap onder `/data` HTML en PDF leveren zonder externe downloads of uitgeschakelde browsersandbox.

#### Scenario: Eerste PDF zonder netwerk
- **WHEN** de server met een fictieve publicatie op `/dev` zonder extern netwerk start
- **THEN** leveren lokale aanvragen op `/dev` en `/dev/download` de juiste HTML en PDF en blijft de werkmap intact
- **AND** geeft `/config.yaml` een 404

### Requirement: Vrijgave per versie
De releaseworkflow MUST uitsluitend geteste images voor een releasetag naar GHCR publiceren nadat herdistributie voor de exacte browserbuild aantoonbaar is toegestaan.

#### Scenario: Toestemming ontbreekt
- **WHEN** het bewijs ontbreekt of de browserbuild afwijkt van de beoordeelde versie
- **THEN** blijft de publicatiestap geblokkeerd

#### Scenario: Vrijgave geslaagd
- **WHEN** de releasetag en toestemming vaststaan en de offline containertest slaagt
- **THEN** is het geteste image onder die versie beschikbaar in GHCR
