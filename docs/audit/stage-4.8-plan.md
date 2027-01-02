# Konkretisierte Implementierungs- und Abnahmekriterien · Etappen 4.8.2 bis 4.8.5

**Stand:** 2. Januar 2027 (Ergebnis aus Etappe 4.8.1) · **Bezug:** [Projektplan](roadmap-and-testing.md), [Storage-Architektur](../storage-architecture.md), [ADR 0013](../decisions/0013-storage-abstraktion-und-objektspeicher.md), [ADR 0014](../decisions/0014-medienkonsistenz-und-dateijournal.md), [Schema-/OpenAPI-Abgleich](stage-4.8.1-schema-api-alignment.md)

Aufgrund der erweiterten Storage- und Medienanforderungen ist Etappe 4.8 in fünf klar getrennte, jeweils einzeln freizugebende Unteretappen unterteilt. Jede Etappe endet mit reproduzierbaren Tests und einer expliziten Abnahme vor Beginn der nächsten Etappe.

---

## Übersicht

| Unteretappe | Schwerpunkt | Neue produktive Ops | Schema / Vertrag | Neue Go-Abhängigkeiten |
| --- | --- | ---: | --- | --- |
| **4.8.1** | Storage-Architektur, Medienkonzept, ADRs, isolierte Machbarkeitsproben *(aktuell)* | 0 | Keine Änderung (nur Entwurf & Abgleich) | Keine |
| **4.8.2** | Produktive Forschungsnotizen | +5 (gesamt 81) | Keine Änderung (Schema 6 & OpenAPI 1.0.0 vollständig bereit) | Keine |
| **4.8.3** | `BlobStore`, `LocalFSAdapter`, `file_journal`, produktive Medien-API & Range-Streaming *(freigegeben)* | +10 (`9 MVP + HEAD`, gesamt 91) | Migration `00007` + OpenAPI `1.1.0` (`A-01`–`A-04`) | Keine (reine Go-Stdlib) |
| **4.8.4** | Produktiver `S3Adapter` (AWS SDK for Go v2), SeaweedFS-4.60-Compose-Testsetup, Storage-Switch-Guard & Live-Integrationstests *(freigegeben)* | 0 (gesamt 91) | Keine (Schema 7 & OpenAPI `1.1.0` unverändert) | AWS SDK for Go v2 (`aws-sdk-go-v2`, `config`, `credentials`, `service/s3`, Apache-2.0) |
| **4.8.5** | Unabhängige Gesamtabnahme Etappe 4.8 (Anforderungsabgleich, kritische Codeprüfung & Fehlerkorrekturen F-01–F-09, Vertragssuite LocalFS/S3, 17-Schritte-Release-Workflow, GEDCOM-Validator, Cross-Compile, Browser, `govulncheck`, Übergabe Etappe 5) *(umgesetzt, zur Abnahme)* | 0 (gesamt 91) | Keine (Schema 7 & OpenAPI `1.1.0` unverändert) | Keine |

---

## Etappe 4.8.2 · Produktive Forschungsnotizen

**Ziel:** Vollständige, sauber abgegrenzte Implementierung der 5 Forschungsnotizen-Operationen auf Basis von Schema 6 und OpenAPI 1.0.0 — ohne Vermischung mit Dateisystem-/Storage-Logik.

**Implementierungsumfang:**
- SQL-Abfragen (`apps/api/internal/database/queries/notes.sql` + `sqlc generate`):
  - Paginierte Notizliste nach `updated_at DESC NULLS LAST, id ASC` mit Filtern `status` (`open`/`in_progress`/`closed`), `q` (normalisierter Titelpräfix, 50.000-Kandidaten-Budget) sowie `targetKind`/`targetId` (alle 8 Zieltypen aus `note_links`: `person`, `family`, `episode`, `event`, `place`, `source`, `citation`, `assertion`).
  - Batch-Laden der Zielreferenzen deterministisch sortiert nach `(targetKind, targetId)`.
  - Notiz-CRUD (`createNote`, `getNote`, `updateNote`, `deleteNote`) inkl. atomarer Link-Ersetzung bei `PUT` (`links: []` löst alle Verknüpfungen).
