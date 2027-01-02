# Technische Übergabedokumentation · Medien- & Storage-API für Etappe 5 (Frontend-Anbindung)

**Stand:** 2. Januar 2027 (Abnahme Etappe 4.8.5) · **Vertragsbasis:** [OpenAPI 1.1.0](../openapi/openapi.yaml) · **Schema:** SQLite Schema 7 · **Backend-Stand:** 91 produktive REST-Operationen unter `/api/v1` (identisch für `LocalFSAdapter` und `S3Adapter`).

Die bestehende Mock-Oberfläche (eingefrorener Prototyp-Vertrag `0.4.1`, MSW) bleibt in Etappe 4.8 unverändert. Dieses Dokument fasst den verbindlichen, am CGO-freien Release-Binary verifizierten Medienvertrag für die schrittweise Frontend-Integration in Etappe 5 zusammen.

---

## 1. Upload- und Download-Vertrag

### 1.1 Upload (`POST /api/v1/trees/{treeId}/media`)

- **Authentifizierung & Schutz:** Same-Origin-Cookie `radix_session`, gültiger `Origin`-Header (`http://<host>` bzw. Produktions-Origin), `Sec-Fetch-Site: same-origin`, Mindestrolle `editor`.
- **Pflicht-Header:**
  - `Content-Type: multipart/form-data; boundary=...` (exakt ein `Content-Type`-Header, kein `Content-Encoding`)
  - `If-Project-Revision: <integer>` (aktuelle Projekt-Revision)
  - `Operation-Id: <UUIDv7>` (pro Upload-Absicht erzeugen und bei Retries desselben Uploads stabil wiederverwenden)
- **Multipart-Felder:**
  - `file` *(Pflicht, genau einmal)*: Binärdatei inkl. `filename="..."` (wird serverseitig bereinigt; niemals als Pfad verwendet)
  - `title` *(optional, max. 120 Codepoints, sichtbare Zeichen erforderlich)*
  - `rightsNote` *(optional, max. 4.000 Codepoints, sichtbare Zeichen erforderlich)*
  - Unbekannte oder doppelte Felder werden mit `400 invalid_request` abgewiesen.
- **Zulässige Dateiformate (serverseitig inhaltsgeprüft — Client-MIME ist nur ein unvertrauenswürdiger Hinweis):**
  - `image/jpeg`, `image/png`, `image/webp`, `image/tiff`, `application/pdf`, `text/plain` (UTF-8 ohne NUL/HTML/SVG/XML).
  - Aktive Formate (SVG, HTML, XML, Skripte, ZIP/Office, Binaries, Polyglots) → `415 unsupported_media_type`.
  - Beschädigte oder die Bildgrenzen überschreitende Dateien erlaubter Formate → `422 invalid_media`.
- **Vorabprüfung (Phase 0):** Berechtigung (`403`/`404`), `Operation-Id`-Kollision (`409`) und veraltete Revision (`412`, sofern `Operation-Id` noch unbenutzt) werden **vor** dem Spoolen und Parsen der Datei geprüft.
- **Antwort (`201 Created`):**
  - Header: `Location: /api/v1/trees/{treeId}/media/{mediaId}`, `Project-Revision: <n+1>`, `Cache-Control: no-store`.
  - Body: `WriteReceipt` (`revision`, `auditId`, `created: [{kind: "media", id: "<mediaId>"}]`, `affected`).
- **Idempotentes Replay:** Erneutes Senden mit derselben `Operation-Id`, ursprünglicher `If-Project-Revision` und identischem Inhalt (gleiche SHA-256) + identischen Metadaten liefert die exakte gespeicherte `201`-Quittung (auch über verschiedene Multipart-Boundaries und nach Server-Neustarts hinweg). Abweichender Inhalt oder Metadaten unter derselben `Operation-Id` → `409 operation_id_reused`.
- **Upload-Fortschritt im Browser:** `fetch()` unterstützt keinen portablen Upload-Fortschritt; für den Fortschrittsbalken in Etappe 5 gezielt `XMLHttpRequest` (`xhr.upload.onprogress`, `withCredentials: true`, Same-Origin-URL, `AbortController`-Abbruch) verwenden. Bei Netzwerkfehler oder `412 revision_conflict` Dateiauswahl und Formulareingaben im UI erhalten.

