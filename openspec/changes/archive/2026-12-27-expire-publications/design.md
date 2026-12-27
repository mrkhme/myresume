# Einddatum op beide routes

## Context

`decodePublications` controleert nu drie velden. De server vervangt de routetabel atomair. Bij een ongeldig bewaakt CV kan de bijbehorende pagina ontbreken terwijl de route nog bestaat.

## Goals / Non-Goals

Beide routes delen één grens. Bewaar bestaande controles bij het laden, inclusief conflicten met verlopen routes. Er is geen achtergrondtaak of verwijdering van bestanden nodig.

## Decisions

- Gebruik UTC om afwijkingen tussen host en container te voorkomen. Parseer bij laden een datum met `time.DateOnly` en bewaar de exclusieve grens van de volgende dag als UTC-waarde in `config.Publication`. De nulwaarde betekent onbeperkt. Vermijd pointers zodat vergelijking bij herladen stabiel blijft.
- Neem de grens op in beide routes. Controleer die samen met de padzoekactie vóór de controle op een ontbrekende pagina en vóór toegang tot de PDF-cache. Gebruik dezelfde 404 en `no-store` als voor onbekende routes. Zo blijft de controle werken zonder periodieke verversing. Gebruik een vervangbare klok per server voor tests.
- Behoud de bestaande 503 bij een volledig ongeldige bewaakte configuratie. Een aangepaste einddatum wijzigt alleen de betrokken publicatie bij herladen. Zonder bewaking is voor een configuratiewijziging een herstart nodig.

## Risks / Trade-offs

- Een eerder gestart verzoek kan na de grens afronden. Documenteer het toetsmoment, UTC en de afhankelijkheid van een juiste systeemklok.
- Een oude CLI weigert het nieuwe veld. Verwijder bij terugdraaien eerst tijdelijke publicaties uit de configuratie om onbedoelde publicatie te voorkomen.
