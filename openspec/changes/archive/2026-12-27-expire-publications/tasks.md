# Taken

## 1. Configuratie

- [x] 1.1 Lees `expires` per publicatie, documenteer de datum in `docs/SERVE.md` en toets ontbrekende, geldige en ongeldige waarden met `go test ./internal/config`.

## 2. Server

- [x] 2.1 Toets beide routes bij ieder verzoek en controleer met een vaste klok GET, HEAD, middernacht, een gevulde cache, een ontbrekende renderer en een tweede publicatie.
- [x] 2.2 Documenteer herladen en de grenzen van de bescherming. Controleer met `go test ./internal/server` vervroegen, verlengen, herstel, ongewijzigde caches en routeconflicten.
