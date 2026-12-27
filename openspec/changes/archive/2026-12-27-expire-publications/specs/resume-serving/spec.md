## ADDED Requirements

### Requirement: Beschikbaarheid tot en met de einddatum
De server MUST bij aanvang van ieder verzoek met een geldige routetabel vanaf 00:00 UTC op de dag na `expires` de pagina en de download als onbekende routes behandelen (404). Dit geldt ook zonder `--watch`. Een verlopen route MUST geen CV-inhoud, PDF-bijlage of renderopdracht opleveren. De bestaande validatie van bronnen en routeconflicten blijft gelden.

#### Scenario: PDF in de cache
- **WHEN** op 31 maart 2027 om 23:59 UTC een PDF van een publicatie met `expires: "2027-03-31"` is gedownload en op 1 april om 00:00 UTC dezelfde pagina en download via GET en HEAD worden opgevraagd
- **THEN** geven beide routes 404 zonder herstart of bestandswijziging en blijft een tweede publicatie zonder einddatum bereikbaar

#### Scenario: Verlopen bij opstarten
- **WHEN** de homepage al is verlopen bij het starten en Chromium ontbreekt
- **THEN** geven zowel `/` als `/download` 404 zonder poging om een PDF te maken

#### Scenario: Einddatum wijzigen
- **WHEN** de beheerder met `--watch` de einddatum vervroegt naar gisteren en later verlengt tot morgen
- **THEN** verdwijnen en herstellen beide routes na elke bijbehorende herlaadactie terwijl de PDF-cache van andere publicaties intact blijft
