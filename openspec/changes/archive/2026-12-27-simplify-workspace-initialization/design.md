# Design

## Context

De configuratielezer vult nu altijd twee formaten in. Daardoor kan de build een expliciete PDF-keuze niet onderscheiden van een standaardwaarde. De server maakt routes uit de publicatielijst. De bestaande build vervangt uitvoer terwijl init uitsluitend ontbrekende bestanden toevoegt.

## Goals / Non-Goals

Een werkmap met alleen `resume.yaml` moet direct werken. Houd de gewone build bruikbaar voor herhaalde exports. Laat website-export, losse templates, serverdownloads op aanvraag en expliciete padkeuzes intact. Er komt geen migratie of tweede configuratieschema.

## Decisions

1. **Standaardwaarden delen.** Gebruik in de configuratielezer `resume.yaml` en uitvoermap `.` ten opzichte van de werkmap. Behoud de bestaande padregels voor `-c`. Houd ontbrekende publicaties apart van een opgegeven lijst, ook bij `--watch`. Vul alleen bij afwezigheid na toepassing van overrides één route in met de effectieve bron en template. Een expliciete lijst vervangt de standaard volledig. Een expliciet gekozen ontbrekend bestand of ongeldige YAML blijft een fout.
2. **Leesbare voorbeelden.** Neem een fictief cv en toegelichte YAML mee in de binary. Test de geladen startconfiguratie tegen de ingebouwde waarden. Schrijf de publicatie expliciet uit. Wie later een andere bron wil publiceren, past ook de publicatie aan. Houd formaten als commentaar zodat een latere installatie direct effect heeft.
3. **Detectie bij de build.** Bewaar afwezigheid van formaten tot de build. Hergebruik de lokale installatiecontrole van de PDF-renderer. Zonder bruikbare installatie kiest de CLI HTML, met installatie HTML en PDF. Voer deze controle niet uit voor expliciet alleen HTML, validatie of site-export. Laat fouten bij gevraagde PDF of tijdens renderen zichtbaar. Gebruik geen systeembrowser of impliciete download.
4. **Installatie op verzoek.** Controleer eerst argumenten en conflicterende paden. Roep voor `--setup` dezelfde installatie aan als voor `setup`, vóór het schrijven van de werkmap. Dit voorkomt een half geïnitialiseerde werkmap bij een mislukte download. Houd de installatie buiten de werkmap.
5. **Veilige voorbeeldbuild.** Deel validatie, renderen en formaatkeuze met build. Gebruik de vaste startinstellingen binnen het doelpad en laat omgevingsvariabelen geen uitvoer omleiden. Maak alleen bij twee nieuwe YAML-bestanden de preview. Gebruik de bestaande exclusieve schrijfwijze van init voor alle nieuwe bestanden, inclusief HTML en PDF. Behoud de vervangende schrijfwijze voor gewone builds. Bij een renderfout blijven de YAML-bestanden bruikbaar voor een latere `build`.

## Risks / Trade-offs

- Een standaardroute kan een persoonlijk cv tonen. Bind standaard uitsluitend aan loopback, serveer alleen publicatieroutes en documenteer `publications: []`.
- Een bestaande preview kan verouderd zijn. Vermeld in de help dat opnieuw bouwen via `build` gaat.
- Automatische uitvoer verschilt per machine. Documenteer vaste formaten voor reproduceerbare exports. Het runtime-image kan onafhankelijk blijven bouwen met `setup` en expliciete publicaties.

## Migration Plan

Werk voorbeelden, help, roadmap en tests samen bij vóór de eerste release. Bestaande bestanden blijven staan. Wie oude bestandsnamen wil gebruiken, kan expliciete bron- en mapinstellingen kiezen. Bij terugdraaien van de code blijven gebruikersbestanden ongemoeid.