- Go-HTTP-Handler (`listNotes`, `createNote`, `getNote`, `updateNote`, `deleteNote`) mit bestehender Rollen-, Revisions-, `Operation-Id`-Replay-, Audit- und RFC-9457-Fehlerbehandlung.
- Bewahrung von `legacyDate` ohne Erfinden technischer Zeitstempel; Plaintext-Speicherung (kein HTML-Rendering).
- Prüfen von Projektgrenzen auf allen 8 Zieltypen (`409 reference_conflict` bei fremden/fehlenden Zielen, `409 person_merged` bei Alt-IDs).

**Verbindliche Abnahmekriterien (4.8.2):**
1. Alle 5 Operationen produktiv aktiv (gesamt 81 produktive Operationen), inkl. Cursor-Pagination mit gemischten `NULL`- und nicht-`NULL`-`updated_at`-Werten und `cursor_stale`/`invalid_cursor`.
2. Alle relevanten `workflows.json`-Beispiele für Notizen laufen gegen echte Handler.
3. Vollständiger Prozess-Neustart-Test am CGO-freien Release-Binary (Notiz mit Mehrfachlinks anlegen, filtern, bearbeiten, Links leeren, löschen, Replay, SQLite-`integrity_check` & `foreign_key_check`).
4. Bestehende Go-, Race-, Vet-, `sqlc`-, OpenAPI-, GEDCOM- und Frontend-Regressionstests grün.

---

## Etappe 4.8.3 · Lokaler Dateispeicher, Medienverwaltung und Dateijournal

**Voraussetzung:** Freigabe von Etappe 4.8.2. Die Architekturpunkte aus 4.8.1 ([ADR 0013](../decisions/0013-storage-abstraktion-und-objektspeicher.md), [ADR 0014](../decisions/0014-medienkonsistenz-und-dateijournal.md), Schema-Erweiterungen `S-01`–`S-04` inkl. maximal einem primären Personenporträt und `supersedes_media_id`-Datenmodellgrundlage sowie OpenAPI-Erweiterungen `A-01`–`A-04`) sind bereits verbindlich freigegeben; die produktive Dateiaustauschfunktion `A-05` bleibt bis zu einer gesonderten Freigabe zurückgestellt.

**Implementierungsumfang:**
- **Paket `apps/api/internal/storage`:**
  - `BlobStore`-Interface, `ValidateKey`, Sentinel-Fehler und eine wiederverwendbare **Adapter-Compliance-Testsuite** (`storage/contracttest`), die gegen jeden Adapter laufen kann.
  - `LocalFSAdapter` auf Basis von `os.OpenRoot` (`<data-dir>/blobs` bzw. `<data-dir>` mit striktem Root auf `media/`): atomares `Put` via Temp-Datei + `fsync` + `os.Root.Rename` + Parent-Sync, `IfNotExists`-Schutz, `Stat`, `Open`, `OpenRange`, idempotentes `Delete`, `ListPrefix`, Symlink-/Traversal-Abwehr.
- **Schema-Migration `00007` & `file_journal`-Koordinator:**
  - Tabelle `file_journal` (`S-01`) und freigegebene additive Erweiterungen auf `media` (`S-02`, inkl. `supersedes_media_id`-Grundlage ohne stilles Überschreiben ausgewerteter Originale) und `media_links` (`S-03` mit `family_id`/`event_id`/PDF-Seitenbereichen sowie `S-04` mit `is_primary` und partiellem Unique-Index für höchstens ein primäres Porträt pro Person).
  - Zwei-Stufen-Freigabe ohne lange SQLite-Locks (Temp-Spool → Inhaltsvalidierung & SHA-256 → Journal-Reservierung → `BlobStore.Put` → `WithProjectWrite`-Commit).
  - Startup-Recovery und Hintergrund-Cleanup-Worker mit „Goldener Recovery-Regel“ und Backup-Delete-Lease-Schnittstelle.
  - Ablösung von `ProjectFilesBlockDeletion` in `DeleteProject` durch atomaren `file_journal(op='delete_prefix')`-Auftrag.
