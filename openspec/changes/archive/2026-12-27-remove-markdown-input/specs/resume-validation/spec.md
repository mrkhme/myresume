## MODIFIED Requirements

### Requirement: Eén eenduidig document
De lezer MUST uitsluitend één JSON-object uit een bestand met extensie `.json`, `.yaml` of `.yml` accepteren. Dit geldt ook voor geconfigureerde bronnen bij validate, build, site en serve. Dubbele sleutels, niet-tekstuele YAML-sleutels en extra documenten MUST een fout opleveren.

#### Scenario: Gelijkwaardige bestanden
- **WHEN** dezelfde gegevens als JSON en als YAML worden ingelezen
- **THEN** blijven veldnamen, tekstwaarden, getallen, booleans, null en de volgorde van lijsten gelijk

#### Scenario: Dubbelzinnig document
- **WHEN** een sleutel tweemaal voorkomt, twee JSON-objecten op elkaar volgen of een tweede YAML-document begint
- **THEN** wijst de CLI het bestand af zonder een deel als geldig resultaat te gebruiken

#### Scenario: Onleesbare invoer
- **WHEN** het opgegeven bestand ontbreekt, leeg is, een map is of een onbekende extensie heeft
- **THEN** vermeldt de fout het pad en de oorzaak zonder terug te vallen op een andere bron

#### Scenario: Markdown als CV-bron
- **WHEN** iemand een bestand met extensie .md of .MD als CV opgeeft, met of zonder YAML-kop
- **THEN** weigert de lezer de bron met het pad en de toegestane extensies, zonder veldwaarden te tonen

#### Scenario: Werkmap controleren
- **WHEN** een .md-bestand onder resumes/ ligt
- **THEN** slaat de mapscan van validate --all dit over
- **AND** als hetzelfde bestand expliciet als standaardbron of publicatiebron is ingesteld, meldt validate --all wel een fout

## REMOVED Requirements

### Requirement: Zelfstandig Markdown-bestand
**Reason**: Een volledige Markdown-tekst in één profielveld bewaart de CV-structuur onvoldoende.
**Migration**: Neem de velden uit de YAML-kop over in een YAML-bestand, zet de hoofdtekst in basics.summary en pas de bronpaden aan.
