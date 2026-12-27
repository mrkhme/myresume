# Design

## Context

De bestaande Cobra-root maakt per aanroep een eigen opdrachtboom. Viper behandelt nu alleen diagnostiek. De executabletests gebruiken al tijdelijke mappen. De bestaande persoonlijke werkmap kan een masterbestand en een eigen Git-configuratie bevatten.

## Goals / Non-Goals

Houd het aanmaken van startbestanden onafhankelijk van het lezen van een bestaande configuratie. Beperk de nieuwe gebruikersinterface tot `init <map> [--example]`. De configuratielezer wordt intern getest. De vlaggen voor bestandselectie, build en server volgen bij de opdrachten die ze gebruiken. CV-validatie, assetresolutie, routeconflicten, installatie en Git-beheer vallen buiten deze change.

## Decisions

1. **Opdracht.** Registreer een aparte constructor in `internal/cli`. Controleer het aantal argumenten en lege invoer vóór padnormalisatie. Anders kan een lege tekenreeks de huidige map aanwijzen. Meld het gebruik via de bestaande foutafhandeling. Laat `init --help` zonder doel werken.
2. **Bestanden.** Laat `internal/workspace` de vaste startstructuur aanmaken. Controleer eerst alle bekende paden en weiger typeconflicten en symbolische links op te beheren onderdelen. Gebruik exclusieve bestandscreatie. Sla bestaande reguliere bestanden over. Maak ook bij een bestaande config alleen de standaardstructuur binnen het gekozen doel aan. Volg geen verwijzingen naar externe CV's.
3. **Startinhoud.** Schrijf alleen `version: 1` naar een nieuwe config en `basics: {}` naar een nieuw leeg CV. Houd het optionele voorbeeld klein en fictief. Zo blijven defaults centraal en is de werkmap meteen bruikbaar zonder persoonlijke informatie.
4. **Instellingen.** Gebruik in `internal/config` getypeerde instellingen voor versie, resume, templates, output, server en publicaties. Valideer de YAML-sleutels en typen vóór samenvoegen, met afzonderlijke controle van publicatievelden. Houd Viper lokaal per aanroep en maak expliciet onderscheid tussen afwezig, false en nul. Accepteer poorten 1 tot en met 65535. Beperk uitvoerformaten tot html en pdf.
5. **Bronvolgorde.** Bewaar de herkomst van padwaarden tot ze zijn opgelost. Gebruik `filepath` en een meegegeven aanroepmap. Relatieve standaardpaden horen bij de gekozen werkmap. Gebruik voor relatieve omgevingswaarden de aanroepmap. Lees alleen de lokale config.yaml of een expliciet gekozen bestand. Zoek nooit in bovenliggende mappen.

## Risks / Trade-offs

- Een I/O-fout kan een gedeeltelijke werkmap achterlaten. Meld het pad en de oorzaak. Maak bij opnieuw uitvoeren ontbrekende onderdelen aan en verwijder geen gebruikersbestanden.
- Een expliciet opgegeven template kan onbedoeld verloren gaan als een CLI-default meetelt. Test elke laag met én zonder expliciete waarde.
- Hulp en gewone versie-informatie moeten onafhankelijk blijven van defecte configuratie. Vermijd het laden van werkmapbestanden in de algemene Cobra-hook.
