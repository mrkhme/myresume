# pdf-resume-import Specification

## Purpose

Gebruikers kunnen een lokaal PDF-CV met tekstlaag omzetten naar YAML en zien waar de indeling een betrouwbare herkenning verhindert.

## Requirements

### Requirement: PDF-tekst in samenhang uitlezen
`myresume import cv.pdf -o nieuw.yaml` MUST offline zonder Chromium een geldig JSON Resume in YAML maken en eenduidig uitgelijnde periodes bij de juiste functie of opleiding plaatsen, ook als de PDF de tekst in een andere volgorde opslaat.

#### Scenario: Rechts uitgelijnde datums
- **WHEN** op twee pagina’s telkens twee vermeldingen staan en de PDF alle periodes per pagina achteraan opslaat
- **THEN** staan beide banen en beide opleidingen in leesvolgorde met hun eigen begin- en eventuele einddatum
- **AND** slaagt `myresume validate nieuw.yaml`

#### Scenario: Ambigue periode
- **WHEN** een periode even goed bij twee banen past en de banen zelf herkenbaar zijn
- **THEN** krijgt geen van beide banen die periode en staat deze als controlepunt met paginanummer in YAML

### Requirement: Geen stille uitval van pagina’s
Zonder OCR MUST de CLI stoppen met een foutcode zonder uitvoerbestand zodra een pagina met zichtbare inhoud geen bruikbare tekstlaag heeft. De melding MUST het paginanummer en de noodzaak van tekstherkenning vermelden zonder CV-tekst te tonen.

#### Scenario: Gedeeltelijk gescand
- **WHEN** de eerste pagina leesbare tekst heeft en de tweede alleen een scan bevat
- **THEN** vermeldt stderr dat pagina 2 tekstherkenning vereist en verschijnt geen gedeeltelijk CV

### Requirement: Ongeldige PDF weigeren
De CLI MUST een defecte, versleutelde of te grote PDF afwijzen zonder documentinhoud te loggen, externe verwijzingen te openen of bestanden te wijzigen.

#### Scenario: Wachtwoord vereist
- **WHEN** de gebruiker een versleutelde PDF importeert
- **THEN** volgt een foutcode met de oorzaak op stderr en blijft de doelmap ongewijzigd