### 1.2 Download & Metadaten-Abruf (`GET` & `HEAD /api/v1/trees/{treeId}/media/{mediaId}/content`)

- **Authentifizierung & Schutz:** Same-Origin-Cookie `radix_session`, Mindestrolle `viewer`, strikte Projektisolation (fremdes Projekt oder Nichtmitglied → `404 not_found`; fehlende Sitzung → `401 session_required`).
- **Verbindliche Antwort-Header (sowohl `200`, `206` als auch `HEAD`):**
  - `Content-Type: <validierter MIME-Type aus SQLite>`
  - `Content-Disposition: attachment; filename="..."` (RFC-6266/8187-bereinigt — verhindert Inline-Ausführung bei direkter Navigation, stört weder `fetch()` noch PDF.js noch Same-Origin-`<img>`!)
  - `Accept-Ranges: bytes`
  - `Content-Length: <exakte Byteanzahl des ausgelieferten Körpers>`
  - `X-Content-Type-Options: nosniff`
  - `Cache-Control: no-store`
  - `Cross-Origin-Resource-Policy: same-origin`
  - `Project-Revision: <aktuelle Revision>`
- **Unveränderlichkeit:** Ausgeliefert werden stets die bitgenauen Originalbytes (`storage_path = media/<project-id>/<media-id>`), unabhängig davon, ob das Backend `local` oder `s3` verwendet.

---

## 2. Medienlisten und Metadaten

- **Projektliste (`GET /api/v1/trees/{treeId}/media`):**
  - Query-Parameter: `limit` (1–100, Standard 30), `cursor`, sowie optional gepaart `targetKind` (`person | family | event | source | citation`) und `targetId` (UUIDv7; Personen-Alt-IDs werden beim Lesen auf die kanonische Person aufgelöst).
  - Liefert ausschließlich `state IN ('available', 'missing')` (niemals interne `pending`-/`writing`-Zustände), aufsteigend nach UUIDv7.
- **Einzelansicht (`GET /api/v1/trees/{treeId}/media/{mediaId}`):** Liefert `{ media: MediaSummary, linkCount: number }`.
- **Metadaten-Felder auf `MediaSummary` (read-only außer `title`/`rightsNote` via `PUT /media/{mediaId}`):**
  - Pflicht: `id`, `originalFilename`, `mimeType`, `state` (`available | missing`), `createdAt` (UTC ISO-8601 mit genau 3 Nachkommastellen `.000Z`).
  - Optional (werden ausgelassen, wenn nicht verlässlich ermittelbar — **niemals** geschätzt oder erfunden!):
    - `byteSize` (in Bytes)
    - `checksumSha256` (64 Kleinbuchstaben-Hex)
    - `title`, `rightsNote`
    - `origin` (`upload | gedcom_import | replacement | migration`)
    - `width`, `height` (bei validierten Bildern; fehlen bei PDF/Text → nützlich für CLS-freie Platzhalter)
    - `pageCount` (bei klassischen unkomprimierten PDFs; fehlt bei verschlüsselten/komprimierten Objektstream-PDFs → PDF.js ermittelt nach Öffnen die exakte Seitenzahl)
    - `supersedesMediaId` (Datenmodellgrundlage S-02; die produktive Austausch-API `A-05` ist bewusst zurückgestellt).
- **Metadaten-Änderung (`PUT /api/v1/trees/{treeId}/media/{mediaId}`):** Ersetzt ausschließlich `title` und `rightsNote` (Originaldatei, Dateiname, MIME-Typ, Größe und SHA-256 bleiben unverändert).
- **Löschung (`DELETE /api/v1/trees/{treeId}/media/{mediaId}`):** Nur zulässig, wenn keine Verknüpfungen (`media_links`), externe IDs (`external_identifiers`) oder Nachfolgemedien (`supersedes_media_id`) bestehen; andernfalls `409 delete_blocked` mit typisierten `blockers`.

---

## 3. PDF-Range-Unterstützung

