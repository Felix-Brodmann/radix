# ADR 0013 · Providerunabhängige Storage-Abstraktion und Objektspeicher

**Status** · **Verbindlich freigegeben am 2. Januar 2027** (Freigabe Etappe 4.8.1; Umsetzung `LocalFSAdapter` in Etappe 4.8.3, `S3Adapter` und S3-Liveprüfungen in Etappe 4.8.4).

**Kontext** · Radix startet im Standardbetrieb lokal auf einem Desktop ohne Docker, externe Dienste oder Internetzugang (`SQLite + lokales Dateisystem`). Künftig sollen zusätzlich ein selbst gehosteter Betrieb (Go + SQLite + optional lokaler S3-kompatibler Dienst wie SeaweedFS) und ein Cloud-Betrieb (Go + SQLite + externer S3-kompatibler Object Storage) ohne Änderung an der genealogischen Fachlogik oder am REST-Vertrag `/api/v1` unterstützt werden.

**Anforderungen** · Kleine, idiomatische Go-Schnittstelle; Streaming für Uploads und Downloads ohne vollständige RAM-Pufferung; HTTP-Byte-Range-Requests für mehrseitige PDFs; stabile providerunabhängige Objektschlüssel; Schutz vor Path Traversal, Symlinks und versehentlichem Überschreiben; kein Vendor-Lock-in; unveränderter Offline-Desktop-Betrieb ohne Zusatzdienste.

**Betrachtete Alternativen**
1. *Dateiinhalte als SQLite-BLOBs speichern:* Würde atomare Transaktionen vereinfachen, bläht aber `genealogy.db` und WAL-Checkpoints bei großen PDFs/Kirchenbuchscans massiv auf, erschwert Range-Streaming und verhindert die Auslagerung in S3-kompatiblen Object Storage. Verworfen.
2. *POSIX-orientierte Dateisystem-Abstraktion (`Rename`, `Mkdir`, `io.ReadWriteSeeker`) mit S3-Emulation:* S3 besitzt weder atomares `Rename` noch echte Verzeichnisse oder seekbare Schreib-Handles. Eine solche Abstraktion führt zu undichten Emulationen (`Copy+Delete`), Race Conditions und versteckten Latenzen. Verworfen.
3. *Direkte Nutzung eines einzelnen S3-SDKs (z. B. `minio-go`) oder Verpflichtung auf lokalen S3-Dienst auch für Desktop:* Bindet Desktop-Nutzer an einen Hintergrunddienst oder Docker und widerspricht der Local-first-Architektur. Verworfen.
4. *Minimale objektbasierte Go-Schnittstelle `BlobStore` mit zwei gleichwertigen Adaptern (`LocalFSAdapter` via `os.OpenRoot`, `S3Adapter` via AWS SDK for Go v2):* **Gewählt.**

**Entscheidung**
- Einführung des Pakets `apps/api/internal/storage` mit der minimalen Schnittstelle `BlobStore` (`Put`, `Stat`, `Open`, `OpenRange`, `Delete`, `ListPrefix`, `Close`) und einer verbindlichen Menge typisierter Sentinel-Fehler (`ErrInvalidKey`, `ErrNotFound`, `ErrAlreadyExists`, `ErrInvalidRange`, `ErrSizeMismatch`, `ErrChecksumMismatch`, `ErrPermission`, `ErrTransient`, `ErrCanceled`).
- Die Fachlogik verwendet ausschließlich unveränderliche, serverseitig erzeugte Objektschlüssel (z. B. `media/<project-id>/<media-id>`), niemals Dateisystempfade, Bucket-Namen oder signierte Provider-URLs.
- **Desktop-Standard (Etappe 4.8.3):** `LocalFSAdapter` auf Basis der Go-Standardbibliothek (`os.OpenRoot`), ohne neue externe Abhängigkeiten. Atomares Schreiben erfolgt intern über Temp-Datei + `fsync` + `os.Root.Rename` im selben Datenverzeichnis.
- **S3-Adapter (Etappe 4.8.4):** `S3Adapter` auf Basis des offiziellen **AWS SDK for Go v2** (`service/s3`, mit `BaseEndpoint`, `UsePathStyle`, `RequestChecksumCalculationWhenRequired` und konfigurierbarem `If-None-Match`-Verhalten). Als bevorzugter lokaler S3-Kandidat für Self-Hosting und Integrationstests wird **SeaweedFS (`weed mini`, Apache-2.0)** empfohlen; **Garage (`v2.6`, AGPLv3)** bleibt durch Verzicht auf herstellerspezifische Erweiterungen als kompatible Alternative nutzbar.
- Die Medienauslieferung erfolgt in allen Betriebsarten durch Streaming über die autorisierte Go-API (`/api/v1/trees/{treeId}/media/{mediaId}/content`), nicht über direkte Presigned URLs (Details siehe [Sicherheitskonzept](../media-security-and-privacy.md)).

**Konsequenzen**
- *Positiv:* Ein einziger Fach- und API-Code für alle drei Betriebsarten; Desktop bleibt 100 % offline und ohne Docker; einfacher Storage-Wechsel (Lokal ↔ S3 ↔ S3) ohne Änderung von Medien-IDs, Schlüsseln oder Belegen; keine neue Abhängigkeit bis Etappe 4.8.4.
- *Nachteile / Folgeaufgaben:* SQLite und `BlobStore` besitzen keine gemeinsame atomare Transaktion → erfordert das überarbeitete Dateijournal ([ADR 0014](0014-medienkonsistenz-und-dateijournal.md)). Große Uploads/Downloads über die Go-API erfordern angepasste HTTP-Read-/Write-Deadlines und Range-Handling. Die AWS-SDK-v2-Abhängigkeit vergrößert ab Etappe 4.8.4 das Go-Binary maßvoll (kann perspektivisch bei Bedarf über Build-Tags weiter eingegrenzt werden, bleibt aber im Standard-Serverbuild enthalten).

[Storage-Architektur](../storage-architecture.md) · [ADR 0014 · Medienkonsistenz und Dateijournal](0014-medienkonsistenz-und-dateijournal.md)
