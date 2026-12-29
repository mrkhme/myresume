# CV-herkenning

Controleer na `myresume import cv.docx -o nieuw.yaml` vooral welke functie, werkgever en periode bij elkaar horen. `myresume validate nieuw.yaml` controleert de structuur. De inhoud vergelijk je zelf met de bron.

- In een eenvoudig CV herkent de importer naam en contactgegevens, profiel, werk, opleiding, vaardigheden en talen. Nederlandse en Engelse koppen mogen elkaar afwisselen. Voorbeelden zijn `Loopbaan`, `Academic background` en `Skills`.
- Zet één functie en werkgever op een regel zoals `Developer bij Voorbeeld`, met de periode erachter of op de volgende regel. Bij `mrt. 2020 – present` wordt de startdatum `2020-03` en blijft de einddatum weg. Een jaartal blijft een jaartal.
- In een Word-tabel kunnen functie en periode in aparte cellen van dezelfde rij staan. Kolommen met eigen sectiekoppen, zoals vaardigheden naast werkervaring, worden apart gelezen.
- Een losse periode die bij meerdere vermeldingen kan horen blijft als `# REVIEW: ` in het bestand. Een controlepunt kan persoonlijke informatie bevatten. Verwijder de opmerking na controle.

Afwijkende koppen, samengevoegde cellen en complexe zijbalken kunnen tot onvolledige of onjuiste indeling leiden. Controleer ook velden zonder opmerking.
