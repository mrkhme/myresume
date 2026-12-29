# developer-tools Specification

## Purpose

Ontwikkelaars kunnen OpenSpec, Ponytail en RTK per project gebruiken zonder hun persoonlijke agentconfiguratie te wijzigen.

## Requirements

### Requirement: Lokale ontwikkeltools
De installatie MUST OpenSpec en de skills en hooks van Ponytail per project beschikbaar maken met vastgelegde versies, zonder Codex CLI te installeren.

#### Scenario: Installatie herhalen
- **WHEN** een ontwikkelaar het PowerShell-script tweemaal uitvoert
- **THEN** werkt `openspec validate --all --strict` in dezelfde PowerShell-sessie en in nieuwe VS Code-terminals van het project
- **AND** verwijst `.codex/hooks.json` naar werkende projecthooks voor SessionStart, SubagentStart en UserPromptSubmit
- **AND** zijn de Ponytail-skills via `.agents/skills` beschikbaar voor een gewone Codex-sessie zonder aparte launcher
- **AND** blijven de bestaande OpenSpec-configuratie, persoonlijke plugininstellingen en overige skills behouden

### Requirement: Compacte uitvoer met RTK
De installatie MUST de vastgelegde RTK-versie en de projectskill beschikbaar maken zonder globale installatie of automatische herschrijving van opdrachten.

#### Scenario: Juiste versie aanwezig
- **WHEN** de vereiste RTK-versie al op PATH staat
- **THEN** gebruikt het script die versie zonder extra download

#### Scenario: Versie ontbreekt of wijkt af
- **WHEN** op een ondersteund platform de vereiste versie ontbreekt
- **THEN** installeert het script RTK lokaal na controle van de vastgelegde SHA-256 en blijft een bestaande globale installatie intact

### Requirement: Lokale voorbeelden genereren
`tools/generate-examples.ps1` MUST onder `myresume-examples` in de aanroepmap zelfstandige werkmappen maken. Alleen de bestaande CLI mag het voorbeeld-CV, configuraties, templates, CSS en uitvoer genereren. Het script gebruikt de bestaande Chromium-installatie en schrijft niets naar het persoonlijke profiel buiten de voorbeeldmappen.

#### Scenario: Uitvoeren buiten de repository
- **WHEN** iemand het script vanuit een lege map uitvoert met de vereiste CLI en Chromium
- **THEN** bevatten `builtin` en `full-config` elk een eigen `config.yaml` en `resume.yaml` met het meegeleverde CV
- **AND** levert `builtin` voor `modern` HTML en PDF, voor `modern-md` MD, HTML en PDF, voor `ascii` en `unicode` elk TXT, MD, HTML en PDF en voor `classic-docx` en `modern-docx` elk DOCX
- **AND** bevat `full-config` benoemde builds en uitvoer in alle bijbehorende formaten voor de lokale HTML- en Markdown-starters en kopieën, telkens opgesplitst en plat, plus de DOCX-starter en beide Word-kopieën
- **AND** bevatten de lokale HTML-templates de CSS van de CLI en ontstaat geen rapport

#### Scenario: Chromium ontbreekt
- **WHEN** de PDF-renderer ontbreekt
- **THEN** blijven de overige formaten beschikbaar en meldt het script de fout met een niet-nulcode zonder installatie te starten

### Requirement: Voorbeelden veilig vernieuwen
Het script MUST bij herhaling de uitvoer vernieuwen en bestaande bronnen, configuraties en templates behouden. Alleen met `-Force` mag het eerder door het script gegenereerde werkmappen verwijderen en opnieuw aanmaken.

#### Scenario: Eigen wijzigingen behouden
- **WHEN** iemand na aanpassingen aan CV, configuratie en CSS het script opnieuw uitvoert
- **THEN** blijven die bestanden ongewijzigd en gebruikt de nieuwe uitvoer de aanpassingen zonder dubbele builds

#### Scenario: Opnieuw beginnen
- **WHEN** iemand `-Force` gebruikt op herkenbare gegenereerde werkmappen
- **THEN** worden die werkmappen inclusief eigen wijzigingen opnieuw aangemaakt en blijven andere bestanden en mappen ernaast intact

#### Scenario: Onveilig doel
- **WHEN** een doel een onbekende bestaande map is of een symbolische link of junction de bewerking kan omleiden
- **THEN** stopt het script ook met `-Force` vóór de eerste wijziging met een foutcode en blijft ook de andere werkmap intact
