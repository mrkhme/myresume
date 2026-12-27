# Tasks

## 1. Markdown weergeven na introduce-template-types

- [x] 1.1 Registreer modern-md en verwerk index.md en components/*.md. Test het voorbeeld, lokale voorrang, extra velden, lege secties en gelijkwaardige uitvoer met en zonder --flat.
- [x] 1.2 Zet dezelfde tekst veilig om naar zelfstandige HTML met vaste opmaak. Test koppen, nadruk, letterlijke namen, scripts, afbeeldingen, onveilige links en genegeerde CSS en print.html.
- [x] 1.3 Beschrijf in docs/TEMPLATES.md welke velden en opmaak beschikbaar zijn en controleer het voorbeeld met de renderertests.

## 2. Formaten bouwen

- [x] 2.1 Accepteer md in de configuratie en valideer combinaties in build. Test de voorrang van vlaggen, omgeving en configuratie, de bestaande standaard en afwijzing van md met een HTML-template.
- [x] 2.2 Koppel de Markdown-renderer aan build, PDF en de bestaande uitvoercontroles. Test afzonderlijke en gecombineerde formaten, ontbrekende Chromium, bescherming van invoer en behoud van bestanden bij renderfouten.
- [x] 2.3 Werk CLI-hulp en README.md bij. Controleer de gedocumenteerde build met modern-md voor YAML en JSON zonder Chromium voor md en html.

## 3. Integratie

- [x] 3.1 Voer `go test ./...` uit en controleer na setup met `myresume build --template modern-md --format md,html,pdf` de drie bestanden op dezelfde secties, volgorde en opmaak.
