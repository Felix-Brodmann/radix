# Traceability-Matrix, Schema-, Vertrags- & Berechtigungsprüfung

Dieses Dokument liefert die architekturübergreifende Durchgängigkeitsprüfung (§5), die Einzelprüfung aller 31 STRICT-Tabellen (§7), die Klassifizierung aller 120 REST-Operationen samt Implementierungsmatrix für Etappe 4 (§9) sowie die vollständige Berechtigungsmatrix (§14).

---

## 1. Architekturübergreifende Traceability-Matrix (§5)

| Domänenkonzept | SQLite-Speicherung | DB-Garantien | Erforderliche Go-Fachlogik | REST-Repräsentation & Schreibops | Lesemodelle | Frontend (Ist 0.4.1 → Ziel 1.0.0) | GEDCOM (5.5.1 / 7.0) | Vorhandene Tests | Fehlende Tests (Etappe 4/5/6) |
| --- | --- | --- | --- | --- | --- | --- | --- | --- | --- |
| **Projekt & Revision** | `projects` (`id`, `name`, `description`, `focus_person_id`, `revision`) | UUIDv7-CHECK, `revision >= 0`, FK Fokus auf eigene Person, Projekt-CASCADE | Owner-Anlage, Compare-and-Set-Revision, `Operation-Id`-Replay, Projektlöschung + Medien-Cleanup | `GET/POST /trees`, `GET/PUT/DELETE /trees/{treeId}` | `TreeSummary`, `TreeOverview`, `TreeCounts` | Ist: `WorkspaceProvider`, Projektmanager; Ziel: ohne `/workspace`, Revisionen | `HEAD`/`TRLR` (Projektname im Dialog; kein interner Export) | `schema_test.go` (Fälle 1, 14, 18), `contract_test.go`, `management.spec.ts` | Echte Revisionskonflikte (412/428), Replay nach Neustart, Fokus-Clearing |
| **Benutzer & Rollen** | `users`, `project_members` | Rollen-CHECK (`owner/editor/viewer`), PK `(project_id, user_id)`, FK `users` | Lokaler impliziter Owner, mind. 1 aktiver Owner, atomarer Owner-Transfer, Session-Middleware | `GET /members`, `PUT/DELETE /members/{userId}`, `POST /owner-transfer` | `ProjectMember` | Ist: nicht vorhanden; Ziel: Etappe 8 (lokal implizit) | Bewusst ausgeschlossen | `schema_test.go` (Rollen-CHECK), `contract_test.go` (Rollenmetadaten) | Last-Owner-Schutz, 403 vs. 404 Projektisolation, Disabled-User |
| **Person & Identität** | `persons`, `person_redirects` | UUIDv7, Immunitäts-Trigger, Ausschluss aktiver/weitergeleiteter IDs, keine Ketten | UUIDv7-Gen, Alias-Auflösung (Read 200 / Write 409 `person_merged`), Fokus-Handling bei Delete | `GET/POST /persons`, `GET/DELETE /persons/{id}`, `GET /resolution`, `POST /changes`, `PUT /display-name` | `PersonSummary`, `PersonDetail`, `PersonResolution` | Ist: `people.tsx`, `person-editor.tsx`; Ziel: paginiert, `DisplayName.selection`, Alias-Banner | `INDI` (neue XREFs, keine internen UUIDv7) | `schema_test.go` (Fälle 2, 15, 16), `contract_test.go` | Batch-Projektion, `sort=name`, Alias-Write-409, Merge-Ziel-Delete |
| **Personennamen** | `questions(kind='name')`, `assertions(name_*)` | Typ-FK, `name_full`/`search_key` Pflicht, genau 1 `is_display_name` pro Person, 1 `is_preferred` pro Frage | Unicode-NFKD+Case-Fold-Normalisierung, `suggested`-Fallback, Nachfolge bei ausgewerteten Namen | Über `createPerson`, `applyPersonChanges`, `setPersonDisplayName`, `questions`/`assertions` | `DisplayName`, `Question`, `Assertion(NameValueRead)` | Ist: 3 Felder + 10 Aliase; Ziel: getrennte Namensfragen & Varianten | `INDI.NAME`, `TYPE`, Teile, `FONE/ROMN` (5) / `TRAN` (7) | `schema_test.go` (Fall 2), `performance_test.go` (`SearchPersons`) | Unicode-Normalisierung, `suggested`-Fallback, Multi-Sprach-Export |
| **Personeneigenschaften** | `questions(kind='property')`, `assertions(text_value, date_id, place_*)` | Kategorien-CHECK (`occupation`, `education`, `affiliation`, `recorded_sex`, `custom`+Label) | Trennung Eigenschaft vs. Ereignis, `recorded_sex` steuert keine Rollen | `questions`/`assertions` (`PropertyValue`) | `Question`, `Assertion(PropertyValueRead)` | Ist: nur `Person.occupation`; Ziel: typisierte Eigenschaften im Profil | `SEX`, `OCCU`, `EDUC`, `RELI`, `NATI`, `TITL`, `FACT` | `schema_test.go` (Typ-CHECK) | CRUD-Tests aller Eigenschaftskategorien, `SEX X`→5.5.1-Verlust |
| **Fachfragen & Aussagen** | `questions`, `assertions` (inkl. `supersedes_id` in Migration 00002) | Zusammengesetzter Typ-FK, Feldmasken-CHECKs, max. 1 `is_preferred`, `is_preferred => active`, `supersedes_id`-FK derselben Frage + Selbstref-CHECK + Zyklustrigger | Slot-Vergabe, Präferenzbündel (Abwahl vor Aktivierung), referenzielle Nachfolge (`supersedes_id`), Rückzugsregeln | `questions` CRUD, `assertions` CRUD, `POST /preferences` | `Question`, `Assertion`, `WriteReceipt` | Ist: Beleg-Freitext `claim`; Ziel: erstklassige Varianten & Präferenzdialog | Bevorzugte Projektion (kompatibel); Alternativen in Bericht/Notiz | `schema_test.go` (Fälle 2–5, 17, `TestStage40AuditRefinements`), `contract_test.go` | `assertion_locked`, Multi-Choice-Präferenz-Rollback |
| **Familienverbände & Mitgliedschaft** | `families`, `questions(kind='membership')`, `assertions(family_value_id, flag_value)` | Typ-FK, `flag_value IN (0,1)`, FK `families` | Mindestkontext bei Anlage, Überlappungsprüfung, Verbandsauflösung mit Blocker-Meldung | `families` CRUD, `POST /families/{id}/changes`, `GET /memberships`, `GET /persons/{id}/families` | `FamilySummary`, `FamilyDetail`, `FamilyMembership` | Ist: `families.tsx`, `family-editor.tsx`; Ziel: Trennung Mitgliedschaft/Episode/Eltern | `FAM`, `HUSB/WIFE/CHIL`, `FAMS/FAMC` | `schema_test.go` (Fall 6, 7), `families.spec.ts` | Mindestkontext-Check, historische Mitgliedschaft als Delete-Blocker |
| **Partnerschaftsepisoden** | `partnership_episodes`, `questions(kind='partners')`, `assertions(person_value_id, second_person_id)` | FK `families`, `person_value_id < second_person_id` (keine Selbstpartner) | Wiederheirat desselben Paars, `marriageStatus`-Ableitung (`affirmed`/`denied`/`open`) aus Episoden-Ereignissen | `episodes` CRUD + `add_episode` in `applyFamilyChanges` | `PartnershipEpisode`, `PartnerEdge` | Ist: `Family.union` (1 Paar/Verband); Ziel: mehrere Episoden/Verband | Eigener `FAM` je Episode (oder geordneter `MARR`/`DIV`) | `schema_test.go` (Fall 6) | `marriageStatus`-Ableitung bei `denied` vs. `open`, Episoden-Delete |
| **Elternschaft & Graph** | `questions(kind='parentage', 'bio_coverage')`, `assertions`, `parentage_family_context`, View `preferred_parent_edges` | Keine Selbstkante, `parent_edges_by_parent` UNIQUE, 2 Zyklustrigger über alle 4 Arten, `assertion_kind='parentage'` | Endzustands-DAG + Zykluspfad (max 200), `bio_coverage`-Revalidierung, Graph-BFS + Budgets (50k Kanten / 500 ms), Ahnenimplex-Zählung (sättigt bei 2) | `add_parentage`/`attach`/`detach` in `applyFamilyChanges`, `GET /parentages`, `GET /siblings`, `GET /graph` | `Graph`, `GraphNode`, `ParentageEdge`, `Sibling` | Ist: `tree.tsx`, `layout.ts` (Tiefe 1–2); Ziel: Tiefe 0–8, Frontier, Budget, alle 4 Arten | `FAMC`/`PEDI`/`BIRT.FAMC`/`ADOP.FAMC`, kein Zyklus im Export | `schema_test.go` (Fälle 7–10, 17), `performance_test.go`, `TestAuditCascadeTriggerBypass` | Go-Zykluspfad-Ausgabe, `bio_coverage`-Reset, `graph_too_large` (422), Star-Graph |
| **Ereignisse & Zeitleiste** | `events`, View `event_facts`, Fragen `occurrence`/`event_date`/`event_place`/`participant` | Genau 1 Hauptbezug, `events_one_life_anchor` (1 Geburt/1 Tod), Heirat/Scheidung an Episode | `occurred=0` vs. fehlender Anker unterscheiden (`PreferredLifeFacts`-Fix!), Alternativen-Vorschau, `mixedReportOrigins` | `events` CRUD, `GET /persons/{id}/timeline`, `record_life` in `applyPersonChanges` | `EventSummary`, `EventDetail`, `TimelineEntry`, `LifeFact` | Ist: `archive.tsx`, `research-form.tsx`; Ziel: 1 Geburts-/Todesanker, Beteiligte | `BIRT/DEAT/BAPM/MARR/DIV/EVEN/NO` u. a. | `schema_test.go` (Fälle 3–5), `performance_test.go`, `research.spec.ts` | `includeDenied`, Cursor mit NULL-`sort_day`, Teilnehmer-Deduplizierung |
| **Historische Daten** | `historical_dates` | Form-/Komponenten-/Bound-CHECKs, `lower_day < upper_day`, `projection_version` | Kalenderarithmetik (greg./jul./hebr./franz.), echte Monatslängen, Tagesachse, Chronologie-Warnungen (**Monatsmapping R-07**) | Eingebettet in `EventDateValue`, `PlaceNameInput`, `PlaceHierarchyInput`, `Source`, `NameValue` usw. | `HistoricalDateRead` (`value` + `projection`) | Ist: Freitext + einfache Präzision; Ziel: strukturiertes `GenealogicalDateField` | `DATE`, Kalender-Escapes (5) / Keywords (7), `PHRASE`, `BEF/AFT` (**R-07**) | `schema_test.go` (Fall 11), `check_fixtures.py` (Jul. 1700-02-29) | Schaltjahre, BCE, hebr./franz. Kalender, vertauschte Intervallgrenzen |
| **Historische Orte** | `places`, `place_names`, `place_hierarchies` | WGS84-CHECK, 1 `is_display` je Ort, keine Selbsthierarchie, eindeutige Hierarchiezeile | Zeitgleiche Ortszyklusprüfung (`place_cycle`), historische Elternauflösung (`possibleParentPlaces`), NFKD-`search_key` | `places`, `names`, `hierarchies` CRUD (16 Ops!), `PUT /display-name` | `PlaceSummary`, `PlaceDetail`, `ResolvedPlaceValue` | Ist: Ort + Alternativnamen + Region-Text; Ziel: Hierarchien & historische Zuordnung | `PLAC`, `FORM`, `MAP`, `TRAN`/`FONE`/`ROMN` (Hierarchie-Verlust) | `schema_test.go` (Fall 12) | `place_cycle` bei überlappenden Zeiten, `possibleParentPlaces` |
| **Quellen, Archive, Fundstellen, Befundgruppen** | `repositories`, `sources`, `holdings`, `citations`, `transcriptions`, `evidence`, `report_groups`, `report_members`, `citation_context` | Quellengleichheit bei `holding_id`, Fundstellengleichheit bei `transcription_id`, `mixed => reason`, 4-fach-FK auf `report_members`, `citation_context` genau 1 Ziel | `citation_locked` / `transcription_locked`, Befundgruppen-Konsistenz, `GET /persons/{id}/citations`-Vereinigung | 38 Operationen unter Tag `Forschung` | `SourceSummary/Detail`, `Citation`, `Evidence`, `ReportGroup`, `CitationContext` | Ist: flache Quelle + Beleg mit Status; Ziel: Quelle/Archiv/Fundstelle/Bewertung/Gruppe | `SOUR`, `REPO`, `CALN`, `PAGE`, `DATA.TEXT`, `QUAY` (Richtung/Gruppe nur Notiz/Profil) | `schema_test.go` (Fälle 5, 13, 15), `check_fixtures.py` (2 Geburtsblöcke) | `citation_locked`, `mixed`-Validierung, Personen-Zitate-Dedup |
| **Forschungsnotizen** | `notes`, `note_links` | `state` CHECK, `updated_at >= created_at`, genau 1 Ziel-FK, eindeutiges Paar | Plaintext-Bereinigung, Link-Ersetzung bei PUT, `legacyDate` ohne erfundenes Datum | `notes` CRUD (5 Ops) | `Note` | Ist: `archive.tsx`; Ziel: 8 Zieltypen inkl. `assertion`/`citation` | `NOTE`/`SNOTE`, `CONT`/`CONC` (Status/Titel kein Standard) | `schema_test.go` (Fall 15), `research.spec.ts` | Cursor mit NULL-`updated_at`, Filter `targetKind`+`targetId` |
| **Medien** | `media`, `media_links` | `storage_path = 'media/'\|\|project_id\|\|'/'\|\|id`, `available => byte_size IS NOT NULL`, `segment != '' => citation_id` | Staging, Magic-Byte-/Formatprüfung (6 MIME-Typen), SHA-256, `os.OpenRoot`, Dateijournal (**R-11**), `portraitMediaId` (**R-04**) | `media` CRUD, `uploadMedia`, `downloadMedia`, `media_links` (9 Ops) | `MediaItem`, `MediaLink` | Ist: statische Demo-Porträts; Ziel: echter Upload/Download/SourceViewer | `OBJE`, `FILE`, `FORM`, GEDZIP (nach Medienfreigabe) | `schema_test.go` (Fall 15), `contract_test.go` (Multipart) | MIME-Spoofing (415), korrupte Dateien (`invalid_media`), Crash-Recovery, `media_unavailable` |
| **Importherkunft** | `import_runs`, `external_identifiers` | Genau 1 Ziel-FK (11 Zieltypen), `external_xref` UNIQUE je Import, `xref => namespace='gedcom'` | Mehrphasiger GEDCOM-Import, XREF-Staging, Originalerhalt (offene Erweiterung Etappe 6) | Noch keine REST-Endpunkte (geplant additiv für Etappe 6) | — | Ist: Mock-Hinweis; Ziel: Import-/Export-Wizard (Etappe 6) | Kern der Import-/Export-Provenienz | `schema_test.go` (Fall 14) | Vollständiger Import-Commit, Originalerhalt, Roundtrip (Etappe 6) |
| **Audit & Merge** | `audit_log`, `person_redirects` | Append-only-Trigger, `revision > 0` UNIQUE, `audit_by_operation_id` global UNIQUE (Migration 00002), Redirect-Trigger | Replay-Payload-Hash, Merge-Vorschau (10 Konfliktarten), transaktionaler Merge, getrennte `ProjectActivity` (redigiert) vs. `AuditEntry` (Owner) | `GET /activity`, `POST /person-merges/preview`, `POST /person-merges` | `ProjectActivity` (Overview), `AuditEntry` (`/activity`), `MergePreview`, `MergeReceipt` | Ist: nicht vorhanden; Ziel: Etappe 5/6 | Bewusst ausgeschlossen (nur natives Backup) | `schema_test.go` (Fall 16, `TestStage40AuditRefinements`), `contract_test.go` (`TestStage40ContractRefinements`) | Vollständiger Merge-Konfliktlöser, Replay-Kollision (`operation_id_reused`) |

