# Spec Delta

## ADDED Requirements

### Requirement: Lokale bestanden in stylesheets
Voor CSS geladen via `style` MUST de renderer relatieve `url(...)`-verwijzingen oplossen vanaf de map van het stylesheet. WOFF2, WOFF, TTF, OTF, PNG, JPEG, GIF en WebP MUST offline werken. Zelfstandige en geserveerde HTML en de gekozen PDF-weergave MUST de bronnen insluiten. Bestaande data-URL’s, fragmenten, commentaar en tekst die op een verwijzing lijkt MUST ongewijzigd blijven.

#### Scenario: Lettertype en achtergrond
- **WHEN** `css/style.css` in een HTML-template `@font-face` met `url('../fonts/Inter.woff2')` en `background-image: url(../images/header.png)` bevat
- **THEN** werken lettertype en afbeelding in de zelfstandige HTML zonder toegang tot de templatebestanden en gebruikt de afdrukweergave met dezelfde CSS beide bronnen offline

#### Scenario: Meerdere verwijzingen
- **WHEN** een regel meer dan één URL bevat, waaronder een dubbel aangehaald pad met spaties, en een commentaar en een tekenreeks de tekst `url(mist.png)` bevatten
- **THEN** verwerkt de renderer alle werkelijke verwijzingen zonder `mist.png` te openen

#### Scenario: Afzonderlijke afdruk
- **WHEN** uitsluitend het stylesheet van `print.html` een ontbrekend font gebruikt
- **THEN** slaagt een build van alleen HTML en faalt een PDF-build vóór het schrijven

### Requirement: Grenzen aan CSS-bestanden
Een nieuw via CSS ingelezen bestand MUST een regulier bestand van een ondersteund type binnen de gekozen templatemap zijn. De renderer MUST ontbrekende of ongeldige bronnen, absolute en externe URL’s, netwerkpaden, ontsnapping uit de template en `@import` afwijzen zonder netwerktoegang of gedeeltelijke uitvoer. De fout MUST het betreffende stylesheet en de oorzaak aangeven.

#### Scenario: Buiten de template
- **WHEN** een verwijzing via bovenliggende mappen of een symbolische koppeling buiten de templatemap wijst
- **THEN** stopt de verwerking zonder inhoud van dat doel te lezen of te publiceren

#### Scenario: Verboden bron
- **WHEN** een stylesheet een HTTPS-adres, UNC-pad, importregel of tekstbestand vermomd als font gebruikt
- **THEN** faalt de build zonder externe aanvraag en blijft bestaande uitvoer behouden
