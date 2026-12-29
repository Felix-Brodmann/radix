# ADR 0005 · Projektgrenzen, Medien und Änderungsnachweis

**Status** · Empfohlen. Rollen- und Auditentscheidung vor einer dauerhaften Speicherung manuell freigeben.

**Ausgangslage** · Der Demo-Arbeitsbereich enthält nur fiktive Porträts und relative Änderungsanzeigen. Der spätere Betrieb soll lokal ohne Konto starten und derselbe Anwendungskern kann auf einem Server arbeiten.

**Anforderungen** · Projektisolation, nachvollziehbare Änderungen, Drittbezug und Löschschutz für Dateien, sichere Eigentümerübergabe und geringe Betriebsanforderungen.

**Betrachtete Alternativen** · Dateiinhalte direkt in SQLite würden Daten und Medien transaktional binden, ändern aber die vereinbarte Medienarchitektur. Ein globaler Medienkatalog spart möglicherweise Speicher, erschwert aber Projektlöschung und Rechte. Event Sourcing könnte volle Historie und Wiederaufbau ermöglichen, erhöht Modellierungs- und Migrationsaufwand. Ein reines `updatedAt`-Feld reicht für Änderungen an Bevorzugung, Merge und Löschschutz kaum aus.

**Empfohlene Entscheidung und Begründung** · Projektbezogene Medienmetadaten und generierte relative Dateipfade. Dateien und Datensätze erlauben bei Teilfehlern wiederholbare Bereinigung. Eigentümer, Bearbeiter und Leser reichen für kleine Projektgruppen. Der lokale Akteur kann Änderungen ohne zusätzliche Anmeldung erfassen. Der fachliche Änderungsnachweis wird mit wesentlichen Mutationen atomar in derselben SQLite-Datenbank geschrieben.

**Nachteile und Konsequenzen** · Konsistentes Backup umfasst Datenbank und Dateien. Indizierte Auditdaten und Tombstones können historische personenbezogene Werte bewahren. Eine bestätigte Projektlöschung entfernt auch ihren Änderungsnachweis. Ein Fachworkflow für vollständige Korrektur oder endgültige Entfernung personenbezogener Textteile muss den Auditumfang berücksichtigen.

**Offene Fragen** · Aufbewahrung, Redaktionsregeln, Sicherungsformat und Rechte beim Export, Behandlung des lokalen Benutzers beim Restore und Detailprüfung der Dateivorgänge bei Teilfehlern. [Quellen und Medien](../domain-model.md#5-quellen-belege-und-medien) · [Projektgrenzen und Mehrbenutzerbetrieb](../domain-model.md#6-identität-projektgrenzen-und-mehrbenutzerbetrieb)
