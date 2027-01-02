# Backup, Wiederherstellung und Storage-Wechsel · Etappe 4.8.1

**Stand:** 2. Januar 2027 (Etappe 4.8.1, zur Freigabe) · **Bezug:** [SQLite-Betrieb](sqlite-operation.md#backup-restore-und-migration), [Sicherheit & Betrieb](audit/security-and-operations.md#42-konsistenter-backup-zeitpunkt-sqlite--medien--importoriginale), [ADR 0013](decisions/0013-storage-abstraktion-und-objektspeicher.md), [ADR 0014](decisions/0014-medienkonsistenz-und-dateijournal.md)

Dieses Dokument beschreibt konsistente native Sicherungen, Wiederherstellung auf einem anderen Computer, Bestands- und Prüfsummenverifikation, den verlustfreien Wechsel zwischen Speicheranbietern (Lokal ↔ S3 ↔ S3) sowie die Einordnung von GEDCOM/GEDZIP.

**Abgrenzung:** Eine Synchronisation mehrerer gleichzeitig aktiver Radix-Installationen (Multi-Master-Sync, Offline-Konfliktauflösung) ist ausdrücklich **nicht** Bestandteil dieser Architektur.

---

## 1. Konsistente native Backups (SQLite + `BlobStore`)

### 1.1 Einheitliches Backup-Format (providerunabhängig)

Ein natives Radix-Backup ist vollständig unabhängig davon, ob die Quellinstallation `local` oder `s3` verwendet hat. Ein Backup-Archiv (bzw. Backup-Verzeichnis vor Archivierung) enthält:

```text
radix-backup-<timestamp>-<short-id>/
├── manifest.json          # Formatversion, App-/Schema-Version, Zeitpunkt, DB- & Objekt-Inventar mit SHA-256
├── genealogy.db           # Konsistenter SQLite-Snapshot (via VACUUM INTO / Online Backup API)
└── blobs/
    └── media/
        └── <project-id>/
            └── <media-id> # Unveränderte Originalbytes (identischer Objektschlüssel wie in SQLite)
```

- **Ausgeschlossen vom Backup:** Temporäre Staging-Dateien (`tmp/`), `radix.lock`, S3-Zugangsdaten/Konfigurationssecrets sowie (optional/konfigurierbar) regenerierbare Derivate unter `derived/`.
- **Enthalten:** `genealogy.db` (inkl. aller Projekte, Aussagen, Belege, `media`-Metadaten, Revisionen, Audit), alle in `media` als `available` verzeichneten Originalobjekte (sowie ab Etappe 6 alle gespeicherten privaten Importoriginale `originals/`).
- **Fehlende Objekte (`state='missing'` oder nicht auffindbar):** Werden im `manifest.json` explizit unter `missingObjects[]` dokumentiert (Backup schlägt bei unerwartet fehlender `available`-Datei fehl, sofern kein expliziter Best-Effort-Modus für Notfallsicherungen gewählt wurde).

### 1.2 Konsistenter Schnittzeitpunkt mit Delete-Lease

Da veröffentlichte Objekte unter `media/<project-id>/<media-id>` **unveränderlich** sind, funktioniert der bereits freigegebene Delete-Lease-Mechanismus aus [security-and-operations.md](audit/security-and-operations.md#42-konsistenter-backup-zeitpunkt-sqlite--medien--importoriginale) **identisch für Local FS und S3**:

```mermaid
sequenceDiagram
    participant B as Backup-Koordinator
    participant L as Backup-Delete-Lease & Schreibbarriere
    participant DB as SQLite (WAL)
    participant S as Active BlobStore (LocalFS oder S3)
    participant T as Temp-Backup-Ziel

    B->>L: Kurze exklusive Schreibbarriere (Reader laufen weiter)
    B->>DB: VACUUM INTO '<temp>/genealogy.db'
    B->>DB: Lese Inventar aller 'available' media.storage_path + checksum + byte_size aus Snapshot-DB
    B->>L: Registriere Delete-Lease für alle Snapshot-Objektschlüssel; Schreibbarriere freigeben
    Note over B,S: Normale Uploads/Mutationen laufen wieder! Löschungen landen in file_journal(delete_pending) und warten auf Lease-Ende.
    loop Für jeden Objektschlüssel im Snapshot-Inventar
        B->>S: Open(ctx, key) -> Streaming-Kopie ins Temp-Backup
        B->>B: Berechne SHA-256 & Bytegröße und vergleiche gegen Snapshot-DB
    end
    B->>T: Prüfe Snapshot-DB (PRAGMA integrity_check & foreign_key_check)
    B->>T: Schreibe manifest.json (inkl. SHA-256 von genealogy.db und jedem Objekt)
    B->>T: Veröffentliche fertiges Backup atomar
    B->>L: Release Delete-Lease (file_journal-Worker darf nun ausstehende Deletes abarbeiten)
```

**Vorteil für S3:** Auch wenn das Herunterladen von 2 GiB Medien aus einem entfernten S3-Bucket mehrere Minuten dauert, bleibt der SQLite-Writer nur für die kurze Dauer von `VACUUM INTO` blockiert. Ein zwischenzeitliches `DELETE /media/{id}` entfernt den Datensatz in der Live-DB, aber der `file_journal`-Worker verschiebt das physische `BlobStore.Delete` bis nach Abschluss des Backups.

---

## 2. Wiederherstellung auf einem anderen Computer

Restore ist immer ein **expliziter Offline-/Wartungsvorgang** bei gestoppter Zielinstanz (CLI-Subkommando, z. B. `radix backup restore --from <backup> --target-data-dir <dir>` mit Ziel-Storage-Konfiguration `local` oder `s3`):

1. **Zielprüfung (Schutz vor versehentlichem Überschreiben):**
   - Das Ziel-Datenverzeichnis muss leer sein (oder es wird ein frisches Verzeichnis angelegt und erst nach erfolgreicher Verifikation umgestellt; bestehende Daten werden niemals still überschrieben).
   - Bei Ziel-Storage `s3`: Ziel-Bucket/Präfix muss erreichbar und unter dem Zielpräfix leer sein (oder ausdrücklich als dedizierter neuer Präfix konfiguriert).
2. **Archiv- & Manifest-Validierung vor Übernahme:**
   - Prüfe Archivgrenzen gegen Zip-Slip (`..`, absolute Pfade, Symlinks, doppelte Einträge).
   - Prüfe `manifest.json`-Schema, unterstützte SQLite-Schema-Version (nicht neuer als die Ziel-App!) und SHA-256 von `genealogy.db`.
   - Prüfe `genealogy.db` im isolierten Ziel mit `PRAGMA integrity_check` und `PRAGMA foreign_key_check`.
3. **Wiederherstellung der Binärobjekte:**
   - Für jedes Objekt im Manifest: Stream in den Ziel-`BlobStore` (`Put` mit `Size`, `SHA256`, `IfNotExists: true`), erneute Prüfung gegen Manifest-SHA-256.
   - Da alle `media.storage_path`-Werte reine logische Schlüssel (`media/<project-id>/<media-id>`) sind, funktioniert ein Restore **nahtlos über Betriebssysteme (macOS ↔ Linux ↔ Windows) und über Storage-Typen (Local-Backup → S3-Server oder S3-Backup → Desktop-Local)** hinweg!
4. **Abschluss & Aktivierung:**
   - Falls die gesicherte DB von einer älteren unterstützten Schema-Version stammt: Vorwärtsmigration auf der wiederhergestellten Kopie ausführen und erneut `integrity_check`/`foreign_key_check` prüfen.
   - Offene historische `file_journal`-Einträge aus dem Backup-Zeitpunkt werden beim Restore sauber auf den konsistenten Snapshot-Zustand zurückgesetzt (keine alten `delete_pending`-Reste gegen frisch wiederhergestellte Objekte ausführen!).
   - Erst nach vollständiger Verifikation wird die wiederhergestellte Instanz gestartet; eine vorherige Installation bleibt bis zur manuellen Freigabe als Rückfallkopie erhalten.

---

## 3. Bestands- und Prüfsummenverifikation (`radix storage verify`)

Ein eigenständiger, schreibfreier Prüfmodus (CLI und perspektivisch Admin-Diagnose) verifiziert jederzeit die Konsistenz zwischen SQLite und aktivem `BlobStore`:

| Prüfstufe | Geprüfte Invarianten | Dauer / Kosten |
| --- | --- | --- |
| **Stufe 1: Inventar-Abgleich (`--mode=metadata`)** | Für jede `media`-Zeile (`state='available'`): `BlobStore.Stat(key)` prüfen (Existenz & exakte `byte_size`). Zusätzlich `BlobStore.ListPrefix("media/")` gegen `media` + offene `file_journal`-Einträge abgleichen → meldet fehlende Objekte (`missing_in_storage`), Größenabweichungen (`size_mismatch`) und unreferenzierte Waisen (`orphaned_in_storage`). | Schnell (nur Metadaten / `HEAD` + `List`, kein Datendownload) |
| **Stufe 2: Vollständige Integritätsprüfung (`--mode=checksum`)** | Zusätzlich zu Stufe 1: Streamt jedes Objekt via `BlobStore.Open(key)` durch SHA-256 und vergleicht gegen `media.checksum` in SQLite → erkennt Bit-Rot, stille Speicherkorruption oder Fehlübertragung. | Linear zur Datenmenge (Streaming mit O(1) RAM) |

**Sicherheitsregel:** `storage verify` verändert im Standardmodus **niemals** Daten oder löscht Waisen automatisch. Korrekturen (z. B. Markieren eindeutig verlorener Dateien als `missing` oder Entfernen bestätigter Waisen älter als 24 h) erfordern einen expliziten, protokollierten Wartungsbefehl.

---

## 4. Storage-Wechsel (Migration Lokal ↔ S3 ↔ S3)

### 4.1 Unterstützte Migrationspfade

Alle drei Pfade verwenden **exakt dasselbe providerneutrale Migrationsverfahren** über zwei `BlobStore`-Instanzen (`sourceStore` → `targetStore`):

1. **Lokal → S3** (z. B. Wechsel von Desktop/Single-Server auf SeaweedFS oder Cloud-S3)
2. **S3 → Lokal** (z. B. Rückkehr in den lokalen Offline-Betrieb oder Ausstieg aus einem Cloud-Anbieter)
3. **S3-Anbieter A → S3-Anbieter B** (z. B. SeaweedFS → Hetzner/AWS/Garage oder Anbieterwechsel ohne Vendor-Lock-in)

### 4.2 Unveränderliche Garantie beim Storage-Wechsel

Da SQLite ausschließlich stabile UUIDv7 (`media.id`) und providerunabhängige Objektschlüssel (`media/<project-id>/<media-id>`) speichert:
- **Keine einzige Zeile in `media`, `media_links`, `sources`, `citations`, `evidence`, `persons` oder `audit_log` muss umgeschrieben werden!**
- Alle Medien-IDs, Quellenverknüpfungen, Belege, Personenporträts und Projekt-Revisionen bleiben **100 % unverändert erhalten**.

### 4.3 Schrittweiser, wiederaufsetzbarer Migrationsablauf

Voraussetzung für eine garantiert konsistente Umschaltung bei 1–10 Nutzern ist ein kurzes **Wartungsfenster** (oder zweistufiges Kopieren: Vorab-Kopie im laufenden Betrieb + kurzes Stopp-Fenster für Delta & Verifikation):

```mermaid
flowchart LR
    S1["1. Vorprüfung & Backup\nQuell-DB + Inventar prüfen"]
    S2["2. Vorab-Kopie (optional live)\nAlle 'available' Objekte kopieren\n(idempotent per Stat + SHA-256)"]
    S3["3. Wartungsfenster\nRadix-Server stoppen\n(keine parallelen Writes)"]
    S4["4. Delta-Kopie & Journal-Drain\nOffene Deletes abschließen,\nneue Objekte nachkopieren"]
    S5["5. Vollständige Ziel-Verifikation\nJedes Objekt: Stat + SHA-256\nim Ziel-BlobStore prüfen"]
    S6["6. Konfigurationsumschaltung\nRADIX_STORAGE_BACKEND / S3-Config\numstellen & Radix starten"]
    S7["7. Nachkontrolle & Rückfallfrist\nDownload/Range testen;\nAlt-Storage erst nach Frist löschen"]

    S1 --> S2 --> S3 --> S4 --> S5 --> S6 --> S7
```

### 4.4 Fehlerbehandlung bei unvollständiger Migration & Validierung vor Umschaltung

| Situation | Verhalten des Migrationswerkzeugs (`radix storage migrate`) |
| --- | --- |
| **Abbruch mitten in der Kopierphase (Netzwerkfehler, Stromausfall, Strg+C)** | Quell-Storage und SQLite sind **völlig unverändert**! Da Objekte unter `media/<project-id>/<media-id>` unveränderlich sind, ist ein erneuter Start von `migrate` **vollständig idempotent**: bereits im Ziel vorhandene Objekte mit passender Größe und SHA-256 werden übersprungen (oder bei Abweichung sauber gemeldet/ersetzt). |
| **Teilweise geschriebenes/korruptes Objekt im Ziel** | `BlobStore.Put` schreibt atomar (Local FS Temp+Rename; S3 Single-Put) und validiert Länge & SHA-256; eine korrupte Datei wird nicht akzeptiert. Schritt 5 prüft jedes Zielobjekt per SHA-256 erneut. |
| **Offene `file_journal`-Einträge vor Migration** | Migration bricht in Schritt 4 mit klarer Diagnose ab, solange noch unverarbeitete `writing`/`cleanup_pending`-Einträge bestehen, und führt zunächst den deterministischen Journal-Recovery-Pass auf der Quelle aus. |
| **Umschalt-Schranke (Gate vor Aktivierung)** | Die Umschaltung der Konfiguration ist erst zulässig, wenn der Verifikationsbericht **`missing = 0`**, **`size_mismatch = 0`** und **`checksum_mismatch = 0`** über 100 % der in SQLite als `available` geführten Objekte meldet. |
| **Rollback nach Umschaltung** | Solange der Alt-Storage noch nicht bereinigt wurde (empfohlene Haltefrist z. B. 7–14 Tage nach erfolgreichem Test und erstem neuem Backup), ist ein sofortiger Rückwechsel auf die bisherige Konfiguration möglich (solange keine neuen Medien nach der Umschaltung erstellt wurden; bei neuen Medien greift derselbe Migrationsbefehl in Gegenrichtung). |

---

## 5. GEDCOM- und GEDZIP-Kompatibilität

Die neue Storage-Architektur integriert sich nahtlos in das bereits freigegebene GEDCOM-Konzept ([docs/gedcom/architecture.md](gedcom/architecture.md#gedzip-und-medien)):

| Aspekt | Zusammenspiel mit `BlobStore` |
| --- | --- |
| **GEDCOM 5.5.1 / 7.0 (`.ged` ohne Medien)** | Keine Änderung. Medienlinks werden nur auf bewussten Wunsch als portable Referenzen ausgegeben; interne `storage_path`-Werte und S3-URLs verlassen Radix niemals. |
| **GEDZIP 7.0 (`.gdz` Export, Etappe 6)** | Der Export-Worker liest autorisierte Medien über `BlobStore.Open(ctx, media.StoragePath)` — völlig unabhängig davon, ob die Daten lokal oder in S3 liegen — und schreibt sie unter deterministischen Archivnamen (`media/m000001.pdf`, `media/m000002.jpg`) in das ZIP-Archiv. |
| **GEDZIP 7.0 (`.gdz` Import, Etappe 6)** | Extrahierte, gegen Zip-Slip und Bomben validierte Mediendateien durchlaufen im lokalen Temp-Spool dieselbe Inhalts-/SHA-256-Validierung und werden über dasselbe `file_journal` + `BlobStore.Put` veröffentlicht wie manuelle Einzel-Uploads. |
| **Native Backups vs. GEDZIP** | Klare Trennung bleibt bestehen: **GEDZIP** dient dem standardisierten genealogischen Austausch mit Fremdprogrammen (verlustbehaftete Projektion). **Natives Backup** (Abschnitt 1) sichert den vollständigen, verlustfreien Radix-Zustand (SQLite + unveränderte Original-Blobs). |
