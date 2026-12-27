# Tasks

## 1. CLI en renderer

- [x] 1.1 Hernoem de opdracht naar `template`, werk hulp, README en docs/TEMPLATES.md bij en test ongewijzigde lijstuitvoer en afwijzing van de oude naam.
- [x] 1.2 Laad en documenteer `components/*.html`. Test gedeelde definities voor web en afdruk, foutmeldingen en bestaande templates zonder bouwblokken.
- [x] 1.3 Neem bouwblokken op in `--watch` en docs/SERVE.md. Test toevoegen, wijzigen, verwijderen en herstel met twee publicaties en controleer gerichte PDF-cacheverversing.

## 2. Initialisatie

- [x] 2.1 Implementeer `template init <naam> [--flat]` en documenteer beide voorbeelden in docs/TEMPLATES.md. Test de exacte bestanden, eigen templatemap, ongewijzigde configuratie en afwijzing van ongeldige of bestaande doelen.
- [x] 2.2 Vergelijk beide voorbeelden met hetzelfde CV via build en site, inclusief CSS en afdruk zonder `print.html`. Draai `go test ./...` en `openspec validate --all --strict`.
