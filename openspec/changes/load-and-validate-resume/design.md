# Design

## Context

De CLI gebruikt Cobra. `internal/config.Load` bepaalt al de bron via `resume.default`, padregels en `MYRESUME_RESUME_DEFAULT`. De twee varianten van `init` leveren YAML. De repository gebruikt Go 1.27 en go.yaml.in/yaml/v4. De Docker-build neemt `internal/` mee.

## Goals / Non-Goals

Maak inlezen en valideren herbruikbaar voor latere rendering. Houd CLI, configuratie, bestandslezing en schemafouten gescheiden. Geen conversie, netwerkverkeer, versiekeuze per CV of aanvullende verplichte CV-velden.

## Decisions

1. **Bronselectie.** Registreer `--config/-c` op de CLI-root. Zonder bestandsargument gebruikt `validate` de standaardbron van `config.Load`. Een expliciet CV wordt rechtstreeks vanaf de aanroepmap gelezen, ook als de werkmapconfiguratie ontbreekt of ongeldig is. Het schema ligt vast. Hulp en versie blijven onafhankelijk van configuratie.
2. **Document.** Lees in `internal/resume` naar een JSON-compatibele boom met behoud van typen, numerieke precisie en extra velden. Een vaste struct alleen zou velden kwijtraken. Gebruik voor JSON de standaardbibliotheek met detectie van dubbele sleutels vóór omzetting naar een map, behoud van getalnotatie en een controle op het einde van het document. Controleer bij YAML de oorspronkelijke sleutels en documentgrenzen. Behoud ISO-datums als tekst en behandel een kaal jaartal als getal. Documenteer aanhalingstekens voor tekst zoals `"2024"`. Verwerp niet-representeerbare waarden met een locatie.
3. **Vast schema.** Gebruik [schema.json van @jsonresume/schema 1.11.0](https://github.com/jsonresume/jsonresume.org/blob/8e98840335d3a51e40f15db43d7d4e5a5ddfda44/packages/schema/schema.json), Git-blob `981670a6ddc473d8609abfcd6159fca0da2e8158`. Bewaar het ongewijzigd naast de bronvermelding en MIT-licentie in het interne validatiepakket. Sluit het in met `go:embed`. Gebruik `github.com/santhosh-tekuri/jsonschema/v6`, Draft-07, met formaatcontrole aan en externe resolutie uit. Compileer één keer per proces. Gebruik nooit invoer als schemalocatie.
4. **Diagnostiek.** Verzamel onafhankelijke schemafouten, sorteer op instantiepad en verwijder doublures. Formatteer paden zoals `work[0].startDate`. Toon veldpad en oorzaak, zonder bronwaarden, volledige documenten of ruwe bibliotheekfouten. Laat de bestaande CLI de fout eenmalig op stderr afhandelen.

## Risks / Trade-offs

- YAML kan impliciet typen toekennen. Test datums, tekstuele jaartallen en getallen naast gelijkwaardige JSON en gebruik geen automatische reparatie van foutieve typen.
- Vrije velden kunnen typefouten verhullen. Respecteer de officiële regels voor extra velden zoals afgesproken.
- Een nieuw schema kan bestaande CV's anders beoordelen. Werk versie, ingebed bestand, bronvermelding en regressietests samen bij in een afzonderlijke wijziging.
