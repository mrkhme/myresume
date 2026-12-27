# Roadmap voor myresume

De CLI helpt je een master-CV te beheren, gerichte CV's te maken en meerdere
versies tegelijk online te publiceren. Een eerste bruikbare versie moet lokaal
kunnen draaien zonder externe diensten.

## Vastgelegde keuzes

- De CLI heet `myresume` (op Windows `myresume.exe`). De gebruiker beheert
  het eigen CV. Eén werkmap bevat het master-CV van één persoon en kan
  meerdere zelfstandige varianten en publicaties bevatten.
- Eén installatie kan met verschillende onafhankelijke werkmappen werken.
  Elke werkmap kan later aan een eigen Git-repository worden gekoppeld.
- De gebruikersmap `~/.myresume/` bevat `bin/` voor de renderer, `cache/`
  en gedeelde `templates/`. De persoonlijke werkmap bevat `config.yaml`,
  `resume.yaml`, `resumes/`, `templates/` en `assets/`.

- Go met Cobra voor de CLI en Viper voor de applicatieconfiguratie.
- De gebruiker installeert en start één executable per platform. De CLI
  beheert Chromium voor PDF-export, zonder handmatige installatie van een
  browser, driver of pakketbeheerder. Alleen een expliciete installatieopdracht
  mag afhankelijkheden downloaden. Ook een HTTP-verzoek mag dit nooit starten.
- De MVP gebruikt alleen een werkmapconfiguratie. Per instelling geldt
  de eerste opgegeven waarde in deze volgorde: expliciete CLI-vlag,
  omgevingsvariabele met prefix `MYRESUME_`, publicatie, werkmap en
  ingebouwde standaardwaarde. Overrides wijzigen geen bestanden.
- Relatieve paden in `config.yaml` beginnen bij de map van dat bestand.
  CLI-paden beginnen bij de huidige werkdirectory, CV-afbeeldingen bij
  de map van het CV en templatebestanden bij de templatemap. Absolute
  paden zijn ook toegestaan.
- Alle CV-bestanden zijn gelijkwaardig. `resume.default` in `config.yaml`
  bepaalt welk bestand een opdracht zonder expliciet bronbestand gebruikt,
  standaard `resume.yaml`. Elk CV kan ook als bron dienen voor
  toekomstige AI-functies.
- Bij gelijke templatenamen wint de eerste overeenkomst in deze volgorde:
  `./templates/` in de werkmap, `~/.myresume/templates/` en ten slotte
  de via Go `embed` meegeleverde templates.
- Templatebouwers hebben volledige vrijheid met HTML, CSS en Go-templates.
  Het template bepaalt de vormgeving, sectievolgorde en weergave van
  componenten. Via `config.yaml` en de CLI kies je een template. Voor
  ontwerpwijzigingen pas je het template zelf aan. Er zijn geen
  templatespecifieke instellingen in de applicatieconfiguratie of CLI.
- De webversie gebruikt `index.html`. Voor PDF gebruikt de renderer
  `print.html` als dat bestand bestaat en anders `index.html` met printstijlen.
- JSON Resume met eigen uitbreidingen is het datamodel voor het master-CV
  en snapshots. YAML en JSON gebruiken dezelfde structuur. Standaardvelden
  volgen het officiële schema. Extra velden zijn geldig waar het schema ze
  toestaat. Voor eigen uitbreidingen gebruiken we bij voorkeur `custom`.
  De CLI verplaatst of corrigeert velden nooit automatisch bij validatie.
- Een afgeleid CV is een **snapshot**. Het bevat de geselecteerde gegevens
  en blijft zelfstandig leesbaar en bewerkbaar. Wijzigingen in het master-CV
  veranderen bestaande snapshots en hun publicaties niet automatisch.
- Eén `config.yaml` bevat ook de publicaties. Eén server kan verschillende
  CV's aanbieden op eigen paden, zoals `/developer`, `/vacature-x` en een UUID.
- De server genereert HTML bij het starten en een PDF bij de eerste aanvraag
  per publicatie. Standaard leest `myresume serve` wijzigingen pas bij
  een herstart in. Alleen `myresume serve --watch` bewaakt bestanden.
