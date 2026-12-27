# Design

## Context

validateCommand gebruikt config.Load voor de standaardbron en omzeilt configuratie bij een expliciet bestand.

## Goals / Non-Goals

De bestaande validatie blijft leidend. De scan ontdekt geen Markdown, templates of bestanden buiten resumes/ tenzij expliciet geconfigureerd.

## Decisions

Gebruik filepath.WalkDir vanaf de map naast het gekozen configuratiebestand. Een glob mist submappen. Sorteer unieke opgeschoonde paden, valideer sequentieel met Load en Validate en verzamel fouten met errors.Join. Druk successen pas na afloop af om stdout bij fouten leeg te houden.

## Risks / Trade-offs

Een onleesbare map kan de scan onvolledig maken. Rapporteer leesfouten en controleer de overige bronnen alsnog. Verschillende aliassen van één bestand blijven afzonderlijke paden.
