# Design

## Context

`config.Load` bepaalt paden en instellingen. Bij een expliciet bestand slaat `validate` de configuratie over. Voor `build` blijven template en uitvoermap nodig. `resume.Load` levert al het document dat `resume.Validate` controleert.

## Goals / Non-Goals

Houd bestandskeuze en opslag in de CLI en geef de renderer alleen templategegevens en een gevalideerd CV. Vermijd een tweede CV-model, een generieke exportinterface en nieuwe afhankelijkheden.

## Decisions

1. **Eén afspraak voor parallel werk.** Agent B levert in `internal/render` de functie `HTML(name, directory string, doc map[string]any) (page []byte, templatePath string, err error)`. Agent A geeft de templatenaam, opgeloste werkmaptemplatemap en het ongewijzigde document door. B zoekt ook in de gebruikersmap en geeft het gekozen bestandspad terug voor de overschrijfcontrole van A. Bij het ingebouwde template is het pad leeg. Renderen in geheugen voorkomt gedeeltelijke uitvoer bij templatefouten.
2. **Bron en formaat.** A gebruikt `config.Load` met de bestaande vlag `-c`. Een expliciet CV vervangt alleen het bronpad. De bestaande configuratievalidatie blijft gelden. Elke geldige formatenlijst geeft dezelfde HTML-uitvoer, zonder PDF-waarschuwing of wijziging van de standaardwaarden.
3. **Eén bestand per template.** B zoekt op één veilige mapnaam, weigert absolute namen en padtraversal en gaat alleen bij afwezigheid door naar de volgende bron. Gebruik Go `embed` voor `modern/index.html` met inline CSS en `html/template` met het document als root. Toon ingevulde standaardsecties, waaronder profiel, werk, opleiding en vaardigheden. Gebruik conditionele blokken voor optionele velden. Een eigen template kan bijvoorbeeld `{{.custom.motto}}` gebruiken.
4. **Pas na succes vervangen.** A schrijft het volledige resultaat naar een tijdelijk bestand in de uitvoermap, controleert schrijven en sluiten en vervangt daarna het doel via hernoemen. Ruim tijdelijke bestanden bij fouten op. Weiger een doel dat ook het bronbestand, de configuratie of het gekozen template is. Laat overige bestanden ongemoeid.

## Risks / Trade-offs

- Templates bevatten uitvoerbare browserinhoud. Documenteer dat de gebruiker alleen vertrouwde templates moet gebruiken. Laat de standaard escaping intact en neem geen ruwe templatefouten met CV-waarden over.
- Een eigen template kan externe bronnen noemen. De build haalt niets op. De offline weergave is gegarandeerd voor het meegeleverde template.
- Vervanging kan op Windows mislukken bij een geopend doelbestand. Meld de fout en verwijder de vorige pagina nooit vooraf.
- Elke build in dezelfde uitvoermap vervangt de vorige pagina. Documenteer dit naast het voorbeeldcommando.
