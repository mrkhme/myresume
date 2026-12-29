# Spec Delta

## ADDED Requirements

### Requirement: Twee ingebouwde teksttemplates
`template list` MUST de ingebouwde templates `unicode` en `ascii` als type `txt` tonen volgens de bestaande selectievolgorde. Dit zijn vaste weergaven zonder bewerkbaar bronbestand. De CLI MUST een poging ze via `template init --from` te kopiëren afwijzen zonder schrijfacties.

#### Scenario: Lokale naam
- **WHEN** de werkmap een eigen `unicode/index.html` bevat
- **THEN** toont en gebruikt de CLI de lokale HTML-template en geeft een aanvraag voor TXT een formaatfout zonder terugval

#### Scenario: Vaste weergave kopiëren
- **WHEN** iemand `template init nieuw --from ascii` uitvoert
- **THEN** legt de CLI uit dat deze vaste weergave geen kopieerbare bron heeft en blijft de doelmap afwezig

### Requirement: Leesbaar tekst-CV
Beide teksttemplates MUST dezelfde CV-inhoud als UTF-8 met maximaal 80 zichtbare kolommen per regel leveren. Tabellen, koppen en lijsten MUST uitgelijnd blijven bij regelomloop. De variant `unicode` gebruikt Unicode-kaders, `ascii` uitsluitend ASCII voor de opmaak. Behoud de bronvolgorde binnen gevulde CV-secties. Laat lege secties, afbeeldingen, metadata, extra velden en terminalbesturingscodes weg.

#### Scenario: Vaardigheden en ervaring
- **WHEN** een CV meerdere vaardigheden en werkervaring met lange hoogtepunten bevat
- **THEN** staan categorieën en vaardigheden in uitgelijnde tabelkolommen en beginnen vervolgregels onder de tekst van het lijstitem
- **AND** gebruiken de kaders respectievelijk `┌─┐│└┘` en `+-|`

#### Scenario: Tekens en lange waarden
- **WHEN** een CV ‘Zoë’, samengestelde accenten, brede tekens en een lange URL bevat
- **THEN** blijven namen en volledige URL leesbaar, worden tekens niet halverwege afgebroken en blijven de rechterranden uitgelijnd

#### Scenario: Alleen zichtbare CV-inhoud
- **WHEN** een profiel Markdown-nadruk, een tekstlink, lege opleidingen en een extra intern veld bevat
- **THEN** verschijnt de profieltekst zonder opmaakmarkeringen met leesbaar linkdoel en ontbreken de lege kop en de interne waarde