---

## 2. Prüfung des SQLite-Schemas (31 STRICT-Tabellen) (§7)

Alle 31 Tabellen aus `apps/api/internal/database/migrations/00001_initial.sql` sind `STRICT`, verwenden kanonische 36-Zeichen-UUIDv7 (`TEXT`), trennen Projektgrenzen per zusammengesetztem Fremdschlüssel `(project_id, ...)` und setzen auf `ON DELETE NO ACTION` für fachliche Referenzen sowie `ON DELETE CASCADE` primär für Projektlöschung (`projects`) und reine Besitzdetails (`transcriptions`, `report_members`).

| Gruppe & Tabellen | Befund & Integritätsbewertung | Konkreter Handlungsbedarf |
| --- | --- | --- |
| **Betrieb (3):** `users`, `projects`, `project_members` | Sauber normalisiert. `projects.focus_person_id` ist FK-gesichert auf eigene Projektperson. | `deletePerson`-Verhalten bei gesetztem `focus_person_id` in Go festlegen (F-05). Letzter aktiver Owner bleibt Go-Invariante. |
| **Kernidentitäten (4):** `persons`, `families`, `partnership_episodes`, `events` | Ausgezeichnet. `events_one_life_anchor` garantiert max. 1 Geburt/1 Tod pro Person; Heirat/Scheidung sind auf `episode_id` beschränkt. `persons`-Trigger schützt gegen Wiederverwendung von Redirect-IDs. | Keine strukturelle Vereinfachung sinnvoll. |
| **Fragen & Aussagen (3):** `questions`, `assertions`, `parentage_family_context` | Fachlich stark, aber Speicher- und Indextreiber Nr. 1 (**74,8 %** der DB-Größe nach Migration 00002). In Etappe 4.0 wurden `assertions.supersedes_id` (inkl. FK, CHECK, Zyklustrigger & Index) ergänzt und der unreferenzierte `questions`-Autoindex (`UNIQUE(project_id, id)`) entfernt (**−17,66 MiB** bei 50k). | Go muss Whitespace-`place_text` und leeres `place_parts='[]'` am HTTP-Rand abweisen. |
| **Zeit & Orte (3):** `historical_dates`, `places`, `place_names`, `place_hierarchies` (4 Tab.) | Sehr gute Trennung von Original, Deutung und regenerierbarer Tagesprojektion. `place_hierarchy_exact` verhindert Duplikate auch bei `date_id IS NULL`. | Go validiert Kalenderarithmetik, Monatsmapping (R-07), `start_era != ''` und zeitgleiche Ortszyklen. `historical_dates` hat keine eigene Löschkaskade bei Assertions-Löschung → Go muss verwaiste `historical_dates`-Zeilen beim Löschen einer Aussage/Ortsname/Quelle mitaufräumen! |
| **Quellen & Befunde (7):** `repositories`, `sources`, `holdings`, `citations`, `transcriptions`, `evidence`, `report_groups`, `report_members` (8 Tab.) | Vorbildliche referentielle Integrität: `holdings` sichert Quellengleichheit in `citations`, `transcriptions` sichert Fundstellengleichheit in `evidence`/`report_groups`, `report_members` erzwingt Ereignis+Fundstelle+Frage+Belegpaar. `holdings`, `transcriptions` und `report_groups` haben unreferenzierte `UNIQUE(project_id, id)`-Constraints (geringes Volumen, aber konsistent mitbefunden). | Go muss vor `DELETE citations` prüfen, ob Transkriptionen von `evidence`/`report_groups` referenziert sind (SQLite blockiert das über `NO ACTION` auf `evidence`/`report_groups` gegen das `ON DELETE CASCADE` auf `transcriptions` — in Etappe 4.7 explizit testen!). |
| **Medien, Notizen & Kontext (5):** `media`, `notes`, `citation_context`, `note_links`, `media_links` | Starke polymorphe Absicherung via typisierte Nullable-FK-Spalten + `CHECK (sum = 1)` + partielle Indizes je Zieltyp. `media.storage_path`-CHECK verhindert Pfadmanipulation in der DB. | `media_links` fehlt Porträt-Auswahl (F-06). `media` braucht Dateijournal-Ergänzung für Absturzsicherheit (F-08). `citation_context`, `note_links`, `media_links` tragen unreferenzierte `UNIQUE(project_id, id)`. |
| **Herkunft (2):** `import_runs`, `external_identifiers` | Projekt- und importisolierte XREFs über `external_xref` sauber abgesichert. 11 typisierte Ziel-FKs mit 11 partiellen Indizes (leer = vernachlässigbarer Platz). | In Etappe 6 um Originalbestand und Strukturindex ergänzen ([gedcom-decisions.md](gedcom-decisions.md)). |
| **Audit & Redirects (2):** `audit_log`, `person_redirects` | Append-only- und Retention-Trigger sauber wirksam. Migration `00002` ergänzt installationsweit eindeutiges `audit_by_operation_id` und schärft `audit_no_replace`. Aktive Merge-Ziele bleiben für das MVP bewusst löschgeschützt (`person_redirect` in `ObjectKind`). | Keine offenen Schema-Blocker für Etappe 4.1. |

