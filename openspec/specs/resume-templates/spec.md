# resume-templates Specification

## Purpose

Een gebruiker kan lokale CV-templates inventariseren en zelfstandig bruikbare weergaven voor scherm en afdruk maken.

## Requirements

### Requirement: Beschikbare templates
`myresume template list` MUST zonder CV per effectieve templatenaam één regel op stdout geven met naam, versie en bron, gesorteerd op naam. De bronvolgorde is werkmap, gebruikersmap en ingebouwd. Een ontbrekend lokaal `VERSION`-bestand geeft versie `-`.

#### Scenario: Lokale versie
- **WHEN** de werkmap `templates/modern/index.html` en een naastgelegen `VERSION` met tekst `2.0` bevat
- **THEN** toont de lijst voor modern alleen de werkmapversie 2.0

#### Scenario: Oude opdracht
- **WHEN** de gebruiker `myresume templates list` uitvoert
- **THEN** meldt de CLI een onbekende opdracht en eindigt met een foutcode

### Requirement: Afdruk kiezen
Voor PDF MUST de gekozen templatemap bij aanwezigheid `print.html` gebruiken en anders de webweergave. Een build van alleen HTML MUST een defect afdruktemplate negeren.

#### Scenario: Eigen afdruk
- **WHEN** het werkmaptemplate een aparte afdruk bevat
- **THEN** gebruikt de afdruk het eigen bestand en blijft de webweergave gebaseerd op `index.html`

#### Scenario: Geen afdrukbestand
- **WHEN** het gekozen template alleen een webweergave bevat
- **THEN** gebruikt de afdruk dezelfde HTML inclusief printstijlen

### Requirement: Lokale bronnen insluiten
De templatefuncties `image`, `asset` en `style` MUST lokale rasterafbeeldingen en zelfstandige stylesheets invoegen zonder netwerktoegang. Relatieve CV-afbeeldingen beginnen bij het CV, templatebestanden bij het template. Het ingebouwde template MUST externe profielfoto's overslaan.

#### Scenario: Gelijke bestandsnamen
- **WHEN** een template `image` en `asset` gebruikt voor verschillende PNG-bestanden met dezelfde relatieve naam
- **THEN** bevat het resultaat de foto uit de CV-map en de afbeelding uit de templatemap

### Requirement: Markdown per tekstveld
De templatefunctie `markdown` MUST in web- en afdruktemplates een tekstveld als alinea’s, koppen, lijsten, nadruk, vet, code en absolute HTTPS-links kunnen tonen. Ze MUST invoer als tekst beschermen tegen actieve HTML, geen afbeeldingen, andere linkdoelen of scripts insluiten en geen bestanden of netwerkbronnen ophalen. Gewone veldverwijzingen MUST de oorspronkelijke tekst veilig weergeven.

#### Scenario: Optionele opmaak
- **WHEN** een template `{{markdown .basics.summary}}` naast `{{.basics.summary}}` zet voor de YAML-tekst `**Go**`
- **THEN** verschijnt eerst Go in vet en daarna letterlijk de tekst met sterretjes

#### Scenario: Onvertrouwde inhoud
- **WHEN** een gepubliceerd CV een script, een JavaScript-link, een externe afbeelding en een geldige HTTPS-link in Markdown bevat
- **THEN** levert alleen de HTTPS-link een actieve verwijzing op en kan geen script of afbeelding uit het veld laden

### Requirement: Lokale template aanmaken
`myresume template init <naam>` MUST zonder CV een minimale bruikbare template in `templates.directory` aanmaken met een aparte `style.css`, zonder `print.html` of wijzigingen aan de configuratie. De opdracht MUST precies één geldige templatenaam vereisen en een bestaand doel ongemoeid laten.

#### Scenario: Standaard met bouwblokken
- **WHEN** de gebruiker `myresume template init zakelijk` uitvoert met de standaardinstellingen
- **THEN** bevat `templates/zakelijk/` een `index.html`, een `style.css` en in `components/` de gebruikte bestanden `header.html`, `summary.html`, `work.html`, `education.html` en `skills.html`
- **AND** de template is direct te kiezen met `--template zakelijk`

#### Scenario: Alle HTML in één bestand
- **WHEN** de gebruiker `myresume template init brief --flat` uitvoert met `templates.directory` ingesteld op `ontwerpen`
- **THEN** bevat `ontwerpen/brief/` uitsluitend `index.html` en `style.css`
- **AND** hetzelfde CV heeft dezelfde inhoud en vormgeving als bij de standaardvariant

#### Scenario: Ongeldig of bestaand doel
- **WHEN** een naam ontbreekt, meerdere namen zijn opgegeven, de naam een pad is of het doel al bestaat
- **THEN** stopt de opdracht met een foutcode zonder bestanden aan te maken of te wijzigen

### Requirement: Herbruikbare bouwblokken
De renderer MUST definities uit `components/*.html` van de gekozen template automatisch beschikbaar maken voor `index.html` en een eventuele `print.html`. Templates zonder componentenmap MUST blijven werken.

#### Scenario: Gedeelde kop
- **WHEN** beide weergaven `{{template "header" .}}` aanroepen en `components/header.html` de definitie levert
- **THEN** tonen beide de kop met de gegevens van het gekozen CV

#### Scenario: Gewijzigd bouwblok
- **WHEN** met `serve --watch` een bouwblok van één van twee onafhankelijke templates wijzigt
- **THEN** vernieuwt alleen de betrokken publicatie en vervalt alleen haar PDF-cache
