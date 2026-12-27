# Tasks

## 1. Controles

- [ ] 1.1 Maak `.github/workflows/ci.yml` voor pushes en pull requests naar main met minimale rechten en vastgezette actions. Valideer de workflow met actionlint en controleer de triggers.
- [ ] 1.2 Voeg gofmt, modulecontrole, go vet en govulncheck toe. Controleer met een tijdelijke ongeformatteerde kopie dat een afwijking de controle laat falen.
- [ ] 1.3 Draai de tests op Windows, Linux en macOS met de Go-versie uit go.mod en racecontrole op Linux. Verifieer in de workflow dat falende tests de build blokkeren.

## 2. Ontwikkelbuilds

- [ ] 2.1 Bouw de vijf doelen met dezelfde commit en UTC-bouwtijd. Controleer de doelarchitectuur en metadata per binary met `go version -m` en voer de lokale versieopdracht uit.
- [ ] 2.2 Maak en controleer SHA256SUMS per platform. Test de Unix-archieven door ze uit te pakken en het uitvoerrecht te controleren. Controleer de inhoud van de Windows-download.
- [ ] 2.3 Upload na geslaagde controles vijf afzonderlijke artifacts met een bewaartermijn van veertien dagen. Valideer de volledige workflow en controleer dat geen tags of releases worden gemaakt.
- [ ] 2.4 Documenteer in DEVELOPMENT.md de browserroute en gh-commando's voor Windows en Linux, inclusief runselectie, uitpakken en checksumcontrole. Controleer dat de voorbeelden een succesvolle push naar main selecteren.
- [ ] 2.5 Werk ROADMAP.md bij. Controleer dat een eigen change voor `myresume update` vóór de eerste release staat ingepland en dat het onderscheid tussen CI en releaseautomatisering in beide documenten klopt.

## 3. Praktijktest op GitHub

- [ ] 3.1 Push de workflow naar main, volg de run tot voltooiing en controleer de drie testplatforms, alle vijf artifactnamen en de vervaldata via GitHub.
- [ ] 3.2 Download de twee amd64-builds via de gedocumenteerde procedure. Controleer op Windows en in een Linux-container zonder netwerk de checksums, `--help` en `version`. Vergelijk beide commits met de SHA van de run.
