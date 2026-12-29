# Spec Delta

## MODIFIED Requirements

### Requirement: Server en downloadadres
`serve` MUST na succesvol luisteren adres, configuratie, aantal publicaties, paden, templates, verloopstatus, cache, bewaking en PDF-status tonen. Bij beschikbare downloads MUST de status uitleggen dat de gebruiker `/download` aan het publicatiepad toevoegt. De CLI MUST alleen downloadadressen tonen voor actieve publicaties met ingeschakelde downloads en beschikbaar Chromium. De controle MUST zonder PDF-generatie werken.

#### Scenario: Homepage en eigen pad
- **WHEN** Chromium aanwezig is en `/` en `/developer` actief zijn met downloads ingeschakeld
- **THEN** vermeldt de status generatie op aanvraag met `/download` en `/developer/download`, ook zonder tips

#### Scenario: Geen renderer
- **WHEN** een actieve publicatie met ingeschakelde downloads zonder Chromium wordt aangeboden
- **THEN** meldt de CLI dat PDF ontbreekt en noemt `myresume setup` terwijl HTML beschikbaar blijft

#### Scenario: Geen actieve publicaties
- **WHEN** de lijst leeg is of alle publicaties verlopen zijn
- **THEN** meldt de CLI dat geen publicaties actief zijn en belooft geen downloads

#### Scenario: Gemengde instellingen
- **WHEN** Chromium aanwezig is en van de actieve publicaties `/a` en `/b` alleen de tweede downloads toestaat
- **THEN** toont de status alleen `/b/download` als downloadadres en meldt bij `/a` dat downloads uitstaan

#### Scenario: Bewust uitgeschakeld
- **WHEN** alle actieve publicaties downloads uitschakelen en Chromium ontbreekt
- **THEN** meldt de status dat downloads uitstaan zonder installatieadvies
