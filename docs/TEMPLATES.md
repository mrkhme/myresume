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

Maak `templates/brief/index.html` en kies `templates.default: brief` via de
geneste sleutel in YAML.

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

## Overzicht en afdruk

Met `myresume templates list` zie je de effectieve templates op naam, met hun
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
