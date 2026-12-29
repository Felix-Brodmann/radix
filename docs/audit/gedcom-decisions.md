# Konkretisierung offener GEDCOM-Architekturentscheidungen (§2 & §12)

Die Grundstrategie aus Etappe 3.4 (GEDCOM 5.5.1 + Errata, 7.0.18, Import in neues Projekt nach Vorschau, Gesamtexport kompatibel & datenschutzreduziert, GEDZIP nach Medienfreigabe, eigener Go-Reader/Writer, natives Backup) ist freigegeben. Bestandsimporte mit kontrolliertem Merge sowie ein Radix-Erweiterungsprofil bleiben zurückgestellt und sind **keine** Voraussetzung für die erste produktive Version.

Dieses Dokument konkretisiert die **sechs offenen Architekturentscheidungen** und trennt strikt zwischen:
- **Vor / in Etappe 4 erforderlich:** Nur das **Dateijournal** (ab Etappe 4.8 für Medien; wiederverwendbar für GEDCOM in Etappe 6) und die **Kalender-Monatskonvention** (Dokumentation/Go-Konstante ab Etappe 4.6).
- **Ohne Nachteile bis Etappe 6 aufschiebbar:** Importoriginale, Import-/Exportaufträge, strukturierte `BEF`/`AFT`-Inklusivität, Datenschutzfelder und additive GEDCOM-REST-Endpunkte.

> **Wichtig:** Gemäß Etappe 3.5 wurden noch **keine** Schema- oder OpenAPI-Änderungen eigenmächtig durchgeführt. Alle Vorschläge liegen hier zur ausdrücklichen Freigabe vor.

---

## 1. Persistenz für private Importoriginale (inkl. Lösch- & Aufbewahrungsregeln)

- **Fachliche Anforderung:** Uninterpretierte GEDCOM-Strukturen, Hersteller-Tags (`_...`), fehlerhafte/isolierte Unterbäume und Originalkodierungen müssen ohne Informationsverlust im Projekt nachvollziehbar bleiben, dürfen aber niemals in Standardexporte oder fremde Projekte gelangen.
- **Speicherort & Dateiformat:** Unveränderte Rohbytes der Eingabedatei (`.ged` oder `.gdz`) unter `<data-dir>/originals/<project-id>/<import-run-id>.raw` (Dateirechte `0600`, Zugriff ausschließlich über `os.OpenRoot`). Kein öffentlicher Pfad, kein direkter Dateiname aus Nutzerinput.
- **Minimal notwendige Schemaänderung (Migration in Etappe 6):**
  1. Erweiterung von `import_runs` um `original_path TEXT` (`CHECK (original_path IS NULL OR original_path = 'originals/' || project_id || '/' || id || '.raw')`), `original_byte_size INTEGER CHECK (original_byte_size >= 0)`, `original_state TEXT NOT NULL DEFAULT 'none' CHECK (original_state IN ('none', 'stored', 'purged', 'missing'))` und `retention_mode TEXT NOT NULL DEFAULT 'project_lifetime' CHECK (retention_mode IN ('project_lifetime', 'manual_purge'))`. (`file_digest` für SHA-256 existiert in `import_runs` bereits!)
  2. Neue Tabelle `import_unparsed_nodes (project_id, id, import_id, record_xref, tag_path, structure_uri, byte_offset, byte_length, raw_excerpt, target_kind, target_id, classification)` für den indexierten Zugriff auf nicht interpretierte Strukturen ohne Laden der ganzen Datei ins RAM.
- **Minimal notwendige API-Erweiterung (Etappe 6):** Keine Rohdaten in Standard-Endpoints; optionale owner-/editor-geschützte Lese- und Löschoperationen `GET /trees/{treeId}/imports`, `GET /trees/{treeId}/imports/{importId}/unparsed` (paginiert) und `DELETE /trees/{treeId}/imports/{importId}/original` (setzt `original_state='purged'` und löscht die Rohdatei per Dateijournal; `import_runs`-Metadaten und `external_identifiers` bleiben erhalten).
- **Aufbewahrungs- & Löschregeln:**
  - *Abgebrochene / unbestätigte Vorschauen:* Liegen im temporären Staging (`<data-dir>/tmp/imports/<job-id>/`) und werden nach **24 Stunden** (oder sofort bei `cancel`) automatisch gelöscht.
  - *Bestätigte Importe:* Original bleibt standardmäßig für die Lebensdauer des Projekts erhalten (`project_lifetime`). Der Projekt-Owner kann das Original jederzeit gezielt löschen (`DELETE .../original`) mit ausdrücklicher Warnung, dass Rohkontext und spätere Neuinterpretation damit entfallen.
  - *Bestätigte Projektlöschung:* Entfernt `import_runs` per `CASCADE` und löscht `<data-dir>/originals/<project-id>/` über das Dateijournal.
