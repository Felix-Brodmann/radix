# Etappe 4.4 · Operationsmatrix und Abschlussbericht

Alle Pfade beginnen mit `/api/v1/trees/{treeId}`. Die Handler implementieren die generierte Chi-Schnittstelle. Leser verwenden einen autorisierten Snapshot ab Viewer. Schreibbefehle laufen ab Editor im zentralen IMMEDIATE-Transaktionskern mit Replay, Vorrevision, Revisionserhöhung und Audit. Die SQL-Spalte nennt die je Operation benötigten Abfragen und Tabellen.

| OpenAPI-Operation und Methode | Chi-Handler | Leseoperation oder Command | SQL | Gezielter Nachweis |
| --- | --- | --- | --- | --- |
| `listPersons` · GET `/persons` | `ListPersons` | Personenblatt mit Filtern, Sortierung und Cursor | Personenblatt aus `persons`, aktiven Namen und bevorzugten Lebensdaten; Porträtprojektion | Leere Seite, NFKD-Suche, Geburtsfilter, Sortierung, alte/manipulierte Cursor, Query-Plan |
| `createPerson` · POST `/persons` | `CreatePerson` | Person mit optionalen Initialnamen anlegen | Personenanker, je Name Frage und Aussage, optionale Anzeigenamenswahl | Leere Namensliste, Unicode, lokale Referenzen, Replay und Rollback |
| `getPerson` · GET `/persons/{personId}` | `GetPerson` | Kanonisches Profil mit Auflösung | `ResolvePerson`, Personenprojektion, Namensfragen, Verbands-/Ereignisvorschau und Zähler | Alias, Projektgrenze, leeres Profil und echte Lebensdaten |
| `deletePerson` · DELETE `/persons/{personId}` | `DeletePerson` | Abhängigkeiten prüfen, Fokus lösen und Anker entfernen | Personenblocker, Fokus löschen, private Fragen/Aussagen löschen | Fokus, Schutz aktiver Aliasziele und Forschungsabhängigkeiten |
| `applyPersonChanges` · POST `/persons/{personId}/changes` | `ApplyPersonChanges` | Geordnetes atomares Profil-Command | Namen, Lebensanker und typisierte Varianten, Auswahl und Rückzug | Namensvarianten, voneinander unabhängige Lebenswerte, Replay, Konkurrenten, Rollback |
| `setPersonDisplayName` · PUT `/persons/{personId}/display-name` | `SetPersonDisplayName` | Anzeigename setzen oder lösen | Namensaussage der Person prüfen, Anzeigename wechseln | Explizites Null, Fallbacks, Varianten bleiben erhalten |
| `listQuestions` · GET `/questions` | `ListQuestions` | Fragen eines Ankers paginieren | Subjektprüfung, Fragen und bevorzugte Aussage | Subjekttyp, Filter, Berechtigung und Cursor |
| `createQuestion` · POST `/questions` | `CreateQuestion` | Frage und optionale Initialvariante anlegen | Ankerprüfung, Frage, ggf. Aussage und Auswahl einfügen | Singleton-Dublette, falscher Anker, typwidrige Initialvariante |
| `getQuestion` · GET `/questions/{questionId}` | `GetQuestion` | Frage mit aktueller Auswahl lesen | Frage per Projekt und ID, bevorzugte Aussage | Sichtbarkeit, Null und Auswahlwechsel |
| `deleteQuestion` · DELETE `/questions/{questionId}` | `DeleteQuestion` | Leere ungenutzte Frage löschen | Aussagen/Befundbezüge prüfen, Frage löschen | Forschungsdaten bleiben erhalten, leere Frage löschbar |
| `listAssertions` · GET `/questions/{questionId}/assertions` | `ListAssertions` | Varianten in bevorzugter Reihenfolge paginieren | Varianten nach Frage und Lebenszyklus, typisierte Wertespalten | Alternative und zurückgezogene Varianten, Cursor |
| `createAssertion` · POST `/questions/{questionId}/assertions` | `CreateAssertion` | Typisierte Variante gegebenenfalls als Nachfolger erfassen | Frage und Referenzen prüfen, Fachwert und Nachfolger speichern | Widerspruch, Typen, Projektgrenzen, ungültige Vorgänger |
| `getAssertion` · GET `/assertions/{assertionId}` | `GetAssertion` | Typisierte Variante und Forschungsstatus lesen | Aussage, Datum und Ortswert per Projekt | Roundtrip typisierter Werte, Nachfolger-ID, Auswahlsicht |
| `updateAssertion` · PUT `/assertions/{assertionId}` | `UpdateAssertion` | Redaktionelle Korrektur oder Statuswechsel | Schutzverweise prüfen, Wert und Status aktualisieren | Belegte/ausgewertete Aussage schützen, Rückzug nur nach Abwahl |
| `deleteAssertion` · DELETE `/assertions/{assertionId}` | `DeleteAssertion` | Ungenutzte Aussage löschen | Auswahl, Nachfolger, Belege und weitere Referenzen prüfen | Blocker, alternative ungenutzte Aussage löschbar |
| `changePreferences` · POST `/preferences` | `ChangePreferences` | Mehrere Präferenzen gemeinsam wechseln oder aufheben | Fragen/Aussagen prüfen, bisherige Auswahl lösen, neue Auswahl setzen | `assertionId: null`, Alternative/Beleg erhalten, atomarer Endzustand |

