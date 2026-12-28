# Spec Delta

## ADDED Requirements

### Requirement: Witruimte in de terminal
Wanneer stdout en stderr beide naar een terminal gaan, MUST de CLI bij zichtbare uitvoer precies één lege regel tussen opdracht en uitvoer en één vóór de volgende prompt tonen. Dit geldt ook voor hulp, versie en fouten. Actieblokken MUST één lege regel na de titel, tussen inhoudelijke groepen en vóór een eventuele tip tonen. Aansluitende scheidingen vallen samen. Bij `--quiet` of omleiding van een van beide kanalen MUST beide kanalen hun bestaande uitvoer behouden.

#### Scenario: Eerste werkmap
- **WHEN** `myresume init demo` interactief een voorbeeld maakt
- **THEN** volgen de werkmapmelding, de titel, de bestandsgegevens met werkmap en de vervolgstappen als vier alinea’s met telkens één lege regel ertussen
- **AND** staan de waarden binnen het overzicht onder elkaar en blijven opeenvolgende regels binnen elke groep bijeen

#### Scenario: Build met tip
- **WHEN** een interactieve build een tip geeft
- **THEN** vormen de instellingen en geschreven bestanden aparte groepen en staat er precies één lege regel vóór en na de tip

#### Scenario: Doorlopende uitvoer
- **WHEN** `serve --watch` start en daarna wijzigingen meldt
- **THEN** verschijnt het startoverzicht meteen met een lege regel na het laatste onderdeel en blijven opeenvolgende wijzigingsmeldingen compact

#### Scenario: Stille en omgeleide opdrachten
- **WHEN** `build -q` slaagt of een gebruiker stdout of stderr omleidt
- **THEN** blijft de stille build volledig leeg en krijgt de omgeleide opdracht op geen van beide kanalen extra witregels, symbolen of tips

### Requirement: Symbolen met tekstuele terugval
De CLI MUST bij geschikte interactieve uitvoer 🎉 voor de eerste voorbeeldbuild, ✓ voor overige succesmeldingen, ✗ voor fouten, ⚠ voor waarschuwingen en 💡 voor tips gebruiken. Elk symbool MUST de bestaande tekst aanvullen en mag hoogstens eenmaal per melding voorkomen. Bij `--no-color`, beperkte of onbekende tekenondersteuning, `--quiet` of omleiding MUST de CLI alle toegevoegde symbolen weglaten.

#### Scenario: Reguliere meldingen
- **WHEN** een geschikte terminal een eerste en daarna een herhaalde initialisatie toont
- **THEN** draagt alleen de eerste actietitel 🎉 en de tweede ✓, zonder symbolen bij de afzonderlijke bestanden of de werkmapmelding op stdout

#### Scenario: Waarschuwing en fout
- **WHEN** een geschikte terminal een waarschuwing van `doctor` of een fout bij ongeldige invoer toont
- **THEN** blijft de waarschuwing herkenbaar aan `⚠ Warning:` en de fout aan `✗ Error:`, met behoud van uitvoerkanaal en exitcode

#### Scenario: Tip met en zonder symbolen
- **WHEN** dezelfde interactieve opdracht een tip geeft in een geschikte terminal, met `--no-color` of met `TERM=dumb`
- **THEN** begint de tip respectievelijk met `💡 Tip:`, `Tip:` en `Tip:` en blijft de witruimte in alle drie gevallen gelijk