- **Auswirkungen auf native Backups:** Alle `original_state = 'stored'`-Dateien gehören ins Backup-Manifest (inkl. SHA-256) und unterliegen demselben Delete-Lease wie Medien. Im Backup-Dialog ist transparent anzuzeigen, dass private Importoriginale enthalten sind.
- **Betroffene Dokumentationen:** `docs/relational-data-model.md`, `docs/gedcom/architecture.md`, `docs/sqlite-operation.md`, `openapi/openapi.yaml`.
- **Abhängigkeiten & Zeitpunkt:** Dateijournal (Abschnitt 3). **Umsetzung erst in Etappe 6** (vor Etappe 4 nicht erforderlich).
- **Risiken & Alternativen:** *Risiko:* Großer Speicherbedarf bei riesigen GEDZIP-Originalen (doppelte Ablage von Mediendateien, falls ganzes `.gdz` zusätzlich zu `media/` gespeichert wird) → **Konkrete Begrenzung:** Bei GEDZIP nur den `gedcom.ged`-Textstream + Manifest/Digest der ZIP-Einträge als Original speichern, **nicht** die bereits in `media/` abgelegten Binärmedien doppelt! *Alternative:* Originale in SQLite-BLOB speichern (verworfen: bläht SQLite/WAL unnötig auf).

---

## 2. Persistenz für Import- und Exportaufträge

- **Fachliche Anforderung:** Analyse, Vorschau, Bestätigung, Fortschritt, Abbruch und Download großer GEDCOM-Dateien laufen asynchron über mehrere HTTP-Requests und müssen Serverneustarts sauber überstehen.
- **Minimal notwendige Schemaänderung (Migration in Etappe 6):**
  - Neue STRICT-Tabelle `exchange_jobs`:
    - `id TEXT PRIMARY KEY` (UUIDv7), `kind TEXT CHECK (kind IN ('gedcom_import', 'gedcom_export'))`
    - `project_id TEXT` (NULL bei Import in neues Projekt bis Commit; FK `projects(id) ON DELETE CASCADE` bei Export bzw. nach Commit)
    - `actor_user_id TEXT NOT NULL` (FK `users(id)` — bindet private Upload-Jobs vor Projektanlage an den Akteur!)
    - `state TEXT CHECK (state IN ('uploaded','analyzing','needs_review','ready','committing','exporting','completed','failed','cancelled','expired'))`
    - `target_format TEXT`, `profile TEXT`, `options_json TEXT`, `plan_digest TEXT`, `snapshot_revision INTEGER`, `progress_done INTEGER`, `progress_total INTEGER`
    - `error_code TEXT`, `error_detail TEXT`, `artifact_path TEXT`, `report_path TEXT`, `commit_audit_id TEXT`
    - `created_at INTEGER`, `updated_at INTEGER`, `expires_at INTEGER`
  - Indizes: `(actor_user_id, state, created_at DESC)`, `(project_id, created_at DESC)`, `(expires_at) WHERE state NOT IN ('completed','failed','cancelled','expired')`.
- **Wiederherstellung nach Absturz:** Beim Serverstart findet der Job-Recovery-Pass alle Jobs in `analyzing`, `exporting` oder `committing`:
  - `analyzing` / `exporting`: sicher auf `failed` (`job_interrupted`) setzen und temporäre Arbeitsdateien bereinigen.
  - `committing`: anhand des persistierten `commit_audit_id` / Commitmarkers im Dateijournal prüfen, ob die SQLite-Transaktion erfolgreich war → falls ja, auf `completed` überführen (Bericht ggf. neu erzeugen); falls nein, als `failed` markieren und unreferenzierte Dateien bereinigen.
