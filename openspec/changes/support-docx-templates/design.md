# Design

## Context

`render.List` en `Snapshot.lookup` delen `entryPoint`. `render.Info` bevat de gegevens voor `template list`. `InitFrom` kiest rechtstreeks uit de ingebouwde bronnen. De huidige renderer verwacht tekst en onderzoekt componenten vóór het renderen. De proef in `tools/docx` controleert de XML van een zelf gemaakt pakket. De controle in Word uit `docs/DOCX.md` staat nog open.

## Goals / Non-Goals

Houd de Word-template bewerkbaar en laat alleen de gekozen velden in het document verschijnen. Ondersteun de hoofdtekst en alinea’s in tabelcellen. Kop- en voetteksten blijven statisch. Volledige Go-programmeerbaarheid, dynamische afbeeldingen, verwerking van Word-velden en een nieuwe CLI-opdracht voor templategegevens vallen buiten dit ontwerp.

## Decisions

1. **Eén hoofdbestand.** Neem `index.docx` op in dezelfde detectie en afhankelijkheden als HTML en Markdown. Lees de minimale starter en ingebouwde bronnen als bytes. Gebruik de bestaande doelcontroles van `Init` en `InitFrom`, sla de componentenstap over en accepteer `--flat` zonder effect. Test de kopieerroute met een testbron tot er ingebouwde ontwerpen zijn.
2. **Dezelfde buildroute.** Voer eerst `support-named-builds` uit. Controleer het paar template en formaat bij elke geselecteerde build en bij `doctor`. Verwerk DOCX in `PrepareBuild` vóór het zoeken naar componenten. Geef de gegenereerde bytes aan de bestaande voorbereiding en schrijf pas na succesvolle voorbereiding van alle resultaten. Bewaak de HTML-eis van publicaties. De automatische keuze blijft HTML en eventueel PDF.
3. **Word-structuur behouden.** Gebruik de ZIP- en XML-ondersteuning uit de Go-standaardbibliotheek zoals in de proef. Volg de interne relatie naar het hoofddocument. Verwerk tekst per alinea met behoud van de koppeling naar oorspronkelijke tekstfragmenten. Vervang een gesplitst veld op de plek van het eerste fragment. Bewaar omringende tekst, namespaces, stijlen en lokale media. Schrijf XML-veilige tekst met expliciete regeleinden en behoud van spaties. Een globale vervanging op de ruwe XML zou gesplitste velden missen en opmaak beschadigen.
4. **Beperkte Go-syntaxis.** Accepteer alleen veldpaden, de huidige waarde `{{.}}` voor scalairen en de afgesproken blokken. Koppel de grenzen per container vóór uitvoering. `if` bewaart de context, `with` kiest de gevulde waarde, `range` doorloopt de lijst in bronvolgorde. Herhaal complete elementen met hun opmaak. Weiger verkeerd geneste grenzen, niet-ondersteunde expressies en het rechtstreeks afdrukken van objecten of lijsten. Zo kan een brede verwijzing niet per ongeluk alle privévelden tonen.
5. **Begrensde invoer en uitvoer.** Begrens de bron bij het lezen, het aantal ZIP-onderdelen, de werkelijk gelezen gedecomprimeerde bytes, XML-diepte en de totale omvang en het aantal stappen van herhalingen. Leg de grenzen vast in tests en documentatie. Controleer pakketnamen, inhoudstypen, relaties en XML zonder uitpakken naar schijf. Weiger onveilige of externe verwijzingen, macro’s en actieve inhoud. Meld onderdeel en positie zonder invoertekst. Controleer het opgebouwde pakket vóór overdracht aan de schrijver.

## Risks / Trade-offs

- Word kan dezelfde tekst na opslaan anders verdelen → test door Word opgeslagen documenten en controleer ook heropening na bewerken.
- Externe relaties omvatten ook gewone hyperlinks → documenteer dat sjablonen statische tekst voor externe adressen gebruiken en vermeld dat auteurs eigen metadata en opmerkingen moeten controleren.
- Lange lijsten kunnen veel geheugen kosten → test geneste herhalingen en afbreken vóór publicatie van enige uitvoer.

## Migration Plan

Bestaande templates met één ondersteund hoofdbestand blijven bruikbaar. Verplaats een eventueel extra `index.docx` naar een eigen templatemap. Verwijder bij terugkeer naar een oudere versie de DOCX-builds uit de configuratie. Bewaar de Word-bestanden.
