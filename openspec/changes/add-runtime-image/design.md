# Design

## Context

De huidige Dockerfile bouwt een Go-ontwikkelomgeving. De CLI bewaart de gecontroleerde browser in het gebruikersprofiel en maakt tijdelijke bestanden per PDF. De server luistert standaard op loopback.

## Goals / Non-Goals

Eerst Linux/amd64 aantoonbaar werkend opleveren. Extra architecturen vereisen dezelfde proef op het doelplatform. Geen eigen browserinstallatiepad, publieke hosting of wijziging van de lokale CLI.

## Decisions

- Gebruik een aparte `Dockerfile.runtime` met beperkte bestaande bouwcontext. Kopieer alleen de gebouwde CLI naar een minimale Debian-laag met browserbibliotheken, certificaten en fonts. Zo blijven bronbestanden en ontwikkelgereedschap buiten de runtime.
- Stel een vaste gewone gebruiker met eigen schrijfbare thuismap in vóór setup. Houd tijdelijke opslag beschikbaar en koppel de werkmap afzonderlijk als `/data:ro`. Zo kan de renderer zijn profiel maken zonder schrijfrechten in het CV.
- Start `myresume serve` vanuit `/data`. Documenteer expliciet `MYRESUME_SERVER_HOST=0.0.0.0` bij poortkoppeling naar `127.0.0.1:8080:8080`. Zo kiest de beheerder wanneer de server buiten de container bereikbaar is.
- Draai de proef met uitgeschakeld extern netwerk en een aparte testclient in dezelfde netwerknaamruimte. Controleer gebruikers-ID, alleen-lezen koppeling, herkenbare HTML, leesbare PDF met de verwachte tekst en afgeschermde configuratie.
- Publiceer vanuit de releaseworkflow voor dezelfde tag en commit. Controleer vóór push het geteste image en de beoordeelde browserversie inclusief controlesom tegen een door beheerders goedgekeurd distributiebesluit. Ken schrijfrechten alleen toe aan de publicatiestap via een aparte job. Testbuilds blijven lokaal.

## Risks / Trade-offs

- Beperkte kernelondersteuning voor de browsersandbox → documenteer geteste hostvoorwaarden en blokkeer vrijgave bij fouten. Behoud de sandbox en vermijd geprivilegieerde containers.
- Onduidelijke herdistributierechten → laat de versie en voorwaarden beoordelen en houd GHCR-publicatie geblokkeerd zolang bewijs ontbreekt.

## Migration Plan

Voeg het image naast het bestaande ontwikkelimage toe. Een beheerder kan terug naar de vorige geteste versie door het eerdere image op digest te starten met dezelfde alleen-lezen werkmap.
