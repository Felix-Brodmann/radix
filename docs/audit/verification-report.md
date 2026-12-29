# Abschließendes technisches Prüfprotokoll · Etappe 3.5 & Etappe 4.0

**Datum:** 29. Dezember 2026 · **Branch:** `feat/data-model` (Basiscommit `ca05cf0`, aktualisiert nach Korrekturpaket Etappe 4.0)
**Host-Umgebung:** macOS 26.6 (Build `25G5052e`, arm64) · Go `1.26.1 darwin/arm64` · Node.js `v24.10.0` · npm `11.6.0` · Python `3.10.4` (SQLite `3.51.0`) · Docker Engine `29.0.1` (8 CPUs, ~6 GiB RAM)

Alle unten aufgeführten Ergebnisse stammen aus **tatsächlich ausgeführten Läufen**. Nicht automatisch behebbare Befunde (insb. lokales Go-Patch-Update `go1.26.1` → `go1.26.12+`) sind ausdrücklich als **offen** gekennzeichnet.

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
