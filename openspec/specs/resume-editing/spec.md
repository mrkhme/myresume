# resume-editing Specification

## Purpose

Gebruikers kunnen een lokaal YAML-CV bewerken en het resultaat direct bekijken. Dezelfde executable blijft bruikbaar op systemen zonder desktop.

## Requirements

### Requirement: Lokaal editorvenster
`myresume edit [bestand]` MUST offline één eigen venster openen met YAML met syntaxiskleuren naast het HTML-voorbeeld. De editor MUST in dezelfde executable zitten en zonder externe browser, HTTP-server of aparte editorinstallatie werken.

#### Scenario: Bron kiezen
- **WHEN** iemand op een geschikte desktop `edit` start
- **THEN** opent de effectieve standaardbron als die YAML bevat
- **AND** bij `edit resumes/dev.yaml` opent uitsluitend het opgegeven bestand ten opzichte van de aanroepmap

### Requirement: CLI zonder desktop
De bestaande CLI-opdrachten MUST zonder grafische sessie of geïnstalleerde WebView blijven werken. Alleen het starten van het editorvenster mag die voorzieningen vereisen.

#### Scenario: Grafische ondersteuning ontbreekt
- **WHEN** de WebView ontbreekt of er geen grafische sessie is
- **THEN** werken hulp, versie, validatie en HTML-build met hun gebruikelijke invoer
- **AND** voor een geldig CV stopt `edit` met een niet-nulcode en één begrijpelijke fout op stderr zonder download of bestandswijziging

### Requirement: Live voorbeeld
Bij typen MUST de editor de huidige tekst automatisch valideren en bij geldige invoer het HTML-voorbeeld vernieuwen zonder opslaan of PDF-generatie. De voorbeeldinhoud MUST geen toegang krijgen tot editoracties of externe netwerkbronnen.

#### Scenario: Fout herstellen
- **WHEN** de gebruiker geldige YAML tijdelijk ongeldig maakt
- **THEN** blijft het laatste geldige voorbeeld staan met een foutmelding en waar beschikbaar de regel of het veld
- **AND** na herstel verschijnt het actuele voorbeeld en verdwijnt de fout

### Requirement: Bewust opslaan
De editor MUST uitsluitend op expliciet verzoek de bewerkte YAML-tekst inclusief commentaar in het geopende bestand opslaan en waarschuwen voor verlies van onopgeslagen werk.

#### Scenario: Opslaan zonder conflict
- **WHEN** de gebruiker Opslaan kiest en het bronbestand ongewijzigd is
- **THEN** bevat het bestand de bewerkte tekst en verdwijnt de aanduiding voor onopgeslagen werk

#### Scenario: Externe wijziging
- **WHEN** het bestand sinds openen of de laatste opslag extern is gewijzigd
- **THEN** weigert de editor overschrijven en blijven de lokale bewerkingen beschikbaar

### Requirement: PDF op aanvraag
De editor MUST uitsluitend via de PDF-knop een PDF van de actuele geldige invoer maken zonder de YAML op te slaan.

#### Scenario: Afzonderlijke export
- **WHEN** de gebruiker een geldig CV opslaat en daarna met beschikbare renderer op de PDF-knop drukt
- **THEN** start de PDF-renderer alleen voor de knopactie en ontvangt de gebruiker één PDF

#### Scenario: Renderer ontbreekt
- **WHEN** iemand zonder geïnstalleerde renderer op de PDF-knop drukt
- **THEN** noemt de editor `myresume setup` en blijven bewerken, opslaan en het HTML-voorbeeld beschikbaar
