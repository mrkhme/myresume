# Een CV maken in Word

Kies een ingebouwde template of maak een eigen kopie. De CLI vult een
bewerkbaar DOCX-document offline in. Gebruik in een werkmap met `resume.yaml`
bijvoorbeeld de volgende opdrachten.

```sh
myresume build --template modern-docx --format docx
myresume build --template classic-docx --format docx
myresume template init zakelijk --from classic-docx
myresume build --template zakelijk --format docx
```

De eerste twee opdrachten maken `resume-modern-docx.docx` en
`resume-classic-docx.docx`. Modern gebruikt een links uitgelijnde naam
en donkerblauwe koppen. Classic centreert de naam en plaatst een dunne
zwarte lijn onder elke sectiekop. Bewerk in de kopie
`templates/zakelijk/index.docx` bijvoorbeeld de stijl **CV Section**.
Bouw opnieuw om de aangepaste koppen te zien in `resume-zakelijk.docx`.

Beide ontwerpen gebruiken dezelfde velden. De sectiekoppen zijn Engels.

| Sectie | Velden |
|---|---|
| `basics` | `name`, `label`, `email`, `phone`, `url`, `summary` |
| `work` | `position`, `name`, `startDate`, `endDate`, `summary`, `highlights` |
| `education` | `institution`, `studyType`, `area`, `startDate`, `endDate` |
| `skills` | `name`, `keywords` |
| `languages` | `language`, `fluency` |

## Eigen velden en blokken

Maak een klein voorbeeld met `myresume template init brief --type docx`.
Bewerk `templates/brief/index.docx` in Word en sla het bestand op.
Gebruik gewone tekst in de hoofdtekst en tabelcellen. Kop- en voetteksten
blijven ongewijzigd. Typ bijvoorbeeld `{{.basics.name}}` of
`{{.custom.public}}`. Ontbrekende velden blijven leeg. Markdown blijft
letterlijke tekst. Bij een veld met verschillende opmaak gebruikt de
waarde de opmaak van het eerste teken van de markering.

Elke regel hieronder is een **aparte alinea** in Word. Gebruik Enter.
Maak van de alinea met `{{.}}` een opsomming met de lijstknop in Word.

```text
{{with .basics}}
{{.name}}
{{end}}
{{if .work}}
Werkervaring
{{range .work}}
{{.position}} bij {{.name}}
{{range .highlights}}
{{.}}
{{end}}
{{end}}
{{end}}
```

- `if` toont het blok bij een gevulde waarde en behoudt de huidige context.
- `with` toont het blok bij een gevulde waarde en kiest die als context.
- `range` herhaalt het blok voor elk lijstitem in bronvolgorde.
- `end` sluit het binnenste blok. De grensalinea's verdwijnen.
- `{{.}}` drukt de huidige enkelvoudige waarde af. Selecteer bij objecten
  een veld. Gebruik voor lijsten `range`. Functies, filters, `else` en
  variabelen zijn niet beschikbaar.

Maak voor een herhaalde rij in Word bijvoorbeeld deze tabel. Zet elke
grens in de eerste cel van een eigen rij en laat de andere cellen leeg.
De twee grensrijen verdwijnen. De koprij blijft ook bij een lege lijst staan.

| Vaardigheid | Niveau |
|---|---|
| `{{range .skills}}` | |
| `{{.name}}` | `{{.level}}` |
| `{{end}}` | |

Houd de grenzen binnen dezelfde tabel of dezelfde reeks alinea's.
Bouw daarna met `myresume build --template brief --format docx`.
DOCX vereist expliciet het formaat `docx`. Gebruik voor webpublicaties
een HTML-template.

## Veilig gebruik en grenzen

Gebruik alleen vertrouwde, gewone Word-documenten (.docx). Controleer
voor verzending ook de vaste tekst, lokale afbeeldingen, opmerkingen,
revisies, verborgen inhoud en documenteigenschappen van je template.
Die kunnen in het resultaat blijven staan. Verwijder externe koppelingen
in Word, ook automatisch aangemaakte links bij e-mailadressen en URL's.
Bewaar adressen als gewone tekst en voeg afbeeldingen lokaal in.

De renderer leest het pakket in het geheugen. Hij weigert onder meer
externe relaties, macro's, ingesloten uitvoerbare objecten, Word-velden
en ongeldige of dubbele pakketpaden. Hij voert geen code in de template uit.
Hij ondersteunt de gewone WordprocessingML-indeling van Word. Complexe
constructies zoals tekstvakken met geneste alinea's kunnen worden geweigerd.

| Grens | Maximum |
|---|---|
| DOCX-bestand, invoer en uitvoer | 16 MiB |
| Alle gedecomprimeerde onderdelen samen | 32 MiB |
| ZIP-vermeldingen | 512 |
| XML-diepte en blokdiepte per container | 128 |
| XML-elementen per onderdeel | 200.000 |
| Structuurelementen in de invoer en verwerkingsstappen bij het invullen | elk 100.000 |

## Controle in Word

`go test ./internal/render -run Word` controleert onder meer de ZIP en XML
van de gegenereerde documenten, tekstvolgorde, stijlen, opsommingen,
tabelrijen, lokale kopieën en afwijzing van onveilige invoer.
De [oorspronkelijke proef](../tools/docx/docx_test.go) blijft los uitvoerbaar
met `go test ./tools/docx`.

Op Windows/amd64 bouwde de dev-binary met beide ontwerpen fictieve CV's
met één en met 80 banen. De XML bevatte de laatste functie, twee
lijstitems per baan en geen resterende veldmarkeringen. De naamstijl
lijnde links uit bij Modern en centreerde bij Classic. Bij beide had de
sectiekop de instelling `keepNext` om bij de volgende alinea te blijven.
In een lokale kopie van Modern voegden we de voorbeeldtabel rechtstreeks
aan de XML toe. Beide builds behielden de koprij en gaven de twee
vaardigheden met hun niveau in bronvolgorde weer.

Op de gebruikte Windows-machine was Microsoft Word niet geïnstalleerd.
De volgende handmatige controle staat open voor beide ontwerpen en de
eigen template.

1. Bewerk de template in Word en voeg de voorbeeldtabel toe.
2. Bouw een kort CV en een fictief CV met meerdere pagina's werkervaring.
3. Open de resultaten zonder herstelmelding. Controleer de uitlijning,
   de paginaovergangen bij sectiekoppen en de volgorde van de tabelrijen.
4. Wijzig een alinea, voeg een lijstitem toe en sla op. Open het document
   opnieuw en controleer inhoud en opmaak. Noteer platform, Word-versie en uitkomst.
