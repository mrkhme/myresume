# Design

## Context

`init <map>` maakt een lokale configuratie met een standaardbuild. Zonder map gebruikt `init` het persoonlijke profiel. `build add` voegt alleen builds toe. Een fout in een gecombineerde build kan alle uitvoer tegenhouden.

## Goals / Non-Goals

Houd de voorbeelden direct bruikbaar met `myresume build`. PowerShell regelt alleen de aanroepen, controles en het toegestane opruimen. Er komt geen eigen generator of installatieprocedure.

## Decisions

- Bepaal de aanroepmap en het pad naar de dev-binary vóór het wisselen van map. Gebruik `init <map>` zonder `--setup` en herstel de oorspronkelijke locatie ook bij fouten.
- Scheid ingebouwde en lokale voorbeelden zodat lokale kopieën de ingebouwde namen niet overschaduwen. Gebruik voor HTML en Markdown zowel `--type` als afzonderlijke `--from`-aanroepen, elk met en zonder `--flat`. Voor DOCX heeft `--flat` geen effect.
- Hergebruik de standaardbuild van `init`. Voeg bij nieuwe configuraties met `build add` unieke builds toe, met aparte PDF-doelen waar nodig. Voer builds afzonderlijk uit via `build --name` zodat een PDF-fout andere uitvoer niet blokkeert. Controleer exitcodes en meld fouten na afloop. Gebruik bij herhaling de aanwezige configuratie en sla bestaande templates over.
- Herken elke werkmap aan de lokale configuratie met een eigen vaste buildnaam via `build list`, bijvoorbeeld `rm027-builtin-ascii` of `rm027-local-html`. Zo is geen extra markerbestand nodig. Weiger bij ontbrekende herkenning de bestaande map te gebruiken, ook na een onderbroken eerste uitvoering.
- Controleer vóór elke wijziging beide vaste doelen. Weiger omleidingen via links of junctions in de voorbeeldboom en controleer de absolute doelpaden onder de aanroepmap. Verwijder met `-Force` uitsluitend de twee gecontroleerde werkmappen via letterlijke paden, nooit de bovenliggende map of een pad uit een configuratie.

## Risks / Trade-offs

- Eigen wijzigingen gaan bij `-Force` verloren → documenteer dit bij het gebruiksvoorbeeld. Wie de herkenningsnaam wijzigt, moet de map zelf verplaatsen.
- Afwijkende instellingen kunnen uitvoer buiten de werkmap sturen → gebruik lokale configuraties, voorkom omleidende omgevingsinstellingen en weiger onveilige uitvoer- of templatepaden vóór het schrijven.
- Persoonlijke templates kunnen voorrang krijgen → controleer de herkomst met `template list` en meld een conflict zonder persoonlijke bestanden te wijzigen.
