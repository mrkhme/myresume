# resume-templates Specification

## Purpose

Een gebruiker kan lokale CV-templates inventariseren en zelfstandig bruikbare weergaven voor scherm en afdruk maken.

## Requirements

### Requirement: Beschikbare templates
`myresume templates list` MUST zonder CV per effectieve templatenaam één regel op stdout geven met naam, versie en bron, gesorteerd op naam. De bronvolgorde is werkmap, gebruikersmap en ingebouwd. Een ontbrekend lokaal `VERSION`-bestand geeft versie `-`.

#### Scenario: Lokale versie
- **WHEN** de werkmap `templates/modern/index.html` en een naastgelegen `VERSION` met tekst `2.0` bevat
- **THEN** toont de lijst voor modern alleen de werkmapversie 2.0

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
