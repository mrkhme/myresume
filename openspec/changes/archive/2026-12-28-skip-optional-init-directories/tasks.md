# Tasks

## 1. Werkmap initialiseren

- [x] 1.1 Beperk de mappenlijst in `internal/workspace/init.go` tot de doelmap en `templates/` en verwijder het achterhaalde commentaar. Pas de tests in `init_test.go` aan voor nieuwe en herhaalde initialisatie, ook met setup. Controleer met `go test ./internal/workspace ./internal/cli` dat optionele paden ongemoeid blijven, vereiste padconflicten blijven falen en de voorbeeldbuild werkt.
- [x] 1.2 Pas de mapstructuur in `README.md` aan. Controleer dat de voorbeelden in `README.md` en `docs/SERVE.md` het aanmaken van `resumes/` vermelden vóór het kopiëren van CV’s.

## 2. Verificatie

- [x] 2.1 Bouw vanaf de projectroot met `go build -o bin/ ./cmd/myresume` en controleer dat `./bin/myresume.exe version` op Windows of `./bin/myresume version` elders `dev` meldt. Voer `init` tweemaal uit in een tijdelijke werkmap, controleer de inhoud en vink daarna het item in `docs/ROADMAP.md` af.
