# Optionele hulp bij CV-import

Importeer eerst lokaal. Voor deze opdracht is geen API-sleutel nodig.

```sh
myresume import cv.docx -o lokaal.yaml
myresume validate lokaal.yaml
```

Bekijk de `# REVIEW: `-regels. Om een indelingssuggestie te krijgen, stel je `OPENAI_API_KEY` veilig in via de omgeving. Gebruik de volgende opdracht alleen als je de onzekere passages uit het brondocument met OpenAI wilt delen. Bewerkingen in lokaal.yaml veranderen de inhoud van cv.docx niet.

```sh
myresume import cv.docx -o suggesties.yaml --ai --ai-provider openai --allow-remote-ai
myresume validate suggesties.yaml
```

De enige ondersteunde provider is voorlopig OpenAI. `--ai` gebruikt standaard deze provider. `--allow-remote-ai` geeft per opdracht toestemming voor externe verwerking. Zonder beide vlaggen worden geen passages verzonden.

De importer stuurt uitsluitend de twijfelpassages en tijdelijke nummers naar `https://api.openai.com/v1/responses` voor verwerking met `gpt-4.1-mini`. Ook losse passages kunnen persoonsgegevens bevatten. De aanvraag gebruikt `store: false`. Raadpleeg voor verwerking en bewaartermijnen de [OpenAI-documentatie](https://developers.openai.com/api/docs/guides/your-data/). API-gebruik kan kosten met zich meebrengen.

Een suggestie verschijnt in dezelfde opmerking, bijvoorbeeld `# REVIEW: [AI: education] …`. De oorspronkelijke passage, het aantal controlepunten en alle CV-velden blijven behouden. Corrigeer de YAML zelf en verwijder de opmerking zodra je klaar bent.

De importer volgt geen redirects en wijkt niet uit naar andere providers. Bij een time-out (20 seconden), een te groot verzoek of antwoord, of een onbruikbare reactie blijft het lokale resultaat behouden.
