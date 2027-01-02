# MVP-Abgrenzung, Implementierungspläne (Etappe 4 & 5) & Teststrategie

Dieses Dokument definiert die MVP-Abgrenzung (§18), den priorisierten vertikalen Backend-Implementierungsplan für Etappe 4 (§19), den schrittweisen Frontend-Integrationsplan für Etappe 5 (§16) sowie die verbindliche Teststrategie (§20).

---

## 1. MVP-Abgrenzung – Umfang der ersten produktiven Version (§18)

Ziel der ersten produktiven Version (Abschluss nach Etappe 7) ist eine **zuverlässige, offline lauffähige lokale Ahnenforschungs-Anwendung** für Einzelpersonen: installieren/starten → Stammbaum anlegen oder per GEDCOM importieren → quellenorientiert forschen → sichern & wiederherstellen.

| Bereich | Zwingender Kern (Etappe 4/5) | Sinnvolle Erstveröffentlichung (MVP bis Etappe 7) | Spätere Erweiterungen (nach MVP / Etappe 8) | Optionale Komfortfunktionen |
| --- | --- | --- | --- | --- |
| **Projekte & Übersicht** | Projekt anlegen, umbenennen, löschen, Kennzahlen, Projektisolation | Lokaler Launcher, Datenverzeichnis, Einzelinstanz-Lock | Mehrbenutzer-Mitgliederverwaltung, Owner-Transfer | Projekt-Vorlagen, Vergleichsstatistiken |
| **Personen & Namen** | Personen CRUD, mehrere Namensformen, Anzeigename, Suche, Paginierung | Alternative Namen, Eigenschaften (`occupation`, `recorded_sex` u. a.), bevorzugte Lebensdaten | — | Phonetische Suche, Dubletten-Score |
| **Familien & Abstammung** | Verbände, Mitgliedschaften, Partnerschaftsepisoden (inkl. Wiederheirat), Elternfragen (biologisch/adoptiv/sozial/unklassifiziert), unbekannte Eltern, DAG-Zyklusschutz, Geschwisterableitung | Familienkontexte an Elternkanten, kontrollierte Verbandsauflösung | — | Automatisierte Verwandtschaftsgrad-Berechnung über >2 Grade |
| **Stammbaum** | Interaktiver Graph (Fokus, Vorfahren/Nachfahren/Familie, Tiefe 0–8, Budget, Frontier), Ahnenimplex-Markierung, Listenalternative | Verfeinertes Layout für mittlere Graphen | — | Duplizierte Auffächerungstafeln, Druck-/PDF-Tafeln, ELK.js-Feintuning |
| **Historische Ereignisse & Daten** | Lebens- & Familienereignisse, Zeitleiste, Originaldatum + strukturierte Kalenderdaten (Greg./Jul. + Rohbewahrung Hebr./Franz. Rep.) | Chronologie-Warnungen im UI | `BEF`/`AFT`-Inklusivitätserweiterung (Etappe 6), volle nicht-gregorianische Kalenderarithmetik | Interaktive Epochen-/Zeitleisten-Filter |
| **Orte** | Projektorte, historische Ortsnamen, Originalwortlaut an Aussagen, optionale WGS84-Koordinaten | Orts-Auswahl & Wiederverwendung | Zeitabhängige Orts-Hierarchien (`place_hierarchies` + `possibleParentPlaces`) | Offline-/Opt-in-Kartenansicht, Migrationspfade |
| **Quellen, Fundstellen & Aussagen** | Quellen, Fundstellen, Transkriptionen, gerichtete Belege (`supports`/`contradicts`/`mixed`/`unassessed`), alternative & bevorzugte Aussagen | SourceViewer (Scan + Transkription + Belege), Präferenzwechsel mit Begründung | Archive/Aufbewahrungen (`repositories`/`holdings`), Befundgruppen (`report_groups`) | Zitierstil-Vorlagen, Literaturverzeichnis-Export |
| **Forschungsnotizen** | Plaintext-Notizen mit Status (`open`/`in_progress`/`closed`) & Mehrfachlinks | Filter nach Status & Zielobjekt | — | Aufgabenlisten / Forschungspläne |
| **Medien** | Sicherer Upload (6 MIME-Typen), Download (`attachment`), Verknüpfung an Person/Quelle/Fundstelle (inkl. Segment), Dateijournal | Porträt-Projektion, fehlende Datei (`missing`) sichtbar | Ausschnitt-Editor (`CROP`), GEDZIP-Paketierung | Miniaturbild-Cache, OCR-Unterstützung |
| **GEDCOM Import & Export** | — | **Etappe 6:** Import 5.5.1 & 7.0 nach Vorschau in neues Projekt, Gesamtexport `.ged` (kompatibel & datenschutzreduziert) inkl. Verlustbericht, private Importoriginale | GEDZIP (`.gdz`, nach stabiler Medienfreigabe), Bestandsimport mit kontrolliertem Merge, Teilexport, Forschungsprofil | Radix-7-Erweiterungsprofil |
| **Native Backups & Restore** | — | **Etappe 6/7:** Konsistentes Backup (SQLite `VACUUM INTO`/Backup API + Medien + Manifest) & verifizierter Restore in neues Verzeichnis | Geplante automatische Server-Backups | Verschlüsselte Export-Archive |
| **Personenmerges & Änderungsnachweise** | Internes Append-only-Audit (für Revisionen & Replay) | — | **Nachgelagert (4.9 bzw. Post-MVP):** Geführte Merge-Vorschau, Merge-Commit, Alt-ID-Weiterleitung, Owner-Audit-Ansicht | Automatisches Merge-Undo |
| **Mehrbenutzer, Auth & Cloud** | Lokale Loopback-Sitzung (`radix_session`, ADR 0012) ohne Kontopflicht | — | **Etappe 8:** Headless-Servermodus, Docker, HTTPS-Reverse-Proxy, Benutzerkonten, echte Rollen (`owner`/`editor`/`viewer`) | Externe SSO/OIDC-Anbindung, Wails-Desktop-Hülle (kein Cloud-Sync!) |

---

## 2. Konkreter Implementierungsplan für Etappe 4 (Go-Backend) (§19)

**Leitprinzip:** Vertikale, unabhängig testbare Schnitte (`HTTP → Fachlogik → SQLite → Integrationstest`). Erst wenn das erste vollständige Grundgerüst läuft, werden Domänen vertikal ergänzt.

