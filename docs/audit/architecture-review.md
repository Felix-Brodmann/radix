# Abschließender Architekturprüfbericht & Abschlussbericht Etappe 3 (aktualisiert in Etappe 4.0)

**Stand:** 29. Dezember 2026 (Etappe 3.5 abgeschlossen; Korrekturpaket Etappe 4.0 umgesetzt) · **Branch:** `feat/data-model` · **Prüfrolle:** Unabhängiger Senior Software Architect / Reviewer
**Ursprüngliches Audit-Urteil (Etappe 3.5):** **CONDITIONAL GO**
**Aktueller Stand nach Etappe 4.0:** **GO für Etappe 4.1** *(alle sechs hohen Audit-Risiken R-01 bis R-06 sowie R-09, R-10 und R-15 wurden im Schema/Vertrag behoben bzw. über ADR 0012 freigegeben; verbleibende Implementierungsrisiken betreffen reguläre Umsetzungsaufgaben ab Etappe 4.1 bzw. das empfohlene Go-Patch-Update `go1.26.12+` vor Release).*

> **Kernurteil:** Die fachliche und technische Grundarchitektur von Radix ist domänengerecht, relational stark abgesichert und für die Zielgruppe (1–10 Nutzer, local-first mit optionalem kleinem Serverbetrieb) ohne Microservice- oder Infrastruktur-Overengineering entworfen. Sämtliche in Etappe 3.5 aufgedeckten Ebenenbrüche (`Assertion.supersedesId`, `ProjectActivity` vs. `AuditEntry`, `person_redirect` & `focus_person_id`, `portraitMediaId`-Projektion, `audit_by_operation_id`-Index, redundanter `questions`-Autoindex, `listPlaceHierarchies`, `sqlc`-Pinning) wurden in Etappe 4.0 über die additive Migration `00002_audit_refinements.sql`, die OpenAPI-Bereinigung und Regressionstests behoben.

**Begleitdokumente dieser Etappe 3.5:**

- [Architekturübergreifende Traceability-Matrix, Schema-, Vertrags- & Berechtigungsprüfung](traceability-and-contracts.md)
- [Threat Model, Sicherheitsanforderungen Etappe 4, Datenschutz & Betrieb/Backup/Restore](security-and-operations.md)
- [Konkretisierung offener GEDCOM-Architekturentscheidungen](gedcom-decisions.md)
- [MVP-Abgrenzung, Backend-Plan (Etappe 4), Frontend-Plan (Etappe 5) & Teststrategie](roadmap-and-testing.md)
- [Abschließendes technisches Prüfprotokoll](verification-report.md)
- [ADR 0012 · Loopback-Sicherheit, lokale Sitzung und Dateijournal-Grenze (freigegeben in Etappe 4.0)](../decisions/0012-sicherheit-und-lokale-sitzung.md)

---

**Nachtrag Etappe 4.6:** R-07 ist für die Monatskonvention des MVP bearbeitet. Die feste hebräische Slotbelegung, die historisch begrenzte republikanische Konkordanz und der Umgang mit fehlender Deutung sind implementiert und geprüft. Die Aspekte zur GEDCOM-Inklusivität gehören zur Freigabe von Etappe 6. [Kalenderkonventionen](../historical-dates.md)

## 1. Gesamtbewertung nach den zwölf Prüfkriterien

| Kriterium | Bewertung | Begründung auf Basis nachgewiesener Befunde |
| --- | --- | --- |
| Fachliche Konsistenz | **Stark** | Trennung von Entitätsanker, Fachfrage, typisierter Aussage, gerichteter Belegbewertung (`evidence`), Befundgruppe (`report_groups`) und Präferenz löst zentrale genealogische Probleme ohne stillen Datenverlust. Alle 12 Modellierungsfälle sind im Schema abbildbar. |
| Relationale Integrität | **Sehr stark (mit Detailbefunden)** | 31 STRICT-Tabellen, projektgebundene zusammengesetzte FKs, 11 Trigger. Unabhängiger Test bestätigt: selbst `ON UPDATE CASCADE` auf `assertions.subject_person_id` löst den Zyklustrigger `preferred_ancestry_update` aus (kein Bypass). Kleinere Lücken: leere `start_era=''`, Whitespace-`place_text`, leeres `place_parts='[]'`, fehlender `audit_log(operation_id)`-Index, unlöschbare Merge-Ziele. |
| API-Konsistenz | **Stark (nach Bereinigung 4.0)** | 120 Operationen auf 64 Pfaden, einheitliche RFC-9457-Probleme, konsistente Header und Cursor-Paginierung. Alle in Etappe 3.5 aufgedeckten Brüche (`Assertion.supersedesId`, `portraitMediaId`-Projektion, `ProjectActivity` vs. `AuditEntry`, `ObjectKind: person_redirect`, `listPlaceHierarchies`, `CacheControlNoStore`/`Allow`/`Problem405`) wurden in Etappe 4.0 behoben. |
| Sicherheit | **Konzeptionell stark, Umsetzung ab 4.1** | Same-Origin-Cookie, Host/Origin-Prüfung, Projektisolation und Medien-Dateipfadregeln sind in [ADR 0012](../decisions/0012-sicherheit-und-lokale-sitzung.md) konsolidiert und in Etappe 4.0 grundsätzlich freigegeben; produktive Middleware & Sicherheitstests folgen in Etappe 4.1. |
| Datenschutz | **Konservativ solide, Felder ab Etappe 6** | `Cache-Control: no-store`, konservativer Lebensstatus-Ansatz und Ausschluss von Originalen/Audit aus Standardexporten sind sinnvoll. Explizite Lebensstatus- und Vertraulichkeitsfelder bleiben bewusst bis Etappe 6 zurückgestellt. |
| Performance | **Gut für Kernabfragen, Filterindizes ab 4.4/4.10** | Indizierte Kernabfragen bei 50.000 Personen im Sub-Millisekundenbereich (`ListPersons` 107 µs, `PreferredLifeFacts` 342 µs, `ListAncestors` 142 µs, `FindAuditByOperationId` 29 µs, `ResolvePersonPortrait` 65 µs auf Schema v2). Durch Entfernen des ungenutzten `questions`-Autoindex in Migration `00002` sank die 50k-Datenbank auf **443,89 MiB** (**74,8 %** Indizes / 331,88 MiB). Indizes für `GET /persons?sort=name`, `birthPlaceId` und `missingBirthDate` werden in Etappe 4.4/4.10 anhand realer Abfragen gemessen. |
| Wartbarkeit | **Gut (mit Komplexitätsrisiko in 2 Bereichen)** | Klare Modulstruktur, einheitliche Codegenerierung (`oapi-codegen`, `openapi-typescript`, `sqlc`). Hauptkomplexitätstreiber: 120 API-Operationen und die `assertions`-Sammeltabelle mit komplexer CHECK-Matrix sowie der Merge-Konfliktlöser. |
| Testbarkeit | **Sehr stark** | Reale temporäre SQLite-DBs, 47 OpenAPI-Workflow-Beispiele (nach Etappe 4.0) mit Request-/Response-Validierung, 30 GEDCOM-Fixtures, 28 Vitest- und 54 Playwright-Tests. `sqlc v1.32.0` ist seit Etappe 4.0 über `apps/api/scripts/sqlc.sh` gepinnt; nativer macOS-Playwright-Start bleibt defekt (Container-Workaround dokumentiert). |
| Implementierbarkeit | **Gut bei strikter Priorisierung** | Alle 120 Operationen auf einmal wären für Etappe 4 zu groß. Mit der abgeglichenen vertikalen Schnitt- und MVP-Priorisierung (88 MVP-Operationen + 4 optionale = 92 im MVP-Durchstich, 24 MVP+ nachgelagert, 4 in Etappe 8) gut in Go beherrschbar. |
| Angemessene Komplexität | **Überwiegend angemessen, punktuell überdimensioniert** | Technologieauswahl bewusst schlicht (kein Redis, kein Postgres, keine Microservices). Überdimensionierung liegt primär in der **vorab festgeschriebenen Breite von 120 REST-Operationen** (z. B. 16 Orts- und 38 Forschungs-Endpunkte inkl. kompletter CRUD-Subressourcen für `holdings`, `transcriptions`, `place_hierarchies`, `report_groups`, obwohl vieles im ersten Release noch kaum UI-Workflows hat) und in der Index-Dichte von `questions`/`assertions`. |
| GEDCOM-Kompatibilität | **Sehr durchdacht** | Normtreue gegen 5.5.1+Errata und 7.0.18, ehrliche Verlustmatrix, strikte Trennung von Originalerhalt, Fachprojektion und nativem Backup. Sechs offene Erweiterungspunkte (Originale, Jobs, Dateijournal, Datumsgrenzen, Datenschutz, REST) sind in [gedcom-decisions.md](gedcom-decisions.md) konkretisiert. |
| Betriebsfähigkeit | **Gut vorbereitet, Dateijournal klären** | WAL, FK pro Verbindung, `busy_timeout`, `synchronous=FULL`, `SetMaxOpenConns(1)` für Writer und konsistentes Backup-Konzept sind plausibel. Das Dateijournal für Medien/Import-Wiederanlauf sowie die konsistente DB+Medien-Backup-Schnittlinie sind vor produktiver Medien- und Backup-Freigabe zu konkretisieren. |