- **Revisionsbezug:** Export speichert `snapshot_revision`; weicht die aktuelle Projekt-Revision beim `confirm` ab, erfolgt `412 revision_conflict`. Import in neues Projekt erzeugt Revision 1.
- **Minimal notwendige API-Erweiterung (Etappe 6):** Siehe Abschnitt 6.
- **Betroffene Dokumentationen:** `docs/gedcom/architecture.md`, `docs/relational-data-model.md`, `openapi/openapi.yaml`.
- **Abhängigkeiten & Zeitpunkt:** Dateijournal (Abschnitt 3). **Umsetzung erst in Etappe 6.**
- **Risiken & Alternativen:** *Risiko:* Verwaiste Temp-Verzeichnisse nach Abstürzen → Ablaufzeit `expires_at` (24 h) + Cleanup-Lauf beim Start und periodisch. *Alternative:* Reine In-Memory-Job-Map (verworfen: verliert Status, Preview-Hashes und Recovery-Kontext bei Neustart).

---

## 3. Dateijournal für konsistente Medien- und Dateioperationen

- **Fachliche Anforderung:** SQLite und Dateisystem besitzen keine gemeinsame Zwei-Phasen-Transaktion. Uploads, Medienlöschungen, Projektlöschungen und GEDCOM-Imports dürfen bei Abstürzen weder „Geister-Links“ (DB verweist auf fehlende Datei) noch dauerhaft unauffindbare Dateileichen hinterlassen.
- **Minimal notwendige Schemaänderung (**empfohlen bereits vor Etappe 4.8**):**
  - Neue kleine STRICT-Tabelle `file_journal`:
    - `id TEXT PRIMARY KEY` (UUIDv7)
    - `project_id TEXT` (kein FK mit CASCADE, damit Löschaufträge nach `DELETE FROM projects` erhalten bleiben!)
    - `op TEXT NOT NULL CHECK (op IN ('publish', 'delete', 'delete_project_dir'))`
    - `scope TEXT NOT NULL CHECK (scope IN ('media', 'original', 'exchange_artifact'))`
    - `staging_path TEXT` (relativ unter `tmp/`, nur bei `publish`)
    - `target_path TEXT NOT NULL` (relativ unter `media/` oder `originals/`, per `CHECK` auf sichere Präfixe begrenzt)
    - `expected_sha256 TEXT`, `expected_bytes INTEGER`
    - `state TEXT NOT NULL DEFAULT 'pending' CHECK (state IN ('pending', 'committed', 'done'))`
    - `created_at INTEGER NOT NULL`, `updated_at INTEGER NOT NULL`
- **Ablauf (atomar & wiederholbar):**
  1. **Upload / Publish:** Datei ins Staging (`<data-dir>/tmp/staging/<id>`) schreiben, validieren, `fsync` → `file_journal(op='publish', state='pending')` in SQLite committen → Datei per `os.Rename` auf demselben Dateisystem nach `target_path` verschieben + Zielverzeichnis `fsync` → in der fachlichen Schreibtransaktion `media`-Zeile (`state='available'`) + Audit + `file_journal.state='done'` committen.
  2. **Medien- oder Projektlöschung:** In der fachlichen Schreibtransaktion `DELETE FROM media` (bzw. `DELETE FROM projects`) + `INSERT INTO file_journal(op='delete' | 'delete_project_dir', state='committed')` gemeinsam committen → nach Commit führt der Cleaner `os.Remove` / `os.RemoveAll` (nur unter `os.OpenRoot`) aus und setzt `file_journal.state='done'` (oder löscht erledigte Journaleinträge nach 7 Tagen).
  3. **Crash-Recovery beim Serverstart:**
     - `op='publish', state='pending'` (DB-Commit erfolgte nie): falls `target_path` existiert und in `media`/`import_runs` **nicht** referenziert ist → sicher entfernen; `staging_path` entfernen; Journal auf `done`.
     - `op='delete' | 'delete_project_dir', state='committed'`: erneut idempotent löschen (falls Datei nicht mehr da: `os.ErrNotExist` = Erfolg) → Journal auf `done`.
