# CV-templates

Kies de template per build met `template`. Voor een losse build geldt `templates.default` in `config.yaml`. De standaardnaam is
`modern`. De eerste map met `<naam>/index.html`, `<naam>/index.md` of `<naam>/index.docx` wint, eerst in
`templates.directory` (standaard `templates/` naast de configuratie), dan in
`~/.myresume/templates/` en tot slot in de ingebouwde templates. Een onleesbaar
of ongeldig gekozen bestand geeft een fout. De naam is één mapnaam.
Het hoofdbestand bepaalt het type, ongeacht de naam. Een map zonder
hoofdbestand wordt overgeslagen. Staan meerdere hoofdbestanden in één map, splits
die dan over aparte namen. Ook een lokaal HTML-template met de naam
`modern-md` heeft voorrang op het ingebouwde Markdown-template.

Gebruik alleen vertrouwde templates. Ze hebben toegang tot het volledige CV en
kunnen scripts en verwijzingen naar externe bronnen bevatten. Het ingebouwde
template gebruikt inline CSS. De opdracht haalt geen externe bestanden op.

## Platte tekst

```sh
myresume build --template unicode
myresume build --template ascii --format txt,html,pdf,md
```

Met `unicode` krijg je kaders van lijnen zoals `┌─┐`. Met `ascii` bestaan de
kaders uit `+`, `-` en `|`. Beide bewaren de CV-tekst in UTF-8. Gebruik een
lettertype met vaste tekenbreedte en een venster van minstens 80 kolommen.
Bij brede tekens en emoji kan de uitlijning per terminal verschillen.

Zonder `--format` krijg je alleen het TXT-bestand. HTML toont dezelfde tekst
in een `pre`-element, Markdown in een codeblok. Alleen PDF vereist Chromium.
Een publicatie toont platte tekst, met de PDF op het aparte downloadadres
als downloaden aanstaat. Voor `site` heb je een HTML-template nodig.

De twee ingebouwde teksttemplates hebben geen bronbestand om met `--from`
te kopiëren. Een lokale `unicode/index.html` heeft voorrang en ondersteunt
dan alleen HTML en PDF.

## Een ingebouwde template aanpassen

Maak met `--from` een zelfstandige kopie in `templates.directory`. De bron
bepaalt het type, dus laat `--type` weg. Ook als er lokaal een template met
dezelfde naam staat, kopieert de opdracht de ingebouwde versie.

```sh
myresume template init ontwerp --from modern
myresume template init enkel --from modern --flat
myresume template init tekst --from modern-md
myresume template init beknopt --from modern-md --flat
```

De CLI toont het volledige doelpad. Met de gedeelde startconfiguratie komt
`ontwerp` in `~/.myresume/templates/ontwerp/`. Een eigen relatieve
`templates.directory` begint naast het gekozen configuratiebestand.

In `ontwerp/components/` kun je bijvoorbeeld `work.html` en `projects.html`
apart bewerken. Gedeelde definities zoals `dates` staan in `shared.html`.
Bij `enkel` staat alle HTML in `index.html`. Beide hebben een aparte
`style.css` voor scherm en afdruk. De Markdown-versie `tekst` heeft
`index.md` en `components/`. Bij `beknopt` krijg je alleen `index.md`.

Kopiëren kan zonder CV, laat `config.yaml` ongemoeid en weigert een bestaand
doel. Met een CV kun je de kopieën meteen gebruiken.

```sh
myresume build --template ontwerp --format html
myresume build --template enkel --format html
myresume build --template tekst --format md
myresume build --template beknopt --format md
```

## Eigen HTML-template

Zonder `--from` is HTML de standaard, net als met `--type html`.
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
type, versie en bron (`workspace`, `user` of `builtin`). Zet voor een eigen template
een versienummer zoals `2.0` op één regel in `VERSION` naast het hoofdbestand.
Zonder lokaal versiebestand verschijnt `-`. Pas scripts aan de kolomvolgorde
`NAME TYPE VERSION SOURCE` aan.

Voor PDF gebruikt de renderer `print.html` uit dezelfde map als de gekozen
`index.html`. Ontbreekt het bestand, dan wordt dezelfde HTML gebruikt met
de printstijlen uit bijvoorbeeld `@media print`. Een build met alleen HTML
leest het afdrukbestand niet.

## Afbeeldingen en CSS in HTML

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
- `style` leest een CSS-bestand binnen de templatemap en verwerkt lokale
  `url(...)`-verwijzingen vanaf de map van dat CSS-bestand.

Voor `image` en `asset` werken ook absolute lokale paden. De helpers halen geen netwerkbronnen op.
Controleer vóór publicatie ook het CV en de gebruikte bestanden. Een lokaal
afbeeldingspad kan naar een foto buiten de werkmap wijzen. Gebruik voor de
stylesheet een vaste bestandsnaam uit het vertrouwde template.

### Lettertypen en achtergronden

Laad bijvoorbeeld `<link rel="stylesheet" href="{{style "css/style.css"}}">`
in `index.html` en eventueel ook in `print.html`. Met deze CSS staan
`fonts/` en `images/` naast `css/` in de templatemap.

```css
@font-face {
  font-family: Inter;
  src: url('../fonts/Inter.woff2') format('woff2');
}
body { font-family: Inter, sans-serif; }
header { background-image: url("../images/header foto.png"); }
@media print { header { print-color-adjust: exact; } }
```

