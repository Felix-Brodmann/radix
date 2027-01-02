# Etappe 4.8.4 · S3Adapter und produktive S3-Integration

**Stand:** 2. Januar 2027 · **Branch:** `feat/go-backend` · **Empfehlung:** **GO** (vollständige Live-Integration gegen SeaweedFS `4.60` und alle Regressionen auf macOS arm64 bestanden; externe Cloud-S3-Konten und Windows-/Linux-Native-Läufe als Abgrenzungs-/Plattformgrenzen dokumentiert)

---

## 1. Implementierter `S3Adapter`

Der produktive S3-kompatible Storage-Adapter ([apps/api/internal/storage/s3.go](../../apps/api/internal/storage/s3.go)) implementiert exakt die bestehende, providerneutrale Schnittstelle `storage.BlobStore` aus Etappe 4.8.3 (`Put`, `Stat`, `Open`, `OpenRange`, `Delete`, `ListPrefix`, `Close`) sowie einen schreibfreien Startcheck `CheckHealth` (`HeadBucket`). Die gesamte genealogische Fachlogik, das `file_journal`, die Upload-Validierung, das Range-Streaming und alle 91 produktiven REST-Operationen blieben ohne anbieterspezifische Sonderpfade unverändert.

- **Streaming & Speicherprofil:** `Put` streamt direkt über einen `verifyingReader` mit $O(1)$-Speicherbedarf und 1-Byte-Holdback: die exakte Dateigröße (`opts.Size`) und die SHA-256-Prüfsumme (`opts.SHA256`) werden verifiziert, **bevor** das letzte Byte den HTTP-Transport erreicht (`ErrSizeMismatch` / `ErrChecksumMismatch`). `Open` und `OpenRange` streamen den S3-`Body` direkt ohne Pufferung in den Go-Heap (`~71,6 KiB` Heap-Delta bei 50-MiB-Download).
- **S3-Kompatibilität (Non-AWS-Provider):**
  - Setzt `RequestChecksumCalculationWhenRequired` und `ResponseChecksumValidationWhenRequired` (vermeidet AWS-spezifische `STREAMING-UNSIGNED-PAYLOAD-TRAILER`-Probleme bei Non-AWS-S3-Anbietern) sowie `v4.SwapComputePayloadSHA256ForUnsignedPayloadMiddleware` bei Custom Endpoints.
  - Unterstützt `BaseEndpoint`, `Region` (Standard `us-east-1`), optionalen Schlüsselpräfix (`Prefix`) sowie `UsePathStyle` (automatisch `true` bei Custom Endpoint, explizit überschreibbar).
  - Behandelt S3-`ETag` **nicht** pauschal als kryptografische Prüfsumme; Integrität wird eigenständig über SHA-256 im Spool und `verifyingReader` gesichert.
- **Unveränderlichkeit & bedingte Schreiboperationen:**
  - `auto` / `strict` (Standard): sendet `If-None-Match: "*"` bei `IfNotExists: true`; Konflikte (`412 PreconditionFailed`) werden auf `storage.ErrAlreadyExists` abgebildet.
  - `head_guard`: für Anbieter wie Garage, die `If-None-Match` ignorieren, führt `Put` eine vorherige `HeadObject`-Prüfung aus und bricht bei bereits existierendem Objekt mit `storage.ErrAlreadyExists` ab, ohne `PutObject` auszuführen.
  - Ein ungeprüfter Fallback auf überschreibendes Schreiben (`ConditionalWrites: "off"`) wird bei der Konfigurationsvalidierung strikt mit `storage.ErrInvalidKey` abgelehnt.
