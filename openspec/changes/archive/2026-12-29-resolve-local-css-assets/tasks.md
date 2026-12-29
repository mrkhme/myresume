# Tasks

## 1. Lokale CSS-verwijzingen

- [x] 1.1 Verwerk URL’s via `style` en begrens bestandstoegang tot de template. Test in `internal/render` alle ondersteunde typen, CSS-syntaxis, behoud van bestaande data-URL’s, ongeldige inhoud, ontbrekende bestanden, imports, netwerkpaden en ontsnapping via paden of symlinks.
- [x] 1.2 Sluit de bronnen in voor scherm en afdruk. Documenteer voorbeelden en migratie in `docs/TEMPLATES.md`. Controleer zelfstandige HTML en een echte Chromium-PDF met herkenbaar font en achtergrond, ook bij een aparte printtemplate.

## 2. Website en server

- [x] 2.1 Schrijf CSS-bronnen via de bestaande site-export en beschrijf de relatieve paden in de templatehandleiding. Test een verplaatste site, gelijke bestandsnamen, uitsluitend gebruikte bronnen en geen gedeeltelijke uitvoer via `go test ./internal/render ./internal/cli`.
- [x] 2.2 Registreer de bestanden voor bewaking en werk `docs/SERVE.md` bij. Test inhoudswijzigingen van gelijke grootte, verwijderen, herstel en behoud van de overige PDF-caches met `go test ./internal/server`.

## 3. Integratie

- [x] 3.1 Draai `openspec validate --all --strict` en `go test ./...`. Bouw met `go build -o bin/ ./cmd/myresume` en controleer dat `./bin/myresume.exe version` op Windows of `./bin/myresume version` elders `dev` meldt.
