# PDF-renderer

Voer eenmalig uit met toegang tot internet.

```sh
myresume setup
```

De opdracht haalt Chrome Headless Shell 159.0.8154.112 op bij
[Chrome for Testing](https://googlechromelabs.github.io/chrome-for-testing/).
De CLI controleert de SHA-256 van het ZIP-bestand en de uitgepakte inhoud.
De installatie staat onder `~/.myresume/bin/`. Op Windows verwijst `~` naar
het gebruikersprofiel. Een volgende `setup` controleert de installatie en
slaat de download over als die intact is. Een beschadigde installatie blijft
na herstel bewaard naast de nieuwe installatie in een map met `.old-` in de naam.

Er zijn downloads vastgelegd voor Windows x64, Linux x64 en arm64 en macOS
x64 en arm64. Op Linux moeten de systeemlibraries van Chromium en ondersteuning
voor de sandbox aanwezig zijn. Gebruik een gewone gebruikersaccount. Ontbrekende
systeempakketten installeert de CLI niet.

## Offline export

Alleen `myresume setup` en `myresume init <map> --setup` kunnen de renderer downloaden.
Zonder vaste formaten kiest `build` HTML en voegt bij een intacte installatie
PDF toe. Expliciete PDF-export controleert de installatie
en geeft bij ontbrekende of beschadigde bestanden een hersteladvies. HTML en
validatie werken zonder deze installatie.

Gebruik voor PDF een zelfstandig, vertrouwd template met inline CSS en
eventueel afbeeldingen of lettertypen via `data:`. De afdrukpagina blokkeert
scripts en externe stijlen, afbeeldingen en lettertypen. De renderer schrijft
HTML, profiel en PDF tijdelijk in een eigen map per omzetting en ruimt deze na
afloop op. De afdruktijd is begrensd op 45 seconden.

## Ontwikkeling

De platformnamen en controlesommen staan in `internal/chromium/setup.go`.
Controleer bij een versie-update alle vijf officiële ZIP-bestanden opnieuw.
De tweede SHA-256 per platform dekt de gesorteerde regels met relatief
bestandspad, een spatie, de SHA-256 van het bestand in kleine hexletters en
een LF. Gebruik schuine strepen en laat de buitenste archiefmap weg.

De normale tests gebruiken uitsluitend een lokale testserver. Gebruik een
tijdelijk gebruikersprofiel en voer onderstaande controles uit voor een
echte installatie. De eerste test mag een download starten.

```powershell
$env:MYRESUME_TEST_SETUP = '1'
go test -count=1 -run TestSetupIntegration ./internal/chromium
Remove-Item Env:MYRESUME_TEST_SETUP
$env:MYRESUME_TEST_PDF = '1'
go test -count=1 -run 'TestPDFIntegration|TestMVP' ./internal/chromium ./internal/cli
Remove-Item Env:MYRESUME_TEST_PDF
```

`TestMVP` bouwt twee fictieve CV's en controleert met een lokale HTTP-server
de downloads, cache, printweergave en afscherming van de werkmap.
