# Spec Delta

## ADDED Requirements

### Requirement: Slug als publicatiepad
Een expliciete publicatie MUST precies één van de velden `slug` en `path` bevatten. Beide MUST dezelfde bestaande regels voor het volledige URL-pad volgen. Nieuwe configuraties met expliciete publicaties MUST `slug` gebruiken. Laden MUST bestaande configuraties ongemoeid laten.

#### Scenario: Nieuwe werkmap
- **WHEN** `myresume init .` een lokale configuratie met een homepage maakt
- **THEN** bevat de publicatie `slug: /` en geen `path`

#### Scenario: Bestaand adres
- **WHEN** een gebruiker `path: /team/dev` vervangt door `slug: /team/dev`
- **THEN** blijven het CV en de ingeschakelde download bereikbaar op dezelfde adressen `/team/dev` en `/team/dev/download`

#### Scenario: Dubbele of ontbrekende keuze
- **WHEN** de eerste publicatie beide velden of geen van beide bevat
- **THEN** noemt de fout het configuratiebestand en `publications[0]` met respectievelijk beide veldnamen of het ontbrekende veld `slug`

#### Scenario: Ongeldige slug
- **WHEN** de eerste publicatie `slug: developer` zonder voorloopslash bevat
- **THEN** wijst de configuratielezer `publications[0].slug` af
