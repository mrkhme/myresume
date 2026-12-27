# Tasks

## 1. Lokaal serverimage

- [ ] 1.1 Bouw `Dockerfile.runtime` voor Linux/amd64 met setup onder de runtimegebruiker. Inspecteer lagen, gebruikers-ID en installatiepad. Controleer dat een fout in setup de build stopt en de bestaande ontwikkelbuild blijft werken.
- [ ] 1.2 Automatiseer de offline proef met een fictieve alleen-lezen werkmap. Controleer HTML, eerste PDF, afgeschermde configuratie en ongewijzigde bestanden zonder de sandbox te versoepelen.
- [ ] 1.3 Documenteer hostvoorwaarden, mount en lokale poortkoppeling. Voer het voorbeeld uit en controleer de routes vanaf de host.

## 2. Distributie

- [ ] 2.1 Leg de beoordeling van herdistributie voor de exacte browserbuild vast met bron, versie en controlesom. Test dat ontbrekend of afwijkend bewijs publicatie verhindert.
- [ ] 2.2 Koppel GHCR aan de releaseworkflow. Controleer met proefruns dat alleen een geteste releasetag met goedkeuring het geteste image mag publiceren en dat een mislukte proef publicatie blokkeert.
- [ ] 2.3 Documenteer versie en digest. Controleer na vrijgave met een schone pull dat de digest overeenkomt en de offline proef opnieuw slaagt.
