# Design

## Context

De server maakt per publicatie een HTML- en printweergave, reserveert twee routes en bewaart een PDF op aanvraag. De CLI controleert Chromium nu alleen voor de status. De server vergelijkt publicaties bij het herladen op waarde.

## Goals / Non-Goals

Gebruik één effectieve keuze voor pagina, route en status. De site blijft zonder JavaScript bruikbaar. Het uitschakelen van een serverdownload kan geen eerder verkregen kopieën intrekken of afdrukken door bezoekers verhinderen.

## Decisions

- Lees de optionele booleans strikt. Onderscheid weglaten en expliciet uitzetten tijdens het laden. Pas na het lezen van de volledige YAML de serverstandaard toe, ook op de impliciete homepage. Volg de bestaande voorrang voor `MYRESUME_SERVER_DOWNLOAD`. Bewaar de effectieve waarde per publicatie zodat dezelfde configuratie bij elke controle gelijk blijft.
- Houd beide paden in de conflictcontrole. Weiger een uitgeschakelde download bij routeafhandeling vóór cachetoegang of generatie. Gebruik de bestaande atomaire vervanging van routes bij herladen. Beoordeel beschikbaarheid van Chromium apart met de bestaande controle, zonder proefrender. Een ontbrekende renderer bij een toegestane download behoudt de bestaande 503.
- Voeg de link uitsluitend toe aan de geserveerde schermweergave. Hergebruik `DownloadPath`, codeer het pad als URL en escape het HTML-attribuut. Gebruik een echte link met zichtbare focus, decoratief icoon, afgeschermde CSS en een printregel. Bepaal de lengte van GET en HEAD uit dezelfde uiteindelijke bytes. Houd de oorspronkelijke printweergave intact, ook als die het geheugen met HTML deelt.
- Laat de CLI dezelfde effectieve keuzes gebruiken. Houd verlopen paden en UUID’s afgeschermd volgens de bestaande regels. De wijziging voor CLI-kleuren raakt een andere eis. Controleer bij samenvoegen ook de impliciete homepage uit `support-global-workspace`.

## Risks / Trade-offs

- Een bestaande pagina in een open tab kan een verouderde knop tonen. Na herladen van de configuratie geldt de blokkade meteen voor nieuwe verzoeken. Een lopende download kan afronden. Automatisch verversen van de browser valt onder RM-059.
- Eigen templates kunnen afwijkende HTML of CSS bevatten. Test fragmenten, speciale tekens in paden, smalle schermen en afdrukken. Vermijd blind vervangen van tekst in scripts of commentaar.
- Een expliciete omgevingswaarde kan een publicatiekeuze overschrijven. Documenteer die voorrang naast het configuratievoorbeeld.
