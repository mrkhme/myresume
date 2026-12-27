# Design

## Context

De module `github.com/mrkhme/myresume` gebruikt Go 1.27. De ontwikkeltaken verwachten een ingang onder `cmd/myresume`. Er zijn nog geen Go-packages of bestaande gebruikers van een CLI-contract.

## Goals / Non-Goals

Een aanroep moet herhaalbaar zijn binnen één testproces. Houd de grens tussen proces, opdrachten en instellingen klein. Laat werkmapdetectie, `--config`, bestandslezers en toekomstige opdrachten over aan hun eigen changes. Voeg geen lege packages toe.

## Decisions

1. **Proces en opdrachten.** Laat alleen `cmd/myresume` het proces beëindigen. Geef argumenten, stdout, stderr en buildgegevens door aan `internal/cli`. Maak per aanroep een nieuwe Cobra-root. Een gedeelde root zou vlagwaarden tussen tests vasthouden. Gebruik één foutafhandelaar, schakel dubbele Cobra-foutuitvoer uit en voeg een hulpverwijzing toe.
2. **Instellingen.** Gebruik in `internal/config` een lokale Viper-instantie voor de diagnostische opties. Lever gewone Go-waarden aan de CLI. Zo kunnen latere configuratiebronnen worden toegevoegd zonder opdrachten aan een globale Viper-instantie te koppelen. Alleen expliciet opgegeven vlaggen overschrijven instellingen. Laat de huidige aanroep geen werkmap openen.
3. **Diagnostiek.** Stuur een lokale `log/slog`-logger naar stderr. Standaard blijft een geslaagde versieopdracht stil op stderr. Verbose meldt de opdrachtnaam, quiet onderdrukt aanvullende logging. Valideer conflicten vóór uitvoering. Gebruik standaard platte tekst, zodat `--no-color` geen kleurdependency vereist.
4. **Versiegegevens.** Geef de linker via `-X main.version`, `-X main.commit` en `-X main.date` de mogelijkheid releasewaarden te zetten. Gebruik lokaal `dev` en tweemaal `unknown`. Lees Go-versie en platform uit de runtime. Zo blijft de uitvoer onafhankelijk van een lokale Git-installatie, klok en checkout.

## Risks / Trade-offs

- Wisselende Cobra-helptekst kan tests breken. Controleer relevante opdrachten, vlaggen en uitvoerkanalen in plaats van exacte witruimte.
- Een test op opdrachtniveau kan verkeerde procescodes missen. Test ook een gebouwde executable in een tijdelijke map en gebruik op Windows de juiste bestandsextensie.
- Buildmetadata kan afwijken van de uiteindelijke release. Gebruik dezelfde linkervariabelen in de rooktest en de latere releaseconfiguratie.
