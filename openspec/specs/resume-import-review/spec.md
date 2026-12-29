# resume-import-review Specification

## Purpose

Gebruikers vinden en corrigeren in de lokale YAML-editor de punten die na een CV-import nog controle vragen.

## Requirements

### Requirement: Controlepunten vinden
De editor MUST de afzonderlijke YAML-commentaarregels met het voorvoegsel `# REVIEW: ` na eventuele inspringing tellen en bij minstens één punt toetsenbordbediening bieden om naar de volgende regel met zo'n opmerking te springen.

#### Scenario: Twee punten in één CV
- **WHEN** de gebruiker YAML opent met één controleopmerking bij een functie en één aan het bestandseinde
- **THEN** toont de editor twee punten en kan de gebruiker beide regels op volgorde bereiken zonder de tekst te wijzigen
- **AND** de opmerkingen verschijnen uitsluitend in de bron en ontbreken in het HTML-voorbeeld en de PDF

#### Scenario: Gewone tekst
- **WHEN** alleen een aangehaalde waarde, een meerregelige beschrijving en een gewone opmerking het patroon midden in de tekst bevatten
- **THEN** verschijnt geen navigatie voor controlepunten

### Requirement: Handmatig afhandelen
De editor MUST de telling bijwerken op basis van de actuele geldige YAML en bewerkingen uitsluitend bij expliciet opslaan naar het geopende bestand schrijven.

#### Scenario: Eén opmerking blijft staan
- **WHEN** de gebruiker één van twee opmerkingen verwijdert en de bijbehorende functie corrigeert
- **THEN** blijft één punt bereikbaar en staat de eerdere tekst nog op schijf
- **AND** na opslaan en heropenen blijven de correctie en het resterende punt zichtbaar

#### Scenario: Tijdelijk ongeldige YAML
- **WHEN** tijdens het corrigeren een syntaxfout ontstaat
- **THEN** blijft de fout zichtbaar en kan de gebruiker niet naar verouderde posities springen
- **AND** na herstel zonder resterende punten verdwijnt de navigatie
