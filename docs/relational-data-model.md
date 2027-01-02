# Relationales SQLite-Datenmodell · Etappe 3.2 (ergänzt in Etappe 4.0)

Die [Initialmigration 00001](../apps/api/internal/database/migrations/00001_initial.sql) und die additive Folgemigration [00002_audit_refinements.sql](../apps/api/internal/database/migrations/00002_audit_refinements.sql) (Etappe 4.0: `assertions.supersedes_id`, installationsweiter `audit_by_operation_id`-Index, Bereinigung des unreferenzierten `UNIQUE(project_id, id)` auf `questions`) sind gemeinsam die verbindliche Definition von Spalten, Defaults, CHECKs, Fremdschlüsseln, Indizes und Triggern. Sie setzen das [freigegebene Domänenmodell](domain-model.md) um. [Betrieb und Transaktionen](sqlite-operation.md) · [Prüfprotokoll und Messungen](sqlite-verification.md) · [Übergabe an die API](domain-model-transition.md#übergabe-aus-etappe-32)

## Personen, Familie und Aussagen

```mermaid
erDiagram
    PROJECTS ||--o{ PERSONS : besitzt
    PROJECTS ||--o{ FAMILIES : besitzt
    FAMILIES ||--o{ PARTNERSHIP_EPISODES : umfasst
    PERSONS o|--o{ EVENTS : hauptbezug
    FAMILIES o|--o{ EVENTS : hauptbezug
    PARTNERSHIP_EPISODES o|--o{ EVENTS : hauptbezug
    PERSONS o|--o{ QUESTIONS : betrifft
    EVENTS o|--o{ QUESTIONS : betrifft
    PARTNERSHIP_EPISODES o|--o{ QUESTIONS : betrifft
    QUESTIONS ||--o{ ASSERTIONS : buendelt
    PERSONS o|--o{ ASSERTIONS : "benannte Person"
    HISTORICAL_DATES o|--o{ ASSERTIONS : datiert
    PLACES o|--o{ ASSERTIONS : identifiziert
    ASSERTIONS ||--o{ PARENTAGE_FAMILY_CONTEXT : hat
    FAMILIES ||--o{ PARENTAGE_FAMILY_CONTEXT : kontext
```

Person, Verband oder Episode ist der jeweilige Hauptbezug eines Ereignisses. Geburtstag und Tod haben je Person höchstens einen Ereignisanker. Heirat und Scheidung gehören zur Episode. Weitere Beteiligte stecken in eigenen Beteiligungsfragen und dürfen unabhängig vom Verband erfasst werden.

Eine Fachfrage vergleicht Aussagen gleicher Art. `category` benennt etwa die Namensform, die Elternschaftsart oder Ereignisrolle. `slot` trennt wiederholbare Fragen derselben Kategorie, etwa mehrere Berufe oder biologische Ermittlungsfragen. Bei Vorkommen, Datum, Ort, Partnerschaft und biologischem Erfassungsstand ist die Frage je Anker und Art eindeutig. Mehrere Namen und beide Partnerschaftsepisoden behalten ihre eigenen IDs. Die optionale Anzeigenamenswahl ist ein eigenes Merkmal einer aktiven Namensaussage der betreffenden Person.

Die gemeinsame STRICT-Tabelle `assertions` hat typisierte Wertespalten. CHECKs erlauben je Art ausschließlich die passende Kombination und sichern Pflichtwerte. Ein zusammengesetzter FK koppelt Aussageart und Frage. Bei Namen und Elternschaft sichern weitere FK-Spalten die mitgeführte Person und Kategorie. Partielle eindeutige Indizes erlauben je Frage null oder eine bevorzugte aktive Variante und je Person null oder einen aktiven Anzeigenamen. Auswahlwechsel setzen zuerst die bisherige Auswahl zurück und aktivieren die neue in derselben Transaktion. Die API schreibt den Grund mit der Projektmutation in `audit_log`.

Mitgliedschaft bejaht oder verneint eine Rolle in einem Verband. Eine Partnerschaftsaussage enthält eine Person mit offener Gegenseite oder zwei verschiedene, nach kanonischer UUID geordnete Personen. Dafür gilt keine paarweite Eindeutigkeit über Episoden hinweg. Bevorzugte Mitgliedschaft mit überlappender Gültigkeit sowie fachlich doppelte Episoden sind Prüfungen der Anwendung. Die Elternaussage kennt eine Elternperson oder ausdrücklich keine bekannte Person. Bei unbekannter Elternperson kann sie den Originalwortlaut tragen. Die leere Frage bleibt von der unbekannten Person unterscheidbar. Familienkontext wird separat zugeordnet und erzeugt keine Abstammungskante.

### Bevorzugte Abstammung und Geschwister

`preferred_parent_edges` projiziert nur gewählte Elternaussagen mit bekannter Person. Je Elternteil, Kind und Art ist eine bevorzugte Kante zulässig. Direktindizes bedienen beide Richtungen. Die Trigger prüfen neue oder veränderte bevorzugte Kanten über alle Arten gemeinsam. Eine rekursive CTE verfolgt vom Kind aus Kinderkanten. Erreicht sie den vorgeschlagenen Elternteil, bricht SQLite das Statement ab. `UNION` dedupliziert dabei nach Personen-ID, entsprechend der Erreichbarkeitsprüfung. Bei UPDATE bleibt die alte Fassung der zu ersetzenden Kante aus der Prüfung heraus. Ein Zyklus im Zwischenstand kann bei einer gültigen Sammeländerung auftreten. Deshalb nimmt Go betroffene alte Auswahlen erst gemeinsam zurück, ordnet Inhalte zu und aktiviert zuletzt ausschließlich Kanten des bestätigten Endzustands. Go prüft diesen ebenfalls und liefert nachvollziehbare Konfliktpfade. Die Trigger bleiben Schutz gegen Direktzugriffe und Fehler im Schreibpfad.

Die Lesetraversierung dedupliziert nach (Person, Tiefe), begrenzt Tiefe und ausgegebene rekursive Zustände und enthält den Fokus auf Tiefe 0. Die API prüft positive Budgets, liest einen Zustand über der Grenze und meldet Abschneidung. Partnerlinien zählen bei der Traversierung nicht mit. Mehrere Routen können dieselbe Person erreichen. Eine spätere Ahnenimplex-Markierung zählt rein biologische Pfade in einer DAG-Projektion bis höchstens zwei und dedupliziert Kanten. Die Beispielabfragen liefern dafür die Ausgangskanten. Geschwister sind abgeleitet. Genau zwei ausgewählte biologische Eltern je Kind plus jeweils bestätigter Erfassungsstand erlauben bei einer gemeinsamen Person »halb« und bei zwei »voll«. Sonst zeigt die Abfrage »gemeinsamer Elternteil«. Änderungen an den biologischen Kanten erfordern eine transaktionale Neubewertung dieses Erfassungsstands.

## Fundstellen und gemeinsam überlieferte Angaben

```mermaid
erDiagram
    SOURCES ||--o{ HOLDINGS : hat
    REPOSITORIES ||--o{ HOLDINGS : fuehrt
    SOURCES ||--o{ CITATIONS : enthaelt
    HOLDINGS o|--o{ CITATIONS : lokalisiert
    CITATIONS ||--o{ TRANSCRIPTIONS : hat
    CITATIONS ||--o{ EVIDENCE : dokumentiert
    ASSERTIONS ||--o{ EVIDENCE : erhaelt
    EVENTS ||--o{ REPORT_GROUPS : betrifft
    CITATIONS ||--o{ REPORT_GROUPS : ueberliefert
    REPORT_GROUPS ||--o{ REPORT_MEMBERS : buendelt
    EVIDENCE ||--o{ REPORT_MEMBERS : belegt
    ASSERTIONS ||--o{ REPORT_MEMBERS : gehoert_zu
    CITATIONS o|--o{ MEDIA_LINKS : verweist
    MEDIA ||--o{ MEDIA_LINKS : zeigt
```

Eine Fundstelle ist der adressierbare Abschnitt einer Quelle. `evidence` bewertet genau das Paar Aussage–Fundstelle unabhängig von der Auswahl. Beispielsweise stützt Eintrag 14 die Datierung 1911, Eintrag 51 stützt 1912 und widerspricht zusätzlich 1911. Eine Fundstelle kann in beiden Richtungen mit beliebig vielen Aussagen verbunden werden. Eine gemischte Bewertung erfordert einen Grund. Eine referenzierte Transkription muss zur gleichen Fundstelle gehören. Allgemeine Links in `citation_context` tragen keine Belegbewertung.

Datum und Ort einer Geburt bleiben einzeln auswählbar. Ein `report_group` kennzeichnet dazu eine konkrete Lesart oder Passage, etwa »Eintrag 14, Zeile 3«. Die Mitglieder verweisen auf bestehende Belegpaare desselben Ereignisses und dieser Fundstelle. Pro Frage kann eine Gruppe eine Variante aufnehmen. Mehrere Gruppen für dieselbe Fundstelle und dasselbe Ereignis erlauben verschiedene Passagen und Lesarten mit wiederverwendbaren Belegpaaren. Dieselbe Aussage kann in mehreren Gruppen vorkommen. Fundstellen mit mehreren Ereignissen behalten eine gemeinsame ID und können je Ereignis eine eigene Gruppe tragen. Zur bevorzugten Kombination greift Go in einer Mutation auf konkrete Aussage-IDs zurück und protokolliert die Wahl. Ein Wechsel kann Angaben aus verschiedenen Überlieferungen kombinieren. Das UI zeigt ihre jeweilige Herkunft an.

Die normale Ereignisansicht liest bis zu drei Singleton-Fragen und deren Auswahl mit punktuellen Indexzugriffen plus den zugeordneten Datumswert. Sie braucht keine Gruppentabellen. Die Detailabfrage startet am Index Ereignis–Befundgruppe und liest pro Gruppe die Mitgliedszeilen, mit je einem indizierten Zugriff auf Aussage und Belegbewertung. Der Aufwand wächst mit der Zahl der Gruppen und Mitgliedszeilen des Ereignisses. Links zu einer gemeinsamen Fundstelle sind absichtlich weniger präzise. Vollständige Ereignisversionen würden identische Angaben vervielfachen und die Belegung eines einzelnen Wertes erschweren. [ADR 0006](decisions/0006-physische-aussagen-und-befundgruppen.md)

## Historische Werte und Identitäten

`historical_dates` erhält den Wortlaut samt Leerraum. Start und Ende sind kalendergebundene Komponenten. Die belegte Präzision folgt aus Jahr, Monat und Tag. Ein Fragment kann Monat und Tag ohne Jahr tragen. Epoche, Stilhinweis und gegebenenfalls eine unbekannte oder erweiterte Kalenderkennung bleiben erhalten. `between` beschreibt einen möglichen Zeitpunkt, `period` eine Dauer mit optional einseitig offener Grenze. `text` erhält eine Zeichenfolge ohne Deutung, `unknown` hält die ausdrückliche Unkenntnis fest. Qualifikatoren sind von Kalender und Form unabhängig.

Der Suchwert nutzt eine gemeinsame gregorianische Tagesachse, ganzzahlig ab 1970-01-01. `[lower_day, upper_day)` hat eine exklusive Obergrenze. »Vor März 1820« verwendet den Monatsbeginn als Obergrenze, »nach März 1820« den Beginn des Folgemonats als Untergrenze. `sort_day` und `projection_version` dokumentieren die regenerierbare Projektion. Bei fehlender belastbarer Umrechnung bleiben die Spalten leer. Layout und API behandeln unbekannte Sortierwerte ausdrücklich. Kalenderprüfung, tatsächliche Monatsgrenzen, Intervallumrechnung und Chronologiewarnungen liegen in Go. Technische Zeitpunkte sind INTEGER in Unix-Millisekunden. Die SQLite-Defaults haben Sekundenauflösung. Go kann für Audit und Schreibbefehle exakt erfasste UTC-Millisekunden einsetzen. Die Projekt-Revision bestimmt die Reihenfolge.

Ein Ort kann Koordinaten, mehrere historische Namen und gleichzeitig verschiedene zeitabhängige Hierarchien haben. `place_hierarchies` unterscheidet bestätigte und vorläufige Zuordnung. Go prüft kalendervergleichbare Intervalle und zeitgleiche geografische Zyklen. Überdeckt die Datierung eines Ereignisses einen historischen Wechsel, bleiben mehrere mögliche Zugehörigkeiten sichtbar. Die ursprüngliche Ortsangabe verbleibt im Aussagewert, auch wenn sie auf eine Orts-ID aufgelöst wird. `place_parts` kann die strukturierten Teile der überlieferten Ortsangabe erfassen. Ortsidentitäten und Hierarchien bleiben über FKs erreichbar.

UUIDv7 liegt intern als kanonisches kleingeschriebenes `TEXT` mit BINARY-Vergleich vor. SQLite prüft Länge, Hex-Zeichen, Bindestriche, Versions- und Variantenbits. Go erzeugt die IDs und garantiert die Nichtwiederverwendung über Tabellen und Installationskopien. Zeilen und FKs sind zusätzlich projektgebunden. GEDCOM-Querverweise und persistente Kennungen werden über `import_runs` und `external_identifiers` getrennt gespeichert. Datei-XREFs sind je Import eindeutig, persistente Namen können mehrere Zuordnungen erzeugen. Das GEDCOM-Mapping bleibt nach Version zu prüfen. [ADR 0007](decisions/0007-sqlite-identitaeten-und-transaktionen.md) · [GEDCOM-Kompatibilität](gedcom-compatibility.md)

```mermaid
erDiagram
    USERS ||--o{ PROJECT_MEMBERS : handelt
    PROJECTS ||--o{ PROJECT_MEMBERS : berechtigt
    PROJECTS ||--o{ IMPORT_RUNS : importiert
    IMPORT_RUNS ||--o{ EXTERNAL_IDENTIFIERS : liefert
    EXTERNAL_IDENTIFIERS }o--o| PERSONS : "moegliches Ziel"
    PROJECTS ||--o{ AUDIT_LOG : protokolliert
    USERS o|--o{ AUDIT_LOG : akteur
    AUDIT_LOG ||--o{ PERSON_REDIRECTS : dokumentiert
    PERSONS ||--o{ PERSON_REDIRECTS : "aktives Ziel"
    NOTES ||--o{ NOTE_LINKS : verbindet
    NOTE_LINKS }o--o| ASSERTIONS : "moegliches Ziel"
```

## Datenwörterbuch

Alle Tabellen sind STRICT. Typkürzel sind **T** TEXT, **I** INTEGER und **R** REAL. Spalten mit Fragezeichen sind optional. Alle übrigen Werte sind Pflicht. Pflichtwerte ohne angegebenen Standard kommen vom Schreiber. Für Projektfachdaten gilt grundsätzlich `project_id T → projects.id` mit CASCADE beim vollständigen Projektlöschen. Tabellen mit eigener Identität haben `id T` als PK und `UNIQUE(project_id,id)`. Beim Alias heißt der PK `old_person_id`. Pfeile zwischen Projekttabellen stehen für zusammengesetzte FKs mit `project_id`. Beim Löschen verhindert NO ACTION isolierte Löschungen am Ende desselben Statements und erlaubt die gemeinsame Projektkaskade. Weitere Kaskaden stehen bei der jeweiligen Tabelle. Der FK der gespiegelten Personenfrage in `assertions` verwendet ON UPDATE CASCADE. Beim Verschieben einer Frage folgt ihre gesicherte Kopie in der Aussage innerhalb desselben Statements. Die IDs bleiben erhalten. PK- und UNIQUE-Indizes entstehen zusätzlich zu den angeführten Zugriffspfaden. Detaillierte Enumwerte und alle Indexspalten stehen in der Migration.

| Tabelle und Verantwortung | Weitere Spalten und Werte | Fachregeln, FKs und Zugriff |
| --- | --- | --- |
| `users` · Installationsakteure | `id T`, `display_name T`, `state T=active`, `created_at I=UTC`, `local_actor I=0` | PK ID. Aktiv oder deaktiviert. Ein partieller eindeutiger Index erlaubt ab Schema 3 genau eine lokale Markierung. Mitgliedschaft und Audit schützen referenzierte Akteure. |
| `projects` · Besitzgrenze | `id T`, `name T`, `description T?`, `focus_person_id T?`, `revision I=0`, `created_at I=UTC` | PK ID und nichtnegativer Revisionsstand. Der Fokus referenziert eine Person desselben Projekts. |
| `project_members` · Zugriff | `user_id T`, `role T`, `created_at I=UTC` | PK Projekt+Benutzer mit FK auf Benutzer. Rollen `owner/editor/viewer`. Umkehrindex nach Benutzer. |
| `persons` · aktive Identität | `created_at I=UTC` | UUID-Liste je Projekt über eindeutigen Projektschlüssel. Trigger schützen Identität und reservierte Alt-IDs. |
| `families` · Gruppierung | `label T?` | Projektliste per Schlüssel. Rollen und Episoden liegen in eigenen Beziehungen. |
| `partnership_episodes` · Phase | `family_id T → families`, `label T?` | Index je Verband. Paarvergleich für bestätigte Dubletten bleibt im Fachworkflow. |
| `events` · Vorkommnisanker | `kind T`, `person_id T? → persons`, `family_id T? → families`, `episode_id T? → partnership_episodes`, `title T?`, `detail T?` | Genau ein Hauptbezug, je eine Geburt und ein Tod pro Person, Heirat und Scheidung an einer Episode. Indizes je Bezug und Ereignisart. |
| `questions` · vergleichbare Varianten | `kind T`, `person_id T? → persons`, `event_id T? → events`, `episode_id T? → partnership_episodes`, `category T=''`, `slot T=''`, `label T?` | Typ und Hauptbezug passen zueinander. Partielle Unique-Indizes je Anker/Art/Kategorie/Slot. Zusammengesetzte Elternschlüssel `(project_id, id, kind)`, `(project_id, id, person_id, category)` und `(project_id, id, event_id)` sichern Aussageart und gespiegelte Werte. Das unreferenzierte `UNIQUE(project_id, id)` entfiel in Migration 00002 (−17,66 MiB bei 50k Personen). |
| `assertions` · Name, Eigenschaft, Ereignis- und Familienvariante | `question_id T → questions`, `kind T`, `subject_person_id T?`, `subject_category T?`, `supersedes_id T? → assertions`, `state T=active`, `research_status T=open`, `is_preferred I=0`, `is_display_name I=0`, `created_at I=UTC` | Typ-FK sowie gesicherte Spiegelspalten für Name/Elternschaft. `supersedes_id` (Migration 00002) ist per zusammengesetztem FK `(project_id, question_id, supersedes_id)` an dieselbe Fachfrage gebunden, verbietet Selbstreferenzen per CHECK und zyklische Nachfolgerketten per Trigger (`assertions_supersedes_no_cycle_*`), schützt Vorgänger vor Löschung und ist partiell indiziert (`assertions_by_supersedes`). Auswahleindeutigkeit und -aktivität, Index über Frage und Namenssuche, Eltern-Kind in beiden Richtungen. |
| `assertions` · Wertespalten derselben Tabelle | `name_full T?`, `name_given T?`, `name_surname T?`, `name_prefix T?`, `name_suffix T?`, `language T?`, `script T?`, `search_key T?`, `text_value T?`, `flag_value I?`, `date_id T? → historical_dates`, `person_value_id T? → persons`, `second_person_id T? → persons`, `family_value_id T? → families`, `place_id T? → places`, `place_text T?`, `place_parts T?`, `unknown_parent_text T?` | Namen erfordern Wortlaut und Suchschlüssel, Eigenschaften einen Textwert. Vorkommen, Mitgliedschaft und Erfassungsstand verwenden 0 oder 1. Das Ereignisdatum erfordert einen Datumswert. CHECKs begrenzen Datum/Ort, Personen- und Verbandswerte je Art. Elternschaft verbietet Selbstkanten. Die Paarwerte stehen in UUID-Reihenfolge. Relevante Wert-FKs sind für Abfragen und Löschprüfungen indiziert. |
| `parentage_family_context` · Einordnung | `assertion_id T → assertions`, `family_id T → families`, `assertion_kind T=parentage` | PK Projekt+Aussage+Verband. Ein konstanter Typ im FK sichert die Elternaussage. Umkehrindex nach Verband. |
| `historical_dates` · originaler und interpretierter Datumswert | `form T`, `qualifier T=unqualified`, `original_text T?`, jeweils `start_`/`end_` mit `calendar T?`, `year I?`, `era T?`, `month I?`, `day I?` sowie `calendar_note T?`, `lower_day I?`, `upper_day I?`, `sort_day I?`, `projection_version I?` | Form und Komponentenpaar, strukturierte Grenzen, numerische Grundbereiche und Reihenfolge vergleichbarer Suchgrenzen. PK-Zugriff über Fachwerte. |
| `places` · geografische Identität | `kind T?`, `latitude R?`, `longitude R?`, `accuracy_m R?` | Koordinatenpaar mit gültigen WGS84-Bereichen. Genauigkeit erfordert Koordinaten. |
| `place_names` · historische Benennung | `place_id T → places`, `name T`, `search_key T`, `kind T=variant`, `language T?`, `script T?`, `date_id T? → historical_dates`, `is_display I=0` | Ein Anzeigename je Ort. Indizes Ort, normalisierter Name und Datumsreferenz. |
| `place_hierarchies` · zeitbezogene Zuordnung | `child_id T` und `parent_id T → places`, `kind T`, `date_id T? → historical_dates`, `state T=tentative` | Keine Selbstzuordnung. Eindeutige Kombination Ort/Art/Elternort/Datums-ID auch bei NULL. Index von beiden Ortsenden. |
| `repositories` · Archiv | `name T`, `contact T?`, `url T?` | PK-Zugriff. Aufbewahrungen schützen vor Löschung. |
| `sources` · Überlieferung | `title T`, `kind T`, `author T?`, `description T?`, `url T?`, `date_id T? → historical_dates` | Index Titel+ID für Seiten und Datums-FK. |
| `holdings` · Aufbewahrung | `source_id T → sources`, `repository_id T → repositories`, `signature T?`, `collection T?`, `url T?` | Schlüssel Projekt+Quelle+ID schützt die Quellengleichheit in Fundstellen. Index nach Archiv. |
| `citations` · konkrete Fundstelle | `source_id T → sources`, `holding_id T? → holdings`, `locator T`, `access_note T?` | Optionale Aufbewahrung gehört derselben Quelle. Index nach Quelle und Aufbewahrung. |
| `transcriptions` · Textfassung | `citation_id T → citations`, `body T`, `language T?`, `script T?`, `label T?`, `kind T=transcription`, `created_at I=UTC` | Transkription oder Übersetzung. Eindeutiger Paarbezug zum Locator. Bei Fundstellenlöschung CASCADE, sofern keine unabhängigen Bezüge verbleiben. |
| `evidence` · Bewertung | `assertion_id T → assertions`, `citation_id T → citations`, `transcription_id T? → transcriptions`, `excerpt_locator T?`, `direction T=unassessed`, `quality T?`, `reason T?` | PK Projekt+Aussage+Fundstelle, Transkription derselben Fundstelle, Grund bei gemischter Bewertung. Umkehrindex Fundstelle/Transkription. |
| `report_groups` · Abschnitt oder Lesart | `event_id T → events`, `citation_id T → citations`, `transcription_id T? → transcriptions`, `locator T`, `label T?` | Typisierter Gruppenbezug. Transkription derselben Fundstelle. Indizes Ereignis und Fundstelle. |
| `report_members` · gemeinsam überlieferte Variante | `report_id T → report_groups`, `event_id T`, `citation_id T`, `question_id T → questions`, `assertion_id T → assertions` | PK Projekt+Gruppe+Frage. Zusammengesetzte FKs sichern dasselbe Ereignis, dieselbe Fundstelle, passende Frage und vorhandenes Belegpaar. Die Gruppenkaskade erfasst ihre Mitglieder. Umkehrindex nach Belegpaar. |
| `media` · Dateimetadaten | `original_filename T`, `title T?`, `mime_type T`, `byte_size I?`, `checksum T?`, `rights_note T?`, `storage_path T`, `state T=pending`, `created_at I=UTC` | Eindeutiger Pfad `media/<projekt-id>/<medien-id>`. Eine vorhandene Datei erfordert die Dateigröße. Dateioperationen liegen in Go. |
| `notes` · Forschungstext | `title T`, `body T`, `state T=open`, `legacy_date T?`, `created_at I?`, `updated_at I?` | Optionale Zeitstempel plus historischer Mock-Anzeigetext. Index letzter Änderungszeitpunkt je Projekt. |
| `citation_context` · Fundstellenkontext | `context_citation_id T → citations`, `original_text T?`, `person_id T?`, `family_id T?`, `episode_id T?`, `event_id T?`, `place_id T?`, `place_name_id T?`, `place_hierarchy_id T?`, `source_id T?`, `repository_id T?` | Genau ein Ziel-FK auf die passende Tabelle. Eindeutiger Fundstelle–Ziel-Link mit Index je Zieltyp. |
| `note_links` · Notizkontext | `linked_note_id T → notes`, `person_id T?`, `family_id T?`, `episode_id T?`, `event_id T?`, `place_id T?`, `source_id T?`, `citation_id T?`, `assertion_id T?` | Genau ein Ziel-FK. Eindeutiger Notiz–Ziel-Link mit Index je Zieltyp. |
| `media_links` · Medienkontext | `linked_media_id T → media`, `person_id T?`, `source_id T?`, `citation_id T?`, `segment T=''`, `label T?` | Genau ein Ziel-FK. Segmente gehören zu Fundstellen. Eindeutiger Medium–Ziel–Segment-Link mit Index je Zieltyp. |
| `import_runs` · Herkunft eines Imports | `format T`, `format_version T`, `filename T?`, `file_digest T?`, `origin T?`, `created_at I=UTC` | Ein Lauf entspricht einem Herkunftsbereich für dateilokale Zeiger. |
| `external_identifiers` · externe Referenz | `import_id T → import_runs`, `namespace T`, `external_value T`, `kind T`, `record_locator T=''`, `original_text T?` und je T? `person_id`, `family_id`, `episode_id`, `event_id`, `place_id`, `source_id`, `citation_id`, `assertion_id`, `repository_id`, `media_id`, `note_id` | Genau ein typisierter Ziel-FK. Partieller Unique-Index je GEDCOM-XREF und Import. Zweiter Unique-Index für identische Herkunft samt Ziel. Namensraum+Wert und einzelne Zieltypen indiziert. |
| `audit_log` · Änderungssatz | `revision I`, `actor_user_id T? → users`, `action T`, `reason T?`, `operation_id T?`, `affected_ids T`, `change_json T?`, `created_at I=UTC` | Eindeutige positive Revision je Projekt sowie installationsweit eindeutige optionale `operation_id` über partiellen Index `audit_by_operation_id` (Migration 00002, O(log N)-Replay für `POST /trees`). JSON-Array stabiler historischer IDs, optional JSON-Objekt mit Änderungen. Trigger schützen das Protokoll während der Projektlebensdauer. |
| `person_redirects` · dauerhafte Alt-ID | `old_person_id T`, `target_person_id T → persons`, `audit_id T → audit_log` | PK alte UUID. Jede aufgegebene ID verweist direkt auf eine aktive Person. Projekt-FKs und Trigger schützen Identität und ursprünglichen Änderungsnachweis. Indizes Ziel und Audit. |

## Produktive Durchsetzung in Etappe 4.5

Schema 4 trägt die produktive Familienverwaltung. Der Familien-Writer nutzt dieselben Fremdschlüssel, Aussagefelder und Trigger wie die Personen- und Aussagen-API. Aktive bevorzugte Elternkanten stammen ausschließlich aus `preferred_parent_edges`. Die Erreichbarkeitsprüfung bindet Projekt und Transaktion. Der Konfliktpfad wird nur für tatsächlich zyklische Vorschläge rekonstruiert. Gemeinsame Vorfahren führen dabei zu einem wiederbesuchten Knoten, den die Erreichbarkeitsprüfung dedupliziert.

Anwendungsregeln ergänzen den Datenbankschutz für Mindestkontext, zeitliche Mitgliedschaftsdubletten und Vollständigkeit des biologischen Bestands. Die Endzustandsprüfung findet im gemeinsamen Writer statt. Elternschaftskontexte bleiben typisierte Links an stabilen Aussage-IDs. Geschwister entstehen beim Lesen. Für diese Etappe reichen die bestehenden Indizes und Migrationen. [Persistenzregeln](rest-api-persistence.md#familien-api-in-etappe-45)

## Aufteilung der Invarianten

| Regel | SQLite | Go und API |
| --- | --- | --- |
| Besitz, Typ, Dubletten technischer Links | Zusammengesetzte FKs, STRICT und CHECK für genau einen fachlichen Linktyp. | Autorisierung vor jedem Lese- und Schreibzugriff, Projekt aus dem Request-Kontext. Konsistente Fehlertypen für fehlende, fremde und blockierte Ziele. |
| Aussage, Auswahl, Anzeigename | Typ-FK, Pflichtwerte/NULL-Maske je Aussageart, partielle Unique-Indizes, aktive Auswahl. | Fachliche Gleichheit, Rückzug, kontrollierte Nachfolge statt Überschreiben bereits ausgewerteter Inhalte, Änderungsgrund und atomare Bündelung. |
| Familien- und Elternbezug | Geburts-/Todesanker, eindeutige Slots, Elternart und passende Frage, Selbstbezug, bevorzugte Doppel-/Zykluskante, typisierte Kontextlinks. | Mindestkontext eines Verbands, Mehrdeutigkeiten und zeitliche Mitgliedschaftsdubletten, Sonderfälle der Rollen, Vollständigkeit des biologischen Bestands und verständliche Konfliktpfade. |
| Historische Werte | Form, Pflichtbestandteile, Koordinaten und vergleichbare Suchwertreihenfolge. | Kalenderarithmetik, Unicode-Normalisierung, chronologische Warnungen, zeitlich überlappende Ortskanten und Ortszyklen. |
| Zusammengehörige Angaben | Gruppe FK-gesichert auf ein Ereignis und eine Fundstelle, Belegpaare und eine Variante pro Frage. | Deutung als zusammengehörige Passage, Behandlung mehrerer Lesarten, Änderungsgrund und Konflikthinweis bei kombinierter Auswahl. |
| Mitglieder und Audit | Drei Rollen, eindeutiger Mitgliederschlüssel, Projekt und Benutzer referenziert, eindeutige Revision und optionale Operations-ID. | Aktiver Owner, erlaubte Mutationen, Zusammengehörigkeit von Projekt- und Logrevision, Wiederholbarkeit, Datenminimierung und Aufbewahrung. |
| Löschung, Merge und Medien | Referenzschutz am Statementende, projektweite Kaskade, typisierte Aliasziele und Ausschluss von Alias-Ketten. | Verschieben und Deduplizieren sämtlicher Bezüge nach Klärung von Konflikten. Datenverzeichnis, Dateioperationen, Restore und Bereinigung. |

### Projektionen in Etappe 4.6

Die Go-Migration 5 nutzt die vorhandenen Datumsspalten und macht interpretierbare historische Altwerte für den Vergleich verfügbar. Ereignisanker, Aussage- und Namensidentitäten behalten ihre referenzielle Struktur. Die geografische Zuordnung lebt in `assertions.place_id`, der dokumentierte Wortlaut in `place_text` und `place_parts`. Die Anzeigenamenswahl bleibt durch `place_names_one_display` eindeutig. [Kalenderkonventionen](historical-dates.md) · [Etappenpersistenz](rest-api-persistence.md#ereignisse-historische-daten-und-orte-in-etappe-46)

### Produktive Quellen- und Belegoperationen in Etappe 4.7

Quellen, Aufbewahrungen, Fundstellen, Transkriptionsfassungen, Aussagen, Belegpaare, Befundgruppen und Kontextlinks verwenden die oben festgelegten Tabellen und Fremdschlüssel. Migration 00006 ergänzt die beiden UUID-Suchpfade `(project_id, source_id, id)` und `(project_id, citation_id, assertion_id)`. Die bestehenden Indizes mit Aufbewahrungs- beziehungsweise Transkriptions-ID bedienen weiterhin ihre spezifischen Referenzpfade. Die Belegzuordnung aktiviert den dauerhaften Inhaltsschutz der Aussage aus Migration 00004. Sie verändert weder die Auswahl der Frage noch die Mitgliedschaft einer Befundgruppe. [Persistenzregeln](rest-api-persistence.md#quellen-und-belege-in-etappe-47)