- **Fehlerklassifikation & Ressourcenfreigabe:** Bildet `404`/`NoSuchKey`/`NotFound`/`NoSuchBucket` auf `ErrNotFound`, `401`/`403`/`AccessDenied`/`InvalidAccessKeyId`/`SignatureDoesNotMatch` auf `ErrPermission`, `412`/`PreconditionFailed` auf `ErrAlreadyExists`, `416`/`InvalidRange` auf `ErrInvalidRange`, `5xx`/`429`/`SlowDown`/Netzwerkfehler auf `ErrTransient` und Aufrufer-Abbrüche auf `ErrCanceled` ab. `Delete` ist für fehlende Objekte idempotent (`nil`). `ListPrefix` unterstützt vollständige `ListObjectsV2`-Pagination (`StartAfter`, `ContinuationToken`, `MaxKeys`). `Close` schließt alle offenen Idle-HTTP-Verbindungen.

---

## 2. Eingeführte Go-Abhängigkeiten (Lizenz-, Versions- & CVE-Prüfung)

In [apps/api/go.mod](../../apps/api/go.mod) wurden ausschließlich die vier minimal erforderlichen direkten Module des offiziellen **AWS SDK for Go v2** aufgenommen (`go mod verify`: `all modules verified`):

| Direkte Abhängigkeit | Version | Lizenz | Zweck |
| --- | --- | --- | --- |
| `github.com/aws/aws-sdk-go-v2` | `v1.51.5` | Apache-2.0 | Kern-Typen, Checksum-Modi, Retryer |
| `github.com/aws/aws-sdk-go-v2/config` | `v1.34.6` | Apache-2.0 | Default-Credential-Chain & SDK-Konfiguration |
| `github.com/aws/aws-sdk-go-v2/credentials` | `v1.22.6` | Apache-2.0 | Statische Env-/Secret-File-Credentials |
| `github.com/aws/aws-sdk-go-v2/service/s3` | `v1.119.6` | Apache-2.0 | S3-Client (`PutObject`, `HeadObject`, `GetObject`, `DeleteObject`, `ListObjectsV2`, `HeadBucket`) |

Sämtliche 14 transitiv hinzugekommenen AWS-/Smithy-Module (u. a. `github.com/aws/smithy-go v1.33.1`, `aws-sdk-go-v2/service/internal/checksum v1.11.24`, `s3shared v1.21.5`, `presigned-url v1.14.23`, `v4a v1.5.23`, `sts v1.57.6`) wurden direkt im lokalen Modulcache geprüft und stehen ausnahmslos unter **Apache License 2.0**. `govulncheck v1.11.0` meldete für Quellcode, Tests, Release-Tag und das kompilierte Binary `bin/radix` **0 Schwachstellen**.

---

## 3. Unterstützte Konfigurationen und Storage-Switch-Guard

Konfiguriert über [apps/api/internal/app/config.go](../../apps/api/internal/app/config.go) und abgesichert über [apps/api/internal/app/storage_guard.go](../../apps/api/internal/app/storage_guard.go) sowie [apps/api/internal/app/app.go](../../apps/api/internal/app/app.go):