- **Medienvalidierung (reines Go, ohne CGO):**
  - Magic-Byte- und Strukturprüfung für alle 6 erlaubten MIME-Typen (JPEG, PNG, WebP, TIFF, PDF, `text/plain`), Pixel-/Abmessungslimit (25.000 px / 100 MP), Dateinamenbereinigung, strikte Ablehnung von SVG/HTML/Binaries (`415`) und korrupten Dateien (`422 invalid_media`).
- **Produktive Medien-API (9 Ops + `HEAD` falls freigegeben):**
  - `listMedia`, `uploadMedia`, `getMedia`, `updateMedia`, `deleteMedia`, `downloadMedia` (mit **`Accept-Ranges: bytes`**, **`206 Partial Content`**, **`416 Range Not Satisfiable`**, `Content-Disposition: attachment`, `nosniff`, `no-store`, `media_unavailable`), `listMediaLinks`, `setMediaLink`, `removeMediaLink`.
  - Angepasste `http.ResponseController`-Streaming-Deadlines für Upload/Download und `multipart/form-data`-Freischaltung in `operationTransport`.
  - `PersonSummary.portraitMediaId` liefert echte autorisierte Porträt-IDs via `ResolvePersonPortrait`.

**Verbindliche Abnahmekriterien (4.8.3):**
1. Adapter-Compliance-Suite für `LocalFSAdapter` 100 % grün (Streaming, Range, Checksum, `PutIfAbsent`, Symlink-/Traversal-Angriffe, idempotentes `Delete`, `ListPrefix`, Kontextabbruch).
2. Sicherheits- und Validierungstests: Alle 6 erlaubten Typen (inkl. mehrseitiges synthetisches PDF), Ablehnung von SVG/HTML/MIME-Spoofing (`415`), korrupter JPEG/PDF (`422`), Übergröße > 50 MiB (`413`), Path Traversal im Originaldateinamen, unautorisierte/projektfremde Downloads (`401`/`403`/`404`).
3. PDF-Range-Tests über echten Chi-Router: `200`, `206` (Start-, Mittel-, Endbereich), `416` bei ungültigem Bereich, `Content-Disposition: attachment`, `X-Content-Type-Options: nosniff`, `Cache-Control: no-store`.
4. Crash- & Journal-Recovery-Tests: Abbruch vor `Put`, nach `Put` vor DB-Commit (`412` & Crash), nach DB-Commit (`Operation-Id`-Replay), nach DB-Delete vor Storage-Delete, extern gelöschte Datei (`409 media_unavailable`), Projektlöschung räumt alle Projektdateien vollständig ab.
5. Keine neuen externen Go-Abhängigkeiten; Desktop-Release-Binary bleibt vollständig offline und ohne Docker lauffähig.

---

## Etappe 4.8.4 · S3-Adapter und Integrationstests

**Voraussetzung:** Abnahme von Etappe 4.8.3.

**Implementierungsumfang:**
- **Abhängigkeiten (geprüft & im Lockfile geführt):** Minimale Module von **AWS SDK for Go v2** (`aws`, `config`, `credentials`, `service/s3`) mit `go mod verify` und `govulncheck`.
- **`S3Adapter` (`apps/api/internal/storage/s3store`):**
  - Implementiert exakt dasselbe `BlobStore`-Interface.
  - Unterstützung für Custom Endpoints (`BaseEndpoint`), `UsePathStyle`, `RequestChecksumCalculationWhenRequired`, TLS-Zwang für entfernte Endpunkte (`RADIX_S3_ALLOW_INSECURE_HTTP` nur explizit für lokale/interne Endpunkte), redigiertes Logging, konfigurierbare `If-None-Match`-Option (`auto|strict|off`).
  - Fehlerabbildung sämtlicher S3-Status-/API-Codes auf die gemeinsamen Sentinel-Fehler.
