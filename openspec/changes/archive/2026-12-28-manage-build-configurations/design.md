# Design

## Context

`internal/cli/build.go` accepteert een optioneel CV-pad. De configuratielezer in `internal/config` vult standaardwaarden in, verwerkt tijdelijke instellingen en maakt paden absoluut. Die afgeleide waarden terugschrijven zou de draagbaarheid van de werkmap aantasten.

## Goals / Non-Goals

Beperk wijzigingen op schijf tot één nieuwe build in het gekozen bestand. Houd de rechtstreekse build en `build --name` beschikbaar. Toevoegen installeert geen software en controleert geen CV-inhoud.

## Decisions

- Registreer `add` en `list` onder het bestaande Cobra-commando. Gebruik de tabulaire uitvoer van `template list` als voorbeeld. Houd `--format` en `--template` lokaal bij de rechtstreekse build en bij `add`, zodat `list` geen bouwopties negeert.
- Hergebruik de configuratiekeuze, berekening van uitvoerpaden en controle van template en formaten uit `support-named-builds`. Controleer bij toevoegen ook conflicten met alle bestaande doelen. Houd controles die pas bij het renderen nodig zijn buiten beide opdrachten.
- Bewerk de oorspronkelijke YAML met de aanwezige `go.yaml.in/yaml/v4` aan de hand van de structuur van `builds`. Voeg alleen het nieuwe item toe. Behoud opmerkingen en omliggende tekst. Valideer het resultaat opnieuw vóór vervanging. Sla geen afgeleide waarden van `Workspace` op.
- Schrijf het volledige resultaat naar een tijdelijk bestand naast de configuratie, behoud toegangsrechten en controleer schrijf- en sluitfouten. Vervang het origineel pas na succes en ruim het tijdelijke bestand op bij fouten. Breek af als de gekozen configuratie intussen is gewijzigd of veilig vervangen niet lukt.

## Risks / Trade-offs

- YAML opnieuw opmaken kan opmerkingen verplaatsen → test met de uitgecommentarieerde voorbeelden van `init`, eigen opmerkingen en Windows-regeleinden.
- Cobra kan een los argument als subcommando lezen → test expliciete CV-paden zoals `list.yaml` naast de nieuwe opdrachten.