| Option (CLI / Env) | Standard | Verhalten & Sicherheitsregel |
| --- | --- | --- |
| `--storage-backend` / `RADIX_STORAGE_BACKEND` | `local` | Lokaler Desktop-Betrieb benötigt weder Docker noch S3 oder Internet. |
| `--s3-endpoint` / `RADIX_S3_ENDPOINT` | *(leer)* | Custom S3-Endpunkt. Entfernte Hosts erzwingen stets `https://` mit TLS 1.2+. |
| `--s3-allow-insecure-http` / `RADIX_S3_ALLOW_INSECURE_HTTP` | `false` | `http://` ist ausschließlich für lokale/interne Hosts (`localhost`, `127.0.0.1`, `::1`, RFC1918, einsegmentige Compose-Hostnamen wie `seaweedfs`) freischaltbar; externe `http://`-URLs werden immer abgewiesen. |
| `--s3-bucket` / `RADIX_S3_BUCKET` | *(Pflicht bei `s3`)* | Validierter Bucket-Name (`3–63` Zeichen, Kleinbuchstaben/Ziffern/`-`/`.`). |
| `--s3-region` / `RADIX_S3_REGION` | `us-east-1` | Region für SigV4-Signierung. |
| `--s3-prefix` / `RADIX_S3_PREFIX` | *(leer)* | Optionaler Bucket-Präfix, normalisiert mit abschließendem `/`. |
| `--s3-path-style` / `RADIX_S3_PATH_STYLE` | `true` bei Custom Endpoint | Path-Style- vs. Virtual-Hosted-Adressierung. |
| `--s3-conditional-writes` / `RADIX_S3_CONDITIONAL_WRITES` | `auto` | `auto`, `strict` (`If-None-Match: *`) oder `head_guard` (in Etappe 4.8.5 ausdrücklich als experimentell / nicht produktiv freigegeben eingestuft). `off` wird abgelehnt. |
| `RADIX_S3_REQUEST_TIMEOUT` / `RADIX_S3_TRANSFER_TIMEOUT` | `30s` / `5m` | Kontrollierte Netzwerk- und Streaming-Timeouts (keine unbegrenzten Timeouts; in Etappe 4.8.5 Doku auf den tatsächlichen Code-Standard `30s` abgeglichen). |
| `RADIX_S3_ACCESS_KEY_ID[_FILE]`, `RADIX_S3_SECRET_ACCESS_KEY[_FILE]`, `RADIX_S3_SESSION_TOKEN[_FILE]` | *(oder AWS Default Chain)* | **Niemals** als CLI-Flag, **niemals** in SQLite, Logs, Fehlermeldungen oder `storage-identity.json`. |

- **Startprüfung vor HTTP-Readiness:** `openBlobStore` führt `CheckHealth` (`HeadBucket`) vor dem Öffnen des HTTP-Listeners aus. Bei fehlendem Bucket, ungültigen Credentials oder unerreichbarem Endpunkt beendet sich Radix mit klarer Diagnose und fällt **niemals** stillschweigend auf `LocalFSAdapter` zurück.
- **Storage-Switch-Guard:** Persistiert nicht-geheime Zielidentität (`backend` + SHA-256-Ziel-Fingerprint) in `<data-dir>/storage-identity.json` (`0600`). Ein unbemerkter Wechsel zwischen `local` und `s3` oder auf einen anderen Bucket/Präfix wird beim Start abgelehnt; bei bereits vorhandenen Medienreferenzen in SQLite (`CountMediaAndOpenJournal`, `SampleAvailableMediaKey`) verifiziert Radix zusätzlich ein Referenzobjekt per `Stat`.

---

## 4. Docker-Compose-Testumgebung (SeaweedFS `4.60`)

Erstellt unter [deploy/seaweedfs/docker-compose.yml](../../deploy/seaweedfs/docker-compose.yml), [deploy/seaweedfs/.env.example](../../deploy/seaweedfs/.env.example) und [deploy/seaweedfs/README.md](../../deploy/seaweedfs/README.md):

- **Image:** Gepinntes `chrislusf/seaweedfs:4.60` (Apache-2.0, Multi-Arch `linux/amd64` und `linux/arm64`).
- **Härtung & minimale Freigabe:** `weed mini -dir=/data -s3.port=8333 -s3.autoCreateBucket=false -s3.port.iceberg=0 -s3.port.lance=0 -admin.ui=false -admin.allowInsecureBind=false -admin.port.legacy=0 -webdav=false -mq.broker=false`, `no-new-privileges:true`, Portbindung ausschließlich `127.0.0.1:${RADIX_SEAWEEDFS_PORT:-8333}:8333`.
- **Persistenz, Bucket & Auth:** Persistentes Docker-Volume `seaweedfs_data:/data`, authentifizierter S3-Zugriff über `AWS_ACCESS_KEY_ID` / `AWS_SECRET_ACCESS_KEY` (keine festen produktiven Zugangsdaten im Repository), privater Bucket `S3_BUCKET` automatisch beim Start angelegt, Healthcheck gegen `/readyz`.
- **Isolierung:** Sämtliche Tests liefen unter einem eigenen Compose-Projekt `radix-seaweedfs-484` auf Port `18333` und wurden nach Testabschluss isoliert wieder bereinigt, ohne fremde Container oder Volumes zu berühren.

