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
  en optioneel gedeelde `config.yaml` en `templates/`. Een zelfstandige werkmap bevat `config.yaml`,
  `resume.yaml` en `templates/`. De mappen `resumes/` en `assets/` zijn optioneel.

- Go met Cobra voor de CLI en Viper voor de applicatieconfiguratie.
- De gebruiker installeert en start één executable per platform. De CLI
  beheert Chromium voor PDF-export, zonder handmatige installatie van een
  browser, driver of pakketbeheerder. Alleen een expliciete installatieopdracht
  mag afhankelijkheden downloaden. Ook een HTTP-verzoek mag dit nooit starten.
- De CLI kiest één expliciete, lokale of gedeelde configuratie. Per instelling geldt
  de eerste opgegeven waarde in deze volgorde: expliciete CLI-vlag,
  omgevingsvariabele met prefix `MYRESUME_`, publicatie, werkmap en
  ingebouwde standaardwaarde. Overrides wijzigen geen bestanden.
- Relatieve paden in `config.yaml` beginnen bij de map van dat bestand.
  Bij automatisch gekozen gedeelde instellingen beginnen bronnen en uitvoer
  in de huidige map.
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
`templates/`. Elk configuratiebestand bevat een lijst `builds`.
Bij `init` krijgt de build `default`
het formaat HTML en, als Chromium beschikbaar is, ook PDF. De uitvoer heet
dan `resume-modern.html` en eventueel `resume-modern.pdf` (RM-058).

De server luistert
op `127.0.0.1:8080` met caching aan. Zonder `publications` staat het
standaard-CV op `/`. Met `publications: []` zijn alle routes uitgeschakeld.

Voor publicatie volstaan `slug` en `resume`. Een eigen `template` is optioneel.
Publicaties krijgen geen apart naamveld. De CLI selecteert CV's op bestand.

