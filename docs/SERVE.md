# CV's lokaal publiceren

Maak twee zelfstandige CV's, bijvoorbeeld `resumes/dev.yaml` en `resumes/advies.yaml`. Voeg in `config.yaml` de gewenste publicaties toe.

```yaml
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

- Alleen de geconfigureerde paden en hun downloads accepteren GET en HEAD. De werkmap zelf is geen webmap. Zonder publicaties geeft iedere route 404.
- Kies een uniek pad dat met `/` begint. Vermijd een afsluitende slash, dubbele slashes, puntsegmenten, backslashes, procentcodering, query's en fragmenten. De homepage `/` mag een eigen publicatie krijgen.
- Voeg `/download` toe voor een PDF-bijlage, bijvoorbeeld `/developer/download` of `/download` voor de homepage. Houd dit pad vrij. Een conflict verhindert het starten.
- Het standaardadres is lokaal. De server biedt geen authenticatie of TLS. Ook een UUID is geen toegangsbewijs. Met een ander luisteradres kunnen anderen mogelijk alle gepubliceerde gegevens lezen. Gebruik alleen vertrouwde templates en controleer per CV wat zichtbaar wordt.

## Versies en cache

De server valideert alle gepubliceerde CV's bij het starten en bereidt de HTML- en printweergaven tegelijk voor. Een PDF ontstaat pas bij de eerste download. Ontbreekt Chromium, dan geeft die aanvraag HTTP 503. Voer lokaal `myresume setup` uit en probeer opnieuw. Een HTTP-aanvraag installeert niets.

Per publicatie bewaart de server een geslaagde PDF in het geheugen. Met `server.cache: false` ontstaat bij iedere download een nieuwe PDF van dezelfde vastgelegde versie. Gewijzigde bestanden worden pas na herstart zichtbaar.

## Wijzigingen volgen

Met `myresume serve --watch` controleert de server iedere seconde de configuratie, gepubliceerde CV's, templates en via templatefuncties geladen lokale afbeeldingen en stylesheets. Alleen gewijzigde publicaties krijgen een nieuwe weergave en verliezen hun PDF-cache. Ververs de browser zelf. Start opnieuw om wijzigingen van host of poort toe te passen.

Wordt één CV of template ongeldig, dan geeft de bijbehorende publicatie tijdelijk HTTP 503. Bij ongeldige configuratie, bijvoorbeeld conflicterende routes, worden alle publicaties tijdelijk geblokkeerd. Na herstel hervat de server het publiceren automatisch.