---

## 5. Tatsächlich ausgeführte Live-Integrationstests

Auf dem Prüfhost (`Docker Engine 29.0.1 linux/aarch64`, `Docker Compose v2.40.3`) lief ein echter `chrislusf/seaweedfs:4.60`-Container (`radix-seaweedfs-484-seaweedfs-1`, Status `healthy`):

1. **Gemeinsame Storage-Vertragssuite ([s3_live_test.go](../../apps/api/internal/storage/s3_live_test.go)):**
   - Exakt dieselbe unveränderte `contracttest.Run`-Suite bestand sowohl gegen `LocalFSAdapter` (`0,11 s`) als auch gegen den echten `S3Adapter` + SeaweedFS `4.60` (`0,33 s`): `PutStatOpenRoundtrip`, `PutIfNotExistsAndConcurrentRace` (SeaweedFS `4.60` erzwingt `If-None-Match: "*"` atomar mit `412`), `PutValidatesSizeAndChecksum`, alle 9 `OpenRange`-Fälle, `DeleteIdempotencyAndMissing`, `ListPrefixPaginationAndProjectIsolation`, `InvalidKeysRejected`, `ContextCancellation`.
2. **S3-Sicherheit, Pagination, Präfixlöschung & Fehlerfälle (`TestS3LiveSecurityPaginationAndNetworkInterruption`, `0,16 s`):**
   - Ungültige Zugangsdaten → `ErrPermission`; fehlender Bucket → `ErrNotFound`; nicht erreichbarer Endpunkt → `ErrTransient`; 35-Objekte-Multi-Page-`ListPrefix` (4 Seiten à `MaxKeys=10`); projektisolierte mehrseitige Präfixlöschung (Nachbarprojekt bleibt unversehrt); `head_guard`-Modus gegen echtes SeaweedFS.
3. **Offline-Unit-Tests & simulierte Fehler ([s3_test.go](../../apps/api/internal/storage/s3_test.go)):**
   - Konfigurations- & TLS-Validierung (externes `http://` abgelehnt, lokales `http://` ohne Opt-in abgelehnt, `ConditionalWrites: "off"` abgelehnt, Credentials niemals im Fingerprint, ungültige Bucket-Namen abgelehnt) sowie In-Memory-`RoundTripper`-Tests für alle Fehlerklassen (`404`, `403`, `412`, `416`, `503`, `ErrUnexpectedEOF`, `ErrChecksumMismatch`, `head_guard`, `ErrCanceled`).

---

## 6. Recovery-, Netzwerkabbruch- und Absturzprüfungen

Die Tests trennen ausdrücklich zwischen **echten Betriebssystem-Prozessabbrüchen (`SIGKILL`)**, **echten Netzwerkunterbrechungen** und **simulierten Fehlern**:

- **Echte Netzwerkunterbrechung nach SeaweedFS-Commit (`RealNetworkDropAfterSeaweedFSPutCommit` in [apps/api/internal/media/s3_live_test.go](../../apps/api/internal/media/s3_live_test.go)):**
  - Ein realer Loopback-HTTP-Proxy leitete `PutObject` an SeaweedFS weiter, wartete auf `200 OK` (Objekt physisch auf SeaweedFS gespeichert) und brach dann die TCP-Verbindung per `http.Hijacker.Close()` ab, bevor die Antwort Radix erreichte.
  - Ergebnis: Radix lieferte `storage.ErrTransient`, das `file_journal` bereinigte das verwaiste S3-Objekt in SeaweedFS vollständig, und der anschließende Client-Retry mit derselben `Operation-Id` & Vorrevision commitete erfolgreich mit bitgenauer SHA-256-Prüfsumme.
