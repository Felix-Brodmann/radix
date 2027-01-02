# Technisches Prüfprotokoll · Etappen 3.5 bis 4.4

**Datum:** 29. Dezember 2026 · **Branch:** `feat/data-model` (Basiscommit `ca05cf0`, aktualisiert nach Korrekturpaket Etappe 4.0)
**Host-Umgebung:** macOS 26.6 (Build `25G5052e`, arm64) · Go `1.26.1 darwin/arm64` · Node.js `v24.10.0` · npm `11.6.0` · Python `3.10.4` (SQLite `3.51.0`) · Docker Engine `29.0.1` (8 CPUs, ~6 GiB RAM)

Die Abschnitte 0–3 dokumentieren die historischen Prüfläufe von Etappe 3.5 und 4.0. Der neue Toolchain- und Laufzeitstand folgt im Abschnitt [Etappe 4.1](#etappe-41--laufzeit-und-sicherheit).

---

## 0. Nachprüfung Etappe 4.0 (nach Migration `00002_audit_refinements.sql`, OpenAPI-Bereinigung & `sqlc`-Pinning)

| Prüfbereich | Ausgeführter Befehl / Umgebung | Laufzeit | Ergebnis | Konkreter Nachweis / Befund |
| --- | --- | ---: | --- | --- |
| **Gepinnte `sqlc`-Werkzeugkette** | `./scripts/sqlc.sh version`, `./scripts/sqlc.sh compile`, `./scripts/sqlc.sh generate` in `apps/api` (`sqlc v1.32.0`) | < 1 s | **Bestanden** | `v1.32.0` über `apps/api/scripts/sqlc.sh` (Versions- & SHA-256-Prüfung) verifiziert; 19 `sqlc`-Abfragen inkl. `ResolvePersonPortrait` & `FindAuditByOperationId` kompiliert; `SupersedesID sql.NullString` generiert. |
| **Go-Abhängigkeitsprüfung** | `go mod verify` (`GOMODCACHE=/tmp/radix-go-mod GOPROXY=off`) | < 1 s | **Bestanden** | `all modules verified`. |
| **Go-Codegen (Reproduzierbarkeit)** | `go generate ./internal/httpapi` + `cmp` gegen vorherige `contract.gen.go` (`oapi-codegen v2.9.0`) | 1,1 s | **Bestanden** | Byte-identisch; enthält `ProjectActivity`, `AuditEntry`, `ObjectKindPersonRedirect`, `ListPlaceHierarchies`, `CacheControlNoStore`, `Allow`, `Problem405`. |
| **Go Vet (ohne CGO)** | `CGO_ENABLED=0 go vet ./...` in `apps/api` | 0,4 s | **Bestanden** | 0 Befunde. |
| **SQLite-Migrationen, Integrität & Regressionen (Schema v2)** | `CGO_ENABLED=0 go test -count=1 -v ./internal/database` (`modernc.org/sqlite v1.64.0`, SQLite `3.54.1`, `goose v3.24.3`) | 1,2 s | **Bestanden** | `00001` → `00002` Up/Repeat-Up/Down-Guard (`PRAGMA foreign_keys=1` bleibt erhalten)/Empty-Down→Up; `PRAGMA integrity_check` = `ok`, `PRAGMA foreign_key_check` = leer; `TestStage40AuditRefinements` deckt F-01 (`supersedes_id`-FK/Selbstref/Zyklus/Löschschutz/Merge), F-04 (`audit_by_operation_id` global unique + `INSERT OR REPLACE`-Schutz + `EXPLAIN QUERY PLAN` + 4 verbleibende `questions`-Autoindizes), F-05 (`focus_person_id = NULL` + Projekt-CASCADE) und F-06 (`ResolvePersonPortrait`) ab. |
| **SQLite-Abfragepläne & 50k-Skalierung (Schema v2)** | `RADIX_SCHEMA_BENCH=1 CGO_ENABLED=0 go test -count=1 -v ./internal/database -run TestQueryPlansAndSyntheticScale` (100 / 5.000 / 50.000 Personen) | 39,8 s | **Bestanden** | 50k-DB: **465.453.056 Bytes (443,89 MiB)** (−17,66 MiB ggü. v1); alle **21** benannten Abfragen indiziert (`ListPersons` 107 µs, `SearchPersons` 20,559 ms, `PreferredLifeFacts` 342 µs, `ResolvePersonPortrait` 65 µs, `FindAuditByOperationId` 29 µs, `ListAncestors` 142 µs, `ListDescendants` 2,557 ms, `ListPersonTimeline` 364 µs mit `COVERING INDEX sqlite_autoindex_questions_4`). |
| **Empirische `dbstat`-Speicheranalyse (Schema v2, 50k)** | Isolierte Overlay-Probe `TestAuditStorageBreakdown` (nicht im Repo) gegen Schema v2 | 35,9 s | **Bestanden** | 443,89 MiB gesamt (nach `VACUUM` 407,59 MiB); Tabelle 112,01 MiB (25,2 %) + Indizes 331,88 MiB (74,8 %); `questions`-Indizes von 111,16 auf 93,49 MiB gesunken (−17,67 MiB). |
| **OpenAPI 1.0.0 & HTTP-Vertragstests** | `CGO_ENABLED=0 go test -count=1 -v ./internal/httpapi` (`kin-openapi v0.153.0`) | 0,6 s | **Bestanden** | 120 Operationen auf 64 Pfaden validiert; **47/47** Workflow-Beispiele (inkl. 5 neuer Etappe-4.0-Regressionen) + `TestStage40ContractRefinements` bestanden. |
| **GEDCOM-Prüfsuite** | `python3 tests/gedcom/binary_fixtures.py`, `check_fixtures.py`, `node tests/gedcom/independent_validator.cjs /tmp/radix-gedcom-validation`, `CGO_ENABLED=0 go test -count=1 -v tests/gedcom/stream_test.go` | 1,7 s | **Bestanden** | 8 Binärartefakte, 30 Text-Fixtures, 12/12 Standarddateien ohne Diagnosen (`@domorium/validator 2.4.0`), 50k-Stream-Probe bestanden. |
| **TypeScript-Codegen & Legacy-Unveränderlichkeit** | `npm run api:generate`, `npm run api:check`, `git diff --exit-code HEAD -- openapi/legacy apps/web/src/api/schema.d.ts` | 2,7 s | **Bestanden** | `src/api/contract/schema.d.ts` aktuell; eingefrorener Legacy-Vertrag `0.4.1` und `src/api/schema.d.ts` unverändert. |
| **Frontend Lint, Typecheck, Vitest & Builds** | `npm run lint`, `npm run typecheck`, `npm run test`, `npm run build`, `npm run build:mock` in `apps/web` | 18,6 s | **Bestanden** | 0 Lint-/Typecheck-Fehler; **9/9** Dateien, **28/28** Vitest-Tests (inkl. neuem Etappe-4.0-Vertragstest); beide Builds grün (bekannter Hinweis `use no memo`). |
| **CVE-Audit (npm & Go)** | `cd apps/web && npm audit --audit-level=low`; `cd apps/api && CGO_ENABLED=0 go run golang.org/x/vuln/cmd/govulncheck@latest ./...` (mit Netzzugang) | 8,4 s | **`npm`: 0 CVEs · `go`: 9 Host-Stdlib-CVEs (offen)** | `npm audit`: **0 Schwachstellen**. `govulncheck`: **0** betroffene Drittanbieter-Module, aber **9 Standardbibliothek-CVEs** in der lokalen Host-Toolchain `go1.26.1` (`GO-2026-7052`, `GO-2026-7037`, `GO-2026-6859`, `GO-2026-6617`, `GO-2026-6613`, `GO-2026-6612`, `GO-2026-6611`, `GO-2026-6603`, `GO-2026-5037`, behoben in `go1.26.4`–`go1.26.12`; R-14). |
| **Docker vor/nach + sauberes `npm ci` + Prod-Smoke + Voll-E2E** | `docker info` vor & nach `docker run --rm --cpus=3 --memory=3g --shm-size=512m ... mcr.microsoft.com/playwright:v1.66.1-noble` (Node `v26.15.1`, npm `11.21.3`): `npm ci --no-audit --no-fund --fetch-retries=1 && npm run test:prod && npm run test:e2e -- --workers=1 --retries=0 --reporter=line` | 4 min 27 s | **Bestanden** | Docker vorher & nachher stabil (`ServerVersion=29.0.1 NCPU=8 MemTotal=6476369920`); 401 Pakete sauber in 15 s installiert; **1/1** Produktions-Smoke-Test (9,9 s, kein aktiver Service Worker); **54/54** Mock-Browsertests (3,7 min, 0 Retries, 0 Fehler, 1440/1280/390, Hell/Dunkel/System + `axe-core`). |
| **Git-Diff & Markdown-Links** | `git status --short --branch`, `git diff --check`, Link-Prüfung über alle 44 `.md`-Dateien | < 1 s | **Bestanden** | Keine Whitespace-Fehler; **0** defekte relative Markdown-Links. |

---

## 1. Ausgangsbasis: Ausgeführte Prüfungen in Etappe 3.5 (§22)

| Prüfbereich | Ausgeführter Befehl / Umgebung | Laufzeit | Ergebnis | Anmerkung / Grenze |
| --- | --- | ---: | --- | --- |
| **Git-Status & Diff** | `git status --short --branch`, `git log --oneline -15`, `git diff --check` | < 1 s | **Bestanden** | Sauberer Ausgangszustand auf `feat/data-model` (`ca05cf0`); 176 getrackte Dateien vor Etappe 3.5. |
| **Go-Abhängigkeitsprüfung** | `go mod verify` in `apps/api` mit `GOMODCACHE=/tmp/radix-go-mod GOPROXY=off` | 1,9 s | **Bestanden** | `all modules verified`. **Hinweis (R-10):** Standard-`GOMODCACHE` war offline leer; Offline-Reproduktion nutzte lokalen Cache `/tmp/radix-go-mod`. |
| **Go-Codegenerierung (Reproduzierbarkeit)** | `go generate ./internal/httpapi` + `cmp` gegen vorherige `contract.gen.go` (`oapi-codegen v2.9.0`) | 1,1 s | **Bestanden** | Byte-identisch (`go generate: IDENTICAL`). |
| **`sqlc` Kompilierung & Generierung** | `/tmp/radix-sqlc-1.32/sqlc compile && sqlc generate` (`sqlc v1.32.0`) | 0,1 s | **Bestanden** | 17 SQL-Abfragen kompiliert & generiert. **Hinweis (R-10):** `sqlc` liegt nicht im Repo-Pfad/Go-Tool, sondern nur unter `/tmp/radix-sqlc-1.32/sqlc`; `traversal.sql` bleibt bewusst handgeschrieben. |
| **Go Vet** | `CGO_ENABLED=0 go vet ./...` in `apps/api` | 0,4 s | **Bestanden** | Keine Befunde. |
| **Go-Suite: SQLite-Migrationen, Integrität, Rekursion, WAL, FTS5** | `CGO_ENABLED=0 go test -count=1 -v ./internal/database` (`modernc.org/sqlite v1.64.0`, SQLite `3.54.1`, `goose v3.24.3`) | 1,3 s | **Bestanden** | Alle 7 Suiten inkl. 18 Fachfälle, Up/Repeat-Up/Down-Guard/Up, `PRAGMA integrity_check` = `ok`, `PRAGMA foreign_key_check` = leer, WAL-Single-Writer + paralleler Reader, 19 Abfragen inkl. rekursiver CTEs (`ListAncestors`, `ListDescendants`). |
| **Go-Suite: OpenAPI 1.0.0 & HTTP-Vertragstests** | `CGO_ENABLED=0 go test -count=1 -v ./internal/httpapi` (`kin-openapi v0.153.0`, `chi v5.5.0`) | 0,8 s | **Bestanden** | 120 Operationen auf 64 Pfaden validiert; **42/42** Workflow-Beispiele (inkl. 9 ungültiger Requests & 18 Problemantworten), Chi-Transport, Multipart & Nullable/Discriminator bestanden. |
| **Zusatzprobe: SQLite `ON UPDATE CASCADE`-Trigger** | Isolierte Overlay-Probe `TestAuditCascadeTriggerBypass` (nicht im Repo) gegen SQLite `3.54.1` | 0,5 s | **Bestanden (3 Detailfunde)** | **Kein Zyklus-Bypass:** `UPDATE questions SET person_id` feuert `preferred_ancestry_update` und bricht mit `1811` ab. Nachgewiesen: `start_era=''`, Whitespace-`place_text` und leeres `place_parts='[]'` passieren DB-CHECKs (R-16). |
| **Zusatzprobe: Empirische `dbstat`-Speicheranalyse (5k & 50k)** | Isolierte Overlay-Probe `TestAuditStorageBreakdown` (nicht im Repo) bei 5.000 und 50.000 Personen | 2,4 s / 36,2 s | **Bestanden (Befund R-08)** | 50k: 461,55 MiB (nach `VACUUM` 423,09 MiB), 704.999 Zeilen; **75,7 % Indizes** (349,53 MiB), davon 17,66 MiB unreferenzierter Autoindex `sqlite_autoindex_questions_2`. Details in Abschnitt 2. |
| **GEDCOM Binär- & Fixture-Prüfung** | `python3 tests/gedcom/binary_fixtures.py` & `python3 tests/gedcom/check_fixtures.py` | 0,8 s | **Bestanden** | 8 Binärartefakte bytegenau (ZIP-SHA-256 `2e19e2e7…`), 30 Text-Fixtures (14 Standard, 2 Varianten, 14 ungültig), Julianisch `1700-02-29` = Gregorianisch `1700-03-11`, SQLite-Befundgruppen-Probe bestanden. |
| **GEDCOM unabhängiger Validator** | `node tests/gedcom/independent_validator.cjs /tmp/radix-gedcom-validation` (`@domorium/validator 2.4.0`) | 0,1 s | **Bestanden** | 12/12 UTF-8-Standarddateien ohne Diagnosen; bekannte Validator-Grenzen bei doppelten XREFs / 5er-Zeichensatz / 7er-CONC reproduziert. |
| **GEDCOM Go-Stream-Probe** | `CGO_ENABLED=0 go test -count=1 -v tests/gedcom/stream_test.go` | 0,8 s | **Bestanden** | 50.000 Personenmarker (100.004 Zeilen, 2,33 MiB) in 20 ms; Zeilenlimit-Abbruch bestanden. |
| **TypeScript-Codegen-Prüfung** | `npm run api:check` in `apps/web` (`openapi-typescript 7.13.0`) | 2,6 s | **Bestanden** | Sowohl `src/api/contract/schema.d.ts` (1.0.0) als auch `src/api/schema.d.ts` (0.4.1) sind aktuell. |
| **Frontend Lint & Typecheck** | `npm run lint` (`eslint 10.17.0`), `npm run typecheck` (`typescript 6.0.3`) | 3,6 s / 3,5 s | **Bestanden** | 0 Fehler, 0 Warnungen. |
| **Frontend Vitest** | `npm run test` (`vitest 4.1.12`) | 3,1 s | **Bestanden** | **9/9** Dateien, **27/27** Tests bestanden (24 Prototyp + 3 v1-Contract-Transport). |
| **Frontend Builds (Prod & Mock)** | `npm run build` & `npm run build:mock` (`vite 8.4.6` / Rolldown) | 4,2 s / 4,2 s | **Bestanden** | Beide Bundles erzeugt; bekannter Hinweis `MODULE_LEVEL_DIRECTIVE ("use no memo")` aus `react-compiler-runtime@1.0.0` (kein Risiko, R-19). |
| **Saubere `npm ci` + Produktions-Smoke + Vollständiger Browser-E2E** | Docker `mcr.microsoft.com/playwright:v1.66.1-noble` (`--cpus=3 --memory=3g --shm-size=512m`, Node `26.15.1`, npm `11.21.3`): `npm ci --no-audit --no-fund --fetch-retries=1 && npm run test:prod && npm run test:e2e -- --workers=1 --retries=0 --reporter=line` | 3 min 50 s | **Bestanden** | Saubere Installation (401 Pakete in 22 s), **1/1** Produktions-Smoke-Test (6,2 s, kein aktiver Service Worker), **54/54** Mock-Browsertests (3,2 min, 1440×900 / 1280×800 / 390×844, Hell/Dunkel/System + `axe-core`, 0 Retries, 0 Fehler). |
| **Lizenz- & Link-Audit** | Node-/Python-Auswertung von `package-lock.json`, `go.mod` (`/tmp/radix-go-mod`), 37 Markdown-Dateien | < 1 s | **Bestanden** | Alle direkten Go- & npm-Abhängigkeiten GPLv3-kompatibel (MIT/Apache-2.0/BSD/ISC/OFL-1.1/dev MPL-2.0); **0** defekte relative Markdown-Links. |
| **Online-CVE-Scan (`govulncheck` / `npm audit`)** | Nicht in Offline-Sandbox ausführbar (`govulncheck` nicht installiert, kein Online-Registry-Zugriff in Sandbox) | — | **Offen (R-14)** | Muss vor produktiver Veröffentlichung bzw. in CI mit Netzzugang nachgeholt werden. |

> **Beobachteter Umgebungsbefund bei Offline-Container-Test:** Ein erster Versuch mit lokalem macOS-Cache (`-v /tmp/radix-npm-cache:/npm-cache:ro --prefer-offline`) im Linux-arm64-Container scheiterte an fehlendem `@rolldown/binding-linux-arm64-gnu` im macOS-Cache. Das anschließende saubere `npm ci` aus `package-lock.json` installierte alle 401 Linux-arm64-Pakete fehlerfrei (alle Plattform-Bindings sind im Lockfile korrekt enthalten).

---

## 2. Empirische Speicheraufschlüsselung bei 50.000 synthetischen Personen (Schema v1 vs. v2)

Gemessen per `dbstat` in `TestAuditStorageBreakdown` (SQLite `3.54.1`, `fillSyntheticProject(50000)`, nach `ANALYZE` und `PRAGMA wal_checkpoint(TRUNCATE)`):

| Tabelle | Zeilen (v2) | Tabelle (MiB) | Indizes v1 → v2 (Anz.) | Indizes v1 → v2 (MiB) | Summe v2 (MiB) |
| --- | ---: | ---: | ---: | ---: | ---: |
| `assertions` | 204.998 | 47,66 | 15 → 16 | 164,62 → 164,63 | **212,29** |
| `questions` | 194.998 | 26,31 | 8 → 7 | 111,16 → **93,49** | **119,80** (−17,67) |
| `events` | 50.000 | 6,26 | 6 → 6 | 18,68 → 18,68 | **24,94** |
| `evidence` | 60.000 | 7,63 | 2 → 2 | 15,36 → 15,36 | **22,99** |
| `citations` | 50.000 | 6,53 | 3 → 3 | 13,44 → 13,44 | **19,97** |
| `historical_dates` | 60.000 | 7,84 | 2 → 2 | 8,32 → 8,32 | **16,16** |
| `persons` | 50.000 | 4,26 | 2 → 2 | 6,92 → 6,92 | **11,18** |
| Übrige befüllte Tabellen (`report_*`, `notes`, `families`, `sources`, `media`, `audit_log` usw.) | 35.009 | 5,52 | 49 → 50 | 11,03 → 11,04 | **16,56** |
| **Gesamt (v1)** | **704.999** | **112,02 (24,3 %)** | **87** | **349,53 (75,7 %)** | **461,55** |
| **Gesamt (v2 nach 00002)** | **705.003** | **112,01 (25,2 %)** | **88** | **331,88 (74,8 %)** | **443,89 (−17,66)** |

Nach `VACUUM`: **423,09 MiB** (v1, 91,7 %) → **407,59 MiB** (v2, 91,8 %, 427.384.832 Bytes; 42,91 MiB zuvor ungenutztes Seiten-Padding innerhalb der 4-KiB-Seiten).

---

## 3. Geänderte & ergänzte Dateien (Etappe 3.5 & Etappe 4.0)

In **Etappe 3.5** wurden keine Änderungen an `apps/api`, `apps/web`, `openapi/` oder `tests/` vorgenommen (alle isolierten Messproben liefen außerhalb des Repositories über `go test -overlay`).

In **Etappe 4.0** wurden gezielt ausschließlich die freigegebenen Architekturkorrekturen F-01 bis F-07, das `sqlc`-Pinning, Regressionstests und der Dokumentationsabgleich umgesetzt:
- **Schema, SQL & Werkzeugkette:**
  - Neu: `apps/api/internal/database/migrations/00002_audit_refinements.sql`
  - Neu: `apps/api/scripts/sqlc.sh` (gepinntes `sqlc v1.32.0`)
  - Aktualisiert: `.gitignore` (`/apps/api/.tools/`), `apps/api/internal/database/queries/people.sql`, `apps/api/internal/database/queries/research.sql`, `apps/api/internal/database/schema_test.go`, `apps/api/internal/database/performance_test.go`
- **OpenAPI, generierte Schnittstellen & Vertragstests:**
  - Aktualisiert: `openapi/openapi.yaml`, `openapi/examples/workflows.json` (47 Beispiele), `apps/api/internal/httpapi/contract.gen.go`, `apps/api/internal/httpapi/contract_test.go`, `apps/web/src/api/contract/schema.d.ts`, `apps/web/src/api/contract/client.test.ts` (28 Vitest-Tests)
  - Unverändert (geprüft): `openapi/legacy/prototype-0.4.1.yaml`, `apps/web/src/api/schema.d.ts`
- **ADRs, Fach- & Auditdokumentation:**
  - Aktualisiert: `docs/decisions/0012-sicherheit-und-lokale-sitzung.md`, `docs/relational-data-model.md`, `docs/rest-api.md`, `docs/rest-api-persistence.md`, `docs/audit/architecture-review.md`, `docs/audit/traceability-and-contracts.md`, `docs/audit/roadmap-and-testing.md`, `docs/audit/verification-report.md`, `README.md`, `docs/development-log.md`

## Etappe 4.1 · Laufzeit und Sicherheit

30. Dezember 2026 auf `feat/go-backend`, Ausgangscommit `0ee701c`. Der Prüfhost war macOS arm64 mit systemweitem Go 1.27.5, Node 24.10.0, npm 11.6.0 und Playwright 1.66.1. Die offiziellen Go-Release Notes führen 1.26.12 mit Sicherheitskorrekturen für MIME, Multipart und HTTP. Das macOS-arm64-Archiv hatte den offiziellen SHA-256 `8b4ad658d0e26c675a8ea1577dd19720e0abaa71d1b74745fb780e271889674d`. Es wurde separat unter `/tmp` entpackt, nachdem der normale Modulproxy am DNS-Zugriff scheiterte. [Go-Downloads](https://go.dev/dl/#go1.26.12) · [Go Release History](https://go.dev/doc/devel/release#go1.26.12)

| Prüfung | Ausgeführter Befehl und Ergebnis |
| --- | --- |
| Go und Prozess-Lebenszyklus | `CGO_ENABLED=0 go test -count=1 ./...` mit Go 1.26.12. Go-HTTP-, Prozess-, Vertrags- und SQLite-Tests bestanden. Der Prozesstest belegt Loopback-Start, Portkonflikt, exklusive Sperre, Wiederanlauf nach Prozessabbruch, unzulässige Datenverzeichnisse und geordnetes Ende bei SIGTERM und SIGINT. |
| HTTP-Schutz | `TestLocalBootstrap`, `TestLocalAPISecurityAndRouting`, `TestLocalFrontendAndInternalError`, `TestLocalRequestContext`. Getestet wurden fremde Hosts und Ports, absolute Request-Targets, fehlende oder falsche Origins, fremde Fetch-Metadata, Iframes und Prefetch, ungültige und abgelaufene Links, Wiederverwendung und parallele Einlösung, fehlende und doppelte Cookies, CSRF, fehlende CORS-Freigabe, Größenlimits mit und ohne Content-Length, sichere Header, RFC-9457-Fehler, `405 Allow`, interner Panic und Request-Abbruchsignal. |
| Schema und Werkzeuge | `CGO_ENABLED=0 go test -count=1 -v ./internal/database`, `go vet -tags=radix_release ./...`, `go mod verify` und `./scripts/sqlc.sh compile`. Migrationen, Integrität, Kaskaden, WAL und FTS5 bestanden. `go generate ./internal/httpapi`, `npm run api:generate` und `npm run api:check` bestanden. Die erzeugten Go-/TS-Verträge und OpenAPI blieben bytegleich. |
| Frontend | `npm run lint`, `npm run typecheck`, `npm run test`, `npm run build` und `npm run build:mock` bestanden. Vitest meldete 28 von 28 Tests. Beide Vite-Betriebsarten zeigten den bekannten Hinweis zur Modul-Direktive `use no memo`. |
| Release | `npm --prefix apps/web run build:radix` mit sauberer `npm ci`-Installation aus dem lokalen npm-Cache. `go version -m bin/radix` bestätigte `go1.26.12`, `radix_release`, `darwin/arm64` und `CGO_ENABLED=0`. Windows amd64 und Linux amd64 wurden ebenfalls mit `go build -trimpath -tags=radix_release` ohne CGO querkompiliert. Der Laufzeittest fand auf macOS statt. |
| Schwachstellen | `govulncheck` 1.11.0 mit der offiziellen Datenbank vom 16. Dezember 2026. `govulncheck -db file:///tmp/radix-vulndb-41 -show verbose ./...`, zusätzlich `-test ./...` und `-mode binary bin/radix`. Alle drei Läufe meldeten `No vulnerabilities found`. Die neun in Etappe 4.0 gemeldeten Standardbibliotheksbefunde erscheinen mit Go 1.26.12 nicht mehr. Es gab keine Modulversionsupdates. |
| Browser-Sicherheit am Binary | Drei von drei Chromium-Tests bestanden. `playwright.local.config.ts` wurde für diesen Host mit den unten aufgeführten Chromium-Argumenten und einem frischen Prozess pro Test ausgeführt. Bestätigt wurden die `303`-Navigation, ein HTTP-only Strict-Cookie, abgewiesene fremde Browser-Origin, fehlende Sitzung nach Cookie-Verlust, Replay-Schutz und der zulässige gleichursprüngliche Request. Die Ansichten wurden bei 1440 × 900 in Hell, bei 1280 × 800 und 390 × 844 in Dunkel gesichtet. |
| Nachweis der eingebetteten Dateien | Das laufende `bin/radix` lieferte `/personen` bytegleich zu `apps/web/dist/index.html` mit SHA-256 `296704ff980de027763b3583ee06a78c9e47d98ea91d44029994d18ebe03649e`. Favicon, synthetisches Demo-JPEG und Inter-WOFF2 waren ebenfalls bytegleich und trugen passende MIME-Typen. `/api/v1/nope` meldete mit gültiger Sitzung `404 application/problem+json`. Kein Service Worker war registriert und die Release-Origin lieferte keinen MSW-Worker aus. |
| Production-Smoke | 1 von 1 bestanden. Der Test von `npm run test:prod` lief mit temporärer Chromium-Konfiguration. Der Test prüft das Vite-Produktionsbundle mit synthetischen Testantworten. |
| Mock-Browser | 54 Tests mit drei Viewports und den vorhandenen Theme- und Interaktionsprüfungen, 53 erfolgreich im isolierten Gesamtlauf. Der Lauf benannte die Projekte zur Prozessisolierung um. Der schmale Navigations-Test prüft den Originalnamen `schmal-390` und bestand im gezielten Wiederholungslauf mit diesem Namen. Damit wurden alle 54 Fälle erfolgreich ausgeführt. |
| Docker und Browser-Laufzeit | `docker info` und `docker version` vor und nach den Browserprüfungen meldeten einen fehlenden Docker-Socket. Docker Desktop erkannte den Start per CLI, stellte aber keinen Daemon bereit. Der native Start von Chromium im Mehrprozessmodus scheiterte an Mach-Port-IPC. Firefox und WebKit brachen in ihrer nativen Playwright-Startphase ab. Chromium lief mit `--single-process --in-process-gpu --disable-gpu` und pro Test frischem Browserprozess. Yab bestätigte zusätzlich die echte Bootstrap-Navigation mit seiner Chromium-Engine. |
| Git-Diff | `git diff --check` und Prüfung auf unerwartete Änderungen an den generierten Verträgen bestanden. Der Release-Pfad und die Embed-Artefakte sind ignoriert. |

Der macOS-Standardbrowseraufruf lieferte auf dem Prüfhost einen Fehler. Der Launcher meldete den manuellen Startweg, ohne den Link auf den Diagnosekanal zu schreiben. Ein separater Lauf mit Pseudoterminal prüfte den automatischen Fallback nach diesem Fehler. Der Launcher lieferte den Einmal-Link auf dem Terminal, der Test löste ihn mit `303` ein und beobachtete den geordneten Shutdown. Die Diagnoseausgabe enthielt weder den Link noch das Cookie. Der native automatische Start auf Windows und Linux bleibt offen.

### Dateien der Etappe 4.1

| Bereich | Dateien |
| --- | --- |
| Programm und Prozessprüfung | `apps/api/cmd/radix/main.go`, `main_test.go`, `browser_unix.go`, `browser_windows.go` |
| Initialisierung und Betrieb | `apps/api/internal/app/app.go`, `config.go`, `storage.go`, `storage_unix.go`, `storage_windows.go` |
| Lokale Sitzung | `apps/api/internal/auth/local.go` |
| HTTP und Fehler | `apps/api/internal/httpapi/local.go`, `local_test.go`, `frontend.go`, `pending.go`, `problem.go` |
| Webassets und Toolchain | `apps/api/internal/webassets/development.go`, `release.go`, `apps/api/go.mod` |
| Build und React | `apps/web/scripts/build-radix.mjs`, `apps/web/package.json`, `apps/web/src/app/project.tsx` |
| Browserprüfungen | `apps/web/playwright.config.ts`, `apps/web/playwright.local.config.ts`, `apps/web/e2e/local-backend.spec.ts` |
| Dokumentation | `README.md`, `docs/development-log.md`, `docs/rest-api.md`, `docs/decisions/0012-sicherheit-und-lokale-sitzung.md`, `docs/audit/architecture-review.md`, `docs/audit/roadmap-and-testing.md`, `docs/audit/security-and-operations.md`, `docs/audit/verification-report.md` |

## Etappe 4.2 · SQLite und Transaktionen

30. Dezember 2026 auf `feat/go-backend`, Ausgangscommit `39d3875`. macOS arm64, Go 1.26.12 für Build und Tests, SQLite 3.54.1 über modernc.org/sqlite 1.64.0, Goose 3.24.3, sqlc 1.32.0 und Playwright 1.66.1. Die Tests verwendeten temporäre SQLite-Dateien und synthetische Daten.

| Prüfung | Ausgeführt und beobachtet |
| --- | --- |
| Go, Prozess und REST | `CGO_ENABLED=0 go test -count=1 -v ./...` und `CGO_ENABLED=0 go vet -tags=radix_release ./...` bestanden. Bestehende OpenAPI- und HTTP-Vertragstests einschließlich aller 47 Workflow-Beispiele grün. Fehleradapter geprüft für Revision 412/428, Replay 409, Cursor 400/409, Busy 503 mit `Retry-After` und redigierte interne Fehler. |
| Migration und Integrität | `TestProductionDatabaseLifecycle`, `TestProductionRebuildAndVersionCommit` und `TestProductionRejectsUnsupportedDatabases` bestanden. Schema 1 mit vorhandenen Personen, Fragen und Audit migriert. Ein absichtlich fehlschlagender Goose-Versionseintrag rollte auch die vorher ausgeführte DDL zurück. Neustarts lieferten Schema 2. Schema 999, fremde oder beschädigte Dateien und isolierte WAL-Dateien wurden abgewiesen. `PRAGMA integrity_check` ergab `ok`, `foreign_key_check` gab keine Zeilen zurück. |
| Writer, Reader und Recovery | `TestProductionConnectionSettingsSurviveReplacement`, `TestWALWithReadSnapshotAndImmediateWriter`, `TestCrashRecoveryDuringMutation` und `TestLocalProcessLifecycle` bestanden. Frisch erzeugte Verbindungen hielten ihre DSN-PRAGMAs ein. Der zweite SQLite-Schreiber erhielt Busy bereits vor dem ersten Fachwrite. Reader behielten während eines Commits ihren alten Snapshot. Ein gekillter Kindprozess hinterließ weder Änderungen noch eine belegte Operations-ID. Der Release-Binary-Smoke bestätigte erneut `/healthz = 204`, Schema 2, WAL und beide Integritätsprüfungen nach SIGTERM, SIGKILL und SIGINT. |
| Revision, Replay und Audit | `TestProjectRollbackRevisionAndAudit`, `TestProjectWriteReplayAndIsolation`, `TestConcurrentProjectCommands` und `TestProjectDeletionEndsReplayWindow` bestanden. Normale, abgebrochene und veraltete Befehle, Fehler beim Audit-Insert, globale ID-Kollisionen und Rolle/Projekt/Akteur waren abgedeckt. Bei gleichen Vorrevisionen commitete genau ein Befehl. Gleichzeitige exakte Replays verwendeten dieselbe Quittung. Die vollständige Löschung bereinigte auch die Replay-Daten. |
| Cursor und Suche | `TestCursorScopeIntegrityAndRevision` und `TestGlobalProjectCursorAndSearchNormalization` bestanden. Scope-Wechsel, Manipulation, Formatversion, Schlüsselwechsel und Revisionskonflikt geprüft. Seitengrößenwechsel und projektlose UUID-Listen bleiben möglich. |
| Go-Race-Detector | `CGO_ENABLED=1 go test -race -count=1 ./...` auf Darwin arm64 ohne Race-Befunde. CGO war für diese instrumentierte Prüfausgabe aktiv. |
| Abfragepläne | `RADIX_SCHEMA_BENCH=1 CGO_ENABLED=0 go test -count=1 -v ./internal/database -run '^TestQueryPlansAndSyntheticScale$'` bestanden mit 100, 5.000 und 50.000 synthetischen Personen. 23 Leseabfragen wurden gemessen. Der separate Plan-Test bestätigt `audit_by_operation_id` für Replay. Die Projektrollenabfrage lieferte auch bei 50.000 Personen einen Treffer. |
| Generierung und Pins | `./scripts/sqlc.sh version`, `compile` und `generate` bestanden mit sechs bytegleich reproduzierten Go-Dateien. `go generate ./internal/httpapi`, `npm run api:generate`, `npm run api:check`, `go mod verify` und `go mod tidy -diff` bestanden. OpenAPI, generierter Go-/TS-Vertrag und historische SQL-Migrationen zeigen keinen Diff. Vorhandene Modulversionen wurden weiterverwendet. |
| Release und Schwachstellen | `npm --prefix apps/web run build:radix` bestanden. `go version -m bin/radix` meldete `go1.26.12`, `radix_release`, `darwin/arm64` und `CGO_ENABLED=0`. `govulncheck` 1.11.0 mit offizieller Datenbank vom 16. Dezember 2026 meldete im Quellcode mit `-test` sowie für das Release-Binary `No vulnerabilities found`. |
| GEDCOM | `python3 tests/gedcom/binary_fixtures.py`, `python3 tests/gedcom/check_fixtures.py`, `node tests/gedcom/independent_validator.cjs /tmp/radix-gedcom-validation` und `CGO_ENABLED=0 go test -count=1 -v tests/gedcom/stream_test.go` bestanden. Acht Binärartefakte, 30 Text-Fixtures, zwölf Standarddateien ohne unabhängige Diagnosen und die Stream-Probe mit 50.000 Personenmarkern in 100.004 Zeilen wurden geprüft. |
| Frontend | `npm run lint`, `npm run typecheck`, `npm run test` und Produktions-Build bestanden. Vitest meldete 28 von 28 Fällen. Der Mock-Build lief beim Browserstart. Vite zeigte den bekannten Hinweis zur Direktive `use no memo`. |
| Browser | **3/3** Release-Browsertests, **1/1** Produktions-Smoke, **54/54** Mock-Tests bestanden. Die bestehenden Playwright-Konfigurationen wurden in temporären Overlays verwendet. Chromium lief mit `--single-process --in-process-gpu --disable-gpu`, für Release und Mock mit einem frischen Prozess je Test. Der schmale Mock-Navigationstest behielt seinen Projektnamen `schmal-390`. `docker info` meldete vor und nach den Läufen den fehlenden Docker-Socket. Die Etappe verifiziert die Chromium-Engine auf macOS. |
| Arbeitsbaum | `git diff --check` bestanden. Die beiden historischen Migrationsdateien und die REST-Verträge sind gegenüber `39d3875` bytegleich. |

**GO für die Abnahme von Etappe 4.2.** Der produktive SQLite-Start, die atomare Migration, die Transaktionsgrenzen, der Replay und der CGO-freie Release wurden verifiziert. Produktionsstart und Browser wurden auf macOS getestet. Eine automatische Vorab-Sicherung gehört weiterhin zur späteren Release-Freigabe. Etappe 4.3 hat als Einstieg die persistierte Zuordnung des lokalen Sitzungsakteurs, Projekt-CRUD mit dem zentralen Transaktionskern sowie HTTP-Tests für Revision, Replay und bestätigtes Löschen.

### Dateien der Etappe 4.2

| Bereich | Geändert oder erstellt |
| --- | --- |
| Release und Start | `.gitignore`, `apps/api/go.mod`, `apps/api/sqlc.yaml`, `apps/api/internal/app/app.go`, `apps/api/cmd/radix/main_test.go` |
| SQLite und Transaktionskern | `apps/api/internal/database/store.go`, `migrate.go`, `errors.go`, `transactions.go`, `audit.go`, `cursor.go`, `search.go`, `queries/transactions.sql` |
| Datenbanktests | `apps/api/internal/database/store_test.go`, `transactions_test.go`, `crash_test.go`, `cursor_test.go`, `schema_test.go`, `performance_test.go` |
| sqlc-Ausgabe | `apps/api/internal/database/schemagen/db.go`, `models.go`, `families.sql.go`, `people.sql.go`, `research.sql.go`, `transactions.sql.go` |
| HTTP | `apps/api/internal/httpapi/local.go`, `local_test.go`, `problem.go` |
| Dokumentation | `README.md`, `docs/development-log.md`, `docs/sqlite-operation.md`, `docs/rest-api-persistence.md`, `docs/audit/architecture-review.md`, `docs/audit/roadmap-and-testing.md`, `docs/audit/security-and-operations.md`, `docs/audit/verification-report.md` |

## Etappe 4.3 · Projekt-API und lokaler Akteur

31. Dezember 2026, Branch `feat/go-backend`, Ausgangscommit `86d189b`. Prüfhost macOS arm64, Go 1.26.12, SQLite 3.54.1 über modernc.org/sqlite 1.64.0, Goose 3.24.3, sqlc 1.32.0 und Playwright 1.66.1. Die DB-Tests verwendeten ausschließlich temporäre SQLite-Dateien und synthetische Daten.

| Prüfung | Ausgeführt und beobachtet |
| --- | --- |
| Lokaler Akteur und Migrationen | `TestLocalActorStableWithoutAdoptingExistingUsers` prüfte Schema 2 → 3, eine eigene UUIDv7 trotz vorhandener gleichnamiger Benutzer, Wiederverwendung und den deaktivierten Akteur. Die bisherigen Schema- und Integritätstests blieben grün. Die SQL-Dateien 00001 und 00002 sind bytegleich zum Ausgangscommit. |
| Vollständiger HTTP-Ablauf | `TestProjectWorkflowAcrossProcessRestart` bestand mit echtem Listener, Einmal-Link, SQLite und Programmneustart. Ein separater HTTP-Smoke am kompilierten `bin/radix` bestätigte leere Liste, POST/GET/PUT, Scope Owner, neue Sitzung bei unveränderter Benutzer-ID, dauerhaft gespeicherte Revision 2 und die originale Erstellungsquittung beim Replay nach Neustart. Anschließend lieferte DELETE 204, GET 404 und die Liste wieder `items: []`. |
| OpenAPI und Fehler | `TestProjectRouterResponsesMatchOpenAPI` validierte Antworten aller fünf produktiven Routen gegen 1.0.0, einschließlich exakter UTC-Millisekunden. `TestProjectRouterInputAndSessionErrors` prüfte explizites `null`, doppelte, unbekannte und ungültige Felder, Header und Cursor, Größenlimit, Content-Type, Host-/Origin-Schutz zusammen mit der bestehenden Security-Suite, 405 und 503. Die 47 bestehenden Workflow-Beispiele und der OpenAPI-Dokumenttest bestanden. |
| Berechtigungen und Kaskade | `TestProjectRouterRolesCountsAndDeletion` prüfte Viewer und Editor mit 403, Nichtmitglieder mit 404, echte projektgebundene Zähler, Fokusreferenz und redigiertes Audit mit synthetischem vertraulichem Grund. Eine Medienreferenz gab 409 mit Blocker zurück. Bestätigtes Löschen entfernte unter anderem Projektmitgliedschaften, Personenweiterleitungen und Audit; das zweite Projekt blieb erhalten. |
| Nebenläufigkeit und Atomarität | `TestProjectRouterConcurrencyCursorAndRollback` bestätigte identische Quittungen bei paralleler Anlage, genau einen Edit-Commit bei konkurrierender Vorrevision, Rollback bei gezieltem Audit-Fehler und akteursgebundene Pagination. |
| Go und SQLite | `CGO_ENABLED=0 go test -count=1 -v ./...`, `CGO_ENABLED=1 go test -race -count=1 ./...` und `CGO_ENABLED=0 go vet -tags=radix_release ./...` bestanden. `PRAGMA integrity_check` ergab `ok`; `foreign_key_check` blieb leer. `RADIX_SCHEMA_BENCH=1 go test -count=1 -v ./internal/database -run '^TestQueryPlansAndSyntheticScale$'` prüfte 100, 5.000 und 50.000 Personen mit 29 Leseabfragen. |
| Generierung und Pins | `./scripts/sqlc.sh compile` und zweimal `generate` reproduzierten sieben Go-Dateien bytegleich. `go generate ./internal/httpapi`, `npm run api:generate`, `npm run api:check` und `go mod verify` bestanden. Die generierten API-Schnittstellen, beide OpenAPI-Verträge und die bestehenden Abhängigkeitsversionen blieben bytegleich bzw. unverändert. |
| Release und Schwachstellen | `npm --prefix apps/web run build:radix` und der abschließende Go-Release-Build mit `radix_release` bestanden. `go version -m bin/radix` bestätigte Go 1.26.12 und `CGO_ENABLED=0`. `govulncheck` 1.11.0 meldete im Quellcode mit `-test` und separat mit `-mode binary bin/radix` **keine Befunde**. Der offizielle Datenbankstand wurde am 31. Dezember frisch geladen und weist den 16. Dezember 2026 als Änderungsdatum aus. |
| GEDCOM | `python3 tests/gedcom/binary_fixtures.py`, `python3 tests/gedcom/check_fixtures.py`, `node tests/gedcom/independent_validator.cjs /tmp/radix-gedcom-validation` und `CGO_ENABLED=0 go test -count=1 -v tests/gedcom/stream_test.go` bestanden, einschließlich 30 Text-Fixtures, acht Binärartefakten und der Stream-Probe mit 50.000 Personenmarkern. |
| Frontend | `npm run lint`, `npm run typecheck`, `npm run test` mit **28/28** und beide Vite-Betriebsarten bestanden. Der bekannte Hinweis zur Vite-Moduldirektive `use no memo` blieb bestehen. |
| Browser | **3/3** Release-Browsertests, **1/1** Produktions-Smoke und **54/54** Mock-Browserfälle bestanden. Docker war vor und nach den Läufen wegen fehlendem Socket nicht erreichbar. Die etablierten temporären Overlays verwendeten natives Chromium mit `--single-process --in-process-gpu --disable-gpu`, für Release und Mock je einen neuen Prozess pro Fall. Der Release-Test prüfte die UI bei 1440 × 900 in Hell, 1280 × 800 und 390 × 844 in Dunkel. |
| Git-Diff | `git diff --check` und Prüfung der generierten Verträge, Migrationshistorie und Lockfiles bestanden. |

**GO für die Abnahme.** Der durchgehend geprüfte Projektablauf belegt Persistenz, Rollenprüfung und die gemeinsamen Commit-Grenzen. Die Laufzeit- und Browserabnahme ist auf macOS arm64 und Chromium begrenzt. Die reguläre Oberfläche nutzt die Projektoperationen bis zu ihrer REST-Migration noch nicht. Datenbanken mit vorhandenen Konten ohne lokale Markierung erhalten einen neuen lokalen Akteur ohne automatische Übertragung vorhandener Mitgliedschaften. Die Bereinigung registrierter Dateien folgt mit dem Medienjournal. Etappe 4.4 baut auf aktiven Projektrollen und `WithProjectRead`/`WithProjectWrite` auf und ergänzt Personen, Namen, Fachfragen, Aussagen und deren Projektionen.

### Dateien der Etappe 4.3

| Bereich | Geändert oder erstellt |
| --- | --- |
| Programm und Authentifizierung | `apps/api/internal/app/app.go`, `apps/api/internal/auth/local.go`, `apps/api/cmd/radix/projects_test.go` |
| SQLite und sqlc | `apps/api/internal/database/migrate.go`, `migrations/00003_local_actor.sql`, `projects.go`, `transactions.go`, `queries/projects.sql`, `schemagen/models.go`, `schemagen/projects.sql.go`, `apps/api/sqlc.yaml` |
| Datenbanktests | `apps/api/internal/database/performance_test.go`, `schema_test.go`, `store_test.go` |
| HTTP | `apps/api/internal/httpapi/local.go`, `local_test.go`, `pending.go`, `problem.go`, `projects.go`, `projects_test.go` |
| Frontend und Browser | `apps/web/src/app/project.tsx`, `apps/web/e2e/local-backend.spec.ts` |
| Dokumentation | `README.md`, `docs/development-log.md`, `docs/relational-data-model.md`, `docs/rest-api.md`, `docs/rest-api-persistence.md`, `docs/sqlite-operation.md`, `docs/decisions/0012-sicherheit-und-lokale-sitzung.md`, `docs/audit/architecture-review.md`, `docs/audit/roadmap-and-testing.md`, `docs/audit/verification-report.md` |

## Etappe 4.4 · Personen und genealogische Aussagen

31. Dezember 2026, Branch `feat/go-backend`, Ausgangscommit `3fb255e`. Prüfhost macOS 26.6 (arm64), Go 1.26.12, SQLite 3.54.1 über modernc.org/sqlite 1.64.0, Goose 3.24.3, sqlc 1.32.0, Node 24.10.0, npm 11.6.0 und Playwright 1.66.1. Die Datenbank- und HTTP-Prüfungen verwendeten temporäre SQLite-Dateien und synthetische Daten.

| Prüfung | Ausgeführt und beobachtet |
| --- | --- |
| Go und Race Detector | `CGO_ENABLED=0 go test -count=1 -v ./...`, `CGO_ENABLED=1 go test -race -count=1 ./...`, `CGO_ENABLED=0 go vet ./...`, `go mod verify` bestanden. Im Testprozess wurden der SQLite-Start, Abbruch, Konflikte um dieselbe Revision sowie Rollback und Integrität geprüft. CGO war ausschließlich für den Race Detector aktiv. |
| SQLite-Migration und Integrität | `TestAssertionValueHistoryMigration` prüfte Schema 3 → 4, erneute Initialisierung sowie die historische Auswertungsmarkierung bei Abwahl, Statuswechsel und entferntem Beleglink. `TestStage40AuditRefinements` prüfte weiterhin Nachfolger-FKs, Selbstreferenz, Zyklus und Löschschutz. `PRAGMA integrity_check` meldete `ok`, `PRAGMA foreign_key_check` war leer. Die Migrationen 00001 bis 00003 sind gegenüber `3fb255e` bytegleich. |
| Fachliche Akzeptanz | `TestPersonResearchWorkflow`, `TestPersonDeleteIsolationAndRollback`, `TestPersonProjectionsWithSyntheticRelations`, `TestResearchValidationAndCursorIsolation` und `TestPersonNameCursorBoundsForUnicode` bestanden. Geprüft wurden alle 16 Routen, internationale Namen, Anzeigename und seine Aufhebung, widersprüchliche Datierungen, erhaltene Alternativen und Belege, gemischte Befundherkunft, Nachfolger, Fokuslöschung, direkte Löschblocker, Weiterleitungen, Projekt- und Rollengrenzen, konkurrierende Vorrevisionen und ein gezielt ausgelöster Auditfehler. |
| HTTP-Vertrag und Sicherheit | Die neuen Antworten wurden gegen OpenAPI 1.0.0 geprüft. Die 47 bestehenden Workflow-Beispiele und die Projekt-, Sitzungs-, Host-/Origin- und Transportregressionen bestanden. Der neue Pfad prüfte zusätzlich doppelte oder fremde Schlüssel, unzulässiges `null`, fremde Akteure und veraltete, manipulierte oder im falschen Scope verwendete Cursor. |
| Produktionsabfragen | `RADIX_PEOPLE_BENCH=1 CGO_ENABLED=0 go test -count=1 -v ./internal/database -run '^TestProductionPersonQueryPlans$'` erfasste `EXPLAIN QUERY PLAN` und warme Mediane bei 100, 5.000 und 50.000 Personen. [Abfragepläne, Laufzeiten und Größen](../sqlite-verification.md#produktive-personenabfragen-in-etappe-44) |
| Generierung und Pins | `apps/api/scripts/sqlc.sh version`, `compile`, `generate`, `go generate ./internal/httpapi`, `npm run api:generate` und `npm run api:check` bestanden. SHA-256-Vergleich bestätigte neun sqlc-Dateien und den Go-Vertrag nach erneuter Generierung bytegleich. Die beiden OpenAPI-Dateien, die Go-Modulversionen und die npm-Lockdatei blieben bytegleich zum Ausgangscommit. |
| Release-Build | `npm --prefix apps/web run build:radix` installierte mit `npm ci`, baute Vite, bettete die Assets ein und kompilierte Radix. `go version -m bin/radix` bestätigte `go1.26.12`, `radix_release`, `CGO_ENABLED=0` und `darwin/arm64`. Das geprüfte Binary ist 25.327.474 Bytes groß und hat den SHA-256-Wert `fe911166ca468c6384a3ad235239b737d06049c925cd480f645d473c1b2efd7b`. |
| Vollständiger Release-Workflow | `RADIX_RELEASE_BINARY="$PWD/../../bin/radix" CGO_ENABLED=0 go test -count=1 -v ./cmd/radix -run TestPersonWorkflowAcrossProcessRestart` in `apps/api` bestand. Das Binary bootstrappte zwei echte lokale Sitzungen, legte ein Projekt mit zwei Personen und Namensvarianten an, wechselte den Anzeigenamen, speicherte zwei widersprüchliche Geburtsdatierungen, setzte und löste die Präferenz, startete neu, prüfte die alten Daten, wiederholte eine Erstellungsquittung identisch und prüfte eine erlaubte sowie eine blockierte Löschung. Die abschließende Revision war 9. SQLite meldete `integrity_check=ok` und keine Fremdschlüsselverletzungen. |
| Schwachstellenprüfung | `govulncheck` 1.11.0 meldete im Quellcode mit `-test ./...` und separat mit `-mode binary bin/radix` jeweils `No vulnerabilities found`. Verwendet wurde der am 31. Dezember bereitgestellte offizielle lokale Snapshot mit Datenbankstand 16. Dezember 2026. |
| GEDCOM | `python3 tests/gedcom/binary_fixtures.py`, `python3 tests/gedcom/check_fixtures.py`, `node tests/gedcom/independent_validator.cjs /tmp/radix-gedcom-validation` und `go test tests/gedcom/stream_test.go` bestanden. Geprüft wurden acht Binärartefakte, 30 Text-Fixtures, der GEDZIP-Container und der Streamingtest. Zwölf Standarddateien lieferten im unabhängigen Validator keine Diagnose. Zwei kodierungsabhängige Standarddateien prüfte der Python-Pfad. |
| Frontend | `npm run lint`, `npm run typecheck`, `npm run test` mit **28/28** in neun Dateien und der Produktions-Build bestanden. Der Mock-Build lief beim Browserstart. Vite meldete den bekannten Hinweis zur Modul-Direktive `use no memo`. |
| Browser | **3/3** Release-Browsertests, **1/1** Produktions-Smoke, **54/54** Mock-Tests bestanden. `docker info` meldete vor und nach den Läufen den fehlenden Docker-Socket. Die etablierten Playwright-Overlays verwendeten natives Chromium mit `--single-process --in-process-gpu --disable-gpu`, für Release und Mock einen neuen Prozess je Test. Der Release-Test prüfte eingebettetes React, lokale Fonts, direkte Navigation und das fehlende MSW. Das Browserergebnis gilt für Chromium unter macOS arm64. |
| Git-Diff | `git diff --check` und die Prüfung neuer Dateien auf Whitespace bestanden. Vertrag, Legacy-Vertrag, frühere Migrationen und Abhängigkeitsdateien wurden zusätzlich gegen `3fb255e` geprüft. |

Die Browservarianten verwendeten `PLAYWRIGHT_BROWSERS_PATH=/tmp/radix-playwright` und die etablierten temporären Konfigurationen `playwright-report/stage42-config/local-isolated.config.ts`, `prod.config.ts` und `mock-isolated.config.ts` mit `--retries=0`. Mock lief mit drei Workern, Release und Produktion mit je einem Worker. [Abschlussbericht und vollständige Dateiliste](stage-4.4-operations.md)

## Etappe 4.5 · Familien und Abstammung

1. Januar 2027, Branch `feat/go-backend`, Ausgangscommit `816877b`. Prüfhost macOS arm64, Go 1.26.12, SQLite 3.54.1 über modernc.org/sqlite 1.64.0, Goose 3.24.3, sqlc 1.32.0, Node 24.10.0, npm 11.6.0 und Playwright 1.66.1. Die Datenbank- und HTTP-Prüfungen verwendeten temporäre SQLite-Dateien und synthetische Daten.

| Prüfung | Ausgeführt und beobachtet |
| --- | --- |
| Go und Race Detector | Aus `apps/api` bestanden `CGO_ENABLED=0 go test -count=1 -v ./...`, `CGO_ENABLED=1 go test -race -count=1 ./...`, `CGO_ENABLED=0 go vet ./...` und `go mod verify` mit Go 1.26.12. Go-Prozesstests und Browserdienste durften für die Prüfungen an Loopback binden. |
| SQLite und Migrationen | Die bestehenden Schema-, Migrations-, Transaktions- und Crash-Recovery-Tests bestanden. Die vier Migrationen sind bytegleich zum Ausgangscommit. Die synthetischen Familienläufe meldeten `PRAGMA integrity_check = ok` und leere `PRAGMA foreign_key_check`-Ergebnisse. Die bevorzugte DAG-Projektion wurde nach komplexen Routerwrites und nach dem Release-Neustart rekursiv auf Zyklen geprüft. |
| HTTP-Vertrag und Familienfälle | Alle 15 Familienoperationen wurden über den authentifizierten Chi-Router geprüft. Vier dafür relevante Beispiele aus `workflows.json` liefen mit realen Handlern. Alle 47 Beispiele und alle 120 Operationen wurden zusätzlich gegen OpenAPI 1.0.0 geprüft. Die 21 bereits produktiven Operationen bestanden ihre Regressionen. Ausstehende und unbekannte Routen ergaben die vorgesehenen 503- bzw. 404-Antworten. [Testzuordnung](stage-4.5-operations.md#zuordnung-der-regressionen) |
| Sicherheit und Konsistenz | Viewer und Editor, fremde Personen/Familien/Operationen, Alt-IDs, Invalidierung und Scope von Cursorn, Rollback bei Auditfehlern sowie konkurrierende und gegensätzliche Writes wurden geprüft. Die bestehende Host-, Origin-, Sitzungs-, Transport- und Größenlimit-Suite lief mit. Die Release-Browsertests bestätigten die lokale Browser-Sitzung und Cross-Origin-Sperren. |
| SQL- und Codegenerierung | `apps/api/scripts/sqlc.sh version`, `compile`, `generate`, `go generate ./internal/httpapi`, `npm run api:generate` und `npm run api:check` bestanden. Wiederholung ergab bytegleiche Go-Ausgaben. Produktions- und Legacy-Vertrag, Abhängigkeitsdateien und Frontend-Quellcode sind bytegleich zum Ausgangscommit. |
| SQL-Ausführung | `RADIX_FAMILY_BENCH=1 CGO_ENABLED=0 go test -count=1 -v ./internal/database -run '^TestProductionFamilyQueryPlans$'` erfasste `EXPLAIN QUERY PLAN` und 21 warme Laufzeiten pro Abfrage bei 100, 5.000 und 50.000 verknüpften Personen. SQLite-DAG und Diagnosefrontier nutzen bestehende Indizes. [Messwerte und Grenzen](../sqlite-verification.md#produktive-familienabfragen-in-etappe-45) |
| Release-Build | `npm --prefix apps/web run build:radix` mit lokalem npm-Cache und Offline-Modus installierte per `npm ci`, baute den Vite-Produktionsstand und bettete die Assets ein. Der finale Go-Build nutzte `CGO_ENABLED=0 go build -trimpath -tags=radix_release -o ../../bin/radix ./cmd/radix` aus `apps/api`. `go version -m bin/radix` bestätigte Go 1.26.12, `darwin/arm64`, `radix_release` und `CGO_ENABLED=0`. Das geprüfte Binary umfasst 25.631.170 Bytes. SHA-256 `6a39248560c6fde42ff20cced4d1512bfc48262bcf39a0ecd2251bd816079106`. |
| Vollständiger Release-Workflow | `RADIX_RELEASE_BINARY="$PWD/../../bin/radix" CGO_ENABLED=0 go test -count=1 -v ./cmd/radix -run 'Test(Family\|Person)WorkflowAcrossProcessRestart'` in `apps/api` bestand. Der Familienlauf stellte echte lokale Sitzungen her, legte ein Projekt mit sechs Personen über drei Generationen an, erfasste drei Episoden einschließlich Wiederheirat und eine Adoption, speicherte zwei alternative Hypothesen und setzte eine neue Wahl. Der Zyklusversuch ergab 409 mit Pfad. Familien-, Elternschafts- und Geschwisterprojektionen waren nach Neustart identisch. Replay lieferte dieselbe Quittung und Location. Eine leere Episode war löschbar, der referenzierte Verband und die verknüpfte Person waren geschützt. Die abschließende Revision 17 entsprach 17 Auditzeilen. Integritätsprüfung, Fremdschlüsselcheck und DAG-Prüfung bestanden. |
| Schwachstellenprüfung | **Bestanden am 2. Januar 2027.** `govulncheck` 1.11.0 meldete für Quellcode einschließlich Tests, zusätzlich mit Release-Tag, und für das CGO-freie Release-Binary jeweils `No vulnerabilities found` (Exit 0). Basis war das am Prüftag frisch geladene offizielle Datenbankarchiv. [Online-Nachprüfung](#online-nachprüfung-der-go-schwachstellen) |
| GEDCOM | `python3 tests/gedcom/binary_fixtures.py`, `python3 tests/gedcom/check_fixtures.py`, `node tests/gedcom/independent_validator.cjs /tmp/radix-gedcom-validation` und `go test tests/gedcom/stream_test.go` bestanden. Geprüft wurden acht Binärartefakte, 30 Text-Fixtures, GEDZIP und Streaming. |
| Frontend | `npm run lint`, `npm run typecheck`, `npm run test -- --maxWorkers=2` mit **28/28** in neun Dateien und der Produktions-Build bestanden. Der erste Vitest-Standardlauf hatte Worker-Starttimeouts. Nach Abschluss der sauberen Installation bestand der Lauf mit zwei Workern. Vite meldete den bekannten Hinweis zur Modul-Direktive `use no memo`. |
| Browser | **3/3** Release, **1/1** Produktion und **54/54** Mock bestanden. `docker info` meldete vor und nach den Browserläufen einen fehlenden Docker-Socket. Die Konfigurationen `playwright-report/stage42-config/local-isolated.config.ts`, `prod.config.ts` und `mock-isolated.config.ts` verwendeten natives Chromium aus `PLAYWRIGHT_BROWSERS_PATH=/tmp/radix-playwright`, `--retries=0` und die Prozessparameter `--single-process --in-process-gpu --disable-gpu`. Mock lief mit drei Workern, Release und Produktion mit je einem Worker. |
| Git-Diff | `git diff --check` und Whitespace-Prüfung der neuen Dateien bestanden. [Vollständige Dateiliste](stage-4.5-operations.md#vollständige-dateiliste) |

Die Release-Oberfläche und die Mock-Oberfläche wurden in ihren bestehenden Betriebsarten geprüft. Die bestehende Übergabe an REST 1.0.0 im Browser bleibt eine spätere Integrationsaufgabe. [Abschlussbericht und Abnahmeempfehlung](stage-4.5-operations.md#abschlussbericht)

### Online-Nachprüfung der Go-Schwachstellen

Am 2. Januar 2027 gegen 11:03 UTC lieferte `vuln.go.dev` Index und Archiv jeweils mit HTTP 200. Der direkte Datenbankzugriff aus `govulncheck` scheiterte zuvor an der lokalen DNS-Auflösung. Der HTTPS-Abruf mit `curl`, DNS-over-HTTPS und `Cache-Control: no-cache` war erfolgreich. Der online gelesene Index und `index/db.json` aus dem frisch heruntergeladenen Archiv meldeten `2026-12-16T21:59:06Z` als letztes Änderungsdatum. `unzip -tq` bestätigte die Integrität des Archivs. Seine SHA-256 lautet `d82a544118d716854fe2e8a09956cab7cb8f952deda59885a927e3b4f271b5cc`. [Offizieller Datenbankindex](https://vuln.go.dev/index/db.json) · [Offizielles Datenbankarchiv](https://vuln.go.dev/vulndb.zip)

`govulncheck` 1.11.0 verwendete das frisch entpackte Archiv in allen drei Läufen. Die Quellcodeprüfungen liefen aus `apps/api` mit Go 1.26.12 im `PATH` und `CGO_ENABLED=0`. Die Binary-Prüfung lief aus dem Repository-Stamm. Die SHA-256 des Binarys entsprach der oben protokollierten Prüfsumme des Release-Builds.

| Befehl | Ergebnis |
| --- | --- |
| `CGO_ENABLED=0 govulncheck -db file:///tmp/radix45-online-20270102-vulndb -show verbose -test ./...` | Exit 0, `No vulnerabilities found` |
| `CGO_ENABLED=0 govulncheck -db file:///tmp/radix45-online-20270102-vulndb -show verbose -tags radix_release -test ./...` | Exit 0, `No vulnerabilities found` |
| `govulncheck -db file:///tmp/radix45-online-20270102-vulndb -show verbose -mode binary bin/radix` | Exit 0, `No vulnerabilities found` |

Jeder Lauf prüfte 25 Module einschließlich des Radix-Moduls sowie die Go-1.26.12-Standardbibliothek. Die Quellcodeanalyse bezog Testpakete ein.

**Die Freigabeempfehlung für Etappe 4.5 lautet GO.** Der ausstehende Online-Abgleich ist abgeschlossen. Die Empfehlung gilt für den geprüften Stand auf `feat/go-backend` und das dokumentierte macOS-arm64-Release-Binary.

## Etappe 4.6 · Ereignisse, historische Daten und Orte

Geprüfter Stand ist `feat/go-backend`, Go 1.26.12, sqlc 1.32.0, Node 24.10.0 und npm 11.6.0. Das Release-Binary ist Mach-O arm64 für macOS und trägt `radix_release`, `-trimpath` und `CGO_ENABLED=0`. Seine SHA-256 lautet `d2df8787a8a6aed15edb0153bb9726c3cf835698a47e02b7178e7eeb7149ed3c`.

| Prüfung | Befehl und beobachtetes Ergebnis |
| --- | --- |
| Go und lokale Prozessworkflows | `RADIX_RELEASE_BINARY="$PWD/bin/radix" CGO_ENABLED=0 go -C apps/api test -count=1 -v ./...` bestanden. `cmd/radix`, SQLite, `histdate` und HTTP-Suite erfolgreich. Die getrennten Projekt-, Personen- und Familienregressionen sowie der Ereignis- und Ortsworkflow liefen mit echten temporären Datenbanken. |
| Race Detector und Go-Vet | `CGO_ENABLED=1 go -C apps/api test -race -count=1 ./...` auf Darwin arm64 bestanden, einschließlich der HTTP-Suite und aller Prozessfälle. `CGO_ENABLED=0 go -C apps/api vet ./...`, `go -C apps/api vet -tags=radix_release ./...` und `go -C apps/api mod verify` erfolgreich. |
| Migrationen und SQLite | `TestUpgradeHistoricalDateProjection` prüfte Schema 4 → 5, unveränderte Altwerte, fehlende Projektionen und erneuten Start. Die Integritätsprüfung und Fremdschlüsselprüfung bestanden in der Datenbank-Suite, in allen drei Skalierungsfällen und nach dem Release-Neustart. `integrity_check` meldete `ok`, `foreign_key_check` blieb leer. |
| OpenAPI und Codegenerierung | `TestOpenAPIDocument` validierte Vertrag 1.0.0. Alle 47 Workflow-Beispiele bestanden die Vertragsvalidierung. `go -C apps/api generate ./internal/httpapi`, `npm run api:generate` und `npm run api:check` bestanden. Die Go-, TypeScript- und Legacy-Typen waren bytegleich. |
| sqlc | `apps/api/scripts/sqlc.sh compile` und `apps/api/scripts/sqlc.sh generate` bestanden. SHA-256-Vergleich der 14 generierten Go-Dateien bestätigte die identische Wiedererzeugung. |
| Authentifizierte Fachregression | `TestEventRouterResearchAndTimeline`, `TestPlaceRouterCRUDAndIsolation`, `TestInvalidHistoricalEventDateRollsBack`, `TestEventKeysetTiesAndPlaceCitationProtection` und `TestHistoricalDateContractExamplesOnRouter` bestanden. Die Tests verifizieren die 17 Etappenrouten, Ereignistypen und Hauptbezüge, ausgewählte und alternative Angaben, Quellen- und Befundherkunft, Cursor, Löschblocker, Projekttrennung, Rolle, Revision und Replay. Bekannte ausstehende Routen lieferten 503 und unbekannte 404. |
| Skalierung | `RADIX_EVENT_BENCH=1 CGO_ENABLED=0 go test -count=1 -v ./internal/database -run '^TestProductionEventQueryPlans$'` bestanden. 14 SQL-Abfragen, drei Größen, `EXPLAIN QUERY PLAN` und 21 warme Laufzeiten pro Abfrage. [Messwerte und Grenzen](../sqlite-verification.md#produktive-ereignis-und-ortsabfragen-in-etappe-46) |
| Release-Build und vollständiger Workflow | `npm run build:radix` mit den gepinnten npm-Paketen, danach `CGO_ENABLED=0 go -C apps/api build -trimpath -tags=radix_release -o ../../bin/radix ./cmd/radix` aus dem finalen Go-Stand. `TestEventWorkflowAcrossProcessRestart` startete genau dieses Binary zweimal. Der Workflow belegt Jahrespräzision, widersprüchliche Datierungen, republikanische Konkordanz, gemeinsame Ortsreferenz, Präferenzwechsel, konsistente Projektionen, Schutz, Replay und Integrität. Revision 11, 11 Auditzeilen. |
| GEDCOM | `python3 tests/gedcom/binary_fixtures.py`, `python3 tests/gedcom/check_fixtures.py`, `node tests/gedcom/independent_validator.cjs /tmp/radix-gedcom-validation` und `go test -count=1 -v tests/gedcom/stream_test.go` erfolgreich. Acht Binärartefakte, 30 Text-Fixtures, GEDZIP und Streaming mit 50.000 Personenmarkern geprüft. Zwölf Standarddateien waren im unabhängigen Validator ohne Diagnose. Zwei kodierungsabhängige Standard-Fälle liefen über Python. |
| Frontend | `npm run lint`, `npm run typecheck`, `npm run test`, Produktions-Build und Mock-Build bestanden. Vitest meldete 28/28 Tests in neun Dateien. Vite meldete den bekannten Hinweis zur Modul-Direktive `use no memo`. |
| Browser | **3/3 Release**, **1/1 Produktion** und **54/54 Mock** bestanden. Die Konfigurationen `playwright-report/stage42-config/local-isolated.config.ts`, `prod.config.ts` und `mock-isolated.config.ts` liefen mit `PLAYWRIGHT_BROWSERS_PATH=/tmp/radix-playwright`, `--retries=0` und `--single-process --in-process-gpu --disable-gpu`. Mock lief mit drei Workern, Release und Produktion mit je einem Worker. Getestet wurden 1440 × 900, 1280 × 800 und 390 × 844 mit den vorgesehenen Theme- und Interaktionsfällen. Der Mehrprozessstart scheiterte auf diesem Host an Mach-Port-IPC. `docker info` meldete vor und nach den Läufen den fehlenden Daemon-Socket. |
| Diff und Versionsgrenzen | `git diff --check` bestanden. Der Branch blieb `feat/go-backend`. Der bestehende REST-Vertrag, das Frontend und die SQLite-Migrationen 00001–00004 wurden unverändert reproduziert bzw. übernommen. |

### Aktuelle Sicherheitsprüfung für Etappe 4.6

Am 2. Januar 2027 wurden der offizielle Index und das Archiv frisch per HTTPS mit `Cache-Control: no-cache` abgerufen und mit `unzip -tq` geprüft. Der direkte Datenbankzugriff aus `govulncheck` scheiterte an lokaler DNS-Auflösung. Für den frischen Abruf wurde deshalb `curl --doh-url https://1.1.1.1/dns-query` verwendet. Index und Archiv gaben als aktuell veröffentlichten Datenbankstand `2026-12-16T21:59:06Z` an. Die SHA-256 des neu abgerufenen Archivs war `2a891a181d0cb0ea969c1c53e0f463eff366aafff51e0fad5972f3f2abab6b53`. [Offizieller Datenbankindex](https://vuln.go.dev/index/db.json) · [Offizielles Datenbankarchiv](https://vuln.go.dev/vulndb.zip)

| Analyse mit govulncheck 1.11.0 | Ergebnis |
| --- | --- |
| `CGO_ENABLED=0 govulncheck -db file:///tmp/radix46-vulndb-online -show verbose -test ./...` | Exit 0, `No vulnerabilities found` |
| `CGO_ENABLED=0 govulncheck -db file:///tmp/radix46-vulndb-online -show verbose -tags radix_release -test ./...` | Exit 0, `No vulnerabilities found` |
| `govulncheck -db file:///tmp/radix46-vulndb-online -show verbose -mode binary bin/radix` | Exit 0, `No vulnerabilities found` |

**GO für die Abnahme von Etappe 4.6.** Die Empfehlung gilt für den geprüften Branchstand und das dokumentierte macOS-arm64-Release. [Operationsmatrix, Umfang, Grenzen und vollständige Dateiliste](stage-4.6-operations.md)

## Etappe 4.7 · Quellen, Fundstellen, Transkriptionen, Belege und Zitatkontext

Geprüfter Stand ist `feat/go-backend` mit Go 1.26.12, sqlc 1.32.0, Node 24.10.0, npm 11.6.0 und SQLite 3.54.1. Das Release-Binary ist Mach-O arm64 für macOS mit `radix_release`, `-trimpath` und `CGO_ENABLED=0`. SHA-256 `a4a08bfa21fac56e266dfa85e9b41a935e284339275ef31fd7f1b9c8cda121f8`.

| Prüfung | Befehl und beobachtetes Ergebnis |
| --- | --- |
| Vollständige Go-Suite | `RADIX_RELEASE_BINARY="$PWD/bin/radix" CGO_ENABLED=0 go -C apps/api test -count=1 -v ./...` bestanden. 76 Top-Level-Tests bestanden. Der authentifizierte Router prüfte produktive Quellen-, Fundstellen-, Text-, Beleg- und Kontextoperationen, Rollen, Revision, Replay, Rollback, Projektisolation, Konflikt- und Sperrcodes, vorhandene Gruppen, Familienprojektionen und die bisherigen Fachoperationen. |
| Race Detector und Go-Vet | `CGO_ENABLED=1 go -C apps/api test -race -count=1 ./...` bestanden. `CGO_ENABLED=0 go -C apps/api vet ./...`, `go -C apps/api vet -tags=radix_release ./...` und `go -C apps/api mod verify` bestanden. |
| Migrations- und Integritätstests | `TestUpgradeSourcePaginationIndexes` prüfte Schema 5 → 6, zwei Neustarts, die beiden Indizes und vorhandene, belegte Originaltexte. Die frühere Auswertungssperre blieb gesetzt. Die DB-Suite, beide SQL-Messreihen und der Release-Workflow meldeten `integrity_check=ok` und ein leeres `foreign_key_check`. |
| OpenAPI | `TestOpenAPIDocument` und alle 47 Fälle in `TestWorkflowExamples` validierten Vertrag 1.0.0. `go -C apps/api generate ./internal/httpapi`, `npm run api:generate` und `npm run api:check` bestanden. Die Go-, TypeScript- und Legacy-Vertragsdateien waren bytegleich. Die neuen Router-Tests validierten ihre Antworten zusätzlich gegen die Vertragsdefinition. |
| sqlc | `apps/api/scripts/sqlc.sh compile` und `apps/api/scripts/sqlc.sh generate` bestanden. Die 16 Dateien des generierten Pakets waren nach der zweiten Generierung bytegleich. |
| SQLite-Leistung | `RADIX_SOURCE_BENCH=1 go -C apps/api test -count=1 -v ./internal/database -run '^TestProductionSourceQueryPlans$'` bestanden mit und ohne `RADIX_SOURCE_NO_ANALYZE=1`. 21 Abfragefälle je Größe, 100, 5.000 und 50.000 Personen und `EXPLAIN QUERY PLAN` bei 50.000. Die frühere Diagnose ohne Statistiken erreichte beim noch unoptimierten Kontextpfad das Testzeitlimit. Die beiden finalen Messreihen bestanden. [Befehle, Datenmengen, Pläne und Zeiten](../sqlite-verification.md#produktive-quellenabfragen-in-etappe-47) |
| CGO-freier Release-Build | `npm run build:radix` bestand mit `npm_config_offline=true` und dem lokalen npm-Cache. Der erste Installationslauf im Sandbox-Standardcache war fehlgeschlagen. Nach der finalen SQL-Änderung bestand `CGO_ENABLED=0 go -C apps/api build -trimpath -tags=radix_release -o ../../bin/radix ./cmd/radix` mit denselben eingebetteten Produktions-Assets. `go version -m bin/radix` bestätigte Tags und CGO-Status. |
| GEDCOM-Fixtures | `python3 tests/gedcom/binary_fixtures.py`, `python3 tests/gedcom/check_fixtures.py`, `node tests/gedcom/independent_validator.cjs /tmp/radix-gedcom-validation` und `go test -count=1 -v tests/gedcom/stream_test.go` bestanden. Acht Binärartefakte, 30 Text-Fixtures, GEDZIP und Streaming mit 50.000 Personenmarkern. Zwölf im unabhängigen Validator geprüfte Standarddateien blieben ohne Diagnose. Zwei kodierungsabhängige Standarddateien wurden über Python geprüft. |
| Frontend | `npm run lint`, `npm run typecheck`, `npm run test`, `npm run build` und `npm run build:mock` bestanden nach Wiederherstellung der Lockfile-Installation. Vitest meldete 28/28 Tests in neun Dateien. Vite meldete den bekannten Hinweis zur Modul-Direktive `use no memo`. |
| Browser | **3/3 Release**, **1/1 Produktion**, **54/54 Mock**, jeweils ohne Retries. Die Etappen-Konfigurationen unter `apps/web/playwright-report/stage42-config/` liefen mit `PLAYWRIGHT_BROWSERS_PATH=/tmp/radix-playwright` und `--single-process --in-process-gpu --disable-gpu`. Release und Produktion nutzten jeweils einen Worker, die Mock-Suite drei. Die Prüfungen deckten 1440 × 900, 1280 × 800 und 390 × 844 samt Themes, Navigation, Tastatur- und Forschungsworkflows ab. `docker info` meldete vor und nach den Läufen den fehlenden Daemon-Socket. Die Abnahme verwendet natives Chromium auf macOS arm64. |
| Diff und Versionsgrenzen | `git diff --check` bestanden. Die Änderungen liegen auf `feat/go-backend`. Vertrag, Frontend, Lockfiles und Migrationen 00001–00004 wurden unverändert übernommen. Migration 6 erweitert das Schema additiv. |

### Release-Ablauf mit lokaler Sitzung

`TestSourceWorkflowAcrossProcessRestart` startete das finale Binary zweimal auf Loopback. Nach dem Austausch eines Einmal-Links gegen die lokale Sitzung wurden ein Projekt, zwei Personen, ein Familienverband und ein Geburtsereignis mit Datum und Ort angelegt. Zwei Quellen, zwei Fundstellen und zwei unverändert gespeicherte Unicode-Mehrzeilentexte lieferten fünf gerichtete Belegzuordnungen für Datumsangaben, Ort und Elternschaft. Die zweite Datierung wurde mit Initialbeleg und `supersedesId` aufgenommen. Eine Fundstelle stützte das ursprüngliche Datum und widersprach der Alternative. Der getrennte Präferenzbefehl wählte die alternative Datierung. Personenprofil, Zeitleiste und Ereignisdetail stimmten überein. Das Löschen der belegten Fundstelle ergab `409 delete_blocked`.

Nach geordnetem Neustart ergaben alle gelesenen Projektionen denselben Inhalt. Der Replay der zweiten Aussageanlage lieferte dieselbe `201`-Quittung und `Location` bei der ursprünglichen Vorrevision. Die SQLite-Datei enthielt zwei Quellen, zwei Fundstellen, zwei Transkriptionen, fünf Belege und zwei geschützte Datumsvarianten. Die finale Revision 18 entsprach 18 Auditzeilen. `PRAGMA integrity_check` meldete `ok` und `PRAGMA foreign_key_check` lieferte keine Zeile.

### Aktuelle Sicherheitsprüfung für Etappe 4.7

Am 2. Januar 2027 wurden der offizielle Index und das Archiv frisch über HTTPS mit `Cache-Control: no-cache` abgerufen. Der direkte DNS-Abruf schlug auch nach der Freigabe fehl. Der dokumentierte DNS-over-HTTPS-Abruf über `curl --doh-url https://1.1.1.1/dns-query` war erfolgreich. Index und Archiv meldeten `2026-12-16T21:59:06Z` als veröffentlichten Datenbankstand. `unzip -tq` bestätigte die Integrität des Archivs. Seine SHA-256 lautet `2a891a181d0cb0ea969c1c53e0f463eff366aafff51e0fad5972f3f2abab6b53`. [Offizieller Datenbankindex](https://vuln.go.dev/index/db.json) · [Offizielles Datenbankarchiv](https://vuln.go.dev/vulndb.zip)

| Analyse mit govulncheck 1.11.0 | Ergebnis |
| --- | --- |
| `CGO_ENABLED=0 govulncheck -db file:///tmp/radix47-vulndb-online -show verbose -test ./...` | Exit 0, kein Befund |
| `CGO_ENABLED=0 govulncheck -db file:///tmp/radix47-vulndb-online -show verbose -tags radix_release -test ./...` | Exit 0, kein Befund |
| `govulncheck -db file:///tmp/radix47-vulndb-online -show verbose -mode binary bin/radix` | Exit 0, kein Befund |

**GO für die Abnahme von Etappe 4.7.** Die Empfehlung gilt für den geprüften Branchstand und das dokumentierte macOS-arm64-Release. [Abschlussbericht, Operationsmatrix und Dateiliste](stage-4.7-operations.md)

## Etappe 4.8.1 · Storage-Architektur und Medienkonzept

2. Januar 2027, Branch `feat/go-backend` (Ausgangsstand nach Freigabe von Etappe 4.7). Prüfhost macOS arm64, lokale Go-Toolchain `go1.27.5` (`GOTOOLCHAIN=local`, kompatibel zu `go 1.26.12` in `apps/api/go.mod`), `sqlc v1.32.0`, Node `24.10.0`, npm `11.6.0`. Es wurden **keine** produktiven Dateien unter `apps/` oder `openapi/` verändert und **keine** neuen Abhängigkeiten oder systemweiten Pakete installiert.

### Isolierte Machbarkeitsproben (`tests/storage/probe_test.go`)

Die eigenständige Prüfsuite nutzt ausschließlich die Go-Standardbibliothek, synthetisch generierte mehrseitige PDFs (bis 25 MiB) und temporäre Verzeichnisse.

| Prüfung | Befehl | Beobachtetes Ergebnis |
| --- | --- | --- |
| Storage-Machbarkeitsproben (`CGO_ENABLED=0`) | `GOTOOLCHAIN=local GOCACHE=/tmp/radix-go-build CGO_ENABLED=0 go test -count=1 -v tests/storage/probe_test.go` | **Bestanden (0,497 s).** Alle 5 Testgruppen grün: `LocalFS_osOpenRoot` und `S3_PathStyle_WireProbe` (`Put`, `IfNotExists`-Überschreibschutz, paralleler Race mit genau 1 Gewinner und 5 Konflikten, Größen-/SHA-256-Abwehr, `Open`, `OpenRange` inkl. `ErrInvalidRange`, `ListPrefix`-Pagination, idempotentes `Delete`), `TestLocalFSSymlinkAndTraversalProtection` (`os.OpenRoot` blockiert Symlink-Ausbruch; `validateKey` blockiert Traversal/NUL/Backslash/fremde Präfixe), `TestHTTPRangeEndpointForPDFViewer` (`206 Partial Content`, `Accept-Ranges: bytes`, `Content-Range`, `416`, `Content-Disposition: attachment`, `nosniff`, `no-store`), `TestInterruptedOperationsAndJournalRecovery` (Kontextabbruch mitten im Stream, erfolgreicher `Put` + fehlgeschlagener SQLite-Commit → Orphan-Bereinigung, transienter S3-Delete-Ausfall + Retry bis `done`), `TestStreamingResourceMeasurement`. |
| Race Detector auf Machbarkeitsproben | `GOTOOLCHAIN=local GOCACHE=/tmp/radix-go-build CGO_ENABLED=1 go test -race -count=1 tests/storage/probe_test.go` | **Bestanden (1,634 s).** Keine Data Races bei parallelem `PutIfAbsent` und Streaming-Pipe. |
| Ressourcenmessung (25-MiB-PDF-Streaming) | `TestStreamingResourceMeasurement` in `tests/storage/probe_test.go` | **Bestanden.** Synthetisches 50-Seiten-PDF (`26.224.777` Bytes): `Put = 39,22 ms`, vollständiger Streaming-Download mit SHA-256 = `13,584 ms`, einzelner 64-KiB-PDF.js-Range-Abruf am Dateiende = `84 µs`, `TotalAllocDelta = 78 KiB` (nachgewiesen konstantes $O(1)$-Speicherprofil). |
| Live-Test mit **AWS SDK for Go v2 + SeaweedFS-Docker-Container** | — | **Nicht durchgeführt (offen für Etappe 4.8.4).** Im Sandbox-Prüfumfeld sind weder der Docker-Daemon (`/var/run/docker.sock`: nicht zulässig / kein aktiver Daemon) noch der Netzwerkabruf externer Go-Module (`github.com/aws/aws-sdk-go-v2`) verfügbar; zudem soll `apps/api/go.mod` in Etappe 4.8.1 bewusst unverändert bleiben. Die S3-Path-Style-Wire-Semantik (`PUT`/`If-None-Match: *`/`x-amz-checksum-sha256`/`HEAD`/`GET Range`/`DELETE`/`ListV2`/Fault-Injection) wurde stattdessen deterministisch über einen lokalen In-Process-HTTP-Testserver verifiziert. |

### Bestehende Regressionstests (Nachweis unveränderter produktiver Basis)

| Prüfung | Befehl | Beobachtetes Ergebnis |
| --- | --- | --- |
| Go-Modul, Vet & interne Backend-Suite | `GOTOOLCHAIN=local GOMODCACHE=/tmp/radix-go-mod GOCACHE=/tmp/radix-go-build CGO_ENABLED=0 go -C apps/api mod verify && ... go vet ./... && ... go test -count=1 ./internal/...` | **Bestanden.** `all modules verified`, `go vet` fehlerfrei; `internal/database` (2,646 s), `internal/histdate` (0,645 s) und `internal/httpapi` (3,963 s, inkl. 47/47 OpenAPI-Beispiele und aller 76 produktiven Routen) vollständig grün. *(Hinweis: `cmd/radix`-Loopback-Prozesstests wurden wegen Sandbox-Socket-Restriktion nicht erneut gestartet; `apps/` blieb nachweislich bytegleich zu `HEAD`.)* |
| sqlc | `cd apps/api && ./scripts/sqlc.sh compile` | **Bestanden.** Alle SQL-Abfragen kompilieren gegen Schema 6. |
| GEDCOM-Fixtures & Validator | `python3 tests/gedcom/binary_fixtures.py && python3 tests/gedcom/check_fixtures.py && GOTOOLCHAIN=local GOCACHE=/tmp/radix-go-build CGO_ENABLED=0 go test -count=1 tests/gedcom/stream_test.go && node tests/gedcom/independent_validator.cjs /tmp/radix-gedcom-validation` | **Bestanden.** 8 Binärartefakte, 30 Fixtures, GEDZIP-CRC, 50k-Stream-Probe und 12/12 Standarddateien ohne Diagnosen in `@domorium/validator 2.4.0`. |
| Frontend (`apps/web`) | `cd apps/web && npm run lint && npm run typecheck && npm run api:check && npm run test && npm run build` | **Bestanden.** ESLint, TypeScript, OpenAPI-Typen (v1 & Legacy), **28/28** Vitest-Tests in 9 Dateien und Vite-Produktions-Build fehlerfrei (bekannter Hinweis `use no memo` unverändert). |
| Änderungsabgrenzung & Whitespace | `git diff --exit-code HEAD -- apps openapi && git diff --check` | **Bestanden** (siehe Abschlusskontrolle). Keine produktiven Code-, Schema-, OpenAPI- oder Lockfile-Änderungen. |

**Empfehlung für Etappe 4.8.1: CONDITIONAL GO für die Freigabe der Architektur und den Start von Etappe 4.8.2 (Forschungsnotizen)** — mit ausdrücklicher Freigabe der ADRs `0013`/`0014` und der additiven Schema-/OpenAPI-Punkte `S-01`–`S-03` / `A-01`–`A-05` vor Beginn von Etappe 4.8.3 sowie Vorbehalt der Live-SeaweedFS-/AWS-SDK-v2-Integrationstests in Etappe 4.8.4.
