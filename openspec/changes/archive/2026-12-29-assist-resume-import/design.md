# Design

## Context

De lokale import levert vóór serialisatie al controlepunten. RM-085 moet providerkeuze en onderscheid tussen lokale en externe uitvoering nog leveren.

## Goals / Non-Goals

Hergebruik die keuze en het commentaarformaat. Vermijd eigen modelconfiguratie en modeltoegang tot bestanden of tools.

## Decisions

1. Controleer vlaggen en bestemming vóór de eerste modelaanroep. Weiger --allow-remote-ai zonder --ai en onbekende bestemmingen. Sta geen wisseling van provider of doorsturen naar andere bestemmingen toe. Sla toestemming nooit op.
2. Stuur uitsluitend de benodigde twijfeltekst met tijdelijk nummer en een vaste lijst veldnamen. Vraag alleen paren van nummer en veld. Dit begrenst het antwoord beter dan gegenereerde YAML.
3. Begrens tijd en antwoordgrootte. Verwerp de gehele respons bij onbekende of dubbele nummers, extra velden of ongeldige veldnamen. Bouw suggesties lokaal op uit toegestane namen en originele tekst en doorloop de normale validatie.

## Risks / Trade-offs

- Gevoelige tekst kan het apparaat verlaten → licht dit bij de vlag toe, vereis toestemming en scherm ook foutmeldingen af.
- Een geldige suggestie kan inhoudelijk fout zijn → handmatige verwerking blijft nodig.
- RM-085 staat open → toets het providercontract vóór implementatie met een testprovider.
