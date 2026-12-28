# Design

## Context

`config.Load` leest nu één formaatkeuze. `build` en `doctor` bepalen de formaten met dezelfde logica. De voorbeeldbuild van `init` en de controles in `internal/workspace` gaan uit van vaste bestandsnamen.

## Goals / Non-Goals

Gebruik dezelfde selectie en controles voor één en meerdere builds. Behoud de bestaande bronkeuze voor een los bestand, de publicatie-instellingen en de afzonderlijke opdracht `site`. Een build beschrijft uitsluitend de lokale uitvoer.

## Decisions

```yaml
resume:
  default: resume.yaml
templates:
  directory: templates
output:
  directory: .
builds:
  - name: website
    template: modern
    formats: [html, pdf]
  - name: markdown
    template: modern-md
    formats: [md]
    filename: profiel
```

- Valideer de structuur van alle lijstitems bij het laden, inclusief onbekende sleutels, dubbele namen, herhaalde formaten en onveilige bestandsstammen. Sta punten binnen namen toe. Weiger paden, `.`, `..` en ongeldige platformnamen. Valideer de uiteindelijke doelen ook na het toevoegen van de extensie.
- Selecteer eerst de builds en controleer pas daarna templates, ondersteunde combinaties, uitvoerconflicten en Chromium voor de selectie. Een niet-geselecteerde PDF-build verhindert zo geen Markdown-build. Een rechtstreekse opdracht leest de werkmap voor gedeelde instellingen en negeert de lijst na de structuurcontrole.
- Laat `templates.default` en de bijbehorende omgevingsvariabele gelden voor rechtstreekse builds en bestaande toepassingsgebieden zoals publicaties. Vaste builds kiezen hun eigen template. Laat de oude koppeling van `MYRESUME_OUTPUT_FORMATS` aan `output.formats` vervallen.
- Valideer het CV één keer. Hergebruik de bestaande voorbereiding per template en verzamel de doelen van de volledige selectie. Controleer onderlinge botsingen en bescherm de bron, configuratie en afhankelijkheden van alle geselecteerde templates met de bestaande padcontroles. Schrijf pas na een geslaagde voorbereiding met de bestaande veilige schrijfroutine. Meld resultaten per build en hoogstens één tip per aanroep.
- Laat `doctor` dezelfde selectie en controles toepassen zonder PDF te renderen. Houd de beschikbaarheid van Chromium bij `init` na eventuele setup één keer vast voor zowel de nieuwe YAML als de voorbeeldbuild. Behoud het overslaan van optionele mappen en bescherm vooraf de nieuwe voorbeeldpaden.

## Risks / Trade-offs

- Grote selecties vragen meer geheugen → deel het gevalideerde CV en behoud de voorbereide resultaten alleen tot het schrijven.
- Een schijffout tijdens het schrijven kan eerdere bestanden al hebben vervangen → behoud bescherming per bestand. De gezamenlijke controle dekt fouten vóór het schrijven.

## Migration Plan

Verwerk de werkmapspecificatie van `skip-optional-init-directories` eerst. Voeg in bestaande configuraties handmatig `builds` toe en verwijder `output.formats`. Pas verwijzingen naar de oude bestandsnamen aan of stel `filename: resume` in. Laat eerder gegenereerde bestanden ongemoeid.