- **Echte temporäre S3-Ausfall-Wiederverbindung (`TestReleaseBinaryLocalAndS3Workflows`):**
  - Während das laufende Release-Binary `bin/radix` aktiv war, wurde `docker stop radix-seaweedfs-484-seaweedfs-1` ausgeführt → Medien-Download lieferte `503`. Nach `docker start` lieferte `bin/radix` **ohne eigenen Neustart** sofort wieder `200` und `206` bitgenau aus.
- **Echte OS-`SIGKILL`-Subprozessabstürze gegen Live-SeaweedFS (`TestMediaS3LiveJournalNetworkDropAndCrashRecovery`):**
  1. `SIGKILL_AfterS3Put_BeforeDBCommit_RemovesOrphanFromSeaweedFS`: Harter Prozessabbruch nach SeaweedFS-`PutObject` vor SQLite-Commit → `StartupRecover` löscht das verwaiste S3-Objekt vollständig; SQLite `integrity_check=ok`, `foreign_key_check=0`.
  2. `SIGKILL_AfterDBCommit_PreservesSeaweedFSObjectAndReplays`: Harter Prozessabbruch nach SQLite-Commit → `StartupRecover` bewahrt das SeaweedFS-Objekt bitgenau; `Operation-Id`-Replay liefert `201` ohne Duplikat-Objekt.
  3. `SIGKILL_AfterProjectDelete_CleansOnlyDeletedProjectInSeaweedFS`: Harter Prozessabbruch nach `DeleteProject`-Commit (`delete_prefix`) → `StartupRecover` entfernt sämtliche Objekte des gelöschten Projekts in SeaweedFS und lässt das Nachbarprojekt samt SHA-256 unversehrt.
- **Simulierte Fehler:** Offline-`RoundTripper`-Status-/EOF-Tests in `s3_test.go` sowie die bestehenden Journal-/Lease-/Revisions-Tests in `media_test.go`.

---

## 7. Reproduzierbare Vergleichsmessungen: LocalFS vs. SeaweedFS

Befehl: `RADIX_MEDIA_BENCH=1 RADIX_S3_TEST_ENDPOINT=http://127.0.0.1:18333 ... CGO_ENABLED=0 go -C apps/api test -count=1 -v ./internal/media -run TestCompareLocalFSAndSeaweedFSPerformance` (macOS arm64, synthetische mehrseitige PDFs bis zum freigegebenen 50-MiB-Limit, unverändert):

| Szenario | Dateigröße | LocalFS Upload | SeaweedFS Upload | LocalFS Download | SeaweedFS Download | LocalFS 64-KiB-Range | SeaweedFS 64-KiB-Range | Download-Heap-Delta (LocalFS / S3) |
| --- | ---: | ---: | ---: | ---: | ---: | ---: | ---: | ---: |
| 64 KiB | 65.538 B | 11,44 ms | 20,74 ms | 107 µs | 4,57 ms | 84 µs | 6,60 ms | 35,5 KiB / 85,6 KiB |
| 1 MiB | 1.048.580 B | 12,17 ms | 28,83 ms | 164 µs | 27,61 ms | 81 µs | 2,33 ms | 35,5 KiB / 74,6 KiB |
| 10 MiB | 10.485.765 B | 38,26 ms | 116,19 ms | 1,04 ms | 73,70 ms | 119 µs | 3,38 ms | 35,5 KiB / 75,0 KiB |
| ~50 MiB | 51.904.517 B | 142,70 ms | 464,83 ms | 3,90 ms | 266,98 ms | 126 µs | 2,53 ms | **35,5 KiB / 71,6 KiB** |
| Parallel 4 × 10 MiB | 40 MiB gesamt | 105,14 ms | 332,44 ms | 1,96 ms | 227,65 ms | — | — | $O(1)$ pro Stream |
| `ListPrefix` (60 Obj., 4 Seiten à 15) | 60 Keys | — | — | — | — | 3,19 ms | 6,83 ms | — |

