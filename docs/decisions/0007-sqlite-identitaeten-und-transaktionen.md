# ADR 0007 · Kanonische UUIDv7, Löschgrenzen und Schreibbetrieb

**Status** · In Etappe 3.2 umgesetzt, zur Abnahme.

**Kontext** · UUIDv7, Projektgrenzen, Audit und ein Go-Schreiber sind freigegeben. Etappe 3.2 legt die Darstellung und die relationalen Transaktionsgrenzen fest.

| SQLite-Form | Laufzeit, Werkzeuge und Betrieb |
| --- | --- |
| Kanonisches `TEXT` | 36 Nutzbytes je Vorkommen in UTF-8. BINARY hält die kanonische UUID-Reihenfolge. Mit sichtbaren Zeigern in SQLite-CLI, Diagnose und Testfixtures. sqlc erzeugt für Pflichtwerte `string`, für optionale Referenzen `sql.NullString`. In Go einmal beim API-/Generatorrand prüfen bzw. formatieren. |
| `BLOB` mit 16 Bytes | 16 Nutzbytes je Vorkommen, entsprechend kompakter bei wiederholten Schlüsseln und typischerweise mehr Zellen je B-Tree-Seite. RFC-Bytefolge erhält die Reihenfolge. Go und sqlc verwenden Byte-Slices oder ein Override für einen UUID-Typ mit passenden Scan-/Value-Methoden. Diagnose, Bindung und JSON benötigen explizite Grenzen und Kodierung. |

**Entscheidung** · Kanonisches kleines TEXT mit BINARY und Versions-/Variantenprüfung. Go erzeugt UUIDv7, SQLite benötigt keine Erweiterung. Die tatsächliche Größenmessung vergleicht dieselben Tabellenspalten, Treffer und Schlüsselindizes mit beiden Repräsentationen. Der Mehrverbrauch ist für den lokalen Umfang zugunsten kürzerer Integrations- und Diagnosepfade vertretbar. Sehr große Bestände geben Anlass zur erneuten Messung. [UUID-Messung](../sqlite-verification.md#uuid-kodierung) · [RFC 9562](https://www.rfc-editor.org/rfc/rfc9562.html#section-5.7)

Projektgebundene FKs verwenden unmittelbar geprüftes NO ACTION, kaskadierende Besitzgrenzen und explizite fachliche Verknüpfungsänderungen. Alias und aktive Person schließen einander aus. Aliase referenzieren direkt eine aktive Person und ihren ersten Merge-Änderungssatz. Physisch gespeicherte Redirects betreffen Personen. Bei zusammengelegten Ereignisankern bleiben die Aussage-IDs erhalten und der Änderungsnachweis erfasst alte Ereignis-IDs. Typisierte Weiterleitungen für weitere Objekte lassen sich bei einem bestätigten externen Auflösungsvertrag ergänzen.

Ein serialisierter Writer mit IMMEDIATE-Transaktionen, WAL, Foreign Keys pro Verbindung und FULL-Synchronisation bildet die Grundlage. Die fachliche Revision und das Audit verwalten einen gemeinsamen Commit. Lokale Dateimetadaten brauchen einen wiederholbaren Medienworkflow und eine gemeinsame Sicherungsgrenze.

**Alternativen und Folgen** · Rein lokale INTEGER-Schlüssel plus zusätzliche UUID-Spalten würden Fremdreferenzen und Importe zweifach adressieren. Alias-Ketten hätten bei jedem Zugriff eigene Tiefen-, Zyklus- und Reparaturregeln. Generische Soft Deletes verschieben die Referenzprüfung in nahezu jede Leseabfrage. Ein Audit als Ereignisstrom zur vollständigen Wiederherstellung würde Migrationsaufwand und Menge historischer Nutzdaten erhöhen. Die gewählte Lösung hält einen knappen Änderungsnachweis und braucht vor produktivem Betrieb Regeln für Aufbewahrung, Redaktionen und einen bewussten Restore.
