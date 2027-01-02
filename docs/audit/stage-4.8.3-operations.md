# Etappe 4.8.3 · Lokaler Dateispeicher, Medienverwaltung und Dateijournal

**Stand:** 2. Januar 2027 · **Branch:** `feat/go-backend` · **Empfehlung:** **GO** (für macOS arm64 geprüft; Windows-Sharing-Lock-Pfade und Linux/Windows-Native-Läufe als Plattformgrenzen dokumentiert)

---

## 1. Produktive Medienoperationen (Operationsmatrix)

Alle Pfade beginnen mit `/api/v1/trees/{treeId}`. Leseoperationen verwenden einen autorisierten `viewer`-Snapshot. Schreiboperationen verwenden `editor`-Autorisierung, Vorrevision (`If-Project-Revision`), `Operation-Id`-Replay und atomares Audit. Zusammen mit den 81 Operationen aus Etappen 4.3–4.8.2 stehen nun **91 produktive Fachoperationen** auf **SQLite-Schema 7** und **OpenAPI 1.1.0** bereit.

| Status | Methode und Pfad | Operation-ID | Fachlicher Command oder Projektion | SQL (`queries/media.sql`) | Integritäts- & Sicherheitsregel | Test |
| --- | --- | --- | --- | --- | --- | --- |
| MVP | `GET /media` | `listMedia` | Paginierte Medienliste nach UUIDv7 aufsteigend, optional gefiltert nach Zieltyp und Ziel-ID | `PageMedia`, `PageLinkedMedia`, `ResolvePerson`, `CheckResearchAnchor` | Nur `state IN ('available', 'missing')` sichtbar (kein `pending`), 5 Zieltypen (`person`, `family`, `event`, `source`, `citation`), Personen-Alt-ID aufgelöst, fehlendes Ziel → `404` | `TestMediaPDFImagePortraitLinksAndRangeRouter`, `TestMediaSecurityIsolationPermissionsAndValidation` |
| MVP | `POST /media` | `uploadMedia` | Validierter Multipart-Upload in zwei Stufen (Temp-Spool → Journal-Reservierung → `BlobStore.Put` → `WithProjectWrite`) | `InsertFileJournal`, `InsertMedia`, `MarkFileJournalDone` | `multipart/form-data` gezielt in `operationTransport` freigeschaltet; max. 50 MiB Datei / 51 MiB Request; echte Inhalts-/Magic-Byte-/Strukturprüfung für 6 Typen; 25.000 px / 100 MP Limit; SHA-256; Dateinamenbereinigung; 5-min-Read-Deadline; Replay-Digest über Metadaten + SHA-256 | `TestMediaPDFImagePortraitLinksAndRangeRouter`, `TestMediaSecurityIsolationPermissionsAndValidation`, `TestMediaWorkflowAcrossProcessRestart` |
| MVP | `GET /media/{mediaId}` | `getMedia` | Einzelmedien-Details inklusive Metadaten (`origin`, `width`, `height`, `pageCount`, `supersedesMediaId`) und `linkCount` | `MediaRecord`, `MediaLinkCount` | Projektisolation (`404` bei fremder/unbekannter ID), unbekannte Metadaten bleiben ausgelassen (`NULL`) | `TestMediaPDFImagePortraitLinksAndRangeRouter`, `TestMediaWorkflowAcrossProcessRestart` |
| MVP | `PUT /media/{mediaId}` | `updateMedia` | Titel und Rechtehinweis ersetzen (Originaldatei bleibt unverändert) | `MediaRecord`, `ReplaceMediaMetadata` | Prüft sichtbare Zeichen (`422`), lässt Originalbytes, Dateiname, MIME-Typ, Größe und SHA-256 unberührt | `TestMediaPDFImagePortraitLinksAndRangeRouter` |
| MVP | `DELETE /media/{mediaId}` | `deleteMedia` | Unverknüpftes Medium löschen + dauerhaften `delete_object`-Auftrag im `file_journal` verankern | `MediaRecord`, `MediaDependencies`, `RemoveMedia`, `InsertFileJournal` | Prüft `media_links`, `external_identifiers` und `media.supersedes_media_id` (`409 delete_blocked`), löscht Datei nach Commit idempotent über `file_journal` (respektiert Backup-Delete-Leases) | `TestMediaPDFImagePortraitLinksAndRangeRouter`, `TestJournalConsistencyLeasesAndSimulatedFaults`, `TestMediaWorkflowAcrossProcessRestart` |
| MVP | `GET /media/{mediaId}/content` | `downloadMedia` | Autorisiertes Streaming der Originaldatei (vollständig `200` oder Bytebereich `206`) | `MediaRecord` | `viewer`-Autorisierung, `Accept-Ranges: bytes`, `Content-Length`, `Content-Range`, `Content-Disposition: attachment`, `X-Content-Type-Options: nosniff`, `Cache-Control: no-store`, `Cross-Origin-Resource-Policy: same-origin`, 5-min-Write-Deadline, `409 media_unavailable` bei fehlender Datei, `416 range_not_satisfiable` bei ungültigem/nicht erfüllbarem Range, `200 OK` (Vollantwort) bei Multi-Range (RFC 9110 §14.2), sauberer Abbruch bei Client-Disconnect | `TestMediaPDFImagePortraitLinksAndRangeRouter`, `TestMediaSecurityIsolationPermissionsAndValidation`, `TestMediaWorkflowAcrossProcessRestart` |
| MVP | `HEAD /media/{mediaId}/content` | `headMedia` | Autorisierte Metadaten- und Range-Abfrage ohne Body (PDF.js-kompatibel) | `MediaRecord` | Identische Autorisierung und Header wie `GET /content`, leerer Body, `409 media_unavailable` bei fehlender Datei | `TestMediaPDFImagePortraitLinksAndRangeRouter` |
| MVP | `GET /media/{mediaId}/links` | `listMediaLinks` | Paginierte Liste aller Verknüpfungen nach `(targetKind, targetId, segment)` | `MediaRecord`, `PageMediaLinks` | Liefert `target`, optional `segment`, `label`, digitale PDF-Seiten (`pageStart`, `pageEnd`) und `isPrimary` (bei `person`) | `TestMediaPDFImagePortraitLinksAndRangeRouter` |
| MVP | `PUT /media/{mediaId}/links/{targetKind}/{targetId}` | `setMediaLink` | Verknüpfung anlegen/ersetzen (Person, Familie, Ereignis, Quelle, Fundstelle), optional PDF-Seitenbereich oder primäres Porträt | `MediaRecord`, `CheckResearchAnchor`, `ClearPersonPrimaryPortrait`, `UpsertMediaLink` | Personen-Alt-ID → `409 person_merged`; `segment` nur bei `citation`; `pageStart`/`pageEnd` nur bei PDFs an `citation`/`source`/`event` (und `<= pageCount` falls bekannt); `isPrimary` nur bei verfügbarem Bild an `person` (höchstens eines pro Person via atomarem Clear + Unique-Index) | `TestMediaPDFImagePortraitLinksAndRangeRouter`, `TestMediaWorkflowAcrossProcessRestart` |
| MVP | `DELETE /media/{mediaId}/links/{targetKind}/{targetId}` | `removeMediaLink` | Verknüpfung gezielt lösen | `MediaRecord`, `ResolvePerson`, `RemoveMediaLink` | Personen-Alt-ID → `409 person_merged`, fehlender Link → `404`, aktualisiert betroffene Projektionen (`SourceDetail.mediaCount`, `Citation.mediaCount`, `PersonSummary.portraitMediaId`) | `TestMediaWorkflowAcrossProcessRestart` |

