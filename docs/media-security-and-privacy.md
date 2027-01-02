# Sicherheits- und Datenschutzkonzept für Medien & Storage · Etappe 4.8.1

**Stand:** 2. Januar 2027 (Etappe 4.8.1, zur Freigabe) · **Bezug:** [Threat Model & Betrieb](audit/security-and-operations.md), [ADR 0012](decisions/0012-sicherheit-und-lokale-sitzung.md), [ADR 0013](decisions/0013-storage-abstraktion-und-objektspeicher.md)

Dieses Dokument definiert die verbindlichen Sicherheits- und Datenschutzanforderungen für Speicherung, Validierung, Zugriffskontrolle und Auslieferung von Mediendateien in allen drei Betriebsarten (Desktop lokal, Self-Hosted, Cloud).

> **Datenschutz-Hinweis:** Genealogische Datenbestände enthalten regelmäßig hochsensible personenbezogene Daten **lebender Menschen** (z. B. Geburtsurkunden, Familienfotos, Briefe, Standesamtsregister mit Adressen, Religionszugehörigkeiten oder Adoptionshinweisen). Die folgenden Maßnahmen setzen verbindliche technische Privacy-by-Design-Schutzmaßnahmen um; sie ersetzen keine rechtliche Beratung des Betreibers.

---

## 1. Verbindliche Sicherheitsanforderungen

