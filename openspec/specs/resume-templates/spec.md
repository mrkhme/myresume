# resume-templates Specification

## Purpose

Een gebruiker kan lokale CV-templates inventariseren en zelfstandig bruikbare weergaven voor scherm en afdruk maken.

## Requirements

### Requirement: Beschikbare templates
`myresume template list` MUST zonder CV per effectieve templatenaam één regel op stdout geven met de kolommen `NAME TYPE VERSION SOURCE`, gesorteerd op naam. De bronvolgorde is werkmap, gebruikersmap en ingebouwd, ongeacht het type. Een ontbrekend lokaal `VERSION`-bestand geeft versie `-`.

#### Scenario: Lokale versie
- **WHEN** de werkmap en de gebruikersmap beide een eigen `modern/index.html` bevatten en het lokale `VERSION`-bestand tekst `2.0` bevat
- **THEN** toont de lijst voor modern alleen de werkmapversie als `modern html 2.0 workspace`

#### Scenario: Andere typen onder dezelfde naam
- **WHEN** de werkmap `brief/index.md` zonder versie bevat en de gebruikersmap `brief/index.html`
- **THEN** toont de lijst voor brief alleen `brief md - workspace`

#### Scenario: Oude opdracht
- **WHEN** de gebruiker `myresume templates list` uitvoert
- **THEN** meldt de CLI een onbekende opdracht en eindigt met een foutcode

### Requirement: Afdruk kiezen
Voor PDF met een HTML-template MUST de gekozen templatemap bij aanwezigheid `print.html` gebruiken en anders de webweergave. Een build van alleen HTML MUST een defect afdruktemplate negeren. Een Markdown-template MUST voor PDF altijd de webweergave van het Markdown-document gebruiken.

#### Scenario: Eigen afdruk
- **WHEN** de werkmaptemplate een aparte afdruk bevat
- **THEN** gebruikt de afdruk het eigen bestand en blijft de webweergave gebaseerd op `index.html`

#### Scenario: Geen afdrukbestand
- **WHEN** het gekozen template alleen een webweergave bevat
- **THEN** gebruikt de afdruk dezelfde HTML inclusief printstijlen

#### Scenario: Markdown met losse afdrukbestanden
- **WHEN** naast index.md een defecte print.html en een eigen style.css staan
- **THEN** gebruikt de PDF uitsluitend de ingebouwde opmaak van de Markdown-weergave

### Requirement: Lokale bronnen insluiten
De templatefuncties `image`, `asset` en `style` MUST lokale rasterafbeeldingen en zelfstandige stylesheets invoegen zonder netwerktoegang. Relatieve CV-afbeeldingen beginnen bij het CV, templatebestanden bij het template. Het ingebouwde template MUST externe profielfoto's overslaan.

#### Scenario: Gelijke bestandsnamen
- **WHEN** een template `image` en `asset` gebruikt voor verschillende PNG-bestanden met dezelfde relatieve naam
- **THEN** bevat het resultaat de foto uit de CV-map en de afbeelding uit de templatemap

### Requirement: Markdown per tekstveld
De templatefunctie `markdown` MUST in web- en afdruktemplates een tekstveld als alinea’s, koppen, lijsten, nadruk, vet, code en absolute HTTPS-links kunnen tonen. Ze MUST invoer als tekst beschermen tegen actieve HTML, geen afbeeldingen, andere linkdoelen of scripts insluiten en geen bestanden of netwerkbronnen ophalen. Gewone veldverwijzingen MUST de oorspronkelijke tekst veilig weergeven.

#### Scenario: Optionele opmaak
- **WHEN** een template `{{markdown .basics.summary}}` naast `{{.basics.summary}}` zet voor de YAML-tekst `**Go**`
- **THEN** verschijnt eerst Go in vet en daarna letterlijk de tekst met sterretjes

#### Scenario: Onvertrouwde inhoud
- **WHEN** een gepubliceerd CV een script, een JavaScript-link, een externe afbeelding en een geldige HTTPS-link in Markdown bevat
- **THEN** levert alleen de HTTPS-link een actieve verwijzing op en kan geen script of afbeelding uit het veld laden