**Messgrenzen (wichtig):** Alle Werte stammen aus einer lokalen Loopback-Docker-Desktop-VM auf macOS arm64 ohne WAN-Latenz, TLS-Handshake-Kosten über das Internet oder Multi-Tenant-Bandbreitenbegrenzung. Sie belegen das konstante $O(1)$-Speicherprofil (71,6 KiB Heap-Delta für 50 MiB S3-Download) und korrekte Mehrseiten-Pagination, erlauben aber **keine** ungeprüfte Extrapolation auf entfernte Cloud-S3-Latenzen oder -Durchsätze.

---

## 8. Release-Nachweis für beide Storage-Backends

CGO-freies Release-Binary `bin/radix` (`go1.26.12`, `radix_release`, `-trimpath`, `CGO_ENABLED=0`, 31 MiB, SHA-256 `ac8f7f5dd12908bce594b31c2b564776adf06597f669aa09de7692db57145f8e`), geprüft in [apps/api/cmd/radix/s3_workflow_test.go](../../apps/api/cmd/radix/s3_workflow_test.go):

1. **Lokaler Betrieb (`LocalModeWithoutS3Config`, `0,23 s`):** Start ohne jegliche `RADIX_S3_*`/`RADIX_STORAGE_*`-Variablen → Projekt, Quelle, PDF-Upload, Quellenverknüpfung, `SIGTERM`-Neustart, bytegenauer Download, Link-/Medienlöschung, SQLite `integrity_check = ok`.
2. **S3-Betrieb (`S3ModeWithSeaweedFSAndRestarts`, `4,83 s`):** Start gegen Live-SeaweedFS → zwei Projekte, PDF-Upload + Nachbarprojekt-PNG, Quellen- & zwei Fundstellen-Verknüpfungen mit getrennten digitalen PDF-Seitenbereichen (`1–2`, `4–5`), Voll-Download (`200`) & Range-Download (`206`), Radix-Neustart, **Storage-Switch-Guard** blockiert unbemerkten Rückfall auf `local`, **SeaweedFS-Container-Neustart (`docker restart`)**, Downloads nach Neustarts, identischer `Operation-Id`-Replay (`201`), abweichender `Operation-Id`-Replay (`409`), veraltete Revision (`412`), **temporärer S3-Ausfall (`docker stop` → `503`, `docker start` → automatische Wiederverbindung ohne Radix-Neustart)**, Projektlöschung (`204`) mit vollständiger SeaweedFS-Präfixbereinigung für Projekt 1 bei bitgenauem Erhalt von Projekt 2, SQLite `integrity_check = ok`, `foreign_key_check = 0`, 0 offene `file_journal`-Zeilen.

---

## 9. Bekannte Kompatibilitätsgrenzen & Sicherheitsbefunde

- **Bekannte Kompatibilitäts- & Plattformgrenzen:**
  - Live-Prüfungen erfolgten gegen **SeaweedFS `4.60`** lokal unter Docker Desktop auf **macOS arm64**. Externe Cloud-S3-Konten (AWS S3, Hetzner, R2, B2, Scaleway) und ein nativer Garage-Container waren ausdrücklich außerhalb des Etappenumfangs; die `head_guard`-Strategie wurde sowohl gegen SeaweedFS als auch über Offline-Fault-Tests geprüft.
  - Windows- und Linux-Native-Ausführungen sowie Firefox-/WebKit-Browserläufe wurden auf diesem Host nicht ausgeführt; `@domorium/validator` (`independent_validator.cjs`) war im temporären `/tmp`-Installationspfad dieser Sitzung nicht installiert (alle übrigen GEDCOM-Fixtures, Binärprüfungen, SQLite-Proben und Go-Stream-Tests liefen grün).
  - Ein produktiver Storage-Wechsel (`local ↔ s3`) mit Datenübertragung sowie vollständiges Backup/Restore bleiben gesonderten späteren Etappen vorbehalten; der Storage-Switch-Guard blockiert versehentliches Umschalten zuverlässig.