**Gemeinsamer Start:** Ab Etappe **4.1** liefert das einzelne CGO-freie Go-Binary den eingebetteten React-Produktions-Build und die lokale Sitzung auf `127.0.0.1` aus. Etappe **4.3** ergänzt die erste echte Projekt-CRUD-API. Die Migration der Oberfläche auf REST 1.0.0 folgt in Etappe **5**.

### Übersicht der abgeglichenen Implementierungsabschnitte (exakt 120 REST-Operationen)

| Schritt | Titel | MVP | Opt. | MVP+ | Et. 8 | Summe | Status / Meilenstein |
| --- | --- | ---: | ---: | ---: | ---: | ---: | --- |
| **4.0** | Architekturkorrekturen (`00002`, OpenAPI, `sqlc`-Pin, Regressionstests) | 0 | 0 | 0 | 0 | **0** | **Abgeschlossen (Etappe 4.0)** |
| **4.1** | Go-Backend-Grundstruktur, Sicherheit (ADR 0012) & Lebenszyklus | 0 | 0 | 0 | 0 | **0** | Abgenommen. Startfähiges Loopback-Binary mit React, `/auth/local` und `/healthz`. |
| **4.2** | SQLite-Pools, Goose-Embed, Transaktions-, Revisions- & Replay-Kern | 0 | 0 | 0 | 0 | **0** | Abgenommen. Verifizierter Writer/Reader-Kern, Audit, Replay und Cursor. |
| **4.3** | Projektverwaltung und persistierter lokaler Akteur | 5 | 0 | 0 | 0 | **5** | Abgenommen. Produktive Projekt-API unter `/api/v1/trees` und lokaler Akteur. |
| **4.4** | Personen, Namen, Fachfragen, Aussagen & Präferenzen (Basis) | 16 | 0 | 0 | 0 | **16** | Abgenommen. Erster genealogischer Kern-Vertikalschnitt (Schema 4). |
| **4.5** | Familienverbände, Partnerschaftsepisoden, Elternschaft & Geschwister | 13 | 2 | 0 | 0 | **15** | Abgenommen. Vollständige Verwandtschaft + DAG-Zykluspfade. |
| **4.6** | Ereignisse, historische Kalenderlogik, Zeitleiste & Orte | 16 | 1 | 0 | 0 | **17** | Abgenommen. Biografie, Kalenderarithmetik, historische Orte (Schema 5). |
| **4.6b** | *Optional / MVP+:* Historische Orts-Hierarchien | 0 | 0 | 5 | 0 | **5** | Zeitabhängige `place_hierarchies` + `place_cycle` |
| **4.7** | Quellen, Fundstellen, Transkriptionen, Belege & Kontext | 22 | 1 | 0 | 0 | **23** | Freigegeben. Quellenorientierte Forschung (76 Ops gesamt, Schema 6). |
| **4.7b** | *Optional / MVP+:* Archive, Aufbewahrungen & Befundgruppen | 0 | 0 | 15 | 0 | **15** | `repositories` (5), `holdings` (5), `report-groups` (5) |
| **4.8.1** | Storage-Architektur, Medienkonzept, ADRs & Machbarkeitsproben | 0 | 0 | 0 | 0 | **0** | Freigegeben (ADR 0013/0014, S-01–S-04, A-01–A-04; A-05 zurückgestellt). |
| **4.8.2** | Produktive Forschungsnotizen | 5 | 0 | 0 | 0 | **5** | Freigegeben. 5 Notiz-Operationen auf Schema 6 (81 Ops gesamt, 8 Zieltypen, Cursor-Pagination). |
| **4.8.3** | Lokaler Dateispeicher, Medienverwaltung & Dateijournal | 9 | 1 | 0 | 0 | **10** | Freigegeben. `LocalFSAdapter`, `file_journal`, Migration `00007`, OpenAPI `1.1.0` (91 Ops gesamt). |
| **4.8.4** | S3-Adapter (AWS SDK v2) & produktive S3-Integration (SeaweedFS) | 0 | 0 | 0 | 0 | **0** | Zur Abnahme. `S3Adapter`, Storage-Switch-Guard, SeaweedFS-4.60-Compose, Live-Vertrags-/Crash-/Release-Nachweis. |
| **4.8.5** | Gesamtabnahme Etappe 4.8 | 0 | 0 | 0 | 0 | **0** | End-to-End-Abnahme (Desktop lokal + S3), Skalierung, Sicherheit, `govulncheck`. |
| **4.9** | *Nachgelagert / MVP+:* Personenmerges, Alt-IDs & Owner-Auditansicht | 0 | 0 | 4 | 0 | **4** | Merge-Preview/Commit, `resolvePerson`, `listProjectActivity` |
| **4.10** | Stammbaum-Graph, Globale Suche, Benchmarks & Backend-Abnahme | 2 | 0 | 0 | 0 | **2** | **Backend-Abnahme für Etappe 5 (88 MVP + 4 Opt. = 92 Ops)** |
| **8** | *Etappe 8:* Mehrbenutzer-Mitgliederverwaltung & Owner-Transfer | 0 | 0 | 0 | 4 | **4** | Serverbetrieb (`members`, `owner-transfer`) |
| **Gesamt** | **Vollständiger REST-Vertrag 1.0.0** | **88** | **4** | **24** | **4** | **120** | **Eindeutige 1:1-Zuordnung aller 120 Operationen** |

---

### Detaildefinition je Teilabschnitt

#### 4.0 · Freigegebene Architekturkorrekturen (**Abgeschlossen**)
- **Ziel:** Umsetzung der freigegebenen Korrekturen F-01 bis F-07 vor Beginn der produktiven Handler-Implementierung.
- **Umgesetzt:** Additive Folgemigration `00002_audit_refinements.sql` (`assertions.supersedes_id` + FK + CHECK + Zyklustrigger + Index; `audit_by_operation_id` global UNIQUE + `audit_no_replace`-Update; Entfernung des unreferenzierten `UNIQUE(project_id, id)` auf `questions`), neue Abfragen `FindAuditByOperationId` & `ResolvePersonPortrait`, OpenAPI-Bereinigung (`ProjectActivity` vs. `AuditEntry`, `person_redirect`, `listPlaceHierarchies`, `Problem405`, `Allow`, `CacheControlNoStore`), reproduzierbare Neugenerierung von Go- und TS-Verträgen, Pinning von `sqlc v1.32.0` (`apps/api/scripts/sqlc.sh`) sowie gezielte Datenbank-, Vertrags- und TS-Regressionstests.
- **Commit-Meilenstein:** `feat(api,db): apply approved stage-4.0 schema, contract and tooling refinements`.

