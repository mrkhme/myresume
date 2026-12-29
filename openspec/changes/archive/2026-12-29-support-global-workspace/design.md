# Design

## Context

`config.Load` gebruikt nu één basismap. `workspace.Init` controleert en schrijft in één doelmap. De CLI veronderstelt vaste voorbeeldnamen. De lopende wijzigingen voor optionele mappen en benoemde builds wijzigen dezelfde contracten. Verwerk die eerst, zodat archiveren geen oude mapstructuur of bestandsnamen terugbrengt.

## Goals / Non-Goals

Houd de gekozen configuratie en de map van het CV afzonderlijk bij. Behoud lokale werkmappen, bestaande validatie, templatevolgorde en de betekenis van expliciete paden. Laat beheeropdrachten die een bestaand bestand vereisen hun expliciete selectie behouden. Zo wijzigt `build add` nooit stilzwijgend gedeelde instellingen.

## Decisions

1. Kies het bestand centraal in `config.Load`. Controleer eerst de expliciete en lokale kandidaat zodat een defecte gebruikersconfiguratie zelfstandige projecten ongemoeid laat. Samenvoegen zou ontbrekende lokale velden onbedoeld invullen. Gebruik voor diagnose en bewaking het werkelijk gekozen bestand.
2. Gebruik bij automatische globale selectie de aanroepmap voor CV, publicatiebronnen en uitvoer, en de configuratiemap voor templates. Een expliciete `-c` behoudt de bestaande padregels, ook bij selectie van het gebruikersbestand. Behoud CLI-paden en absolute paden bij normaal gebruik.
3. Hergebruik de startconfiguratie met geldige benoemde builds en laat in de globale variant het veld `publications` weg. Een vaste route zou latere wijzigingen van bron of template negeren. De bestaande server onderscheidt een ontbrekende lijst al van een lege.
4. Controleer vóór setup beide locaties, inclusief lokaal configuratieconflict, vereiste mappen en voorbeeldbestanden. Gebruik bij creatie dezelfde afgeschermde bestandstoegang en exclusieve aanmaak als bij lokale initialisatie. Controleer de bron vóór padnormalisatie en voorkom ontsnapping via koppelingen. Houd de globale en lokale resultaten herkenbaar in de feedback.
5. Koppel de voorbeeldbuild zonder doel aan het werkelijk aanmaken van de bron. Gebruik de bronstam, de bestaande HTML-voorbeeldtemplate en uitvoermap, met PDF bij beschikbaar Chromium. Draai hiervoor geen willekeurige benoemde builds. Bij een expliciet doel blijft de voorwaarde van twee nieuwe YAML-bestanden gelden.
6. Gebruik de bestaande template-export en succesmelding met het opgeloste pad. Een automatische kopie van `modern` zou updates aan de ingebouwde versie afschermen.

## Risks / Trade-offs

- Gedeelde instellingen beïnvloeden alle mappen zonder lokaal bestand → documenteer de zoekvolgorde en toon bij fouten het geselecteerde pad.
- Een schrijffout tussen de twee locaties kan gedeeltelijke resultaten achterlaten → controleer vooraf, behoud bestaande bestanden en vul bij herhaling alleen ontbrekende onderdelen aan.
- Tests kunnen de echte gebruikersmap raken → isoleer gebruikersmap en werkdirectory per test, ook op Windows.

## Migration Plan

Geen conversie van bestaande bestanden. Werk de CLI-hulp, README, server- en templatedocumentatie en de achterhaalde tekst van RM-043 bij tijdens implementatie. Bij terugdraaien blijven de bestanden behouden en is weer een expliciet doel nodig.