### Requirement: Lokale template aanmaken
`myresume template init <naam>` MUST zonder `--from` en zonder CV een minimale template in `templates.directory` aanmaken zonder `print.html` of wijzigingen aan de configuratie. De optie `--type` MUST `html` (standaard, met aparte `style.css`) en `md` (uitsluitend Markdown-bestanden) accepteren. De opdracht MUST precies één geldige templatenaam vereisen en een bestaand doel ongemoeid laten.

#### Scenario: Standaard met bouwblokken
- **WHEN** de gebruiker `myresume template init zakelijk` uitvoert met de standaardinstellingen
- **THEN** bevat `templates/zakelijk/` een `index.html`, een `style.css` en in `components/` de gebruikte bestanden `header.html`, `summary.html`, `work.html`, `education.html` en `skills.html`
- **AND** de template is direct te kiezen met `--template zakelijk`

#### Scenario: Alle HTML in één bestand
- **WHEN** de gebruiker `myresume template init brief --flat` uitvoert met `templates.directory` ingesteld op `ontwerpen`
- **THEN** bevat `ontwerpen/brief/` uitsluitend `index.html` en `style.css`
- **AND** hetzelfde CV heeft dezelfde inhoud en vormgeving als bij de standaardvariant

#### Scenario: Markdown met bouwblokken
- **WHEN** de gebruiker `myresume template init compact --type md` uitvoert met de standaardinstellingen
- **THEN** bevat `templates/compact/` alleen `index.md` en in `components/` de gebruikte bestanden `header.md`, `summary.md`, `work.md`, `education.md` en `skills.md`

#### Scenario: Markdown in één bestand
- **WHEN** de gebruiker `myresume template init compact --type md --flat` uitvoert
- **THEN** bevat de nieuwe map alleen `index.md` met dezelfde inhoud en opmaak als de variant met bouwblokken voor hetzelfde CV

#### Scenario: Ongeldig of bestaand doel
- **WHEN** een naam ontbreekt, meerdere namen zijn opgegeven, de naam een pad is, het type onbekend is of het doel al bestaat
- **THEN** stopt de opdracht met een foutcode zonder bestanden aan te maken of te wijzigen

### Requirement: Herbruikbare bouwblokken
De renderer MUST definities uit `components/*.html` van de gekozen template automatisch beschikbaar maken voor `index.html` en een eventuele `print.html`. Templates zonder componentenmap MUST blijven werken.

#### Scenario: Gedeelde kop
- **WHEN** beide weergaven `{{template "header" .}}` aanroepen en `components/header.html` de definitie levert
- **THEN** tonen beide de kop met de gegevens van het gekozen CV

#### Scenario: Gewijzigd bouwblok
- **WHEN** met `serve --watch` een bouwblok van één van twee onafhankelijke templates wijzigt
- **THEN** vernieuwt alleen de betrokken publicatie en vervalt alleen haar PDF-cache

### Requirement: Eenduidig templatetype
De CLI MUST het type afleiden van het hoofdbestand in de templatemap. Alleen `index.html` geeft type `html` en alleen `index.md` geeft type `md`. De mapnaam bepaalt het type niet. Bij beide hoofdbestanden MUST de CLI de kandidaat afwijzen met een fout die de map en beide bestanden noemt. Mappen zonder hoofdbestand MUST de CLI overslaan.

#### Scenario: Vrije naam
- **WHEN** `templates/brief/` alleen `index.md` bevat en `templates/oud-md/` alleen `index.html`
- **THEN** herkent de CLI `brief` als `md` en `oud-md` als `html`

#### Scenario: Dubbel hoofdbestand
- **WHEN** `template list` in de werkmap beide hoofdbestanden vindt onder `templates/brief/`
- **THEN** faalt de opdracht met vermelding van `brief`, `index.html` en `index.md`

### Requirement: Markdown-template uitvoeren
Een Markdown-template MUST het volledige gevalideerde document met originele veldnamen krijgen en `index.md` met eventuele definities uit `components/*.md` als UTF-8 CommonMark verwerken. Het ingebouwde `modern-md` MUST lege secties en onbekende velden overslaan en gewone koppen, alinea's en lijsten gebruiken zonder YAML-kop, eigen syntaxis of ingesloten HTML.

#### Scenario: Meegeleverd voorbeeld
- **WHEN** iemand het voorbeeld met `--template modern-md --format md` bouwt
- **THEN** bevat `resume-modern-md.md` John Doe als kop en zijn werkervaring en opleidingen zonder lege secties