| # | Anforderung | Verbindliche Umsetzung (Local FS & S3) |
| --- | --- | --- |
| **1** | **Private Buckets und Objekte** | Im S3-Betrieb muss der Bucket zwingend **privat** sein (`Block Public Access` aktiviert, keine öffentliche Bucket-Policy, keine `public-read`-ACLs). Im Self-Hosted-Compose-Setup ist SeaweedFS **nur** an das interne Container-Netzwerk gebunden (kein öffentlich exponierter Port `8333`). Im lokalen Betrieb liegen Daten in einem privaten Nutzerverzeichnis (`0700` auf POSIX, geschützte NTFS-ACL auf Windows, Dateien `0600`). |
| **2** | **Projektbezogene Berechtigungsprüfung** | Jeder Medienzugriff (`listMedia`, `getMedia`, `downloadMedia`, `uploadMedia`, `updateMedia`, `deleteMedia`, `*MediaLink`) prüft **zuerst** die gültige Sitzung (`radix_session`), die aktive Projektmitgliedschaft und die Mindestrolle (`viewer` für Lesen/Download, `editor` für Upload/Änderung/Löschung) sowie die Zugehörigkeit `(project_id, media_id)` in SQLite. Fremde oder unbekannte `treeId`/`mediaId` liefern stets `404 not_found` (keine IDOR/BOLA, keine Existenzoffenlegung). |
| **3** | **Keine öffentlich zugänglichen Originaldateien** | Originaldateien werden niemals unter öffentlichen statischen Web-Pfaden (`/assets`, `/media`, `/public`) oder öffentlich lesbaren Bucket-URLs abgelegt. Ein Zugriff ohne gültige Sitzung und Projektberechtigung ist technisch ausgeschlossen. |
| **4** | **Serverseitig erzeugte Objektschlüssel** | Objektschlüssel entstehen ausschließlich serverseitig nach dem Schema `media/<project-uuid>/<media-uuid>` (durch SQLite-`CHECK` und `storage.ValidateKey` doppelt erzwungen). Nutzereingaben (Originaldateiname, Titel, `segment`, `label`) fließen **niemals** in Dateisystempfade oder S3-Schlüssel ein. |
| **5** | **Schutz vor Path Traversal und Symlinks** | `LocalFSAdapter` arbeitet ausschließlich über `os.OpenRoot` (Go 1.24+) auf das beim Start geprüfte Datenverzeichnis (inkl. Symlink-Abweisung bereits beim Start in `openDataDir`). Jeder Schlüssel wird vor dem Zugriff streng validiert (nur ASCII `[a-z0-9/_.-]`, keine `..`, kein führender `/`, kein `\`, kein NUL, feste erlaubte Präfixe `media/`, `originals/`, `derived/`). |
| **6** | **Validierung tatsächlicher Dateiinhalte** | Der vom Client gesendete `Content-Type` und die Dateiendung sind ausschließlich unvertrauenswürdige Hinweise. Der Server prüft den tatsächlichen Dateiinhalt im lokalen Temp-Spool: Magic-Bytes + formatspezifische Strukturprüfung. Nur die 6 erlaubten Typen (`image/jpeg`, `image/png`, `image/webp`, `image/tiff`, `application/pdf`, `text/plain`) werden akzeptiert. Abweichende/verbotene Typen → `415 unsupported_media_type`; syntaktisch defekte oder manipulierte Dateien erlaubter Typen → `422 invalid_media`. |
| **7** | **Größen- und Ressourcenlimits** | Harte Grenzen am HTTP-Rand und im Stream: `50 MiB` (52.428.800 Bytes) max. Dateigröße, `51 MiB` (53.477.376 Bytes) max. Multipart-Request (`http.MaxBytesReader`), Mindestgröße 1 Byte (keine leeren Dateien). Bildabmessungs- und Pixel-Limits gegen Decompression Bombs: max. **25.000 px** Breite/Höhe und max. **100.000.000 Pixel** (~100 MP) pro Bild (über Header-Prüfung ohne Volldekodierung im RAM!). Begrenzung gleichzeitiger Uploads (z. B. Semaphore mit max. 4 parallelen Spools, max. 256 MiB Temp-Spool-Budget). |
| **8** | **Sicherer Umgang mit PDFs und Bildern** | **PDFs:** Prüfung auf gültigen `%PDF-1.`/`%PDF-2.`-Header (innerhalb der ersten Bytes, kein Polyglot-Vorspann) und `%%EOF`-Abschluss sowie Basis-Strukturprüfung; serverseitig **kein** Ausführen von PDF-JavaScript, **kein** Rendering mit unsicherem C-Parser; im Frontend Rendering ausschließlich in PDF.js mit deaktiviertem Scripting (`enableScripting: false`) und strikter CSP (`object-src 'none'`). **Bilder:** Keine serverseitige Neuberechnung des Originals; bei späterer Thumbnail-Erzeugung strenge Pixel- und Speicherlimits; sensible EXIF-Metadaten (z. B. GPS-Koordinaten privater Fotos) werden im Original unverändert archiviert, aber in späteren abgeleiteten Thumbnails gestrippt. |
| **9** | **Umgang mit potenziell aktiven Dateiformaten** | Aktive oder skriptfähige Formate (**SVG**, HTML, XHTML, XML, JavaScript, Office-Makros, ausführbare Binaries, ZIP/RAR außerhalb des dedizierten GEDZIP-Importpfads) sind im Medien-Upload **strikte Verbotsliste** (`415 unsupported_media_type`). Polyglot-Dateien (z. B. HTML mit angehängtem Bildheader) fallen durch strikte Magic-Byte-Startprüfung + Strukturvalidierung durch. Auslieferung trägt stets `X-Content-Type-Options: nosniff`, `Content-Disposition: attachment`, `Cross-Origin-Resource-Policy: same-origin` und `Cache-Control: no-store`. |
| **10** | **Sichere Konfiguration & Zugangsdatenverwaltung** | S3-Zugangsdaten (`RADIX_S3_ACCESS_KEY_ID`, `RADIX_S3_SECRET_ACCESS_KEY` oder IAM-Rolle / Docker-Secret-File) werden ausschließlich über Prozess-Umgebung oder geschützte Dateien (`0600`) geladen — **niemals** in `genealogy.db`, `audit_log`, OpenAPI-Antworten, Exporten, Backups oder CLI-Argumenten (CLI-Flags für Secrets vermeiden, da sie in `ps aux` sichtbar sind!). Minimalprinzip bei S3-IAM-Policies: nur `s3:PutObject`, `s3:GetObject`, `s3:HeadObject`/`ListBucket` (auf den Bucket/Präfix begrenzt), `s3:DeleteObject`; kein `s3:PutBucketPolicy` oder Admin-Rechte. |
| **11** | **Redigierte Logs** | Strukturierte Logs (`slog`) dürfen niemals Zugangsdaten, Signatur-Header (`Authorization`, `X-Amz-Signature`), Session-Cookies, Originaldateinamen (können Personennamen enthalten!) oder Dateiinhalte protokollieren. Geloggt werden ausschließlich technische IDs (`media_id`, `journal_id`), redigierte Fehlerklassen (`ErrTransient`, `ErrNotFound`), Latenzen und Bytegrößen. |
| **12** | **Verschlüsselte Verbindungen (TLS)** | Zu entfernten S3-Endpunkten ist **`https://` mit TLS 1.2+ und gültiger Zertifikatsprüfung zwingend**. Unverschlüsseltes `http://` wird vom Konfigurations-Validator standardmäßig abgelehnt und nur nach explizitem Opt-in (`RADIX_S3_ALLOW_INSECURE_HTTP=true`) für klar lokale/interne Endpunkte (`127.0.0.1`, `localhost`, internes Docker-Compose-Netzwerk) zugelassen. Server-Side Encryption (SSE-S3 / Anbieter-Standard) wird für Cloud-Buckets empfohlen. |

---

## 2. Validierungsregeln je erlaubtem Dateityp (Etappe 4.8.3)

| MIME-Typ | Magic-Bytes & Strukturprüfung (reines Go, ohne CGO) | Zusätzliche Sicherheitsgrenzen |
| --- | --- | --- |
| `image/jpeg` | SOI `FF D8 FF`, Header-Dekodierung via `image/jpeg.DecodeConfig` | Breite/Höhe ≤ 25.000 px, Gesamtfläche ≤ 100 MP |
| `image/png` | Signatur `89 50 4E 47 0D 0A 1A 0A`, `image/png.DecodeConfig` | Breite/Höhe ≤ 25.000 px, Gesamtfläche ≤ 100 MP |
| `image/webp` | `RIFF....WEBP`, Header-Prüfung (VP8/VP8L/VP8X Dimensionen) | Breite/Höhe ≤ 25.000 px, Gesamtfläche ≤ 100 MP |
| `image/tiff` | `II*\x00` oder `MM\x00*` (Little/Big Endian IFD-Header-Prüfung) | Dimensionen aus IFD-Tags prüfen, ≤ 25.000 px / 100 MP; keine Endlos-IFD-Ketten (max. 64 IFDs) |
| `application/pdf` | Startet mit `%PDF-1.` oder `%PDF-2.` (an Offset 0; kein beliebiger Vorspann), enthält `%%EOF` im abschließenden Trailer-Fenster (letzte 1024 Bytes) und grundlegende Objekt-/XRef-Marker | Kein Ausführen/Rendern im Backend; max. 50 MiB; im Frontend PDF.js mit `enableScripting: false` |
| `text/plain` | Gültiges UTF-8 (`utf8.Valid`), kein NUL-Byte (`0x00`), keine HTML-/SVG-Signatur am Anfang (`<!doctype html`, `<html`, `<svg`, `<script` werden abgewiesen, falls `http.DetectContentType` `text/html`/`text/xml` erkennt) | Strikter Schutz gegen als `.txt` getarntes HTML/SVG |

**Bereinigung von `original_filename`:**
- Nur Basisname (`filepath.Base` nach Normalisierung von `\` zu `/`), Entfernen von Steuerzeichen (`< 0x20`, `0x7F`, bidirektionale Override-Zeichen `U+202A`–`U+202E`, `U+2066`–`U+2069`), Trimmen von Rand-Leerraum, Begrenzung auf 255 Unicode-Codepoints; Verwerfen leerer Namen oder `.`/`..` (Fallback z. B. `400 invalid_request`).
- Für den `Content-Disposition: attachment`-Header wird `mime.FormatMediaType("attachment", map[string]string{"filename": sanitizedName})` verwendet (RFC 6266 / RFC 8187 konform, verhindert Header-Injection).

---

## 3. Konkrete Sicherheits- und Laufzeitbefunde in der bestehenden Codebasis

Die Prüfung von `apps/api/internal/httpapi/local.go` und `apps/api/internal/app/app.go` zeigt zwei bestehende Einstellungen, die für Medien und PDF.js gezielt berücksichtigt werden müssen:

1. **CSP (`apps/api/internal/httpapi/local.go:174`):**
   - Aktuell: `worker-src 'none'`.
   - Erforderlich in Etappe 5 für PDF.js: Umstellung auf `worker-src 'self'` mit lokal eingebettetem Same-Origin-Worker-Bundle (`pdf.worker.mjs`). `object-src 'none'`, `frame-ancestors 'none'` und `script-src 'self'` bleiben vollständig unverändert.
2. **HTTP-Server-Timeouts (`apps/api/internal/app/app.go:70-71`):**
   - Aktuell: `ReadTimeout: 30 * time.Second`, `WriteTimeout: 45 * time.Second`.
   - Risiko: Legitime 50-MiB-Uploads oder Downloads über langsamere Self-Hosted-/Cloud-Leitungen brechen nach 30 bzw. 45 Sekunden ab.
   - Lösung für Etappe 4.8.3: Über `http.NewResponseController(w)` im Upload-/Download-Handler eine dedizierte, großzügigere Deadline (z. B. 5 Minuten) setzen, während die kurzen Timeouts für alle JSON-Routen bestehen bleiben.

---

## 4. API-Streaming vs. zeitlich begrenzte signierte URLs (Presigned URLs)

Eine zentrale Architekturentscheidung betrifft die Auslieferung von Dateien an den Browser.

| Kriterium | Option A: Streaming über Go-API (`/api/v1/trees/{treeId}/media/{mediaId}/content`) | Option B: Zeitlich begrenzte signierte URLs (S3 Presigned URLs) |
| --- | --- | --- |
| **Einheitlichkeit über alle 3 Betriebsarten** | **100 % identisch** (Desktop lokal, Self-Hosted, Cloud nutzen denselben Endpunkt und denselben Client-Code) | Bricht Einheitlichkeit: Lokales Dateisystem braucht einen komplett anderen Auslieferungspfad als S3 |
| **Zugriffskontrolle & Widerruf** | **Sofort wirksam bei jedem Request** (einschließlich jedes einzelnen PDF.js-Range-Requests!): Sitzung, Projektrolle und Löschung werden jedes Mal neu geprüft | Einmal ausgestellte URL bleibt bis TTL-Ablauf gültig — auch nach Logout, Rollenentzug oder Medienlöschung |
| **Datenschutz (lebende Personen)** | Keine sensiblen URLs mit Tokens in Browser-History, Referrer, Proxy-Logs oder Zwischenablage; `Cache-Control: no-store` strikt durchsetzbar | Signierte URLs sind Bearer-Tokens: versehentliches Kopieren („Bildadresse kopieren“) gibt Zugriff auf private Dokumente Dritter |
| **Netzwerktopologie & Firewall** | S3-Dienst (z. B. SeaweedFS im Docker-Netz) bleibt **vollständig intern und unsichtbar**; Client spricht nur mit einer einzigen Origin | S3-Endpunkt muss direkt vom Browser des Nutzers erreichbar sein (zusätzliches TLS-Zertifikat, öffentliche Domain, komplexe CORS-Konfiguration für `Range`/`Content-Range`) |
| **Same-Origin, Cookies & CSP** | Keine CORS-Ausnahmen nötig; `default-src 'self'` und `SameSite=Strict`-Cookie funktionieren nahtlos | Erfordert Cross-Origin-CORS-Regeln auf dem Bucket und Aufweichung von `connect-src`/`img-src` in der CSP |
| **HTTP-Range-Requests (PDF.js)** | Go-Handler übersetzt `Range` 1:1 auf `BlobStore.OpenRange` (`LocalFS` Seek oder S3 `GetObject(Range)`) mit konstantem ~32–64 KiB Streaming-Puffer | Direkt von S3 bedient, aber nur mit exponierten CORS-Headern (`Access-Control-Expose-Headers: Accept-Ranges, Content-Range, Content-Length`) |
| **Serverlast bei 1–10 Nutzern** | **Vernachlässigbar.** Ein einzelner Go-Prozess streamt hunderte MB/s mit wenigen KiB Heap pro Verbindung; bei 1–10 Nutzern entsteht keinerlei Engpass | Spart minimalen Go-Proxy-Durchsatz — erst relevant ab hunderten gleichzeitigen Nutzern oder Video-Streaming |

### Verbindliche Entscheidung

**Streaming über die eigene Go-API ist der bevorzugte und verbindliche Ansatz für MVP, Self-Hosted und Cloud-Betrieb.**

- Es gibt im Zielbereich von Radix (1–10 Nutzer, Dokumente bis 50 MiB, PDF-Range-Streaming) **keinen** technischen Grund, der die Sicherheits-, Datenschutz-, CORS- und Topologie-Nachteile signierter URLs rechtfertigen würde.
- Sollte Radix weit nach dem MVP jemals für sehr große Nutzergruppen skaliert werden, lässt sich eine optionale Redirect-/Presigned-Erweiterung später ohne Änderung der Medien-IDs ergänzen — sie gehört jedoch ausdrücklich nicht in die Architektur von Etappe 4.8 oder Etappe 5.

---

## 5. Datenschutz bei lebenden Personen, Audit und Projektlöschung

1. **Keine stillschweigende Offenlegung in Caches:** Jede Antwort auf `/api/v1/trees/{treeId}/media*` trägt `Cache-Control: no-store` und `Cross-Origin-Resource-Policy: same-origin` (Browser-Shared-Caches und Fremd-Origins erhalten keinen Zugriff).
2. **Datensparsames Audit:** `audit_log` speichert bei Medienoperationen ausschließlich stabile IDs (`media_id`, Ziel-IDs), Dateigröße, MIME-Typ und Aktion — **niemals** Dateiinhalte, Transkriptionstexte oder sensible Originaldateinamen, soweit diese nicht für die minimale Nachvollziehbarkeit nötig sind.
3. **Vollständige Entfernung bei Projektlöschung:** Bei bestätigter Projektlöschung (`DELETE /trees/{treeId}`) entfernt SQLite alle `media`- und `media_links`-Metadaten per `CASCADE`, und das Dateijournal (`op='delete_prefix'`) löscht sämtliche Objekte unter `media/<project-id>/` (sowie künftig `originals/` und `derived/`) aus dem aktiven `BlobStore` (Local FS oder S3).
4. **Konservative Export-Grenze:** In datenschutzreduzierten GEDCOM-/GEDZIP-Exporten (Etappe 6) bleiben Medien lebender oder unklarer Personen standardmäßig ausgeschlossen ([gedcom/architecture.md](gedcom/architecture.md#export-profile-und-datenschutz)).
