# Spec Delta

## MODIFIED Requirements

### Requirement: Eén bron kiezen
`myresume validate [bestand]` zonder `--all` MUST precies één bron controleren volgens de pad- en voorrangsregels van de werkmap. De opdracht MUST bij een expliciet CV geen standaard-CV vereisen.

#### Scenario: Nieuwe werkmap
- **WHEN** de gebruiker na `myresume init .` in een nieuwe map met of zonder de gegenereerde `config.yaml` `myresume validate` uitvoert
- **THEN** slaagt validatie van `resume.yaml`

#### Scenario: Andere configuratie
- **WHEN** `myresume validate -c cv/config.yaml` een configuratie met `resume.default` ingesteld op `resumes/dev.yaml` gebruikt
- **THEN** controleert de CLI `cv/resumes/dev.yaml` ten opzichte van de aanroepmap

#### Scenario: Expliciet CV
- **WHEN** de gebruiker `myresume validate ander.json` uitvoert terwijl de standaardbron ontbreekt of de werkmapconfiguratie ongeldig is
- **THEN** valideert de CLI alleen `ander.json` uit de aanroepmap

#### Scenario: Te veel bronnen
- **WHEN** de gebruiker twee bestanden of een bestand samen met `--all` opgeeft
- **THEN** meldt de CLI ongeldige invoer en verwerkt geen CV
