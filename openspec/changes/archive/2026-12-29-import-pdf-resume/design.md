# Design

## Context

`internal/chromium.PDF` drukt vertrouwde HTML af. Voor onbekende PDF-invoer moet de lezer rechtstreeks tekst en posities uit pagina’s halen. De proef uit het voorstel laat zien waar platte tekst tekortschiet.

## Goals / Non-Goals

Lever geordende tekstblokken met pagina en positie aan de bestaande importherkenning. Laat complexere kolomindelingen aan `improve-resume-recognition` en rasterisatie aan de OCR-uitbreiding.

## Decisions

- Beproef een pure Go-lezer met tekstcoördinaten, eerst `github.com/ledongthuc/pdf`. Toets vóór opname licentie, ondersteunde bouwdoelen, lettertekens, beeldpagina’s en begrensd uitpakken. Laat de proef bij tekortkomingen falen en heroverweeg de lezer. Een verplichte installatie van `pdftotext` maakt import afhankelijk van de lokale omgeving.
- Normaliseer rotatie en coördinaten per pagina. Groepeer tekst op basislijn en tussenruimte. Plaats een rechts uitgelijnde periode alleen bij één duidelijke rij in dezelfde sectie. Geef losstaande perioden als controlepunten door om te voorkomen dat de veldherkenning ze alsnog toewijst.
- Onderscheid lege pagina’s van pagina’s met beeld of onleesbare tekens. Controleer alle pagina’s vóór de gezamenlijke validatie en schrijfstap. Gebruik dezelfde paginaselectie later voor OCR.

## Risks / Trade-offs

- Schadelijke bestanden → begrens bytes, pagina’s, uitgepakte inhoud en verwerkingstijd. Volg geen externe bronnen en voer geen ingesloten acties uit.
- Documenten met een foto op een verder lege pagina → meld de betrokken pagina. Een scan naast gewone tekst op dezelfde pagina kan onopgemerkt blijven.
- Afwijkende lettertypen → toets ook accenten en ligaturen met synthetische voorbeelden.
