# Etappe 4.6 · Operationsmatrix

Alle Handler liegen im generierten Chi-Routing unter `/api/v1/trees/{treeId}`. Viewer lesen im autorisierten Projektsnapshot. Editor schreiben über `writeResearch` und den zentralen Command-Kern mit Vorrevision, Replay und Audit. Jede Mutation wird auch bei Fehlern im letzten Schritt als atomare Einheit geprüft.

| Status, REST-Operation und Chi-Handler | Fachbefehl und SQL | Integrität und vorgesehene Prüfung |
| --- | --- | --- |
| MVP · `listEvents` · `GET /events` · `ListEvents` | `PageEvents`, bevorzugte Werte und aktive Alternativen im Batch | Filterpaar, Vorkommen, Projekt, Tagesachse/UUID, NULL-Keyset, Cursor-Scope und Revision |
| MVP · `createEvent` · `POST /events` · `CreateEvent` | `createEvent`, `InsertEvent`, bestehende Frage-, Datums-, Aussage- und Auswahlbefehle | UUIDv7, Hauptbezug, Geburts-/Tod-Singleton, wiederholbare Typen, Projektisolation, atomarer Rollback, Replay |
| MVP · `getEvent` · `GET /events/{eventId}` · `GetEvent` | `ReadEvent`, `EventResearchCounts`, `EventQuestions` und gemeinsame Projektion | Ausgewählte IDs, Alternativen, Beleganzahl, Befundherkunft, begrenzte Fragenliste |
| MVP · `updateEvent` · `PUT /events/{eventId}` · `UpdateEvent` | `ReplaceEventMetadata` | Titel/Detail ersetzen, unveränderlicher Typ und Hauptbezug, Revision und Replay |
| MVP · `deleteEvent` · `DELETE /events/{eventId}` · `DeleteEvent` | `EventDependencies`, `RemoveEvent` | Fragen, Fundstellen, Befundgruppen, Notizen und Herkunft als typisierte Blocker. Leerer Anker löschbar |
| MVP · `getPersonTimeline` · `GET /persons/{personId}/timeline` · `GetPersonTimeline` | `PagePersonTimeline`, Batchprojektion aus `event_facts` | Direkte Anker und bevorzugte Beteiligungen deduplizieren, Vergleich mit Lebensdaten und Profilvorschau, offene/verneinte Werte, Pagination |
| MVP · `listPlaces` · `GET /places` · `ListPlaces` | `PagePlaces`, `SearchPlaces`, Anzeigenamenprojektion | UUID-Keyset, Unicode-Präfix über alle Namensformen, deduplizierte Treffer, gleiche Namen an verschiedenen Orten |
| MVP · `createPlace` · `POST /places` · `CreatePlace` | `InsertPlace`, `InsertPlaceName`, `SetPlaceNameDisplay` | Koordinatenintervall, atomare initiale Namensformen samt Auswahl, Gültigkeit und Validierung des Index |
| MVP · `getPlace` · `GET /places/{placeId}` · `GetPlace` | `ReadPlace`, `PlaceCounts` | Zähler der Namensformen und vorhandenen Hierarchien, Projektisolation |
| MVP · `updatePlace` · `PUT /places/{placeId}` · `UpdatePlace` | `ReplacePlace` | Koordinatenpaare und Ersatz optionaler Metadaten unter stabiler ID |
| MVP · `deletePlace` · `DELETE /places/{placeId}` · `DeletePlace` | `PlaceDependencies`, `RemovePlace` | Aussagen, Namen, Hierarchien, Notizen, Fundstellen und Herkunft schützen. Leere Ortsidentität löschbar |
| MVP · `listPlaceNames` · `GET /places/{placeId}/names` · `ListPlaceNames` | `PagePlaceNames`, historische Gültigkeit im Batch | Namens-Pagination, Ortszugehörigkeit, Originalschreibweise |
| MVP · `createPlaceName` · `POST /places/{placeId}/names` · `CreatePlaceName` | `InsertPlaceName`, gemeinsamer Datumsbefehl | Standort und Namensart, Unicode-Suchschlüssel, historisches Intervall, Location |
| Komfort · `getPlaceName` · `GET /places/{placeId}/names/{placeNameId}` · `GetPlaceName` | `ReadPlaceName`, gemeinsame Namensprojektion | Gleicher Wert wie in der Liste, falscher Ort liefert 404 |
| MVP · `updatePlaceName` · `PUT /places/{placeId}/names/{placeNameId}` · `UpdatePlaceName` | `ReplacePlaceName`, `DeleteUnusedResearchDate` | Stabile Namens-ID, bestehende Namenswahl, Original-Ortsaussagen bleiben erhalten |
| MVP · `deletePlaceName` · `DELETE /places/{placeId}/names/{placeNameId}` · `DeletePlaceName` | `PlaceNameDependencies`, `RemovePlaceName`, `DeleteUnusedResearchDate` | Kontext und Anzeigenamenswahl schützen, ausdrückliche Abwahl, nur unreferenzierte Gültigkeit entfernen |
| MVP · `setPlaceDisplayName` · `PUT /places/{placeId}/display-name` · `SetPlaceDisplayName` | `SetPlaceNameDisplay` nach `ClearPlaceNameDisplay` | Gleicher Ort, `null` für Abwahl, deterministischer Fallback, atomare Auswahl |