> **Wichtiger subtiler Fund (Orphan-Risiko bei `historical_dates`):** Da `historical_dates` von `assertions`, `place_names`, `place_hierarchies` und `sources` referenziert wird (jeweils 1:1 genutzt, aber über FK `date_id -> historical_dates`), entfernt das Löschen einer Aussage oder das Ersetzen eines Datums bei `PUT` die alte `historical_dates`-Zeile **nicht automatisch**. Die Go-Fachlogik in Etappe 4 muss beim Ersetzen/Löschen von `date_id`-Referenzen unbenutzte `historical_dates`-Zeilen innerhalb derselben Transaktion mitlöschen (oder explizit testen, dass keine Datenleichen akkumulieren).

---

## 3. Vollständige Klassifizierung der REST-Operationen (§9) & Implementierungsmatrix Etappe 4

Jede der **120 ursprünglichen Operationen** des Vertrags 1.0.0 ist eindeutig **genau einem** Implementierungsabschnitt (`4.3`, `4.4`, `4.5`, `4.6`, `4.6b`, `4.7`, `4.7b`, `4.8`, `4.9`, `4.10`, `8`) und **genau einem** Status zugeordnet:
- **MVP (88 Ops):** Zwingende Kernoperationen für den ersten produktiven lokalen Betrieb (4.3–4.8 + 4.10).
- **Optional (4 Ops):** Schmale Komfort-Einzeloperationen innerhalb der MVP-Schnitte (4.5, 4.6, 4.7), die bei geringem Aufwand mitumgesetzt oder zunächst ausgelassen werden können (MVP-Durchstich gesamt: **88 + 4 = 92 Ops**).
- **Später · MVP+ (24 Ops):** Nachgelagerte Forschungs- und Merge-Schnittstellen (`4.6b`: 5, `4.7b`: 15, `4.9`: 4).
- **Später · Etappe 8 (4 Ops):** Mehrbenutzer-Rollenverwaltung für den optionalen Serverbetrieb (`8`: 4).

