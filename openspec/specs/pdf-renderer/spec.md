# pdf-renderer Specification

## Purpose

De gebruiker installeert een gecontroleerde browser en maakt daarna lokale PDF-bestanden zonder netwerk of handmatige browserkeuze.

## Requirements

### Requirement: Expliciete installatie
Alleen `myresume setup` MUST de vastgelegde renderer voor het platform kunnen downloaden. De opdracht MUST de integriteit controleren en de renderer in de gebruikersmap buiten de werkmap installeren. Een intacte installatie MUST zonder netwerk opnieuw bruikbaar zijn.

#### Scenario: Eerste en tweede installatie
- **WHEN** iemand tweemaal `setup` uitvoert bij een schone gebruikersmap en de tweede keer offline is
- **THEN** slagen beide opdrachten met één download en blijft de CV-werkmap ongewijzigd

#### Scenario: Afwijkende inhoud
- **WHEN** de download niet overeenkomt met de vastgelegde controlesom
- **THEN** mislukt de opdracht zonder de download te activeren

### Requirement: Lokale PDF
De renderer MUST zelfstandig opgemaakte HTML lokaal naar PDF omzetten, zonder download van software. Bij een ontbrekende of beschadigde installatie MUST de aanroeper een fout met `myresume setup` krijgen.

#### Scenario: Offline
- **WHEN** de geïnstalleerde renderer een lokaal CV omzet zonder netwerk
- **THEN** levert hij PDF-gegevens op zonder zichtbare browserkoppen of bestandslocatie

#### Scenario: Geen installatie
- **WHEN** een aanroeper een PDF probeert te maken zonder renderer
- **THEN** volgt de installatie-instructie en blijft de gebruikersmap ongewijzigd