- AI en vacatureanalyse komen later. Ook zonder AI blijft de volledige route
  van een bestaand CV-bestand naar een publicatie bruikbaar.

## Standaardgedrag van de MVP

Een los CV kan zonder configuratiebestand worden gegenereerd. Het
configuratieschema heeft standaard versie 1. De standaardbron is
`resume.yaml`, het template `modern` en de lokale templatemap
`templates/`. De build schrijft standaard `resume.html` in de werkmap en
bij een intacte Chromium-installatie ook `resume.pdf`. De server luistert
op `127.0.0.1:8080` met caching aan. Zonder `publications` staat het
standaard-CV op `/`. Met `publications: []` zijn alle routes uitgeschakeld.

Voor publicatie volstaan `path` en `resume`. Een eigen `template` is optioneel.
Publicaties krijgen geen apart naamveld. De CLI selecteert CV's op bestand.

```yaml
publications:
  - path: /
    resume: resumes/public.yaml
  - path: /developer
    resume: resumes/developer.yaml
```

Het publicatiepad levert HTML. Voeg voor PDF-downloads
`/download` toe aan het pad. Dit geeft `/download` bij de homepage en
`/developer/download` bij de tweede publicatie. Lever de PDF als bijlage
met een bestandsnaam die eindigt op `.pdf`. Zonder publicatie op `/`
geven zowel de homepage als de bijbehorende download standaard 404.

## Planning

De fase-indeling en de precieze MVP-grens zijn voorstellen. Een open vakje
betekent dat het onderdeel nog niet is opgeleverd. Werk deze lijst bij zodra
een keuze verandert of een functie is geverifieerd. Leg concrete wijzigingen
en acceptatiecriteria per onderdeel vast in OpenSpec.

### Parallel werken aan de MVP

