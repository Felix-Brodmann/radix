# Etappe 4.8.5 · Gesamtabnahme der Medien- und Storage-Architektur

**Stand:** 2. Januar 2027 · **Branch:** `feat/go-backend` · **Prüfhost:** macOS arm64 · Go `1.26.12` · SQLite `3.54.1` (`modernc.org/sqlite v1.64.0`) · `sqlc v1.32.0` · Docker Engine `29.0.1` (`linux/aarch64`) · SeaweedFS `4.60` · Node `24.10.0` · Playwright `1.66.1` · `govulncheck v1.11.0`

**Abnahmeempfehlung:** **GO** (für den freigegebenen Umfang der Etappen 4.8.1–4.8.4 auf `LocalFSAdapter` und `S3Adapter` mit `If-None-Match: "*"` / SeaweedFS `4.60`, unter ausdrücklicher Dokumentation der nicht produktiven Einstufung von `head_guard`, der Plattform-/Providergrenzen sowie der bewusst zurückgestellten Funktionen `A-05`, `storage verify`/`migrate` und Backup/Restore).

---

## 1. Abgleich sämtlicher freigegebener Anforderungen (Etappen 4.8.1–4.8.4)

| Anforderung | Status | Nachweis & Bewertung |
| --- | :---: | --- |
| **ADR 0013 (Providerunabhängige `BlobStore`-Abstraktion)** | **Vollständig umgesetzt** | `apps/api/internal/storage` (`BlobStore`, 7 Methoden, 9 Sentinel-Fehler, unveränderliche Schlüssel `media/<project-id>/<media-id>`), `LocalFSAdapter` (Desktop-Standard ohne Docker/S3) und `S3Adapter` (AWS SDK for Go v2) über dieselbe Fach- und API-Schicht. |
| **ADR 0014 (Zwei-Stufen-Freigabe & `file_journal`)** | **Vollständig umgesetzt** | Phase 0 (Preflight nach Fix `F-01`) + Spool → Phase 1 (`file_journal` `writing`) → Phase 2 (`BlobStore.Put` ohne SQLite-Lock) → Phase 3 (`WithProjectWrite` + `done`), Startup-Recovery, Hintergrund-Worker mit Cursor-Pagination (Fix `F-03`), Goldene Recovery-Regel, Backup-Delete-Leases und Projektlöschung (`delete_prefix`). |
| **Schema-Erweiterungen S-01 bis S-04** | **Vollständig umgesetzt** | Migration [00007_media_and_file_journal.sql](../../apps/api/internal/database/migrations/00007_media_and_file_journal.sql) (Schema 7): `S-01` (`file_journal` ohne `ON DELETE CASCADE`), `S-02` (`media`-Erweiterungen inkl. `origin`, `width`/`height`, `page_count`, `verified_at`, `supersedes_media_id` + Zyklustrigger, SHA-256-CHECK & Indizes), `S-03` (`media_links` für `family_id`/`event_id`, `page_start`/`page_end`), `S-04` (`is_primary` + partieller Unique-Index `media_links_one_primary_portrait`). |
| **OpenAPI-Erweiterungen A-01 bis A-04** | **Vollständig umgesetzt** | [openapi/openapi.yaml](../../openapi/openapi.yaml) (`1.1.0`): `A-01` (`206`/`416`/`Accept-Ranges`/`Content-Range` + `HEAD /content`), `A-02` (`MediaTargetKind` mit 5 Typen), `A-03` (`pageStart`/`pageEnd` + `isPrimary`), `A-04` (`origin`, `width`, `height`, `pageCount`, `supersedesMediaId`). Go- und TypeScript-Verträge reproduzierbar synchron. |
| **OpenAPI-Erweiterung A-05 (Dateiaustausch-API)** | **Bewusst zurückgestellt** | Datenmodellgrundlage (`supersedes_media_id`, `S-02`) existiert; produktive Austausch-API (`replaceMedia`) ist gemäß Freigabe nicht im Vertrag enthalten. |
| **Forschungsnotizen (Etappe 4.8.2)** | **Vollständig umgesetzt** | 5 produktive Operationen (`listNotes`, `createNote`, `getNote`, `updateNote`, `deleteNote`) über alle 8 Zieltypen, Keyset-Pagination mit Nullklasse, NFKD-Präfixsuche, Replay, Löschschutz (`external_identifiers`). |
| **`LocalFSAdapter`** | **Vollständig umgesetzt** | [localfs.go](../../apps/api/internal/storage/localfs.go): `os.OpenRoot`, atomares Temp + `fsync` + `Link`/`Rename` + Parent-Sync, Symlink-/Traversal-Abwehr, `OpenRange`, idempotentes `Delete` mit Prune leerer Projektordner, Windows-Sharing-Violation-Mapping (`localfs_windows.go`, cross-kompiliert, nicht nativ auf Windows getestet). |
| **`S3Adapter`** | **Vollständig umgesetzt** *(mit Abgrenzung `head_guard` & Cloud/Garage)* | [s3.go](../../apps/api/internal/storage/s3.go): AWS SDK for Go v2 (`v1.51.5`/`s3 v1.119.6`, Apache-2.0), `verifyingReader` (1-Byte-Holdback), `RequestChecksumCalculationWhenRequired`, TLS 1.2+, `If-None-Match: "*"` (`auto`/`strict`), `ListPrefix`-Pagination (`F-06`), Range-Schutz (`F-05`), Live-Nachweis gegen SeaweedFS `4.60`. `head_guard` ist ausdrücklich als **nicht produktiv freigegeben** gekennzeichnet (`F-02`); Garage und externe Cloud-S3-Anbieter sind ohne Live-Prüfung nicht abgenommen. |
| **Medienverwaltung & Medienverknüpfungen** | **Vollständig umgesetzt** | 10 produktive Medien-Operationen (gesamt 91 produktive API-Operationen), alle 6 erlaubten Formate inhaltsgeprüft, Verknüpfungen an `person`, `family`, `event`, `source`, `citation`, Löschblocker auf Medien, Familien und Ereignissen. |
| **Digitale PDF-Seitenbereiche** | **Vollständig umgesetzt** | `pageStart`/`pageEnd` strikt getrennt von `citations.locator`, nur für `application/pdf` an `citation`/`source`/`event`, Validierung gegen bekannte `pageCount`. |
| **Personenporträts** | **Vollständig umgesetzt** | Explizite Porträtwahl (`isPrimary: true`, höchstens eines pro Person via atomarem Clear + Unique-Index) mit deterministischem UUID-Fallback in `ResolvePersonPortrait` und `PersonPortraitPage`. |
| **Dateijournal & Recovery** | **Vollständig umgesetzt** | Zwei-Stufen-Upload, Startup-Recovery, Hintergrund-Worker, Goldene Recovery-Regel, Backup-Delete-Leases, 4 echte `SIGKILL`-Tests lokal + 3 echte `SIGKILL`-Tests & realer TCP-Abbruch gegen SeaweedFS, plus Fix `F-03` (>100 ge-leaste Einträge) und Test für Projektlöschung während laufendem Upload. |
| **Storage-Switch-Guard** | **Vollständig umgesetzt** | `<data-dir>/storage-identity.json` (ohne Credentials), `HeadBucket`-Readiness vor HTTP-Start ohne stillen Fallback auf leeren Speicher, normalisierter Endpunkt-/Regions-Fingerprint und Mehrstichproben- + Journal-Schutz (`F-08`). |
| **Projektlöschung & Bereinigung** | **Vollständig umgesetzt** | Atomarer `delete_prefix`-Auftrag in `DeleteProject`, strenge Projektpräfix-Validierung (`ValidateProjectPrefix` + SQLite-`CHECK`), vollständige Bereinigung lokal & in SeaweedFS bei nachgewiesenem Erhalt von Nachbarprojekten, auch bei konkurrierendem Upload. |
| **Unveränderte Originaldateien** | **Vollständig umgesetzt** | Kein In-Place-Re-Encoding, keine Überschreibung bestehender Schlüssel, SHA-256-Verifikation beim Spooling, beim `Put` und beim Download über beide Backends nachgewiesen. |
| **`storage verify`, `storage migrate` & Backup/Restore-CLI** | **Bewusst zurückgestellt** | Architekturell vorbereitet (`BlobStore`, `LeaseManager`, `storage_guard`), produktive CLI-Kommandos und natives Backup/Restore bleiben gemäß 4.8.4-Abgrenzung späteren Etappen (Etappe 6 / Wartung) vorbehalten. |

