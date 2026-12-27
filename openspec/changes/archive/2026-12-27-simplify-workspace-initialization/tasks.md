# Tasks

## 1. Werkmapinstellingen en server

- [x] 1.1 Pas configuratie en standaardpaden aan en documenteer de optionele configuratie. Test ontbrekende, minimale, ongeldige en expliciet gekozen configuratie, relatieve paden, overrides en validatie van alleen `resume.yaml`.
- [x] 1.2 Leid bij ontbrekende publicaties de route af van de effectieve standaardbron. Werk serve-help en voorbeelden bij. Test `/`, `/download`, afgeschermde YAML, lege en eigen lijsten en herladen met `--watch`.

## 2. Build en Chromium

- [x] 2.1 Deel de lokale installatiecontrole en respecteer expliciete formaten uit CLI, omgeving en YAML. Test zonder netwerk de automatische keuze met ontbrekende, beschadigde en intacte installatie, verplichte PDF en renderfouten.
- [x] 2.2 Deel de voorbereiding van uitvoer met init. Wijzig de HTML-uitvoer en build-help. Test HTML- en Markdown-templates, behoud van niet-geselecteerde bestanden en `site` met `index.html`. Documenteer automatische en vaste formaten.

## 3. Initialisatie

- [x] 3.1 Voeg John Doe en de toegelichte configuratie toe, verwijder `--example` en de oude startstructuur. Test de configuratie tegen de defaults, afwijzing van beide ongewenste opties, JSON Resume-validatie en weergave in HTML en Markdown.
- [x] 3.2 Verbind `init --setup` met de bestaande installatie en genereer de voorbeeldbuild. Test installatie, hergebruik, mislukte download, paden met spaties, conflicten, symlinks, omgevingsvariabelen en herhaling zonder overschrijven.
- [x] 3.3 Actualiseer init- en setup-help, README en roadmap. Controleer de gedocumenteerde voorbeelden voor een schone werkmap en een latere zelfstandige installatie.

## 4. Integratie

- [x] 4.1 Draai de volledige Go-tests en `openspec validate --all --strict`. Controleer in een tijdelijke werkmap de reeks init, validate, build en serve met en zonder config en controleer PDF-uitvoer met een geïnstalleerde renderer.