---

## 2. Schema-Migration 00007 und OpenAPI 1.1.0

### SQLite-Schema 7 ([00007_media_and_file_journal.sql](../../apps/api/internal/database/migrations/00007_media_and_file_journal.sql))

- **S-01 (`file_journal`):** Persistente STRICT-Tabelle ohne `ON DELETE CASCADE` auf `project_id` (Löschaufträge überleben `DELETE FROM projects`), mit strengem Projektpräfix-`CHECK` (verhindert u. a. versehentliches `delete_prefix` auf `media/`), Indizes `file_journal_pending` und `file_journal_by_key`.
- **S-02 (`media`):** Kontrollierter Tabellenumbau unter isoliertem `foreign_keys = OFF` in [migrate.go](../../apps/api/internal/database/migrate.go) (analog Migration `00002`) unter vollständigem Erhalt aller Schema-6-Daten. Ergänzt `origin` (`upload|gedcom_import|replacement|migration`, Default `upload`), `width`/`height` (paarweise `NULL` oder `> 0`), `page_count` (`NULL` oder `> 0`), `verified_at`, `supersedes_media_id` (projektgebundener FK + Selbstverweis-`CHECK` + Zyklus-Trigger `media_supersedes_no_cycle_insert`/`update`), strengen 64-Hex-SHA-256-`CHECK` sowie `media_by_checksum` und `media_by_supersedes`.
- **S-03 & S-04 (`media_links`):** Ergänzt `family_id`, `event_id` (inkl. Löschschutz in `FamilyDependencies` und `EventDependencies`), strukturierte digitale PDF-Seitenbereiche `page_start`/`page_end` (strikt getrennt von `citations.locator`), `is_primary` (`0|1`, nur bei `person_id`) sowie den partiellen Unique-Index `media_links_one_primary_portrait (project_id, person_id) WHERE person_id IS NOT NULL AND is_primary = 1`. `ResolvePersonPortrait` und `PersonPortraitPage` bevorzugen `is_primary DESC, m.id ASC`.
- **Geprüfte Migrationen:** Leere Datenbank, Upgrade Schema 6 → Schema 7 mit bestehenden Projekten, Personen, Familien, Ereignissen, Quellen, Fundstellen, Medien und Links sowie zweifacher Neustart (`TestUpgradeSchema6ToSchema7MediaAndJournal`, `TestUpgradeSourcePaginationIndexes`, `TestStage40AuditRefinements`).