#### Scenario: Eigen bouwblok
- **WHEN** een eigen index.md via een definitie uit components/work.md een extra veld bij een werkervaring opneemt
- **THEN** verschijnt het veld op de gekozen plek en werkt dezelfde inhoud ook rechtstreeks in een platte index.md

### Requirement: Veilige conversie van Markdown
Bij conversie naar HTML en PDF MUST de renderer CommonMark-opmaak behouden, ruwe HTML inactief houden, uitsluitend absolute HTTPS-links activeren en geen afbeeldingen of externe bronnen laden.

#### Scenario: Onvertrouwde profieltekst
- **WHEN** het profiel vetgedrukte tekst, een script, een afbeelding, een JavaScript-link en een HTTPS-link bevat
- **THEN** blijft de nadruk zichtbaar, werkt alleen de HTTPS-link en worden geen scripts uitgevoerd of bronnen opgehaald

### Requirement: Ingebouwde template exporteren
`myresume template init <naam> --from <bron>` MUST zonder CV of configuratiewijziging een zelfstandige lokale kopie in `templates.directory` aanmaken. Alleen de ingebouwde bron bepaalt het type. De kopie MUST standaard losse componenten gebruiken en met `--flat` alle definities in het hoofdbestand opnemen. Beide varianten MUST voor hetzelfde CV de inhoud en de scherm- en afdrukweergave van de ingebouwde bron behouden.

#### Scenario: HTML met alle secties
- **WHEN** iemand `myresume template init zakelijk --from modern` uitvoert terwijl lokaal een Markdown-template met de naam modern bestaat
- **THEN** bevat `templates/zakelijk/` de ingebouwde HTML-opmaak met `index.html`, `style.css` en bewerkbare secties in `components/`, waaronder werkervaring en projecten

#### Scenario: Platte HTML in een aangepaste map
- **WHEN** iemand `myresume template init brief --from modern --flat` uitvoert met `templates.directory` ingesteld op `ontwerpen`
- **THEN** bevat `ontwerpen/brief/` alleen `index.html` en `style.css`

#### Scenario: Markdown met en zonder componenten
- **WHEN** iemand `myresume template init compact --from modern-md` en `myresume template init kort --from modern-md --flat` uitvoert
- **THEN** bevat compact een `index.md` en losse Markdown-componenten in `components/` en bevat kort alleen `index.md`
- **AND** beide leveren dezelfde Markdown als de ingebouwde bron

#### Scenario: Ongeldige export
- **WHEN** de bron leeg, onbekend of uitsluitend lokaal is, `--type` expliciet is opgegeven, de doelnaam ontbreekt, meervoudig of ongeldig is of het doel al bestaat
- **THEN** stopt de opdracht met een foutcode zonder bestanden aan te maken of te wijzigen

### Requirement: Exportlocatie bevestigen
Bij `myresume template init <naam> --from <bron>` MUST de CLI de effectieve `templates.directory` gebruiken en na succes op stdout het absolute pad van de aangemaakte templatemap tonen. Bij een fout MUST de succesmelding uitblijven.

#### Scenario: Gedeelde export
- **WHEN** iemand met de globale standaardconfiguratie `myresume template init zakelijk --from modern` uitvoert
- **THEN** staat de kopie in `~/.myresume/templates/zakelijk/` en toont de melding het volledige pad met de gebruikersmap uitgeschreven

#### Scenario: Eigen templatemap
- **WHEN** de lokale of expliciet gekozen configuratie `ontwerpen` als templatemap gebruikt
- **THEN** verschijnt de export onder `ontwerpen` naast dat configuratiebestand en vermeldt de melding dat absolute doelpad

### Requirement: Lokale bestanden in stylesheets
Voor CSS geladen via `style` MUST de renderer relatieve `url(...)`-verwijzingen oplossen vanaf de map van het stylesheet. WOFF2, WOFF, TTF, OTF, PNG, JPEG, GIF en WebP MUST offline werken. Zelfstandige en geserveerde HTML en de gekozen PDF-weergave MUST de bronnen insluiten. Bestaande data-URL’s, fragmenten, commentaar en tekst die op een verwijzing lijkt MUST ongewijzigd blijven.

