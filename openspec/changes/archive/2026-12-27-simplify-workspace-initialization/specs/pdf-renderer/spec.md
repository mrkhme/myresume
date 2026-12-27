# Spec Delta

## MODIFIED Requirements

### Requirement: Expliciete installatie
Uitsluitend bij `myresume setup` of `myresume init <map> --setup` MUST de CLI de vastgelegde renderer voor het platform indien nodig downloaden. De opdracht MUST de integriteit controleren en de renderer in de gebruikersmap buiten de werkmap installeren. Een intacte installatie MUST zonder netwerk opnieuw bruikbaar zijn.

#### Scenario: Eerste en tweede installatie
- **WHEN** iemand tweemaal `setup` uitvoert bij een schone gebruikersmap en de tweede keer offline is
- **THEN** slagen beide opdrachten met één download en blijft de CV-werkmap ongewijzigd

#### Scenario: Afwijkende inhoud
- **WHEN** de download niet overeenkomt met de vastgelegde controlesom
- **THEN** mislukt de opdracht zonder de download te activeren

#### Scenario: Installatie tijdens initialisatie
- **WHEN** iemand na een geslaagde `setup` offline `init demo --setup` uitvoert
- **THEN** gebruikt de CLI de bestaande installatie zonder download voor de voorbeeldbuild

#### Scenario: Installatie mislukt
- **WHEN** de vereiste installatie bij `init demo --setup` mislukt
- **THEN** stopt de opdracht met een foutcode vóór het aanmaken van startbestanden en meldt stderr de oorzaak
