# Design

## Context

`resume.Load` is de gedeelde ingang voor validatie, builds, site-export en publicaties. De HTML-renderer registreert `markdownSource` en `markdown` afzonderlijk. Zowel modern als de gegenereerde starter raadpleegt de eerste functie.

## Goals / Non-Goals

Eén bestandscontrole voor alle CV-bronnen. De wijziging raakt geen templatebestanden op schijf bij gebruikers en verandert geen schema, veldinhoud of uitvoerformaten.

## Decisions

- Verwijder de Markdown-tak en kopverwerking in de gedeelde lezer. Afzonderlijke controles per opdracht kunnen uiteenlopen. Laat de bestaande extensiefilter bij de mapscan intact. Expliciete bronnen gaan altijd door de lezer.
- Verwijder `markdownSource` uit de functiemap en kies de bestaande platte weergave van modern en de starter. Een permanente functie die altijd onwaar teruggeeft zou verouderde voorwaarden verbergen. De onafhankelijke functie `markdown` behoudt haar filtering van HTML, afbeeldingen en links.

## Risks / Trade-offs

- Eerder gemaakte lokale templates kunnen falen → documenteer de vervanging ook voor gegenereerde componenten en platte templates.
- Een test met een oude bron kan vroegtijdig slagen bij een verwachte fout → zet de invoer van bestaande site- en assettests om naar geldige YAML zodat ze de oorspronkelijke fout blijven toetsen.

## Migration Plan

1. Bewaar het origineel. Kopieer eventuele kopvelden zonder de scheidingsregels naar YAML. Voeg de hoofdtekst als ingesprongen blok onder `summary: |` toe binnen de bestaande of nieuwe `basics`-mapping.
2. Vervang verwijzingen in configuratie, publicaties en scripts. Verwijder de voorwaarde met `markdownSource` uit eigen HTML-templates. Kies in de profielcontext `{{.}}` voor tekst of `{{markdown .}}` voor opmaak.
3. Controleer met `myresume validate --all` en een HTML-build per betrokken template. Bij terugkeer naar de eerdere versie blijven YAML en de expliciete functie bruikbaar.
