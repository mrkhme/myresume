# Design

## Context

Cobra scheidt stdout en stderr. De huidige logger kent het niveau alleen bij de start. De server gebruikt een eigen logger. Werkmap en renderer kennen de feitelijke resultaten al tijdens verwerking.

## Goals / Non-Goals

Laat de CLI de tekst bepalen en gebruik de bestaande beslissingen van werkmap, configuratie, renderer en server. Vermijd dubbel laden, extra renders en een nieuw loggingframework.

## Decisions

- Gebruik één uitvoerniveau per aanroep, ook voor servergebeurtenissen. Houd bestaande stdout-regels intact. Schrijf aanvullende blokken en tips naar stderr in platte tekst. Geef init en build pas na succesvol schrijven een bevestiging zoals `Your first CV is ready!`.
- Geef de uitkomst van exclusief aanmaken door vanuit `workspace.Init`. Achteraf bestaan controleren kan behouden bestanden als nieuw aanmerken. Gebruik de geladen configuratie, geselecteerde template en uiteindelijke uitvoerformaten. Bewaar geen herkomst per instelling.
- Gebruik bij de server de bestaande route- en vervallogica en `chromium.Available()`. Toon bijvoorbeeld `PDF downloads   Available on demand. Append /download to the CV URL.` Geef bij `/developer` het concrete pad `/developer/download` en bij `/` alleen `/download`. Meld een bindadres op alle interfaces. Toon bij wijzigingen het verschil met de vorige status en geef bij `--verbose` details over bestanden en timing. Meld bij een HTML-build onder verbose een eventueel achtergebleven PDF.
- Kies na succes of serverstart uit toepasselijke tips als stdout en stderr terminals zijn. Gebruik de standaardbibliotheek voor willekeurige keuze. Test de kandidaten en prioriteit zonder een vaste volgorde te eisen. Een tip mag terugkomen. Sla dubbele setuphulp over.
- Geef na `validate` een passende buildopdracht, na `template init` het gebruik van de nieuwe template en na `setup` een passende PDF-build. Wijs bij serve op watch, meerdere publicaties of einddatums en bij build ook op Markdown waar ondersteund.

## Risks / Trade-offs

- Een installatiecontrole voorspelt geen succesvolle render. Formuleer beschikbaarheid als momentopname en behoud foutmeldingen bij de aanvraag.
- Deelbare logs kunnen privépaden onthullen. Maskeer UUID-routes ook in voorbeelden en serverfouten, vermijd verzoekgegevens en log geen documentinhoud of volledige omgeving.
- Een timer of watch-lus kan onrustige uitvoer geven. Rapporteer alleen overgangen en onderdruk ook herstelberichten in stille modus.
