# Design

## Context

`runBuild` valideert de bron en bereidt nu altijd HTML voor. De bestaande Goldmark-renderer beschermt de HTML-weergave van Markdown-velden. Chromium accepteert zelfstandig opgemaakte HTML. De typekeuze volgt uit `introduce-template-types`.

## Goals / Non-Goals

Eén uitvoering van het gekozen template levert alle gevraagde bestanden. De wijziging beperkt zich tot `build`. De bestaande HTML-publicaties van `site` en `serve` krijgen geen nieuwe formaten of templateondersteuning.

## Decisions

- Voeg `md` toe aan de bekende formaten in `internal/config`. Behoud de volgorde CLI, omgeving, configuratie, standaard. Controleer de combinatie met het effectieve template in `runBuild`, omdat `site` ook `loadBuild` gebruikt en uitvoerformaten negeert. Automatisch wisselen van template zou lokale keuzes overschrijven.
- Gebruik voor Markdown Go `text/template` met dezelfde gevalideerde documentmap. HTML-escaping zou de bron veranderen. Registreer `modern-md` als zelfstandig ingebouwd template. Hergebruik de Markdown-bouwblokken uit de starter waar zinvol. Gebruik voor letterlijke velden zoals namen een helper die Markdown-leestekens beschermt en voor profieltekst expliciet Markdown. Houd ruwe HTML uit de ingebouwde uitvoer door HTML-fragmenten als tekst te beschermen.
- Bewaar de tekst in geheugen. Alleen HTML of PDF vraagt om conversie via de bestaande beveiligde Goldmark-instellingen en een vaste HTML-omhulling met ingebouwde stijl. Een apart afdruktemplate zou de inhoud laten afwijken. Geef dezelfde pagina bij PDF aan Chromium.
- Verzamel de gevraagde resultaten en alle gelezen templatepaden vóór de bestaande controles op overschrijven. Gebruik de bestaande schrijfroutine per bestand. Zo kan een fout in de conversie geen eerder resultaat vervangen.

## Risks / Trade-offs

- Bewerkbare Markdown kan in andere lezers anders werken. Documenteer dat eigen templates en de losse bron vertrouwd moeten zijn. Test de HTML- en PDF-beveiliging apart.
- Een bestaand lokaal `modern-md` heeft voorrang. Vermeld de effectieve bron in `template list` en test een naamconflict.

## Migration Plan

Voer eerst `introduce-template-types` uit. Bestaande werkmappen houden hun standaardinstellingen. Probeer `myresume build --template modern-md --format md` zonder de configuratie te wijzigen. Kies vóór terugkeer naar een oudere versie weer een HTML-template met html of pdf en verwijder md uit de ingestelde formaten.
