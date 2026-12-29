# Design

## Context

`feedback` kent de uitvoerkanalen, de terminal en de globale vlaggen. De CLI kiest al willekeurig één tip uit de aangeboden opties. De lijstopdrachten beschikken over de gegevens om passende voorbeelden te maken.

## Goals / Non-Goals

Houd kleur lokaal bij de melding en bepaal tips uit het resultaat van de opdracht. Laat technische logs, HTTP-antwoorden en gegenereerde documenten ongemoeid.

## Decisions

- Kleur bij de bron van de melding. Pas na afscherming van gevoelige gegevens ANSI-rood of -geel toe op de volledige fout van de hoofdopdracht of de betreffende diagnosewaarde van `doctor`. Herstel de kleur vóór de volgende regel. Zo blijven uitlijning en de losse hulpregel intact en kan tekst in een bestandsnaam geen waarschuwing activeren.
- Beoordeel kleurondersteuning los van Unicode. Gebruik de bestaande terminalcontrole en controleer op Windows ook of de console ANSI verwerkt. Bij twijfel blijft tekst ongekleurd. Laat de console-instellingen ongemoeid.
- Gebruik `feedback.tip` na succes, bij lijsten pas nadat de tabel volledig is geschreven. Laat de opdracht de kandidaten kiezen. Geef na `build add` de exacte buildopdracht voorrang. Gebruik bij `build list` de werkelijke namen en bij `template list` de gevonden typen met respectievelijk html, md of docx. Behoud na gewone validatie de gerichte buildtip.
- Neem expliciete configuratie en relevante bron mee in nieuwe en bestaande tips. Gebruik alleen argumenten die veilig letterlijk te kopiëren zijn in de ondersteunde shells. Gebruik anders een algemene Engelse tip. Go-stringquoting alleen beschermt onvoldoende tegen shell-expansie.

## Risks / Trade-offs

- Willekeurige selectie kan dezelfde tip herhalen. Een vaste volgorde over losse processen vereist opgeslagen toestand. Test de beschikbare keuzes en de geldigheid van de getoonde tip zonder op een reeks verschillende uitkomsten te rekenen.
- De lopende wijziging `support-global-workspace` raakt eveneens de hoofdopdracht en diagnostiek. Gebruik de effectieve configuratie van de opdracht en controleer bij integratie de lokale en gedeelde werkmap. Geen vaste implementatievolgorde vereist.
