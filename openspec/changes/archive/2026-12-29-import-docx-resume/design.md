# Design

## Context

Het voorbeeld-DOCX bevatte alle 36 waarden uit het meegeleverde CV. Dezelfde alineastijl markeerde werkgevers, opleidingen en vaardigheden. Het schema vereist geen afzonderlijke velden.

## Goals / Non-Goals

Behoud tekst en volgorde. Reproduceer geen opmaak en maak DOCX geen algemene bron voor build of serve.

## Decisions

1. Registreer import via Cobra. Lees met archive/zip en encoding/xml zonder uitpakken of Word. Begrens pakketonderdelen, uitgepakte bytes en XML-diepte. Weiger ongeldige pakketten, macro's en overschrijdingen. Volg geen externe relaties.
2. Voeg tekstfragmenten per alinea samen met tabs en regeleinden. Bewaar geordende blokken met bronlocatie en beschikbare stijl. Conversie via Markdown kan stijlen verliezen. Neem leesbare kop- en voettekst eenmaal mee en markeer onduidelijke tabel- of tekstvakinhoud ter controle.
3. Bepaal eerst de sectie via Nederlandse en Engelse koppen, daarna records binnen die sectie. Koppel functie, werkgever en periode alleen bij duidelijke samenhang. Normaliseer datums tot de gegeven precisie. Eis minstens één inhoudelijk veld.
4. Gebruik de bestaande YAML-bibliotheek. Zet elk controlepunt op een eigen commentaarregel en neutraliseer regeleinden en besturingstekens. Controleer de uiteindelijke bytes via de YAML-decoder en resume.Validate. Gebruik exclusieve creatie met 0600 zoals in internal/workspace, controleer schrijven en sluiten en ruim bij falen uitsluitend eigen nieuwe uitvoer op.

## Risks / Trade-offs

- Verkeerde koppelingen → vergelijk volledige records in synthetische NL/EN-voorbeelden.
- Persoonsgegevens in opmerkingen → documenteer het risico bij delen en verlies van opmerkingen bij JSON-export.
- Lopende editorwijzigingen → deel de bestaande YAML-decoder zonder afhankelijkheid van de editor en stem root.go af.
