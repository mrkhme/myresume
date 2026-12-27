# Design

## Context

De HTML-renderer levert zelfstandig opgemaakte bytes. Zowel server als build gebruiken dezelfde omzetting. De bestaande CLI registreert Cobra-opdrachten centraal.

## Goals / Non-Goals

Eén vaste download per doelplatform, geen gedeelde browserprofielen of browserdaemon. De keuze tussen web- en printtemplate blijft bij de aanroeper.

## Decisions

- Gebruik de officiële Chrome for Testing headless shell voor Windows x64, Linux en macOS op x64 en arm64. Leg SHA-256 van het archief en de uitgepakte inhoud per platform vast. Installeer pas na controle vanuit een tijdelijke map. Bewaar vervangen beschadigde installaties apart.
- Gebruik de ingebouwde afdrukopdracht van Chromium zodat de CLI geen stuurprogramma of extra Go-afhankelijkheid nodig heeft. Werk met tijdelijke bestanden, een privéprofiel, beperkte looptijd en geblokkeerde externe pagina-inhoud.
- `chromium.PDF(ctx, html)` levert bytes en een fout. `errors.Is(err, chromium.ErrNotInstalled)` laat de server gericht HTTP 503 geven. Alleen `setup` brengt een netwerkverbinding voor de installatie tot stand.

## Risks / Trade-offs

Integriteitscontrole leest de installatie voor gebruik. De server kan de resulterende PDF cachen. Op Linux moeten de systeemlibraries en sandboxvoorzieningen aanwezig zijn. Laat de sandbox ingeschakeld.