- **Minimal notwendige API-Erweiterung:** Keine (rein interne Betriebstabelle).
- **Betroffene Dokumentationen:** `docs/sqlite-operation.md`, `docs/relational-data-model.md`, `docs/gedcom/architecture.md`, `docs/decisions/0011-gedcom-import-und-medien.md`.
- **Abhängigkeiten & Zeitpunkt:** **Sinnvoll bereits in Etappe 4.8** (erste echte Medien-Uploads/Löschungen), damit Etappe 4.8 und Etappe 6 exakt denselben Mechanismus nutzen statt zwei getrennter Ad-hoc-Lösungen!
- **Risiken & Alternativen:** *Risiko:* Staging und Zielverzeichnis auf verschiedenen Dateisystemen (`EXDEV` bei `rename`) → zwingend beide unterhalb desselben `<data-dir>` anlegen und beim Start prüfen. *Alternative:* Reine Scan-GC ohne Journal (verworfen: kann während eines laufenden Uploads schwer zwischen gerade neu angelegter und verwaister Datei unterscheiden).

---

## 4. Strukturierte historische Datumsgrenzen & Kalenderkonvention

- **Fachliche Anforderung:**
  1. **Kalender-Monatsnummerierung (benötigt ab Etappe 4.6):** `historical_dates` speichert `start_month`/`end_month INTEGER BETWEEN 1 AND 13`. Für `gregorian` und `julian` sind `1..12` eindeutig; für `hebrew` und `french_republican` muss eine feste, dokumentierte Zuordnung gelten:
     - `hebrew`: `1=Tishrei (TSH)`, `2=Cheshvan (CSH)`, `3=Kislev (KSL)`, `4=Tevet (TVT)`, `5=Shevat (SHV)`, `6=Adar / Adar I (ADR)`, `7=Adar II (ADS, nur Schaltjahr)`, `8=Nisan (NSN)`, `9=Iyar (IYR)`, `10=Sivan (SVN)`, `11=Tammuz (TMZ)`, `12=Av (AAV)`, `13=Elul (ELL)` — *konstante Nummern unabhängig vom Schaltjahr, sodass Monat 7 eindeutig Schaltmonat `ADS` ist!* (Alternativ `1..12` Standard + `13=ADS`; wichtig ist eine verbindliche Festlegung in Go + Doku vor Etappe 4.6).
     - `french_republican`: `1..12 = VEND..FRUC`, `13 = COMP` (Sansculottides, Tage `1..6`).
  2. **Inklusivität von `BEF`/`AFT` (benötigt erst ab Etappe 6):** Radix definiert „vor März 1820“ aktuell exklusiv (`upper_day = 1820-03-01`), während GEDCOM 7.0 `BEF MAR 1820` inklusiv definiert (bis einschließlich `1820-03-31`, `upper_day = 1820-04-01`).
- **Minimal notwendige Schemaänderung (Migration in Etappe 6):**
  - Auf `historical_dates` eine optionale Spalte: `bound_semantics TEXT NOT NULL DEFAULT 'exclusive' CHECK (bound_semantics IN ('exclusive', 'inclusive', 'ambiguous'))` (mit `CHECK (form IN ('before', 'after') OR bound_semantics = 'exclusive')` bzw. für `single`/`between`/`period` irrelevant).
  - Bestehende Zeilen behalten den Default `'exclusive'`, bestehende Suchgrenzen `lower_day`/`upper_day` und `sort_day` bleiben unverändert kompatibel! Bei Änderung der Berechnungslogik erhöht Go `projection_version` und regeneriert die Suchgrenzen.
- **Minimal notwendige API-Erweiterung (Etappe 6):** Optionales Feld `boundSemantics: "exclusive" | "inclusive" | "ambiguous"` auf `HistoricalBefore` und `HistoricalAfter` (Standard `"exclusive"`, voll abwärtskompatibel).
- **Betroffene Dokumentationen:** `docs/domain-model.md`, `docs/relational-data-model.md`, `docs/rest-api.md`, `docs/gedcom/semantics.md`, `openapi/openapi.yaml`.
- **Abhängigkeiten & Zeitpunkt:** Monatskonvention in Go vor Etappe 4.6 (keine Schemaänderung!); `bound_semantics` erst in Etappe 6 (vorher unverändert).
- **Risiken & Alternativen:** *Alternative:* GEDCOM-7-`BEF`/`AFT` immer als `form='text'` importieren (verworfen für Etappe 6: zerstört Datums-Sortierung und Filter für alle GEDCOM-7-Dateien mit `BEF`/`AFT`).

---

## 5. Datenschutzfelder

