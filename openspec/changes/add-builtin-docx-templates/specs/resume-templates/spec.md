# Spec Delta

## ADDED Requirements

### Requirement: Twee ingebouwde Word-templates
MyResume MUST offline `modern-docx` en `classic-docx` aanbieden als zelfstandige, kopieerbare DOCX-templates. Modern MUST de naam links uitlijnen en koppen een kleuraccent geven. Classic MUST één kolom met een gecentreerde naam en zwart-witte koppen gebruiken. Beide ontwerpen MUST bewerkbare tekst, koppen en opsommingen in leesvolgorde opleveren.

#### Scenario: Beschikbaar zonder eigen template
- **WHEN** iemand zonder lokale overschrijvingen `myresume template list` uitvoert
- **THEN** verschijnen `classic-docx` en `modern-docx` elk eenmaal met type `docx`, versie en bron `builtin`

#### Scenario: Standaard geen Word-uitvoer
- **WHEN** iemand een nieuwe werkmap initialiseert
- **THEN** bevat de configuratie een uitgecommentarieerde build `word` met template `modern-docx` en `formats: [docx]` en ontstaat geen Word-bestand
- **AND** na activering levert `myresume build --name word` voor `resume.yaml` alleen `resume-modern-docx.docx` op

#### Scenario: Twee ontwerpen voor één bron
- **WHEN** een gebruiker voor `resume.yaml` beide ontwerpen kiest in afzonderlijke builds zonder `filename`
- **THEN** ontstaan `resume-modern-docx.docx` en `resume-classic-docx.docx` met de respectieve opmaak zonder dat Word of Chromium geïnstalleerd hoeft te zijn

#### Scenario: Eigen opmaak op basis van een ingebouwde template
- **WHEN** iemand `myresume template init zakelijk --from classic-docx` uitvoert
- **THEN** bevat `templates/zakelijk/index.docx` de Classic-opmaak en originele placeholders zonder ingevulde CV-gegevens
- **AND** een wijziging van een kopstijl in die kopie werkt door in een build met `zakelijk` en laat de ingebouwde template intact

### Requirement: Inhoud van de ingebouwde Word-documenten
Beide templates MUST dezelfde expliciet gekozen velden gebruiken, waaronder naam, functietitel, contactgegevens, profiel, werkervaring met hoogtepunten, opleidingen, vaardigheden en talen. Ze MUST de bronvolgorde binnen secties respecteren, lege secties weglaten en onbekende velden buiten het hele document houden.

#### Scenario: Lange werkervaring
- **WHEN** een CV met meerdere pagina’s werkervaring en meerdere hoogtepunten per functie wordt gegenereerd
- **THEN** staan de functies in bronvolgorde met hun eigen opsommingen, blijft een kop bij de eerste bijbehorende alinea en loopt tekst zonder afkapping door op de volgende pagina

#### Scenario: Ontbrekende en privévelden
- **WHEN** een CV geen talen bevat en een unieke privénote onder `custom` heeft
- **THEN** ontbreken de taalkop en oningevulde placeholders en bevat geen onderdeel van een van beide DOCX-bestanden de privénote
