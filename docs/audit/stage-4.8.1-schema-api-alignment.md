# Abgleich mit SQLite-Schema 6 und OpenAPI-Vertrag 1.0.0 · Etappe 4.8.1

**Stand:** 2. Januar 2027 (Etappe 4.8.1 freigegeben: `S-01`–`S-04` und `A-01`–`A-04` für Etappe 4.8.3 verbindlich freigegeben; `A-05` zurückgestellt) · **Geprüfter Ausgangsstand:** Migrationen `00001`–`00006` (Schema 6), `openapi/openapi.yaml` (`info.version: 1.0.0`, 120 Operationen), `apps/api/internal/httpapi` & `apps/api/internal/app`

Dieses Dokument prüft im Detail, welche Anforderungen der neuen Storage- und Medienarchitektur durch den bestehenden Stand bereits abgedeckt sind und welche **rein additiven** Schema- und OpenAPI-Erweiterungen ab Etappe 4.8.3 erforderlich bzw. empfohlen sind. **In Etappe 4.8.1 werden noch keine produktiven Schema- oder OpenAPI-Dateien geändert.**

---

## 1. Abgleich mit dem SQLite-Schema (Migrationen `00001`–`00006`)

### 1.1 Bereits abgedeckt (keine Änderung nötig)

| Tabelle / Element | Ist-Stand in Schema 6 | Bewertung für Etappe 4.8.2–4.8.5 |
| --- | --- | --- |
| `notes` & `note_links` | Vollständig in `00001_initial.sql` (8 typisierte Ziel-FKs, `notes_by_update`, `state` CHECK, `legacy_date`). | **Sofort bereit für Etappe 4.8.2** (keine Migration für Forschungsnotizen nötig!). |
| `media.id`, `project_id`, `storage_path` | UUIDv7-PK, `UNIQUE(project_id, id)`, `storage_path = 'media/' \|\| project_id \|\| '/' \|\| id`, `ON DELETE CASCADE` bei Projektlöschung. | **Ideal als providerunabhängiger `object_key`.** Keine Umbenennung nötig; Spalte `storage_path` bleibt stabil und enthält niemals Bucket, URL oder Hostpfad. |
| `media.original_filename`, `title`, `mime_type`, `byte_size`, `checksum`, `rights_note`, `state`, `created_at` | Alle Basismetadaten vorhanden; `available => byte_size IS NOT NULL`. | Solide Grundlage für Metadaten; nur gezielte additive Ergänzungen nötig (siehe 1.2). |
| `media_links` (Basis) | Verknüpfung von `media` zu `person`, `source`, `citation` mit `segment` (bei `citation`) und `label`; eindeutiger Index `media_links_pair`. | Deckt Porträts, Quellenmedien und Fundstellenmedien ab; Lücke bei `family`, `event` und strukturierten PDF-Seitenbereichen (siehe 1.2). |
| `ResolvePersonPortrait` (`queries/people.sql`) | Deterministischer MVP-Porträt-Query auf `media_links` + `media` (`state='available'`, 4 Bild-MIME-Typen, nach `m.id`). | Funktioniert sofort, sobald produktive Medien in 4.8.3 gespeichert werden. |
| `external_identifiers.media_id` | Bereits vorhanden mit partiellem Index `external_identifiers_by_media` (`ON DELETE NO ACTION`). | Schützt importierte Medien zuverlässig beim Löschcheck in 4.8.3. |

### 1.2 Erforderliche und vorgeschlagene additive Schema-Erweiterungen (Migration `00007` in Etappe 4.8.3)

