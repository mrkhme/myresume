# Design

## Context

`Run` bepaalt al of beide kanalen terminals zijn. `init` schrijft eerst de werkmap naar stdout en daarna de toelichting naar stderr. `doctor` deelt de tabelopmaak maar schrijft zijn rapport naar stdout. Cobra kan hulp en fouten tonen vóór de normale opdrachtlogica.

## Goals / Non-Goals

Behoud de kanaalscheiding, afscherming van persoonsgegevens, bestaande tipselectie en directe uitvoer van de server. Voeg geen terminalbibliotheek, kleurcodes of nieuwe vlag toe.

## Decisions

- Regel de buitenste witruimte per aanroep in `Run`. Begin pas bij de eerste werkelijke uitvoer en sluit af op het laatst gebruikte kanaal. Zo blijven lege kanalen leeg, ook bij hulp en fouten. Laat stille en omgeleide uitvoer volledig ongemoeid.
- Geef de bestaande feedbackfuncties expliciete groepen en het soort melding mee. Plaats symbolen vóór de titel of de melding, buiten de uitgelijnde labels. Behoud één kolombreedte over de groepen heen. Sluit het startoverzicht van `serve` af vóór de server wacht. Buffer geen volledige sessie.
- Gebruik de bestaande terminalcontrole voor de witruimte. Sta symbolen alleen toe bij positieve aanwijzingen voor Unicode, zoals Windows Terminal via `WT_SESSION` of een effectieve UTF-8-locale op Unix (`LC_ALL`, `LC_CTYPE`, `LANG` in die volgorde). Geef `TERM=dumb` en `--no-color` voorrang. Kies bij twijfel gewone tekst, ook als vlagverwerking voortijdig faalt.
- Gebruik het bestaande onderscheid tussen een nieuw voorbeeld en een behouden werkmap voor 🎉. Plaats ⚠ bij de bestaande waarschuwing in het rapport van `doctor`. Laat technische logs, bestandsnamen, lijstregels en afzonderlijke watch-meldingen vrij van versiering.

### Voorbeeld van een eerste start zonder PDF

```text
PS C:\Projects> myresume init demo

Workspace ready: demo

🎉 Your first CV is ready!

  Created       config.yaml, resume.html, resume.yaml
  Work from     demo

  Edit          resume.yaml
  Rebuild       myresume build
  Live preview  myresume serve --watch

PS C:\Projects>
```

## Risks / Trade-offs

- Een UTF-8-terminal kan een onvolledig lettertype hebben → vermeld `--no-color` als handmatige terugval in de hulp en README.
- Witregels tussen tabelgroepen kunnen de uitlijning van `tabwriter` onderbreken → controleer met labels van ongelijke lengte en test de gecombineerde uitvoer van beide kanalen.
