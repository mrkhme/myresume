# Design

## Context

De PDF-import kent per pagina de bruikbaarheid van de tekstlaag. De bestaande Chromium-route verwerkt vertrouwde HTML en is ongeschikt om onbekende PDF’s te openen.

## Goals / Non-Goals

Vervang alleen ontbrekende tekstlagen door tekstblokken met bronposities. Het corrigeren van een bestaande, maar inhoudelijk verkeerde tekstlaag en het uitlezen van losse afbeeldingen binnen tekstpagina’s vallen buiten deze route.

## Decisions

- Roep alleen voor geselecteerde pagina’s lokaal Poppler (`pdftoppm`) en Tesseract met Nederlandse en Engelse taalgegevens aan. Houd ze buiten de distributie zodat de gewone CLI zonder extra systeembibliotheken werkt. Controleer beschikbaarheid pas bij de eerste scan.
- Gebruik een privémap per opdracht, vaste tijdelijke namen, afzonderlijke argumenten en `exec.CommandContext` met tijdslimiet. Beperk paginagrootte, pixels en procesuitvoer. Verwijder tijdelijke bestanden ook bij fouten en annulering. Geef programmameldingen met broninhoud nooit rechtstreeks door.
- Lees woordposities en betrouwbaarheid uit tabeluitvoer. Normaliseer de posities naar de PDF-coördinaten en hergebruik de leesvolgorde en herkenning van de import. Bepaal de ondergrens voor betrouwbare woorden met synthetische Nederlandse en Engelse scans. Houd een twijfelachtig woord samen met zijn veld apart als controlepunt.
- Neem ook bij hoge betrouwbaarheid een controlepunt per OCR-pagina op. Een getal kan immers geldig lijken en toch verkeerd gelezen zijn.

## Risks / Trade-offs

- Verschillen tussen softwareversies → test de veldkoppeling met vaste woordgegevens en controleer de hele route aanvullend met echte lokale hulpmiddelen.
- Hoge resolutie of vastlopende software → verwerk één pagina tegelijk, breek begrensd af en schrijf pas na succesvolle verwerking van het hele document.