Der Prüfplan umfasst temporäre SQLite-Datenbanken, authentifizierte HTTP-Workflows, synthetische Beleg- und Befundfixtures, Kalenderreferenzwerte, Revision, Rechte und Rollback, Neustart am CGO-freien Release-Binary sowie Abfragepläne für 100, 5.000 und 50.000 Personen. Die vollständige Regression umfasst Generatoren, SQLite-Integrität, Go, offizielle Online-Schwachstellendatenbank, GEDCOM und die bestehende Produktions- und Mock-Oberfläche.

## Abschlussbericht

### Lieferumfang und fachliche Projektionen

Auf `feat/go-backend` sind alle 16 MVP-Operationen und die zusätzliche Komfortoperation `getPlaceName` aktiv. Zusammen mit den 36 zuvor produktiven Operationen stehen 53 lokale Fachoperationen zur Verfügung. Ereignisse können Personen, Familienverbänden oder einer Partnerschaftsepisode zugeordnet sein. Geburt und Tod haben je Person einen eigenen Singleton. Andere Ereignisse können mit jeweils eigener UUIDv7 wiederholt auftreten. Vorkommen, Datierung, Ortsangabe und Beteiligung bleiben eigene Fachfragen mit typisierten Aussagen. Die generierten Chi-Schnittstellen binden sämtliche Routen von Etappe 4.6 ein.

Widersprüchliche Datierungen und Ortsangaben bleiben als Alternativen am selben Anker. Inhaltliche Änderungen an ausgewerteten Aussagen führen über eine neue Variante mit `supersedesId`. Der bestehende Präferenzbefehl schreibt eine neue Wahl oder hebt die Wahl mit `null` auf. Die Modelle für Personenprofil, Personenliste, Familienprofil und Zeitleiste lesen dieselbe bevorzugte Projektion. Das Ereignisdetail zählt vorhandene Belege und Befundgruppen. Die Zeitleiste kennt bis sechs aktive Alternativen je Ereignis und zeigt die separat zugeordneten Gruppen der gewählten Werte. Bei disjunkter Herkunft erscheint `mixedReportOrigins`. Familien- und Episodenereignisse sind über die Fachroute oder Familienvorschau sichtbar. In der Personenzeitleiste erscheint ein fremder Hauptbezug durch eine explizite bevorzugte Beteiligung.

Orte und Namensformen besitzen eigene stabile IDs. Historische und alternative Formen sind durchsuchbar. Zwei gleich geschriebene Orte bleiben eigenständige Identitäten. Ortsaussagen können eine Orts-ID, eine unaufgelöste Originalangabe oder beides enthalten. Die Wahl eines anderen Anzeigenamens lässt die Orts-ID und den dokumentierten Wortlaut der Aussage bestehen. Koordinaten sind optional und werden als gültiges Paar mit optionaler Genauigkeit verarbeitet.

