# Proposal

## Why

Het ontwikkelimage bevat de Go-omgeving. Voor beheerders ontbreekt een kant-en-klaar image dat CV's lokaal kan publiceren en offline PDF's kan leveren.

## What Changes

- Bouw een afzonderlijk Linux-image met de CLI en een via `myresume setup` gecontroleerde browser.
- Start als gewone gebruiker met een alleen-lezen werkmap en test de server zonder extern netwerk.
- Publiceer via GHCR na een geslaagde test en gedocumenteerde controle op herdistributie.
- Houd de ontwikkelomgeving, CLI-standaarden, routes en toegangsregeling ongewijzigd.

## Capabilities

### New Capabilities

- `runtime-image` levert een getest serverimage per vrijgegeven versie.

### Modified Capabilities

## Impact

Nieuwe Dockerfile, containertest, gebruiksinstructies en publicatiestap. Lokale builds kunnen onafhankelijk van de andere roadmapvoorstellen starten. GHCR-publicatie vereist een releasetag en toestemming voor distributie van de meegeleverde browser.
