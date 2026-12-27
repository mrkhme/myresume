# Tasks

## 1. Werkmap inrichten

- [ ] 1.1 Maak de vaste structuur in `internal/workspace`. Controleer in tijdelijke mappen de exacte inhoud, inclusief een genest pad met spaties en een absoluut pad.
- [ ] 1.2 Voeg minimale YAML en het fictieve voorbeeld toe. Parse beide varianten in tests en controleer dat alleen het voorbeeld naam en werkervaring bevat.
- [ ] 1.3 Controleer vooraf op typeconflicten en links en maak bestanden exclusief aan. Test dat een conflict geen wijzigingen veroorzaakt en geen link naar een externe map wordt gevolgd.
- [ ] 1.4 Test herhaald initialiseren met en zonder voorbeeld. Vergelijk bestaande CV-, configuratie- en Git-bestanden byte voor byte en controleer herstel van ontbrekende mappen.

## 2. CLI en documentatie

- [ ] 2.1 Registreer `init <map>` met `--example` in Cobra. Test de roothelp, `init --help` en foutmeldingen bij ontbrekende, lege en overtollige argumenten zonder schrijfacties.
- [ ] 2.2 Breid de executabletest uit met `init .` en een nieuwe map. Controleer exitcodes, stderr, werkmapinhoud en dat de gebruikersmap buiten het doel ongewijzigd blijft.
- [ ] 2.3 Beschrijf in README hoe een gebruiker een nieuwe of bestaande map initialiseert. Voer de voorbeelden uit in tijdelijke mappen en verifieer dat er niets wordt gepubliceerd.

## 3. Werkmapconfiguratie

- [ ] 3.1 Voeg getypeerde instellingen en defaults toe aan `internal/config`. Test ontbrekende lokale configuratie, een ontbrekend expliciet bestand en een nieuw gegenereerde `config.yaml`.
- [ ] 3.2 Valideer YAML en bekende velden. Test ongeldige versies, typen, poorten, formaten, onbekende sleutels en ontbrekende publicatievelden. Controleer bestandsnaam en veldpad in de fout.
- [ ] 3.3 Test voorrang per instelling met CLI, omgeving, publicatie, werkmap en defaults. Controleer ook expliciete false-waarden, gescheiden aanroepen en ongewijzigde bestanden.
- [ ] 3.4 Test padresolutie met verschillende aanroep- en configuratiemappen, relatieve en absolute paden. Documenteer de instellingen en controleer de voorbeelden met de lezer.

## 4. Integratie

- [ ] 4.1 Test hulp en lokale versie-informatie in een werkmap met ongeldige YAML. Controleer dat beide offline blijven werken en niets wijzigen.
- [ ] 4.2 Voer gofmt, go mod tidy -diff, go vet en go test uit. Controleer de CI-resultaten op Windows, Linux en macOS en werk de opgeleverde roadmapregels bij.