Der Endpunkt `GET /api/v1/trees/{treeId}/media/{mediaId}/content` (plus `HEAD`) bedient PDF.js-Chunk-Laden vollständig sowohl auf `LocalFSAdapter` als auch auf `S3Adapter`:

| Request-Fall | HTTP-Status | Antwort-Header & Semantik |
| --- | :---: | --- |
| `HEAD .../content` | `200 OK` | `Accept-Ranges: bytes`, `Content-Length: <total>`, leerer Body |
| `GET .../content` ohne `Range` | `200 OK` | Vollständige Originaldatei, `Accept-Ranges: bytes`, `Content-Length: <total>` |
| Geschlossener Bereich (`Range: bytes=0-65535`) | `206 Partial Content` | `Content-Range: bytes 0-65535/<total>`, `Content-Length: 65536` (oberes Ende wird nach RFC 9110 an `<total>-1` geklemmt) |
| Offener Bereich (`Range: bytes=65536-`) | `206 Partial Content` | `Content-Range: bytes 65536-<total-1>/<total>`, `Content-Length: <total-65536>` |
| Suffix-Bereich (`Range: bytes=-1024`) | `206 Partial Content` | Letzte `min(1024, total)` Bytes mit exakt berechnetem `Content-Range` |
| Multi-Range (`Range: bytes=0-10, 20-30`) | `200 OK` | Vollständige Repräsentation nach RFC 9110 §14.2 (kein `multipart/byteranges`, Schutz vor Range-Amplification) |
| Ungültiger / nicht erfüllbarer / doppelter `Range`-Header (`bytes=<total>-`, `bytes=50-10`, `bytes=-0`, `items=0-5`) | `416 Range Not Satisfiable` | `Content-Range: bytes */<total>`, RFC-9457-Problem `code: "range_not_satisfiable"` |

---

## 4. Digitale PDF-Seitenbereiche vs. historische Fundstellen

- **Strikte fachliche Trennung:**
  - `citations.locator` enthält die **historische** Fundstellenangabe (z. B. *„Band III, Fol. 42v, Eintrag Nr. 14“*).
  - `media_links.pageStart` und `media_links.pageEnd` (1-basierte Ganzzahlen, `1 <= pageStart <= pageEnd <= 1_000_000`) enthalten die **digitale PDF-Seitenreferenz** (z. B. PDF-Seiten `97–98` inkl. Deckblatt/Vorspann).
  - Das Frontend zeigt beide Angaben **getrennt** an (z. B. *„Fundstelle: Fol. 42v, Nr. 14 · PDF-Seiten 97–98“*) und springt beim Öffnen aus einer Fundstelle direkt auf `pageStart`.
- **Serverseitige Regeln bei `PUT /api/v1/trees/{treeId}/media/{mediaId}/links/{targetKind}/{targetId}`:**
  - `pageStart`/`pageEnd` sind ausschließlich für `mimeType === "application/pdf"` an den Zieltypen `citation`, `source` und `event` zulässig (`422 validation_failed` bei Bildern/Text oder bei `person`/`family`).
  - `pageEnd` ohne `pageStart` oder `pageEnd < pageStart` → `422 validation_failed`.
  - Ist `media.pageCount` serverseitig bekannt, werden Werte `> pageCount` mit `422 validation_failed` abgewiesen. Ist `pageCount` unbekannt (`undefined`), akzeptiert der Server `pageStart >= 1` und überlässt PDF.js die Laufzeit-Validierung beim Sprung.

---

## 5. Ressourcenlimits

| Grenze | Wert | Verhalten bei Überschreitung |
| --- | --- | --- |
| Maximale Einzeldateigröße | **50 MiB** (`52.428.800` Bytes) | `413 payload_too_large` |
| Maximale Multipart-Request-Größe | **51 MiB** (`53.477.376` Bytes) | `413 payload_too_large` |
| Mindestgröße | **1 Byte** (keine 0-Byte-Dateien) | `422 invalid_media` |
| Bildabmessungen / Pixel-Limit | max. **25.000 px** je Achse, max. **100 MP** (`100.000.000` px) | `422 invalid_media` |
| Upload-Spool-Parallelität & Budget | max. **4** parallele Uploads, **256 MiB** Gesamt-Spool | `503 temporarily_unavailable` (`Retry-After: 1`) |
| Streaming-Timeout (Upload & Download) | **5 Minuten** (`http.ResponseController` Read- & Write-Deadline) | `503 temporarily_unavailable` / Client-Abbruch |
| JSON-Request-Limit (Metadaten/Links) | **512 KiB** | `413 payload_too_large` |
| Dateiname / Titel / Rechtehinweis / Segment | `originalFilename` ≤ 255, `title` ≤ 120, `rightsNote` ≤ 4000, `segment` ≤ 120 Codepoints | `400 invalid_request` / `422 validation_failed` |