### OpenAPI 1.1.0 ([openapi/openapi.yaml](../../openapi/openapi.yaml))

- Rein additive, abwärtskompatible Minor-Versionserhöhung `1.0.0` → `1.1.0` exakt im freigegebenen Umfang **A-01 bis A-04** (+ `isPrimary` für **S-04**):
  - **A-01:** `GET /media/{mediaId}/content` um `Range`-Parameter, `Accept-Ranges`, `Content-Length`, `206 Partial Content` (`Content-Range`) und `416 Range Not Satisfiable` (`Problem416`, `range_not_satisfiable`) erweitert; `HEAD /media/{mediaId}/content` (`headMedia`) ergänzt.
  - **A-02:** `MediaTargetKind`, `MediaTarget` und `listMedia.targetKind` auf `[person, family, event, source, citation]` erweitert.
  - **A-03:** Optionale Felder `pageStart` und `pageEnd` (sowie `isPrimary` für S-04) auf `MediaLink` und `MediaLinkInput` ergänzt.
  - **A-04:** Optionale Read-only-Felder `origin`, `width`, `height`, `pageCount`, `supersedesMediaId` auf `MediaSummary` ergänzt.
  - **A-05 (Dateiaustausch-API):** Bewusst zurückgestellt und nicht im Vertrag enthalten.
- Go ([contract.gen.go](../../apps/api/internal/httpapi/contract.gen.go)) und TypeScript ([schema.d.ts](../../apps/web/src/api/contract/schema.d.ts)) reproduzierbar regeneriert und gegen `api:check`, `TestOpenAPIDocument` und alle 47 `TestWorkflowExamples` geprüft.

---

## 3. Implementierter `BlobStore`, `LocalFSAdapter` und Vertragstests

