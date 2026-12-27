# Design

## Context

De bestaande HTML-renderer gebruikt een gevalideerd document en levert web- en printweergaven op. Word-uitvoer moet ook zonder aangeleverd Word-sjabloon bewerkbaar zijn.

## Goals / Non-Goals

Onderzoek lokale, bewerkbare tekst, volgorde en veilige tekstverwerking. De proef beoogt geen volledige velddekking, opmaakgelijkheid met HTML of productieformaat.

## Decisions

- Vergelijk een directe omzetting van gevalideerde CV-velden naar WordprocessingML in Go met omzetting van de bestaande HTML via een externe Pandoc-opdracht. De directe route vermijdt een tweede uitvoerbaar programma en geeft expliciete controle over opgenomen velden. HTML-conversie kan bestaande sectiekeuzes benutten, maar de verwerking van CSS en afhankelijkheden vraagt aparte toetsing.
- Beproef de directe route met de standaardbibliotheek in een geïsoleerde Go-test. Controleer het archief, onderlinge verwijzingen, afzonderlijke alinea's, Unicode, XML-tekens en afwezigheid van een verborgen veld. Schrijf alleen op verzoek een voorbeeld voor handmatige controle.
- Adviseer verdere uitwerking alleen na beoordeling van bewerkbaarheid in Word. Leg niet-uitgevoerde proeven expliciet vast.

## Risks / Trade-offs

- Een leesbaar archief bewijst geen Word-compatibiliteit → beschrijf een proef waarin iemand tekst wijzigt, opslaat en heropent.
- Directe veldselectie wijkt mogelijk af van een gekozen HTML-template → behandel de keuze van zichtbare velden als expliciete ontwerpbeslissing voor de eventuele productiefunctie.
