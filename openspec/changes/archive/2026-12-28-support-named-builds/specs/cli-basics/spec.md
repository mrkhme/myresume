## MODIFIED Requirements

### Requirement: Enthousiaste eerste start
`init` MUST aangemaakte en behouden bestanden onderscheiden. Bij een nieuw voorbeeld MUST de CLI vieren dat het eerste cv al klaar is, de gegenereerde bestanden noemen en uitleggen hoe je vanuit de doelmap verder werkt.

#### Scenario: Eerste cv zonder Chromium
- **WHEN** `init my-cv` alleen een HTML-voorbeeld maakt
- **THEN** noemt de CLI `resume-modern.html`, bewerken van `resume.yaml`, `myresume build` en `myresume serve --watch` vanuit `my-cv`, zonder een PDF te claimen

#### Scenario: Bestaande uitvoer
- **WHEN** een bestaande `resume-modern.html` bij initialisatie behouden blijft
- **THEN** noemt de CLI dit bestand als behouden en claimt hiervoor geen nieuwe build

### Requirement: Effectieve buildinstellingen
`build` MUST per geselecteerde build de eventuele buildnaam, het gebruikte configuratiebestand of de afwezigheid daarvan, de effectieve cv-bron, templatenaam en locatiecategorie, formaten, automatische keuze en uitvoermap tonen. Alleen werkelijk geschreven bestanden mogen als resultaat verschijnen.

#### Scenario: Lokale template
- **WHEN** `build ander.yaml --format html` met een lokale versie van `modern` en een bestaande PDF slaagt
- **THEN** toont de CLI `ander.yaml`, `modern` uit de werkmap en alleen HTML als resultaat, zonder installatietip