- **Fachliche Anforderung:** Datenschutzreduzierter Export und spätere Mehrbenutzeransichten benötigen explizite, von Forschungsaussagen getrennte Kennzeichnungen für Lebensstatus und Vertraulichkeit.
- **Minimal notwendige Schemaänderung (Migration in Etappe 6):**
  1. Auf `persons`:
     - `living_status TEXT NOT NULL DEFAULT 'unknown' CHECK (living_status IN ('unknown', 'living', 'deceased'))`
     - `privacy_level TEXT NOT NULL DEFAULT 'standard' CHECK (privacy_level IN ('standard', 'confidential', 'locked'))`
  2. Auf `notes`, `sources`, `media`:
     - `privacy_level TEXT NOT NULL DEFAULT 'standard' CHECK (privacy_level IN ('standard', 'confidential'))`
  3. Importierte `RESN`-Werte aus GEDCOM (`CONFIDENTIAL`, `LOCKED`, `PRIVACY`) mappen auf `privacy_level` (ohne `LOCKED` als technische Zugriffskontrolle zu verwechseln); private Importoriginale sind per Design immer vertraulich und vom Export ausgeschlossen.
- **Minimal notwendige API-Erweiterung (Etappe 6):** Additive optionale Felder `livingStatus` und `privacyLevel` auf `PersonSummary`/`PersonDetail`, `PersonChangeSet` (neuer Change-Typ `set_privacy`), `Note`, `Source`, `MediaItem`/`MediaEdit`. Default bleibt konservativ (`unknown` / `standard`).
- **Auswirkung auf Etappe 4/5:** **Keine.** Bis Etappe 6 gelten konservative Ableitungen (kein Todesereignis ⇒ unbekannt).
- **Betroffene Dokumentationen:** `docs/domain-model.md`, `docs/relational-data-model.md`, `docs/rest-api.md`, `docs/gedcom/architecture.md`, `openapi/openapi.yaml`.
- **Risiken & Alternativen:** *Risiko:* Nutzer erwarten, dass `living_status='deceased'` automatisch ein Todesereignis anlegt → im UI klar trennen (Datenschutzstatus ≠ belegtes Todesereignis). *Alternative:* Als eigene `property`-Aussage speichern (verworfen: vermischt fachliche historische Aussagen mit redaktioneller Datenschutzsteuerung und erschwert schnelle Export-Vorfilterung).

---

## 6. Additive REST-Erweiterungen & Frontend-Abläufe (Etappe 6)

Alle GEDCOM-Endpunkte sind **rein additiv** zum REST-Vertrag 1.0.0 (OpenAPI `1.1.0` in Etappe 6):

| Endpunkt (unter `/api/v1`) | Methode | Rolle | Zweck & Header |
| --- | --- | --- | --- |
| `/gedcom-imports` | `POST` | `session` | Multipart-Upload (`.ged` bis 128 MiB; später `.gdz` bis 512 MiB) + Optionen (`targetMode: "new_project"`, `strictMode`, `projectName`). Antwort `202 Accepted` mit `jobId` + `Location`. |
| `/gedcom-imports/{jobId}` | `GET` | Job-Akteur | Auftragsstatus, Phase, `progressDone`/`progressTotal`, `planDigest`, `expiresAt`, Fehlercode. |
| `/gedcom-imports/{jobId}/preview` | `GET` | Job-Akteur | Prognostizierte Mengen (Personen, Familien, Ereignisse, Quellen, Medien), Speicherbedarf, Dateiformat/-version, Konfliktzusammenfassung. |
| `/gedcom-imports/{jobId}/issues` | `GET` | Job-Akteur | Paginierte Diagnosen (`loss`, `transformation`, `warning`, `excluded`, `error`), Code, Pfad, Zeile/Offset, erlaubte Entscheidungen. |
| `/gedcom-imports/{jobId}/confirm` | `POST` | Job-Akteur | `Operation-Id` + `planDigest` + Projektname + Konfliktentscheidungen. Führt atomaren Commit in neues Projekt aus → `201 Created` mit `projectId`, `Project-Revision: 1`, `reportUrl`. |
| `/gedcom-imports/{jobId}/cancel` | `POST` | Job-Akteur | Idempotenter Abbruch (vor Commit → `cancelled` + Temp-Cleanup; nach Commit → `409 already_committed`). |
| `/gedcom-imports/{jobId}/report` | `GET` | Job-Akteur / `viewer` | Versionierter JSON-Importbericht (`reportVersion: 1`). |
| `/trees/{treeId}/gedcom-exports` | `POST` | `editor` | Konfiguration (`version: "5.5.1"\|"7.0"`, `format: "ged"\|"gdz"`, `profile: "compatible"\|"privacy_reduced"`, `includeLivingConfirmed: false`). Antwort `202 Accepted`. |
| `/trees/{treeId}/gedcom-exports/{jobId}` | `GET` | `editor` (oder Akteur) | Status, `snapshotRevision`, Fortschritt. |
| `/trees/{treeId}/gedcom-exports/{jobId}/preview` | `GET` | `editor` | Mengen, betroffene lebende/unklare Personen, erwartete Verluste/Ausschlüsse. |
| `/trees/{treeId}/gedcom-exports/{jobId}/issues` | `GET` | `editor` | Paginierte Verlust-/Ausschluss-Diagnosen. |
| `/trees/{treeId}/gedcom-exports/{jobId}/confirm` | `POST` | `editor` | `Operation-Id` + `If-Project-Revision` (= `snapshotRevision`) + explizite Bestätigung sensibler Ausgaben → startet Generierung. |
| `/trees/{treeId}/gedcom-exports/{jobId}/cancel` | `POST` | `editor` | Idempotenter Abbruch. |
| `/trees/{treeId}/gedcom-exports/{jobId}/report` | `GET` | `editor` | Exportbericht (mit Option für aggregierte, teilbare Zusammenfassung). |
| `/trees/{treeId}/gedcom-exports/{jobId}/download` | `GET` | `editor` | Fertige `.ged`/`.gdz`-Datei mit `Content-Disposition: attachment`, `X-Content-Type-Options: nosniff`, `Cache-Control: no-store`. |