Das Frontend darf clientseitige Vorprüfungen (z. B. 50-MiB-Hinweis vor dem Hochladen) als UX-Hilfe anbieten, muss aber stets die serverseitige RFC-9457-Antwort als autoritativ behandeln.

---

## 6. Fehlermeldungen (RFC 9457 `application/problem+json`)

| HTTP | `code` | Ursache | Empfohlene UI-Reaktion in Etappe 5 |
| :---: | --- | --- | --- |
| `400` | `invalid_request` / `invalid_cursor` | Fehlerhafter Multipart, ungültiger Dateiname, unerlaubtes `segment` bei Nicht-`citation` | Inline-Hinweis; ungültigen Listen-Cursor zurücksetzen |
| `401` | `session_required` | Sitzung abgelaufen/fehlt | Projekt-Cache leeren, erneuten lokalen Start/Login anfordern |
| `403` | `permission_denied` / `origin_denied` | `viewer`-Rolle bei Schreibaktion oder ungültiger Origin | Schreibaktionen für `viewer` ausblenden/deaktivieren, klare Meldung |
| `404` | `not_found` | Medium, Ziel oder Projekt nicht vorhanden oder kein Zugriff | Neutraler „Nicht gefunden“-Zustand (keine Existenzannahmen) |
| `409` | `delete_blocked` | Medium noch verknüpft (`blockers[]` nennt Zieltyp & IDs, max. 50) | Verknüpfungen auflisten und zuerst das Lösen der Links anbieten |
| `409` | `media_unavailable` | Metadaten in SQLite vorhanden, aber Datei fehlt im Speicher oder `state='missing'` | Fehlzustand mit Text + Icon („Originaldatei im Speicher nicht verfügbar“) anzeigen, Metadaten/Belege sichtbar halten |
| `409` | `operation_id_reused` | Dieselbe `Operation-Id` für abweichenden Inhalt/Metadaten wiederverwendet | Neue `Operation-Id` nur für geänderte Benutzerabsicht erzeugen |
| `409` | `person_merged` | Schreibender Link auf eine zusammengeführte Personen-Alt-ID | Ziel auf kanonische Person aktualisieren |
| `412` | `revision_conflict` | `If-Project-Revision` veraltet (`currentRevision` in Antwort) | Formulardaten/Dateiauswahl bewahren, Projektstand aktualisieren, bestätigten Retry ermöglichen |
| `413` | `payload_too_large` | Datei > 50 MiB oder Request > 51 MiB | Verständlicher Größenhinweis (max. 50 MiB) |
| `415` | `unsupported_media_type` | Nicht unterstütztes/aktives Dateiformat (z. B. SVG, HTML, ZIP, GIF) | Liste der 6 unterstützten Formate nennen |
| `416` | `range_not_satisfiable` | Ungültiger/außerhalb liegender Bytebereich (`Content-Range: bytes */<total>`) | Vollabruf oder korrigierten Range anfordern |
| `422` | `invalid_media` | Korrupte Datei erlaubten Typs oder > 25.000 px / 100 MP | Hinweis „Datei ist beschädigt oder überschreitet das Bildformatlimit“ |
| `422` | `validation_failed` | Ungültiger Seitenbereich, `isPrimary` auf Nicht-Bild/Nicht-Person, leerer Titel | Feldnahe Inline-Validierung |
| `503` | `temporarily_unavailable` | Upload-Spool ausgelastet, SQLite busy oder S3 vorübergehend/wegen fehlender Berechtigung nicht erreichbar (`Retry-After: 1`) | Wiederholungs-Button anbieten (gleiche `Operation-Id` beim Upload-Retry) |