| # | Methode & Pfad (rel. zu `/api/v1`) | `operationId` | Rolle | Status | Abschnitt | Prüfbefund / Hinweis (Stand Etappe 4.0) |
| ---: | --- | --- | --- | --- | :---: | --- |
| 1 | `GET /trees` | `listTrees` | session | **MVP** | **4.3** | Kernfunktion |
| 2 | `POST /trees` | `createTree` | session | **MVP** | **4.3** | **F-04 behoben:** `audit_by_operation_id` + `FindAuditByOperationId` |
| 3 | `GET /trees/{treeId}` | `getTree` | viewer | **MVP** | **4.3** | **F-02 behoben:** liefert redigierte `ProjectActivity` (ohne `actorUserId`/`reason`) |
| 4 | `PUT /trees/{treeId}` | `updateTree` | owner | **MVP** | **4.3** | Umbenennen, Beschreibung, Fokus |
| 5 | `DELETE /trees/{treeId}` | `deleteTree` | owner | **MVP** | **4.3** | `Confirm-Project-Deletion: delete`; Medien-Cleanup ab 4.8 |
| 6 | `GET /trees/{treeId}/members` | `listProjectMembers` | owner | **Später (Etappe 8)** | **8** | Erst für Mehrbenutzer-Servermodus benötigt |
| 7 | `PUT /trees/{treeId}/members/{userId}` | `setProjectMember` | owner | **Später (Etappe 8)** | **8** | Erst für Mehrbenutzer-Servermodus benötigt |
| 8 | `DELETE /trees/{treeId}/members/{userId}` | `removeProjectMember` | owner | **Später (Etappe 8)** | **8** | Erst für Mehrbenutzer-Servermodus benötigt |
| 9 | `POST /trees/{treeId}/owner-transfer` | `transferProjectOwnership` | owner | **Später (Etappe 8)** | **8** | Erst für Mehrbenutzer-Servermodus benötigt |
| 10 | `GET /trees/{treeId}/activity` | `listProjectActivity` | owner | **Später (MVP+)** | **4.9** | **F-02 behoben:** eigenes Owner-Schema `AuditEntry` (mit `actorUserId`, `reason`) |
| 11 | `GET /trees/{treeId}/persons` | `listPersons` | viewer | **MVP** | **4.4** | Produktiv. Neuer SQL-Plan für Namenssortierung und kombinierte Geburtsfilter in 4.10 |
| 12 | `POST /trees/{treeId}/persons` | `createPerson` | editor | **MVP** | **4.4** | Kernfunktion |
| 13 | `GET /trees/{treeId}/persons/{personId}` | `getPerson` | viewer | **MVP** | **4.4** | Produktiv. Bestehende Weiterleitungen im Read, Porträt aus gemeinsamer Projektion |
| 14 | `DELETE /trees/{treeId}/persons/{personId}` | `deletePerson` | editor | **MVP** | **4.4** | **F-05 behoben:** Fokus auf `NULL`, Merge-Ziel-Blocker `person_redirect` |
| 15 | `GET /trees/{treeId}/persons/{personId}/resolution` | `resolvePerson` | viewer | **Später (MVP+)** | **4.9** | Produktiv ab Personenmerge (vorher trivial `active`) |
| 16 | `POST /trees/{treeId}/persons/{personId}/changes` | `applyPersonChanges` | editor | **MVP** | **4.4** | Zentraler atomarer Personenedit |
| 17 | `PUT /trees/{treeId}/persons/{personId}/display-name` | `setPersonDisplayName` | editor | **MVP** | **4.4** | Direkte Anzeigenamenswahl im Profil |
| 18 | `GET /trees/{treeId}/persons/{personId}/families` | `listPersonFamilies` | viewer | **MVP** | **4.5** | Personenprofil-Familienliste |
| 19 | `GET /trees/{treeId}/persons/{personId}/siblings` | `listPersonSiblings` | viewer | **MVP** | **4.5** | Nutzt `ListBiologicalSiblings` |
| 20 | `GET /trees/{treeId}/persons/{personId}/timeline` | `getPersonTimeline` | viewer | **MVP** | **4.6** | Kernfunktion Profil-Zeitleiste |
| 21 | `GET /trees/{treeId}/persons/{personId}/citations` | `listPersonCitations` | viewer | **MVP** | **4.7** | Gebündelte Quellenansicht im Personenprofil |
| 22 | `GET /trees/{treeId}/families` | `listFamilies` | viewer | **MVP** | **4.5** | Kernfunktion |
| 23 | `POST /trees/{treeId}/families` | `createFamily` | editor | **MVP** | **4.5** | Atomare Anlage mit Inline-Personen & Mindestkontext |
| 24 | `GET /trees/{treeId}/families/{familyId}` | `getFamily` | viewer | **MVP** | **4.5** | Kernfunktion |
| 25 | `PUT /trees/{treeId}/families/{familyId}` | `updateFamily` | editor | **MVP** | **4.5** | Verbandslabel bearbeiten |
| 26 | `DELETE /trees/{treeId}/families/{familyId}` | `deleteFamily` | editor | **MVP** | **4.5** | Kontrolliertes Auflösen mit Blocker-Liste |
| 27 | `POST /trees/{treeId}/families/{familyId}/changes` | `applyFamilyChanges` | editor | **MVP** | **4.5** | Kernbefehl für Mitgliedschaft, Episoden, Elternschaft |
| 28 | `GET /trees/{treeId}/families/{familyId}/memberships` | `listFamilyMemberships` | viewer | **MVP** | **4.5** | Vollständige Liste + `includeAlternatives` |
| 29 | `GET /trees/{treeId}/families/{familyId}/parentages` | `listFamilyParentages` | viewer | **MVP** | **4.5** | Kontext-Elternschaften + Alternativen |
| 30 | `GET /trees/{treeId}/families/{familyId}/episodes` | `listPartnershipEpisodes` | viewer | **MVP** | **4.5** | Episodenliste eines Verbands |
| 31 | `POST /trees/{treeId}/families/{familyId}/episodes` | `createPartnershipEpisode` | editor | **Optional** | **4.5** | Überlappt mit `add_episode` in `applyFamilyChanges` |
| 32 | `GET /trees/{treeId}/families/{familyId}/episodes/{episodeId}` | `getPartnershipEpisode` | viewer | **Optional** | **4.5** | Detail bereits in `listPartnershipEpisodes` enthalten |
| 33 | `PUT /trees/{treeId}/families/{familyId}/episodes/{episodeId}` | `updatePartnershipEpisode` | editor | **MVP** | **4.5** | Episodenlabel ändern |
| 34 | `DELETE /trees/{treeId}/families/{familyId}/episodes/{episodeId}` | `deletePartnershipEpisode` | editor | **MVP** | **4.5** | Unreferenzierte Episode entfernen |
| 35 | `GET /trees/{treeId}/questions` | `listQuestions` | viewer | **MVP** | **4.4** | Zentraler Einstieg für Variantenforschung |
| 36 | `POST /trees/{treeId}/questions` | `createQuestion` | editor | **MVP** | **4.4** | Für Eigenschaften, zusätzliche Namen, Beteiligte, Elternfragen |
| 37 | `GET /trees/{treeId}/questions/{questionId}` | `getQuestion` | viewer | **MVP** | **4.4** | Einzelfrage |
| 38 | `DELETE /trees/{treeId}/questions/{questionId}` | `deleteQuestion` | editor | **MVP** | **4.4** | Leere Frage aufräumen |
| 39 | `GET /trees/{treeId}/questions/{questionId}/assertions` | `listAssertions` | viewer | **MVP** | **4.4** | **F-01 behoben:** liest `assertions.supersedes_id` direkt |
| 40 | `POST /trees/{treeId}/questions/{questionId}/assertions` | `createAssertion` | editor | **MVP** | **4.4** | Variante (initiale Fundstelle/Beleg ab 4.7 ergänzt) |
| 41 | `GET /trees/{treeId}/assertions/{assertionId}` | `getAssertion` | viewer | **MVP** | **4.4** | **F-01 behoben:** liest `assertions.supersedes_id` direkt |
| 42 | `PUT /trees/{treeId}/assertions/{assertionId}` | `updateAssertion` | editor | **MVP** | **4.4** | Status/Forschungsstand/redaktionelle Korrektur |
| 43 | `DELETE /trees/{treeId}/assertions/{assertionId}` | `deleteAssertion` | editor | **MVP** | **4.4** | Unreferenzierte, abgewählte Variante löschen |
| 44 | `POST /trees/{treeId}/preferences` | `changePreferences` | editor | **MVP** | **4.4** | Atomarer Präferenzwechsel (DAG-/Bio-Prüfung ab 4.5) |
| 45 | `GET /trees/{treeId}/graph` | `getGraph` | viewer | **MVP** | **4.10** | Produktiv. Bevorzugte Kanten, Aliasauflösung, Frontier und Budgets |
| 46–50 | `GET/POST/GET/PUT/DELETE .../events[/{eventId}]` (5 Ops) | `*Event` | viewer / editor | **MVP** | **4.6** | Ereignis-CRUD inkl. initialer Aussagen |
| 51–55 | `GET/POST/GET/PUT/DELETE .../events/{eventId}/report-groups[/{reportId}]` (5 Ops) | `*ReportGroup` | viewer / editor | **Später (MVP+)** | **4.7b** | Befundgruppen-CRUD |
| 56–60 | `GET/POST/GET/PUT/DELETE .../places[/{placeId}]` (5 Ops) | `*Place` | viewer / editor | **MVP** | **4.6** | Kern-Ortsverwaltung |
| 61, 62, 64, 65 | `GET/POST/PUT/DELETE .../places/{placeId}/names[/{placeNameId}]` (4 Ops) | `list/create/update/deletePlaceName` | viewer / editor | **MVP** | **4.6** | Historische Ortsnamen verwalten |
| 63 | `GET .../places/{placeId}/names/{placeNameId}` | `getPlaceName` | viewer | **Optional** | **4.6** | Detail bereits in `listPlaceNames` enthalten |
| 66–70 | `GET/POST/GET/PUT/DELETE .../places/{placeId}/hierarchies[/{hierarchyId}]` (5 Ops) | `listPlaceHierarchies`, `create/get/update/deletePlaceHierarchy` | viewer / editor | **Später (MVP+)** | **4.6b** | **F-07 behoben:** `listPlaceHierarchies` |
| 71–75 | `GET/POST/GET/PUT/DELETE .../sources/{sourceId}/holdings[/{holdingId}]` (5 Ops) | `*Holding` | viewer / editor | **Später (MVP+)** | **4.7b** | Aufbewahrungen/Signaturen in Archiven |
| 76, 77, 79, 80 | `GET/POST/PUT/DELETE .../citations/{citationId}/transcriptions[/{transcriptionId}]` (4 Ops) | `list/create/update/deleteTranscription` | viewer / editor | **MVP** | **4.7** | Transkriptionen für SourceViewer |
| 78 | `GET .../citations/{citationId}/transcriptions/{transcriptionId}` | `getTranscription` | viewer | **Optional** | **4.7** | Detail bereits in `listTranscriptions` enthalten |
| 81 | `PUT /trees/{treeId}/places/{placeId}/display-name` | `setPlaceDisplayName` | editor | **MVP** | **4.6** | Auswahl des Orts-Anzeigenamens |
| 82–86 | `GET/POST/GET/PUT/DELETE .../sources[/{sourceId}]` (5 Ops) | `*Source` | viewer / editor | **MVP** | **4.7** | Kern-Quellenverwaltung |
| 87–91 | `GET/POST/GET/PUT/DELETE .../repositories[/{repositoryId}]` (5 Ops) | `*Repository` | viewer / editor | **Später (MVP+)** | **4.7b** | Archive als eigene Entität |
| 92–96 | `GET/POST/GET/PUT/DELETE .../citations[/{citationId}]` (5 Ops) | `*Citation` | viewer / editor | **MVP** | **4.7** | Kern-Fundstellen |
| 97–100 | `GET /assertions/{id}/evidence`, `GET /citations/{id}/evidence`, `PUT/DELETE .../evidence/{citationId}` (4 Ops) | `*Evidence` | viewer / editor | **MVP** | **4.7** | Gerichtete Belegbewertungen |
| 101–103 | `GET/PUT/DELETE .../citations/{citationId}/context[/{targetKind}/{targetId}]` (3 Ops) | `*CitationContext` | viewer / editor | **MVP** | **4.7** | Allgemeine Quellenkontexte |
| 104–108 | `GET/POST/GET/PUT/DELETE .../notes[/{noteId}]` (5 Ops) | `*Note` | viewer / editor | **MVP** | **4.8** | Forschungsnotizen |
| 109–114 | `GET/POST/GET/PUT/DELETE .../media[/{mediaId}]`, `GET .../content` (6 Ops) | `*Media`, `uploadMedia`, `downloadMedia` | viewer / editor | **MVP** | **4.8** | **F-06 behoben:** `ResolvePersonPortrait`; Dateijournal in 4.8 |
| 115–117 | `GET/PUT/DELETE .../media/{mediaId}/links[/{targetKind}/{targetId}]` (3 Ops) | `*MediaLink` | viewer / editor | **MVP** | **4.8** | Verknüpfung an Person, Quelle, Fundstelle (`?segment=...`) |
| 118–119 | `POST .../person-merges/preview`, `POST .../person-merges` (2 Ops) | `previewPersonMerge`, `mergePersons` | editor | **Später (MVP+)** | **4.9** | Optional nach MVP (`projekt-kontext.md` §5) |
| 120 | `GET /trees/{treeId}/search` | `searchProject` | viewer | **MVP** | **4.10** | Produktiv. Sechs Treffertypen, Präfix und Revisionscursor |

