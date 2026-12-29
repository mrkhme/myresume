# Design

## Context

De CLI laadt de werkmap bij het starten en bij elke controle met dezelfde laadfunctie. De server vervangt zijn routetabel na verwerking en hergebruikt ongewijzigde publicaties. GET en HEAD delen de bestaande HTML-route.

## Goals / Non-Goals

Houd de tijdelijke selectie gelijk bij elke herlaadactie. Open alleen op verzoek een lokaal browservenster. Laat bewaking ook zonder JavaScript werken en beperk verversen tot geserveerde schermweergaven.

## Decisions

- Geef alleen expliciet ingestelde vlaggen via de bestaande opties aan `config.Load` door. Gebruik voor booleans de aanwezigheid van de vlag, zodat weglaten en expliciet uitzetten verschillen. Valideer ook lege waarden. Selecteer bij een bestand na het laden één tijdelijke publicatie uit de effectieve standaardbron, template en serverkeuze. Pas daarna de slug toe. Herhaal dit in dezelfde laadfunctie onder `--watch`.
- Gebruik voor `--open` het werkelijke luisteradres, met loopback bij een wildcard, correcte IPv6-notatie en een als URL-pad gecodeerde slug. Gebruik de standaardvoorziening van Windows, macOS of Linux zonder shellinterpolatie. Behandel het URL-argument als data en houd privégegevens uit meldingen. Start eenmaal na succesvol binden. Bij nul actieve routes blijft de browser gesloten.
- Geef de bewakingskeuze al bij de eerste voorbereiding door. Ken elke nieuw voorbereide publicatie een ondoorzichtige versie toe, onafhankelijk van gegevens of pad. Gebruik diezelfde versie in de schermpagina en een antwoordheader op de eigen HTML-route. Behoud de versie van hergebruikte pagina’s. Houd de printbytes intact bij het toevoegen van het script naast de eventuele downloadknop.
- Controleer vanuit de pagina ongeveer elke seconde met één HEAD-verzoek tegelijk naar dezelfde URL, zonder cache, verwijzer of redirects. Markeer controles zodat een inmiddels als download gebruikte route geen PDF maakt. Herlaad alleen bij een succesvolle HTML-respons met een nieuwe versie. Probeer opnieuw bij tijdelijke fouten en stop bij 404. Dit hergebruikt de routecontrole en vermijdt extra publieke endpoints of blijvende verbindingen.

## Risks / Trade-offs

- Elk open tabblad doet periodiek een klein verzoek. Beperk dit tot bewaking. Een ingetrokken publicatie blijft op een eerder geladen scherm mogelijk zichtbaar, zoals bij een opgeslagen kopie.
- Een expliciet bestand is een nieuwe publicatie. De einddatum en downloadbeperkingen van gelijknamige bestaande publicaties worden niet automatisch overgenomen. Documenteer dit bij `--host`, inclusief het risico van een netwerkadres en het lokale voorbeeld met `--download=false`.
- Stem bij integratie de webweergave af met RM-072 en behoud de gerichte bestandsbewaking van RM-097. Het ontwerp gebruikt geen aparte lijst met bestandstypen.