#### 4.1 · Go-Backend-Grundstruktur, Sicherheit & Anwendungslebenszyklus
- **Ziel:** Schlankes Go-Binary (`apps/api/cmd/radix`), Konfiguration, Datenverzeichnis-Initialisierung, Einzelinstanz-Lockfile (`radix.lock`), geordneter Shutdown (`SIGINT`/`SIGTERM`), Chi-Router und Sicherheits-Middleware gemäß ADR 0012.
- **Funktionsumfang:** CLI-Flags/Env (`--data-dir`, `--listen` default `127.0.0.1:0`, `--no-browser`), `Host`-Allowlist-Middleware, `Origin`/`Sec-Fetch-Site`-Middleware, lokaler Einmal-Launch-Token → `radix_session`-Cookie (`HttpOnly; SameSite=Strict`), `http.MaxBytesReader`, `Cache-Control: no-store`, `X-Content-Type-Options: nosniff`, CSP, zentraler RFC-9457-Fehleradapter (400/401/403/404/405 mit `Allow`/413/415/500/503), strikte Trennung `/api/v1/*` vs. SPA-Fallback.
- **Abhängigkeiten:** 4.0.
- **Domänenkonzepte / Tabellen / Queries / API-Ops:** Noch keine Fach-API-Ops; interne Bootstrap-Route `/auth/local` und `/healthz`.
- **Fachlogik & Sicherheit:** Alle 6 minimalen Sicherheitsanforderungen aus [security-and-operations.md](security-and-operations.md#2-minimale-verbindliche-sicherheitsanforderungen-ab-etappe-4-13) (DNS Rebinding, CSRF, fehlender Origin, fehlende Sitzung, Payload-Limit).
- **Tests:** Go-HTTP-Tests für fremden `Host` (403), fremden/fehlenden `Origin` bei POST/PUT/DELETE (403 `origin_denied`), fehlendes Cookie (401 `session_required` + `WWW-Authenticate`), einmalige Token-Einlösung (zweiter Versuch 401), unbekannte `/api/v1/nope` (404 JSON, kein HTML), falsche Methode (405 + `Allow`), zu großer JSON-Body (413), Lockfile gegen Zweitinstanz.
- **Abnahmekriterien:** `npm --prefix apps/web run build:radix` erzeugt das CGO-freie Binary mit React-Assets. Der Prozess startet gegen ein temporäres `--data-dir`, liefert die UI ohne Vite aus und fährt sauber herunter.
- **Entwicklungsmodus:** Der Mock-Start bleibt ein eigener Vite-/MSW-Ablauf. Geschützte, noch ausstehende Operationen antworten im Go-Server über den Vertrag mit `503 temporarily_unavailable`.
- **Ausgeschlossen:** Produktive Datenbank-Fachhandler, Server-Login, Browser-Autostart-Plattform-Feinschliff (Etappe 7).
- **Commit-Meilenstein:** `feat(api): establish Go server lifecycle, Chi router and loopback security middleware`.

#### 4.2 · SQLite-Verbindungsverwaltung, Migrationen & Transaktionsinfrastruktur
- **Ziel:** Einbettung der Goose-Migrationen (`embed.FS`), getrennter Writer- (`MaxOpenConns=1`, `_txlock=immediate`) und Reader-Pool (`MaxOpenConns=4`, `query_only=ON`), UUIDv7-Generator, Revisions- & `Operation-Id`-Replay-Framework, kanonische Unicode-NFKD-Suchnormalisierung, opaker signierter/validierter Cursor-Codec.
- **Abhängigkeiten:** 4.1.
- **Domänenkonzepte:** Transaktionsgrenzen, Projekt-Revision, Audit, Idempotenz, Cursor-Paginierung.
- **Tabellen:** `goose_db_version`, `users`, `projects`, `project_members`, `audit_log`.
- **SQL-Abfragen:** Start-PRAGMA-Check, `UpdateProjectRevisionCAS`, `FindAuditByOperationId`, `InsertAuditLog`, `EnsureLocalUser`.
- **API-Operationen:** Noch keine externen Endpunkte (interne Service-Infrastruktur).
- **Fachlogik:** Atomarer Transaktions-Wrapper `WithProjectWrite(ctx, actor, treeID, minRole, expectedRev, opID, reqDigest, fn)` und `WithProjectRead(ctx, actor, treeID, minRole, fn)` — garantiert identische Reihenfolge (Auth → Replay → Revision → Fachlogik → Revision+1 → Audit → Commit) für **alle** nachfolgenden Handler!
- **Sicherheit:** `foreign_keys=1` auf jeder Pool-Verbindung geprüft; keine SQL-Rohfehler nach außen; Cursor-Tampering → `400 invalid_cursor`, abweichende Revision → `409 cursor_stale`.
- **Tests:** Echte temporäre SQLite-DBs: Erststart-Migration, erneuter Start (idempotent), WAL-Parallelität, `SQLITE_BUSY` → 503, Rollback lässt Revision & `Operation-Id` frei, identischer Replay liefert gespeicherte Quittung, abweichender Payload mit gleicher `Operation-Id` → `409 operation_id_reused`, Cursor-Manipulation & `cursor_stale`.
- **Abnahmekriterien:** Alle Infrastruktur-Tests grün, `PRAGMA integrity_check` & `foreign_key_check` sauber.
- **Risiken:** Korrekte Kanonisierung des Request-Digests (JSON-Key-Reihenfolge ignorieren, Array-Reihenfolge bewahren).
- **Ausgeschlossen:** Fach-Domänenlogik, Backup-Export.
- **Commit-Meilenstein:** `feat(api): implement SQLite pools, embedded Goose migrations and revision/replay core`.

#### 4.3 · Projektverwaltung, Identitäten & eingebettetes Frontend
- **Ziel:** Erster vollständiger API-Durchstich für Projekte auf dem Loopback-Server aus Etappe 4.1.
- **Funktionsumfang:** Lokaler Default-User (Owner) bei Erststart, Projektliste, Neuanlage (Revision 1 + Owner + Audit), Übersicht (`TreeOverview` inkl. Counts), Umbenennen/Beschreibung/Fokus, bestätigte Projektlöschung (`Confirm-Project-Deletion: delete`).
- **Abhängigkeiten:** 4.2.
- **Domänenkonzepte:** Projekt, Projektisolation, lokale Eigentümerschaft, Revisionsstart.
- **Tabellen:** `users`, `projects`, `project_members`, `audit_log` (+ Zählungen über Kerntabellen).
- **SQL-Abfragen:** `ListUserProjects`, `GetProjectOverview`, `GetProjectCounts`, `CreateProject`, `UpdateProject`, `DeleteProject`.
- **API-Operationen (5 MVP):** `listTrees`, `createTree`, `getTree`, `updateTree`, `deleteTree`. *(Server-Mitglieder-Ops 6–9 bewusst zurückgestellt bis Etappe 8; ausstehende Routen liefern `503 temporarily_unavailable`).*
- **Fachlogik & Sicherheit:** Projektisolation (fremde `treeId` → 404, zu geringe Rolle → 403), Fokus-FK-Prüfung, Bestätigungsheader-Pflicht bei Delete, globale `Operation-Id`-Prüfung bei `createTree`.
- **Tests:** HTTP-Integrationstests inkl. Replay von `createTree`, `412 revision_conflict`, `428 revision_required`, Projektlöschung ohne Bestätigungsheader (400), Kaskade lässt zweites Projekt intakt; Smoke-Test des kompilierten Binarys mit eingebettetem Frontend.
- **Abnahmekriterien:** Go-Binary startet lokal, liefert statische UI + funktionierende `/api/v1/trees`-API, Daten überleben Neustart.
- **Ausgeschlossen:** Mehrbenutzer-Login, Mitgliederverwaltung (Etappe 8), Medien-Dateibereinigung (kommt in 4.8 hinzu).
- **Commit-Meilenstein:** `feat(api): deliver project CRUD, local actor ownership and embedded web assets`.

#### 4.4 · Personen, Namen, Fachfragen, Aussagen & Präferenzen (Kern)
- **Ziel:** Vollständige Personen-, Namens-, Eigenschafts- und Aussagenverwaltung als Rückgrat aller weiteren Module.
- **Abhängigkeiten:** 4.3.
- **Domänenkonzepte:** Person, Namensformen, Anzeigename (`selected`/`suggested`/`unnamed`), Personeneigenschaften, Fachfragen, typisierte Aussagen, Präferenzwechsel, Rückzug, Nachfolge (`supersedesId`), Löschschutz.
- **Tabellen:** `persons`, `questions`, `assertions`, `events` (Geburt/Tod-Anker), `historical_dates`, `places` (Referenz), `audit_log`.
- **SQL-Abfragen:** `ListPersons` (erweitert um Batch-Lebensdaten, `q`, `sort=name`, Filter), `GetPersonDetail`, `CreatePerson`, `Questions`/`Assertions` CRUD, `SetPreference`.
- **API-Operationen (16 MVP):** `listPersons`, `createPerson`, `getPerson`, `deletePerson`, `applyPersonChanges`, `setPersonDisplayName`, `listQuestions`, `createQuestion`, `getQuestion`, `deleteQuestion`, `listAssertions`, `createAssertion`, `getAssertion`, `updateAssertion`, `deleteAssertion`, `changePreferences`.
- **Fachlogik:** Atomare Mehrfachnamen-Anlage; `applyPersonChanges` (`add_name`, `display_new`, `display_existing`, `record_life`, `select`, `withdraw`); Abwahl-vor-Aktivierung bei `changePreferences`; Nachfolgezwang (`assertion_locked` 409) bei Inhaltsänderung an ausgewerteter Aussage; Fokus-Handling bei `deletePerson` (F-05); Aufräumen verwaister `historical_dates`.
- **Sicherheit:** Projektisolation auf jeder Frage/Aussage/Person; strenge Validierung der diskriminierten `AssertionValue`-Unions.
- **Tests:** Alle relevanten OpenAPI-Workflow-Beispiele aus `workflows.json` gegen echte Handler laufen lassen! Tests für `suggested`-Anzeigename, widersprüchliche Varianten, Präferenzwechsel + Rollback, Löschblocker mit `blockers`-Liste, Projektgrenzen.
- **Abnahmekriterien:** Personen mit mehreren Namen, widersprüchlichen Geburtsdaten und Präferenzwechsel funktionieren End-to-End über HTTP gegen echtes SQLite.
- **Risiken:** Komplexität von `applyPersonChanges` und Batch-Projektion für `PersonSummary` → `PersonSummary`-Projektionsdienst früh zentralisieren!
- **Ausgeschlossen:** Elternschafts-DAG-Prüfung (wird in 4.5 in `changePreferences` eingehängt), Initial-Evidence in `createAssertion` (4.7), Alias-Endpunkt und Merge (4.9). Die Personenprofil- und Fragenprojektion berücksichtigt vorhandene Weiterleitungen bereits in 4.4. [Operationsmatrix und Abschluss](stage-4.4-operations.md)
- **Commit-Meilenstein:** `feat(api): implement persons, names, questions, assertions and preferences`.

#### 4.5 · Familienverbände, Partnerschaftsepisoden, Elternschaft & Geschwister
- **Ziel:** Vollständiges genealogisches Beziehungsmodell inklusive Patchwork, Wiederheirat, Adoption, unbekannter Eltern, DAG-Zyklusprüfung mit Diagnosepfad und biologischer Geschwisterableitung.
- **Abhängigkeiten:** 4.4.
- **Domänenkonzepte:** Familienverband, Mitgliedschaft, Partnerschaftsepisode, Elternfrage, Familienkontext, biologischer Erfassungsstand (`bio_coverage`), azyklischer bevorzugter Graph.
- **Tabellen:** `families`, `partnership_episodes`, `questions`, `assertions`, `parentage_family_context`, View `preferred_parent_edges`, `events` (Heirat/Scheidung für `marriageStatus`).
- **SQL-Abfragen:** `ListFamilies`, `GetFamilyDetail`, `ListFamilyMembers`, `ListPartnershipEpisodes`, `ListParents`, `ListChildren`, `ListBiologicalSiblings` + Filter-/Alternativvarianten.
- **API-Operationen (15):** `listFamilies`, `createFamily`, `getFamily`, `updateFamily`, `deleteFamily`, `applyFamilyChanges`, `listFamilyMemberships`, `listFamilyParentages`, `listPartnershipEpisodes`, `createPartnershipEpisode`, `getPartnershipEpisode`, `updatePartnershipEpisode`, `deletePartnershipEpisode`, `listPersonFamilies`, `listPersonSiblings`.
- **Fachlogik:** Mindestkontext bei `createFamily`; atomare Inline-Personen (`newPersons` + `LocalRef`); Endzustands-DAG-Prüfung in Go inkl. Rückgabe von `cycle` (max. 200 Kanten, `409 preference_cycle`); Verbot von Selbstkanten (`422 self_relationship`); automatische Revalidierung/Öffnung von `bio_coverage` bei Änderung bevorzugter biologischer Eltern; `marriageStatus`-Ableitung; Einbindung der DAG-Prüfung in `changePreferences` (4.4).
- **Tests:** Adoption, Halb-/Vollgeschwister mit/ohne `bio_coverage`, Wiederheirat (2 Episoden desselben Paars), unbekannter Elternteil ohne Dummy-Person, zyklische Hypothese als Alternative erlaubt / bei Auswahl 409 mit `cycle`-Pfad, atomarer Rollback bei Inline-Person + ungültiger Kante, Verbandsauflösung mit Blockern.
- **Abnahmekriterien:** Die Familienbündel und Elternpräferenzbeispiele aus `workflows.json` laufen gegen echte Handler. Der Ahnenimplexfall wird in der bevorzugten Datenbankprojektion und den produktiven Familienoperationen geprüft. Die Beispiele des Endpunkts `getGraph` bleiben Vertragsfixtures bis Etappe 4.10. [Operationsmatrix und Abnahmebericht](stage-4.5-operations.md)
- **Ausgeschlossen:** Visuelles Layout (Client), Graph-Traversal-Endpunkt (4.10).
- **Commit-Meilenstein:** `feat(api): implement families, partnership episodes, parentage DAG and siblings`.

#### 4.6 · Ereignisse, historische Datumsangaben, Zeitleiste & Orte
- **Stand:** Alle 16 Pflichtoperationen und `getPlaceName` sind produktiv umgesetzt. [Operationsmatrix und Abnahmebericht](stage-4.6-operations.md) · [Kalendergrenzen](../historical-dates.md)
- **Abhängigkeiten:** 4.5.
- **Domänenkonzepte:** Ereignisanker, Vorkommen (`affirmed`/`open`/`denied`), Beteiligte, historische Datumsangaben & Kalenderprojektion, historische Orte & Namensvarianten.
- **Tabellen:** `events`, View `event_facts`, `historical_dates`, `places`, `place_names` (+ optional `place_hierarchies` in 4.6b).
- **SQL-Abfragen:** `PreferredLifeFacts` (korrigiert inkl. `occurred = 0`!), `ListPersonTimeline` (mit Cursor + `includeDenied`), `ListEvents`, `ListPlaces`, `SearchPlaceNames`.
- **API-Operationen (17 MVP + 5 optional 4.6b):** `listEvents`, `createEvent`, `getEvent`, `updateEvent`, `deleteEvent`, `getPersonTimeline`; `listPlaces`, `createPlace`, `getPlace`, `updatePlace`, `deletePlace`, `listPlaceNames`, `createPlaceName`, `getPlaceName`, `updatePlaceName`, `deletePlaceName`, `setPlaceDisplayName` (+ `4.6b`: 5 `place_hierarchies`-Ops mit zeitgleicher `place_cycle`-Prüfung & `possibleParentPlaces`).
- **Fachlogik:** Eigenständiges Go-Paket `internal/histdate` für Gregorianisch & Julianisch (inkl. Schalttage wie `29. Feb 1700 jul. = 11. Mär 1700 greg.`, BCE, Teilpräzision, halboffene Intervalle `[lower_day, upper_day)`, `projection_version=1`), dokumentierte Monatskonvention für Hebräisch/Französisch-Republikanisch (R-07, Projektion vorerst leer wenn nicht sicher konvertierbar), Prüfung ungültiger Tage (31. Feb → `422 invalid_historical_date`), `alternativeCount` & `mixedReportOrigins` in `TimelineEntry`.
- **Tests:** Umfassende Tabellen-Unit-Tests für `internal/histdate` (Schaltjahre 1600/1700/1900/2000, julianisch↔gregorianisch, `before`/`after`/`between`/`period`/`text`/`unknown`, Monatsfragmente ohne Jahr, vertauschte Grenzen); HTTP-Tests für `occurred=0` vs. fehlender Anker, Zeitleisten-Pagination mit NULL-`sort_day`, Ortslöschschutz.
- **Abnahmekriterien:** Alle historischen Datums-, Ereignis- und Ortsbeispiele aus `workflows.json` gegen echte Handler bestanden.
- **Risiken:** Korrekte SQLite-Keyset-Pagination bei `sort_day NULLS LAST` (Nullklasse + Wert im Cursor trennen).
- **Ausgeschlossen:** `BEF`/`AFT`-Inklusivität (Etappe 6), Geokarten.
- **Commit-Meilenstein:** `feat(api): implement events, historical calendar engine, timelines and places`.

#### 4.7 · Quellen, Fundstellen, Transkriptionen, Belege & Kontext (+ optional Archive/Befundgruppen)
- **Ziel:** Vollständige quellenorientierte Forschungsschicht.
- **Abhängigkeiten:** 4.6.
- **Domänenkonzepte:** Quelle, Fundstelle, Transkription, gerichtete Belegbewertung (`evidence`), allgemeiner Kontextlink (`citation_context`), Personen-Zitate-Sicht; optional (4.7b) Archive (`repositories`), Aufbewahrungen (`holdings`) und Befundgruppen (`report_groups`/`report_members`).
- **Tabellen:** `sources`, `citations`, `transcriptions`, `evidence`, `citation_context` (+ 4.7b: `repositories`, `holdings`, `report_groups`, `report_members`).
- **API-Operationen (22 MVP + 1 Optional = 23; plus 15 optional in 4.7b):** `sources` (5), `citations` (5), `transcriptions` (4 MVP + `getTranscription` optional), `listAssertionEvidence`, `listCitationEvidence`, `setEvidence`, `removeEvidence`, `listCitationContext`, `setCitationContext`, `removeCitationContext`, `listPersonCitations` (+ Erweiterung `createAssertion` um `initialEvidence`); `4.7b`: `repositories` (5), `holdings` (5), `report-groups` (5).
- **Fachlogik:** Quellengleichheit bei `holding_id`, Fundstellengleichheit bei `transcription_id`, Begründungspflicht bei `direction=mixed`, `citation_locked` / `transcription_locked` bei verwendeten Objekten, Löschschutz gegen referenzierte Transkriptionen, deduplizierte `listPersonCitations`.
- **Tests:** Wiederverwendbare Fundstelle an 2 Aussagen mit gegensätzlicher Richtung (`supports` vs. `contradicts`), gemischte Bewertung ohne Grund (422), Löschschutz-Ketten (Quelle → Fundstelle → Transkription → Beleg → Befundgruppe), fremde Quelle/Aufbewahrung (409).
- **Abnahmekriterien:** Kompletter quellenorientierter Workflow inkl. Befundgruppen-Beispiele aus `workflows.json` grün.
- **Commit-Meilenstein:** `feat(api): implement sources, citations, transcriptions, evidence and report groups`.

#### 4.8 · Forschungsnotizen, Storage-Architektur, Dateijournal & sichere Medien (unterteilt in 4.8.1–4.8.5)
- **Aufteilung:** Aufgrund erweiterter Anforderungen an lokale, selbst gehostete (SeaweedFS) und Cloud-S3-Medienspeicherung sowie mehrseitige PDF-Workflows ist Etappe 4.8 in fünf einzeln freizugebende Unteretappen gegliedert ([Detailplan und Abnahmekriterien 4.8.2–4.8.5](stage-4.8-plan.md)):
  - **4.8.1 – Storage-Architektur und Medienkonzept:** Providerneutrale Go-`BlobStore`-Schnittstelle ([Storage-Architektur](../storage-architecture.md)), Medien-, Sicherheits- und Backup-/Migrationskonzept, [ADR 0013](../decisions/0013-storage-abstraktion-und-objektspeicher.md), [ADR 0014](../decisions/0014-medienkonsistenz-und-dateijournal.md), [Schema-/OpenAPI-Abgleich](stage-4.8.1-schema-api-alignment.md) und isolierte Machbarkeitsproben. Keine produktiven Code- oder Schemaänderungen.
  - **4.8.2 – Produktive Forschungsnotizen:** 5 MVP-Operationen (`notes`) auf bestehendem Schema 6 (8 Zieltypen, Cursor-Pagination, Replay, Audit).
  - **4.8.3 – Lokaler Dateispeicher, Medienverwaltung und Dateijournal:** `LocalFSAdapter` (`os.OpenRoot`), `file_journal` + freigegebene additive Migration `00007`, Magic-Byte-/Formatvalidierung, 9 Medien-Operationen inkl. HTTP-Range-Requests (`206`/`416`) für PDFs, Zwei-Stufen-Freigabe ohne lange SQLite-Locks, Crash-Recovery und Projektlöschung mit Dateibereinigung.
  - **4.8.4 – S3-Adapter und Integrationstests:** `S3Adapter` mit AWS SDK for Go v2 (`BaseEndpoint`, `UsePathStyle`, `RequestChecksumCalculationWhenRequired`), reproduzierbare Integrationstests (SeaweedFS `weed mini`) sowie `storage verify` und verlustfreie Migration Lokal ↔ S3 ↔ S3.
  - **4.8.5 – Gesamtabnahme:** Vollständige End-to-End-, Sicherheits-, Skalierungs-, Browser- und Release-Abnahme für Etappe 4.8.
- **API-Operationen (14 MVP + optional `HEAD /content`):** `notes` (5 in 4.8.2), `listMedia`, `uploadMedia`, `getMedia`, `updateMedia`, `deleteMedia`, `downloadMedia`, `listMediaLinks`, `setMediaLink`, `removeMediaLink` (9 in 4.8.3).
- **Ausgeschlossen in 4.8:** OCR, KI-Transkription, GEDZIP (Etappe 6), Cloud-Bereitstellung, Desktop-Verpackung, produktive Frontend-Medienansichten (Etappe 5).

#### 4.9 · Personenmerges, Alt-ID-Weiterleitung & Audit-Ansicht *(nachgelagerter Baustein)*
- **Ziel:** Geführter Personenmerge, explizite Alt-ID-Auflösung und Aktivitätsabruf.
- **Abhängigkeiten:** 4.8, Freigabe F-02 & F-05.
- **Domänenkonzepte:** Duplikatzusammenführung, Konfliktvorschau, Weiterleitung, Aktivitätsprotokoll.
- **Tabellen:** `person_redirects`, `audit_log` + alle 15+ eingehenden Person-Tabellen.
- **API-Operationen (4):** `previewPersonMerge`, `mergePersons`, `resolvePerson`, `listProjectActivity` (+ Einbau Alias-Auflösung in `getPerson`, `getGraph`, personenbezogene Unterlisten sowie `409 person_merged` in Schreibhandlern).
- **Fachlogik:** Deterministische Konflikterkennung (alle 10 `MergeConflictKind`), Revision-Match (`merge_preview_stale`), vollständige Konsolidierung ohne Verlust von Aussage-/Beleg-IDs, flaches Umhängen eingehender Redirects, DAG-Endprüfung, Blockade bei Selbsthypothese.
- **Tests:** Mehrstufiger Merge (`A→B`, `B→C`), Konfliktvorschau → veraltete Revision (412) → fehlende Entscheidung (409) → gültiger Commit → Read auf Alt-ID (200 mit kanonischer ID) → Write auf Alt-ID (409 `person_merged`), Selbsthypothese blockiert, Rollback lässt beide Personen intakt.
- **Hinweis zur Sequenzierung:** Falls der Nutzer Etappe 5 (Frontend-Integration) früh starten möchte, kann **4.9 ohne Risiko parallel oder nach Etappe 5** umgesetzt werden, solange `resolvePerson` für aktive Personen trivial `kind: "active"` liefert.
- **Commit-Meilenstein:** `feat(api): implement person merge preview/commit, alias resolution and activity log`.

#### 4.10 · Stammbaum-Graph, Globale Suche & Backend-Gesamtintegration
- **Ziel:** Leistungsfähige Graph- und Such-Endpunkte sowie vollständige Backend-Abnahme inkl. Benchmarks.
- **Abhängigkeiten:** 4.8 (bzw. 4.9).
- **Domänenkonzepte:** Begrenzter Stammbaum-Ausschnitt, Ahnenimplex, Frontier, globale Suche.
- **Tabellen & Queries:** `preferred_parent_edges`, `partnership_episodes`, `parentage_family_context`, `traversal.sql` (oder budgetierte Go-BFS), `assertions_name_search`, `place_names_search`, Facetten-Queries.
- **API-Operationen (2 MVP):** `getGraph`, `searchProject`.
- **Fachlogik:** `getGraph` mit `direction`, `depth` (0..8), `maxNodes` (1..500), `includePartners`, 4.000-Zustands-Budget, 2.000-Kanten-Limit, 50.000-Kanten-/500-ms-Schutz (`422 graph_too_large`), `frontier`, `truncated`, `ancestorCountsComplete` + biologische Ahnenimplex-Zählung (sättigt bei 2); `searchProject` über 6 Facetten mit NFKD-Normalisierung und 50.000-Kandidaten-Grenze (`422 search_too_broad`).
- **Tests:** Alle 47 `workflows.json`-Beispiele gegen den **echten** Go-Server + echtes SQLite ausführen! Star-Graph (`graph_too_large`), Ahnenimplex-Fixture, 5.000-/50.000-Personen-Messung für `GET /persons?sort=name`, `birthPlaceId`, `missingBirthDate`, `getGraph` und `searchProject`.
- **Abnahmekriterien:** Vollständige Etappe-4-Abnahme gemäß `projekt-kontext.md` §9 (neues Datenverzeichnis, Neustart-Persistenz, alle MVP-Endpunkte vertragskonform, Sicherheits- & Performance-Suite grün).
- **Commit-Meilenstein:** `feat(api): implement bounded graph traversal, global search and full backend integration suite`.

---

## 3. Frontend-Integrationsplan für Etappe 5 (§16)

### 3.1 Befund zum bestehenden React-Prototyp (`apps/web`)

Die Code-Prüfung von `apps/web/src` bestätigt eine saubere, modulare Basis (React 19, Vite 8, TanStack Router/Query, React Flow, Tailwind 4, `openapi-fetch`), aber **tiefe strukturelle Unterschiede** zum verbindlichen Vertrag 1.0.0:
- `src/app/project.tsx` (`WorkspaceProvider`) lädt aktuell **einen einzigen** `/trees/{treeId}/workspace`-Blob (`Project`), aus dem sämtliche Routen (`home`, `people`, `families`, `tree`, `archive`) synchron filtern, sortieren und Beziehungen ableiten.
- `src/api/client.ts` nutzt `schema.d.ts` (eingefroren aus `openapi/legacy/prototype-0.4.1.yaml`), kennt weder `If-Project-Revision`, `Operation-Id`, RFC-9457-`Problem` (`code`, `errors`, `currentRevision`, `blockers`, `cycle`) noch `Project-Revision`-Response-Header.
- `src/routes/people.tsx` filtert „Geburtsdatum fehlt“ gegen `person.birth` und sortiert lokal; `src/routes/tree.tsx` berechnet Verbindungslinien (`diagramLines`) aus dem gesamten `Project`-Objekt statt aus serverseitig gelieferten `parentEdges`/`partnerEdges`.
- `src/mocks/store.ts` arbeitet mit sprechenden Alt-IDs (`emil`, `ahrens`) in Local Storage (`radix-demo-v3`) statt kanonischer UUIDv7.
- **Bewertung der Vite-Warnung `use no memo`:** `vite build` meldet `MODULE_LEVEL_DIRECTIVE` in `node_modules/react-compiler-runtime/dist/index.js:14` (indirekt über `@xyflow/react@13.1.0`). Da Radix keinen React Compiler einsetzt und der Bundler die Direktive lediglich entfernt, besteht **kein technisches oder Laufzeitrisiko** — es handelt sich um einen dokumentierten Build-Hinweis; kein Vendor-Patch nötig.

### 3.2 Zwingende Änderungen vor der Backend-Anbindung

1. **Neuer API-Transportlayer (`src/api/v1/`):** Neuer `openapi-fetch`-Client gegen `src/api/contract/schema.d.ts` mit `credentials: 'same-origin'`, RFC-9457-`ProblemError`-Parser, automatischer `Operation-Id`-Erzeugung (clientseitige UUIDv7 pro Schreibabsicht, stabil über Retries), `Project-Revision`-Tracking pro Projekt und zentraler 401-/403-/412-Behandlung.
2. **Entkopplung vom monolithischen `WorkspaceProvider`:** `WorkspaceProvider` behält nur aktives `treeId`, Projektliste (`GET /trees`), Projektübersicht (`GET /trees/{treeId}`), Theme und projektbezogene UI-Filter/Favoriten — **nicht** mehr alle Personen/Familien/Quellen im Context.
3. **Cache-Invalidierungs-Architektur (TanStack Query):** Hierarchische Query-Keys `['trees', treeId, 'overview' | 'persons' | 'person' | 'families' | 'graph' | 'events' | 'places' | 'sources' | 'notes' | 'media' | 'search', ...]`; nach erfolgreicher Mutation laufende Queries des Projekts abbrechen (`cancelQueries`), anhand `WriteReceipt.affected` (bzw. bei `moreAffected`/Präferenz/Merge projektweit) invalidieren und die gelesene `Project-Revision` monoton aktualisieren. Projektwechsel/401 leert den Cache des verlassenen Projekts vollständig.

### 3.3 Schrittweise Migrationsstrategie (Prototyp bleibt maximal lange lauffähig)

Um den abgenommenen Prototyp während Etappe 5 nicht wochenlang zu brechen, erfolgt die Umstellung in **sechs geordneten Schritten**:

1. **5.1 · Transport, Dev-Proxy & Projektkontext:** Vite-Dev-Proxy `/api` + `/auth` → lokales Go-Backend konfigurieren; neuen v1-API-Client, `ProblemError`, Revision-Store und `useInfiniteQuery`-Helfer aufbauen; neuen v1-MSW-Demo-Handler (`radix-demo-v4` mit UUIDv7-Fixtures) parallel anlegen.
2. **5.2 · Übersicht, Personenliste & Personenprofil:** `home.tsx`, `people.tsx`, `person-editor.tsx` auf `getTree`, `listPersons` (paginiert + Server-Filter), `getPerson`, `createPerson`, `applyPersonChanges` und typisierte `DisplayName`/`LifeFact`-Komponenten umstellen; gemeinsame `EmptyState`/`ErrorState` und `412 revision_conflict`-Dialog (Bewahrung der Formulareingaben!) einbauen.
3. **5.3 · Stammbaum (React Flow):** `tree.tsx` auf `getGraph` (`nodes`, `parentEdges`, `partnerEdges`, `families`, `frontier`, `truncated`, `sharedAncestor`) umstellen; Tiefe 0–8 und Frontier-Nachladen aktivieren; `diagramLines` aus Graph-Kanten statt Voll-Workspace speisen.
4. **5.4 · Familien & Beziehungen:** `families.tsx` und `family-editor.tsx` auf `listFamilies`, `getFamily`, `createFamily`, `applyFamilyChanges` (getrennte Mitgliedschaft, Episoden, Elternfragen inkl. unbekannter Eltern und Alternativen) umstellen; Zyklusfehler (`preference_cycle` mit Pfad) lesbar anzeigen.
5. **5.5 · Ereignisse, historische Daten, Orte, Quellen, Notizen & Medien:** `GenealogicalDateField` (Originaltext + Form + Qualifikator + Kalender), `HistoricalPlacePicker`, getrennte Quellen-/Fundstellen-/Transkriptions-/Beleg-Dialoge, Präferenzwechsel-Dialog (`changePreferences`), echter Medien-Upload/Download im `SourceViewer` und Notizen mit 8 Link-Typen anbinden.
6. **5.6 · Abschaltung Legacy & Produktions-Einbettung:** Erst wenn **alle 6 Arbeitsansichten** gegen das echte Go-Backend laufen und die E2E-Suite auf v1 (sowohl real als auch v1-MSW) grün ist, erfolgt der saubere Schnitt:
   - **Entfernen:** `openapi/legacy/prototype-0.4.1.yaml`, `apps/web/src/api/schema.d.ts`, `api:legacy`-Script, `/workspace`-Queries, alte 0.4.1-MSW-Handler & `radix-demo-v1..v3`-Migrationen.
   - **Beibehalten:** `apps/web/src/api/contract/schema.d.ts` (wird kanonisches `src/api/schema.d.ts`), v1-MSW ausschließlich für Demo-/Unit-Tests (im Produktions-Build weiterhin komplett tree-shaken!).
   - **Einbetten:** Build-Skript kopiert `apps/web/dist/` → `apps/api/internal/webassets/dist/` und baut das produktive `CGO_ENABLED=0`-Go-Binary.

---

## 4. Verbindliche Teststrategie für Etappe 4 & 5 (§20)

Ausschließlich **fiktive genealogische Daten** und synthetische Medien in allen Tests. Keine realen Personendaten.

### 4.1 Testpyramide & Umgebungstrennung

| Teststufe | Werkzeug | Ohne Docker ausführbar? | Ziel & Pflichtabdeckung |
| --- | --- | :---: | --- |
| **1. Go-Unit-Tests** | `CGO_ENABLED=0 go test ./...` | **Ja (nativ)** | Kalenderarithmetik (`internal/histdate`), NFKD-Suchnormalisierung, Cursor-Codec, DAG-Zykluspfadberechnung, MIME-/Dateinamenprüfung, Merge-Konfliktlogik. |
| **2. SQLite- & Migrations-Tests** | `go test ./internal/database` (echte temporäre Dateien in `t.TempDir()`) | **Ja (nativ)** | Goose Up / Repeat-Up / Upgrade von `00001→00002`, `PRAGMA integrity_check` & `foreign_key_check`, WAL-Parallelität, `SQLITE_BUSY`, FK auf jeder Pool-Verbindung, Transaktions-Rollbacks. |
| **3. Repository- & Fachlogik-Tests** | `go test ./internal/...` (echte temporäre SQLite-DB) | **Ja (nativ)** | Projektisolation, Revisions-CAS, `Operation-Id`-Replay & `operation_id_reused`, Präferenzwechsel, `bio_coverage`-Revalidierung, Löschblocker, Medien-Dateijournal + Absturz-Recovery-Simulation. |
| **4. HTTP-Vertrags- & Security-Tests** | `httptest` + echter Chi-Router + `kin-openapi` | **Ja (nativ)** | Alle 42 `workflows.json`-Fälle gegen echte Handler; `Host`-Spoofing, fehlender/fremder `Origin`, fehlende/ungültige Sitzung (401), Rollenmatrix `viewer`/`editor`/`owner` (403 vs. 404), 412/428/413/415, `Cache-Control: no-store`, `Content-Disposition: attachment`. |
| **5. Performance-Regressions-Tests** | `RADIX_SCHEMA_BENCH=1 go test` (opt-in / Meilenstein) | **Ja (nativ)** | 100 / 5.000 / 50.000 Personen: `EXPLAIN QUERY PLAN` (keine unbeabsichtigten Full Scans auf `audit_log` oder Kerntabellen), Laufzeit-Mediane für `listPersons` (`sort=name`), `getGraph`, `searchProject`. |
| **6. Frontend Unit-, DOM- & Client-Tests** | `npm run test` (Vitest + Testing Library + Node-MSW) | **Ja (nativ)** | API-Client (Revision, `Operation-Id`, RFC-9457-Fehler), Cache-Invalidierung nach Mutation/412, `GenealogicalDateField`, Formular-Validierung, Graph-Layout. |
| **7. Frontend-Backend-Integration & Browser-E2E** | Playwright + `axe-core` gegen **echtes Go-Binary** (Etappe 5) + v1-Mock | **Docker-Container** (`mcr.microsoft.com/playwright:v1.66.1-noble`) auf macOS | Vollständiger E2E-Durchstich: Projekt anlegen → Personen, Familien, Adoption, Ereignisse, Orte, Quellen, Belege, Notiz, Medien-Upload → **Go-Backend neu starten** → vollständige Persistenz & Darstellung in Hell/Dunkel bei 1440×900, 1280×800 und 390×844 prüfen + Produktions-Smoke (kein Service Worker). |

### 4.2 Umgang mit Umgebungsfehlern (Lehre aus Etappe 3.3)

- **Strenge Trennung:** Schlägt der Browser- oder Docker-Daemon-Start fehl (`SIGTRAP`, `unexpected EOF`, fehlendes Container-Socket), wird dies als **Umgebungsfehler (Test offen / nicht abgeschlossen)** protokolliert — niemals als „bestanden“ und nicht blind als Anwendungsregression gewertet.
- **Reproduzierbares Container-Profil:** Browser-E2E im Container läuft mit begrenzten Ressourcen (`--cpus=3 --memory=3g --shm-size=512m`) und `--workers=1 --retries=0`, um Ressourcenengpässe auf Docker Desktop auszuschließen.
- **Schneller täglicher Feedback-Loop ohne Docker:** 100 % der Go-Backend-Tests, SQLite-Tests, HTTP-Vertragstests, `sqlc`, `go vet`, ESLint, Typecheck, Vitest und Vite-Builds laufen nativ in unter 15 Sekunden komplett ohne Docker.
