# Spec Delta

## MODIFIED Requirements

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

## ADDED Requirements

### Requirement: Werkmap als geheel controleren
`validate --all` MUST de effectieve standaardbron, alle publicatiebronnen en recursief gewone .yaml-, .yml- en .json-bestanden onder resumes/ naast de configuratie controleren. De scan MUST hoofdletterongevoelig op extensie selecteren, symlinks overslaan en een ontbrekende variantenmap toestaan. De CLI MUST elk opgeschoond absoluut pad eenmaal controleren in gesorteerde volgorde.

#### Scenario: Overlappende bronnen
- **WHEN** een publicatie naar een gevonden variant verwijst en een tweede naar een bestand buiten de werkmap
- **THEN** verschijnen beide bij succes eenmaal met de schemaversie, tenzij de gebruiker stille uitvoer kiest

#### Scenario: Meerdere fouten
- **WHEN** de standaardbron ontbreekt en een variant ongeldig is
- **THEN** meldt stderr beide fouten zonder persoonlijke waarden, blijft stdout leeg en is de afsluitcode ongelijk aan nul
