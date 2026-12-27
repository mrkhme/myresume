## MODIFIED Requirements

### Requirement: Eén eenduidig document
De lezer MUST één JSON-object uit een bestand met extensie `.json`, `.yaml` of `.yml` accepteren en ook `.md` omzetten naar één JSON-object. Dubbele sleutels, niet-tekstuele YAML-sleutels en extra documenten MUST een fout opleveren.

#### Scenario: Gelijkwaardige bestanden
- **WHEN** dezelfde gegevens als JSON en als YAML worden ingelezen
- **THEN** blijven veldnamen, tekstwaarden, getallen, booleans, null en de volgorde van lijsten gelijk

#### Scenario: Dubbelzinnig document
- **WHEN** een sleutel tweemaal voorkomt, twee JSON-objecten op elkaar volgen of een tweede YAML-document begint
- **THEN** wijst de CLI het bestand af zonder een deel als geldig resultaat te gebruiken

#### Scenario: Onleesbare invoer
- **WHEN** het opgegeven bestand ontbreekt, leeg is, een map is of een onbekende extensie heeft
- **THEN** vermeldt de fout het pad en de oorzaak zonder terug te vallen op een andere bron

## ADDED Requirements

### Requirement: Zelfstandig Markdown-bestand
Een UTF-8-bestand met extensie `.md` MUST een niet-lege Markdown-hoofdtekst bevatten die als oorspronkelijke tekst in `basics.summary` komt. Een optionele YAML-kop tussen twee eigen regels `---` vanaf de eerste regel MUST één CV-object leveren zonder een eigen `basics.summary`. De CLI MUST het samengestelde document volledig offline valideren.

#### Scenario: Alleen hoofdtekst
- **WHEN** iemand `validate cv.md` uitvoert met alleen `**Ontwikkelaar**` als inhoud
- **THEN** slaagt validatie en blijven beide paren sterretjes aanwezig in de profieltekst

#### Scenario: Gestructureerde velden
- **WHEN** de kop een naam, werkervaring en toegestane extra velden bevat
- **THEN** blijven die gegevens bij het toevoegen van de hoofdtekst op hun eigen plaats en leveren ongeldige veldtypen een fout met veldpad op

#### Scenario: Geen stil verlies van gegevens
- **WHEN** de kop onafgesloten is, dubbele sleutels bevat, een niet-object als `basics` bevat of zelf `basics.summary` opgeeft, of de hoofdtekst ontbreekt
- **THEN** stopt de opdracht met een fout die het pad en de oorzaak noemt zonder veldwaarden te tonen
