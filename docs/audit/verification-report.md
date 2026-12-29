# Abschließendes technisches Prüfprotokoll · Etappe 3.5

**Datum:** 29. Dezember 2026 · **Branch:** `feat/data-model` (Ausgangscommit `ca05cf0`)  
**Host-Umgebung:** macOS 26.6 (Build `25G5052e`, arm64) · Go `1.26.1 darwin/arm64` · Node.js `v24.10.0` · npm `11.6.0` · Python `3.10.4` (SQLite `3.51.0`) · Docker Engine `29.0.1` (8 CPUs, ~6 GiB RAM)

Alle unten aufgeführten Ergebnisse stammen aus **tatsächlich in Etappe 3.5 ausgeführten Läufen**. Nicht ausführbare Prüfungen sind ausdrücklich als **offen** gekennzeichnet.

---

## 1. Gesamtübersicht der ausgeführten Prüfungen (§22)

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

## 2. Empirische Speicheraufschlüsselung bei 50.000 synthetischen Personen

Gemessen per `dbstat` in `TestAuditStorageBreakdown` (SQLite `3.54.1`, `fillSyntheticProject(50000)`, nach `ANALYZE` und `PRAGMA wal_checkpoint(TRUNCATE)`):

| Tabelle | Zeilen | Tabelle (MiB) | Indizes (Anz.) | Indizes (MiB) | Summe (MiB) |
| --- | ---: | ---: | ---: | ---: | ---: |
| `assertions` | 204.998 | 47,66 | 15 | 164,62 | **212,28** |
| `questions` | 194.998 | 26,31 | 8 | 111,16 | **137,47** |
| `events` | 50.000 | 6,26 | 6 | 18,68 | **24,94** |
| `evidence` | 60.000 | 7,63 | 2 | 15,36 | **22,99** |
| `citations` | 50.000 | 6,53 | 3 | 13,44 | **19,97** |
| `historical_dates` | 60.000 | 7,84 | 2 | 8,32 | **16,16** |
| `persons` | 50.000 | 4,26 | 2 | 6,92 | **11,18** |
| Übrige 10 befüllte Tabellen (`report_*`, `notes`, `families`, `sources` usw.) | 35.005 | 5,53 | 49 | 11,03 | **16,56** |
| **Gesamt** | **704.999** | **112,02 (24,3 %)** | **87** | **349,53 (75,7 %)** | **461,55** |

Nach `VACUUM`: **423,09 MiB** (443.645.952 Bytes; 45,50 MiB zuvor ungenutztes Seiten-Padding innerhalb der 4-KiB-Seiten).

---

## 3. Verifizierte Dateien & Änderungen in Etappe 3.5

In Etappe 3.5 wurden **keine** Änderungen an `apps/api`, `apps/web`, `openapi/` oder `tests/` vorgenommen (alle produktiven/freigegebenen Schema- und Vertragscodes sind bytegleich zu Commit `ca05cf0`). Die isolierten Prüfdateien `dbstat_probe_test.go` und `trigger_bypass_probe_test.go` wurden ausschließlich außerhalb des Repositories im Scratch-Verzeichnis per `go test -overlay` ausgeführt.

Erstellte bzw. aktualisierte Dokumentationsdateien:
- Neu: `docs/audit/architecture-review.md`
- Neu: `docs/audit/traceability-and-contracts.md`
- Neu: `docs/audit/security-and-operations.md`
- Neu: `docs/audit/gedcom-decisions.md`
- Neu: `docs/audit/roadmap-and-testing.md`
- Neu: `docs/audit/verification-report.md`
- Neu: `docs/decisions/0012-sicherheit-und-lokale-sitzung.md`
- Aktualisiert: `README.md`, `docs/development-log.md`
