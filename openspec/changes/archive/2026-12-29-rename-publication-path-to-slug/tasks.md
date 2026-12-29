# Tasks

## 1. Publicatieconfiguratie

- [x] 1.1 Ondersteun `slug` en behoud `path` voor bestaande bestanden. Test equivalente routes, ontbrekende en dubbele velden, ongeldige waarden en behoud van bestaande bestanden met `go test ./internal/config ./internal/server`.
- [x] 1.2 Gebruik `slug` in de lokale startconfiguratie, voorbeelden en relevante testgegevens. Beschrijf de overgang in README en de handleiding voor serve. Controleer met `go test ./internal/workspace ./internal/cli` de lokale en gedeelde initialisatie en de bestaande downloadadressen.

## 2. Integratie

- [x] 2.1 Controleer met `openspec validate --all --strict` en `go test ./...`. Bouw met `go build -o bin/ ./cmd/myresume` en verifieer dat `./bin/myresume.exe version` op Windows of `./bin/myresume version` elders `dev` meldt.