De checklist houdt de voortgang bij. Afhankelijkheden bepalen wat tegelijk kan.
Volg bij het specificeren en implementeren de [afspraken voor agents](../AGENTS.md#parallel-agents).

| Onderdeel | Wat kan parallel? | Wat moet vooraf vaststaan? |
|---|---|---|
| HTML-build en Chromium-installatie | Twee agents kunnen de voorstellen en later de implementaties onafhankelijk uitwerken. | HTML werkt zonder Chromium. Alleen `setup` en `init <map> --setup` mogen Chromium downloaden. |
| HTML-build | Eén agent verzorgt de CLI en opslag, een andere de renderer en het template. | Spreek af welke CV-gegevens de renderer ontvangt en hoe die HTML en fouten teruggeeft. |
| Templateoverzicht en PDF-export | De voorstellen kunnen tegelijk worden geschreven. | Deel de zoekvolgorde voor templates. Voor PDF zijn ook de printweergave en de locatie van Chromium nodig. |
| CLI-vlaggen | Werk elke vlag uit met de opdracht die de waarde gebruikt. | Koppel `--template` aan templatekeuze, `--format` aan formaatkeuze en `--port` aan de server. |

### 1. MVP — lokaal genereren en serveren

- [x] Met `myresume version` de geïnstalleerde versie van de CLI tonen.

- [x] Met `myresume init <map>` een persoonlijke werkmap initialiseren.
      Vereis precies één doelpad. Gebruik `myresume init .` voor de huidige
      map. Toon bij een ontbrekend pad de gebruiksinstructie, stop met een
      foutcode en maak geen bestanden of mappen aan.
- [x] Werkmapconfiguratie intern laden en controleren. Test standaardwaarden,
      overschrijvingen, publicaties en relatieve paden per bron.
- [x] YAML en JSON offline valideren tegen JSON Resume 1.11.0 met fouten per veld.
      Werk bij een schemawijziging ook de bronvermelding en regressietests bij.
- [x] Toegestane extra velden, ook buiten `custom`, behouden bij het inlezen.
- [x] Extra velden toegankelijk maken voor templates.
- [x] Extra velden bij het schrijven naar JSON behouden. Test met YAML- en JSON-invoer.
- [x] Het bestaande master-CV eenmalig omzetten naar JSON Resume en valideren.
      Het origineel en de conversie blijven in de persoonlijke werkmap buiten
      deze repository. Gebruik uitsluitend fictieve gegevens voor tests.
- [x] Met `myresume validate [bestand]` de standaardbron of een los CV
      zonder toegang tot het master-CV valideren.
- [x] Laat `myresume build [bestand]` per
      aanroep één CV verwerken. Test dat zonder bestand de standaardbron
      geldt en dat een expliciet bestand ook werkt als de standaardbron ontbreekt.
- [x] Met `myresume template list` naam, versie en bron van templates tonen.
- [x] Een meegeleverde template en lokale templates kunnen kiezen, met een
      standaardkeuze en een afwijkende keuze per publicatie.
- [x] HTML genereren voor één CV.
- [x] PDF genereren voor één CV.
- [x] Het commando `myresume setup` haalt een vastgelegde Chromium-versie
      op, controleert de download en installeert de renderer buiten de werkmap.
      Bij een intacte installatie van de juiste versie slaat het de download over.
- [x] Zonder renderer blijven validatie en HTML werken. Laat PDF-export de
      beheerder naar `myresume setup` verwijzen. Servergedrag bij
      ontbrekende renderer: log de instructie en geef voor PDF HTTP 503 terug.
- [x] Met `init` een voorbeeld van John Doe en toegelichte configuratie aanmaken.
      Maak de voorbeeldbuild alleen bij twee nieuwe YAML-bestanden.
- [x] Test in een schoon gebruikersprofiel dat alleen expliciete installatie afhankelijkheden downloadt
      en dat PDF-export daarna met lokale bestanden offline werkt.
- [x] Met `--watch` wijzigingen in CV's, templates, stylesheets, afbeeldingen
      en `config.yaml` detecteren. Vernieuw alleen de getroffen publicaties
      en genereer hun PDF opnieuw bij de volgende aanvraag.
- [x] Test dat HTML en PDF zonder `--watch` dezelfde versie blijven tonen
      tot de herstart, ook als de eerste PDF-aanvraag na een wijziging komt.
- [x] Test dat herhaalde PDF-aanvragen de cache gebruiken en dat opnieuw
      ingelezen wijzigingen de bijbehorende cache ongeldig maken.
- [x] PDF-uitvoer testen met en zonder aparte `print.html`.
- [x] Alleen expliciet geconfigureerde CV's serveren. Ondersteun leesbare
      paden en UUID-paden. Weiger bij het starten ook conflicten tussen
      publicatiepaden en automatisch afgeleide downloadroutes.
- [x] Configuratie per aanroep kunnen overschrijven, bijvoorbeeld met
      `--template`, `--format` en `--port`. Zonder expliciete vlag blijft
      de geconfigureerde waarde gelden.
- [x] Installatie, configuratie, voorbeeldbestanden en gebruik documenteren.

**Praktijktest voor de MVP**

Maak twee zelfstandige YAML-bestanden, genereer HTML en PDF en serveer beide
CV's tegelijk op verschillende paden. Wijzig het master-CV en controleer dat
beide snapshots ongewijzigd blijven. Controleer ook dat bezoekers het
masterbestand en de configuratie niet via de server kunnen opvragen.

Een UUID is geen toegangsbeveiliging. Ga er in deze fase van uit dat iedereen
met de URL een online gepubliceerd CV kan lezen.

### Ontwikkeling, tests en releases

- [x] Aparte Go-module, lokale Git-repository en VS Code-taken inrichten.
- [x] Nederlandstalige Conventional Commits voor VS Code Copilot configureren
      en een eerste Release Please-configuratie voor SemVer opstellen.
- [x] Een Dockerfile voor de Go-ontwikkelomgeving en een beperkte
      Docker-buildcontext toevoegen.
- [x] Per OpenSpec-change tests en acceptatiecriteria toevoegen. Begin met
      tabeltests voor CLI-argumenten, configuratie, paden en schemavalidatie.
- [x] HTML vergelijken met verwachte bestanden. Test routes en cache met
      httptest, PDF met Chromium en de volledige CLI in tijdelijke werkmappen.
- [x] GitHub Actions op Windows, Linux en macOS inrichten voor gofmt, go vet,
      modulecontrole, tests en builds. Draai racecontrole op Linux en toets
      dependencies met govulncheck. Controleer foutcodes en offline gedrag.
- [x] Met `myresume version --check` op verzoek de geïnstalleerde ontwikkelbuild
      vergelijken met de laatste geslaagde push naar main. Toon bij een
      nieuwere build een link. De CLI installeert zelf geen updates.
- [ ] Bij de eerste release stabiele versies apart vergelijken. Laat WinGet
      en APT hun eigen installaties bijwerken. Heroverweeg een eigen updater
      alleen als handmatige installaties daar behoefte aan hebben.
- [ ] Release Please een release-PR met changelog laten voorstellen op basis
      van Conventional Commits. Test de eerste versie en een vervolgversie.
- [ ] GoReleaser de getagde CLI met versie, commit, bouwdatum en checksums
      laten publiceren via GitHub Releases. Test eerst een lokale snapshot.
      Test per platform amd64 en arm64 en vermeld waar PDF werkt.
- [ ] WinGet-manifesten valideren en via een PR bij microsoft/winget-pkgs
      aanbieden. Test installeren, bijwerken en verwijderen.
- [ ] Met nFPM .deb-pakketten bouwen. Een ondertekende APT-repository met
      pakketindex, eigen sleutel en installatie-instructies publiceren.
- [ ] Een apart Docker-runtimeimage via GHCR leveren. Installeer Chromium
      tijdens de imagebuild met myresume setup als de runtimegebruiker.
      Start als gewone gebruiker, koppel CV-data alleen-lezen en test
      HTML en PDF zonder externe downloads. Controleer voor publicatie
      of herdistributie van de gekozen browserbuild is toegestaan.

### Installatiebeheer na de MVP

- [ ] Met `myresume uninstall` de applicatie en door haar geïnstalleerde
      componenten verwijderen. Behoud persoonlijke werkmappen en eigen templates.
- [ ] Laat bij installaties via WinGet en APT het bijwerken en verwijderen
      over aan de betreffende pakketbeheerder.

### 2. Documenten en templates

- [x] [DOCX-export verkennen](DOCX.md) met een lokale proef voor bewerkbare alinea's.
- [ ] Bewerkbare Word-documenten (DOCX) exporteren. De exportmethode staat
      nog open en mag geen eigen Word-template vereisen.
- [x] [Lokale templates aanmaken en bouwblokken hergebruiken](TEMPLATES.md#eigen-html-template).
      Maak met `myresume template init <naam>` een minimale template met
      herbruikbare HTML-componenten voor web en afdruk. Met `--flat` staat
      alle HTML in `index.html`. Beide varianten krijgen een aparte
      `style.css` en genereren geen `print.html`.
- [x] [Markdown-templates](TEMPLATES.md#markdown-templates) aanmaken met `--type md`
      en een CV uit YAML of JSON als Markdown, HTML en PDF exporteren.
      In HTML-templates blijft expliciete Markdown-opmaak van tekstvelden beschikbaar.
- [x] Met `myresume template init <naam> --from <bron>` een ingebouwde template
      (`modern` of `modern-md`) lokaal bewerkbaar maken. Standaard staan de
      componenten apart. Met `--flat` staan ze in het hoofdbestand.
      HTML houdt in beide gevallen een aparte `style.css`.
- [ ] Meerdere ingebouwde templates aanbieden en templates via de CLI beheren.
- [ ] Templates uit een externe Git-repository selecteren en een versie vastzetten.
- [ ] Neem de templatenaam op in de uitvoerbestanden zodat exports herkenbaar zijn.
      Vervang `resume.html`, `resume.pdf` en `resume.md` door
      `resume-<templatenaam>.<extensie>`, bijvoorbeeld `resume-modern.html`,
      `resume-modern.pdf` en `resume-modern-md.md`.
- [ ] Voeg live reload toe aan `myresume serve --watch`. Ververs de geopende
      pagina in de browser automatisch zodra de server een wijziging in het
      CV, de template of bijbehorende bestanden succesvol heeft verwerkt.
- [x] Met [site](SITE.md) één CV als statische website exporteren, inclusief
      lokale bestanden uit de templatefuncties `image`, `asset` en `style`.
- [ ] Meertalige templates en opmaak ondersteunen.

### 3. Git-integratie

- [ ] Een bestaande lokale of externe repository koppelen, initialiseren of clonen.
- [ ] YAML-bestanden uit de gekoppelde repository lezen en wijzigingen tonen.
- [ ] Geselecteerde bestanden committen en wijzigingen ophalen en pushen.
- [ ] Historie bekijken, versies vergelijken en eerdere versies herstellen.
- [ ] Een branch, tag of commit kiezen als bron voor een publicatie.
- [ ] Optionele synchronisatie uitwerken, inclusief gedrag bij lokale wijzigingen
      en conflicten.

### 4. CV-beheer en uitwisseling

- [ ] Vanuit het master-CV handmatig werkervaring, projecten en vaardigheden
      selecteren, filteren en inkorten tot een zelfstandig CV.
- [ ] Herbruikbare selectieprofielen toepassen en het resultaat als snapshot bewaren.
- [ ] Varianten en vertalingen beheren en CV's vergelijken.
- [ ] Expliciete import en export van JSON Resume toevoegen en controleren
      welke aanvullende velden bij uitwisseling behouden blijven.
- [ ] LinkedIn-koppeling onderzoeken, inclusief import vanuit een gegevensexport
      en de mogelijkheden van geautoriseerde API-toegang.

### 5. Uitgebreide publicatie

- [x] Een publicatie automatisch laten verlopen na de ingestelde laatste dag in UTC.
- [ ] Wachtwoordbeveiliging toepassen op zowel de pagina als de downloads.
- [ ] Vindbaarheid instellen, publicaties intrekken en persoonsgegevens weglaten.
- [ ] Beschikbare downloadformaten per publicatie kiezen.
- [ ] Publicaties optioneel vernieuwen bij wijzigingen van de gekozen Git-bron.

### 6. Vacatureanalyse en AI

- [ ] Vacatureteksten analyseren en eisen vergelijken met het master-CV.
- [ ] Relevante ervaring, projecten en vaardigheden uitlichten en ontbrekende
      kwalificaties signaleren.
- [ ] Een passende introductie schrijven en vertalingen ondersteunen.
- [ ] Een toegespitst YAML-bestand maken dat de gebruiker kan controleren,
      aanpassen en via de bestaande route naar PDF, DOCX of HTML kan omzetten.
- [ ] Het master-CV intact laten en feitelijke claims herleidbaar maken.
      Ontbrekende ervaring of kwalificaties mogen niet worden verzonnen.
- [ ] Meerdere AI-providers en lokale modellen ondersteunen.

## Langere termijn zonder geplande fase

- [x] Met `myresume validate --all` de standaardbron, YAML- en JSON-varianten
      onder `resumes/` en publicatiebronnen controleren.
- [ ] `myresume build --all` overwegen om alle publicaties te genereren.

- [ ] Een eenvoudige beheerinterface voor `myresume serve` verkennen waarmee
      je bestaande CLI-functies via de browser kunt gebruiken. Begin met een
      overzicht van de CV's waarin je per publicatie de beschikbaarheid kunt
      in- of uitschakelen en een template kunt kiezen.

- [ ] Onderzoeken of een externe Git-repository de ingebouwde templates als
      standaardbron kan vervangen. Behoud de voorrang van lokale templates
      en zorg dat geïnstalleerde templates offline bruikbaar blijven.

- [ ] Verkennen of bureaus meerdere persoonlijke werkmappen centraal kunnen
      beheren en publiceren. Dit idee valt buiten de MVP.

- [ ] Native Word-templates onderzoeken waarmee gebruikers de opmaak in
      Word zelf kunnen ontwerpen. Dit staat los van DOCX-export.

## Ontwerpvragen voor de volgende verkenning

1. Hoe kunnen templates naast de [lokale afbeeldingen en CSS](TEMPLATES.md) ook fonts insluiten?

Houd het ophalen van bestanden, inlezen van CV-data, renderen en publiceren
van elkaar gescheiden. Begin met lokale bestanden en voeg Git en externe
diensten pas toe zodra een concrete functie die nodig heeft.