Gebruik WOFF2, WOFF, TTF of OTF voor lettertypen en PNG, JPEG, GIF of WebP
voor afbeeldingen. HTML, de server en de PDF-invoer sluiten deze bestanden
in als data-URL’s. `myresume site` schrijft alleen gebruikte webbestanden
naar `assets/`. Een verwijzing zoals `url(1.woff2)` in `assets/2.css`
blijft werken als je de hele site verplaatst.

Controleer bij de overstap bestaande stylesheets. Ontbrekende bestanden,
ongeldige bestandstypen, absolute en externe URL’s en verwijzingen buiten
de template geven nu een fout. Zet de bestanden binnen de template en
vervang `@import` door samengevoegde CSS of aparte links via `style`.
Bestaande data-URL’s en fragmenten zoals `url(#filter)` blijven intact.
Inline CSS wordt niet verwerkt.

## Van Markdown-invoer naar YAML

Een CV-bron moet eindigen op `.yaml`, `.yml` of `.json`. Bewaar je oude
`cv.md`. Kopieer eventuele YAML-kopvelden zonder de regels met `---` naar
`cv.yaml`. Voeg de hoofdtekst ingesprongen toe binnen dezelfde `basics`.

```yaml
basics:
  name: Alex Example
  summary: |
    Ik ontwikkel **websites** en schrijf *documentatie*.
```

Werk ook scripts en verwijzingen in `config.yaml` bij, zoals in dit voorbeeld.

```yaml
builds:
  - {name: default, template: modern, formats: [html]}
resume:
  default: cv.yaml
publications:
  - slug: /cv
    resume: cv.yaml
    template: zakelijk
```

Verwijder in oudere HTML-templates de voorwaarde met `markdownSource`
en kies één weergave. Controleer `index.html` bij een platte template,
`components/summary.html` bij losse bouwblokken en ook een eventuele
`print.html`. Net als `modern` toont de nieuwe starter sterretjes letterlijk.

```html
{{with .basics.summary}}<p>{{.}}</p>{{end}}
```

Wil je nadruk, lijsten, koppen, code en absolute HTTPS-links, gebruik dan
expliciet de functie `markdown`. HTML in het veld blijft inactief.

```html
{{with .basics.summary}}<div>{{markdown .}}</div>{{end}}
```

Controleer met `myresume validate --all` en bouw elke aangepaste template
met bijvoorbeeld `myresume build --template zakelijk --format html`.

## Markdown-templates

```sh
myresume template init compact --type md
myresume template init kort --type md --flat
myresume template list
myresume build --template compact --format md,html
```

In `templates/compact/` staan `index.md` en in `components/` de bestanden
`header.md`, `summary.md`, `work.md`, `education.md` en `skills.md`.
In `templates/kort/` staat alleen `index.md`. Beide geven dezelfde weergave
als `modern-md`, met naam, functie en e-mail uit `basics`, profiel,
werkervaring, opleiding en vaardigheden. De samenvattingen in `basics` en
`work` ondersteunen Markdown. Lege secties en onbekende velden vallen weg.

Go `text/template` krijgt het volledige gevalideerde document. Schrijf UTF-8
en gebruik `literal` voor tekst die geen Markdown-opmaak mag krijgen en
`profile` voor Markdown met HTML-tags als tekst. Een gewone veldverwijzing
voegt de waarde rechtstreeks in. Zo kun je een extra veld opnemen in
`components/work.md` en het blok aanroepen met `{{template "work" .}}`.

```md
{{define "work"}}{{range .work}}
{{with .team}}- {{literal .}}{{end}}
{{end}}{{end}}
```

Alleen `build` gebruikt Markdown-templates. Kies met `modern-md`
`md` voor `resume-modern-md.md`, `html` voor `resume-modern-md.html`
en `pdf` voor `resume-modern-md.pdf`, afzonderlijk of samen.
Controleer de losse Markdown en gebruik vertrouwde templates. Andere lezers
kunnen HTML uitvoeren of afbeeldingen laden. Myresume zet dezelfde CommonMark
voor HTML en PDF om met vaste ingebouwde stijlen. Ruwe HTML blijft inactief,
alleen absolute HTTPS-links werken en afbeeldingen worden niet geladen.
Eigen CSS en `print.html` worden genegeerd. Alleen PDF vereist Chromium.

## Word-templates

```sh
myresume template init brief --type docx
myresume build --template brief --format docx
myresume template init zakelijk --from classic-docx
myresume build --template zakelijk --format docx
myresume build --template modern-docx --format docx
```

Bewerk `templates/brief/index.docx` in Word. Een kopie met `--from`
bevat het oorspronkelijke Word-bestand. Laat `--type` dan weg.
Bij DOCX heeft `--flat` geen effect. Gebruik uitsluitend het expliciete
formaat `docx`. Je kunt Word-templates niet gebruiken met `serve` of `site`.

Modern zet de naam links en gebruikt blauwe koppen. Classic centreert de
naam en gebruikt zwarte lijnen. Beide tonen naam, functietitel, contactgegevens,
profiel, werkervaring met opsommingen, opleidingen, vaardigheden en talen.
Eigen velden voeg je toe aan je lokale kopie. Zie [DOCX](DOCX.md) voor
de veldpaden, blokken en veiligheidsgrenzen.
