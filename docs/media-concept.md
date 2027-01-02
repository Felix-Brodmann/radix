# Genealogisches Medien- und Dokumentenkonzept · Etappe 4.8.1

**Stand:** 2. Januar 2027 (Etappe 4.8.1, zur Freigabe) · **Bezug:** [Domänenmodell](domain-model.md#5-quellen-belege-und-medien), [Relationales Datenmodell](relational-data-model.md), [Modern-Heritage-Styleguide](../style.md)

Dieses Dokument überprüft das bestehende Radix-Domänenmodell für historische Dokumente, mehrseitige PDFs, Scans und Porträts, entwirft das providerunabhängige Metadatenmodell und spezifiziert das Frontend-Konzept für Etappe 5.

Verwandte Dokumente: [Storage-Architektur](storage-architecture.md) · [Sicherheit und Datenschutz für Medien](media-security-and-privacy.md) · [Schema- und OpenAPI-Abgleich](audit/stage-4.8.1-schema-api-alignment.md)

---

## 1. Genealogisches Medienmodell und fachliche Trennung

### 1.1 Unveränderliche Grundprinzipien

Die bereits freigegebene Trennung aus Etappe 3.1–3.3 bleibt uneingeschränkt erhalten:

```text
Quelle (Source)  ──<  Fundstelle (Citation)  ──<  Belegzuordnung (Evidence)  >──  Aussage (Assertion)
     │                        │
     │                        ├──<  Transkription (Transcription)
     │                        │
     └──<  Medienlink  >──────┴──<  Medienlink (mit Seiten-/Ausschnittsreferenz)  >──  Medium (Media)
                                                                                         │
                                         Person / Familie / Ereignis  ──<  Medienlink  >─┘
```

- **Eine Datei ist keine Quelle:** Ein PDF eines Kirchenbuchs oder der Scan einer Geburtsurkunde ist ein digitales **Medium** (`media`). Die zugehörige **Quelle** (`sources`) beschreibt das historische Werk (z. B. *Evangelisches Taufregister Neustadt 1880–1915*), die **Fundstelle** (`citations`) den konkreten historischen Ort im Werk (z. B. *Band III, Fol. 42v, Eintrag Nr. 14*), die **Transkription** (`transcriptions`) die Textwiedergabe, die **Aussage** (`assertions`) die strukturierte fachliche Behauptung und die **Belegzuordnung** (`evidence`) deren Bewertung.
- **Unveränderliche Originale:** Die hochgeladene Originaldatei wird bitgenau aufbewahrt und niemals still umkodiert, beschnitten, komprimiert oder überschrieben.
- **Zulässige Medieninhalte (Zielbild):** Mehrseitige PDF-Dokumente (Kirchenbücher, Aktenkonvolute, Stammbücher), Kirchenbuchscans (JPEG, PNG, WebP, TIFF), historische Urkunden, Familienfotos, Personenporträts, historische Briefe sowie schlichte Begleittexte (`text/plain`).

### 1.2 Prüfung der neun genealogischen Arbeitsabläufe gegen den Bestand

| Arbeitsablauf | Status im bestehenden Schema 6 / OpenAPI 1.0.0 | Befund & empfohlene Erweiterung |
| --- | --- | --- |
| **1. Mehrere Dateien pro Quelle** | **Abgedeckt.** `media_links` erlaubt $n:m$ zwischen `media` und `sources` (`media_links_by_source`). | Keine Strukturänderung nötig (z. B. Vorder-/Rückseite, Band 1 / Band 2 oder Einzelseitenscans derselben Quelle). |
| **2. Wiederverwendung einer Datei in mehreren Fundstellen** | **Abgedeckt.** Ein mehrseitiges Kirchenbuch-PDF (`media.id`) kann mit beliebig vielen `citations` verknüpft werden; `media_links_pair` trennt Links nach `(linked_media_id, citation_id, segment)`. | Voll abgedeckt; für mehrseitige PDFs empfiehlt sich strukturierte Seitenangabe (siehe Punkt 4). |
| **3. Verknüpfungen mit Personen, Familien, Ereignissen und Quellen** | **Teilweise abgedeckt (Lücke!).** `media_links` unterstützt aktuell nur `person_id`, `source_id`, `citation_id`. **`family_id` und `event_id` fehlen** (Familienfoto am Verband, Hochzeitsfoto oder Urkundenscan direkt am Ereignis). | **Additive Erweiterung vorgeschlagen (Freigabepunkt):** `media_links` um optionale projektgebundene FKs `family_id` und `event_id` (+ partielle Indizes) sowie `MediaTargetKind` um `family` und `event` ergänzen. |
| **4. Referenzen auf konkrete PDF-Seiten und Seitenbereiche** | **Teilweise abgedeckt.** `media_links.segment` (Freitext, 1–120 Zeichen) ist nur bei `citation_id` erlaubt; es existiert keine maschinenlesbare digitale Seitennummer für den PDF-Viewer-Sprung. | **Additive Erweiterung vorgeschlagen (Freigabepunkt):** Optionale Spalten `page_start INTEGER` und `page_end INTEGER` (1-basiert, `page_start >= 1`, `page_end >= page_start`, optional bei `citation`/`source`/`event`-Links für PDFs) zusätzlich zu `segment` und `label`. |
| **5. Trennung digitale PDF-Seitennummer vs. historische Blattbezeichnung** | **Fachlich klar trennbar, aber explizit zu regeln.** `citations.locator` hält die *historische* Angabe (z. B. *„Fol. 42v, S. 84, Nr. 14“*). `media_links.page_start` / `page_end` hält die *digitale* PDF-Seite (z. B. *PDF-Seite 97* inkl. Deckblatt/Vorspann). | Keine Vermischung! Ein PDF kann historische Seitensprünge, leere Vorsatzblätter oder Doppelseiten enthalten; digitale PDF-Seite (`page_start`/`page_end`) und historische Referenz (`citations.locator`) müssen getrennt modelliert und im UI getrennt angezeigt werden. |
| **6. Transkription eines konkreten Dokumentausschnitts** | **Gut abgedeckt, optional verfeinerbar.** `transcriptions` hängt an `citations`, `evidence.excerpt_locator` benennt die Textstelle, `media_links` verknüpft die `citation` mit `media` + `segment`/`page_start..page_end`. | Im MVP über gemeinsame `citation_id` vollständig nutzbar (ein Dokumentausschnitt einer Fundstelle zeigt PDF-Seite + Transkription nebeneinander). Eine optionale direkte Referenz `transcriptions.media_link_id` oder Koordinaten-Crop (`crop_json`) bleibt als späte Post-MVP-Erweiterung offen. |
| **7. Austausch einer Datei unter Erhaltung nachvollziehbarer Belegbeziehungen** | **Noch nicht modelliert (Lücke!).** Publizierte Dateien sind unveränderlich (`storage_path = 'media/<proj>/<id>'`). Ein neuer besserer Scan (z. B. hochauflösende TIFF/PDF-Version statt Smartphone-Foto) benötigt eine neue `media.id`. Ohne Nachfolgerbezug verliert man die Historie zwischen altem und neuem Scan. | **Additive Erweiterung vorgeschlagen (Freigabepunkt):** Optionale Spalte `media.supersedes_media_id` (projektgebundener FK auf `media(project_id, id)`, kein Selbstverweis, Zyklusschutz analog `assertions.supersedes_id`) plus künftiger atomarer Befehl zum kontrollierten Ersetzen/Umverknüpfen von `media_links` (oder paralleles Erhalten des alten Scans mit markiertem Nachfolger). Alle Belegbeziehungen (`evidence` ↔ `citation`) bleiben dabei völlig unberührt! |
| **8. Unveränderte Aufbewahrung der Originaldatei** | **Abgedeckt.** Immutabler Schlüssel `media/<project-id>/<media-id>`, serverseitige SHA-256-Prüfsumme, unveränderter Download über `/content`. | Verbindliche Regel: Niemals In-Place-Re-Encoding des Originals. |
| **9. Separate Vorschaubilder und später abgeleitete OCR-Daten** | **Architekturell vorbereitet, noch nicht als Tabelle nötig.** | Strikt getrennter Schlüsselpräfix `derived/<project-id>/<media-id>/<variant>` (z. B. `thumb-400.webp`, `page-1-thumb.webp`, `ocr-v1.json`) und spätere eigene Tabelle `media_derivatives` (Cache/Regenerierbar, **nicht** zwingend im Minimal-Backup, jederzeit aus dem Original neu erzeugbar). **Kein OCR und keine Thumbnail-Pipeline in 4.8.1–4.8.5** — Architektur reserviert lediglich den Namensraum sauber! |

### 1.3 Personenporträts: Ist-Stand vs. Erweiterbarkeit

- **Aktueller freigegebener MVP-Stand (Etappe 4.0, F-06):** `ResolvePersonPortrait` wählt deterministisch das erste verfügbare Bildmedium (`image/jpeg`, `image/png`, `image/webp`, `image/tiff`) einer Person nach Medien-UUID aufsteigend. PDF-Dokumente und `text/plain` werden korrekt ausgeschlossen.
- **Erweiterungspfad (optional in Etappe 4.8.3 oder Etappe 5):** Ein optionales Flag `media_links.is_primary INTEGER NOT NULL DEFAULT 0` (mit partiellem Unique-Index `(project_id, person_id) WHERE person_id IS NOT NULL AND is_primary = 1`) erlaubt später die explizite Auswahl eines Personenporträts, ohne den deterministischen Fallback bei `is_primary = 0` zu brechen.

---

## 2. Metadaten und Objektidentität (providerunabhängig in SQLite)

### 2.1 Verbindliche Metadatenfelder

Die bestehende Tabelle `media` in `00001_initial.sql` erfüllt bereits einen Großteil der Anforderungen. Die folgende Tabelle gleicht alle geforderten Attribute ab:

| Attribut | Bestehende Spalte (`00001`) | Empfohlene Erweiterung (Migration in 4.8.3) | Fachliche / technische Regel |
| --- | --- | --- | --- |
| **Stabile Medien-ID** | `id TEXT PRIMARY KEY` (UUIDv7) | unverändert | Global eindeutig, stabil über Storage-Wechsel und Backups |
| **Projektzugehörigkeit** | `project_id TEXT NOT NULL` | unverändert | Harte Projektisolation per zusammengesetztem FK `(project_id, id)` |
| **Interner Objektschlüssel** | `storage_path TEXT NOT NULL UNIQUE` (`'media/' \|\| project_id \|\| '/' \|\| id`) | Spaltenname `storage_path` aus Kompatibilitätsgründen beibehalten; semantisch als **providerunabhängiger `object_key`** behandelt | Niemals Bucket-Name, Region, Hostname, Laufwerksbuchstabe oder Presigned URL! |
| **Ursprünglicher Dateiname** | `original_filename TEXT NOT NULL` | unverändert | Bereinigter Basisname (≤ 255 Zeichen, keine `/`, `\`, NUL, Steuerzeichen); reines Anzeigemetadatum |
| **Erkannter MIME-Type** | `mime_type TEXT NOT NULL` | CHECK auf erlaubte Allowlist oder in Go durchgesetzt | Ausschließlich serverseitig aus Inhalt/Magic-Bytes bestimmt |
| **Dateigröße** | `byte_size INTEGER` | bei `available` Pflicht (`>= 1` bis `52428800`) | Exakte serverseitig gemessene Byteanzahl |
| **SHA-256-Prüfsumme** | `checksum TEXT` | `CHECK (checksum IS NULL OR (length(checksum) = 64 AND checksum NOT GLOB '*[^0-9a-f]*'))` | 64-stellige Kleinbuchstaben-Hex-SHA-256, serverseitig über den unveränderten Stream berechnet |
| **Erstellungszeitpunkt** | `created_at INTEGER NOT NULL` | unverändert (UTC-Unix-ms) | Technischer Zeitstempel des Commits |
| **Herkunft** | *(fehlt bisher)* | **`origin TEXT NOT NULL DEFAULT 'upload' CHECK (origin IN ('upload', 'gedcom_import', 'replacement', 'migration'))`** | Dokumentiert Entstehung ohne externe Pfade/URLs |
| **Lebenszyklus- / Integritätszustand** | `state TEXT NOT NULL DEFAULT 'pending' CHECK (state IN ('pending', 'available', 'missing'))` | plus optional `verified_at INTEGER` (letzte erfolgreiche Prüfsummen-/Existenzprüfung) | Fachlicher Bestand in `media`; transiente Schreib-/Löschzustände liegen getrennt in `file_journal`! |
| **Format-Metadaten (optional)** | *(fehlen bisher)* | **`width INTEGER`, `height INTEGER`, `page_count INTEGER`** (nullable, serverseitig beim Upload aus Bildheader / PDF ermittelt) | Ermöglicht sofortige UI-Layout-Reservierung (CLS-frei), Galerie-Seitenverhältnis und Seitenzahlanzeige vor dem Öffnen eines PDFs |
| **Dateiaustausch (optional)** | *(fehlt bisher)* | **`supersedes_media_id TEXT`** (FK `(project_id, supersedes_media_id) -> media(project_id, id)`) | Nachvollziehbare Kette beim Ersatz eines Scans unter Bewahrung alter Beleg- und Audit-Historie |

**Strikte Ausschlussregel:** In keiner genealogischen Tabelle (`media`, `media_links`, `sources`, `citations`, `audit_log`) dürfen jemals S3-Bucket-Namen, Endpunkt-URLs, Presigned URLs, Access Keys, lokale absolute Host-Pfade oder Storage-Provider-Namen gespeichert werden.

### 2.2 Bewertung projektbezogener Deduplikation anhand von Prüfsummen (SHA-256)

**Ausgangsfrage:** Sollen zwei identische Dateien innerhalb desselben Projekts physisch denselben Blob teilen (Content-Addressed Storage / Ref-Counting)? *(Projektübergreifende Deduplikation ist ausdrücklich ausgeschlossen, da sie Projektisolation, Projektlöschung und Datenschutzgrenzen untergräbt.)*

| Kriterium | Option A: 1:1 Blob je Medien-ID (`media/<proj>/<media-id>`) + Duplikat-Hinweis | Option B: Projektinterne physische Blob-Deduplikation (`blobs/<proj>/<sha256>`) |
| --- | --- | --- |
| **Speicherbedarf (1–10 Nutzer)** | Typisch wenige GiB; nur echte Mehrfach-Uploads derselben Datei kosten Platz | Spart Platz nur bei versehentlich mehrfach hochgeladenen identischen Dateien |
| **Lösch- & Journal-Komplexität** | **Minimal:** Jedes `media` besitzt exklusiv genau einen Schlüssel; `DELETE media` → `delete_object` ohne Ref-Counting-Races | **Hoch:** Referenzzählung zwischen parallelen Uploads und Deletes erfordert zusätzliche Lock-/Journal-Invarianten (Race: Delete löscht Blob während paralleler Upload ihn dedupliziert!) |
| **Unabhängige Metadaten / Rechte / Austausch** | Jedes Medium hat klaren Besitz und Lebenszyklus; Wiederverwendung erfolgt fachlich über mehrere `media_links` auf **dasselbe** `media.id`! | Vermischt fachliche Wiederverwendung mit physischer Speicheroptimierung |
| **Backup & Storage-Migration** | Einfache 1:1-Prüfung zwischen `media.storage_path` und `BlobStore` | Zusätzliche Indirektion zwischen `media` und `blob_refs` |

**Empfehlung:** **Option A (1:1-Objekt pro `media.id`) als verbindliche Architektur.**
- Die fachliche Wiederverwendung einer Datei in mehreren Fundstellen/Personen ist über `media_links` bereits vollständig gelöst und erzeugt **keine** Kopie.
- Ergänzend wird ein optionaler nicht-eindeutiger Index `media_by_checksum (project_id, checksum)` empfohlen: Damit kann die API bzw. das Frontend beim Upload optional erkennen und melden (*„Eine inhaltsgleiche Datei existiert in diesem Projekt bereits – möchtest du das bestehende Medium verknüpfen?“*), ohne physische Blob-Teilung oder Ref-Counting-Risiken einzuführen.
- Projektübergreifende Deduplikation bleibt **verboten**.

---

## 3. Frontend-Konzept für Etappe 5 (Medien & Dokumentenansicht)

Die Integration erfolgt in Etappe 5 streng innerhalb der **Modern-Heritage-Designsprache** ([style.md](../style.md)): ruhige, papierähnliche Arbeitsflächen (`bg-background`/`bg-card`), historische Dokumente visuell im Mittelpunkt ohne künstliche Rahmen oder Effekte, Tastaturbedienung und volle Light/Dark-Unterstützung. In Etappe 4.8.1 wird noch **kein** produktiver Frontend-Code geändert.

### 3.1 Vorgesehene Arbeitsabläufe und Komponenten

| Bereich / Komponente | Funktion in Etappe 5 | Backend-Abhängigkeit |
| --- | --- | --- |
| **Drag-and-Drop-Upload (`MediaUploadDialog` / Dropzone)** | Dateiauswahl per Drag-and-Drop oder Dateidialog; clientseitige Vorprüfung von Dateigröße (≤ 50 MiB) und bekannter Endung (nur UX-Hinweis, Server bleibt maßgeblich); optionaler Titel & Rechtehinweis; Fortschrittsbalken; Abbruch-Button (`AbortController`); bei Netzwerkfehler oder `412 revision_conflict` bleibt die Dateiauswahl erhalten und erlaubt sicheres Wiederholen (mit stabiler `Operation-Id` bei Retry desselben Uploads bzw. neuer `Operation-Id` nach Reload). | `POST /trees/{treeId}/media` (Multipart), `Operation-Id`-Replay, `412`/`413`/`415`/`422 invalid_media` |
| **Integrierter PDF-Viewer (`PdfDocumentViewer` auf Basis PDF.js)** | Rendern mehrseitiger Kirchenbücher/Urkunden auf `<canvas>` direkt in der App (kein Browser-Plugin, kein `<iframe>` mit fremden PDF-Plugins); Seitennavigation, Seitenzahl-Anzeige, Zoom, Drehung (90°-Schritte für quer gescannte Register), Vollbild, Textauswahl (sofern PDF Textlayer enthält); **direkter Sprung zur referenzierten PDF-Seite** (`pageStart`) beim Öffnen aus einer Fundstelle! | `GET` & `HEAD /trees/{treeId}/media/{mediaId}/content` mit **HTTP-Range-Requests** (`Accept-Ranges: bytes`, `206 Partial Content`, `Content-Range`, `Content-Length`, `Content-Encoding: identity`) |
| **Bildbetrachter (`ImageDocumentViewer`)** | Zoom (Mausrad/Buttons/Tastatur `+`/`-`/`0`), Pan, 90°-Drehung (nur Ansichtsrotation – Original bleibt unverändert!), Einpassen, Vollbild. Für TIFF: Hinweis auf Original-Download (Browser rendern TIFF nicht nativ; spätere Konvertierung in abgeleitete Vorschau `derived/.../preview.webp` möglich). | `GET /trees/{treeId}/media/{mediaId}/content` (gestreamt via `fetch` mit `credentials: 'same-origin'` → `Blob` / `URL.createObjectURL` mit sauberem `revokeObjectURL`) |
| **`SourceViewer` (Dokument + Transkription nebeneinander)** | Charakteristische Forschungsansicht aus [style.md §5.6](../style.md#56-quellen-und-medien): Links PDF-/Bildbetrachter mit aktueller Seite/Ausschnitt; rechts Fundstellen-Metadaten (historischer Locator getrennt von digitaler PDF-Seite!), Transkriptionsfassungen und verknüpfte Aussagen/Belege. Auf schmalen Viewports (`390 px`) vertikal gestapelt bzw. per Tabs umschaltbar. | `getSource`, `getCitation`, `listTranscriptions`, `listCitationEvidence`, `listMedia` + `downloadMedia` |
| **Mediengalerie (`/medien`)** | Filterbar nach Zieltyp (`person`, `family`, `event`, `source`, `citation`), MIME-Gruppe (PDF, Bild, Text), Status (`available`/`missing`) und Titel; Cursor-Paginierung; fehlende Dateien (`missing`) klar mit Text + Icon markiert (nicht nur Farbe). | `listMedia` (Cursor-paginiert), perspektivisch `GET .../thumbnail` für schnelle Galerien ohne Laden 20-MiB-Originale |
| **Personenporträts (`PersonAvatar` / Profilheader)** | Zeigt autorisiertes Porträt (`portraitMediaId`) oder neutralen Initialen-Fallback; direkte Verknüpfung zur Medienansicht der Person. | `PersonSummary.portraitMediaId`, `GET /trees/{treeId}/media/{mediaId}/content` |
| **Download unveränderter Originaldateien** | Expliziter Button „Original herunterladen“ in Galerie, Profil und `SourceViewer`; speichert die bitgenaue Originaldatei unter ihrem bereinigten `originalFilename`. | `GET /trees/{treeId}/media/{mediaId}/content` mit `Content-Disposition: attachment` |

### 3.2 Konkrete Backend-Anforderungen aus PDF.js und großen Dateien (Codebasis-Befunde!)

Die Prüfung der bestehenden Go-Codebasis (`apps/api/internal/httpapi/local.go`, `apps/api/internal/app/app.go`, `openapi/openapi.yaml`) deckt **fünf konkrete technische Anforderungen** auf, die in Etappe 4.8.3 bzw. Etappe 5 berücksichtigt werden müssen:

1. **HTTP-Byte-Range-Requests (`206 Partial Content`) auf `/content`:**
   - Ein 40-MiB-Kirchenbuch-PDF darf im `SourceViewer` nicht erst komplett heruntergeladen werden, bevor Seite 1 oder Seite 97 erscheint.
   - PDF.js nutzt automatisch Chunk-Laden (Standard `rangeChunkSize = 65536` Bytes), **sofern** der Server auf `GET` (und optional `HEAD`) liefert:
     - `Accept-Ranges: bytes`
     - exakte `Content-Length`
     - `Content-Encoding: identity` (keine Transportkompression auf `/content`!)
     - bei `Range: bytes=X-Y`: Status **`206 Partial Content`** mit `Content-Range: bytes X-Y/<total>` und exakter Chunk-`Content-Length`
     - bei ungültigem Bereich: **`416 Range Not Satisfiable`** mit `Content-Range: bytes */<total>`
   - **OpenAPI-Befund:** `downloadMedia` in `openapi/openapi.yaml` deklariert aktuell nur Status `200`, aber noch nicht `206` und `416` (und kein `Accept-Ranges`/`Content-Range`). Dies ist eine kleine, saubere additive Vertragserweiterung (siehe [Schema-/OpenAPI-Abgleich](audit/stage-4.8.1-schema-api-alignment.md)).
2. **Kein Konflikt zwischen `Content-Disposition: attachment` und PDF.js / Bildbetrachter:**
   - Wenn der Browser einen Link direkt navigiert, erzwingt `Content-Disposition: attachment` den sicheren Download (verhindert Inline-Ausführung in einem eigenen Browser-Tab).
   - PDF.js (`pdfjsLib.getDocument({ url, withCredentials: true })`) und der Bildbetrachter laden die Daten hingegen programmatisch über `fetch()` (Same-Origin mit `radix_session`-Cookie) und rendern in `<canvas>` bzw. `<img>` via `Blob`-URL. `fetch()` ignoriert `Content-Disposition: attachment` vollständig!
   - **Ergebnis:** `Content-Disposition: attachment` bleibt als verbindlicher Schutzheader auf `/content` **vollständig erhalten**, ohne den integrierten PDF- oder Bildbetrachter einzuschränken!
3. **Konkreter CSP-Befund in `apps/api/internal/httpapi/local.go:174`:**
   - Aktuelle CSP: `default-src 'self'; script-src 'self'; style-src 'self' 'unsafe-inline'; img-src 'self' data:; font-src 'self'; object-src 'none'; base-uri 'none'; frame-ancestors 'none'; form-action 'self'; worker-src 'none'`
   - **`worker-src 'none'` blockiert den PDF.js-Web-Worker (`pdf.worker.mjs`)!** Ohne Worker fällt PDF.js auf den Main-Thread zurück und blockiert bei großen Scans die UI.
   - **`img-src 'self' data:` blockiert `blob:`-URLs** für den Bildbetrachter (falls Bilder per `fetch` → `URL.createObjectURL` angezeigt werden; Alternative für `<img>` ist direktes Same-Origin-`<img src="/api/v1/trees/.../media/.../content">`, da `<img>` `Content-Disposition: attachment` ignoriert und das `SameSite=Strict`-Cookie mitschickt!).
   - **Empfehlung für Etappe 5:** PDF.js-Worker als statisches Vite-Asset unter derselben Origin bündeln (offline, kein CDN!) und CSP gezielt anpassen auf `worker-src 'self'` (kein `blob:` nötig, wenn Worker als normales gebündeltes Same-Origin-Skript geladen wird; `object-src 'none'` und `frame-ancestors 'none'` bleiben strikt erhalten!).
4. **Konkreter HTTP-Timeout-Befund in `apps/api/internal/app/app.go:70-71`:**
   - Aktuell sind global `ReadTimeout: 30 * time.Second` und `WriteTimeout: 45 * time.Second` auf `http.Server` gesetzt.
   - Bei einer 50-MiB-Datei über eine langsamere Self-Hosted-/Cloud-Verbindung (z. B. 5 Mbit/s Upload ≈ 85 Sekunden!) würde `ReadTimeout: 30s` gültige Uploads hart abbrechen!
   - **Empfehlung für Etappe 4.8.3:** Im Upload- und Download-Handler über `http.NewResponseController(w).SetReadDeadline(...)` bzw. `SetWriteDeadline(...)` großzügigere, aber dennoch begrenzte Streaming-Deadlines setzen (z. B. 5 Minuten bzw. Idle-Progress-Timeout) und für normale JSON-Routen die strikten 30 s / 45 s beibehalten.
5. **Upload-Fortschritt im Browser:**
   - Die Browser-`fetch()`-API bietet (Stand 2026/2027) weiterhin keine standardisierte Upload-Fortschrittsanzeige über alle Engines. Für den Upload-Fortschrittsbalken nutzt der Frontend-Upload-Client in Etappe 5 gezielt `XMLHttpRequest` (`xhr.upload.onprogress`, `withCredentials: true`, Same-Origin-URL, `If-Project-Revision` & `Operation-Id`-Header) ausschließlich für `POST /media`.
6. **Abgeleitete Vorschaubilder (Thumbnails) für Galerien:**
   - Für kleine Galerien mit wenigen Bildern reichen im ersten Schritt lazy-loaded Originalbilder (`loading="lazy"`). Sobald Projekte Dutzende 10–30 MiB große Scans enthalten, sollten serverseitig erzeugte, gecachte Thumbnails (`derived/<project-id>/<media-id>/thumb-400.webp`, auslieferbar über einen späteren additiven Endpunkt `GET /media/{mediaId}/thumbnail`) ergänzt werden. Das Architekturkonzept reserviert den `derived/`-Namensraum bereits heute, ohne Etappe 4.8 mit Bildverarbeitungs-Dependencies zu überladen.
