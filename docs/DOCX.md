# Verkenning van DOCX-export

De proef in [tools/docx](../tools/docx/docx_test.go) maakt een klein Word-document
met fictieve gegevens. De CLI ondersteunt nog geen DOCX-export.

## Herhalen

Voer `go test -count=1 ./tools/docx` uit vanuit de projectmap. Met reeds
beschikbare Go-modules werkt dit offline. Om het bestand te bewaren, kies je
een bestaande map. De test maakt een unieke bestandsnaam aan en toont die.

```powershell
$env:MYRESUME_TEST_DOCX_DIR = $env:TEMP
try { go test -count=1 -v ./tools/docx }
finally { Remove-Item Env:MYRESUME_TEST_DOCX_DIR }
```

Op Linux en macOS werkt `MYRESUME_TEST_DOCX_DIR=/tmp go test -count=1 -v ./tools/docx`.

## Uitkomst en resterende proef

De test slaagde op Windows. Het document bevat vier afzonderlijke alinea's
met naam, functietitel, werkgever en functie. De test leest de ZIP en de XML
terug, volgt de verwijzing naar het hoofddocument en controleert de volgorde
en de tekst, inclusief `Zoë & Jan` en `Developer <Go>`. De fictieve privénote
uit `custom` komt in geen van de drie onderdelen voor.

De volgende controle in Word staat nog open.

1. Open het bestand in Word. Het moet zonder herstelmelding openen.
2. Wijzig de titel, voeg een alinea toe en sla het bestand op.
3. Open het resultaat opnieuw en controleer de wijziging, tekstvolgorde
   en speciale tekens. Noteer platform en Word-versie.

## Advies

| Aspect | Directe generatie in Go | Bestaande HTML via Pandoc |
|---|---|---|
| Bewerken | De proef levert reguliere tekstalinea's. Controle in Word staat open. | Controleer conversie van koppen, lijsten en links in Word per template. |
| Sjabloon | Geen Word-sjabloon nodig. De code kiest velden en volgorde. | Onderzoek hergebruik van de printweergave en verlies van CSS-opmaak zonder eigen Word-sjabloon. |
| Offline | De proef gebruikt de Go-standaardbibliotheek voor DOCX. | Vereist een lokale converter en controle op externe bronnen. |
| Onderhoud | Zelf veldmapping, stijlen, media en documentstructuur onderhouden. | Converter per platform beheren en wijzigingen in conversiegedrag testen. |

Werk directe generatie verder uit zodra de Word-proef slaagt. Deze route
past bij één executable en geeft controle over zichtbare gegevens. De proef
toont alleen eenvoudige tekst aan. Bepaal voor productie eerst hoe gebruikers
de zichtbare velden kiezen, zodat een afgeschermd veld uit een HTML-template
niet onbedoeld in Word verschijnt. Test ook lijsten, afbeeldingen, lange CV's
en opmaak over meerdere pagina's. Als bestaande templates leidend moeten
zijn, vergelijk dan eerst dezelfde voorbeelden via Pandoc. Die route is hier
alleen op ontwerp beoordeeld.
