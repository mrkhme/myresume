# Platformproef

Go 1.27.5, `CGO_ENABLED=0 go build -trimpath` met per rij de bijbehorende GOOS en GOARCH. Grootte in bytes vóór compressie, zonder CI-versiegegevens.

| Doel | Zonder editor | Met editor | Verschil |
| --- | ---: | ---: | ---: |
| windows/amd64 | 21709312 | 22223872 | +514560 |
| linux/amd64 | 21298370 | 21474517 | +176147 |
| linux/arm64 | 19846089 | 20029347 | +183258 |
| darwin/amd64 | 21700096 | 21971328 | +271232 |
| darwin/arm64 | 20351106 | 20641346 | +290240 |

## Uitvoering

- Windows amd64 — de CLI startte. Een tijdelijke venstertest in WebView2 controleerde syntaxiskleuren, voorbeeld, fout en herstel, annuleren bij sluiten, opslaan en isolatie van een frame met script en een verwijzing naar een lokale HTTP-testserver. De server ontving geen verzoek. De werkset van het testproces was op één meetmoment 33.648.640 bytes, exclusief WebView2-subprocessen. Een ongeldig WebView2-runtimepad simuleerde een ontbrekende installatie. De controller maakte met geïnstalleerde Chromium een PDF van onopgeslagen tekst zonder de YAML te wijzigen.
- Linux amd64 — dezelfde executable draaide in twee Debian-containers. Zonder GTK/WebKit en met WebKitGTK zonder scherm werkten hulp, versie, validatie en HTML-build. Alleen `edit` gaf een gerichte fout. Met Xvfb werkte het venster inclusief kleurmarkering, voorbeeld, foutherstel en opslaan. Geen geheugenmeting.
- Linux arm64 en macOS op beide architecturen — cross-build en controlesom geslaagd. Geen native start-, geheugen- of venstertest op deze machine.
- Runtime-image — de nieuwe Linux-binary werkte in het bestaande image voor versie, validatie en HTML. De PDF-test mislukte zowel met de bestaande als met de nieuwe executable. Chromium meldde dat er geen bruikbare sandbox was. De sandbox bleef ingeschakeld.

## Integratie

De Windows-tests, Linux-racecontrole, gofmt, go vet, modulecontroles en OpenSpec-validatie slaagden. Govulncheck vond geen aangeroepen kwetsbare functies. De ontwikkelbuilds gebruikten een tijdelijke uitvoermap. De vijf controlesommen en de Windows-versiegegevens klopten. Het script voor de publicatievoorwaarden slaagde. De workflow blijft downloads pas na geslaagde controles veertien dagen aanbieden. Er is niets gepubliceerd. Het bestaande runtime-image is met een vervangende testbinary gecontroleerd, niet opnieuw gebouwd. De macOS-tests blijven voor de CI-runner.

## Advies

Ga door met de proef. Alle builds blijven onder 2 MiB extra en de bestaande buildstraat kan ze produceren. Wacht met brede distributie tot de drie resterende doelen op eigen hardware zijn getest, de glibc-afhankelijkheid is beoordeeld en de sandbox in de beoogde containeromgeving werkt. De omvang van de executable zegt weinig over het totale geheugengebruik van een venster.