---

## 2. Kritische Prüfung der Architekturebenen

### 2.1 Domänenmodell (§6)

**Stärken:**
- Die Trennung zwischen stabiler Entitätsidentität (`persons`, `events`, `families`, `partnership_episodes`), Vergleichsrahmen (`questions`), konkreter Deutung (`assertions`), gerichteter Quellenbewertung (`evidence` mit `supports`/`contradicts`/`mixed`/`unassessed`) und gemeinsamer Überlieferungspassage (`report_groups`/`report_members`) verhindert stilles Überschreiben widersprüchlicher Forschung.
- Präferenzwechsel ändern ausschließlich `is_preferred` (bzw. `is_display_name`) und protokollieren den Grund im Audit; sämtliche Alternativen, Belege und Befundgruppen bleiben erhalten. Auswirkungen auf Lebensdaten (`event_facts`), Stammbaum (`preferred_parent_edges`), Zeitleisten, Suche und GEDCOM-Export sind deterministisch aus denselben Präferenzflags abgeleitet.
- Gemeinsam überlieferte Angaben (z. B. Geburtsdatum aus Urkunde A, Geburtsort aus Urkunde B) bleiben über `report_groups`/`report_members` und `mixedReportOrigins` nachvollziehbar, selbst wenn bevorzugte Einzelwerte aus verschiedenen Befundgruppen stammen.

**Schwächen und Grenzfälle:**
1. **Ungeklärte Nachfolgebeziehung (`supersedes_id`):** Das Domänenmodell ([domain-model.md:56](../domain-model.md)) verlangt, dass inhaltliche Änderungen an belegten Aussagen eine neue Aussage mit optionalem Nachfolgeverweis erzeugen. Das relationale Schema hat dafür aber keine Spalte angelegt; der REST-Vertrag liest das Feld `supersedesId` dennoch auf jeder Aussage aus `audit_log.change_json` ([rest-api.md:102](../rest-api.md)). Das ist ein Modell-zu-Schema-Bruch (siehe Risiko **R-01**).
2. **Biologische Vollständigkeit (`bio_coverage`) bei komplexen Konstellationen:** Die Definition von `full`/`half` in `ListBiologicalSiblings` prüft starr `count(*) = 2` biologische Eltern + `bio_coverage = 1`. Das ist fachlich korrekt und sicher für Standardfälle (bei abweichender Elternzahl wird vorsichtig `shared_parent` gemeldet), erfordert aber strikte Go-Disziplin: Jede Mutation an einer bevorzugten biologischen Elternschaft (einschließlich Merge und `changePreferences`) muss `bio_coverage` atomar mitprüfen oder zurücksetzen, da SQLite diese Regel nicht erzwingt.
3. **Historische Datums-Kalendersemantik:** Die Kalenderkennungen `hebrew` und `french_republican` nutzen im Schema `month BETWEEN 1 AND 13`, aber weder Domänenmodell noch Schema noch OpenAPI legen fest, welche Monatsnummer welchem hebräischen Schaltmonat (`Adar I`/`Adar II`, Jahresbeginn Tishrei vs. Nisan) bzw. den republikanischen Ergänzungstagen (Sansculottides) entspricht (Risiko **R-07**).
4. **Dauerhafte Namens- und Lebensstatus-Lücken:** Personen haben noch keinen expliziten Lebensstatus (`living`/`deceased`/`unknown`) und keine Vertraulichkeitsmarkierung. Bis Etappe 6 muss die Anwendung konservativ allein aus Todesereignissen ableiten.

### 2.2 SQLite-Schema – Bewertung der 31 STRICT-Tabellen (§7)