- **Konfiguration & Startprüfung:** `RADIX_STORAGE_BACKEND=local|s3`, Env-/Secret-Laden (keine Secrets als CLI-Flags), schreibfreier Startup-Check (`HeadBucket`) vor HTTP-Readiness.
- **Reproduzierbare Test- & Self-Hosted-Konfiguration:**
  - Isoliertes `docker-compose`-Testsetup mit **SeaweedFS (`weed mini`, Apache-2.0, ARM64/AMD64)** für S3-Integrationstests (optional Garage-Kompatibilitätsprofil dokumentiert).
- **Wartungsgrundlage (`storage verify` & `storage migrate`):**
  - Schreibfreie Konsistenzprüfung (`metadata` und `checksum`) sowie idempotente Migration (`local → s3`, `s3 → local`, `s3 → s3`) unter vollständigem Erhalt von Medien-IDs und Belegen.

**Verbindliche Abnahmekriterien (4.8.4):**
1. **Dieselbe `storage/contracttest`-Suite** läuft grün gegen `LocalFSAdapter` **und** `S3Adapter` (gegen echten SeaweedFS-Container, falls Docker auf dem Zielhost verfügbar; zusätzlich gegen deterministischen In-Process-S3-HTTP-Testserver für schnelle Offline-Unit-Tests).
2. Fach-HTTP-Workflow (Upload PDF + Bild → Range-Download → Verknüpfung an Person/Quelle/Fundstelle → Neustart → Replay → Löschung → Projektlöschung) läuft identisch gegen `local` **und** `s3` ohne eine einzige Codeänderung in der Fachlogik.
3. Simulierte S3-Fehler (Netzwerkabbruch während `Put`, Timeout mit unklarem Ausgang, fehlgeschlagenes `Delete` + Retry, `403` falsche Credentials, `http://` auf externem Host abgelehnt) werden sauber über `file_journal` und redigierte Diagnosen behandelt.
4. Migrations-Roundtrip-Test (`local → s3 → local`) mit synthetischem Projekt bestätigt unveränderte Medien-IDs, Quellen-/Fundstellenlinks und 100 % übereinstimmende SHA-256-Prüfsummen.
5. `govulncheck` über neue SDK-Abhängigkeiten ohne offene Befunde.

---

## Etappe 4.8.5 · Gesamtabnahme Etappe 4.8

**Voraussetzung:** Abnahme von Etappen 4.8.2, 4.8.3 und 4.8.4.

**Prüf- und Abnahmeumfang:**
1. **Vollständige Regression:** Go-Suite, Race Detector (`-race`), `go vet` (mit und ohne `radix_release`), `go mod verify`, reproduzierbare `sqlc`- und OpenAPI-Generierung (Go + TypeScript), GEDCOM-Fixtures, Frontend-Lint/Typecheck/Vitest/Build, Release-Browser-Tests & Mock-Browser-Tests.
2. **Release-Binary & Neustart-Workflow:** CGO-freies Binary (`bin/radix`) startet im Standard-Desktop-Modus (`local`, ohne Docker, ohne S3, offline) und besteht End-to-End-Neustart-Tests für Projekte, Personen, Familien, Ereignisse, Quellen, Notizen und Medien (inkl. PDF-Range-Download und Projektlöschung mit Dateibereinigung).
3. **Skalierungs- und Ressourcenprüfung:** Abfragepläne (`EXPLAIN QUERY PLAN`) für Notiz- und Medien-Abfragen bis 50.000 Personen sowie Streaming-Speicherprofil bei 50-MiB-PDF-Upload und Range-Download (konstanter Heap, keine SQLite-Writer-Blockade während Uploads).
4. **Sicherheit & Schwachstellen:** Frischer `govulncheck` (Quellcode, Tests, Release-Tag, Binary) sowie Verifikation der Security-Header, CSP-Status, redigierten Logs und Projektisolation.
5. **Dokumentation & Abnahmebericht:** Aktualisierte Operationsmatrix (`docs/audit/stage-4.8-operations.md`), Prüfprotokoll (`docs/audit/verification-report.md`), Entwicklungslog, README und abschließende GO-/CONDITIONAL-GO-Empfehlung vor Übergang zu Etappe 4.9 / 4.10.
