# Markdown voor CV’s

## Why

Een auteur wil een CV in één tekstbestand kunnen schrijven en ook binnen gestructureerde gegevens woorden kunnen benadrukken. Gewone tekst in bestaande CV’s moet zijn huidige weergave behouden.

## What Changes

- Accepteer een zelfstandig `.md`-bestand met optionele YAML-kop en Markdown-hoofdtekst als profiel.
- Voeg een expliciete templatefunctie voor Markdown in afzonderlijke tekstvelden toe. Laat het ingebouwde template de hoofdtekst van een Markdown-bestand zelf opmaken.
- Beperk de opmaak tot een veilige selectie zonder ingesloten bronnen, actieve HTML of automatische afleiding van CV-secties.

## Capabilities

### New Capabilities

Geen.

### Modified Capabilities

- `resume-validation` leest ook Markdown als één valideerbaar CV.
- `resume-build` accepteert deze bron en bewaart de veilige standaardweergave voor gewone velden.
- `resume-templates` ondersteunt expliciete opmaak voor scherm en afdruk.

## Impact

Raakt de CV-lezer, CLI-hulp, templates, bestaande tests en een lokale Go-parser voor Markdown. Dezelfde lezer en renderer bedienen de server. Batchvalidatie, statische export en DOCX blijven afzonderlijke voorstellen.
