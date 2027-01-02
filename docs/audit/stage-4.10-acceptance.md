# Backend-Abschluss · Etappe 4.10

Stand 2. Januar 2027 auf `feat/go-backend`, Ausgangscommit `823e1d3`, nach der Freigabe von Etappe 4.8.5. Das produktive Backend erfüllt **88 von 88 ursprünglichen MVP-Operationen**. Die vier ursprünglichen optionalen Operationen und `headMedia` aus der additiven Medienerweiterung ergeben **93 produktive Operationen** im Vertrag 1.1.0. Weitere 28 Operationen sind bewusst zurückgestellt. [Operationsmatrix](traceability-and-contracts.md#produktiver-status-im-vertrag-110)

## Stammbaum und projektweite Suche

- `GET /trees/{treeId}/graph` löst die Fokus-ID im Projekt auf und traversiert bevorzugte Elternschaft bis Tiefe 8. Biologische, adoptive, soziale und unklassifizierte Beziehungen behalten ihre Aussage-ID. Ein Vorfahr kann über mehrere Kantenpfade erreicht werden. Jede fachliche Person kommt genau einmal als Knoten vor. Die biologische Mehrfachpfadzählung sättigt bei zwei. Partnerschaftsepisoden mit zwei bekannten Beteiligten bleiben einzeln identifizierbar. Fehlende Eltern und unvollständige Episoden sind im Familienlesemodell einsehbar. Das Layout entsteht im Client.
- Graphantworten enthalten höchstens 500 Personen, 2.000 Eltern- und Partnerkanten zusammen und 2.000 Familien. Die Abfrage begrenzt jede Richtung auf 4.000 Zustände und das gemeinsame Arbeitsbudget auf 50.000 Nachbarzeilen, 500 ms und eine JSON-Nutzlast von maximal 4 MiB. `frontier` und `truncated` machen begrenzte Zweige sichtbar. Nicht mehr hinreichend begrenzbare Auswertungen ergeben `422 graph_too_large`. Die Antwort behält einen Pfad vom Fokus zu jedem ausgewählten Verwandten, auch wenn weitere Pfade an der Kantengrenze entfallen.
- `GET /trees/{treeId}/search` findet Personen, Familien, Orte, Quellen, Notizen und Ereignisse. Eine Unicode-NFKD-Präfixsuche berücksichtigt Geburts-, Ehe- und weitere aktive Namensformen sowie gepflegte historische Ortsnamen. Bei mehreren passenden Formen einer Identität bestimmt zuerst ein exakter Treffer den angezeigten Wortlaut. Die Reihenfolge zwischen Identitäten folgt Vertragstyp und UUID. Die Seitengröße reicht von 1 bis 100. Cursor binden Filter und Revision, und oberhalb von 50.000 Kandidaten greift `422 search_too_broad`.
- Graph und Suche lesen autorisiert in einem SQLite-Snapshot. Sie verwenden dieselbe Personenprojektion wie Liste, Profil und Familienansichten. Die Abnahme prüfte Geburt und Tod, Namensformen, Ortsanzeigen, Elternschaftspräferenzen und das primäre Porträt. Graph und Profil lösen vorhandene Personenweiterleitungen auf. Suchtreffer verwenden kanonische Identitäten. [API-Konventionen](../rest-api.md) · [SQLite-Persistenz](../rest-api-persistence.md#stammbaum-und-projektweite-suche-in-etappe-410)

## Abnahme und Performance

Die Go-Regressionssuite, Migrationen und SQL-Integrität, reproduzierbare Codegenerierung, Medienprüfungen, GEDCOM-Fixtures und der unabhängige Validator, Frontend-Lint und Typecheck, 28 Vitest-Fälle, der Produktions-Build sowie 58 Browserfälle wurden geprüft. `govulncheck` meldete in beiden Quellläufen und am endgültigen Binary keine Befunde. Die genauen Befehle und Plattformgrenzen stehen im Prüfprotokoll. [Prüfprotokoll](verification-report.md#etappe-410--backend-mvp-gesamtabnahme)

Alle 47 Anfragen aus `workflows.json` wurden auf dem CGO-freien Release-Binary ausgeführt. 37 betreffen produktive Fachoperationen. Neun Anfragen prüfen zurückgestellte Funktionen über `503 temporarily_unavailable`. Die anonyme Anfrage zum Mitgliedsverzeichnis erhält bereits in der Sitzungsprüfung `401`. Die Beispiele verwenden reale Quittungen, UUIDs, Cursor und Revisionen aus dem synthetischen Prüfbestand. Die Prüfung umfasst auch zyklische Hypothesen, fehlende Vorbedingungen, Überschreiten des Graphbudgets und die kontrollierte Löschung. Der gemeinsame Workflow mit LocalFS und SeaweedFS 4.60 verifizierte drei Generationen, PDF-Seitenbereiche, Originaldatei- und Range-Antworten, Porträt, bevorzugte Geburtsdaten, Graph und Suche, Neustart, Replay, Isolation und Projektlöschung. SQLite bestätigte die Integrität und leere Fremdschlüssel- und Journalprüfungen für den bereinigten Ablauf.

| Messung mit 50.000 Personen | Median |
| --- | ---: |
| UUID-Personenseite, SQL | 0,74 ms |
| Namenssortierung, SQL | 1,42 ms |
| Namenssortierung mit Geburtsort und fehlendem Geburtsdatum, SQL | 144,00 ms |
| Chronologische Projektereignisseite, SQL | 311,95 ms |
| Personenzeitleiste, SQL | 0,87 ms |
| Familienseite, SQL | 0,79 ms |
| Projektweite Namenssuche, im HTTP-Handler | 35,65 ms |
| Breiter Graph mit 500 Knoten, im HTTP-Handler | 32,74 ms |
| Dichter Graph mit 2.000 Kanten, im HTTP-Handler | 28,86 ms |

Namenssortierung und kombinierte Geburtsfilter verbesserten sich gegenüber der Neumessung vor dem Umbau von 417 ms bzw. 1.392 ms. Die projektweite chronologische Ereignisseite benötigt weiterhin die Auswertung und Sortierung der bevorzugten Datumswerte vor dem Seitenlimit. Eine zusätzliche Zeitprojektion mit Migration wurde für diese Etappe nicht eingeführt. Die tiefen und breiten Graphprüfungen einschließlich Pfad- und Antwortgrenzen bestanden mit 100, 5.000 und 50.000 synthetischen Personen. [Messmatrix mit Antwortgrößen und Abfrageplänen](../sqlite-verification.md#backend-mvp-messreihe-in-etappe-410)

## Freigabeempfehlung

**GO für die produktive Frontend-Anbindung in Etappe 5.** Der Backend-Umfang ist vollständig abgeglichen. Release-Workflows auf LocalFS und SeaweedFS, Race-Prüfung aller Pakete mit isoliertem CLI-Wiederholungslauf und Browserregression sind bestanden. Die gemessenen Grenzen für große Graphen und projektweite Ereignisse sind im Clientplan berücksichtigt. Etappe 5 beginnt nach ausdrücklicher Freigabe.

## Grenzen und Übergabe

- Die Suchsyntax besteht aus normalisierten Präfixen auf den vorgesehenen Namens-, Label- und Titelfeldern. Treffertyp, UUID und Projekt-Revision gelten als Grundlage der Client-Pagination. Detaildaten folgen über die jeweiligen Fachabfragen.
- Die produktiven Lese- und Schreibwege sind im lokalen Release verfügbar. Der eingebettete Frontend-Build zeigt weiterhin den Projekt-API-Einstieg. Die Browserabnahme wurde auf macOS arm64 in Chromium ausgeführt. Die übrigen Plattformen wurden kompiliert. Native Linux- und Windows-Desktop-Laufzeittests, Firefox und WebKit gehören zur späteren Abnahme.
- Zurückgestellt bleiben 4.6b, 4.7b und 4.9, die Mehrbenutzerverwaltung aus Etappe 8 sowie produktiver GEDCOM-Datenaustausch, Backup/Restore, Storage-Migration, Desktop-Verpackung und Deployment. [Roadmap](roadmap-and-testing.md)

Die Anbindung erfolgt in sechs separat prüfbaren Unteretappen. Jede stellt einen nutzbaren Arbeitsweg bereit.

1. Lokaler Sitzungsstart, leere Installation, Projekte und Übersicht.
2. Personenliste, Profil und erste persistente Änderungen mit Konflikt- und Replay-Verhalten.
3. Familien, Stammbaum und Suche mit kanonischer Fokusnavigation.
4. Ereignisse, historische Orte und Zeitleiste mit konsistenter Präferenzanzeige.
5. Quellen, Fundstellen, Belege, Transkriptionen und Forschungsnotizen.
6. Medien, PDF-Range und Porträts sowie vollständige Abnahme des produktiven Modus. [Umsetzungsdetails und konkrete Unteretappenabnahme](../rest-api-migration.md#umsetzungsreihenfolge-und-abnahme-für-etappe-5) · [Medienübergabe](../media-frontend-handover.md)

## Vollständige Dateiliste

| Bereich | Geänderte und neue Dateien |
| --- | --- |
| HTTP- und Fachlogik | `apps/api/internal/httpapi/graph_reads.go`, `apps/api/internal/httpapi/search_reads.go`, `apps/api/internal/httpapi/person_reads.go`, `apps/api/internal/httpapi/pending.go` |
| SQLite und Generierung | `apps/api/sqlc.yaml`, `apps/api/internal/database/queries/graph.sql`, `apps/api/internal/database/queries/search.sql`, `apps/api/internal/database/queries/person_projections.sql`, `apps/api/internal/database/schemagen/graph.sql.go`, `apps/api/internal/database/schemagen/search.sql.go`, `apps/api/internal/database/schemagen/person_projections.sql.go` |
| Regression und Gesamtabnahme | `apps/api/internal/httpapi/family_examples_test.go`, `apps/api/internal/httpapi/graph_search_test.go`, `apps/api/internal/httpapi/graph_search_scale_test.go`, `apps/api/internal/database/person_scale_test.go`, `apps/api/internal/database/family_scale_test.go`, `apps/api/cmd/radix/acceptance_workflow_test.go`, `apps/api/cmd/radix/contract_workflow_test.go`, `apps/api/cmd/radix/projects_test.go` |
| Dokumentation | `README.md`, `docs/development-log.md`, `docs/rest-api.md`, `docs/rest-api-persistence.md`, `docs/rest-api-migration.md`, `docs/sqlite-verification.md`, `docs/audit/traceability-and-contracts.md`, `docs/audit/roadmap-and-testing.md`, `docs/audit/verification-report.md`, `docs/audit/stage-4.10-acceptance.md` |