Das Schema (`apps/api/internal/database/migrations/00001_initial.sql`) umfasst **31 STRICT-Tabellen**, **2 Views** (`preferred_parent_edges`, `event_facts`), **72 explizite Indizes** (plus ~55 PK-/UNIQUE-Autoindizes) und **11 Trigger**. Die vollständige Tabellenprüfung steht in [traceability-and-contracts.md](traceability-and-contracts.md#2-prüfung-des-sqlite-schemas-31-strict-tabellen).

**Bewertung der Tabellenanzahl und Normalisierung:**
- **Keine unnötige Tabellenaufblähung:** Alle 31 Tabellen bilden echte, fachlich abgrenzbare Konzepte ab (3 Betriebs-/Rechtetabellen, 8 Kern-/Aussagetabellen, 4 Zeit-/Ort-Tabellen, 7 Quellen-/Befundtabellen, 5 Medien-/Notiz-/Kontexttabellen, 2 Herkunftstabellen, 2 Audit-/Redirect-Tabellen). Eine Zusammenlegung würde entweder projektbezogene Fremdschlüssel oder Normalisierung zerstören.
- **Zentrale Entwurfsentscheidung (`assertions` als Single-Table-Inheritance mit CHECK-Maske):** Für SQLite ist diese Entscheidung gegenüber 10 vertikalen Untertabellen vertretbar, weil `evidence`, `note_links`, `report_members` und `external_identifiers` ein einziges referenzielles Ziel `(project_id, id)` benötigen und `preferred_parent_edges` sowie `assertions_name_search` ohne Cross-Table-Joins indizierbar sind. **Preis:** 30 Spalten (viele NULL pro Zeile), ein 25-zeiliger CHECK-Verbund und **15 Indizes** auf einer Tabelle.
- **Verifizierte Trigger-Sicherheit:** Unsere isolierte Probe (`TestAuditCascadeTriggerBypass`) gegen SQLite 3.54.1 wies nach, dass `UPDATE questions SET person_id = ...` via `ON UPDATE CASCADE` auf `assertions.subject_person_id` den Trigger `preferred_ancestry_update` **tatsächlich auslöst** und einen entstehenden Zyklus mit `SQLITE_CONSTRAINT_TRIGGER (1811)` abweist. Kein DB-Bypass auf diesem Pfad!
- **Nachgewiesene Schema-Schwächen:**
  1. **Unreferenzierte `UNIQUE (project_id, id)`-Constraints:** 9 Tabellen deklarieren `UNIQUE (project_id, id)` ohne eingehenden FK auf dieses Tupel (`questions`, `holdings`, `transcriptions`, `report_groups`, `citation_context`, `note_links`, `media_links`, `external_identifiers`, `person_redirects`). Insbesondere auf `questions` belegt `sqlite_autoindex_questions_2` bei 50.000 Personen **17,66 MiB** ohne FK-Nutzen (jeder Zugriff über `(project_id, id)` könnte den vorhandenen PK `id` oder `UNIQUE(project_id, id, kind)` nutzen).
  2. **Nahezu redundante Indizes auf `assertions`:** `sqlite_autoindex_assertions_3 (project_id, question_id, id)` (26,43 MiB bei 50k, für `report_members`-FK) und `assertions_by_question (project_id, question_id, is_preferred DESC, id)` (26,46 MiB bei 50k) speichern fast dieselben 205.000 Zeilen doppelt (**52,89 MiB** allein für diese zwei Indizes!).
  3. **Fehlender Index auf `audit_log(operation_id)`:** `POST /trees` prüft `Operation-Id` installationsweit ohne `project_id` ([rest-api.md:38](../rest-api.md)), aber `audit_log` hat nur `UNIQUE(project_id, operation_id)` → Full Table Scan von `audit_log` (Risiko **R-05**).
  4. **Drei verifizierte CHECK-Feinlücken** (getestet in `TestAuditCascadeTriggerBypass`): `historical_dates.start_era = ''` (und `end_era`), `assertions.place_text = '   '` (nur Whitespace) und `assertions.place_parts = '[]'` (leeres JSON-Array ohne `place_id`/`place_text`) werden von SQLite akzeptiert. Risiko gering, da Go am API-Rand validiert, aber als DB-Lücke zu dokumentieren.
  5. **Fehlende Spalten für Vertrag/Folgeetappen:** `assertions.supersedes_id` (R-01), Porträtmarkierung (R-04), sowie später in Etappe 6 die GEDCOM-Erweiterungen (Originale, Jobs, Dateijournal, Lebensstatus/Vertraulichkeit, BEF/AFT-Inklusivität).

### 2.3 SQL-Abfragen, Performance und Analyse der 462 MiB Datenbankgröße (§8)

**Empirische Aufschlüsselung der Datenbankgröße (neu gemessen mit `dbstat` in Etappe 3.5):**

Die bisherige Messung aus Etappe 3.2 nannte 461,55 MiB bei 50.000 synthetischen Personen ohne Ursachenaufschlüsselung. Eine isolierte `dbstat`-Auswertung (per `go test -overlay` gegen dieselbe `fillSyntheticProject`-Fixture, SQLite 3.54.1, 4-KiB-Seiten) ergibt:

| Messgröße (50.000 synthetische Personen, SQLite 3.54.1) | Schema v1 (vor 00002) | Schema v2 (nach 00002) | Veränderung / Anteil (v2) |
| --- | ---: | ---: | --- |
| Dateigröße nach `ANALYZE` + WAL-Checkpoint | 461,55 MiB (483.966.976 B) | **443,89 MiB** (465.453.056 B) | **−17,66 MiB (−3,8 %)** · 100,0 % |
| Dateigröße nach `VACUUM` | 423,09 MiB (443.645.952 B) | **407,59 MiB** (427.384.832 B) | **−15,50 MiB** · 91,8 % von v2 (−8,2 % Padding) |
| Zeilen gesamt (alle Tabellen) | 704.999 (14,1 / Person) | **705.003** (14,1 / Person) | +4 Seed-Zeilen (Media/Audit/Goose) |
| Reine Tabellendaten (B-Trees) | 112,02 MiB (24,3 %) | **112,01 MiB** | **25,2 %** |
| Indizes gesamt (explizit + Autoindizes) | 349,53 MiB (75,7 %) | **331,88 MiB** | **−17,65 MiB** · **74,8 %** |
| davon `assertions` (Tabelle + Indizes: 15 → 16) | 47,66 + 164,62 = 212,28 MiB (46,0 %) | **47,66 + 164,63 = 212,29 MiB** | **47,8 %** (inkl. leerem `assertions_by_supersedes`) |
| davon `questions` (Tabelle + Indizes: 8 → 7) | 26,31 + 111,16 = 137,47 MiB (29,8 %) | **26,31 + 93,49 = 119,80 MiB** | **−17,67 MiB** · **27,0 %** |
| Summe `assertions` + `questions` | 349,75 MiB (75,8 %) | **332,09 MiB** | **74,8 %** |
| Ungenutzter Platz innerhalb der 4-KiB-Seiten | 45,50 MiB (9,9 %) | **42,91 MiB** | **9,7 %** |

**Ergebnis der Indexbereinigung (F-04):** Durch das Entfernen des unreferenzierten `UNIQUE(project_id, id)` auf `questions` in Migration `00002_audit_refinements.sql` sank die 50k-Datenbankdatei real um **17,66 MiB** (von 461,55 auf 443,89 MiB), obwohl gleichzeitig `assertions.supersedes_id`, `assertions_by_supersedes` und `audit_by_operation_id` ergänzt wurden. Sämtliche Abfragepläne blieben vollständig indiziert (z. B. nutzt `ListPersonTimeline` weiterhin den abdeckenden Autoindex `(project_id, id, ...)` auf `questions`).

**Ursache und Repräsentativität für reale Projekte:**
1. **Drei Multiplikatoren erklären die Ausgangsgröße von 461,55 MiB (nach Migration 00002: 443,89 MiB):** (a) **75,7 % bzw. 74,8 % Indexanteil**, getrieben durch 15–16 Indizes auf `assertions` und 8 → 7 auf `questions`; (b) **36-Byte-TEXT-UUIDv7**, die in jedem zusammengesetzten Index zwei- bis dreimal wiederholt werden (72–108 Nutzbytes pro Indexeintrag, gegenüber 32–48 Bytes bei 16-Byte-BLOB); (c) das **Frage-Aussage-Modell** erzeugt ~14 Zeilen pro Person.
2. **Kritische Korrektur der Erwartungshaltung:** Die synthetische Fixture hat pro Person nur **1 Geburt, 1–1,2 Namen, 1,5 Elternkanten, 1 Zitat** — aber **keinen Tod, keine Taufe, keine Bestattung, keine Orte, keine Berufe, kaum Ehen**. Ein real erforschter Stammbaum mit 50.000 Personen besitzt typischerweise **2× bis 3× so viele Aussagen pro Person**, würde also mit diesem Schema **0,9–1,3 GiB** erreichen!
3. **Bewertung für die Zielgruppe:** Für typische private Projekte (500–5.000 Personen) bedeutet das **5–100 MiB** — lokal völlig problemlos. Selbst 500 MiB–1 GiB für seltene 50.000-Personen-Großbestände sind auf modernen SSDs tragbar, verlängern aber Backups, `VACUUM` und RAM-Bedarf. Ein sofortiger Umbau auf BLOB-UUIDs ist **nicht** erforderlich, wohl aber das Entfernen offenkundig ungenutzter Autoindizes (wenn ohnehin eine Bereinigung vor Etappe 4 freigegeben wird) und ehrliche Kommunikation der Dimensionierung.

**Kritische Prüfung der SQL-Abfragen (17 sqlc + 2 rekursive CTEs):**
- **N+1-Risiko in der API-Schicht:** Die 17 Beispielabfragen liefern nur Einzel-Lookups (`PreferredLifeFacts` pro Person, `ListAssertionEvidence` pro Aussage). Für `GET /persons` (bis 100 Personen/Seite) muss Etappe 4 **Batch-Abfragen** (z. B. `WHERE person_id IN (...)` oder direkte Joins auf `event_facts`) schreiben, sonst entstehen 100+1 Abfragen pro Seite.
- **`SearchPersons` bei geringer Selektivität:** Bei 50.000 Personen stieg `SearchPersons` auf **9,993 ms** (Faktor 100 gegenüber 100 Personen), weil `DISTINCT` + `ORDER BY p.id` vor `LIMIT 50` alle ~2.500 Präfixtreffer in zwei temporäre B-Trees sortiert. Bei einem 2-Zeichen-Präfix (z. B. `sc` für „Schmidt/Schulz/Schneider“) können 10.000+ Treffer entstehen. Das geplante 50.000-Kandidaten-Limit (`search_too_broad`) schützt vor Totalausfall, aber `GET /persons?sort=name`, `birthPlaceId` und `missingBirthDate` haben aktuell **gar keinen unterstützenden Index** — sie würden bei 50.000 Personen vollständige Joins über alle Personen ausführen (Risiko **R-08**).
- **`PreferredLifeFacts` filtert `occurred = 0` aus** (`AND (f.occurred IS NULL OR f.occurred = 1)`), was bereits in [rest-api-persistence.md](../rest-api-persistence.md) vermerkt ist und in Etappe 4 korrigiert werden muss, damit `LifeFact.occurrence = "denied"` von fehlenden Ankern unterscheidbar bleibt.
- **Rekursive CTEs (`traversal.sql`):** `ListAncestors` und `ListDescendants` deduplizieren korrekt nach `(person_id, depth)` via `UNION`, respektieren `max_depth` und `state_budget` (Budget+1 für Truncation-Erkennung) und verhindern unbegrenzte Läufe. Bei extrem hoher Verzweigung (Star-Knoten mit tausenden Kindern) oder starkem Ahnenimplex gilt das in `rest-api.md` festgelegte Go-Budget (50.000 betrachtete Kanten / 500 ms → `graph_too_large` 422), wofür Go ggf. eine kontrollierte schrittweise BFS mit `IN`-Batches statt einer einzigen ununterbrechbaren CTE nutzen sollte.
- **Consistenz mehrteiliger Lesemodelle:** Muss zwingend über eine einzige `BEGIN DEFERRED` (read-only) Transaktion im Reader-Pool laufen, damit `Project-Revision` im Header exakt zu allen Teilprojektionen (`PersonDetail`, `FamilyDetail`, `Graph`, `TreeOverview`) passt.

### 2.4 REST-Vertrag 1.0.0 – Bewertung der 120 Operationen (§9)

Der Vertrag (`openapi/openapi.yaml`, 5.107 Zeilen, 232 Schemas, 64 Pfade, 120 Operationen: 52 GET, 24 POST, 22 PUT, 22 DELETE) ist formal sauber, streng geschlossen (`additionalProperties: false` auf 231/232 Objektschemas, Ausnahme bewusst `Problem` nach RFC 9457) und vollständig gegen `kin-openapi`, `oapi-codegen` (Go) und `openapi-typescript`/`openapi-fetch` (TS) geprüft.

**Unabhängige Kritik:**
1. **Vorab-Breite vs. Projektkontext §8:** `projekt-kontext.md` empfahl „OpenAPI inkrementell entsprechend den tatsächlich implementierten Workflows ausarbeiten; nicht sämtliche hypothetischen Endpunkte vorab festschreiben.“ Mit 120 Operationen (darunter je 5 vollständige CRUD-Endpunkte für `place_names`, `place_hierarchies`, `holdings`, `transcriptions`, `report_groups`, `partnership_episodes`, `repositories` sowie 4 Mitglieder-/Owner-Transfer-Endpunkte für Etappe 8) wurde das gesamte Endbild vorab spezifiziert. **Wichtig:** Der Vertrag ist sauber und bereits generiert — ihn pauschal wieder zu zerreißen brächte keinen Mehrwert. Stattdessen ist eine **strikte gestaffelte Implementierungsmatrix für Etappe 4** zwingend (nicht alle 120 Endpunkte sofort bauen; nicht implementierte Server-Endpunkte klar abgrenzen).
2. **Konkrete Fehler/Inkonsistenzen im Vertrag:**
   - **Rollen- und Inhaltsbruch bei `recentActivity` vs. `GET /activity`** (R-02): `getTree` (`viewer`) liefert `ProjectActivity[]`, `listProjectActivity` (`owner`) liefert dieselbe `ProjectActivity[]` ohne `actor`/`reason`.
   - **`Assertion.supersedesId` ohne performante DB-Basis** (R-01).
   - **`PersonSummary.portraitMediaId` ohne Schreib- oder Auswahlpfad** (R-04).
   - **Fehlender `ObjectKind` für `person_redirect`** bei `delete_blocked` (R-03).
   - **Tippfehler `operationId: listPlaceHierarchys`** (`openapi/openapi.yaml:1590`) statt `listPlaceHierarchies` (generiert unschönes Go-Interface `ListPlaceHierarchys`).
   - **`Cache-Control: no-store` und `Allow` (405)** sind in `docs/rest-api.md` vorgeschrieben, fehlen aber als Header-Deklaration in `openapi/openapi.yaml` (geringes Risiko, aber erwähnenswert für vollständige Verträge).
   - **`PUT/DELETE /media/{mediaId}/links/{targetKind}/{targetId}?segment=...`**: Identifikationsbestandteil (`segment`) liegt als optionaler Query-Parameter auf `PUT`/`DELETE`. Funktional sauber (URL-Zeichen wie `p. 1/2` brechen keinen Pfad), erfordert aber im Go-Handler strikte Normalisierung (fehlendes `segment` ≡ `""`, bei `person`/`source` muss `segment` abgewiesen werden, da SQLite `CHECK (segment = '' OR citation_id IS NOT NULL)` prüft).
   - **Vereinfachungspotenzial ohne Fachverlust:** `setPersonDisplayName` (`PUT /persons/{id}/display-name`) ist inhaltlich eine Teilmenge von `applyPersonChanges` (`display_existing`), aber als gezielter Ein-Klick-Befehl im UI praktisch — beibehalten. Für die erste Produktivversion (Etappe 4.3–4.8 + 4.10) umfasst der abgeglichene MVP-Durchstich exakt **88 zwingende MVP-Operationen** (+ **4 optionale** Komfort-Operationen in denselben Schnitten = **92 Operationen**); **24 Operationen** liegen in nachgelagerten MVP+-Schnitten (`4.6b`, `4.7b`, `4.9`) und **4 Operationen** in Etappe 8 (vollständige, maschinell summengeprüfte 120-Operationen-Tabelle in [traceability-and-contracts.md](traceability-and-contracts.md#3-vollständige-klassifizierung-aller-120-rest-operationen)).

### 2.5 Projektweite Revisionen und konkurrierende Änderungen (§10)

**Bewertung des Konzepts (`projects.revision` + `If-Project-Revision` + `Operation-Id`):**
- **Ist der Nachteil unnötiger Konflikte akzeptabel?** **Ja, eindeutig für Radix.** Bei 1–10 Nutzern (und im lokalen Erstbetrieb genau 1 Nutzer, maximal 2–3 offene Browser-Tabs) treten konkurrierende Schreibvorgänge auf unabhängige Personen extrem selten auf. Im Gegenzug eliminiert die projektweite Revision eine ganze Fehlerklasse (Phantom-Reads über mehrteilige Graphen, Familienbefehle, Präferenzzyklen, Merge-Konflikte) und macht konsistente Read-Snapshots sowie Cursor-Invalidierung (`cursor_stale`) trivial überprüfbar.
- **Konkrete Schwachstellen und Prüfbedarf:**
  1. **Zwei-Tab-Szenario im Lokalbetrieb:** Öffnet der lokale Nutzer zwei Tabs (Tab A bearbeitet Person X, Tab B editiert Person Y), löst Tab B nach Tab As Commit einen `412 revision_conflict` aus. Das Frontend **muss** diesen 412 sauber abfangen, Formulareingaben bewahren und nach Neuladen des aktuellen Stands ein sicheres erneutes Speichern erlauben (sonst Frustration im Alltag).
  2. **Langlaufende Exporte:** Exporte dürfen den Projekt-Writer nicht blockieren, sondern lesen einen konsistenten Read-Snapshot (oder kurzlebige Kopie bei sehr großen Projekten). Parallele Writes erhöhen die Revision, ohne den laufenden Export-Snapshot zu zerstören.
  3. **GEDCOM-Import in neues Projekt:** Startet sauber mit Revision 1 (kein Konflikt mit bestehenden Projekten). Erst bei künftigem Bestandsimport (zurückgestellt) würde die lange Analysephase häufig `412` auslösen.
  4. **Atomarität & Replay:** Die Reihenfolge innerhalb der `BEGIN IMMEDIATE`-Transaktion ist entscheidend: (1) Akteur & Rolle prüfen → (2) `Operation-Id`-Replay prüfen (mit kanonischem Request-Digest + Vorrevision) → (3) `If-Project-Revision` prüfen → (4) Fachvalidierung & Writes → (5) `UPDATE projects SET revision = revision + 1 WHERE id = ? AND revision = ?` → (6) `INSERT INTO audit_log` → (7) `COMMIT`. Schlägt Schritt 4–6 fehl, bewirkt `ROLLBACK`, dass weder Revision noch `Operation-Id` verbraucht sind.
  5. **Veraltete Merge-Vorschauen:** `previewPersonMerge` liefert `basedOnRevision`; `mergePersons` verlangt denselben Wert als `previewRevision` UND `If-Project-Revision` und berechnet die Vorschau im Writer erneut (`merge_preview_stale` 412 bei Abweichung). Das schließt TOCTOU-Fehler verlässlich aus.

### 2.6 Personenmerges und Löschoperationen (§11)

**Stärken:**
- Stabile Aussage-IDs bleiben erhalten; Fragen werden via `UPDATE questions SET person_id = target` (inkl. `ON UPDATE CASCADE` auf `assertions.subject_person_id`) verschoben; eingehende Aliase werden flach auf das endgültige Ziel umgehängt (keine Redirect-Ketten, durch Trigger + FK ausgeschlossen); `audit_log` bleibt unveränderlich.
- Mehrstufige Merges (`A -> B`, danach `B -> C` → sowohl `A` als auch `B` zeigen direkt auf `C`) sind in `TestPersonMergeRelationalOperations` bereits relational geprüft.

**Aufgedeckte Schwächen & Lücken:**
1. **Löschung eines aktiven Merge-Ziels (R-03):** Wie oben belegt, blockiert `person_redirects.target_person_id` (`ON DELETE NO ACTION`) + Trigger `redirect_delete_only_with_project` jede spätere Einzellöschung einer Person, in die jemals eine andere gemerged wurde. Zudem fehlt `person_redirect` in `ObjectKind`.
2. **Löschung der `focus_person_id`:** `projects.focus_person_id` referenziert `persons(project_id, id)` mit `ON DELETE NO ACTION`. Weder `docs/rest-api.md` noch `openapi.yaml` legen eindeutig fest, ob `DELETE /persons/{personId}` bei aktivem Fokus den Projektfokus atomar auf `NULL` (oder nächste Person) umsetzt oder mit `delete_blocked` abweist! Empfehlung für Etappe 4.4: `deletePerson` setzt `projects.focus_person_id = NULL` (oder wählt keine zufällige Person, da Fokus optional ist), statt die Löschung einer sonst völlig unreferenzierten Person am reinen UI-Fokus scheitern zu lassen — muss aber ausdrücklich festgelegt werden (siehe Freigabetabelle).
3. **Unverknüpfte Medien nach Projekt- oder Medienlöschung:** SQLite-`DELETE` auf `projects` kaskadiert die `media`-Zeilen, löscht aber keine Dateien im Dateisystem. Ohne persistentes Dateijournal/Löschqueue (siehe [gedcom-decisions.md](gedcom-decisions.md#3-dateijournal-für-konsistente-medienoperationen)) können bei einem Absturz zwischen DB-Commit und `os.RemoveAll` verwaiste Dateien verbleiben. Die Garbage Collection muss streng unter der Schreibbarriere prüfen und nur Pfade unter `media/<project-id>/` entfernen, deren Projekt bzw. Medium in SQLite nicht existiert.
4. **Doppelte bevorzugte Elternschaft & Selbsthypothesen beim Merge:** Strukturelle Selbsthypothesen (`person_value_id = subject_person_id`, auch als Alternative) werden von SQLite per `CHECK` verboten und blockieren daher den Merge, bis sie außerhalb des Merge geklärt sind (bereits dokumentiert in `rest-api-persistence.md`). Doppelte bevorzugte Elternkanten `(parent, child, kind)` verhindert der Unique-Index `parent_edges_by_parent`, sodass die Merge-Vorschau sie als `duplicate_relationship` erkennen und vor dem Aktivieren auflösen muss.
5. **Merge-Komplexität vs. MVP:** Die Merge-Vorschau muss 10 Konfliktarten über 15+ eingehende Tabellen berechnen und transaktional auflösen. Sie gehört **nicht** an den Anfang von Etappe 4, sondern erst in den letzten Backend-Baustein (4.9) oder sogar nach dem MVP (siehe [roadmap-and-testing.md](roadmap-and-testing.md#1-mvp-abgrenzung)).

### 2.7 Abhängigkeiten und Werkzeugkette (§17)

| Komponente | Gebundene Version | Status & Befund |
| --- | --- | --- |
| Go | `go 1.26.0` (getestet mit `go1.26.1 darwin/arm64`) | `CGO_ENABLED=0` vollständig funktional; `go.sum` vorhanden. **Hinweis:** `go 1.26` ist sehr aktuell — Ziel-CI/Mitwirkende müssen Go 1.26+ bereitstellen. |
| Chi / oapi-codegen / runtime / nullable | `chi/v5 v5.5.0`, `oapi-codegen v2.9.0` (als Go `tool`), `runtime v1.10.1`, `nullable v1.2.0` | Reproduzierbare Codegenerierung per `cmp` verifiziert (bytegleich). Lizenzen: MIT / Apache-2.0 (GPLv3-kompatibel). |
| SQLite / Goose / sqlc | `modernc.org/sqlite v1.64.0` (SQLite 3.54.1), `goose/v3 v3.24.3`, `sqlc v1.32.0` | **In Etappe 4.0 behoben (R-10):** `sqlc v1.32.0` ist über `apps/api/scripts/sqlc.sh` (Versions- & SHA-256-Prüfung) reproduzierbar im Repo gepinnt. `traversal.sql` bleibt bewusst handgeschrieben (bekannte sqlc-1.32-Grenze bei rekursiven Self-References). |
| Node.js / npm / Vite / React / TS | Node `24.10.0` (`.nvmrc: 24`, `engines: ^24 \|\| ^26`), npm `11.6.0`, Vite `8.4.6` (Rolldown), React `19.3.1`, TypeScript `6.0.3` | `package-lock.json` enthält alle Plattform-Bindings (`darwin-arm64`, `linux-arm64-gnu`, `linux-x64-gnu`, `win32-x64-msvc`). **Hinweis:** `overrides` erzwingt TS `6.0.3` für `openapi-typescript` (Peer TS 5); aktuell funktional, bei Updates im Blick behalten. |
| TanStack / React Flow / openapi-fetch / MSW | Query `5.109.0`, Router `1.172.1`, `@xyflow/react 13.1.0`, `openapi-fetch 0.17.0`, `msw 2.15.0` | Alles MIT/Apache-2.0/ISC. Bekannte Vite-Warnung `MODULE_LEVEL_DIRECTIVE ("use no memo")` stammt aus `react-compiler-runtime@1.0.0` (indirekt über `@xyflow/react`) — **kein funktionales Risiko** (kein React Compiler aktiv). |
| Tests & Validatoren | Vitest `4.1.12`, Playwright `1.66.1`, `@axe-core/playwright 4.14.1`, `@domorium/validator 2.4.0` (nur `/tmp`) | Alle Lizenzen GPLv3-kompatibel (inkl. MPL-2.0 für dev-only `axe-core`, OFL-1.1 für gebündelte Fonts). Native Playwright-Ausführung auf macOS 26.6 bricht weiterhin mit SIGTRAP ab → Docker-Image `mcr.microsoft.com/playwright:v1.66.1-noble` als verifizierter Standardpfad. |
| Lizenzstatus | `LICENSE` im Repo = **GNU GPLv3** | `projekt-kontext.md` führt die endgültige Lizenz noch als offen; alle aktuellen direkten und transitiven Laufzeitabhängigkeiten (MIT, Apache-2.0, BSD-2/3, ISC, OFL-1.1) sind sowohl mit GPLv3 als auch mit permissiveren Lizenzen kompatibel. |
| Sicherheitsprüfung (CVEs) | In Etappe 4.0 nachgeholt (`npm audit`, `govulncheck`) | **`npm audit`: 0 Schwachstellen.** **`govulncheck ./...`: 0** betroffene Drittanbieter-Module, aber **9 Standardbibliothek-CVEs** in der lokalen Host-Go-Toolchain `go1.26.1` (behoben in `go1.26.4`–`go1.26.12`, R-14). Empfehlung: lokales Go-Patch-Update auf `go1.26.12+` vor produktiver Auslieferung. |

**Unnötige Abhängigkeiten:** Keine überflüssigen Laufzeitpakete gefunden. `github.com/getkin/kin-openapi` ist direkt in `go.mod` eingebunden, wird aber nur in `contract_test.go` genutzt (kein Produktions-Binary-Bloat, da es im Produktions-Build von `cmd/radix` nicht importiert wird). `ELK.js` ist laut `projekt-kontext.md` optional und bisher nicht installiert — richtig so, erst bei Bedarf in Etappe 5 bewerten.

---

## 3. Unnötige Komplexität und konkrete Vereinfachungspotenziale

1. **Gestaffelte API-Umsetzung statt „Big Bang“ über 120 Operationen:** Nicht die OpenAPI-Datei wegwerfen, sondern in Etappe 4 konsequent zuerst den abgeglichenen MVP-Durchstich (**88 zwingende MVP-Operationen** plus **4 optionale** Komfort-Operationen = **92 Operationen** in 4.3–4.8 und 4.10) implementieren und komplexe Rand-CRUDs (**24 MVP+-Operationen** für `place_hierarchies`, `repositories`/`holdings`/`report_groups`, `person-merges`/`owner-activity` sowie **4 Etappe-8-Operationen** für `members`/`owner-transfer`) klar nachlagern.
2. **Bereinigung ungenutzter Autoindizes auf `questions` (und Prüfen der `assertions`-Indexdichte):** Durch Wegfall des unreferenzierten `UNIQUE (project_id, id)` auf `questions` (17,66 MiB bei 50k) und ggf. der anderen 8 nicht FK-referenzierten `UNIQUE (project_id, id)`-Constraints lassen sich ~20–25 MiB bei 50k sowie messbare Schreibkosten bei jedem `INSERT`/`UPDATE` einsparen — ohne Verlust an referenzieller Integrität.
3. **Verzicht auf JSON-Parsing von `audit_log` im normalen Lesepfad:** `assertions.supersedes_id` direkt als optionale Spalte (oder aus MVP-Read-Schema entfernen) spart komplexe, langsame Audit-Rückwärtssuchen.
4. **Personenmerge als nachgelagerter MVP-plus-Baustein:** Der Merge-Konfliktlöser ist mit 10 Konfliktarten und 8 Entscheidungsaktionen der komplexeste Einzelworkflow der gesamten API. Das lokale MVP (Stammbaum erfassen, forschen, Quellen belegen, GEDCOM importieren/exportieren, sichern) ist auch **vor** produktivem Merge vollständig nutzbar (im Einklang mit `projekt-kontext.md` §5: „Duplikaterkennung und kontrolliertes Zusammenführen“ steht dort unter *Später*).
5. **Kein überzogenes Job-Queue-Framework für Etappe 6:** Für 1–10 Nutzer und eine Go-Instanz genügt eine einfache SQLite-Tabelle `jobs` mit einem begrenzten Go-Worker-Goroutine-Pool (max. 2 Analysejobs, 1 Commit) statt externer Queue-Infrastruktur.

---

## 4. Priorisiertes Risikoregister (§21)

Klassifikation der Art: **[F]** Nachgewiesener Fehler/Widerspruch · **[R]** Wahrscheinliches Risiko · **[E]** Bewusst akzeptierte Einschränkung · **[A]** Noch nicht überprüfte Annahme.

| ID | Schwere | Art | Komponente | Konkrete Beschreibung & Nachweis | Wahrscheinl. / Auswirkung | Empfohlene Gegenmaßnahme | Etappe | Freigabe |
| --- | --- | --- | --- | --- | --- | --- | --- | --- |
| **R-01** | **Hoch** | [F] · **Behoben (4.0)** | Schema / REST (`assertions`) | `Assertion.supersedesId` hatte keine DB-Spalte. **Behoben:** Migration `00002_audit_refinements.sql` ergänzt `assertions.supersedes_id` mit zusammengesetztem FK `(project_id, question_id, supersedes_id)`, CHECK gegen Selbstreferenz, Zyklustrigger und partiellem Index `assertions_by_supersedes` (`TestStage40AuditRefinements`). | — | Behoben | 4.0 | Freigegeben & umgesetzt |
| **R-02** | **Hoch** | [F] · **Behoben (4.0)** | REST / Rechte (`activity`) | `GET /trees/{treeId}` (`viewer`) und `GET /activity` (`owner`) teilten dasselbe Schema. **Behoben:** `ProjectActivity` bleibt redigierte Viewer-Sicht (ohne `actorUserId`/`reason`); `GET /activity` (`owner`) nutzt eigenes Schema `AuditEntry` inkl. `actorUserId` & `reason` (`TestStage40ContractRefinements`). | — | Behoben | 4.0 | Freigegeben & umgesetzt |
| **R-03** | **Hoch** | [F] · **Behoben (4.0)** | Schema / REST (`person_redirects`) | Aktive Merge-Ziele bleiben für das MVP bewusst löschgeschützt; `ObjectKind` ergänzt `person_redirect` für eindeutige `409 delete_blocked`-Antworten; Projektlöschung entfernt Weiterleitungen weiterhin per CASCADE (`TestStage40ContractRefinements`, `workflows.json`). | — | Behoben (Vertrag) / Akzeptiert (MVP) | 4.0 | Freigegeben & umgesetzt |
| **R-04** | **Hoch** | [F] · **Behoben (4.0)** | Schema / REST (`media`) | `PersonSummary.portraitMediaId` im MVP verbindlich als deterministische Projektion definiert (`ResolvePersonPortrait`: erstes verfügbares Bildmedium der Person nach Medien-UUID aufsteigend; `TestStage40AuditRefinements`). Manuelle Auswahl als spätere Erweiterung dokumentiert. | — | Behoben | 4.0 | Freigegeben & umgesetzt |
| **R-05** | **Hoch** | [F] · **Behoben (4.0)** | Schema / Replay (`audit_log`) | Migration `00002_audit_refinements.sql` ergänzt den partiellen `UNIQUE`-Index `audit_by_operation_id` auf `audit_log(operation_id)` und schärft `audit_no_replace` installationsweit; `FindAuditByOperationId` per `EXPLAIN QUERY PLAN` auf O(log N)-Indexzugriff geprüft. | — | Behoben | 4.0 | Freigegeben & umgesetzt |
| **R-06** | **Hoch** | [R] · **Freigegeben (4.0), Umsetzung offen (4.1)** | Sicherheit / Lokalbetrieb | [ADR 0012](../decisions/0012-sicherheit-und-lokale-sitzung.md) ist konsolidiert und grundsätzlich freigegeben (Einmal-Launch-Token, `HttpOnly; SameSite=Strict`-Cookie, `Host`-Allowlist, `Origin`/`Sec-Fetch-Site`). Produktive Implementierung & Sicherheitstests folgen in Etappe 4.1. | Hoch / Kritisch | Verbindliche Umsetzung + HTTP-Sicherheitstests als erstes Paket in Etappe 4.1. | 4.1 | Freigegeben |
| **R-07** | **Mittel** | [R] · **Offen** | Domäne / Kalender | `historical_dates.start_month` (`1..13`) benötigt feste Monats-Referenztabelle für hebräische Schaltmonate und französisch-republikanische Ergänzungstage; `BEF`/`AFT`-Inklusivität bleibt bis Etappe 6 zurückgestellt. | Mittel / Mittel | Kanonische Monats-Referenztabelle in `internal/histdate` (Etappe 4.6) festlegen; `bound_semantics` in Etappe 6 erneut freigeben. | 4.6 / 6 | Teilw. (Etappe 6) |
| **R-08** | **Mittel** | [R] · **Teilw. behoben (4.0), Messung offen (4.10)** | Performance / SQLite | Ungenutzter `questions`-Autoindex in Migration `00002` entfernt (**−17,66 MiB** bei 50k). Weiterhin offen: Indizes/Messung für `GET /persons?sort=name`, `birthPlaceId`, `missingBirthDate` sowie breite `SearchPersons`-Präfixe. | Mittel / Mittel | In Etappe 4.4/4.10 reale Messungen auf 5k/50k durchführen und bei Bedarf gezielte Folgemigration ergänzen. | 4.4 / 4.10 | Bei Bedarf |
| **R-09** | **Mittel** | [R] · **Behoben (4.0)** | Merge & Löschung (`focus_person_id`) | Verbindlich festgelegt (OpenAPI + `docs/rest-api.md` + `TestStage40AuditRefinements`): `deletePerson` setzt `projects.focus_person_id = NULL`, sofern keine weiteren Blocker bestehen. | — | Behoben | 4.0 | Freigegeben & umgesetzt |
| **R-10** | **Mittel** | [F] · **Behoben (4.0)** | Werkzeugkette / CI | `sqlc v1.32.0` reproduzierbar über `apps/api/scripts/sqlc.sh` gepinnt (Versionsprüfung + SHA-256-Prüfung für `darwin_arm64`). Go-Offline-Cache-Verhalten dokumentiert. | — | Behoben | 4.0 | Nein |
| **R-11** | **Mittel** | [R] · **Offen (4.8)** | Betrieb / Medien | Medien- und Projektlöschung trennen SQLite-Commit und Dateisystem-Löschung; Dateijournal ist für Etappe 4.8 fest eingeplant. | Mittel / Hoch | `file_journal` + Crash-Recovery in Etappe 4.8 umsetzen und testen. | 4.8 / 6 | Eingeplant |
| **R-12** | **Mittel** | [R] · **Offen (5)** | Frontend-Migration (Etappe 5) | Kompletter Wechsel von 28 Legacy-Operationen (0.4.1) auf 120 Operationen (1.0.0) erfordert schrittweisen Umbau der Views und Caches. | Hoch / Mittel | Vertikale 6-Schritt-Migration in Etappe 5 unter Erhalt der Prototyp-Lauffähigkeit. | 5 | Nein |
| **R-13** | **Mittel** | [R] · **Offen (4.8 / 6)** | Sicherheit / Medien & GEDZIP | Hochgeladene Medien/GEDZIPs bergen Risiken durch Path Traversal, Symlinks, Zip-Bomben, MIME-Spoofing und XSS. | Mittel / Hoch | Magic-Byte-Prüfung, `Content-Disposition: attachment`, `nosniff`, `os.OpenRoot`, harte Größen-/Dekompressionslimits. | 4.8 / 6 | Nein |
| **R-14** | **Mittel** | [F] · **Geprüft (4.0), Host-Update offen** | Sicherheit / CVEs | In Etappe 4.0 nachgeholt: `npm audit` meldet **0 Schwachstellen**. `govulncheck ./...` meldet **0** betroffene Drittanbieter-Symbole, aber **9 Standardbibliothek-CVEs** in der lokal installierten Go-Toolchain `go1.26.1` (behoben in `go1.26.4`–`go1.26.12`, u. a. `net/http` `MaxBytesReader`-Race `GO-2026-6859`, `mime/multipart` `GO-2026-7037`). | Sicher / Mittel | Lokale Go-Toolchain vor produktiver Release-Erstellung (spätestens vor Etappe 7, ideal vor 4.1) auf `go1.26.12+` aktualisieren; keine pauschalen Modul-Updates nötig. | 4.1 / 7 | Nein |
| **R-15** | **Niedrig** | [F] · **Behoben (4.0)** | REST-Vertrag (Naming/Header) | `listPlaceHierarchys` → `listPlaceHierarchies` korrigiert; `CacheControlNoStore`, `Allow` und `Problem405` (`method_not_allowed`) im Vertrag ergänzt (`TestStage40ContractRefinements`). | — | Behoben | 4.0 | Freigegeben & umgesetzt |
| **R-16** | **Niedrig** | [F] | Schema CHECKs | `start_era=''`, Whitespace-`place_text` und leeres `place_parts='[]'` passieren DB-CHECKs (`TestAuditCascadeTriggerBypass`). | Niedrig / Niedrig | Go-Eingabevalidierung blockiert alle drei Fälle am HTTP-Rand; optionale Verschärfung in künftiger Migration nur bei Bedarf. | 4.4 / 4.6 | Nein |
| **R-17** | **Niedrig** | [E] | Parallelität / Revisionen | Projektweite Revision löst bei paralleler Bearbeitung unabhängiger Personen in zwei Tabs/Nutzern `412 revision_conflict` aus. | Mittel / Niedrig | Bewusst akzeptiert für 1–10 Nutzer (ADR 0009); Frontend bewahrt Formulardaten bei 412 und bietet Reload+Retry. | 4.3 / 5 | Bereits freigegeben |
| **R-18** | **Niedrig** | [E] | Browser-Testumgebung | Nativer macOS-Playwright-Chromium-Start scheitert lokal (SIGTRAP); E2E läuft zuverlässig im Docker-Container (`mcr.microsoft.com/playwright:v1.66.1-noble`). | Hoch / Niedrig | Klare Trennung von Umgebungsfehlern und Anwendungsregressionen in der Teststrategie; Go-Backend- und Vitest-Tests laufen komplett ohne Docker. | 4 / 5 | Nein |
| **R-19** | **Niedrig** | [E] | Vite-Warnung `use no memo` | `vite build` meldet `MODULE_LEVEL_DIRECTIVE` aus `react-compiler-runtime@1.0.0` (über `@xyflow/react`). | Sicher / Keine | Kein React Compiler aktiv; kein Vendor-Patch nötig, dokumentierter technischer Hinweis. | 5 | Nein |
| **R-20** | **Niedrig** | [A] | GEDCOM-Fremdprogramme | Noch keine praktischen Interop-Tests mit Gramps, webtrees, Ahnenblatt oder FTM (erst Etappe 6). | Hoch / Mittel | P1-Interop-Matrix aus `docs/gedcom/references.md` in Etappe 6 verpflichtend gegen reale Versionen fahren. | 6 | Nein |

---

## 5. Abschlussbericht der gesamten Etappe 3 (3.1–3.5)

| Teiletappe | Ziel & Ergebnis | Verifizierter Stand |
| --- | --- | --- |
| **3.1 · Domänenmodell** | Fachmodell, Glossar, 12 Verifikationsfälle, Prototyp-Abgleich, ADRs 0001–0005. | Abgeschlossen & grundsätzlich freigegeben (offene Formalfreigabe der ADRs 0001–0005 in Tabelle unten gebündelt). |
| **3.2 · SQLite-Schema** | Goose-Migration `00001_initial.sql` (31 STRICT-Tabellen, 2 Views, 11 Trigger), 17 `sqlc`- + 2 rekursive Abfragen, Betriebs- & Verifikationskonzept, ADRs 0006–0007. | Abgeschlossen & freigegeben; in 3.5 um `dbstat`-Größenanalyse und Trigger-Cascade-Nachweis vertieft. |
| **3.3 · REST-Vertrag 1.0.0** | `openapi/openapi.yaml` (64 Pfade, 120 Operationen), 42 Workflow-Beispiele, generierte Go-/TS-Schnittstellen, Migrationsplan, ADRs 0008–0009, 54/54 Browser-Nachprüfung. | Abgeschlossen & freigegeben; in 3.5 vollstandig auf Konsistenz, Rechte und MVP-Schnitt geprüft. |
| **3.4 · GEDCOM-Konzept** | Kompatibilitätskonzept (5.5.1 + 7.0.18 + GEDZIP), Mapping- & Verlustmatrix, 30 synthetische Fixtures + Prüfskripte, ADRs 0010–0011. | Abgeschlossen & grundsätzlich freigegeben; 6 offene Architekturentscheidungen in 3.5 konkretisiert. |
| **3.5 · Architekturprüfung** | Unabhängiger Cross-Layer-Audit, Traceability-Matrix, Risikoregister, Threat Model, GEDCOM-Konkretisierung, MVP-Schnitt, Etappe-4/5-Pläne, Teststrategie, vollständige technische Nachprüfung. | **Abgeschlossen & abgenommen (`CONDITIONAL GO`).** |
| **4.0 · Architekturkorrekturen** | Additive Migration `00002_audit_refinements.sql`, OpenAPI-Bereinigung (F-01..F-07), `sqlc`-Pinning, CVE-Scans (`npm audit`/`govulncheck`), 120-Ops- & `dbstat`-Abgleich, Regressionstests. | **Freigegeben und in `main` integriert.** |

---

## 6. Freigabetabelle – Status nach Etappe 4.0

| Nr. | Thema / Risiko | Entscheidung & Status nach Etappe 4.0 |
| --- | --- | --- |
| **F-01** | `Assertion.supersedesId` (R-01) | **Freigegeben & umgesetzt (Etappe 4.0):** `00002_audit_refinements.sql` ergänzt `assertions.supersedes_id` inkl. zusammengesetztem FK, Selbstreferenz-CHECK, Zyklustrigger & Index. |
| **F-02** | `recentActivity` vs. `GET /activity` (R-02) | **Freigegeben & umgesetzt (Etappe 4.0):** `ProjectActivity` bleibt redigierte Viewer-Sicht; `AuditEntry` (mit `actorUserId`, `reason`) dient ausschließlich `GET /activity` (`owner`). |
| **F-03** | Lokaler Sitzungs-Bootstrap & Loopback-Schutz (R-06) | **Grundsätzlich freigegeben (Etappe 4.0):** [ADR 0012](../decisions/0012-sicherheit-und-lokale-sitzung.md) konsolidiert; produktive Umsetzung & Sicherheitstests in **Etappe 4.1**. |
| **F-04** | `audit_by_operation_id` & `questions`-Index (R-05, R-08) | **Freigegeben & umgesetzt (Etappe 4.0):** Installationsweiter `UNIQUE`-Index `audit_by_operation_id` + `audit_no_replace`-Update; redundantes `UNIQUE(project_id, id)` auf `questions` nachweislich entfernt (−17,66 MiB bei 50k). |
| **F-05** | Merge-Ziel-Löschung & `focus_person_id` (R-03, R-09) | **Freigegeben & umgesetzt (Etappe 4.0):** `focus_person_id = NULL` bei `deletePerson` zulässig; Merge-Ziele im MVP geschützt mit `ObjectKind: person_redirect`; Projektlöschung weiterhin komplett. |
| **F-06** | `PersonSummary.portraitMediaId` (R-04) | **Freigegeben & umgesetzt (Etappe 4.0):** Deterministische MVP-Projektion (`ResolvePersonPortrait`, erstes verfügbares Personen-Bildmedium nach UUID); manuelle Auswahl spätere Erweiterung. |
| **F-07** | OpenAPI-Bereinigung (R-15) | **Freigegeben & umgesetzt (Etappe 4.0):** `listPlaceHierarchies`, `CacheControlNoStore`, `Allow`, `Problem405`; Go- und TS-Schnittstellen reproduzierbar neu generiert; Legacy 0.4.1 unverändert. |
| **F-08** | Dateijournal (`file_journal`) | **Eingeplant für Etappe 4.8** (Medienverwaltung; Wiederverwendung in Etappe 6). |
| **F-09** | GEDCOM-Schema-/API-Erweiterungen | **Zurückgestellt bis Etappe 6** (erneute Einzelfreigabe vor Umsetzung in Etappe 6). |
| **F-10** | MVP-Abgrenzung & Etappe-4-Reihenfolge | **Freigegeben & summengeprüft (Etappe 4.0):** 88 MVP + 4 Optional (= 92) im MVP-Durchstich (4.3–4.8 + 4.10), 24 MVP+ (4.6b/4.7b/4.9), 4 Etappe 8 = exakt 120 Operationen. |
| **F-11** | Formale Schlussfreigabe Projektname & Lizenz | **Offen vor Etappe 7** (`LICENSE`: GPLv3; alle Abhängigkeiten geprüft kompatibel). |

---

## 7. Stand nach Etappe 4.1

Der lokale Prozess startet mit einem privaten Datenverzeichnis und exklusivem OS-Lock. `internal/app` hält diese Ressourcen bis zum geordneten HTTP-Shutdown. `internal/auth` liefert die lokale Identität für den Request-Kontext und `internal/httpapi` setzt ADR 0012 um. Der bestehende REST-Vertrag, das SQLite-Schema und der unabhängig startbare Mock-Prototyp bleiben die Basis für die folgenden Etappen.

R-14 wurde mit gepinntem Go 1.26.12 und `govulncheck` 1.11.0 nachgeprüft. Der Go-Quellscan und der Scan des erzeugten macOS-arm64-Binarys melden keine Befunde. Die Etappe 4.2 setzt am bestehenden Prozess-Lock und am Akteur im Request-Kontext an. [Prüfprotokoll](verification-report.md#etappe-41--laufzeit-und-sicherheit)

## 8. Stand nach Etappe 4.2

Der produktive Start initialisiert Schema 2 vor der HTTP-Bereitschaft. Die Migration 00002 führt den vorhandenen Tabellenumbau, die Integritätsprüfung und die Goose-Versionsbuchung in derselben SQLite-Transaktion aus. Der zentrale Writer koppelt Fachänderung, Revisions-CAS und Audit. Das installationsweite Operation-Id-Replay verwendet den in Etappe 4.0 ergänzten Index. Die Owner-Quittung bleibt an die aktuelle Berechtigung und den vorhandenen Projekt-Auditbestand gebunden.

Der abgestürzte Testschreiber, konkurrierende Befehle und ein absichtlich fehlgeschlagener Audit-Insert wurden mit echten SQLite-Dateien geprüft. Der separate Reader prüft Mitgliedschaft und Stand im gleichen Snapshot. Etappe 4.3 kann auf diesem Kern die lokale Sitzung an den gespeicherten Installationsakteur anbinden und die Projektoperationen freischalten. [Prüfprotokoll Etappe 4.2](verification-report.md#etappe-42--sqlite-und-transaktionen)

## 9. Stand nach Etappe 4.3

Die Laufzeitsitzung übernimmt die UUIDv7 des in `users.local_actor` markierten aktiven Benutzers. Die fünf Projektoperationen arbeiten auf dem bestehenden Read-/Write- und Replay-Kern. Die Übersicht gibt redigierte Aktivitätsdaten aus. Nicht erreichbare Projekte liefern 404, sichtbare Projekte mit zu geringer Rolle 403. Projektlöschung erfasst auch Audit und Personenweiterleitungen. Registrierte Mediendateien blockieren vorläufig die Löschung über das bestehende `delete_blocked`-Problem.

Die geprüfte Erstellungsquittung ließ sich nach einem vollständigen Programmneustart unverändert wiederholen. Die Windows- und Linux-Laufzeit und die spätere UI-Migration sind eigene Prüfpfade. [Prüfprotokoll Etappe 4.3](verification-report.md#etappe-43--projekt-api-und-lokaler-akteur)

## 10. Historische Freigabeempfehlung nach Etappe 4.0

**Empfehlung: `GO` für Etappe 4.1 (Go-Backend-Grundstruktur, Chi-Router und Loopback-Sicherheit gemäß ADR 0012).**

Alle fünf Vorbedingungen aus dem Etappe-3.5-`CONDITIONAL GO` sind vollständig erfüllt und durch automatisierte Regressionstests nachgewiesen. Als begleitender Betriebshinweis aus dem nachgeholten `govulncheck` sollte die lokale Go-Toolchain vor der ersten produktiven Auslieferung (spätestens vor Etappe 7, empfohlen bereits vor Etappe 4.1) von `go1.26.1` auf `go1.26.12+` gepatcht werden.

## 11. Stand nach Etappe 4.4

Die 16 Personen- und Aussagenoperationen laufen über die generierten Chi-Routen. Die bestehenden Transaktionsgrenzen tragen den gesamten Personenbefehl, Präferenzbündel und Audit. Schema 4 ergänzt eine dauerhafte Markierung für ausgewertete Aussageinhalte. Die bereits geprüfte Nachfolgerrelation aus Schema 2 bleibt maßgeblich. Bekannte Weiterleitungen werden im Personenprofil und in der Fragenliste projektgebunden aufgelöst. Die Löschprüfung führt Referenzen als typisierte Blocker und löst den Projektfokus bei zulässiger Personenlöschung atomar.

R-08 wurde mit den produktiven Abfragen bei bis zu 50.000 Personen erneut gemessen. Der UUID-Pfad begrenzt die Identitäten vor der Namensprojektion. Die vorhandenen Indizes unterstützen Präfix- und Beziehungszugriffe. Namenssortierung über den sichtbaren Namen erfordert eine temporäre SQLite-Sortierung der Kandidaten. Beschleunigung über eine dauerhaft materialisierte Sortierprojektion bleibt eine getrennte, messungsabhängige Entscheidung. [Messwerte](../sqlite-verification.md#produktive-personenabfragen-in-etappe-44) · [Abschlussbericht](stage-4.4-operations.md)