---

## 7. Quellen-, Fundstellen- und Entitätsverknüpfungen

- **Endpunkte:**
  - `GET /api/v1/trees/{treeId}/media/{mediaId}/links` (paginiert nach `(targetKind, targetId, segment)`)
  - `PUT /api/v1/trees/{treeId}/media/{mediaId}/links/{targetKind}/{targetId}[?segment=...]` (idempotentes Upsert von `label`, `pageStart`, `pageEnd`, `isPrimary`)
  - `DELETE /api/v1/trees/{treeId}/media/{mediaId}/links/{targetKind}/{targetId}[?segment=...]`
- **5 erlaubte Zieltypen (`MediaTargetKind`):** `person`, `family`, `event`, `source`, `citation`.
- **Wiederverwendung ohne Dateikopie:** Ein mehrseitiges Kirchenbuch-PDF (`mediaId`) wird **einmal** hochgeladen und per `PUT .../links/...` mit der Quelle (`source`), beliebig vielen Fundstellen (`citation`, optional mit eigenem `?segment=...` und eigenem `pageStart`/`pageEnd`) sowie Ereignissen (`event`) verknüpft.
- **Abgeleitete Zähler und Cache-Invalidierung:** Nach `setMediaLink` / `removeMediaLink` aktualisiert das Backend sofort `MediaDetail.linkCount`, `SourceDetail.mediaCount`, `Citation.mediaCount` und bei `person` ggf. `PersonSummary.portraitMediaId`. Das Frontend invalidiert anhand `WriteReceipt.affected` die betroffenen Query-Keys (`media`, `source`, `citation`, `person`, `family`, `event`).

---

## 8. Personenporträts

- **Auflösung im Backend (`ResolvePersonPortrait` / `PersonPortraitPage`):**
  1. Ist ein verfügbares Bildmedium (`image/jpeg`, `image/png`, `image/webp`, `image/tiff`, `state='available'`) an der Person mit `isPrimary: true` markiert, wird dieses als `PersonSummary.portraitMediaId` geliefert.
  2. Andernfalls fällt Radix deterministisch auf das erste verfügbare Bildmedium der Person nach UUIDv7 aufsteigend zurück.
  3. PDFs und `text/plain` werden niemals als Porträt gewählt; `isPrimary: true` auf Nicht-Bildern oder `state='missing'` liefert `422` bzw. `409 media_unavailable`.
