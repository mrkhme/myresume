# Proposal

## Why

Een PDF moet offline uit het gerenderde CV kunnen ontstaan zonder handmatig browserbeheer. Alleen een bewuste installatieopdracht mag daarvoor software ophalen.

## What Changes

- Voeg `myresume setup` toe voor een vastgelegde, gecontroleerde versie van Chrome Headless Shell buiten de werkmap.
- Bied lokale omzetting van zelfstandige HTML naar PDF aan voor build en server. Deze aanroepers en hun templatekeuze vallen onder afzonderlijke wijzigingen.
- Geen automatische downloads, browserdetectie of installatie van systeempakketten.

## Capabilities

### New Capabilities

- `pdf-renderer` — installatie en lokaal gebruik van de PDF-renderer.

### Modified Capabilities

Geen.

## Impact

Nieuwe opdracht in de CLI en een intern pakket met de Go-standaardbibliotheek. De renderer gebruikt gebruikersruimte en een tijdelijke map per omzetting.