**Erforderliche Frontend-Abläufe (Etappe 6, unter „Einstellungen → Datenaustausch“):**
1. **Import-Wizard (5 Schritte):** Datei wählen & hochladen → Analyse-Fortschritt (Polling mit Abbruch-Button) → Vorschau & Verlust-/Warnungsliste mit Entscheidungsauswahl → Bestätigung (Zielprojektname + Mengenübersicht) → Ergebnisansicht mit Direktlink ins neue Projekt und herunterladbarem Bericht.
2. **Export-Wizard (5 Schritte):** Format (`5.5.1` / `7.0`), Profil (`Kompatibel` / `Datenschutzreduziert`) wählen → Vorschau mit expliziter Warnung bei lebenden/unbekannten Personen und Verlustzusammenfassung → Bestätigung (mit Revisionsprüfung) → Fortschritt → Download-Button + Berichtsansicht.

---

## 7. Zeitliche Einordnung: Vor Etappe 4 vs. Etappe 6

| Erweiterung | Vor Etappe 4 nötig? | Empfohlener Zeitpunkt | Begründung |
| --- | --- | --- | --- |
| **Kalender-Monatskonvention** (`hebrew` / `french_republican`) | Nein (nur Doku/Go-Konstante) | **Etappe 4.6** | Betrifft keine Migration, aber die Go-Kalendervalidierung in 4.6 braucht eindeutige Zuordnungen. |
| **Dateijournal (`file_journal`)** | Nicht vor 4.1, aber **vor 4.8** | **Etappe 4.8 (Medien)** | Vermeidet Wegwerf-Medienlogik in 4.8 und liefert direkt die Crash-Recovery-Basis für Etappe 6. |
| **Importoriginale (`import_runs`-Erweiterung + `import_unparsed_nodes`)** | **Nein** | **Etappe 6** | Rein additiv; bestehende `import_runs`/`external_identifiers` reichen bis dahin. |
| **Import-/Exportaufträge (`exchange_jobs`)** | **Nein** | **Etappe 6** | Keine Abhängigkeit für Etappe 4 oder 5. |
| **Historische `BEF`/`AFT`-Inklusivität (`bound_semantics`)** | **Nein** | **Etappe 6** | Additive Spalte mit Default `'exclusive'` ohne Bruch bestehender Daten. |
| **Datenschutzfelder (`living_status`, `privacy_level`)** | **Nein** | **Etappe 6** | Additive Spalten mit konservativen Defaults (`unknown`/`standard`). |
| **Additive GEDCOM-REST-Endpunkte (15 Ops)** | **Nein** | **Etappe 6 (OpenAPI 1.1.0)** | Halten OpenAPI 1.0.0 und Etappe 4 schlank. |
