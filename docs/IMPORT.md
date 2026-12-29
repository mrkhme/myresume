# Scans en oudere Word-bestanden importeren

## PDF met scanpagina's

Installeer Poppler met `pdftoppm`, Tesseract en de taalgegevens `nld` en `eng`.
Controleer met `tesseract --list-langs` of beide talen beschikbaar zijn.
De programma's moeten vindbaar zijn via PATH. myresume downloadt ze niet.

```sh
myresume import scan.pdf --ocr -o scan.yaml
myresume validate scan.yaml
```

Alleen pagina's zonder bruikbare tekstlaag gaan naar OCR. Controleer ook
afbeeldingen op pagina's die al tekst bevatten. De importer leest geen
handschrift en corrigeert geen bestaande tekstlaag. Zonder `--ocr` stopt
de import bij de eerste benodigde scanpagina.

Elke herkende scanpagina krijgt een controlepunt. Een woord met een
Tesseract-score onder 80 zet de betreffende cel of regel apart. In een
proef met Nederlandse en Engelse tekst op twee scanpagina's las Tesseract
5.3.4 de namen en koppen met scores boven 90 en een streepje in een
periode met 79,3. Dit is een voorlopige grens. Controleer ook datums die
geen waarschuwing kregen. De limiet per pagina is 45 seconden met maximaal
3000 pixels aan de langste zijde. Bij falen blijft het doel vrij.

## Oud binair Word-formaat

Sla het document op Windows en macOS eerst lokaal op als DOCX. Hetzelfde
geldt voor Linux zonder isolatie, voor beveiligde bestanden en voor andere
Word-formaten dan het binaire Word 97–2003-formaat.

```sh
myresume import oud.doc -o nieuw.yaml
myresume validate nieuw.yaml
```

Directe conversie vereist Linux met gebruikers- en netwerknaamruimten,
Bubblewrap (`bwrap`) en LibreOffice Writer onder `/usr/bin/soffice` met
configuratie in `/etc/libreoffice`. De invoerlimiet is 16 MiB. De conversie
gebruikt een tijdelijk profiel met uitgeschakelde macro's en linkupdates,
een eigen netwerknaamruimte en een kopie van het document. Na maximaal
30 seconden stopt de conversie. Er is geen uitwijk naar een desktopprofiel.

De lokale proef op Linux amd64 met Bubblewrap 0.9.0 en LibreOffice 24.2.7.2
gaf voor een synthetisch DOC en de bijbehorende DOCX identieke YAML. Het
e-mailadres uit de koptekst bleef behouden en de tekst uit het tekstvak
kwam in een controlepunt. Een controle in dezelfde sandbox vóór het starten
van Writer bevestigde dat alleen de loopbackinterface zichtbaar was,
de thuismap en een tweede document buiten de werkmap ontbraken en
`DisableMacrosExecution=true` en `Writer/Content/Update/Link=2` in het
nieuwe profiel stonden. Bij een tweede proef met een gekoppeld tekstbestand
bleef de opgeslagen tekst staan en werd de gewijzigde externe tekst niet
ingelezen. Windows en macOS weigeren directe conversie.
Vergelijk het resultaat met de bron omdat Word
bij conversie tekst of opmaak kan verliezen.
