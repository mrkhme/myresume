## ADDED Requirements

### Requirement: Markdown per tekstveld
De templatefunctie `markdown` MUST in web- en afdruktemplates een tekstveld als alinea’s, koppen, lijsten, nadruk, vet, code en absolute HTTPS-links kunnen tonen. Ze MUST invoer als tekst beschermen tegen actieve HTML, geen afbeeldingen, andere linkdoelen of scripts insluiten en geen bestanden of netwerkbronnen ophalen. Gewone veldverwijzingen MUST de oorspronkelijke tekst veilig weergeven.

#### Scenario: Optionele opmaak
- **WHEN** een template `{{markdown .basics.summary}}` naast `{{.basics.summary}}` zet voor de YAML-tekst `**Go**`
- **THEN** verschijnt eerst Go in vet en daarna letterlijk de tekst met sterretjes

#### Scenario: Onvertrouwde inhoud
- **WHEN** een gepubliceerd CV een script, een JavaScript-link, een externe afbeelding en een geldige HTTPS-link in Markdown bevat
- **THEN** levert alleen de HTTPS-link een actieve verwijzing op en kan geen script of afbeelding uit het veld laden