**Ursprüngliche Summenprüfung**

| Abschnitt | MVP | Optional | Später (MVP+) | Später (Etappe 8) | Summe |
| --- | ---: | ---: | ---: | ---: | ---: |
| **4.3** · Projekte | 5 | 0 | 0 | 0 | **5** |
| **4.4** · Personen, Fragen, Aussagen & Präferenzen | 16 | 0 | 0 | 0 | **16** |
| **4.5** · Familien, Episoden, Elternschaft & Geschwister | 13 | 2 | 0 | 0 | **15** |
| **4.6** · Ereignisse, Kalender, Zeitleiste & Orte | 16 | 1 | 0 | 0 | **17** |
| **4.6b** · Historische Orts-Hierarchien | 0 | 0 | 5 | 0 | **5** |
| **4.7** · Quellen, Fundstellen, Transkriptionen, Belege & Kontext | 22 | 1 | 0 | 0 | **23** |
| **4.7b** · Archive, Aufbewahrungen & Befundgruppen | 0 | 0 | 15 | 0 | **15** |
| **4.8** · Forschungsnotizen, Dateijournal & Medien | 14 | 0 | 0 | 0 | **14** |
| **4.9** · Personenmerges, Alt-IDs & Owner-Auditansicht | 0 | 0 | 4 | 0 | **4** |
| **4.10** · Stammbaum-Graph & Globale Suche | 2 | 0 | 0 | 0 | **2** |
| **8** · Mehrbenutzer-Mitgliederverwaltung & Owner-Transfer | 0 | 0 | 0 | 4 | **4** |
| **Gesamt** | **88** | **4** | **24** | **4** | **120** |


