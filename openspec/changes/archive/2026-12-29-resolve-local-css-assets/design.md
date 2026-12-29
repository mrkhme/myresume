# Design

## Context

`Snapshot.embedFile` leest de CSS nu als één bestand. De renderer bewaart al lokale afhankelijkheden en kiest tussen data-URL’s en een map met genummerde bestanden. Chromium staat ingesloten afbeeldingen en fonts toe. De huidige Go-module bevat geen CSS-parser.

## Goals / Non-Goals

Ondersteun gewone CSS in bestanden die de template via `style` opneemt. Laat directe verwijzingen via `image` en `asset`, inline CSS en de uitvoer van Markdown en Word ongemoeid.

## Decisions

- Verwerk CSS bij het lezen van het stylesheet. Gebruik een CSS-tokenizer die de oorspronkelijke tekst tussen vervangingen bewaart. Herken aanhalingstekens, escapes, commentaar en meerdere URL’s per regel. Een reguliere expressie kan ook tekst in tekenreeksen raken. Kies een kleine bestaande tokenizer als de standaardbibliotheek onvoldoende blijkt.
- Behandel data-URL’s en fragmenten als bestaande inhoud. Weiger imports. Controleer de gedecodeerde relatieve URL vóór bestandstoegang, inclusief Windows-schijfletters, netwerkpaden en gecodeerde padscheidingstekens. Begrens toegang met een op de template geopende Go-bestandsroot, ook bij symlinks. Laat bewaking dezelfde begrenzing respecteren.
- Controleer reguliere bestanden en de inhoud van toegestane typen. Behoud de rastercontrole en herken fontsignaturen en bijbehorende mediatypen. Geef de foutcontext zonder de bestandsinhoud. Registreer elke gebruikte bron bij de bestaande afhankelijkheden voor bewaking.
- Vervang URL’s in de CSS voor HTML en afdruk door data-URL’s vóór insluiting van de CSS zelf. Houd de bestaande Chromium-beveiliging intact. Test met afdrukstijlen die achtergronden toestaan.
- Gebruik voor de site de bestaande unieke uitvoernamen. Vanuit `assets/1.css` verwijst `url(2.woff2)` naar een bestand in dezelfde map. Laat CSS zonder te verwerken URL’s bytegelijk.

## Risks / Trade-offs

- Ingesloten bestanden vergroten de HTML. Alleen rechtstreeks gebruikte bronnen worden opgenomen.
- Eerder ongewijzigd doorgegeven URL’s en imports kunnen nu een fout opleveren. Documenteer hoe gebruikers bestanden binnen de template plaatsen en geïmporteerde CSS samenvoegen. Bestaande handmatig ingesloten data-URL’s blijven werken.
- Een geslaagde PDF-opdracht bewijst op zichzelf geen correct fontgebruik. Controleer het resultaat met een herkenbaar testfont en een achtergrondpatroon.
