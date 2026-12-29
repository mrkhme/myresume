# Proposal

## Why

Wie een eigen lettertype of achtergrondafbeelding gebruikt, moet het bestand nu zelf in CSS insluiten. RM-097 laat templatebouwers gewone relatieve CSS-verwijzingen gebruiken en houdt het resultaat offline bruikbaar.

## What Changes

- Verwerk in lokale stylesheets die HTML-templates via `style` laden de relatieve `url(...)`-verwijzingen naar WOFF2, WOFF, TTF, OTF en de bestaande rasterformaten PNG, JPEG, GIF en WebP. Reken vanaf het CSS-bestand.
- Sluit de bestanden in voor zelfstandige HTML, geserveerde pagina’s en PDF-invoer. Schrijf ze bij `site` als losse bestanden met verplaatsbare verwijzingen.
- Laat `serve --watch` wijzigingen in de gebruikte bestanden volgen.
- **BREAKING** Eerder doorgelaten CSS-verwijzingen naar ontbrekende, ongeldige, externe of buiten de template gelegen bestanden geven nu een fout. Bestaande data-URL’s en lokale fragmenten blijven intact.
- Geen nieuwe templatefunctie, verwerking van inline CSS, externe downloads of recursieve stylesheetimports.

## Capabilities

### New Capabilities

Geen.

### Modified Capabilities

- `resume-templates` verwerkt lokale bestanden in CSS voor scherm en afdruk.
- `resume-export` houdt de statische website verplaatsbaar.
- `resume-serving` volgt de extra bestanden per publicatie.

## Impact

Raakt de bestaande verwerking in `internal/render`, controles voor PDF, site en server en de templatehandleiding. De lopende DOCX- en downloadwijzigingen hebben geen vereiste volgorde met RM-097.
