# Tasks

## 1. Platformproef

- [x] 1.1 Leg voor Windows amd64, Linux amd64/arm64 en macOS amd64/arm64 de huidige bouwopties en ongecomprimeerde bestandsgrootte vast als nulmeting.
- [x] 1.2 Open vanuit `edit` een minimaal systeemvenster. Bouw per doel met de vereiste toolchain, controleer gekoppelde bibliotheken en documenteer bouw- en runtimevereisten afzonderlijk.
- [x] 1.3 Start dezelfde editorbuild als apart proces op Linux zonder GTK/WebKit en met bibliotheken zonder scherm. Controleer hulp, versie, validatie, HTML-build en de fout van `edit`. Toets ook ontbrekende WebView2 op Windows. Ga alleen door met een koppeling die de CLI bruikbaar houdt.

## 2. Editorproef

- [x] 2.1 Deel de YAML-decoder en test de Go-controller zonder venster op bronkeuze, dubbele sleutels, schemafouten, foutcorrectie en behoud van het laatste geldige voorbeeld.
- [x] 2.2 Verbind de ingebedde editor met de controller. Controleer offline syntaxiskleuren en live HTML naast elkaar en test dat voorbeeldinhoud geen editoracties of netwerkverzoeken kan uitvoeren.
- [x] 2.3 Voeg expliciet opslaan en de PDF-knop toe. Test commentaarbehoud, externe wijzigingen, annuleren bij sluiten, export van onopgeslagen tekst, ontbrekende renderer en nul PDF-aanroepen bij typen of opslaan. Documenteer het gebruik.

## 3. Beoordeling

- [x] 3.1 Draai de bestaande CI-controles en toets de uiteindelijke binaries opnieuw met de platformproef. Controleer het aparte runtime-image, checksums, versiegegevens en de bestaande publicatievoorwaarden.
- [x] 3.2 Rapporteer per doel bouw-, start- en venstertests, ontbrekende metingen, geheugengebruik en omvangsverschil tegenover 2 MiB extra. Onderbouw de keuze voor doorgaan of stoppen vóór distributie.