- **Schnittstelle ([apps/api/internal/storage/storage.go](../../apps/api/internal/storage/storage.go)):** Providerneutrale Methoden `Put`, `Stat`, `Open`, `OpenRange`, `Delete`, `ListPrefix`, `Close`; 9 stabile Sentinel-Fehler (`ErrInvalidKey`, `ErrNotFound`, `ErrAlreadyExists`, `ErrInvalidRange`, `ErrSizeMismatch`, `ErrChecksumMismatch`, `ErrPermission`, `ErrTransient`, `ErrCanceled`); strenge Schlüssel-/Präfix-Validierung (`ValidateKey`, `ValidatePrefix`, `ValidateProjectPrefix`); 32-KiB-Streaming (`CopyWithContext`) ohne POSIX-Primitiven im Interface.
- **`LocalFSAdapter` ([localfs.go](../../apps/api/internal/storage/localfs.go), [localfs_unix.go](../../apps/api/internal/storage/localfs_unix.go), [localfs_windows.go](../../apps/api/internal/storage/localfs_windows.go)):** Isoliertes `os.OpenRoot` auf `<data-dir>/blobs`, atomares Schreiben über `.tmp-*`-Datei + SHA-256/Längenprüfung + `fsync` + nicht-überschreibendes `Link`/`Rename` + Parent-Dir-`Sync`, Startup-Temp-Purge (`PurgeTempFiles`), idempotentes `Delete` mit Entfernen leerer Projektverzeichnisse, Symlink-/Traversal-Abwehr (`Lstat` + `os.SameFile` + `os.Root`) sowie Windows-Sharing-Violation-Mapping auf `ErrTransient`.
- **Gemeinsame Vertragstests ([contracttest/contract.go](../../apps/api/internal/storage/contracttest/contract.go)):** Exportierte Compliance-Suite `contracttest.Run(t, factory)` deckt Roundtrip, `IfNotExists` inkl. 6-Goroutinen-Race, Größen-/SHA-256-Abwehr, `OpenRange` (9 Fälle), idempotentes `Delete`, `ListPrefix`-Pagination & Projektisolation, ungültige Schlüssel und Kontextabbruch ab — in Etappe 4.8.4 unverändert gegen `S3Adapter` nutzbar.

---

## 4. Dateijournal, Transaktionskonsistenz und Löschstrategie

- **Zwei-Stufen-Freigabe ([apps/api/internal/media/service.go](../../apps/api/internal/media/service.go)):**
  1. Phase 0: Streaming-Upload in `<data-dir>/tmp/uploads` (max. 4 parallele Spools, max. 256 MiB Gesamtbudget, 50 MiB/Datei), SHA-256-Berechnung, echte Inhaltsvalidierung.
  2. Phase 1: Kurze SQLite-Schreibtransaktion (`ReserveMediaPublish`) prüft Rolle, `Operation-Id`-Replay und Revision und reserviert `file_journal(op='publish', state='writing', lease_until=+5min)`.
  3. Phase 2: `BlobStore.Put` vollständig außerhalb jeder SQLite-Transaktion.
  4. Phase 3: Kurze `WithProjectWrite`-Transaktion prüft erneut Rolle, Replay und `If-Project-Revision`, schreibt `media(state='available')`, erhöht Projekt-Revision, schreibt Audit-Quittung und setzt `file_journal.state = 'done'`. Konkurrierende identische Uploads mit derselben `Operation-Id` konvergieren auf dieselbe `201`-Quittung und räumen den überzähligen Zweit-Blob sofort auf.
- **Goldene Recovery-Regel:** Startup-Recovery (`StartupRecover` vor HTTP-Readiness) und der Hintergrund-Worker prüfen vor jeder `publish`-Bereinigung sowohl aktive In-Process-Upload-Leases als auch `MediaExistsByStoragePath` in SQLite — ein in `media` referenziertes Produktivobjekt wird niemals gelöscht.
- **Löschstrategie & Projektlöschung:** `DELETE /media/{mediaId}` schreibt `delete_object` (`delete_pending`) atomar in derselben Transaktion; `DeleteProject` schreibt `delete_prefix` (`media/<project-id>/`, strikt validiert per `ValidateProjectPrefix` + SQLite-`CHECK`) atomar vor `DELETE FROM projects` und ersetzt damit die vorläufige 4.3-Sperre. Aktive Backup-Delete-Leases (`LeaseManager`) verschieben physische Löschungen zuverlässig bis zur Freigabe.

---

## 5. Sicherheitsmaßnahmen

