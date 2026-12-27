## Context

OpenSpec init kan de projectconfiguratie aanpassen. De Ponytail-plugin bevat skills en hooks die Codex ook rechtstreeks per project kan laden.

## Goals / Non-Goals

Isoleer de installatie per checkout. Laat myresume en persoonlijke agentinstellingen ongemoeid.

## Decisions

Gebruik npm ci met een lockfile onder tools. Genereer de OpenSpec-skills in een tijdelijke map onder `tools/node_modules` en ruim die na afloop op. Kopieer de skills samen met de Ponytail-skills naar `.agents/skills`. Koppel de drie hooks via `.codex/hooks.json` en `.codex/ponytail.cjs` aan de lokaal geïnstalleerde scripts. Bewaar de status in `.codex/.ponytail/`.

RTK is een zelfstandige CLI. Gebruik de juiste versie op PATH of pak het gecontroleerde releasebestand uit in de lokale npm-binmap. De projectskill beschrijft expliciete opdrachten zodat bestaande hooks en persoonlijke agentconfiguratie ongemoeid blijven.

## Risks / Trade-offs

De relatieve hookpaden vereisen een sessie vanuit de projectmap. De gebruiker beoordeelt de hooks zelf in Codex.