### Produktiver Status im Vertrag 1.1.0

Methode, Pfad und `operationId` wurden gegen das OpenAPI-Dokument, die Freischaltung in `productionRoute` und die konkreten Methoden von `projectServer` abgeglichen. Der folgende Status gilt für sämtliche oben aufgeführten Zeilen. Die Release-Fixtures und Domänentests prüfen fachliche Abläufe zusätzlich zum strukturellen Abgleich.

| Status | Anzahl | Zugehörige Operationen |
| --- | ---: | --- |
| Produktiver ursprünglicher MVP | **88/88** | Alle ursprünglichen Zeilen `MVP`, einschließlich `getGraph` und `searchProject` |
| Produktiv, ursprünglich optional | **4/4** | `createPartnershipEpisode`, `getPartnershipEpisode`, `getPlaceName`, `getTranscription` |
| Produktiv, additiv seit 1.1.0 | **1** | `headMedia` (`HEAD …/media/{mediaId}/content`) |
| Bewusst zurückgestellt, 4.6b | **5** | `listPlaceHierarchies`, `createPlaceHierarchy`, `getPlaceHierarchy`, `updatePlaceHierarchy`, `deletePlaceHierarchy` |
| Bewusst zurückgestellt, 4.7b | **15** | Je fünf Listen-/Detail-/Schreiboperationen für `repositories`, `holdings` und `report-groups` |
| Bewusst zurückgestellt, 4.9 | **4** | `previewPersonMerge`, `mergePersons`, `resolvePerson`, `listProjectActivity` |
| Bewusst zurückgestellt, Etappe 8 | **4** | `listProjectMembers`, `setProjectMember`, `removeProjectMember`, `transferProjectOwnership` |
| Unimplementiert im freigegebenen Backend-MVP | **0** | Alle 88 Pflichtoperationen sind freigeschaltet |
| Gesamt 1.1.0 | **121** | **93 produktiv**, **28 bewusst zurückgestellt** |

