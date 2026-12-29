# Tasks

## 1. DOCX lezen en indelen

- [x] 1.1 Lees begrensde DOCX-inhoud als geordende blokken. Test gesplitste woorden, kopteksten, tabellen, externe verwijzingen, kapotte en te grote pakketten zonder netwerk.
- [x] 1.2 Herken de vijf secties. Vergelijk voor Nederlandse en Engelse testdocumenten alle velden, volgorde, datums en relaties met verwachte CV's. Test losse periodes en documenten zonder herkenbare velden.

## 2. YAML en CLI

- [x] 2.1 Serialiseer met afzonderlijke REVIEW-regels en valideer de bytes. Test meerregelige broninhoud, YAML-tekens, ongeldige waarden en herlezen zonder extra velden.
- [x] 2.2 Voeg import en hulp toe. Test exclusief schrijven, schrijffouten, gelijktijdige doelen, stilte, telling en foutmeldingen zonder persoonsgegevens.
- [x] 2.3 Documenteer invoergrenzen, gevoelige opmerkingen en handmatige controle. Voer het voorbeeld uit in een lege map en controleer met myresume validate en `go test ./...`.
