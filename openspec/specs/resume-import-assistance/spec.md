# resume-import-assistance Specification

## Purpose

De gebruiker kan bij twijfel een model om een controleerbaar voorstel voor de indeling van een bronpassage vragen.

## Requirements

### Requirement: Bewuste providerkeuze
Import MUST alleen met --ai en een gekozen provider onzekere passages verwerken. Een externe provider MUST bovendien --allow-remote-ai op dezelfde opdracht vereisen. Bij ontbrekende toestemming of onbekende bestemming MUST de opdracht vóór verzending falen zonder uitvoerbestand.

#### Scenario: Offline standaard
- **WHEN** een externe provider geconfigureerd is en iemand zonder --ai importeert
- **THEN** wordt geen model aangeroepen en blijft het lokale resultaat gelijk

#### Scenario: Externe verwerking
- **WHEN** iemand --ai met een externe provider kiest
- **THEN** volgt zonder --allow-remote-ai een fout en worden met toestemming uitsluitend noodzakelijke twijfelpassages met tijdelijke verwijzingen als CV-inhoud gedeeld

### Requirement: Controleerbare suggesties
Een voorstel MUST uitsluitend een bestaande passage aan een toegestaan veld koppelen binnen één controlepunt. Het MUST de brontekst behouden en de gestructureerde gegevens ongemoeid laten. Bij modeluitval of onbetrouwbare antwoorden MUST de lokale import beschikbaar blijven met een waarschuwing zonder CV-waarden, sleutels of modeltekst.

#### Scenario: Bruikbare suggestie
- **WHEN** het model een bekende passage aan education koppelt
- **THEN** vermeldt het bestaande REVIEW-commentaar de suggestie en originele passage en blijft het aantal controlepunten gelijk

#### Scenario: Onbetrouwbaar antwoord
- **WHEN** een model nieuwe feiten, opdrachten of onbekende verwijzingen teruggeeft of niet tijdig antwoordt
- **THEN** blijft het lokale resultaat intact en wordt niets uitgevoerd of naar een andere provider gestuurd
