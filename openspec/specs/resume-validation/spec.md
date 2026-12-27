# resume-validation Specification

## Purpose

Een gebruiker kan één lokaal CV controleren op JSON Resume-compatibiliteit zonder gegevens te wijzigen of te versturen.

## Requirements

### Requirement: Eén bron kiezen
`myresume validate [bestand]` zonder `--all` MUST precies één bron controleren volgens de pad- en voorrangsregels van de werkmap. De opdracht MUST bij een expliciet CV geen standaard-CV vereisen.

#### Scenario: Nieuwe werkmap
- **WHEN** de gebruiker na `myresume init .` of `myresume init . --example` in een nieuwe map `myresume validate` uitvoert
- **THEN** slaagt validatie van het aangemaakte masterbestand

#### Scenario: Andere configuratie
- **WHEN** `myresume validate -c cv/config.yaml` een configuratie met `resume.default` ingesteld op `resumes/dev.yaml` gebruikt
- **THEN** controleert de CLI `cv/resumes/dev.yaml` ten opzichte van de aanroepmap

#### Scenario: Expliciet CV
- **WHEN** de gebruiker `myresume validate ander.json` uitvoert terwijl de standaardbron ontbreekt of de werkmapconfiguratie ongeldig is
- **THEN** valideert de CLI alleen `ander.json` uit de aanroepmap

#### Scenario: Te veel bronnen
- **WHEN** de gebruiker twee bestanden of een bestand samen met `--all` opgeeft
- **THEN** meldt de CLI ongeldige invoer en verwerkt geen CV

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

### Requirement: Offline valideren zonder wijzigingen
De CLI MUST het volledige document toetsen aan JSON Resume 1.11.0 inclusief formaatcontroles. De CLI MUST toegestane extensies behouden en geen bestanden wijzigen, gegevens corrigeren of netwerkverzoeken uitvoeren.

#### Scenario: Vrije velden
- **WHEN** een geldig CV gegevens onder `custom` en een extra veld bij een werkervaring bevat
- **THEN** slaagt de controle en blijven beide gegevens beschikbaar op hun oorspronkelijke plaats

#### Scenario: Schema blijft lokaal
- **WHEN** een geldig CV een externe schemaverwijzing als toegestane extra eigenschap bevat en de gebruiker offline werkt zonder setup
- **THEN** gebruikt de CLI uitsluitend het meegeleverde schema en blijft de werkmap ongewijzigd

### Requirement: Bruikbare terugkoppeling
De CLI MUST bij succes code 0 en een korte bevestiging met bestandsnaam en schemaversie op stdout geven. Bij fouten MUST de CLI met een niet-nulcode stoppen, stdout leeg laten en de oorzaak op stderr melden zonder persoonlijke veldwaarden te tonen.

#### Scenario: Twee ongeldige velden
- **WHEN** een CV een getal voor `skills[0].level` en een profiel-URL zonder schema bevat
- **THEN** noemt de melding het bestand en zowel `skills[0].level` als `basics.profiles[0].url` met de verwachte typen of formaten

#### Scenario: Syntaxfout
- **WHEN** het bestand ongeldige JSON of YAML bevat
- **THEN** noemt stderr de bestandsnaam en, indien beschikbaar, regel of positie zonder de invoerregel over te nemen

#### Scenario: Stille controle
- **WHEN** de gebruiker `validate --quiet` uitvoert
- **THEN** blijft de succesbevestiging achterwege en blijven eventuele fouten zichtbaar

### Requirement: Werkmap als geheel controleren
`validate --all` MUST de effectieve standaardbron, alle publicatiebronnen en recursief gewone .yaml-, .yml- en .json-bestanden onder resumes/ naast de configuratie controleren. De scan MUST hoofdletterongevoelig op extensie selecteren, symlinks overslaan en een ontbrekende variantenmap toestaan. De CLI MUST elk opgeschoond absoluut pad eenmaal controleren in gesorteerde volgorde.

#### Scenario: Overlappende bronnen
- **WHEN** een publicatie naar een gevonden variant verwijst en een tweede naar een bestand buiten de werkmap
- **THEN** verschijnen beide bij succes eenmaal met de schemaversie, tenzij de gebruiker stille uitvoer kiest

#### Scenario: Meerdere fouten
- **WHEN** de standaardbron ontbreekt en een variant ongeldig is
- **THEN** meldt stderr beide fouten zonder persoonlijke waarden, blijft stdout leeg en is de afsluitcode ongelijk aan nul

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
