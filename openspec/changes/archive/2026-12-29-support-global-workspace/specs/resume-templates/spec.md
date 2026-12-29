## ADDED Requirements

### Requirement: Exportlocatie bevestigen
Bij `myresume template init <naam> --from <bron>` MUST de CLI de effectieve `templates.directory` gebruiken en na succes op stdout het absolute pad van de aangemaakte templatemap tonen. Bij een fout MUST de succesmelding uitblijven.

#### Scenario: Gedeelde export
- **WHEN** iemand met de globale standaardconfiguratie `myresume template init zakelijk --from modern` uitvoert
- **THEN** staat de kopie in `~/.myresume/templates/zakelijk/` en toont de melding het volledige pad met de gebruikersmap uitgeschreven

#### Scenario: Eigen templatemap
- **WHEN** de lokale of expliciet gekozen configuratie `ontwerpen` als templatemap gebruikt
- **THEN** verschijnt de export onder `ontwerpen` naast dat configuratiebestand en vermeldt de melding dat absolute doelpad