```yaml
builds:
  - {name: default, template: modern, formats: [html]}
publications:
  - slug: /
    resume: resumes/public.yaml
  - slug: /developer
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

Elk checklistitem en elke ontwerpvraag heeft een vast nummer, zoals `RM-001`.
Behoud het nummer bij verplaatsing of afronding. Geef nieuwe items het
eerstvolgende vrije nummer boven het hoogste bestaande nummer.

### Parallel werken aan de MVP

De checklist houdt de voortgang bij. Afhankelijkheden bepalen wat tegelijk kan.
Volg bij het specificeren en implementeren de [afspraken voor agents](../AGENTS.md#parallel-agents).

| Onderdeel | Wat kan parallel? | Wat moet vooraf vaststaan? |
|---|---|---|
| HTML-build en Chromium-installatie | Twee agents kunnen de voorstellen en later de implementaties onafhankelijk uitwerken. | HTML werkt zonder Chromium. Alleen `setup` en `init [map] --setup` mogen Chromium downloaden. |
| HTML-build | Eén agent verzorgt de CLI en opslag, een andere de renderer en het template. | Spreek af welke CV-gegevens de renderer ontvangt en hoe die HTML en fouten teruggeeft. |
| Templateoverzicht en PDF-export | De voorstellen kunnen tegelijk worden geschreven. | Deel de zoekvolgorde voor templates. Voor PDF zijn ook de printweergave en de locatie van Chromium nodig. |
| CLI-vlaggen | Werk elke vlag uit met de opdracht die de waarde gebruikt. | Koppel `--template` aan templatekeuze, `--format` aan formaatkeuze en `--port` aan de server. |

### 1. MVP — lokaal genereren en serveren

- [x] **RM-001** Met `myresume version` de geïnstalleerde versie van de CLI tonen.

- [x] **RM-002** Met `myresume init <map>` een persoonlijke werkmap initialiseren.
      Geef een doelpad op voor lokale instellingen. Gebruik `myresume init .` voor de huidige
      map. Toon bij een leeg of dubbel opgegeven pad de gebruiksinstructie, stop met een
      foutcode en maak geen bestanden of mappen aan.
- [x] **RM-003** Laat `myresume init` voorlopig geen `resumes/`, `assets/` of bijbehorende
      submappen aanmaken. Laat bestaande mappen en bestanden ongemoeid.
- [x] **RM-004** Werkmapconfiguratie intern laden en controleren. Test standaardwaarden,
      overschrijvingen, publicaties en relatieve paden per bron.
- [x] **RM-005** YAML en JSON offline valideren tegen JSON Resume 1.11.0 met fouten per veld.
      Werk bij een schemawijziging ook de bronvermelding en regressietests bij.
- [x] **RM-006** Toegestane extra velden, ook buiten `custom`, behouden bij het inlezen.
- [x] **RM-007** Extra velden toegankelijk maken voor templates.
- [x] **RM-008** Extra velden bij het schrijven naar JSON behouden. Test met YAML- en JSON-invoer.
- [x] **RM-009** Het bestaande master-CV eenmalig omzetten naar JSON Resume en valideren.
      Het origineel en de conversie blijven in de persoonlijke werkmap buiten
      deze repository. Gebruik uitsluitend fictieve gegevens voor tests.
- [x] **RM-010** Met `myresume validate [bestand]` de standaardbron of een los CV
      zonder toegang tot het master-CV valideren.
- [x] **RM-011** Laat `myresume build [bestand]` per
      aanroep één CV verwerken. Test dat zonder bestand de standaardbron
      geldt en dat een expliciet bestand ook werkt als de standaardbron ontbreekt.
- [x] **RM-012** Met `myresume template list` naam, versie en bron van templates tonen.
- [x] **RM-013** Een meegeleverde template en lokale templates kunnen kiezen, met een
      standaardkeuze en een afwijkende keuze per publicatie.
- [x] **RM-014** HTML genereren voor één CV.
- [x] **RM-015** PDF genereren voor één CV.
- [x] **RM-016** Het commando `myresume setup` haalt een vastgelegde Chromium-versie
      op, controleert de download en installeert de renderer buiten de werkmap.
      Bij een intacte installatie van de juiste versie slaat het de download over.
- [x] **RM-017** Zonder renderer blijven validatie en HTML werken. Laat PDF-export de
      beheerder naar `myresume setup` verwijzen. Servergedrag bij
      ontbrekende renderer: log de instructie en geef voor PDF HTTP 503 terug.
- [x] **RM-018** Met `init` een voorbeeld van John Doe en toegelichte configuratie aanmaken.
      Maak de voorbeeldbuild alleen bij twee nieuwe YAML-bestanden.
- [x] **RM-019** Test in een schoon gebruikersprofiel dat alleen expliciete installatie afhankelijkheden downloadt
      en dat PDF-export daarna met lokale bestanden offline werkt.
- [x] **RM-020** Met `--watch` wijzigingen in CV's, templates, stylesheets, afbeeldingen
      en `config.yaml` detecteren. Vernieuw alleen de getroffen publicaties
      en genereer hun PDF opnieuw bij de volgende aanvraag.
- [x] **RM-021** Test dat HTML en PDF zonder `--watch` dezelfde versie blijven tonen
      tot de herstart, ook als de eerste PDF-aanvraag na een wijziging komt.
- [x] **RM-022** Test dat herhaalde PDF-aanvragen de cache gebruiken en dat opnieuw
      ingelezen wijzigingen de bijbehorende cache ongeldig maken.
- [x] **RM-023** PDF-uitvoer testen met en zonder aparte `print.html`.
- [x] **RM-024** Alleen expliciet geconfigureerde CV's serveren. Ondersteun leesbare
      paden en UUID-paden. Weiger bij het starten ook conflicten tussen
      publicatiepaden en automatisch afgeleide downloadroutes.
- [x] **RM-025** Configuratie per aanroep kunnen overschrijven, bijvoorbeeld met
      `--template`, `--format` en `--port`. Zonder expliciete vlag blijft
      de geconfigureerde waarde gelden.
- [x] **RM-026** Installatie, configuratie, voorbeeldbestanden en gebruik documenteren.

**Praktijktest voor de MVP**

Maak twee zelfstandige YAML-bestanden, genereer HTML en PDF en serveer beide
CV's tegelijk op verschillende paden. Wijzig het master-CV en controleer dat
beide snapshots ongewijzigd blijven. Controleer ook dat bezoekers het
masterbestand en de configuratie niet via de server kunnen opvragen.

Een UUID is geen toegangsbeveiliging. Ga er in deze fase van uit dat iedereen
met de URL een online gepubliceerd CV kan lezen.

### Ontwikkeling, tests en releases

- [x] **RM-027** Met `tools/generate-examples.ps1` vanuit de huidige map
      zelfstandige voorbeelden genereren via de bestaande CLI. Gebruik het
      voorbeeld-CV, alle ingebouwde templates, lokale templatevarianten met
      bijbehorende CSS en benoemde builds voor alle ondersteunde formaten.
      Behoud eigen aanpassingen aan bron, configuratie en templates. Laat
      `-Force` alleen de gegenereerde voorbeeldmappen opnieuw aanmaken.
- [x] **RM-028** Aparte Go-module, lokale Git-repository en VS Code-taken inrichten.
- [x] **RM-029** Nederlandstalige Conventional Commits voor VS Code Copilot configureren
      en een eerste Release Please-configuratie voor SemVer opstellen.
- [x] **RM-030** Een Dockerfile voor de Go-ontwikkelomgeving en een beperkte
      Docker-buildcontext toevoegen.
- [x] **RM-031** Per OpenSpec-change tests en acceptatiecriteria toevoegen. Begin met
      tabeltests voor CLI-argumenten, configuratie, paden en schemavalidatie.
- [x] **RM-032** HTML vergelijken met verwachte bestanden. Test routes en cache met
      httptest, PDF met Chromium en de volledige CLI in tijdelijke werkmappen.
- [x] **RM-033** GitHub Actions op Windows, Linux en macOS inrichten voor gofmt, go vet,
      modulecontrole, tests en builds. Draai racecontrole op Linux en toets
      dependencies met govulncheck. Controleer foutcodes en offline gedrag.
- [x] **RM-034** Met `myresume version --check` op verzoek de geïnstalleerde ontwikkelbuild
      vergelijken met de laatste geslaagde push naar main. Toon bij een
      nieuwere build een link. De CLI installeert zelf geen updates.
- [ ] **RM-035** Bij de eerste release stabiele versies apart vergelijken. Laat WinGet
      en APT hun eigen installaties bijwerken. Heroverweeg een eigen updater
      alleen als handmatige installaties daar behoefte aan hebben.
- [ ] **RM-036** Release Please een release-PR met changelog laten voorstellen op basis
      van Conventional Commits. Test de eerste versie en een vervolgversie.
- [ ] **RM-037** GoReleaser de getagde CLI met versie, commit, bouwdatum en checksums
      laten publiceren via GitHub Releases. Test eerst een lokale snapshot.
      Test per platform amd64 en arm64 en vermeld waar PDF werkt.
- [ ] **RM-038** WinGet-manifesten valideren en via een PR bij microsoft/winget-pkgs
      aanbieden. Test installeren, bijwerken en verwijderen.
- [ ] **RM-039** Met nFPM .deb-pakketten bouwen. Een ondertekende APT-repository met
      pakketindex, eigen sleutel en installatie-instructies publiceren.
- [ ] **RM-040** Een apart Docker-runtimeimage via GHCR leveren. Installeer Chromium
      tijdens de imagebuild met myresume setup als de runtimegebruiker.
      Start als gewone gebruiker, koppel CV-data alleen-lezen en test
      HTML en PDF zonder externe downloads. Controleer voor publicatie
      of herdistributie van de gekozen browserbuild is toegestaan.
      De [runtimebuild en testworkflow](RUNTIME.md) zijn voorbereid.
      De PDF-proef, toestemming voor herdistributie en publicatie staan nog open.

### Installatiebeheer na de MVP

- [ ] **RM-041** Met `myresume uninstall` de applicatie en door haar geïnstalleerde
      componenten verwijderen. Behoud persoonlijke werkmappen en eigen templates.
- [ ] **RM-042** Laat bij installaties via WinGet en APT het bijwerken en verwijderen
      over aan de betreffende pakketbeheerder.

### Werkmapbeheer na de MVP

- [x] **RM-043** Deel via `myresume init` de instellingen en templatemap in
      `~/.myresume/`. Houd het CV en de uitvoer per map gescheiden. Laat
      templates ingebouwd tot export en gebruik bij een lokale configuratie
      `myresume init .`.
- [ ] **RM-044** Een gekozen werkmap kunnen leegmaken, inclusief CV-bestanden, lokale
      templates en gegenereerde uitvoer. Laat vooraf zien welke bestanden
      verdwijnen en vraag om bevestiging. Verken een passende opdrachtnaam
      en bepaal wat er met de configuratie en overige bestanden gebeurt.

### 2. Documenten en templates

- [x] **RM-097** [Lokale lettertypen en achtergronden](TEMPLATES.md#lettertypen-en-achtergronden)
      via CSS insluiten en meenemen in de statische site.
- [ ] **RM-045** Een eenvoudige YAML-editor voor offline en online gebruik verkennen,
      bijvoorbeeld met een voorbeeldvenster naast de editor dat het CV
      na elke wijziging automatisch ververst.
- [ ] **RM-046** CV's van YAML naar JSON en van JSON naar YAML kunnen omzetten.
      Controleer in beide richtingen of de uitvoer voldoet aan het
      JSON Resume-schema en alle toegestane extra velden behoudt.
- [ ] **RM-047** Onderzoeken hoe bestaande thema's van JSON Resume als templates
      in myresume kunnen worden gebruikt.
- [x] **RM-048** Met de ingebouwde templates `unicode` en `ascii` een CV als
      platte tekst (`.txt`) exporteren. Gebruik dezelfde uitgelijnde tabellen
      en lijsten met respectievelijk Unicode- en ASCII-kaders. Behoud de
      uitlijning ook bij export naar HTML, PDF en Markdown. Ondersteun
      benoemde builds. Laat `serve` beide teksttemplates altijd als
      `text/plain; charset=utf-8` aanbieden. Kies voor HTML een HTML-template.
- [ ] **RM-104** Toon in de CLI een tabel met de ondersteunde uitvoerformaten
      per template, bijvoorbeeld via `myresume template formats`. Vermeld bij
      een ongeldige combinatie welke formaten de gekozen template ondersteunt.
      Gebruik hiervoor dezelfde regels als bij de validatie van builds.
- [x] **RM-106** [CV's importeren](../README.md#een-bestaand-cv-importeren)
      uit DOCX en PDF naar gevalideerde YAML. [DOC en OCR](IMPORT.md)
      vereisen extra hulpmiddelen. Controleer twijfelgevallen in de
      [editor](IMPORT-REVIEW.md) (RM-105) en vraag desgewenst
      [OpenAI-suggesties](AI-IMPORT.md). De herkenning gebruikt de
      documentstructuur rechtstreeks en is onafhankelijk van RM-049.
- [ ] **RM-049** Word-documenten (`.docx`) naar Markdown (`.md`) kunnen omzetten,
      bijvoorbeeld met MarkItDown.
- [ ] **RM-050** Word-documenten (`.docx`) naar PDF (`.pdf`) kunnen omzetten.
- [x] **RM-051** [DOCX-export verkennen](DOCX.md) met een lokale proef voor bewerkbare alinea's.
- [ ] **RM-096** [Native Word-templates](../openspec/changes/support-docx-templates/proposal.md)
      met `template init <naam> --type docx` aanmaken en via placeholders in
      `index.docx` vullen. Vereist benoemde builds (RM-099).
- [ ] **RM-052** [Twee Word-templates meeleveren](../openspec/changes/add-builtin-docx-templates/proposal.md)
      voor bewerkbare DOCX-export zonder eigen template. Maak `modern-docx`
      en `classic-docx` kopieerbaar met `template init <naam> --from <bron>`.
      Bouw voort op RM-096.
- [ ] **RM-101** Later onderzoeken hoe een Markdown-template ook een bewerkbaar
      Word-document kan opleveren.
- [x] **RM-053** [Lokale templates aanmaken en bouwblokken hergebruiken](TEMPLATES.md#eigen-html-template).
      Maak met `myresume template init <naam>` een minimale template met
      herbruikbare HTML-componenten voor web en afdruk. Met `--flat` staat
      alle HTML in `index.html`. Beide varianten krijgen een aparte
      `style.css` en genereren geen `print.html`.
- [x] **RM-054** [Markdown-templates](TEMPLATES.md#markdown-templates) aanmaken met `--type md`
      en een CV uit YAML of JSON als Markdown, HTML en PDF exporteren.
      In HTML-templates blijft expliciete Markdown-opmaak van tekstvelden beschikbaar.
- [x] **RM-055** Met `myresume template init <naam> --from <bron>` een ingebouwde template
      (`modern` of `modern-md`) lokaal bewerkbaar maken. Standaard staan de
      componenten apart. Met `--flat` staan ze in het hoofdbestand.
      HTML houdt in beide gevallen een aparte `style.css`.
- [ ] **RM-056** Meerdere ingebouwde templates aanbieden en templates via de CLI beheren.
- [ ] **RM-057** Een externe Git-repository met meerdere templates kunnen koppelen
      en doorzoeken, naar voorbeeld van Helm. Een template kunnen kiezen
      en de versie vastzetten.
- [x] **RM-099** [Benoemde builds](../openspec/changes/support-named-builds/proposal.md)
      met één gedeelde CV-bron en per build een template en lijst met formaten.
      Laat `build` alle builds uitvoeren en `build --name <naam>` één build.
      Behoud rechtstreekse builds en controleer formaat- en padconflicten vooraf.
- [x] **RM-058** Gebruik bij RM-099 standaard `<bronstam>-<templatenaam>.<formaat>`,
      bijvoorbeeld `resume-modern.html` of `cv.nl-modern-md.md`. Met `filename`
      vervangt de gekozen naam de volledige stam.
- [x] **RM-100** [Builds beheren](../openspec/changes/manage-build-configurations/proposal.md)
      met `build list` en `build add`. Behoud YAML-opmerkingen en bestaande
      instellingen. Vereist RM-099 en kan parallel met RM-096.
- [ ] **RM-102** Later per benoemde build een eigen CV-bron kunnen kiezen.
- [x] **RM-098** Kies bij [serve](SERVE.md) tijdelijk een CV, template, slug,
      host, downloadbeleid en PDF-cache. Open de browser met `--open`.
- [x] **RM-059** Voeg live reload toe aan `myresume serve --watch`. Ververs de geopende
      pagina in de browser automatisch zodra de server een wijziging in het
      CV, de template of bijbehorende bestanden succesvol heeft verwerkt.
- [x] **RM-060** Met [site](SITE.md) één CV als statische website exporteren, inclusief
      lokale bestanden uit de templatefuncties `image`, `asset` en `style`.
- [ ] **RM-061** Meertalige templates en opmaak ondersteunen.

### 3. Git-integratie

- [ ] **RM-062** Een bestaande lokale of externe repository koppelen, initialiseren of clonen.
- [ ] **RM-063** Een CV in YAML of JSON uit een externe Git-repository rechtstreeks
      als bron kunnen koppelen.
- [ ] **RM-064** YAML-bestanden uit de gekoppelde repository lezen en wijzigingen tonen.
- [ ] **RM-065** Geselecteerde bestanden committen en wijzigingen ophalen en pushen.
- [ ] **RM-066** Historie bekijken, versies vergelijken en eerdere versies herstellen.
- [ ] **RM-067** Een branch, tag of commit kiezen als bron voor een publicatie.
- [ ] **RM-068** Optionele synchronisatie uitwerken, inclusief gedrag bij lokale wijzigingen
      en conflicten.

### 4. LinkedIn-koppeling

- [ ] **RM-069** LinkedIn-koppeling onderzoeken, inclusief import vanuit een gegevensexport
      en de mogelijkheden van geautoriseerde API-toegang.

### 5. Uitgebreide publicatie

- [ ] **RM-070** Voor `myresume serve` een endpoint verkennen dat op basis van een
      GitHub-gebruikersnaam in de Gists van die gebruiker naar een CV in
      JSON of YAML zoekt en dit als HTML weergeeft, zoals bij jsonresume.org.
- [x] **RM-071** [Het publicatieveld `path` hernoemen naar `slug`](../openspec/changes/rename-publication-path-to-slug/proposal.md).
      Behoud bestaande URL’s en blijf configuraties met `path` ondersteunen.
- [x] **RM-072** Op de geserveerde HTML-pagina optioneel een knop ‘Download PDF’
      tonen die de bestaande `/download`-route van dat CV aanroept.
- [ ] **RM-073** Publicatie via een subdomein van `is-a.dev` verkennen.
- [ ] **RM-074** Integratie met Heroku en andere clouddiensten verkennen om CV's
      online te publiceren en bij te werken.
- [x] **RM-075** Een publicatie automatisch laten verlopen na de ingestelde laatste dag in UTC.
- [ ] **RM-076** Wachtwoordbeveiliging toepassen op zowel de pagina als de downloads.
- [ ] **RM-077** Vindbaarheid instellen, publicaties intrekken en persoonsgegevens weglaten.
- [ ] **RM-078** Beschikbare downloadformaten per publicatie kiezen.
- [ ] **RM-079** Publicaties optioneel vernieuwen bij wijzigingen van de gekozen Git-bron.

### 6. Vacatureanalyse en AI

- [ ] **RM-080** Vacatureteksten analyseren en eisen vergelijken met het master-CV.
- [ ] **RM-081** Relevante ervaring, projecten en vaardigheden uitlichten en ontbrekende
      kwalificaties signaleren.
- [ ] **RM-082** Een passende introductie schrijven en vertalingen ondersteunen.
- [ ] **RM-083** Een toegespitst YAML-bestand maken dat de gebruiker kan controleren,
      aanpassen en via de bestaande route naar PDF, DOCX of HTML kan omzetten.
- [ ] **RM-084** Het master-CV intact laten en feitelijke claims herleidbaar maken.
      Ontbrekende ervaring of kwalificaties mogen niet worden verzonnen.
- [ ] **RM-085** Meerdere AI-providers en lokale modellen ondersteunen.
      De CV-import ondersteunt al OpenAI als eerste externe provider.
- [ ] **RM-086** In `config.yaml` optioneel een AI-provider, model en API-sleutel kunnen
      instellen. De sleutel ook uit een omgevingsvariabele kunnen lezen.
- [ ] **RM-087** Op basis van een beschrijving een CV-template laten genereren door
      bijvoorbeeld OpenAI en lokaal opslaan in `templates/` om te bekijken,
      aan te passen en te gebruiken.
- [ ] **RM-088** Experiment met AI om een volledig concept-CV te genereren. Geef als
      parameter een korte introductie mee, bijvoorbeeld je naam en herkomst.
      Gebruik openbare bronnen en persoonlijke context die je expliciet deelt.
      Vermeld per feit de bron en leg mogelijke verwisselingen met naamgenoten
      en onbevestigde details apart voor. Laat ontbrekende gegevens open.

## Langere termijn zonder geplande fase

- [x] **RM-089** In de terminal foutmeldingen in rood en waarschuwingen in oranje
      of geel weergeven. Houd beide ook zonder kleur herkenbaar.

- [x] **RM-103** Geef na meer CLI-opdrachten een korte tip die past bij het
      resultaat. Toon waar mogelijk een direct bruikbaar vervolgcommando,
      bijvoorbeeld `myresume build` na een geslaagde `myresume validate`.

- [ ] **RM-090** Verkennen hoe gebruikers de CLI via een pluginsysteem kunnen
      uitbreiden, bijvoorbeeld met Bash-scripts of andere uitvoerbare bestanden.

- [x] **RM-091** Met `myresume validate --all` de standaardbron, YAML- en JSON-varianten
      onder `resumes/` en publicatiebronnen controleren.
- [ ] **RM-092** `myresume build --all` overwegen om alle publicaties te genereren.

- [ ] **RM-093** Een eenvoudige beheerinterface voor `myresume serve` verkennen waarmee
      je bestaande CLI-functies via de browser kunt gebruiken. Begin met een
      overzicht van de CV's waarin je per publicatie de beschikbaarheid kunt
      in- of uitschakelen en een template kunt kiezen.

- [ ] **RM-105** Beproef `myresume edit [bestand]` als lichte lokale editor
      in dezelfde executable. Toon YAML met syntaxiskleuren naast een live
      HTML-voorbeeld in een systeem-WebView. Houd de UI en Go-logica
      gescheiden volgens MVC. Sla expliciet op en maak alleen via de PDF-knop
      een PDF. Toets op alle vijf bouwdoelen of de CLI zonder grafische
      omgeving blijft werken en streef naar maximaal 2 MiB extra per build.
      Houd de editor los van het publicatiebeheer uit RM-093.
      Inventariseer de overige functies van OpenResume en beoordeel per
      functie de meerwaarde en haalbaarheid voor lokaal gebruik in myresume.

- [ ] **RM-094** Onderzoeken of een externe Git-repository de ingebouwde templates als
      standaardbron kan vervangen. Behoud de voorrang van lokale templates
      en zorg dat geïnstalleerde templates offline bruikbaar blijven.

- [ ] **RM-095** Verkennen of bureaus meerdere persoonlijke werkmappen centraal kunnen
      beheren en publiceren. Dit idee valt buiten de MVP.

## Ontwerp

Houd het ophalen van bestanden, inlezen van CV-data, renderen en publiceren
van elkaar gescheiden. Begin met lokale bestanden en voeg Git en externe
diensten pas toe zodra een concrete functie die nodig heeft.