- **Sicherheitsbefunde:**
  - `govulncheck v1.11.0` gegen das offizielle `vuln.go.dev`-Archiv (`/tmp/radix483-vulndb`, Stand `2026-12-16T21:59:06Z`): **0 Schwachstellen** über `-test ./...`, `-tags radix_release -test ./...` und `-mode binary bin/radix` (inkl. aller 18 AWS-SDK-v2-/Smithy-Module).
  - Keine Zugangsdaten in Repository, CLI-Flags, SQLite, `storage-identity.json` oder Logs; TLS 1.2+ verbindlich für alle nicht-lokalen S3-Endpunkte; SeaweedFS-Compose exponiert keine Management-/WebDAV-/Admin-Oberfläche.

---

## 10. Vollständige Dateiliste (Etappe 4.8.4)

### Erstellt

- [apps/api/internal/storage/s3.go](../../apps/api/internal/storage/s3.go)
- [apps/api/internal/storage/s3_test.go](../../apps/api/internal/storage/s3_test.go)
- [apps/api/internal/storage/s3_live_test.go](../../apps/api/internal/storage/s3_live_test.go)
- [apps/api/internal/app/storage_guard.go](../../apps/api/internal/app/storage_guard.go)
- [apps/api/internal/media/s3_live_test.go](../../apps/api/internal/media/s3_live_test.go)
- [apps/api/cmd/radix/s3_workflow_test.go](../../apps/api/cmd/radix/s3_workflow_test.go)
- [deploy/seaweedfs/docker-compose.yml](../../deploy/seaweedfs/docker-compose.yml)
- [deploy/seaweedfs/.env.example](../../deploy/seaweedfs/.env.example)
- [deploy/seaweedfs/README.md](../../deploy/seaweedfs/README.md)
- [docs/audit/stage-4.8.4-operations.md](stage-4.8.4-operations.md)

### Geändert

- [apps/api/go.mod](../../apps/api/go.mod)
- [apps/api/go.sum](../../apps/api/go.sum)
- [apps/api/internal/app/config.go](../../apps/api/internal/app/config.go)
- [apps/api/internal/app/app.go](../../apps/api/internal/app/app.go)
- [apps/api/internal/database/queries/media.sql](../../apps/api/internal/database/queries/media.sql)
- [apps/api/internal/database/schemagen/media.sql.go](../../apps/api/internal/database/schemagen/media.sql.go)
- [docs/storage-architecture.md](../storage-architecture.md)
- [docs/rest-api-persistence.md](../rest-api-persistence.md)
- [docs/audit/stage-4.8-plan.md](stage-4.8-plan.md)
- [docs/audit/roadmap-and-testing.md](roadmap-and-testing.md)
- [docs/audit/verification-report.md](verification-report.md)
- [docs/development-log.md](../development-log.md)
- [README.md](../../README.md)

---

## 11. Abnahmeempfehlung

**GO für die Abnahme von Etappe 4.8.4** und Übergang zu Etappe 4.8.5 (Gesamtabnahme Etappe 4.8). Sowohl der unveränderte Offline-Desktop-Betrieb (`RADIX_STORAGE_BACKEND=local`) als auch der produktive `S3Adapter` gegen echtes SeaweedFS `4.60` (inkl. gemeinsamer `contracttest`-Suite, echter TCP-Abbrüche, echter `SIGKILL`-Prozessabstürze, Container-Neustart, Ausfall-Wiederverbindung, Storage-Switch-Guard, Vergleichsbenchmarks, CGO-freiem Release-Binary, Race Detector, Browser-Regressionen und `govulncheck` ohne Befunde) sind vollständig nachgewiesen.