- Private Datenverzeichnisse (`0700`/`0600`), isoliertes `os.OpenRoot` für `<data-dir>/blobs` und `<data-dir>/tmp/uploads`, Ablehnung von Symlinks auf Root- und Objektebene.
- Serverseitig erzeugte Objektschlüssel `media/<project-id>/<media-id>`; bereinigter Originaldateiname (Pfadtrenner, Steuerzeichen, Bidi-Overrides entfernt, max. 255 Codepoints) ausschließlich als Metadatum und RFC-6266-`Content-Disposition: attachment`.
- Echte Inhaltsprüfung ohne Vertrauen in Client-MIME/Endung: Allowlist der 6 Formate (JPEG, PNG, WebP VP8/VP8L/VP8X, TIFF LE/BE mit max. 64 IFDs + Zyklusschutz, PDF mit Header/Trailer-Sanity, UTF-8-Plaintext im Streaming ohne NUL/Markup); Pixel-/Abmessungslimit `25.000 px` / `100 MP` gegen Decompression Bombs; aktive Formate (SVG, HTML, XML, Skripte, EXE/ELF/ZIP/Polyglots) → `415`; beschädigte erlaubte Dateien → `422 invalid_media`.
- Gezielte `multipart/form-data`-Freischaltung ausschließlich für `POST /trees/{treeId}/media`; alle übrigen aktiven Schreibrouten erzwingen weiterhin strikt `application/json`. Routebezogene, begrenzte `http.ResponseController`-Deadlines (5 min) statt unbegrenzter Timeouts.
- Autorisierte Auslieferung mit Sitzungs-, Rollen- (`viewer`) und Projektprüfung (fremde Projekte/Outsider → `404`), `X-Content-Type-Options: nosniff`, `Cache-Control: no-store`, `Cross-Origin-Resource-Policy: same-origin`, redigierte Logs (keine Dateinamen, Inhalte oder Credentials). CSP (`worker-src 'none'`) bleibt bis zur Frontend-Anbindung in Etappe 5 unverändert.

---

## 6. Absturztests vs. simulierte Fehler

Die Prüfungen unterscheiden ausdrücklich zwischen **echten Betriebssystem-Prozessabbrüchen (`SIGKILL`)** und **simulierten Fehlern**:

- **Echte Prozessabbrüche (`TestRealProcessCrashRecovery` in [apps/api/internal/media/crash_test.go](../../apps/api/internal/media/crash_test.go), POSIX `SIGKILL` über Subprozesse ohne `defer`-Cleanup):**
  1. `SIGKILL_AfterJournalReserve_BeforePut`: Harter Abbruch nach Phase-1-Reservierung vor `Put` → Recovery setzt Journal auf `done`, 0 Blobs, `Operation-Id` bleibt für Retry nutzbar, SQLite `integrity_check=ok` & `foreign_key_check=0`.
  2. `SIGKILL_AfterBlobPut_BeforeDBCommit`: Harter Abbruch nach erfolgreichem `Put` vor DB-Commit (verwaister Blob physisch auf Platte bestätigt) → Recovery löscht verwaisten Blob und bereinigt Temp-Spool, `media` leer, Revision unverändert (`1`), SQLite integer.
  3. `SIGKILL_AfterDBCommit_PreservesBlobAndSupportsReplay`: Harter Abbruch nach Phase-3-Commit vor HTTP-Antwort → Recovery bewahrt Blob mit bitgenauer SHA-256, Client-Retry mit identischer `Operation-Id` & Vorrevision liefert exakt dieselbe `201`-Quittung ohne Duplikat-Blob.
  4. `SIGKILL_AfterProjectDeleteCommit_CleansOnlyDeletedProject`: Harter Abbruch nach `DeleteProject`-DB-Commit (`delete_prefix` `delete_pending`) vor Dateilöschung → Recovery entfernt sämtliche Blobs des gelöschten Projekts und bewahrt Blobs und SHA-256 des Nachbarprojekts unversehrt.
