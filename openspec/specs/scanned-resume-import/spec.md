# scanned-resume-import Specification

## Purpose

Gebruikers kunnen gedrukte Nederlandse en Engelse CV’s uit PDF-scans lokaal in een controleerbaar YAML-document opnemen.

## Requirements

### Requirement: OCR per pagina inschakelen
De CLI MUST uitsluitend bij PDF-import met `--ocr` lokaal tekstherkenning starten voor inhoudelijke pagina’s zonder bruikbare tekstlaag. De uitvoer MUST de oorspronkelijke paginavolgorde volgen en bestaande tekst maar één keer opnemen.

#### Scenario: Tekst en scan
- **WHEN** de gebruiker met `--ocr` een PDF met een tekstpagina, een gescande pagina en een lege pagina importeert
- **THEN** wordt alleen de tweede pagina met OCR verwerkt en bevat het gevalideerde YAML-CV de gegevens van beide inhoudelijke pagina’s in volgorde

#### Scenario: Geen scans
- **WHEN** de gebruiker een leesbare tekst-PDF met `--ocr` importeert zonder geïnstalleerde OCR-software
- **THEN** slaagt de gewone tekstimport zonder externe OCR-processen of downloads

#### Scenario: Verkeerde bron
- **WHEN** de gebruiker `--ocr` bij een Word-document opgeeft
- **THEN** volgt een foutcode zonder uitvoerbestand en meldt de CLI dat OCR een PDF vereist

### Requirement: Herkende gegevens controleren
De CLI MUST per verwerkte scanpagina een controlepunt met paginanummer opnemen en twijfelachtige tekst bewaren zonder die als zeker veld over te nemen.

#### Scenario: Onzeker jaartal
- **WHEN** de scan een betrouwbaar herkende werkgever en een onduidelijk beginjaar bevat
- **THEN** blijft de werkgever behouden en staat het twijfelachtige jaar als controlepunt in de YAML zonder ingevulde begindatum

### Requirement: Mislukte OCR afhandelen
Bij falende tekstherkenning op een vereiste pagina MUST de CLI zonder netwerkverkeer, gedeeltelijke uitvoer of gelekte CV-tekst stoppen met een foutcode en een gerichte melding.

#### Scenario: Taalgegevens ontbreken
- **WHEN** een gescande pagina OCR vereist en de Nederlandse taalgegevens ontbreken
- **THEN** vermeldt stderr de ontbrekende taalgegevens en hoe ze lokaal beschikbaar te maken

#### Scenario: Tweede pagina onleesbaar
- **WHEN** de eerste pagina is verwerkt maar herkenning op pagina 2 geen bruikbare tekst oplevert
- **THEN** meldt de CLI pagina 2 en blijft het doel ongewijzigd
