# Design

## Context

De ontwikkelbuilds komen nu met `CGO_ENABLED=0` van één Ubuntu-runner. De tests draaien al op drie besturingssystemen. Het runtime-image bouwt apart. De huidige YAML-lezer begint met een bestand, terwijl de HTML-renderer al met gegevens uit geheugen werkt.

## Goals / Non-Goals

Toets eerst de haalbaarheid van één lichte executable. Houd de Go-logica ook zonder venster testbaar. De proef gebruikt één HTML-template en voegt geen formulierbouwer, achtergrondservice of alternatieve distributie toe.

## Decisions

### Eerst het venster en de CLI testen

Gebruik de systeem-WebView via een minimale Go-koppeling met WebView2 op Windows, WKWebView op macOS en WebKitGTK op Linux. Laad optionele bibliotheken pas bij het openen van het venster. Alleen het uitstellen van een Go-aanroep helpt niet als de systeemlader bij de start al GTK vereist. Controleer de uiteindelijke imports en start de executable in een schone omgeving.

Behoud de huidige cross-build waar mogelijk. Gebruik bij benodigde CGO-ondersteuning een passende compiler en SDK per doel. Een native build lost ontbrekende runtimebibliotheken niet op. Beoordeel de koppeling eerst met een leeg venster. Valt de CLI uit, verwerp dan die koppeling voordat de editor wordt uitgewerkt.

### MVC met bestaande Go-pakketten

- **Model** — Deel het decoderen uit `resume.Load` met invoer uit geheugen. Hergebruik `resume.Validate` en bewaar de brontekst voor behoud van commentaar en opmaak.
- **View** — Bundel kleine lokale HTML-, CSS- en JavaScript-bestanden met syntaxiskleuren. Toon de HTML in een geïsoleerd frame zonder scripts, navigatie naar buiten, netwerk of toegang tot Go-functies.
- **Controller** — Laat Go het bronpad en de gekozen template beheren. Accepteer alleen acties van de eigen editorpagina. Geef de weergave geen algemene bestandsfuncties. Gebruik na een korte typpauze `render.PrepareHTML` met het oorspronkelijke bronpad en toon alleen het nieuwste resultaat.

### Opslag en PDF

Controleer vóór vervangen of de bron nog overeenkomt met de laatst gelezen versie. Bewaar rechten en voorkom gedeeltelijk schrijven. Laat de gebruiker bij sluiten met wijzigingen annuleren. Valideer voor PDF de actuele buffer opnieuw, gebruik de bestaande printweergave en `chromium.PDF` en laat de gebruiker het doel kiezen met overschrijfcontrole. Een oude preview mag nooit als actuele export dienen.

## Risks / Trade-offs

- Verschillende engines → controleer dezelfde voorbeeld-CV's op alle drie desktops. Het HTML-voorbeeld kan afwijken van de printopmaak.
- Extra omvang → vergelijk per doel de ongecomprimeerde executable met de uitgangsversie bij gelijke Go-versie en bouwopties. Rapporteer noodzakelijke verschillen in CGO en meet ook het geheugengebruik met een geopend voorbeeld.
- Ontbrekende testhardware → vermeld per doel afzonderlijk of er is gecompileerd, gestart en interactief getest.

## Migration Plan

Beproef de wijzigingen buiten de bestaande distributie. Neem de buildaanpassingen alleen over na controle van de vijf doelen, de bestaande CI-garanties en de grafisch onafhankelijke CLI. Leg afwijkingen van het omvangsdoel voor ter beoordeling. Bij een blokkade blijven de bestaande downloads en werkmappen ongewijzigd.
