# Etappe 4.8.2 · Produktive Forschungsnotizen

## Operationsmatrix

Alle Pfade beginnen mit `/api/v1/trees/{treeId}`. Leseoperationen verwenden einen autorisierten `viewer`-Snapshot. Schreiboperationen verwenden den bestehenden `editor`-Transaktionskern (`WithProjectWrite`) mit Vorrevision (`If-Project-Revision`), `Operation-Id`-Replay und atomarem Audit.

| Status | Methode und Pfad | Operation-ID | Fachlicher Command oder Projektion | SQL (`queries/notes.sql`) | Integritätsregel | Test |
| --- | --- | --- | --- | --- | --- | --- |
| MVP | `GET /notes` | `listNotes` | Paginierte Notizliste nach `updated_at DESC NULLS LAST, id ASC` | `PageNoteCandidates`, `PageLinkedNoteCandidates`, `ResolvePerson`, `CheckResearchAnchor` | Statusfilter (`open`/`in_progress`/`closed`), normalisierter Titelpräfix `q` (2–100 Zeichen, 50.000-Kandidaten-Budget), Zieltyp+Ziel-ID (8 Typen; Personen-Alt-ID aufgelöst), Keyset-Cursor mit Nullklasse | `TestNoteCRUDLinksFiltersAndPaginationRouter`, `TestNoteAliasesIsolationPermissionsReplayAndRollback` |
| MVP | `POST /notes` | `createNote` | Neue Forschungsnotiz samt optionalen Mehrfachlinks anlegen | `InsertNote`, `InsertNoteLink`, `CheckResearchAnchor` | Sichtbarer Titel/Text (Plaintext, Unicode & Zeilenumbrüche erhalten), `created_at = updated_at = now`, eindeutige Links auf 8 projektgebundene Zieltypen, Alt-ID-Person → `409 person_merged` | `TestNoteCRUDLinksFiltersAndPaginationRouter`, `TestNoteAliasesIsolationPermissionsReplayAndRollback`, `TestNoteWorkflowAcrossProcessRestart` |
| MVP | `GET /notes/{noteId}` | `getNote` | Notizdetail mit deterministisch sortierten Links lesen | `NoteRecord`, `ListNoteLinks` | Projektisolation (`404` bei fremder/fehlender ID), Links nach `(targetKind, targetId)` sortiert, `[]` bei leerer Linkmenge, `legacyDate` ohne erfundene Zeitstempel | `TestNoteCRUDLinksFiltersAndPaginationRouter`, `TestNoteWorkflowAcrossProcessRestart` |
| MVP | `PUT /notes/{noteId}` | `updateNote` | Notiz vollständig ersetzen (inkl. vollständiger Linkmenge) | `NoteRecord`, `ListNoteLinks`, `ReplaceNote`, `ClearNoteLinks`, `InsertNoteLink` | `created_at` und `legacy_date` bleiben erhalten, `updated_at >= created_at`, `links: []` löst alle Verknüpfungen atomar, Alt-ID-Person → `409 person_merged` | `TestNoteCRUDLinksFiltersAndPaginationRouter`, `TestNoteAliasesIsolationPermissionsReplayAndRollback`, `TestNoteWorkflowAcrossProcessRestart` |
| MVP | `DELETE /notes/{noteId}` | `deleteNote` | Forschungsnotiz kontrolliert löschen | `NoteRecord`, `NoteDependencies`, `ListNoteLinks`, `ClearNoteLinks`, `RemoveNote` | Prüft `external_identifiers`-Referenzen (`409 delete_blocked`), entfernt eigene `note_links` und Notiz im selben Commit | `TestNoteCRUDLinksFiltersAndPaginationRouter`, `TestNoteWorkflowAcrossProcessRestart` |

## Produktiver Stand nach Etappe 4.8.2

- Zusammen mit den 76 produktiven Operationen aus Etappe 4.3–4.7 stehen nun **81 produktive Fachoperationen** auf **SQLite-Schema 6** und **OpenAPI 1.0.0** bereit.
- Alle 8 Zieltypen (`person`, `family`, `episode`, `event`, `place`, `source`, `citation`, `assertion`) sind für Notizverknüpfungen, Filterung und Löschschutz der verknüpften Entitäten durchgängig abgesichert.
- Projektübersicht (`TreeOverview.Counts.OpenNotes`) und Personenprofil (`PersonDetail.NoteCount`) spiegeln den produktiven Notizbestand unmittelbar wider.
- Medien-, Storage-, Dateijournal- und Migrations-Erweiterungen bleiben strikt auf Etappen 4.8.3 und 4.8.4 abgegrenzt; die reguläre Oberfläche verbleibt bis Etappe 5 auf dem Mock-Prototyp.

## Dateien

### Erstellt

- [apps/api/internal/database/queries/notes.sql](../../apps/api/internal/database/queries/notes.sql)
- [apps/api/internal/database/schemagen/notes.sql.go](../../apps/api/internal/database/schemagen/notes.sql.go)
- [apps/api/internal/httpapi/note_handlers.go](../../apps/api/internal/httpapi/note_handlers.go)
- [apps/api/internal/httpapi/note_workflow_test.go](../../apps/api/internal/httpapi/note_workflow_test.go)
- [apps/api/cmd/radix/note_workflow_test.go](../../apps/api/cmd/radix/note_workflow_test.go)
- [docs/audit/stage-4.8.2-operations.md](stage-4.8.2-operations.md)

### Geändert

- [apps/api/internal/database/queries/person_commands.sql](../../apps/api/internal/database/queries/person_commands.sql) (`CheckResearchAnchor` um `citation` und `assertion` ergänzt)
- [apps/api/internal/database/schemagen/person_commands.sql.go](../../apps/api/internal/database/schemagen/person_commands.sql.go)
- [apps/api/sqlc.yaml](../../apps/api/sqlc.yaml)
- [apps/api/internal/httpapi/pending.go](../../apps/api/internal/httpapi/pending.go)
- [docs/decisions/0013-storage-abstraktion-und-objektspeicher.md](../decisions/0013-storage-abstraktion-und-objektspeicher.md)
- [docs/decisions/0014-medienkonsistenz-und-dateijournal.md](../decisions/0014-medienkonsistenz-und-dateijournal.md)
- [docs/audit/stage-4.8.1-schema-api-alignment.md](stage-4.8.1-schema-api-alignment.md)
- [docs/audit/stage-4.8-plan.md](stage-4.8-plan.md)
- [docs/audit/roadmap-and-testing.md](roadmap-and-testing.md)
- [docs/rest-api-persistence.md](../rest-api-persistence.md)
- [docs/audit/verification-report.md](verification-report.md)
- [docs/development-log.md](../development-log.md)
- [README.md](../../README.md)