Die separate Auflösungsroute und Merge-Commands gehören zu Etappe 4.9. `getPerson` berücksichtigt vorhandene Weiterleitungen über seine vertragliche `resolution`-Projektion.

## Abschlussbericht

**Empfehlung: GO für die Abnahme von Etappe 4.4.** Die 16 zugeordneten Operationen wurden über den produktiven Router nachgewiesen. Der CGO-freie Release-Prozess bestätigte SQLite-Persistenz, Sitzung, kontrollierte Löschung und installationsweiten Replay über einen Neustart. Alle verpflichtenden Regressionen wurden ausgeführt. Die Laufzeit- und Browserabnahme gilt für macOS arm64 und natives Chromium. [Vollständiges Prüfprotokoll](verification-report.md#etappe-44--personen-und-genealogische-aussagen)

### Fachliche Ergebnisse

- Personen können ohne Namen angelegt werden. Geburts-, Ehe-, Ruf-, Alias- und sonstige Namensformen erhalten stabile UUIDv7-Identitäten. Die Anzeigenamenswahl, Namenspräferenz und alternativen Schreibweisen sind unabhängig. Der normale Namensfallback ist als Vorschlag erkennbar.
- Fachfragen sind vom Personen- oder Ereignisanker getrennt. Ihre Werte bleiben typisiert. Geburts- und Todesprojektionen unterscheiden einen fehlenden Anker, offenes oder verneintes Vorkommen und ein ausdrücklich unbekanntes Datum. Personenprofile enthalten gezählte und begrenzte Projektionen aus demselben Lesesnapshot.
- Nachfolge, Präferenzwechsel und explizites Aufheben wurden mit widersprüchlichen Datierungen und synthetisch belegten Varianten geprüft. Belege und Befundgruppen blieben referenziell erhalten. Die additive Migration 00004 merkt sich die Auswertung einer Aussage, auch wenn sie später abgewählt wird.
- `viewer` liest sichtbare Projekte. `editor` und `owner` schreiben innerhalb des zentralen IMMEDIATE-Commands. Fremde Objekte, Projekte, Operations-IDs und Cursor wurden mit synthetischen Akteuren geprüft. Bei unzugänglichen Projekten folgt 404, bei unzureichender Rolle im sichtbaren Projekt 403. Fehler, Revision und Quittung stammen aus den vorhandenen Adaptern.
- Vorhandene Alt-IDs werden ausdrücklich und projektgebunden aufgelöst. Schreibzugriffe liefern `person_merged`. Aktive Weiterleitungsziele und Forschungsabhängigkeiten liefern `delete_blocked`. Eine zulässige Löschung kann den Projektfokus im selben Commit leeren.

### Nachweise und Grenzen

- Der Release-Workflow belegt zwei Programmstarts, stabile Namens- und Aussage-IDs, aufgehobene Präferenz, unveränderte Replay-Quittung und `integrity_check=ok`. Go mit Race Detector, Go-Vet, Codegenerierung, OpenAPI, GEDCOM, 28 Vitest-Fälle, 54 Mock-Browserfälle, drei Release-Browserfälle und der Produktions-Smoke-Test waren grün. Die Quell- und Binary-Schwachstellenscans meldeten jeweils keine Befunde. [Nachweise](verification-report.md#etappe-44--personen-und-genealogische-aussagen)
- Die UUID-Pagination blieb bei 50.000 Personen im finalen Lauf unter einer Millisekunde für die Identitätsabfrage. Namenssortierung und kombinierte Namens- und Geburtsfilter benötigten im selben Lauf rund 221 bzw. 358 ms. Es wurden keine Indizes ergänzt. [SQL, Pläne und Messwerte](../sqlite-verification.md#produktive-personenabfragen-in-etappe-44)
- Das eingebettete Frontend läuft mit dem eingefrorenen Prototyp-Vertrag. Die produktive Personen- und Aussagenverwaltung ist über die authentifizierte REST-API verfügbar. Der reguläre visuelle Arbeitsablauf bleibt im separaten Mock-Modus.
- Kalenderwerte werden roh gespeichert. Neue Tagesprojektionen folgen in 4.6. Initialbelege beim Anlegen von Aussagen folgen in 4.7. Merge und die separate Alt-ID-Auflösungsroute folgen in 4.9. Quellen-, Ereignis- und Medienverwaltung verbleiben in den vorgesehenen späteren Etappen.

### Einstieg in Etappe 4.5 nach Freigabe

Die Familien- und Episodenoperationen können die Personenprojektion und den zentralen Command-Kern verwenden. Für den familiären Präferenz-Endzustand fehlen der Go-DAG-Diagnosepfad und die automatische Revalidierung der biologischen Vollständigkeit. Bis dahin schützt SQLite die bevorzugten Elternkanten vor Zyklen. Die Bestätigung biologischer Vollständigkeit bleibt für 4.5 reserviert. Akzeptanzfälle für Patchwork, Adoption, getrennte Episoden, biologische Geschwister und atomare Anlage mit Inline-Personen sind in der Roadmap festgelegt. [Etappe 4.5](roadmap-and-testing.md#45--familienverbände-partnerschaftsepisoden-elternschaft--geschwister)

### Vollständige Dateiliste

| Datei | Status |
| --- | --- |
| `README.md` | Geändert |
| `apps/api/cmd/radix/main_test.go` | Geändert |
| `apps/api/cmd/radix/person_workflow_test.go` | Neu |
| `apps/api/internal/database/errors.go` | Geändert |
| `apps/api/internal/database/migrate.go` | Geändert |
| `apps/api/internal/database/migrations/00004_assertion_value_history.sql` | Neu |
| `apps/api/internal/database/performance_test.go` | Geändert |
| `apps/api/internal/database/person_scale_test.go` | Neu |
| `apps/api/internal/database/queries/person_commands.sql` | Neu |
| `apps/api/internal/database/queries/person_projections.sql` | Neu |
| `apps/api/internal/database/schema_test.go` | Geändert |
| `apps/api/internal/database/schemagen/models.go` | Geändert |
| `apps/api/internal/database/schemagen/people.sql.go` | Geändert |
| `apps/api/internal/database/schemagen/person_commands.sql.go` | Neu |
| `apps/api/internal/database/schemagen/person_projections.sql.go` | Neu |
| `apps/api/internal/httpapi/contract.gen.go` | Geändert |
| `apps/api/internal/httpapi/pending.go` | Geändert |
| `apps/api/internal/httpapi/person_commands.go` | Neu |
| `apps/api/internal/httpapi/person_reads.go` | Neu |
| `apps/api/internal/httpapi/person_research_test.go` | Neu |
| `apps/api/internal/httpapi/problem.go` | Geändert |
| `apps/api/internal/httpapi/research_commands.go` | Neu |
| `apps/api/internal/httpapi/research_handlers.go` | Neu |
| `apps/api/internal/httpapi/research_transport.go` | Neu |
| `apps/api/internal/httpapi/research_values.go` | Neu |
| `apps/api/oapi-codegen.yaml` | Geändert |
| `apps/api/sqlc.yaml` | Geändert |
| `docs/audit/architecture-review.md` | Geändert |
| `docs/audit/roadmap-and-testing.md` | Geändert |
| `docs/audit/stage-4.4-operations.md` | Neu |
| `docs/audit/verification-report.md` | Geändert |
| `docs/development-log.md` | Geändert |
| `docs/rest-api-persistence.md` | Geändert |
| `docs/sqlite-operation.md` | Geändert |
| `docs/sqlite-verification.md` | Geändert |

Lokale Build-Ausgaben sind `bin/radix`, `apps/web/dist/` und `apps/api/internal/webassets/dist/`. Git ignoriert diese Ausgaben.