---

## 2. Befunde aus der kritischen Codeprüfung und tatsächlich vorgenommene Korrekturen

| Nr. | Schweregrad | Bereich | Konkreter Befund & Dateireferenz | Vorgenommene Korrektur & Reproduktionsnachweis |
| --- | :---: | --- | --- | --- |
| **F-01** | **Hoch** | Sicherheit / Upload-DoS / ADR 0014 §3.1 | `UploadMedia` ([media_handlers.go](../../apps/api/internal/httpapi/media_handlers.go)) spoolte bis zu 50 MiB auf Platte und führte `InspectFile` aus, **bevor** Projektmitgliedschaft (`404`), `Editor`-Rolle (`403`), `Operation-Id`-Scope (`409`) und veraltete Revision (`412`) geprüft wurden. | Read-only Phase-0-Vorabprüfung `PreflightMediaPublish` ([transactions.go](../../apps/api/internal/database/transactions.go)) vor `MultipartReader()` ergänzt; bewahrt idempotentes `Operation-Id`-Replay. Verifiziert in `TestMediaSecurityIsolationPermissionsAndValidation` (Viewer/Outsider/Stale-Rev mit SVG-Body erhalten sofort `403`/`404`/`412`, Spool bleibt `0 B`). |
| **F-02** | **Hoch** | Unveränderlichkeit / S3 `head_guard` | `head_guard` in [s3.go](../../apps/api/internal/storage/s3.go) führte `HeadObject` + `PutObject` ohne jede Synchronisation aus (selbst prozessinternes TOCTOU-Race bei parallelem `Put` auf denselben Schlüssel) und bot gegen externe Schreiber keine atomare S3-Garantie; [storage-architecture.md](../storage-architecture.md) behauptete fälschlich vollständige Garage-/Cloud-S3-Kompatibilität ohne Live-Test. | (1) Prozesslokales Per-Key-Lock (`keyLocker`) für `head_guard` ergänzt (`TestS3AdapterAuditRegressionFixes`: 6 parallele Puts → exakt 1 Gewinner, 5 `ErrAlreadyExists`). (2) `head_guard` im Code, CLI-Flag, Startup-Warnlog (`slog.Warn` in [storage_guard.go](../../apps/api/internal/app/storage_guard.go)) und Dokumentation ausdrücklich als **experimentell / nicht für den produktiven Einsatz freigegeben** gekennzeichnet (produktiv ausschließlich serverseitiges `If-None-Match: "*"` via `auto`/`strict`). (3) Garage-/Cloud-S3-Aussagen in [storage-architecture.md](../storage-architecture.md) auf den tatsächlichen Prüfumfang korrigiert. |
| **F-03** | **Hoch** | Datenkonsistenz / `file_journal` Recovery | `Service.Recover` ([service.go](../../apps/api/internal/media/service.go)) behandelte übersprungene Journal-Einträge (aktiver Backup-/Upload-Lease) als `progressed = true` → **Endlos-CPU-Schleife** ab ≥ 100 ge-leasten Einträgen sowie **Verhungern** von Einträgen ab Position 101 wegen fehlender Cursor-Pagination in `ListPendingFileJournal` ([media.sql](../../apps/api/internal/database/queries/media.sql)). | `ListPendingFileJournal` auf Keyset-Cursor `(created_at, id)` umgestellt (`sqlc` regeneriert); `processEntry` liefert `(progressed bool, err error)` und `Recover` iteriert deterministisch über alle Seiten ohne Endlosschleife. Verifiziert in `TestRecoverPaginationWithOverBatchSizeLeaseProtectedEntries` (105 ge-leaste Einträge + 1 ungeschützter Eintrag #106). |
| **F-04** | **Mittel** | HTTP-Streaming / Upload-Timeout | `UploadMedia` setzte nur `SetReadDeadline(5m)`, nicht aber `SetWriteDeadline(5m)`; bei Uploads > 45 s (Spool + langsamer S3-Transfer) schnitt `http.Server.WriteTimeout` (`45s`) die `201`-Antwort ab. | In `UploadMedia` sowohl `SetReadDeadline` als auch `SetWriteDeadline` auf `mediaStreamTimeout` (`5m`) gesetzt. |
| **F-05** | **Mittel** | S3 Range-Korrektheit | `S3Adapter.OpenRange` ([s3.go](../../apps/api/internal/storage/s3.go)) akzeptierte `200 OK` ohne `Content-Range` auch bei `rng.Start > 0` oder partiellem `rng.End` und hätte Bytes ab Offset 0 unter falschem `Content-Range` geliefert. | Lehnt leeres `Content-Range` bei Teilbereichsanfragen strikt mit `ErrTransient` ab und schließt den Stream. Verifiziert in `TestS3AdapterAuditRegressionFixes`. |
| **F-06** | **Mittel** | S3 `ListPrefix`-Pagination | `S3Adapter.ListPrefix` ([s3.go](../../apps/api/internal/storage/s3.go)) setzte `Truncated = false`, wenn eine abgeschnittene Seite ausschließlich übersprungene Schlüssel (z. B. S3-Verzeichnismarker `media/<proj>/`) enthielt, wodurch nachfolgende gültige Schlüssel abgeschnitten wurden. | Interne Fortsetzung über `NextContinuationToken` ergänzt, solange `IsTruncated && len(objects) == 0`. Verifiziert in `TestS3AdapterAuditRegressionFixes`. |
| **F-07** | **Mittel** | Fehlerklassifikation / Sicherheit | `writeOperationError` ([problem.go](../../apps/api/internal/httpapi/problem.go)) bildete `storage.ErrPermission` auf `500 internal_error` statt auf `503 temporarily_unavailable` ab (Widerspruch zu `storage-architecture.md §2.4`). | `storage.ErrPermission` auf redigiertes `503 temporarily_unavailable` abgebildet (ohne Credential-/SDK-Details). Verifiziert in `TestMediaSecurityIsolationPermissionsAndValidation`. |
| **F-08** | **Mittel** | Storage-Konfiguration / SSRF & Guard | (a) `isLocalOrInternalHost` ließ `ip.IsLinkLocalUnicast()` (`169.254.169.254`) über `http://` zu; (b) `TargetFingerprint` normalisierte keinen abschließenden `/` und ignorierte `Region`; (c) fehlende `storage-identity.json` mit offenen Journal-Einträgen war nur für `s3`, nicht für `local` gesperrt; (d) Stichprobe prüfte nur 1 Objekt. | (a) Link-Local entfernt (`TestS3ConfigValidationAndSecurity`); (b) Endpunkt-Slash normalisiert & `Region` in Fingerprint integriert; (c) `CountOpenFileJournal` getrennt geprüft und für **beide** Backends abgesichert; (d) `SampleAvailableMediaKeys` prüft bis zu 5 älteste/neueste Schlüssel + Grenzen dokumentiert. Verifiziert in [storage_guard_test.go](../../apps/api/internal/app/storage_guard_test.go). |
| **F-09** | **Niedrig** | Doku-/Code-Konsistenz | `DefaultS3RequestTimeout` im Code ist `30s`, während Dokumentation `15s` nannte. | [storage-architecture.md](../storage-architecture.md) und [stage-4.8.4-operations.md](stage-4.8.4-operations.md) auf den tatsächlichen Wert `30s` abgeglichen. |

**Bewertung offener kritischer/hoher Befunde:** **0 offene kritische oder hohe Befunde.** Alle neun Befunde (`F-01`–`F-09`) sind im Code bzw. in der Dokumentation behoben und durch automatisierte Regressionstests nachgewiesen. Zusätzlich wurde die Konkurrenz zwischen laufendem Upload und Projektlöschung durch `TestProjectDeletionDuringConcurrentUpload` explizit verifiziert (0 Waisen, 0 offene Journalzeilen, Nachbarprojekt unversehrt).

---

## 3. Bewertung der Unveränderlichkeit (S3-Schreibmodi)

| Modus | Technisches Verhalten | Tatsächliche Garantie | Produktivstatus |
| --- | --- | --- | :---: |
| **`auto`** *(Standard)* / **`strict`** | Sendet `If-None-Match: "*"` bei jedem `Put(..., IfNotExists: true)`; mappt `412 PreconditionFailed` auf `storage.ErrAlreadyExists`. | **Atomare serverseitige Absicherung** auf S3-Anbietern, die `If-None-Match: "*"` korrekt erzwingen (live verifiziert auf **SeaweedFS `4.60`** inkl. 6-Goroutinen-Race). Hinweis: Ein Anbieter, der `If-None-Match` still ignoriert, wird allein durch diesen Header nicht gestoppt — daher ist ein kompatibler Zielanbieter Voraussetzung. | **Freigegeben** (für verifizierte `If-None-Match`-Provider) |
| **`head_guard`** | Prozesslokales Per-Key-Lock (`keyLocker`) + `HeadObject`-Prüfung vor `PutObject` (ohne `If-None-Match`). | Schützt innerhalb einer einzelnen Radix-Instanz vor lokalen Races, bietet aber **keine atomare serverseitige Absicherung** gegen externe Schreiber, zweite Instanzen oder zeitüberschrittene Parallel-Puts (TOCTOU zwischen `HeadObject` und `PutObject`). | **Nicht für den produktiven Einsatz freigegeben** (experimentell; nur Einzelinstanz + exklusiver Bucket/Präfix; Startup loggt Warnung) |
| **`off`** | Ungeprüftes Überschreiben. | **Konfigurationsfehler (`storage.ErrInvalidKey`) — strikt abgelehnt.** | **Verboten** |

---

## 4. Gesamttestergebnisse für LocalFS und S3 (Etappe 4.8.5)

Geprüftes CGO-freies Release-Binary: `bin/radix` (`go1.26.12`, `radix_release`, `-trimpath`, `CGO_ENABLED=0`, `31 MiB`, SHA-256 `ca5623161deee8b8b13c25c785a7debe5e1bc5b4173e3bc26cfec00de612dd1a`).

| Prüfbereich | Ausgeführter Befehl / Ziel | Ergebnis |
| --- | --- | --- |
| **Gemeinsame Storage-Vertragssuite (`LocalFS` & Live-`SeaweedFS 4.60`)** | `CGO_ENABLED=0 go -C apps/api test -count=1 -v ./internal/storage ./internal/media -run 'TestLocalFS\|TestS3\|TestMediaS3Live\|TestRecoverPagination\|TestProjectDeletionDuringConcurrentUpload'` gegen `radix-seaweedfs-485-seaweedfs-1` (`127.0.0.1:18335`) | **Bestanden** (`storage` `2,003 s`, `media` `1,378 s`): identische `contracttest.Run`-Suite 100 % grün auf LocalFS (`0,11 s`) und SeaweedFS (`1,13 s`), plus Auth/Bucket/Pagination/Präfixlöschung/`head_guard`, F-02/F-03/F-05/F-06-Regressionen, Projektlöschung während laufendem Upload, echter TCP-Drop nach SeaweedFS-Commit und 3× `SIGKILL`-Prozessabstürze gegen SeaweedFS. |
| **Durchgängiger 17-Schritte-Genealogie-Release-Workflow (`LocalFS` & `SeaweedFS`)** | `RADIX_RELEASE_BINARY="$PWD/bin/radix" ... CGO_ENABLED=0 go -C apps/api test -count=1 -v ./cmd/radix -run TestStage485EndToEndGenealogicalAcceptance` | **Bestanden** (`LocalFS` `0,31 s`, `SeaweedFS_S3` `3,01 s`): alle 17 Schritte am realen Binary inkl. 3 Generationen, Familien, Ereignissen, Quelle + 2 Fundstellen, 5-Seiten-PDF + getrennten PDF-Seitenbereichen (`1–2`, `4–5`), widersprüchlichen Geburtsdaten + Belegen + Präferenz, Forschungsnotiz, primärer Porträtwahl, `200`/`206`/`HEAD`/`416`, Radix-Neustart, SeaweedFS-Container-Neustart (`docker restart`), Persistenz/SHA-256, Replay (`201`/`409`), Löschschutz (`409`), Berechtigungen (`401`/`404`), Projektlöschung (`204`), Erhalt von Projekt 2, `integrity_check = ok`, `foreign_key_check = 0`, `0` offene Journalzeilen. |
| **Vollständige Go-Suite (`CGO_ENABLED=0` & Live-S3)** | `RADIX_RELEASE_BINARY="$PWD/bin/radix" ... CGO_ENABLED=0 go -C apps/api test -p 1 -count=1 ./...` | **Bestanden (`41 s`):** `cmd/radix` (`22,55 s`), `internal/app` (`0,53 s`), `internal/database` (`3,17 s`), `internal/histdate` (`0,31 s`), `internal/httpapi` (`5,00 s`), `internal/media` (`2,57 s`), `internal/storage` (`0,69 s`). |
| **Go Race Detector (`-race` mit Live-S3)** | `RADIX_RELEASE_BINARY="$PWD/bin/radix" ... CGO_ENABLED=1 go -C apps/api test -race -p 1 -count=1 ./...` | **Bestanden (`5 m 27 s`):** `cmd/radix` (`23,86 s`), `internal/app` (`3,23 s`), `internal/database` (`93,58 s`), `internal/histdate` (`1,40 s`), `internal/httpapi` (`154,07 s`), `internal/media` (`27,48 s`), `internal/storage` (`2,08 s`) — **0 Data Races**. |
| **Go Vet, Modulprüfung & Codegenerierung** | `go -C apps/api vet ./...`, `go -C apps/api vet -tags=radix_release ./...`, `go -C apps/api mod verify`, `./scripts/sqlc.sh compile && generate` (Idempotenzprüfung), `go -C apps/api generate ./internal/httpapi`, `npm --prefix apps/web run api:check` | **Bestanden:** `0` Vet-Befunde, `all modules verified`, `sqlc` byte-identisch reproduzierbar, Go- und TypeScript-OpenAPI-Verträge (`1.1.0` & Legacy `0.4.1`) byte-identisch. |
| **GEDCOM-Suite inkl. nachgeholtem unabhängigem Validator** | `python3 tests/gedcom/binary_fixtures.py`, `python3 tests/gedcom/check_fixtures.py`, `node tests/gedcom/independent_validator.cjs /tmp/radix-gedcom-validation`, `go test tests/gedcom/stream_test.go`, `go test tests/storage/probe_test.go` | **Bestanden:** 8 Binärartefakte, 30 Text-Fixtures, GEDZIP-CRC, Julianisch/Gregorianisch, SQLite-Probe, **`@domorium/validator 2.4.0` (12/12 Standarddateien ohne Diagnosen; 2 kodierungsabhängige über Python geprüft)**, 50k-Stream-Probe (`0,324 s`), Storage-Probe (`0,448 s`). |
| **Frontend Lint, Typecheck, Vitest & Produktions-Build** | `cd apps/web && npm run lint && npm run typecheck && npm run api:check && npm run test && npm run build` | **Bestanden:** 0 ESLint-/TS-Fehler, **28/28** Vitest-Tests in 9 Dateien, Vite-Produktions-Build grün (bekannter unveränderter Hinweis `use no memo` aus `react-compiler-runtime`). |
| **Browser-Tests (Release, Produktion, Mock)** | Playwright (`PLAYWRIGHT_BROWSERS_PATH=/tmp/radix-playwright`, `--retries=0`, natives Chromium auf macOS arm64) | **Bestanden:** **3/3 Release** (`3,2 s` gegen das neue `bin/radix`), **1/1 Produktion** (`5,9 s`), **54/54 Mock** (`1,5 min`, 1440/1280/390, Hell/Dunkel/System + `axe-core`). |
| **`govulncheck` (aktuelle offizielle Datenbank)** | Frischer Abruf von `https://vuln.go.dev/vulndb.zip` (2. Januar 2027, Stand `2026-12-16T21:59:06Z`, SHA-256 `2a891a18...`): `-test ./...`, `-tags radix_release -test ./...`, `-mode binary bin/radix` | **Bestanden:** **`No vulnerabilities found`** (0 CVEs über alle 43 gescannten Module und die Go-`1.26.12`-Standardbibliothek). |
| **CGO-freie Cross-Compilation (6 Zielplattformen)** | `CGO_ENABLED=0 GOOS=<os> GOARCH=<arch> go -C apps/api build -trimpath -tags=radix_release` | **Bestanden (Kompiliernachweis, keine nativen Laufzeittests!):** `darwin/arm64` (`31M`), `darwin/amd64` (`33M`), `linux/amd64` (`32M`, ELF statically linked), `linux/arm64` (`30M`, ELF statically linked), `windows/amd64` (`33M`, PE32+), `windows/arm64` (`30M`, PE32+). |

**Beobachtetes Betriebsverhalten (SeaweedFS `4.60` `weed mini`):** Nach einem `docker restart` meldet SeaweedFS `/readyz` und `HeadBucket` bereits nach ~1 s bereit, während die interne Volume-Zuweisung (`assign volume`) für erste `PutObject`-Schreibvorgänge bis zu ~10 s Aufwärmzeit benötigen kann. Die regulären Radix-S3-Timeouts (`30s` Request / `5m` Transfer) fangen dies ab; in den beiden Release-S3-Neustarttests wurden die Test-HTTP-Client-Timeouts entsprechend auf `25s` angepasst und im Gesamtlauf ohne Fehler verifiziert. Der isolierte Test-Container `radix-seaweedfs-485` samt Volume wurde nach Testabschluss vollständig entfernt.

---

## 5. Bekannte Plattform- und Kompatibilitätsgrenzen

- **Natives Betriebssystem:** Alle Laufzeit-, Crash-, SQLite-, SeaweedFS- und Browser-Tests wurden nativ auf **macOS arm64** (Chromium) ausgeführt.
- **Cross-Compilation ≠ nativer Laufzeittest:** Die erfolgreiche CGO-freie Cross-Compilation für `linux/amd64`, `linux/arm64`, `windows/amd64`, `windows/arm64` und `darwin/amd64` belegt saubere Build-Tags (inkl. `localfs_windows.go` und `storage_windows.go`), ersetzt aber **keine** nativen Laufzeittests auf Linux oder Windows (insbesondere NTFS-ACLs, Windows-Sharing-Violations und native Desktop-Browser-Starts).
- **S3-Anbieterabdeckung:** Live getestet wurde ausschließlich **SeaweedFS `4.60`** auf lokalem Docker Desktop (Loopback). **Garage** und **externe Cloud-S3-Anbieter** (AWS S3, Hetzner, Cloudflare R2, Backblaze B2, Scaleway) wurden **nicht** live getestet und gelten erst nach jeweils eigener Live-Abnahme als verifiziert.
- **Browser-Engines:** Playwright lief nativ in **Chromium**; Firefox und WebKit bleiben spätere Abnahmepunkte.

---

## 6. Offene Risiken und zurückgestellte Funktionen

- **Zurückgestellte Funktionen (bewusst außerhalb 4.8):**
  - `A-05`: Produktive Dateiaustausch-API (`replaceMedia` / `supersedesMediaId`-Upload-Endpunkt)
  - `storage verify` & `storage migrate` CLI-Kommandos (Bestands-/Prüfsummenprüfung und produktive Migration Lokal ↔ S3 ↔ S3)
  - Natives Backup/Restore-CLI inkl. Archivformat und Manifest (Delete-Lease-Grundlage ist im `LeaseManager` vorhanden)
  - Abgeleitete Artefakte (`derived/` Thumbnails, Preview-Konvertierung für TIFF, OCR)
  - Frontend-Anbindung an `/api/v1`, PDF.js-Integration und CSP-Anpassung `worker-src 'self'` (Etappe 5)
- **Verbleibende bekannte Risiken (niedrig/mittel, akzeptiert für Übergang zu 4.10 / 5):**
  - Die Start-Stichprobenprüfung (`SampleAvailableMediaKeys`, bis zu 5 Objekte) schützt vor versehentlicher Bindung an einen leeren/falschen Speicher, erkennt aber keinen selektiven Datenverlust einzelner nicht gesampelter Dateien (dafür ist später `storage verify` vorgesehen).
  - PDF-Seitenzahlen verschlüsselter oder rein objektstromkomprimierter PDFs bleiben serverseitig `NULL` (bewusst konservativ; PDF.js bestimmt die exakte Seitenzahl im Browser).

---

## 7. Vollständige Dateiliste (Etappe 4.8.5)

### Erstellt

- [apps/api/internal/app/storage_guard_test.go](../../apps/api/internal/app/storage_guard_test.go)
- [apps/api/cmd/radix/acceptance_workflow_test.go](../../apps/api/cmd/radix/acceptance_workflow_test.go)
- [docs/media-frontend-handover.md](../media-frontend-handover.md)
- [docs/audit/stage-4.8.5-acceptance.md](stage-4.8.5-acceptance.md)

### Geändert

- [apps/api/internal/database/queries/media.sql](../../apps/api/internal/database/queries/media.sql)
- [apps/api/internal/database/schemagen/media.sql.go](../../apps/api/internal/database/schemagen/media.sql.go)
- [apps/api/internal/database/transactions.go](../../apps/api/internal/database/transactions.go)
- [apps/api/internal/storage/s3.go](../../apps/api/internal/storage/s3.go)
- [apps/api/internal/storage/s3_test.go](../../apps/api/internal/storage/s3_test.go)
- [apps/api/internal/media/service.go](../../apps/api/internal/media/service.go)
- [apps/api/internal/media/media_test.go](../../apps/api/internal/media/media_test.go)
- [apps/api/internal/app/app.go](../../apps/api/internal/app/app.go)
- [apps/api/internal/app/config.go](../../apps/api/internal/app/config.go)
- [apps/api/internal/app/storage_guard.go](../../apps/api/internal/app/storage_guard.go)
- [apps/api/internal/httpapi/media_handlers.go](../../apps/api/internal/httpapi/media_handlers.go)
- [apps/api/internal/httpapi/problem.go](../../apps/api/internal/httpapi/problem.go)
- [apps/api/internal/httpapi/media_workflow_test.go](../../apps/api/internal/httpapi/media_workflow_test.go)
- [apps/api/cmd/radix/s3_workflow_test.go](../../apps/api/cmd/radix/s3_workflow_test.go)
- [docs/storage-architecture.md](../storage-architecture.md)
- [docs/rest-api-persistence.md](../rest-api-persistence.md)
- [docs/audit/stage-4.8-plan.md](stage-4.8-plan.md)
- [docs/audit/stage-4.8.4-operations.md](stage-4.8.4-operations.md)
- [docs/audit/verification-report.md](verification-report.md)
- [docs/development-log.md](../development-log.md)
- [README.md](../../README.md)

---

## 8. Empfehlung und konkrete Übergabepunkte

### Gesamtempfehlung: **GO**

Alle freigegebenen Anforderungen aus den Etappen 4.8.1 bis 4.8.4 sind vollständig umgesetzt, unabhängig geprüft und durch reale End-to-End-, Absturz-, Sicherheits-, Race-, Browser- und Schwachstellentests auf beiden Storage-Backends (`LocalFSAdapter` und `S3Adapter` mit Live-SeaweedFS `4.60`) ohne offene kritische oder hohe Befunde bestätigt.

### Übergabepunkte für Etappe 4.10 (Stammbaum-Graph, Globale Suche & Backend-Gesamtintegration)

1. Alle 91 produktiven Fachoperationen (inkl. Personen, Familien, Ereignisse, Orte, Quellen/Belege, Notizen und Medien mit `PersonSummary.portraitMediaId`) stehen auf Schema 7 und OpenAPI `1.1.0` bereit.
2. `getGraph` und `searchProject` können direkt auf `PersonPortraitPage` (bevorzugt `is_primary DESC, m.id ASC`) und die bestehenden Suchindizes aufsetzen, ohne Änderungen an Storage oder `file_journal`.
3. Die bestehende `cmd/radix`-Release-Testbasis (`acceptance_workflow_test.go`, `s3_workflow_test.go`) lässt sich in 4.10 um Graph- und Such-Endpunkte sowie alle 47 `workflows.json`-Beispiele gegen echte Handler erweitern.

### Übergabepunkte für Etappe 5 (Frontend-Anbindung an reales Backend)

1. Verbindliche technische Medien-Übergabe: [docs/media-frontend-handover.md](../media-frontend-handover.md) (Upload/Download, PDF-Range-Vertrag, `pageStart`/`pageEnd`, Limits, RFC-9457-Fehlercodes, Porträts, Verhalten fehlender Medien, PDF.js-Einstellungen, Abgrenzung Original/Vorschau/Transkription).
2. Die reguläre Mock-Oberfläche (`openapi/legacy/prototype-0.4.1.yaml`, MSW) blieb unverändert funktionsfähig (54/54 Mock-Browsertests grün).
3. Für PDF.js in Etappe 5 ist `worker-src 'self'` gezielt in [apps/api/internal/httpapi/local.go](../../apps/api/internal/httpapi/local.go) freizuschalten (mit lokal gebündeltem Same-Origin-Worker, `enableScripting: false`, `isEvalSupported: false`, `disableAutoFetch: true`).