- **Simulierte Fehler (`TestJournalConsistencyLeasesAndSimulatedFaults` in [media_test.go](../../apps/api/internal/media/media_test.go)):**
  - Revisionsänderung während Phase 2 (`412 revision_conflict` + sofortige Orphan-Löschung), konkurrierende identische `Operation-Id`-Uploads (Konvergenz auf 1 Blob), Goldene Recovery-Regel bei steckengebliebenem `writing`-Eintrag trotz vorhandenem `media`-Datensatz, Backup-Delete-Lease-Aufschub sowie simulierter transienter Löschfehler (`storage.ErrTransient`, analog Windows-Dateisperre) mit erfolgreichem Retry.

---

## 7. Reproduzierbare Performance-Messungen

Befehl: `RADIX_MEDIA_BENCH=1 CGO_ENABLED=0 go -C apps/api test -count=1 -v ./internal/media -run '^TestMediaStreamingPerformanceAndSQLiteNonBlocking$'` (macOS arm64, synthetische mehrseitige PDFs bis zum 50-MiB-Limit):

| Szenario | Dateigröße | Upload (Spool + Validierung + 2-Stufen-Publish) | Volldownload (Streaming) | 64-KiB-Range-Read (Dateiende) | Download-Heap-Delta (`TotalAlloc`) | Peak Temp-Spool |
| --- | ---: | ---: | ---: | ---: | ---: | ---: |
| Einzeldatei 64 KiB | 65.538 B | 16,46 ms | 103 µs | 84 µs | 35,5 KiB | 65.538 B (danach 0 B) |
| Einzeldatei 1 MiB | 1.048.580 B | 11,55 ms | 134 µs | 81 µs | 35,5 KiB | 1.048.580 B (danach 0 B) |
| Einzeldatei 10 MiB | 10.485.765 B | 26,80 ms | 759 µs | 101 µs | 35,5 KiB | 10.485.765 B (danach 0 B) |
| Einzeldatei ~50 MiB | 51.904.517 B | 101,98 ms | 3,72 ms | 127 µs | **35,5 KiB** | 51.904.517 B (danach 0 B) |
| Parallel 4 × 10 MiB | 4 × 10.485.765 B | 74,00 ms gesamt | 1,41 ms gesamt | — | $O(1)$ pro Stream | 41.943.060 B (danach 0 B) |
| Parallele SQLite-Writes während Phase 2 | 5 `UpdateProject`-Commits | — | — | — | — | Max. **451 µs** pro SQLite-Schreibtransaktion (unblockiert!) |

Das gemessene Download-Heap-Delta von konstant **~35,5 KiB** über alle Dateigrößen von 64 KiB bis ~50 MiB belegt striktes $O(1)$-Streaming ohne vollständiges Laden großer Dateien in den Arbeitsspeicher.

---

## 8. Release-Workflow (CGO-freies Binary)

`TestMediaWorkflowAcrossProcessRestart` gegen `bin/radix` (`go1.26.12`, `radix_release`, `-trimpath`, `CGO_ENABLED=0`, SHA-256 `b3e712babb85f9ce3474af9f0a04cce217fbe3ec1793635c0b980525bc92ca6a`):
- Startet `bin/radix` authentifiziert über Loopback, legt zwei Projekte, Person, Quelle und zwei Fundstellen an, lädt mehrseitiges PDF + zwei Porträtbilder hoch, verknüpft das PDF mit Quelle und beiden Fundstellen inkl. getrennter digitaler PDF-Seitenbereiche (`1–2`, `3–4`), wählt das zweite Bild als primäres Porträt, prüft vollständigen Download (`200`), Byte-Range (`206`) und `PersonDetail.portraitMediaId`.
- Führt geordneten `SIGTERM`-Neustart aus, prüft Persistenz und SHA-256, wiederholt den PDF-Upload mit identischer `Operation-Id` (`201`-Replay ohne Duplikat), prüft Löschschutz (`409 delete_blocked`), löst Link und löscht Einzelmedium (physischer Blob entfernt), löscht Projekt 1 (`204`, gesamter Projektordner entfernt, Projekt-2-Medium unversehrt) und bestätigt nach Shutdown `PRAGMA integrity_check = ok`, leeren `pragma_foreign_key_check` und 0 offene `file_journal`-Zeilen.

---

## 9. Bekannte Grenzen und nicht ausgeführte Prüfungen

