# Tasks

Groepen 1 en 2 kunnen tegelijk starten met de functieafspraak uit design.md. A houdt de aanroep van de renderer apart tot groep 3. Alleen A werkt de gedeelde takenlijst bij op basis van de testresultaten van beide agents.

## 1. Agent A — CLI en opslag

- [x] 1.1 Voeg in `internal/cli` de opdracht en hulp voor `build [bestand]` toe. Test argumenten, bronkeuze, `-c`, ontbrekende standaardbron, validatiefouten en de vermelding dat alleen HTML wordt gebouwd.
- [x] 1.2 Implementeer de opslag van gerenderde bytes. Test in tijdelijke mappen het aanmaken, vervangen, conflicten met invoerbestanden, opruimen bij fouten en behoud van overige bestanden.
- [x] 1.3 Documenteer in de README de voorbeeldbuild, vervanging van `index.html` en genegeerde formaatkeuze. Controleer de tekst tegen de opdrachthulp.

## 2. Agent B — HTML en templates

- [x] 2.1 Implementeer in `internal/render` templatekeuze en rendering volgens design.md. Test de zoekvolgorde met een geïsoleerde gebruikersmap, het teruggegeven pad, onveilige namen, ontbrekende en defecte templates, escaping en extra velden.
- [x] 2.2 Lever `modern/index.html` ingebed met inline CSS. Test met fictieve gegevens de standaardsecties, een leeg profiel, ontbrekende velden en het weglaten van ongevraagde extra gegevens.
- [x] 2.3 Beschrijf in `docs/TEMPLATES.md` de zoekvolgorde, vertrouwde templates en veldtoegang. Controleer het voorbeeld met `go test ./internal/render`.

## 3. Agent A — integratie na beide groepen

- [x] 3.1 Koppel de opdracht aan de renderer en test via de CLI de volledige route van voorbeeldwerkmap en los JSON-bestand naar HTML, inclusief `[pdf]`, een eigen template en behoud van de vorige pagina bij fouten.
- [x] 3.2 Voer `go test ./...` en `openspec validate --all --strict` uit. Volg de README in een schone tijdelijke map zonder Chromium en controleer de voorbeeldpagina offline in de browser.
- [x] 3.3 Werk na verificatie de roadmap bij. Splits gecombineerde punten zodat PDF, CV-terugschrijven, publicaties en nieuwe vlaggen open blijven.
