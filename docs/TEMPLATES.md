# CV-templates

Kies het template met `templates.default` in `config.yaml`. De standaardnaam is
`modern`. De eerste beschikbare `<naam>/index.html` wint, eerst in
`templates.directory` (standaard `templates/` naast de configuratie), dan in
`~/.myresume/templates/` en tot slot in de ingebouwde templates. Een onleesbaar
of ongeldig gekozen bestand geeft een fout. De naam is één mapnaam.

Gebruik alleen vertrouwde templates. Ze hebben toegang tot het volledige CV en
kunnen scripts en verwijzingen naar externe bronnen bevatten. Het ingebouwde
template gebruikt inline CSS. De opdracht haalt geen externe bestanden op.

## Eigen template

Maak een minimale template met losse bouwblokken en probeer die uit met je CV.

```sh
myresume template init zakelijk
myresume build --template zakelijk --format html
```

In `templates/zakelijk/` vind je `index.html`, `style.css` en de map
`components/` met `header.html`, `summary.html`, `work.html`, `education.html`
en `skills.html`. Verplaats de aanroepen in `index.html` om de volgorde te wijzigen.

Wil je alle HTML in één bestand, gebruik dan `myresume template init brief --flat`.
Je krijgt dezelfde weergave met alleen `index.html` en `style.css`.
Beide opdrachten werken zonder CV, gebruiken `templates.directory` en weigeren
een bestaand doel. Een lokale template met de naam `modern` krijgt voorrang
op de ingebouwde versie.

De opdracht laat `config.yaml` ongemoeid. Wil je `brief` standaard gebruiken,
stel dat dan zelf in.

```yaml
templates:
  default: brief
```

De root van de Go-template is het volledige gevalideerde document.
Gebruik de oorspronkelijke veldnamen, ook voor extra velden, bijvoorbeeld
`custom.motto` en `team` binnen een werkervaring.

```html
<h1>{{.basics.name}}</h1>{{with .custom.motto}}<p>{{.}}</p>{{end}}{{range .work}}{{.team}}{{end}}
```

Tekst wordt automatisch ge-escaped voor de HTML-context. Gebruik `with` om
lege waarden weg te laten en `range` om lijsten in de CV-volgorde te tonen.

## Bouwblokken

De renderer leest automatisch de HTML-bestanden direct onder `components/`
van de gekozen template. Definieer bijvoorbeeld in `components/header.html`
een kop die je in zowel `index.html` als een eigen `print.html` kunt gebruiken.

```html
{{define "header"}}<h1>{{.basics.name}}</h1>{{end}}
```

Roep de kop aan met `{{template "header" .}}`. De punt geeft het CV door.
Je kunt ook later bouwblokken toevoegen aan een template die met `--flat`
is gemaakt. Geen van beide varianten maakt een `print.html` aan.

## Overzicht en afdruk

Met `myresume template list` zie je de effectieve templates op naam, met hun
versie en bron (`workspace`, `user` of `builtin`). Zet voor een eigen template
een versienummer zoals `2.0` op één regel in `VERSION` naast `index.html`.
Zonder versiebestand verschijnt `-`.

Voor PDF gebruikt de renderer `print.html` uit dezelfde map als de gekozen
`index.html`. Ontbreekt het bestand, dan wordt dezelfde HTML gebruikt met
de printstijlen uit bijvoorbeeld `@media print`. Een build met alleen HTML
leest het afdrukbestand niet.

## Afbeeldingen en CSS

De helpers hieronder geven een data-URL terug zodat de bron bij het bouwen
of het inlezen door de server in de pagina wordt opgenomen.

```html
<link rel="stylesheet" href="{{style "cv.css"}}">
<img src="{{asset "logo.png"}}" alt="Logo">
{{with .basics.image}}{{with image .}}<img src="{{.}}" alt="">{{end}}{{end}}
```

- `image` leest een foto relatief aan de map van het CV. Het ingebouwde
  template gebruikt dit voor `basics.image`, bijvoorbeeld `images/photo.png`.
- `asset` leest een afbeelding relatief aan de templatemap. De ondersteunde
  rasterformaten zijn PNG, JPEG, GIF en WebP.
- `style` leest een zelfstandig CSS-bestand relatief aan de templatemap.
  Verwijzingen in CSS worden niet herschreven. Gebruik voor lokale fonts
  bijvoorbeeld een data-URL in de CSS.

Absolute lokale paden werken ook. De helpers halen geen netwerkbronnen op.
Controleer vóór publicatie ook het CV en de gebruikte bestanden. Een lokaal
afbeeldingspad kan naar een foto buiten de werkmap wijzen. Gebruik voor de
stylesheet een vaste bestandsnaam uit het vertrouwde template.

## Markdown

Gebruik een UTF-8-bestand zoals `cv.md`. Alleen de hoofdtekst is verplicht.
Een eerste regel met precies `---` begint een optionele YAML-kop met gewone
JSON Resume-velden. Sluit deze af met een tweede regel `---`.

```markdown
---
basics:
  name: Alex Example
---
Ik ontwikkel **websites** en schrijf *documentatie*.
```

Controleer met `myresume validate cv.md` en bouw met
`myresume build cv.md --format html`. Gebruik voor publicatie `resume: cv.md`.
De hoofdtekst komt als gewone string in `basics.summary`. Laat dit veld daarom
weg uit de kop. Andere lezers kunnen de tekst letterlijk weergeven. Het
JSON Resume-schema beveelt een kort profiel met opmaak binnen de regel aan.

Het ingebouwde template maakt automatisch alleen de hoofdtekst van een
Markdown-bestand op. In eigen web- en afdruktemplates kun je voor elk
tekstveld uit YAML, JSON en Markdown deze functie gebruiken.

```html
{{with .basics.summary}}<div>{{markdown .}}</div>{{end}}
```

Gebruik `{{if markdownSource}}` om te testen of het bronbestand de extensie
`.md` heeft. De functie `markdown` ondersteunt onder meer koppen, lijsten,
nadruk, code en absolute HTTPS-links. HTML uit de tekst blijft inactief.
Voor afbeeldingen gebruik je de bestaande templatefuncties. Gewone
veldverwijzingen zoals `{{.basics.summary}}` tonen de tekst letterlijk.