### Kalender, Integrität und Performance

Die zentrale Datums-Engine unterscheidet Wortlaut, historische Komponenten und regenerierbare Projektion. Gregorianische und julianische Datierungen erhalten bei vollständiger chronologischer Deutung eine gemeinsame Tagesachse. Der französisch-republikanische Kalender verwendet die belegte zivile Konkordanz von I bis XIV. Der hebräische Kalender prüft die kalenderabhängigen Monatslängen im dokumentierten AM-Bereich. Ein fehlender Projektionswert kennzeichnet die ausstehende Deutung. Unsichere qualifizierte Datierungen können einen Sortieranker liefern, Teilpräzision bleibt als Intervall erkennbar. Goose-Version 5 ergänzt belastbare Projektionen aus älteren Beständen. [Kalenderregeln, Monatsnummern und unabhängige Referenzen](../historical-dates.md)

Lesen verwendet die Viewer-Rolle und einen konsistenten SQLite-Snapshot. Schreiben verwendet die Editor-Rolle, Projektbezug, Vorrevision, Operations-ID, Replay und Audit in der bestehenden IMMEDIATE-Transaktion. Abhängige Ressourcen werden als typisierte Löschblocker gemeldet. Fachfragen und belegte Ereignisse, Ortsnamen, verknüpfte Orte, vorhandene Hierarchien, Kontextfundstellen, Notizen und Herkunft bleiben physisch geschützt. Die synthetischen Tests prüfen auch bereits vorhandene Medienlinks über ihre typisierten Ziele und die projektweite Löschgrenze. [Persistenz- und Löschregeln](../rest-api-persistence.md#ereignisse-historische-daten-und-orte-in-etappe-46)

Die 14 SQL-Messungen reichen bis zu 72.540 Ereignissen, 10.000 Orten und 30.000 Ortsnamen. Bei 50.000 Personen lag die projektweite sortierte Ereignisseite bei 214,946 ms und die Personenzeitleiste bei 0,582 ms. Die Seitenauswahl begrenzt die vollständigen Feld- und Befundprojektionen. Projektweite chronologische Listen haben weiterhin Abfragekosten proportional zum relevanten Bestand. [Datensatzgrößen, SQL-Pläne und Messwerte](../sqlite-verification.md#produktive-ereignis-und-ortsabfragen-in-etappe-46)

### Release-Nachweis und Abgrenzung

Der CGO-freie Release-Workflow richtete zwei lokale Sitzungen über zwei Prozessstarts ein. Er erfasste Projekt, zwei Personen, Familie mit Episode, einen Ort mit historischer Namensform, ein nur auf das Jahr datiertes Geburtsereignis und ein republikanisch datiertes Partnerschaftsereignis. Beide Ereignisse referenzierten denselben Ort. Eine alternative Datums- und Ortsaussage wurde gewählt und in den Leseprojektionen überprüft. Der referenzierte Ort war geschützt. Nach Neustart lieferten Ereignisse, Profil, Zeitleiste, Familie, Ort, Namensformen und Nachfolgeaussage identische fachliche Werte. Der Replay der Geburtsanlage lieferte dieselbe Quittung und `Location`. Revision 11 entsprach 11 Auditzeilen. SQLite meldete `integrity_check=ok` und keine Fremdschlüsselverletzungen. [Prüfbefehle, Browserläufe und Online-Sicherheitsprüfung](verification-report.md#etappe-46--ereignisse-historische-daten-und-orte)

Die produktive Schnittstelle ist REST 1.0.0. Der separate Mock-Prototyp verwendet Legacy 0.4.1. Die Browserabnahme gilt für Chromium unter macOS arm64. Die Orts-Hierarchieverwaltung liegt in Etappe 4.6b. Etappe 4.7 umfasst die produktive Anlage und Pflege von Quellen, Fundstellen, Transkriptionen, Belegbewertungen, Kontexten und der personenbezogenen Fundstellenliste. Belege in zusammengesetzten Aussagebefehlen und die relationalen Sperren für verwendete Fundstellen gehören zu dieser Anschlussarbeit. Etappe 4.7b deckt Archive, Aufbewahrungen und Befundgruppen-CRUD ab. Die GEDCOM-Abbildung, ihre zusätzlichen Datumsgrenzen und Datenschutzfelder werden in Etappe 6 umgesetzt. Räume mit nur regional oder unsicher interpretierbaren Jahresstilen benötigen weiterhin eine ausdrückliche strukturierte Deutung.

### Dateiliste für Etappe 4.6

Der Arbeitsstand enthält bereits die freigegebene Etappe 4.5. Die folgende Liste erfasst die in Etappe 4.6 neu angelegten oder zusätzlich bearbeiteten Dateien.

| Bereich | Dateien |
| --- | --- |
| Kalender-Engine | `apps/api/internal/histdate/calendars.go`, `apps/api/internal/histdate/date.go`, `apps/api/internal/histdate/date_test.go` |
| Migration und Bestandstests | `apps/api/internal/database/migrate.go`, `apps/api/internal/database/historical_dates.go`, `apps/api/internal/database/historical_dates_test.go` |
| SQL und Messung | `apps/api/internal/database/queries/events.sql`, `apps/api/internal/database/queries/places.sql`, `apps/api/internal/database/queries/historical_dates.sql`, `apps/api/internal/database/queries/person_commands.sql`, `apps/api/internal/database/event_scale_test.go`, `apps/api/internal/database/schema_test.go`, `apps/api/sqlc.yaml` |
| Generierte SQL-Zugriffe | `apps/api/internal/database/schemagen/events.sql.go`, `apps/api/internal/database/schemagen/places.sql.go`, `apps/api/internal/database/schemagen/historical_dates.sql.go`, `apps/api/internal/database/schemagen/person_commands.sql.go` |
| HTTP-Befehle und Projektionen | `apps/api/internal/httpapi/event_commands.go`, `apps/api/internal/httpapi/event_reads.go`, `apps/api/internal/httpapi/place_commands.go`, `apps/api/internal/httpapi/place_reads.go`, `apps/api/internal/httpapi/person_commands.go`, `apps/api/internal/httpapi/person_reads.go`, `apps/api/internal/httpapi/family_reads.go`, `apps/api/internal/httpapi/research_values.go`, `apps/api/internal/httpapi/pending.go` |
| Router- und Release-Tests | `apps/api/internal/httpapi/event_workflow_test.go`, `apps/api/cmd/radix/event_workflow_test.go` |
| Dokumentation | `README.md`, `docs/development-log.md`, `docs/historical-dates.md`, `docs/relational-data-model.md`, `docs/rest-api-persistence.md`, `docs/sqlite-operation.md`, `docs/sqlite-verification.md`, `docs/audit/architecture-review.md`, `docs/audit/gedcom-decisions.md`, `docs/audit/roadmap-and-testing.md`, `docs/audit/verification-report.md`, `docs/audit/stage-4.6-operations.md` |

Das Prüf-Binary `bin/radix` und die eingebetteten Build-Artefakte liegen im ignorierten Release-Ausgabepfad. Go- und TypeScript-Vertragsgeneratoren reproduzierten ihre bisherigen Dateien bytegleich.

### Freigabeempfehlung

**GO für die Abnahme von Etappe 4.6.** Die Vertragsoperationen, historischen Projektionen, Schutzregeln und Release-Workflows sind nachgewiesen. Die dokumentierten Kalendergrenzen entsprechen dem MVP. Der aktuelle offizielle Online-Abgleich der Go-Schwachstellendatenbank ist bestanden. Die Arbeit endet mit der Bereitstellung zur Abnahme von Etappe 4.6.
