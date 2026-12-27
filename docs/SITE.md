# Een statische website maken

Gebruik `site` om één CV als verplaatsbare map te exporteren. Geef een nieuwe
doelmap op. Een relatief uitvoerpad begint in de huidige map.

```sh
myresume site --output web
myresume site resumes/developer.yaml --template modern --output developer
```

Zonder bron gebruikt de opdracht `resume.default`. De templatekeuze werkt
zoals bij `build`. De opdracht gebruikt alleen de webweergave en heeft geen
Chromium, server of internetverbinding nodig. Gebruik `--quiet` om het
uitvoerpad te verbergen.

Open `web/index.html` in de browser of kopieer de hele map naar een
statische host. Houd de submap `assets` bij de pagina als die aanwezig is.
Die bevat alleen de lokale afbeeldingen en zelfstandige stylesheets die het
template via [image, asset en style](TEMPLATES.md) heeft ingelezen. De
opdracht geeft de bestanden nieuwe namen en gebruikt relatieve verwijzingen.

Gebruik een vertrouwd template. Losse verwijzingen in eigen HTML of CSS,
scripts en externe bronnen worden niet verzameld. Controleer vóór het delen
alle zichtbare gegevens en bestanden. Een statische kopie blijft beschikbaar
tot je die zelf verwijdert, ook als een publicatie op de server verloopt.
