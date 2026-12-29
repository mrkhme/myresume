# Tasks

## 1. Configuratie

- [x] 1.1 Lees de downloadinstellingen en documenteer de voorrang in `docs/SERVE.md`. Test standaardwaarden, beide overschrijvingen, impliciete homepage, omgevingswaarde, ongeldige typen en YAML-volgorde met `go test ./internal/config`.

## 2. Server en CLI

- [x] 2.1 Pas de routecontrole toe vóór PDF-generatie en cachegebruik. Test GET, HEAD, conflicten, verloop, ontbrekend Chromium en gericht aan- en uitzetten met `--watch` in `go test ./internal/server`. Documenteer 404 en 503.
- [x] 2.2 Voeg de toegankelijke zwevende link toe aan geserveerde HTML. Test eigen paden, escaping, HTML-fragmenten, gelijke GET- en HEAD-lengte en ongewijzigde exports. Controleer de knop op smal scherm, met toetsenbord en in afdrukvoorbeeld en PDF. Beschrijf het schermgedrag in `docs/SERVE.md`.
- [x] 2.3 Werk serverstatus, help en README bij. Controleer gemengde instellingen, ontbrekend Chromium, volledig uitgeschakelde downloads en afgeschermde routes met `go test ./internal/cli`.

## 3. Integratie

- [x] 3.1 Draai `openspec validate --all --strict` en `go test ./...`. Bouw met `go build -o bin/ ./cmd/myresume` en controleer dat `./bin/myresume.exe version` op Windows of `./bin/myresume version` elders `dev` meldt.