- **Atomare Porträtwahl:** Ein `PUT /media/{mediaId}/links/person/{personId}` mit `{"isPrimary": true}` entfernt in derselben Transaktion ein früheres `isPrimary = 1` derselben Person (zusätzlich per SQLite-Unique-Index `media_links_one_primary_portrait` garantiert).
- **Darstellung in `PersonAvatar` / `PersonProfileHeader`:**
  - Ist `portraitMediaId` gesetzt und das Bild lädt erfolgreich über `/api/v1/trees/{treeId}/media/{portraitMediaId}/content`, wird das Porträt angezeigt (Same-Origin-`<img>` sendet das `SameSite=Strict`-Cookie automatisch mit und ignoriert `Content-Disposition: attachment`).
  - Bei `portraitMediaId === undefined` oder fehlgeschlagenem Laden (`409 media_unavailable` / TIFF im Browser ohne nativen Codec) zeigt `PersonAvatar` den neutralen Initialen-Fallback aus [style.md](../style.md#8-bildsprache-und-demo-daten) — niemals ein generiertes Ersatzgesicht.

---

## 9. Verhalten fehlender Medien

- Wird eine Datei extern aus `<data-dir>/blobs` oder dem S3-Bucket entfernt oder trägt sie `media.state = 'missing'`:
  - **Kein stiller Datenverlust:** Der SQLite-Metadatensatz, alle `media_links`, Quellen, Fundstellen, Transkriptionen und Belege bleiben vollständig erhalten.
  - `GET /media` und `GET /media/{mediaId}` liefern den Eintrag weiter aus (mit `state: "missing"` sobald markiert, oder `state: "available"` bis zu einem Prüflauf).
  - `GET`/`HEAD /media/{mediaId}/content` antworten deterministisch mit **`409 media_unavailable`** (`application/problem+json`).
  - Das Frontend zeigt im `SourceViewer`, in der Mediengalerie und am betroffenen Link einen ruhigen, barrierefreien Fehlerzustand (Text + Icon, nicht nur Farbe) mit Originaldateiname, SHA-256-Hinweis und Metadaten, während Transkription und Belege weiterhin lesbar bleiben.

---

## 10. Anforderungen für PDF.js (Etappe 5)

1. **Lokale Offline-Bündelung (kein CDN):** `pdfjs-dist` samt `pdf.worker.mjs`, Standard-CMaps und benötigten Assets lokal über Vite bündeln und in `apps/api/internal/webassets/dist/` einbetten (Desktop bleibt 100 % offline).
2. **Gezielte CSP-Anpassung erst in Etappe 5 ([apps/api/internal/httpapi/local.go](../apps/api/internal/httpapi/local.go)):**
   - Aktuell gilt `worker-src 'none'`.
   - Sobald PDF.js eingebunden wird, gezielt auf **`worker-src 'self'`** umstellen (für den lokal gebündelten Same-Origin-Worker). `script-src 'self'`, `object-src 'none'`, `frame-ancestors 'none'` und `base-uri 'none'` bleiben unverändert strikt.
   - Falls der Bildbetrachter `URL.createObjectURL(blob)` verwendet, ist für `<img>` entweder direktes Same-Origin-`src="/api/v1/..."` (bevorzugt, keine CSP-Änderung nötig) oder gezielt `img-src 'self' data: blob:` vorzusehen.
3. **Sichere PDF.js-Konfiguration:**
   - `url: "/api/v1/trees/" + treeId + "/media/" + mediaId + "/content"`
   - `withCredentials: true`
   - `disableAutoFetch: true` und `disableStream: false` (nutzt `Accept-Ranges: bytes` + `206 Partial Content` mit Standard-Chunkgröße 64 KiB, sodass 50-MiB-Kirchenbücher sofort ab `pageStart` öffnen)
   - **`enableScripting: false`** (keine Ausführung von PDF-JavaScript!)
   - **`isEvalSupported: false`** (kompatibel zu strikter CSP ohne `'unsafe-eval'`).
4. **Navigation:** Beim Öffnen eines Links mit `pageStart` direkt auf `pageStart` springen; optionalen Bereich `pageStart..pageEnd` in der Viewer-Toolbar als Bereichsmarkierung anzeigen; Rotation (90°-Schritte) und Zoom bleiben reine Ansichts-Zustände und verändern das Original niemals.

---

## 11. Abgrenzung: Originaldatei, Vorschau und Transkription

| Ebene | Speicherort & API | Lebenszyklus & Regel |
| --- | --- | --- |
| **Unveränderliche Originaldatei** | `media` in SQLite + `BlobStore` unter `media/<project-id>/<media-id>`; API `/media/{mediaId}/content` | **Source of Truth des Archivstücks.** Bitgenau aufbewahrt, durch SHA-256 gesichert, niemals still neu kodiert, beschnitten oder überschrieben; Pflichtbestandteil jedes nativen Backups. |
| **Abgeleitete Vorschauen / Thumbnails / OCR (später, Post-4.8)** | Reservierter Namensraum `derived/<project-id>/<media-id>/<variant>` (noch **kein** Endpunkt und keine Tabelle in 4.8) | **Regenerierbarer Cache.** Darf komprimiert/EXIF-bereinigt sein; wird bei Bedarf später über eigenen Endpunkt (z. B. `/thumbnail`) ergänzt. In Etappe 5 starten kleine Galerien mit lazy-loaded Originalbildern und explizitem Hinweis bei TIFF. |
| **Transkription** | Eigene Entität `transcriptions` an `citations` (`/citations/{citationId}/transcriptions`), verknüpft mit Aussagen über `evidence` | **Fachliche Textfassung einer Fundstelle.** Unabhängig vom Binärdateiformat; mehrere Fassungen/Übersetzungen pro Fundstelle möglich; bleibt lesbar, selbst wenn eine Mediendatei `missing` ist. Im `SourceViewer` nebeneinander mit der Originaldatei darzustellen. |