Die ausstehenden Routen sind registriert und antworten bei gültiger Sitzung und Anfrage mit `503 temporarily_unavailable`. Die vorgelagerte Sitzungsprüfung kann `401 session_required` liefern. Die Personendetail- und Graphabfrage lösen bestehende Alt-IDs auf. `resolvePerson` als separater Endpunkt und das Anlegen von Aliasbeziehungen durch Merge bleiben in 4.9.

Weitere additive Änderungen aus 4.8.3 betreffen Byte-Ranges (`206`/`416`), Familien- und Ereignis-Medienlinks, PDF-Seitenbereiche, Medienmetadaten und primäre Porträts. Sie erweitern vorhandene Operationen. OpenAPI 1.1.0 erhält in 4.10 keine neuen Operationen oder Felder. [Medien-Vertragsabgleich](stage-4.8.1-schema-api-alignment.md) · [Backend-Abschluss](stage-4.10-acceptance.md)

---

## 4. Vollständige Berechtigungsmatrix (§14)

Rollenhierarchie: `owner` ⊃ `editor` ⊃ `viewer`. Unbekannte oder nicht zugängliche `treeId` liefert stets `404 not_found` (keine Existenzoffenlegung); bekannte `treeId` mit unzureichender Rolle liefert `403 permission_denied`. Im lokalen Einzelbenutzerbetrieb hat die lokale Sitzung für lokale Projekte stets die Rolle `owner`.

