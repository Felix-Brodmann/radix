# ADR 0011 · Mehrphasiger Import und Dateiveröffentlichung

**Status** · Vorgeschlagen in Etappe 3.4 zur ausdrücklichen Freigabe.

Gedcom-Dateien haben Vorwärtsreferenzen, nicht interpretierte Inhalte und möglicherweise externe oder komprimierte Dateien. Radix muss sie vor dem Commit analysieren, Konflikte zeigen und bestätigte Daten atomar veröffentlichen. Die bestehende Migration und REST-Version bleiben in Etappe 3.4 maßgeblich.

Wir empfehlen einen begrenzten versionsgebundenen Go-Reader/Writer, datenträgergestützte Staging-Phasen, eine Vorschau mit Revisionsschutz und ein vollständiges importiertes Projekt pro Transaktion. Die erste produktive Freigabe importiert in neue Projekte. Importquellen und XREFs bleiben herkunftslokal, vorhandene fachliche IDs unabhängig. GEDZIP folgt nach gesichertem lokalem Medienbetrieb. Dateien kommen vor dem fachlichen Commit in einen privaten reservierten Zielbereich. Ein beständiges Journal und ein DB-Commitmarker unterscheiden Wiederherstellung und Bereinigung nach einem Neustart. Private Eingangsdaten werden im Originalbestand mit Index gespeichert, sofern die spätere Persistenzentscheidung freigegeben ist.

Ein reiner Streaming-Commit könnte künftige Referenzen und Konflikte erst nach sichtbaren Writes entdecken. Ein Gesamtbaum im RAM erhöht Arbeitsspeicher und erschwert Limits. Ein Post-Commit-Kopiervorgang würde sichtbare Links auf womöglich nie veröffentlichte Dateien erzeugen. Das gewählte Verfahren verlangt robuste Wiederanlauf- und Dateileasetests. Erweiterungen für Originale, Jobzustand und Journal sowie API-Aufträge bleiben separate Freigabepunkte.

[Import-, Export- und Medienarchitektur](../gedcom/architecture.md) · [SQLite-Betrieb](../sqlite-operation.md)
