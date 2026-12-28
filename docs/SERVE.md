# CV's lokaal publiceren

Start `myresume serve` in een map met `resume.yaml` en open [het CV](http://127.0.0.1:8080/). Zonder `publications` volgt de homepage de effectieve standaardbron en template. De door `init` gemaakte configuratie kiest expliciet `resume.yaml` en `modern`. Gebruik `publications: []` om alle routes uit te schakelen.

Een eigen lijst vervangt de standaardroute. Maak eerst de map `resumes/` aan. Kopieer `resume.yaml` bijvoorbeeld naar `resumes/dev.yaml` en `resumes/advies.yaml`. Stel in `config.yaml` de gewenste publicaties in.

```yaml
builds:
  - {name: default, template: modern, formats: [html]}
server:
  host: 127.0.0.1
  port: 8080
  cache: true
publications:
  - path: /developer
    resume: resumes/dev.yaml
  - path: /advies
    resume: resumes/advies.yaml
    template: modern
```

Start in de werkmap met `myresume serve`. Open [de eerste pagina](http://127.0.0.1:8080/developer) of [de tweede pagina](http://127.0.0.1:8080/advies). Stop de server met Ctrl+C. Een andere werkmap of tijdelijke poort kies je bijvoorbeeld met `myresume serve -c demo/config.yaml --port 8081`.

## Routes en toegang

- Alleen de publicatiepaden en hun downloads accepteren GET en HEAD. De werkmap zelf is geen webmap. Met `publications: []` geeft iedere route 404.
- Kies een uniek pad dat met `/` begint. Vermijd een afsluitende slash, dubbele slashes, puntsegmenten, backslashes, procentcodering, query's en fragmenten. De homepage `/` mag een eigen publicatie krijgen.
- Voeg `/download` toe voor een PDF-bijlage, bijvoorbeeld `/developer/download` of `/download` voor de homepage. Houd dit pad vrij. Een conflict verhindert het starten.
- Het standaardadres is lokaal. De server biedt geen authenticatie of TLS. Ook een UUID is geen toegangsbewijs. Met een ander luisteradres kunnen anderen mogelijk alle gepubliceerde gegevens lezen. Gebruik alleen vertrouwde templates en controleer per CV wat zichtbaar wordt.

## Versies en cache

Je kunt per publicatie een laatste zichtbare dag opgeven met `expires: "2027-03-31"` op hetzelfde niveau als `path`. Zet de datum tussen aanhalingstekens. In dit voorbeeld geven de pagina en de download vanaf 1 april 2027 om 00:00 UTC een 404, ook als de PDF al in de cache staat. Zonder `expires` blijft de publicatie beschikbaar.

De server valideert alle gepubliceerde CV's bij het starten en bereidt de HTML- en printweergaven tegelijk voor. Een PDF ontstaat pas bij de eerste download. Ontbreekt Chromium, dan geeft die aanvraag HTTP 503. Voer lokaal `myresume setup` uit en probeer opnieuw. Een HTTP-aanvraag installeert niets.

Per publicatie bewaart de server een geslaagde PDF in het geheugen. Met `server.cache: false` ontstaat bij iedere download een nieuwe PDF van dezelfde vastgelegde versie. Gewijzigde bestanden worden pas na herstart zichtbaar.

De server vergelijkt de systeemklok bij elk nieuw verzoek met de einddatum, ook zonder `--watch`. Controleer daarom de klok. Een lopende download kan nog afronden. Eerdere kopieën blijven bestaan. Een verlopen publicatie blijft haar routes reserveren en haar bron moet geldig blijven. Een aangepaste einddatum geldt na herstart of zodra `--watch` de gewijzigde configuratie heeft geladen.

## Wijzigingen volgen

Met `myresume serve --watch` controleert de server iedere seconde de configuratie, gepubliceerde CV's, templates en via templatefuncties geladen lokale afbeeldingen en stylesheets. Alleen gewijzigde publicaties krijgen een nieuwe weergave en verliezen hun PDF-cache. Ververs de browser zelf. Start opnieuw om wijzigingen van host of poort toe te passen.

De server merkt ook op wanneer je in `components/` van een gebruikte template een HTML-bouwblok toevoegt, wijzigt of verwijdert. Dit geldt voor zowel de webversie als de afdruk.

Wordt één CV of template ongeldig, bijvoorbeeld doordat een vereist bouwblok ontbreekt, dan geeft de bijbehorende publicatie tijdelijk HTTP 503. Bij ongeldige configuratie, bijvoorbeeld conflicterende routes, worden alle publicaties tijdelijk geblokkeerd. Na herstel hervat de server het publiceren automatisch.
