# Design

## Context

GitHub Actions is ingeschakeld voor mrkhme/myresume. De repository heeft nog geen workflow. De Go-module legt de toolchain vast en `cmd/myresume` heeft al linkervariabelen voor releasegegevens. De bestaande integratietest bouwt zelf een lokale executable.

## Goals / Non-Goals

Maak dezelfde geteste bronversie beschikbaar op meerdere platforms. Houd stabiele releases, Docker-publicatie en vervanging van de geïnstalleerde CLI gescheiden van deze workflow.

## Decisions

1. **Controles.** Gebruik `.github/workflows/ci.yml` met `push` en `pull_request` voor main. Beperk rechten tot `contents: read`, geef geen secrets door en gebruik vastgezette actions. Selecteer Go via `go.mod`. Voer op Linux gofmt, go mod tidy -diff, go mod verify, go vet en een vastgezette govulncheck uit. Draai go test op Windows en macOS, go test -race op Linux. Laat alle platforms hun resultaat melden bij één mislukking.
2. **Builds.** Laat een Linux-job na alle controles vanuit dezelfde checkout vijf binaries bouwen met CGO uit en `-trimpath`. Gebruik voor de linkervariabelen `dev-` met de eerste twaalf tekens van de geteste SHA, de volledige SHA van HEAD en één gedeelde UTC-tijd in RFC 3339. Bij pull requests kan HEAD de geteste mergecommit zijn. Controleer alle vijf bestanden en checksums vóór upload.
3. **Download.** Gebruik artifactnamen `myresume-<goos>-<goarch>`. Lever voor Windows de exe en SHA256SUMS rechtstreeks in het GitHub-archief. Bundel beide voor Unix in tar.gz zodat het uitvoerrecht behouden blijft. Zet de bewaartermijn op 14 dagen. Documenteer het uitpakken voor zowel de browser als gh, dat zelf de buitenste zip uitpakt.
4. **Selectie.** Gebruik voor de laatste gecontroleerde main-build `gh run list -R mrkhme/myresume -w ci.yml -b main -e push -s success -L 1 --json databaseId,headSha`. Download op expliciet run-ID in een nieuwe map en controleer de SHA vóór ingebruikname. Kies bij een lege lijst of verlopen artifact geen willekeurige andere run.
5. **Updates.** Verplaats de planning van `myresume update` naar vóór de eerste release. Bepaal in een eigen change of een expliciet ontwikkelkanaal de login en vervaldatum van GitHub-artifacts waard is. Stabiele installaties mogen nooit stilzwijgend een PR-build ontvangen. Houd rekening met pakketbeheerders en herstel bij een mislukte vervanging.

## Risks / Trade-offs

- Crosscompilatie bewijst geen werking op alle architecturen. Test gedownloade amd64-binaries op Windows en Linux en onderscheid in de documentatie gebouwde van uitgevoerde doelen.
- Een meegestuurde checksum detecteert beschadiging. Controleer daarnaast repository, workflow en herkomst van de commit. Gebruik alleen geslaagde main-pushes voor de standaard downloadprocedure.
- Het bestaande ontwikkelhandboek koppelt CI aan release-PR's. Corrigeer die passage bij invoering van de workflow zodat er geen onbedoelde release ontstaat.
