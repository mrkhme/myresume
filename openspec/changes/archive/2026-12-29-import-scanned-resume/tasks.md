# Tasks

## 1. Lokale tekstherkenning na import-pdf-resume

- [x] 1.1 Verwerk geselecteerde pagina’s met Poppler en Tesseract. Test ontbrekende software en taalgegevens, annulering, limieten, veilige foutmeldingen en opruimen bij elke uitkomst met vervangende testprocessen.
- [x] 1.2 Zet woorden om naar gepositioneerde blokken en controlepunten. Leg met Nederlandse en Engelse testscans de betrouwbaarheidsgrens vast en test dat onzekere datums buiten de CV-velden blijven.

## 2. CLI en controle

- [x] 2.1 Documenteer installatie, beperkingen en `--ocr`. Test dat Word met deze vlag faalt en tekst-PDF’s en opdrachten zonder vlag geen OCR starten.
- [x] 2.2 Controleer met lokale hulpmiddelen een volledige scan en een gemengde PDF op volgorde, controlepunten, ontbreken van duplicaten en geldige YAML. Verifieer dat een mislukte tweede pagina geen gedeeltelijk bestand achterlaat.