#### Scenario: Lettertype en achtergrond
- **WHEN** `css/style.css` in een HTML-template `@font-face` met `url('../fonts/Inter.woff2')` en `background-image: url(../images/header.png)` bevat
- **THEN** werken lettertype en afbeelding in de zelfstandige HTML zonder toegang tot de templatebestanden en gebruikt de afdrukweergave met dezelfde CSS beide bronnen offline

#### Scenario: Meerdere verwijzingen
- **WHEN** een regel meer dan één URL bevat, waaronder een dubbel aangehaald pad met spaties, en een commentaar en een tekenreeks de tekst `url(mist.png)` bevatten
- **THEN** verwerkt de renderer alle werkelijke verwijzingen zonder `mist.png` te openen

#### Scenario: Afzonderlijke afdruk
- **WHEN** uitsluitend het stylesheet van `print.html` een ontbrekend font gebruikt
- **THEN** slaagt een build van alleen HTML en faalt een PDF-build vóór het schrijven

### Requirement: Grenzen aan CSS-bestanden
Een nieuw via CSS ingelezen bestand MUST een regulier bestand van een ondersteund type binnen de gekozen templatemap zijn. De renderer MUST ontbrekende of ongeldige bronnen, absolute en externe URL’s, netwerkpaden, ontsnapping uit de template en `@import` afwijzen zonder netwerktoegang of gedeeltelijke uitvoer. De fout MUST het betreffende stylesheet en de oorzaak aangeven.

#### Scenario: Buiten de template
- **WHEN** een verwijzing via bovenliggende mappen of een symbolische koppeling buiten de templatemap wijst
- **THEN** stopt de verwerking zonder inhoud van dat doel te lezen of te publiceren

#### Scenario: Verboden bron
- **WHEN** een stylesheet een HTTPS-adres, UNC-pad, importregel of tekstbestand vermomd als font gebruikt
- **THEN** faalt de build zonder externe aanvraag en blijft bestaande uitvoer behouden

### Requirement: Twee ingebouwde teksttemplates
`template list` MUST de ingebouwde templates `unicode` en `ascii` als type `txt` tonen volgens de bestaande selectievolgorde. Dit zijn vaste weergaven zonder bewerkbaar bronbestand. De CLI MUST een poging ze via `template init --from` te kopiëren afwijzen zonder schrijfacties.

#### Scenario: Lokale naam
- **WHEN** de werkmap een eigen `unicode/index.html` bevat
- **THEN** toont en gebruikt de CLI de lokale HTML-template en geeft een aanvraag voor TXT een formaatfout zonder terugval

#### Scenario: Vaste weergave kopiëren
- **WHEN** iemand `template init nieuw --from ascii` uitvoert
- **THEN** legt de CLI uit dat deze vaste weergave geen kopieerbare bron heeft en blijft de doelmap afwezig

### Requirement: Leesbaar tekst-CV
Beide teksttemplates MUST dezelfde CV-inhoud als UTF-8 met maximaal 80 zichtbare kolommen per regel leveren. Tabellen, koppen en lijsten MUST uitgelijnd blijven bij regelomloop. De variant `unicode` gebruikt Unicode-kaders, `ascii` uitsluitend ASCII voor de opmaak. Behoud de bronvolgorde binnen gevulde CV-secties. Laat lege secties, afbeeldingen, metadata, extra velden en terminalbesturingscodes weg.

#### Scenario: Vaardigheden en ervaring
- **WHEN** een CV meerdere vaardigheden en werkervaring met lange hoogtepunten bevat
- **THEN** staan categorieën en vaardigheden in uitgelijnde tabelkolommen en beginnen vervolgregels onder de tekst van het lijstitem
- **AND** gebruiken de kaders respectievelijk `┌─┐│└┘` en `+-|`

#### Scenario: Tekens en lange waarden
- **WHEN** een CV ‘Zoë’, samengestelde accenten, brede tekens en een lange URL bevat
- **THEN** blijven namen en volledige URL leesbaar, worden tekens niet halverwege afgebroken en blijven de rechterranden uitgelijnd

#### Scenario: Alleen zichtbare CV-inhoud
- **WHEN** een profiel Markdown-nadruk, een tekstlink, lege opleidingen en een extra intern veld bevat
- **THEN** verschijnt de profieltekst zonder opmaakmarkeringen met leesbaar linkdoel en ontbreken de lege kop en de interne waarde
