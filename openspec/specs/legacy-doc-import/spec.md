# legacy-doc-import Specification

## Purpose

Een gebruiker kan een oud binair Word-CV lokaal naar een nieuw YAML-bestand importeren.

## Requirements

### Requirement: Binaire Word-documenten importeren

`myresume import` MUST lokale binaire Word-bestanden met extensie .doc hoofdletterongevoelig via een optionele lokale converter verwerken volgens dezelfde herkennings-, validatie- en schrijfregels als DOCX.

#### Scenario: Geldig Word-CV
- **WHEN** iemand met een geschikte converter `myresume import oud.DOC -o nieuw.yaml` uitvoert voor een leesbaar CV
- **THEN** bevat nieuw.yaml dezelfde CV-velden als bij import van de overeenkomende conversie naar DOCX
- **AND** de CLI waarschuwt voor mogelijk verlies van inhoud bij conversie en laat oud.DOC ongewijzigd

#### Scenario: Converter ontbreekt
- **WHEN** geen geschikte converter beschikbaar is voor een DOC-import
- **THEN** eindigt de CLI zonder download of uitvoerbestand met een niet-nulcode en advies om lokaal als DOCX op te slaan
- **AND** DOCX-import blijft werken

### Requirement: Geïsoleerde conversie

De conversie MUST zonder gebruikersinteractie, netwerktoegang, macro-uitvoering, externe verwijzingen of wijziging van het eigen kantoorprofiel verlopen. De CLI MUST tijdelijke bestanden na afloop opruimen en bij onveilige of mislukte conversie stoppen zonder YAML te schrijven.

#### Scenario: Onveilig document
- **WHEN** een document een macro of externe koppeling bevat
- **THEN** wordt geen macro uitgevoerd en geen gekoppelde bron gelezen
- **AND** als die bescherming ontbreekt, weigert de CLI de conversie vooraf

#### Scenario: Conversie mislukt
- **WHEN** het invoerformaat ongeldig is, de conversie vastloopt of geen geldig DOCX oplevert
- **THEN** volgt een niet-nulcode met een fout op stderr zonder veldwaarden of ruwe converteruitvoer
- **AND** de tijdelijke werkmap wordt opgeruimd en bestaande bestanden blijven intact