- **Plattformgrenzen:** Alle Tests liefen nativ auf **macOS arm64**. Windows-Dateisperren (`ERROR_SHARING_VIOLATION`) sind im Windows-Build-Tag ([localfs_windows.go](../../apps/api/internal/storage/localfs_windows.go)) implementiert und über simulierte `storage.ErrTransient`-Fehler im Journal-Test verifiziert, aber nicht nativ auf Windows ausgeführt. Linux-Container- und Firefox-/WebKit-Browserläufe wurden nicht ausgeführt (Docker-Daemon nicht verfügbar).
- **PDF-Seitenanzahl:** Konservative Extraktion klassischer unkomprimierter PDF-Katalog-/Pages-Strukturen; bei verschlüsselten oder rein komprimierten Objektstream-PDFs bleibt `pageCount` bewusst unbekannt (`NULL`), statt Schätzwerte zu erfinden.
- **Abgrenzung:** `S3Adapter`, SeaweedFS, produktives Backup/Restore, Storage-Migration, `A-05` (Dateiaustausch-API), OCR, Thumbnails und Frontend-PDF.js-Anbindung/CSP-Änderung sind ausdrücklich nicht Teil dieser Etappe.

---

## 10. Übergabepunkte für den `S3Adapter` (Etappe 4.8.4)

1. **`storage.BlobStore` ([storage.go](../../apps/api/internal/storage/storage.go)):** `S3Adapter` implementiert exakt die 7 Methoden und mappt S3-Fehler auf die 9 Sentinel-Fehler (kein Fach- oder HTTP-Code muss geändert werden).
2. **Gemeinsame Vertragstests ([contracttest/contract.go](../../apps/api/internal/storage/contracttest/contract.go)):** `contracttest.Run(t, newS3Store)` läuft unverändert gegen den neuen `S3Adapter`.
3. **Konfiguration & Wiring ([app.go](../../apps/api/internal/app/app.go), [config.go](../../apps/api/internal/app/config.go)):** `media.NewService(store, blobs, spool, logger)` akzeptiert bereits jedes `storage.BlobStore`; in 4.8.4 wechselt lediglich die Factory anhand von `RADIX_STORAGE_BACKEND=local|s3`.
4. **Abhängigkeiten:** `apps/api/go.mod` und `go.sum` blieben in 4.8.3 vollständig unverändert (0 neue externe Go-Abhängigkeiten); AWS SDK for Go v2 folgt erst in 4.8.4.

---

## 11. Vollständige Dateiliste

### Erstellt

- [apps/api/internal/database/migrations/00007_media_and_file_journal.sql](../../apps/api/internal/database/migrations/00007_media_and_file_journal.sql)
- [apps/api/internal/database/queries/media.sql](../../apps/api/internal/database/queries/media.sql)
- [apps/api/internal/database/schemagen/media.sql.go](../../apps/api/internal/database/schemagen/media.sql.go)
- [apps/api/internal/database/media_migration_test.go](../../apps/api/internal/database/media_migration_test.go)
- [apps/api/internal/storage/storage.go](../../apps/api/internal/storage/storage.go)
- [apps/api/internal/storage/localfs.go](../../apps/api/internal/storage/localfs.go)
- [apps/api/internal/storage/localfs_unix.go](../../apps/api/internal/storage/localfs_unix.go)
- [apps/api/internal/storage/localfs_windows.go](../../apps/api/internal/storage/localfs_windows.go)
- [apps/api/internal/storage/localfs_test.go](../../apps/api/internal/storage/localfs_test.go)
- [apps/api/internal/storage/contracttest/contract.go](../../apps/api/internal/storage/contracttest/contract.go)
- [apps/api/internal/media/validate.go](../../apps/api/internal/media/validate.go)
- [apps/api/internal/media/spool.go](../../apps/api/internal/media/spool.go)
- [apps/api/internal/media/service.go](../../apps/api/internal/media/service.go)
- [apps/api/internal/media/media_test.go](../../apps/api/internal/media/media_test.go)
- [apps/api/internal/media/crash_test.go](../../apps/api/internal/media/crash_test.go)
- [apps/api/internal/media/performance_test.go](../../apps/api/internal/media/performance_test.go)
- [apps/api/internal/httpapi/media_handlers.go](../../apps/api/internal/httpapi/media_handlers.go)
- [apps/api/internal/httpapi/media_workflow_test.go](../../apps/api/internal/httpapi/media_workflow_test.go)
- [apps/api/cmd/radix/media_workflow_test.go](../../apps/api/cmd/radix/media_workflow_test.go)
- [docs/audit/stage-4.8.3-operations.md](stage-4.8.3-operations.md)

