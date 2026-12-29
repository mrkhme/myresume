# Design

## Context

De basisimport levert tekstblokken met bronlocatie en waar beschikbaar stijl of positie. In het voorbeeld-CV van `internal/workspace` zijn er twee werkgevers en twee opleidingen. Alleen tekstwaarden terugvinden bewijst geen goede koppeling.

## Goals / Non-Goals

Breid de bestaande herkenning uit zonder extra taalinstelling of wijziging aan de standaardvelden. Houd de eenvoudige route voor één kolom beschikbaar.

## Decisions

- Behoud rij- en celgrenzen bij het lezen van DOCX-tabellen. Groepeer een datumcel met de functie of opleiding op dezelfde rij. Afzonderlijke sectiekoppen in twee cellen markeren zelfstandige kolommen. Gebruik voor een gepositioneerde bron de beschikbare kolom- en regelgrenzen. Een platte tekstlijst verliest deze verbanden.
- Herken koppen per sectie met een kleine lijst van vaste varianten, waaronder ‘Loopbaan’ en ‘Academic background’. Normaliseer hoofdletters, witruimte en afsluitende leestekens alleen voor vergelijking. Herken Nederlandse en Engelse maandnamen, afkortingen en open periodes per fragment, zodat taalwisseling mogelijk blijft.
- Koppel alleen bij een unieke kandidaat binnen de gevonden groep. Bij strijdige aanwijzingen gaat de originele tekst via de gedeelde controlepunten naar de YAML. Sorteer gekoppelde items op bronvolgorde. Laat de bestaande validator en schrijver verantwoordelijk voor uitvoer.

## Risks / Trade-offs

- Een tabel kan ook een volledige pagina indelen → toets per rij én per kolom met aparte voorbeelden.
- Een geldige datum kan bij de verkeerde baan horen → vergelijk volledige verwachte records inclusief periodes en volgorde. Meet ook ontbrekende waarden en onterechte toewijzingen.