| Funktionsbereich | `session` (ohne Projekt) | `viewer` | `editor` | `owner` | Sicherheits-/Datenschutzhinweis |
| --- | --- | --- | --- | --- | --- |
| Projektliste & Neuanlage (`GET/POST /trees`) | Ja (nur eigene Projekte) | Ja | Ja | Ja | Serverbetrieb: Neuanlage nur für aktive Konten; keine öffentliche Registrierung. |
| Projektübersicht & Fach-GETs (48 Ops) | — | Ja | Ja | Ja | `getTree` liefert redigierte `ProjectActivity` ohne `actorUserId`/`reason` (F-02 behoben). |
| Medien-Download (`GET /media/{id}/content`) | — | Ja | Ja | Ja | Sitzung + Projektmitgliedschaft + `media.project_id` zwingend vor Dateizugriff prüfen; `Content-Disposition: attachment`, `no-store`. |
| Fachwrites (Personen, Familien, Ereignisse, Orte, Quellen, Belege, Notizen, Medien — 60 Ops) | — | Nein (403) | Ja | Ja | Alle mit `If-Project-Revision` + `Operation-Id` + `Origin`-Prüfung. |
| Personenmerge (`preview`, `commit` — 2 Ops) | — | Nein (403) | Ja | Ja | Irreversibler Identitätseingriff; im Mehrbenutzerbetrieb optional später auf `owner` beschränkbar (aktuell `editor` gemäß `x-radix-role`). |
| Projekteinstellungen & Projektlöschung (`PUT/DELETE /trees/{id}`) | — | Nein (403) | Nein (403) | Ja | Löschung zusätzlich mit `Confirm-Project-Deletion: delete`. |
| Mitglieder & Eigentümerübergabe (`members`, `owner-transfer` — 4 Ops) | — | Nein (403) | Nein (403) | Ja | Letzter aktiver Owner darf nicht entfernt oder herabgestuft werden (`last_owner`). |
| Änderungsnachweise (`GET /activity`) | — | Nein (403) | Nein (403) | Ja | Eigenes Owner-Schema `AuditEntry` mit `actorUserId` und `reason` (F-02 behoben). |
| **GEDCOM-Import (Etappe 6, geplant)** | Neues Projekt: Ja (aktive Sitzung) | Nein | Ja (neues Projekt / künftig Bestand) | Ja | Hochgeladene Dateien sind privat an Akteur/Projekt gebunden; Originale niemals öffentlich. |
| **GEDCOM-Export (Etappe 6, geplant)** | — | **Offen (nur reduziert?)** | Ja | Ja | Ungefilterter Export ist eine Massenoffenlegung privater Daten (Notizen, Medien, Lebende); Empfehlung: kompatibel/voll nur `editor`/`owner`, reduziert optional `viewer` nach Freigabe. |
| **Backup & Restore (Etappe 6/7/8, geplant)** | — | Nein | Nein | Ja (bzw. Instanz-Admin) | Native Backups enthalten die komplette SQLite-DB (inkl. aller Projekte, Audit, Originale, Benutzer) → streng auf lokalen Betreiber / Server-Admin beschränken! |
