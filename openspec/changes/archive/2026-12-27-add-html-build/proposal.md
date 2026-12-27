# Proposal

## Why

Na `init` en `validate` kan een gebruiker het CV nog niet bekijken. Met één offline build wordt het voorbeeld uit de werkmap direct leesbaar in de browser.

## What Changes

- Voeg `myresume build [bestand]` toe voor één gevalideerd YAML- of JSON-CV.
- Genereer voorlopig uitsluitend HTML. Negeer `output.formats` bij de uitvoerkeuze en vermeld dit in de opdrachthulp.
- Gebruik de bestaande configuratie voor bron, template en uitvoermap. Schrijf standaard `dist/index.html`.
- Lever `modern` mee en ondersteun een eigen `index.html` in de werkmap of gedeelde templatemap. Geef templates toegang tot het volledige document, inclusief extra velden.
- Laat PDF, Chromium, server, nieuwe CLI-vlaggen, templatebeheer en het kopiëren van losse mediabestanden buiten deze wijziging.

## Capabilities

### New Capabilities

- `resume-build` — één lokaal CV als HTML genereren en veilig opslaan.

### Modified Capabilities

Geen. De bestaande opdrachten en configuratiestandaarden blijven gelijk.

## Impact

Een nieuwe Cobra-opdracht gebruikt de bestaande configuratielezer en CV-validatie. Een intern Go-pakket verzorgt de HTML-weergave met de standaardbibliotheek. Er zijn geen nieuwe externe afhankelijkheden nodig.
