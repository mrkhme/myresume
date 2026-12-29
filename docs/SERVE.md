# CV's lokaal publiceren

Start `myresume serve` in een map met `resume.yaml` en open [het CV](http://127.0.0.1:8080/). Zonder `publications` volgt de homepage de effectieve standaardbron en template. De gedeelde configuratie van `myresume init` laat de lijst weg. Relatieve publicatiebronnen beginnen dan in de map waar je de server start. Met `--watch` leest de server ook wijzigingen in de gedeelde configuratie. De lokale configuratie van `init .` kiest expliciet `resume.yaml` en `modern`. Gebruik `publications: []` om alle routes uit te schakelen.

Een eigen lijst vervangt de standaardroute. Maak eerst de map `resumes/` aan. Kopieer `resume.yaml` bijvoorbeeld naar `resumes/dev.yaml` en `resumes/advies.yaml`. Stel in `config.yaml` de gewenste publicaties in.

```yaml
builds:
  - {name: default, template: modern, formats: [html]}
server:
  host: 127.0.0.1
  port: 8080
  cache: true
  download: true
publications:
  - slug: /developer
    resume: resumes/dev.yaml
  - slug: /advies
    resume: resumes/advies.yaml
    template: modern
    download: false
  - slug: /retro
    resume: resumes/dev.yaml
    template: ascii
```

Start in de werkmap met `myresume serve`. Open [de eerste pagina](http://127.0.0.1:8080/developer) of [de tweede pagina](http://127.0.0.1:8080/advies). Stop de server met Ctrl+C. Een andere werkmap of tijdelijke poort kies je bijvoorbeeld met `myresume serve -c demo/config.yaml --port 8081`.

## Tijdelijk één CV bekijken

```sh
myresume serve resumes/dev.yaml --template modern --slug /team/dev --host 127.0.0.1 --port 8081 --download=false --open --watch
```

Met een bestand publiceer je uitsluitend dat CV, ook bij `publications: []`. Het pad begint bij de map waarin je de opdracht start, ook als je met `-c` een configuratie in een andere map kiest. Zonder verdere opties krijgt het CV de standaardtemplate, het pad `/` en de serverinstellingen.

**Let op bij `--host`.** Een bestand krijgt een nieuwe publicatie zonder einddatum. Ook als er al een publicatie voor dit bestand bestaat, vervallen de downloadkeuze en einddatum van die publicatie voor deze sessie. Via een netwerkadres kunnen anderen je CV lezen. Het voorbeeld houdt de server lokaal en schakelt PDF-downloads uit.

Zonder bestand blijft de geconfigureerde lijst gelden. Met `--slug /team/dev` wijzig je alleen het pad. Dit vereist precies één publicatie. De bron, einddatum en downloadkeuze blijven dan behouden.

Alle vlaggen gelden alleen voor deze sessie, ook bij herladen. Ze overschrijven omgevingsvariabelen en configuratie. Met `--template` en `--download` kies je voor alle publicaties tegelijk. Zonder `--download` en `--cache` blijven de bestaande instellingen gelden. Beide staan standaard aan. Een losse vlag zet de optie aan, `--download=false` of `--cache=false` zet haar uit.

## De browser openen

Met `myresume serve --open` opent de standaardbrowser na het starten eenmaal de actieve homepage of anders de eerste actieve publicatie in configuratievolgorde. Bij `0.0.0.0` of `::` opent de browser het lokale adres `127.0.0.1` of `[::1]` op de gekozen poort. Zijn alle publicaties verlopen of is de lijst leeg, dan opent er niets. Als openen mislukt, blijft de server draaien en krijg je een waarschuwing tenzij je `--quiet` gebruikt.

## Routes en toegang

Gebruik `slug` voor het volledige URL-pad, bijvoorbeeld `/team/dev`. De oude sleutel `path` blijft werken. Hernoem alleen de sleutel om over te stappen. Het CV en de download houden hetzelfde adres. Geef per publicatie precies één van beide sleutels op. Gebruik `path` zolang oudere versies dezelfde configuratie lezen.

- Alleen de publicatiepaden en hun downloads accepteren GET en HEAD. De werkmap zelf is geen webmap. Met `publications: []` en zonder bestandsargument geeft iedere route 404.
- Kies een uniek pad dat met `/` begint. Vermijd een afsluitende slash, dubbele slashes, puntsegmenten, backslashes, procentcodering, query's en fragmenten. De homepage `/` mag een eigen publicatie krijgen.
- Voeg `/download` toe voor een PDF-bijlage, bijvoorbeeld `/developer/download` of `/download` voor de homepage. Houd dit pad vrij. Een conflict verhindert het starten.
- Het standaardadres is lokaal. De server biedt geen authenticatie of TLS. Ook een UUID is geen toegangsbewijs. Met een ander luisteradres kunnen anderen mogelijk alle gepubliceerde gegevens lezen. Gebruik alleen vertrouwde templates en controleer per CV wat zichtbaar wordt.

## Platte tekst

De ingebouwde templates `ascii` en `unicode` leveren op elk gekozen pad dezelfde tekst als een TXT-build. Vraag de tekst of alleen de headers op met curl.

```sh
curl http://127.0.0.1:8080/retro
curl -I http://127.0.0.1:8080/retro
```

Beide antwoorden hebben het type `text/plain; charset=utf-8`. De tekst bevat geen knop of script. Met `--watch` zie je wijzigingen bij het volgende verzoek nadat de server ze heeft verwerkt. De PDF blijft apart beschikbaar op `/retro/download` als Chromium is geïnstalleerd en downloads aanstaan.

## PDF-downloads

Downloads staan standaard aan. `server.download` geldt ook voor de impliciete homepage. Met `download` bij een publicatie overschrijf je die standaard voor één CV. Gebruik `true` of `false` zonder aanhalingstekens. De omgevingsvariabele `MYRESUME_SERVER_DOWNLOAD` overschrijft beide keuzes voor alle publicaties. De vlag `--download` heeft de hoogste voorrang.

In het voorbeeld kan een bezoeker op `/developer` met **Download PDF** het CV downloaden. De link blijft bij scrollen rechtsonder in beeld en is bereikbaar met Tab en Enter. De knop ontbreekt bij afdrukken, in de PDF, in lokale builds en op statische sites.

Op `/advies` blijft het CV leesbaar zonder knop. GET en HEAD op `/advies/download` geven HTTP 404, ook als er al een PDF in de cache stond. Het pad blijft gereserveerd. Met `--watch` geldt de wijziging zodra de server de configuratie opnieuw heeft geladen. Bezoekers kunnen de pagina nog steeds afdrukken.

## Versies en cache

Je kunt per publicatie een laatste zichtbare dag opgeven met `expires: "2027-03-31"` op hetzelfde niveau als `slug`. Zet de datum tussen aanhalingstekens. In dit voorbeeld geven de pagina en de download vanaf 1 april 2027 om 00:00 UTC een 404, ook als de PDF al in de cache staat. Zonder `expires` blijft de publicatie beschikbaar.

De server valideert alle gepubliceerde CV's bij het starten en bereidt de scherm- en printweergaven tegelijk voor. Een PDF ontstaat pas bij de eerste download. Ontbreekt Chromium bij het starten, dan blijft de knop op HTML-pagina's verborgen. Een ingeschakelde downloadroute geeft zonder Chromium HTTP 503. Voer lokaal `myresume setup` uit en herstart de server om PDF-downloads mogelijk te maken. Een HTTP-aanvraag installeert niets.

Per publicatie bewaart de server een geslaagde PDF in het geheugen. Met `server.cache: false` of `--cache=false` ontstaat bij iedere download een nieuwe PDF van dezelfde vastgelegde versie. Zonder `--watch` worden gewijzigde bestanden pas na herstart zichtbaar.

De server vergelijkt de systeemklok bij elk nieuw verzoek met de einddatum, ook zonder `--watch`. Controleer daarom de klok. Een lopende download kan nog afronden. Eerdere kopieën blijven bestaan. Een verlopen publicatie blijft haar routes reserveren en haar bron moet geldig blijven. Een aangepaste einddatum geldt na herstart of zodra `--watch` de gewijzigde configuratie heeft geladen.

## Wijzigingen volgen

Met `myresume serve --watch` controleert de server iedere seconde de configuratie, gepubliceerde CV's, templates en via templatefuncties geladen lokale afbeeldingen en stylesheets. Alleen gewijzigde publicaties krijgen een nieuwe weergave en verliezen hun PDF-cache. Start opnieuw om wijzigingen van host of poort toe te passen.

Elke geopende HTML-pagina controleert met JavaScript ongeveer elke seconde via HEAD of er een nieuwe versie is. Alleen de gewijzigde pagina ververst, in hetzelfde tabblad. De controle vraagt geen PDF aan en werkt ook zonder Chromium en zonder `--open`. Bij platte tekst of uitgeschakeld JavaScript ververs je zelf.

Bij een verbindingsfout of HTTP 503 blijft de geopende pagina staan tot een nieuwe geldige versie beschikbaar is. Als een publicatie verdwijnt of verloopt, stopt de controle bij HTTP 404. De eerder geladen gegevens kunnen dan nog in beeld staan.

De server volgt ook de lokale lettertypen en afbeeldingen uit `url(...)` in de scherm- en afdrukstylesheets. Ook als de bestandsgrootte gelijk blijft, vernieuwt de server de betrokken publicaties en wist hij hun PDF-cache. Andere publicaties behouden hun cache.

De server merkt ook op wanneer je in `components/` van een gebruikte template een HTML-bouwblok toevoegt, wijzigt of verwijdert. Dit geldt voor zowel de webversie als de afdruk.

Wordt één CV of template ongeldig, bijvoorbeeld doordat een vereist bouwblok ontbreekt, dan geeft de bijbehorende publicatie tijdelijk HTTP 503. Bij ongeldige configuratie, bijvoorbeeld conflicterende routes, worden alle publicaties tijdelijk geblokkeerd. Na herstel hervat de server het publiceren automatisch.