| Nr. | Schema-Erweiterung | Klassifikation | Konkreter Vorschlag (additiv, abwärtskompatibel) | Begründung | Freigabe nötig? |
| --- | --- | :---: | --- | --- | :---: |
| **S-01** | **Neue Tabelle `file_journal`** | **Zwingend (4.8.3)** | STRICT-Tabelle gemäß [ADR 0014](../decisions/0014-medienkonsistenz-und-dateijournal.md#2-zustandsmodell-des-überarbeiteten-file_journal) ohne `ON DELETE CASCADE` auf `project_id`, inkl. Index `file_journal_pending` und `file_journal_by_key`. | Zwingende Grundlage für crash-sichere Medien-Uploads, Einzel- und Projektlöschungen sowie Recovery in Local FS **und** S3. | **Freigegeben (4.8.3)** |
| **S-02** | **Erweiterung von `media` um Herkunft, Format-Metadaten, Verifikation & Nachfolge** | **Freigegeben (4.8.3)** | Additive Spalten auf `media`: `origin TEXT NOT NULL DEFAULT 'upload' CHECK (origin IN ('upload','gedcom_import','replacement','migration'))`, `width INTEGER CHECK (width IS NULL OR width > 0)`, `height INTEGER CHECK (height IS NULL OR height > 0)`, `page_count INTEGER CHECK (page_count IS NULL OR page_count > 0)`, `verified_at INTEGER`, `supersedes_media_id TEXT` (mit zusammengesetztem FK `(project_id, supersedes_media_id) -> media(project_id, id)` + Selbstreferenz-/Zyklusschutz) sowie nicht-eindeutiger Index `media_by_checksum (project_id, checksum) WHERE checksum IS NOT NULL`. *(Hinweis: In SQLite erfordert `ADD COLUMN` mit `REFERENCES` bzw. Tabellenumbau ggf. eine geprüfte Goose-Migration wie bei `00002`, falls zusammengesetzter FK + CHECK-Verschärfung auf `checksum` gewünscht ist; reine Einzelspalten ohne zusammengesetzten FK gehen per `ALTER TABLE ADD COLUMN`.)* | Deckt Herkunft (§6), PDF-Seitenzahl & Bildabmessungen (§9), Integritätsprüfung (§10), Datenmodellgrundlage für Nachfolgemedien (`supersedes_media_id`, ohne stilles Überschreiben ausgewerteter Originale) und projektinterne Duplikathinweise (§6) ab. | **Freigegeben (4.8.3)** |
| **S-03** | **Erweiterung von `media_links` um `family_id`, `event_id` und PDF-Seitenbereiche (`page_start`, `page_end`)** | **Freigegeben (4.8.3)** | `media_links` um `family_id TEXT` (`FK families`), `event_id TEXT` (`FK events`), `page_start INTEGER CHECK (page_start IS NULL OR page_start >= 1)`, `page_end INTEGER CHECK (page_end IS NULL OR (page_start IS NOT NULL AND page_end >= page_start))` erweitern; `CHECK` auf genau ein Ziel aus 5 Typen (`person`, `family`, `event`, `source`, `citation`) anpassen; partielle Indizes `media_links_by_family` und `media_links_by_event` ergänzen; Unique-Index `media_links_pair` um `family:`/`event:` erweitern. *(Erfordert kontrollierten SQLite-Tabellenumbau analog Migration `00002`, da bestehende Tabelle `media_links` noch leer ist / keine produktiven Daten vor 4.8.3 enthält!)* | Schließt die im Medienmodell (§5) festgestellten Lücken: Verknüpfung von Familienfotos mit Familien, Urkunden/Fotos mit Ereignissen und maschinenlesbare digitale PDF-Seitenreferenz getrennt von der historischen Fundstellenangabe (`citations.locator`). | **Freigegeben (4.8.3)** |
| **S-04** | **Manuelle Porträtauswahl (`media_links.is_primary`)** | **Freigegeben (4.8.3)** | `is_primary INTEGER NOT NULL DEFAULT 0 CHECK (is_primary IN (0, 1))` + partieller Unique-Index `(project_id, person_id) WHERE person_id IS NOT NULL AND is_primary = 1` (erzwingt höchstens ein primäres Porträt pro Person). | Ermöglicht bewusste Porträtwahl im Personenprofil unter Beibehaltung des deterministischen Fallbacks (`ResolvePersonPortrait`). | **Freigegeben (4.8.3)** |
| **S-05** | **Abgeleitete Artefakte (`media_derivatives`)** | **Später (Post-4.8 / Etappe 5+)** | Noch **nicht** in 4.8 anlegen; Schlüsselpräfix `derived/<project-id>/<media-id>/<variant>` ist in `storage` & `file_journal` bereits reserviert. | Vermeidet verfrühte Tabellen vor konkreter Thumbnail-/OCR-Implementierung. | Später |

---

## 2. Abgleich mit dem OpenAPI-Vertrag 1.0.0 (`openapi/openapi.yaml`)

### 2.1 Bereits abgedeckte Operationen (14 MVP-Operationen)

| Etappe | Operationen im bestehenden OpenAPI 1.0.0 | Status |
| --- | --- | --- |
| **4.8.2** | `listNotes`, `createNote`, `getNote`, `updateNote`, `deleteNote` (5 Ops) | **Vollständig abgedeckt.** Keine OpenAPI-Änderung für Etappe 4.8.2 erforderlich! |
| **4.8.3** | `listMedia`, `uploadMedia`, `getMedia`, `updateMedia`, `deleteMedia`, `downloadMedia`, `listMediaLinks`, `setMediaLink`, `removeMediaLink` (9 Ops) | Grundvertrag vorhanden; gezielte additive Ergänzungen für PDF-Range-Requests und erweiterte Medienlinks sinnvoll (siehe 2.2). |

### 2.2 Vorgeschlagene additive OpenAPI-Erweiterungen (ab Etappe 4.8.3, voll abwärtskompatibel)

| Nr. | OpenAPI-Erweiterung | Klassifikation | Konkreter Vorschlag | Begründung | Freigabe nötig? |
| --- | --- | :---: | --- | --- | :---: |
| **A-01** | **HTTP-Range-Requests & `HEAD` auf `/media/{mediaId}/content`** | **Zwingend (4.8.3)** | Bei `GET /trees/{treeId}/media/{mediaId}/content` (`downloadMedia`): Antwort-Header `Accept-Ranges: bytes` und `Content-Length` ergänzen sowie Status **`206 Partial Content`** (mit `Content-Range`) und **`416 Range Not Satisfiable`** (mit `Content-Range: bytes */<total>`) deklarieren. Optional `HEAD /trees/{treeId}/media/{mediaId}/content` (`headMedia`) für PDF.js/Download-Metadatenabfrage ohne Body ergänzen. | Zwingend für schnelles Chunk-Laden großer mehrseitiger PDFs in PDF.js (Etappe 5) ohne vollständigen Voraus-Download. | **Freigegeben (4.8.3)** |
| **A-02** | **Erweiterung von `MediaTargetKind` & `MediaTarget` um `family` und `event`** | **Freigegeben (4.8.3, gekoppelt an S-03)** | Enum in `MediaTargetKind`, `MediaTarget.kind` und Query-Parameter `listMedia.targetKind` von `[person, source, citation]` auf `[person, family, event, source, citation]` erweitern. | Ermöglicht Verknüpfung von Familienfotos und Ereignisdokumenten direkt im REST-Vertrag (Anforderung §5). | **Freigegeben (4.8.3)** |
| **A-03** | **PDF-Seitenreferenz in `MediaLink` und `MediaLinkInput`** | **Freigegeben (4.8.3, gekoppelt an S-03)** | Optionale Felder `pageStart` (`integer >= 1`) und `pageEnd` (`integer >= pageStart`) auf `MediaLink` und `MediaLinkInput` ergänzen (zusätzlich zum bestehenden `segment` und `label`). | Trennt digitale PDF-Seite sauber vom historischen `citations.locator` und erlaubt direkten Seitensprung in PDF.js. | **Freigegeben (4.8.3)** |
| **A-04** | **Erweiterte Metadaten in `MediaSummary` (read-only)** | **Freigegeben (4.8.3, gekoppelt an S-02)** | Optionale Felder auf `MediaSummary`: `origin` (`upload\|gedcom_import\|replacement\|migration`), `width`, `height`, `pageCount`, `supersedesMediaId`. | Liefert dem Frontend Layout-Abmessungen, PDF-Seitenzahl, Herkunft und Nachfolgebezug ohne Zusatzrequest. | **Freigegeben (4.8.3)** |
| **A-05** | **Produktive Dateiaustauschfunktion (`replaceMedia` / Upload-`supersedesMediaId`)** | **Zurückgestellt** | Produktive Austausch-API erst nach gesonderter Freigabe; Datenmodellgrundlage (`supersedes_media_id`, `S-02`) ist für 4.8.3 freigegeben. Bereits ausgewertete Originaldateien dürfen niemals unbemerkt überschrieben werden. | Vermeidet vorzeitige API-Bindung vor gesonderter Freigabe des Austausch-Workflows. | **Zurückgestellt** |
| **A-06** | **Header-Kompatibilität für `operationTransport` (`apps/api/internal/httpapi/pending.go`)** | **Technischer Code-Hinweis (4.8.3)** | In `pending.go:34` erzwingt `operationTransport` für alle aktiven `POST`-Routen aktuell pauschal `validOperationBody(w, r, "application/json")`. Für aktives `POST /trees/{treeId}/media` muss diese Verzweigung `multipart/form-data` erlauben und das Body-Limit auf `mediaLimit` (51 MiB) belassen! | Vermeidet Regressionsfehler beim Aktivieren von `uploadMedia` in 4.8.3. | Nein (Implementierungsdetail) |

---

## 3. Abgleich bestehender Go-Infrastruktur (`apps/api`)

| Datei | Befund | Erforderliche Anpassung in 4.8.3 / 5 |
| --- | --- | --- |
| `apps/api/internal/database/transactions.go` (`DeleteProject`) | Blockiert Projektlöschung derzeit bei jedem vorhandenen `media`-Datensatz (`ProjectFilesBlockDeletion`). | In **4.8.3** umstellen: Projektlöschung trägt `file_journal(op='delete_prefix', object_key='media/<project-id>/')` atomar in derselben Transaktion ein und räumt danach alle Projektobjekte über `BlobStore` auf. |
| `apps/api/internal/httpapi/pending.go` | `operationTransport` erwartet für aktive `POST`-Routen pauschal `application/json`. | In **4.8.3** explizit `multipart/form-data` für aktives `POST /trees/{treeId}/media` zulassen. |
| `apps/api/internal/app/app.go` | Globale `ReadTimeout: 30s` und `WriteTimeout: 45s` auf `http.Server`. | In **4.8.3** im Upload-/Download-Handler per `http.ResponseController` dedizierte Streaming-Deadlines setzen. |
| `apps/api/internal/httpapi/local.go` | CSP enthält `worker-src 'none'`. | In **Etappe 5** (mit PDF.js) gezielt auf `worker-src 'self'` mit lokal gebündeltem Worker anpassen. |
| `apps/api/go.mod` | Keine AWS-SDK-Abhängigkeit vorhanden. | Bleibt in **4.8.1–4.8.3 unverändert**! Erst in **4.8.4** werden minimale AWS-SDK-v2-Module (`aws`, `config`, `credentials`, `service/s3`) mit Lockfile- & `govulncheck`-Prüfung aufgenommen. |
