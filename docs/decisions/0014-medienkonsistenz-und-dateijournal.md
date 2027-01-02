# ADR 0014 · Medienkonsistenz, Zwei-Stufen-Freigabe und Dateijournal

**Status** · **Verbindlich freigegeben am 2. Januar 2027** (Freigabe Etappe 4.8.1; Umsetzung in Etappe 4.8.3). Konkretisiert und ersetzt den rein lokal-dateisystembezogenen Dateijournal-Entwurf aus [ADR 0011](0011-gedcom-import-und-medien.md), [ADR 0012](0012-sicherheit-und-lokale-sitzung.md) und [gedcom-decisions.md](../audit/gedcom-decisions.md#3-dateijournal-für-konsistente-medienoperationen) für die gemeinsame Nutzung mit lokalem Dateisystem **und** S3-kompatiblem Object Storage.

**Kontext** · Weder SQLite + lokales Dateisystem noch SQLite + externer S3-Object-Storage bilden eine gemeinsame atomare Transaktion. Gleichzeitig arbeitet Radix mit einem serialisierten SQLite-Single-Writer (`MaxOpenConns=1`, `BEGIN IMMEDIATE`). Lange Dateiübertragungen (bis 50 MiB, bei S3 über das Netzwerk) dürfen die SQLite-Schreibtransaktion niemals blockieren. Zudem müssen `If-Project-Revision`, `Operation-Id`-Replay, Projektlöschungen, konsistente Backups (Delete-Lease) sowie Prozessabbrüche und unklare Netzwerk-Timeouts deterministisch und idempotent behandelt werden.

---

## 1. Grundentscheidung: Zwei-Stufen-Freigabe ohne lange DB-Locks

1. **SQLite ist die einzige fachliche Wahrheit (Source of Truth) für Sichtbarkeit:** Ein Medium ist für Clients **ausschließlich dann sichtbar**, wenn seine Zeile in `media` mit `state = 'available'` (oder später nach festgestelltem Datenverlust `state = 'missing'`) in der finalen SQLite-Schreibtransaktion zusammen mit Projekt-Revision und Audit committet wurde.
2. **Kein sichtbares `media.state = 'pending'` für Clients:** Während Upload, Validierung und Blob-Übertragung entsteht **keine** Zeile in `media` (und damit kein Blockieren von Projekt-Revisionen und kein „Geister-Medium“ in Listen oder `ResolvePersonPortrait`). Der vorläufige Zustand lebt ausschließlich in der internen Betriebstabelle `file_journal`. *(Bestehender `CHECK (state IN ('pending', 'available', 'missing'))` auf `media` bleibt rückwärtskompatibel; produktive Abfragen filtern ohnehin nur `available`/`missing`.)*
3. **Kein Storage-übergreifendes `Rename`:** Validierung, MIME-Erkennung, Strukturprüfung (Bild/PDF) und SHA-256-Berechnung erfolgen immer vorab im privaten lokalen Temp-Spool der Go-Instanz (`<data-dir>/tmp/uploads/`). Danach wird das validierte Objekt über `BlobStore.Put` **einmalig** unter dem finalen, unveränderlichen Schlüssel (`media/<project-id>/<media-id>`) gespeichert.
4. **Späte Revisionsprüfung im finalen Commit:** `If-Project-Revision` wird vorab optimistisch geprüft (Fail-Fast vor teurem S3-Upload), aber **verbindlich** erst in der kurzen finalen `WithProjectWrite`-Transaktion durchgesetzt.

---

## 2. Zustandsmodell des überarbeiteten `file_journal`

### Vorgeschlagenes Schema (additive Migration in Etappe 4.8.3)

```sql
CREATE TABLE file_journal (
    id TEXT PRIMARY KEY NOT NULL, -- UUIDv7
    project_id TEXT NOT NULL,     -- bewusst KEIN ON DELETE CASCADE, damit Löschaufträge nach DELETE FROM projects erhalten bleiben
    op TEXT NOT NULL CHECK (op IN ('publish', 'delete_object', 'delete_prefix')),
    scope TEXT NOT NULL CHECK (scope IN ('media', 'original', 'derived', 'exchange_artifact')),
    object_key TEXT NOT NULL CHECK (
        object_key LIKE 'media/%'
        OR object_key LIKE 'originals/%'
        OR object_key LIKE 'derived/%'
    ),
    media_id TEXT,                -- optional für Zuordnung/Diagnose (kein FK mit CASCADE)
    operation_id TEXT,            -- optional für Upload-Korrelation
    expected_sha256 TEXT,
    expected_bytes INTEGER CHECK (expected_bytes IS NULL OR expected_bytes >= 0),
    state TEXT NOT NULL CHECK (state IN (
        'writing',          -- publish: Reservierung vor BlobStore.Put; Objekt existiert evtl. bereits im Storage
        'committed',        -- publish: finaler SQLite-Commit abgeschlossen (Übergang -> done)
        'cleanup_pending',  -- publish abgebrochen/fehlgeschlagen: evtl. geschriebenes unreferenziertes Objekt entfernen
        'delete_pending',   -- delete_object/delete_prefix: DB-Delete committet, physische Löschung im Storage ausstehend
        'done'              -- abgeschlossen, nach Aufbewahrungsfrist (z. B. 7 Tage) löschbar
    )),
    attempts INTEGER NOT NULL DEFAULT 0 CHECK (attempts >= 0),
    last_error TEXT,              -- kurzer redigierter Fehlercode, niemals Secrets/Pfade
    lease_until INTEGER,          -- Unix-ms für abgestürzte Worker / Retry-Backoff
    created_at INTEGER NOT NULL,
    updated_at INTEGER NOT NULL
) STRICT;

CREATE INDEX file_journal_pending ON file_journal (state, lease_until, created_at)
    WHERE state IN ('writing', 'cleanup_pending', 'delete_pending');

CREATE INDEX file_journal_by_key ON file_journal (object_key, state);
```

### Zustandsübergänge

```mermaid
stateDiagram-v2
    [*] --> writing : Publish-Reservierung (Tx 1)
    writing --> done : Finaler Fach-Commit (Tx 2)\nmedia='available' + Revision + Audit
    writing --> cleanup_pending : Fehler bei Put / 412 / Timeout /\nRecovery ohne media-Zeile
    cleanup_pending --> done : Idempotentes BlobStore.Delete\n(nach Prüfung: kein media-Eintrag!)

    [*] --> delete_pending : Fach-Delete in DB-Tx committet\n(DELETE media oder DELETE project)
    delete_pending --> done : Idempotentes BlobStore.Delete /\nListPrefix+Delete (ohne Backup-Lease)
```

---

## 3. Vollständige Abläufe und Fehler-/Crash-Matrix

### 3.1 Upload- und Veröffentlichungsablauf (`POST /trees/{treeId}/media`)

1. **Phase 0 – Vorabprüfung & lokaler Spool (ohne DB-Schreiblock):**
   - Kurzer Read-Snapshot (`WithProjectRead`): prüft Akteur, Editor-Rolle, aktuelle `Project-Revision` (Fail-Fast bei offensichtlichem 412) und `Operation-Id`-Vorabcheck (falls bereits erfolgreich committet → sofortige Replay-Antwort ohne erneutes Speichern, sobald Request-Digest inkl. SHA-256 übereinstimmt!).
   - Multipart-Stream begrenzt durch `http.MaxBytesReader` (51 MiB) lesen, Datei-Teil in temporäre Datei unter `<data-dir>/tmp/uploads/<temp-id>` streamen (max. 50 MiB), dabei on-the-fly `byte_size` und `SHA-256` berechnen.
   - Inhaltsvalidierung auf dem Temp-Spool: Magic-Bytes, erlaubte 6 MIME-Typen, Strukturprüfung (JPEG/PNG/WebP/TIFF-Header & Pixel-Dimensionen, PDF-Header/Trailer-Sanity, UTF-8-Plaintext), Bereinigung des Originaldateinamens.
   - Bei Validierungsfehler (`413`, `415`, `422 invalid_media`): Temp-Datei sofort löschen, keinerlei DB- oder Storage-Zustandsänderung.
   - Jetzt ist der vollständige kanonische `Operation-Id`-Request-Digest (inkl. `SHA-256`, Metadaten, `If-Project-Revision`) bekannt!
2. **Phase 1 – Kurze DB-Transaktion 1 (Replay-Prüfung & Journal-Reservierung):**
   - Prüft erneut `Operation-Id` gegen `audit_log` (inkl. komplettem Digest mit `SHA-256`). Existiert ein identischer Commit → Temp-Datei löschen und gespeicherte `201`-Quittung zurückgeben; abweichender Digest → `409 operation_id_reused`!
   - Erzeugt neue `media_id` (UUIDv7) und `object_key = "media/" + projectID + "/" + mediaID`.
   - Schreibt `file_journal(op='publish', state='writing', object_key=..., expected_sha256=..., expected_bytes=..., lease_until=now+5min)` und committet sofort (Dauer < 1 ms).
3. **Phase 2 – Streaming-Upload in den `BlobStore` (ohne DB-Transaktion):**
   - `blobStore.Put(ctx, objectKey, tempFile, PutOptions{Size, ContentType, SHA256, IfNotExists: true})`.
   - Temp-Datei nach Abschluss (oder Fehler) im `defer` zuverlässig entfernen.
   - Bei Fehler/Timeout/Kontextabbruch: Journal in kurzer DB-Tx auf `cleanup_pending` setzen (schlägt selbst das fehl, erkennt Recovery nach Ablauf von `lease_until` den steckengebliebenen `writing`-Eintrag!).
4. **Phase 3 – Kurze DB-Transaktion 2 (Fachliche Freigabe via `WithProjectWrite`):**
   - Läuft durch den bewährten Radix-Transaktionskern: Auth → `Operation-Id`-Replay → **`If-Project-Revision`-Prüfung** → `INSERT INTO media (..., state='available')` → `projects.revision + 1` → `INSERT INTO audit_log` (inkl. Replay-Quittung & `Location`) → `UPDATE file_journal SET state='done'`.
   - **Wenn Phase 3 fehlschlägt** (z. B. paralleler Schreibvorgang → `412 revision_conflict`, Rollenentzug → `403`, DB-Fehler): Rollback lässt `media` unveröffentlicht und `file_journal` im Zustand `writing`. Der Handler markiert den Journaleintrag sofort als `cleanup_pending` und stößt eine synchrone Best-Effort-Löschung an (`blobStore.Delete`); scheitert auch diese, übernimmt der Recovery-Worker.

### 3.2 Einzelmedium- und Projektlöschung

- **Einzelmedium (`DELETE /trees/{treeId}/media/{mediaId}`):**
  1. In einer einzigen `WithProjectWrite`-Transaktion: Rolle, Replay, Revision und sämtliche Referenzen (`media_links`, `external_identifiers`, künftige Referenzen) prüfen.
  2. `DELETE FROM media WHERE project_id = ? AND id = ?` + `INSERT INTO file_journal(op='delete_object', object_key=..., state='delete_pending')` + Revision+1 + Audit **gemeinsam committen**.
  3. **Nach Commit** (sofern kein Backup-Delete-Lease den Schlüssel sperrt): `blobStore.Delete(ctx, objectKey)` ausführen → bei Erfolg `file_journal.state = 'done'`. Bei Fehler bleibt `delete_pending` für den Retry-Worker erhalten.
- **Projektlöschung (`DELETE /trees/{treeId}`):**
  1. In der `DeleteProject`-Transaktion: Owner, `Confirm-Project-Deletion: delete` und `If-Project-Revision` prüfen.
  2. Vor dem `DELETE FROM projects` das Projekt-Präfix `media/<project-id>/` (sowie künftig `originals/<project-id>/` und `derived/<project-id>/`) als `file_journal(op='delete_prefix', object_key='media/' || project_id || '/', state='delete_pending')` eintragen.
  3. `DELETE FROM projects` kaskadiert alle `media`- und `media_links`-Zeilen. Da `file_journal.project_id` bewusst **keinen** `ON DELETE CASCADE`-FK trägt, überlebt der Löschauftrag den Projekt-Delete atomar!
  4. **Nach Commit** (und ohne aktives Backup-Lease): Der Worker listet alle Objekte unter `media/<project-id>/` per `ListPrefix`, löscht sie einzeln idempotent per `Delete` (inkl. Entfernen leerer Projektverzeichnisse im `LocalFSAdapter`) und setzt das Journal erst auf `done`, wenn `ListPrefix` leer ist.
  *(Hinweis: Damit entfällt ab Etappe 4.8.3 die vorläufige 4.3-Sperre `ProjectFilesBlockDeletion` für Projekte mit Medien; der bisherige Schutz bleibt bis zur produktiven Aktivierung des Journals in 4.8.3 aktiv.)*

### 3.3 Vollständige Fehler- und Absturzmatrix

| Fehlerszenario | Zustand in SQLite | Zustand im `BlobStore` | Garantierte Auflösung |
| --- | --- | --- | --- |
| **Crash während Phase 0 (Temp-Spool)** | Unverändert | Unverändert | Temp-Datei in `<data-dir>/tmp/uploads/` wird beim nächsten Start abgeräumt (Alter/Startup-Purge). |
| **Crash nach Phase 1, vor `Put`** | `file_journal(publish, writing)`, kein `media` | Kein Objekt | Startup-Recovery sieht abgelaufenen `writing`-Eintrag, prüft `media` (fehlt), führt idempotentes `Delete` aus → `done`. |
| **Crash / Netzwerkabbruch während `Put` (unklarer Timeout)** | `file_journal(publish, writing)`, kein `media` | Kein Objekt **oder** unvollständiger Multipart **oder** vollständiges verwaistes Objekt | Startup-/Background-Recovery prüft `media` (fehlt) → führt `BlobStore.Delete` aus (idempotent, ob Objekt existiert oder nicht) → `done`. Client erhält Fehler/Timeout und kann mit derselben `Operation-Id` sicher wiederholen. |
| **`Put` erfolgreich, aber Phase 3 scheitert (`412` oder Crash vor Commit)** | Kein `media`, Revision unverändert, `Operation-Id` frei | Objekt liegt verwaist im Storage | Sofortiges Best-Effort-`Delete` + Journal `cleanup_pending` → garantierte Entfernung durch Recovery. Client sieht nie ein Geister-Medium. |
| **Crash nach Phase 3 Commit, vor HTTP-Antwort an Client** | `media='available'`, Revision+1, Audit+Quittung gespeichert, Journal `done` | Objekt vorhanden | Client wiederholt Upload mit identischer `Operation-Id`, gleicher Datei (gleiche SHA-256) und ursprünglicher `If-Project-Revision` → Phase 1 liefert die exakte gespeicherte `201`-Quittung (kein Duplikat-Objekt!). |
| **Netzwerkausfall bei `Delete` nach DB-Commit** | `media` bereits gelöscht, `file_journal(delete_object, delete_pending)` | Objekt noch vorhanden | Nicht mehr für Clients erreichbar; Background-Worker & Startup-Recovery wiederholen `Delete` mit exponentiellem Backoff bis Erfolg → `done`. |
| **Objekt extern aus Storage gelöscht (Datenverlust/Fehlkonfiguration)** | `media='available'` | `ErrNotFound` beim Download/Verify | `GET .../content` liefert `409 media_unavailable` (keine stille Löschung!). Ein separater Verifikationslauf kann `media.state` kontrolliert auf `missing` markieren und Diagnose melden. |
| **Konkurrierende Uploads mit gleicher `Operation-Id`** | Writer-Serialisierung (`BEGIN IMMEDIATE`) | Getrennte frische UUIDv7-Schlüssel für parallele Versuche | Der erste erfolgreiche Commit gewinnt und belegt `audit_by_operation_id`; der parallele zweite Versuch erkennt in Phase 3 den Replay (bei gleichem Digest → identische Quittung + Cleanup seines ungenutzten zweiten Objekts; bei abweichendem Digest → `409 operation_id_reused` + Cleanup). |
| **Konkurrierendes Backup während Medienlöschung** | `media` im Live-Stand gelöscht, `delete_pending` eingetragen | Objekt durch Backup-Delete-Lease geschützt | Journal-Worker überspringt Schlüssel unter aktivem Backup-Lease, bis das Backup alle Snapshot-Dateien verifiziert kopiert hat; erst danach erfolgt `BlobStore.Delete`. |

---

## 4. Startup- und Hintergrund-Recovery

Beim Start von Radix (nach Goose-Migration, **vor** Freigabe des HTTP-Listeners für kritische lokale Temp-Aufräumung, sowie asynchron im Hintergrund-Worker für S3-Retries) gilt folgende unverletzliche Sicherheitsregel:

> **Goldene Recovery-Regel:** Ein `publish`-Eintrag im `file_journal` darf sein Zielobjekt **nur** löschen, wenn eine aktuelle SQLite-Abfrage bestätigt, dass **keine** Zeile in `media` (oder künftig `import_runs`) auf diesen `object_key` verweist **und** kein aktiver In-Process-Upload-Lease für diese Journal-ID läuft.

Dadurch ist selbst bei Zeitversatz oder extrem langsamen S3-Uploads ausgeschlossen, dass der Cleaner ein gerade freigegebenes Produktivmedium löscht.

**Periodischer Konsistenzabgleich (On-Demand / CLI `storage verify`):**
Zusätzlich zum Journal prüft ein separater, explizit auslösbarer Scan:
1. Alle `media`-Zeilen (`state='available'`) gegen `BlobStore.Stat` (Optional mit Voll-SHA-256-Scan) → erkennt fehlende oder korrupte Objekte.
2. Alle Schlüssel unter `media/` im `BlobStore` gegen `media` und offene `file_journal`-Einträge (mit Gnadenfrist, z. B. > 24 h) → meldet echte verwaiste Objekte zur bestätigten Bereinigung (keine automatische blinde Löschung unbekannter Dateien).

---

## 5. Alternativen und Konsequenzen

- **Verworfene Alternative 1 (S3-Upload innerhalb der SQLite-Write-Transaktion):** Blockiert den einzigen SQLite-Writer Sekunden bis Minuten lang für alle anderen Requests und provoziert `SQLITE_BUSY`-Kaskaden.
- **Verworfene Alternative 2 (`media.state = 'pending'` vor Upload in `media` anlegen):** Erfordert globale Filterung in jeder Media-Query und in `ResolvePersonPortrait`, erzeugt verwirrende vorläufige Datensätze und macht saubere Revisions-/Audit-Grenzen unnötig komplex.
- **Verworfene Alternative 3 (S3-Staging-Präfix + `CopyObject` + `DeleteObject`):** Verdoppelt I/O und Netzwerkverkehr bei großen PDFs und bietet gegenüber lokalem Temp-Spool + direktem `Put` auf unveränderlichen UUIDv7-Schlüssel keinen Sicherheitsgewinn.
- **Konsequenz:** Ein lokaler Temp-Spool im `<data-dir>/tmp/uploads/` (max. 50 MiB je gleichzeitigem Upload, begrenzt durch ein Upload-Concurrency-Limit, z. B. max. 4 parallele Uploads) wird auch im S3-Betrieb genutzt. Für 1–10 Nutzer (max. ~200 MiB temporärer Plattenplatz) ist dies einfach, schnell, vollständig streaming-fähig und garantiert 100 % identische Validierungs- und SHA-256-Semantik für alle Storage-Backends.
