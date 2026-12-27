# Tasks

## 1. CLI-uitvoer en tips

- [x] 1.1 Deel uitvoerniveau en blokopmaak per aanroep. Test stdout, stderr, stille modus, verbose en foutpaden en beschrijf de niveaus in README.
- [x] 1.2 Selecteer maximaal één toepasselijke tip bij interactief succes, ook voor validate, template init en setup. Test kandidaten, voorrang en omleiding en documenteer tipgedrag.

## 2. Werkmap en build

- [x] 2.1 Rapporteer werkelijke aanmaak en vervolgstappen vanuit init. Test nieuwe en bestaande bestanden met en zonder PDF en toon een eerste start in README.
- [x] 2.2 Toon effectieve buildkeuzes en verbose details. Test overrides, lokale templates, automatische formaten en achtergebleven PDF en documenteer de uitvoer.

## 3. Server

- [x] 3.1 Toon serverblok en downloadpaden in CLI en README. Test homepage, eigen pad, UUID, verlopen en lege publicaties en ontbrekend Chromium zonder vooraf te renderen.
- [x] 3.2 Meld watch-overgangen, herstartadvies en verbose cachedetails. Test uitval, herstel, stille modus en uitblijven van herhalingen en beschrijf watch in README.

## 4. Integratie

- [x] 4.1 Voer `go test ./...` en `openspec validate --all --strict` uit. Bouw met `go build -o bin/ ./cmd/myresume` en controleer dat de lokale versie `dev` meldt.
