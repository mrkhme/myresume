## ADDED Requirements

### Requirement: Optionele einddatum per publicatie
De configuratielezer MUST per publicatie een optioneel veld `expires` accepteren met een geldige kalenderdatum in de vorm `YYYY-MM-DD`. De opgegeven dag telt in UTC volledig mee. Zonder dit veld geldt geen einddatum. Een opgegeven lege of ongeldige datum MUST een fout opleveren met bestandsnaam, publicatie-index en veldnaam.

#### Scenario: Geldige schrikkeldag
- **WHEN** de eerste publicatie `expires: "2028-02-29"` heeft en de tweede geen einddatum heeft
- **THEN** geldt de einddatum alleen voor de eerste publicatie

#### Scenario: Ongeldige invoer
- **WHEN** de eerste publicatie een lege datum, een tijdstip of `"2027-02-29"` opgeeft
- **THEN** stopt het laden met een fout die het configuratiebestand en `publications[0].expires` noemt
