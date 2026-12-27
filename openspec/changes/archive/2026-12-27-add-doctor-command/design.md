# Design

## Context

De CLI heeft al alle controles voor één CV. De bestaande build combineert formaatkeuze, templatevoorbereiding en PDF-generatie. De diagnostiek moet stoppen vóór Chromium start.

## Goals / Non-Goals

Controleer de standaardbuild, inclusief lokale templatebestanden die de gekozen formaten gebruiken. Laat controles van serverroutes, poorten, schrijfrechten en andere CV's buiten deze opdracht.

## Decisions

- Registreer een Cobra-opdracht met de bestaande BuildInfo en globale opties. Gebruik config.Load en loadDocument afzonderlijk zodat de gebruiker per stap een status ziet.
- Deel de formaatkeuze met prepareBuild. Gebruik chromium.Available voor de installatiestatus en render.PrepareBuild voor de voorbereiding in het geheugen. Een volledige build zou Chromium kunnen starten en een simpele controle op bestandsnamen mist templatefouten.
- Toon het rapport als gevraagde uitvoer op stdout. Laat de bestaande foutafhandeling één gerichte fout op stderr melden. Beperk meldingen tot veilige paden, veldnamen en foutcategorieën, ook bij templatefouten.
- Beoordeel Chromium ook als de werkmap faalt. Bij onbekende configuratie blijft de vereiste formaatkeuze onbekend. Bij expliciet alleen HTML of Markdown volstaat een informatieve PDF-status met installatieadvies.

## Risks / Trade-offs

- Een intacte installatie kan bij het starten alsnog falen. Beschrijf de gecontroleerde installatie en vermijd garanties over een download of daadwerkelijke PDF.
- Verschillen met build kunnen onjuiste verwachtingen wekken. Test dezelfde combinaties van template, formaten en renderer bij beide opdrachten.