### Geändert

- [.gitignore](../../.gitignore) (`!/apps/api/internal/media/` ergänzt, damit das Go-Quellpaket nicht unter der Nutzerdaten-Regel `media/` ignoriert wird)
- [openapi/openapi.yaml](../../openapi/openapi.yaml)
- [apps/api/internal/httpapi/contract.gen.go](../../apps/api/internal/httpapi/contract.gen.go)
- [apps/web/src/api/contract/schema.d.ts](../../apps/web/src/api/contract/schema.d.ts)
- [apps/api/sqlc.yaml](../../apps/api/sqlc.yaml)
- [apps/api/internal/database/migrate.go](../../apps/api/internal/database/migrate.go)
- [apps/api/internal/database/transactions.go](../../apps/api/internal/database/transactions.go)
- [apps/api/internal/database/queries/people.sql](../../apps/api/internal/database/queries/people.sql)
- [apps/api/internal/database/queries/person_projections.sql](../../apps/api/internal/database/queries/person_projections.sql)
- [apps/api/internal/database/queries/family_commands.sql](../../apps/api/internal/database/queries/family_commands.sql)
- [apps/api/internal/database/queries/events.sql](../../apps/api/internal/database/queries/events.sql)
- [apps/api/internal/database/schemagen/models.go](../../apps/api/internal/database/schemagen/models.go)
- [apps/api/internal/database/schemagen/people.sql.go](../../apps/api/internal/database/schemagen/people.sql.go)
- [apps/api/internal/database/schemagen/person_projections.sql.go](../../apps/api/internal/database/schemagen/person_projections.sql.go)
- [apps/api/internal/database/schemagen/family_commands.sql.go](../../apps/api/internal/database/schemagen/family_commands.sql.go)
- [apps/api/internal/database/schemagen/events.sql.go](../../apps/api/internal/database/schemagen/events.sql.go)
- [apps/api/internal/database/schema_test.go](../../apps/api/internal/database/schema_test.go)
- [apps/api/internal/database/source_migration_test.go](../../apps/api/internal/database/source_migration_test.go)
- [apps/api/internal/app/app.go](../../apps/api/internal/app/app.go)
- [apps/api/internal/httpapi/local.go](../../apps/api/internal/httpapi/local.go)
- [apps/api/internal/httpapi/pending.go](../../apps/api/internal/httpapi/pending.go)
- [apps/api/internal/httpapi/problem.go](../../apps/api/internal/httpapi/problem.go)
- [apps/api/internal/httpapi/projects.go](../../apps/api/internal/httpapi/projects.go)
- [apps/api/internal/httpapi/projects_test.go](../../apps/api/internal/httpapi/projects_test.go)
- [apps/api/internal/httpapi/source_workflow_test.go](../../apps/api/internal/httpapi/source_workflow_test.go)
- [docs/rest-api-persistence.md](../rest-api-persistence.md)
- [docs/audit/verification-report.md](verification-report.md)
- [docs/development-log.md](../development-log.md)
- [README.md](../../README.md)

---

## 12. Abnahmeempfehlung

**GO für die Abnahme von Etappe 4.8.3** und Freigabe als stabile Grundlage für Etappe 4.8.4 (`S3Adapter` + SeaweedFS-Integrationstests). Alle Pflichtprüfungen (Go-Suite, Race Detector, Go-Vet, Migration 6 → 7, Vertragstests, echte `SIGKILL`-Absturztests, 50-MiB-Streaming-Messungen, OpenAPI- und `sqlc`-Reproduzierbarkeit, GEDCOM, Frontend, Release-/Produktions-/Mock-Browsertests, CGO-freies Release-Binary und aktueller `govulncheck`) wurden ohne offene Fehler bestanden.
