# Storage-Architektur · Stand Etappe 4.8.4

**Stand:** 2. Januar 2027 (Etappe 4.8.4 umgesetzt: `LocalFSAdapter` + `S3Adapter` + SeaweedFS-Integration) · **Geltungsbereich:** Binärobjekte (Medien, später private Importoriginale und abgeleitete Vorschaubilder/Artefakte)

Dieses Dokument definiert die providerunabhängige Speicherarchitektur für Radix über alle drei Zielbetriebsarten hinweg, die minimale Go-Storage-Schnittstelle sowie die aktuelle Technologiebewertung für lokales Dateisystem und S3-kompatible Objektspeicher.

Verwandte Dokumente: [Medien- und Dokumentenkonzept](media-concept.md) · [ADR 0013 · Storage-Abstraktion](decisions/0013-storage-abstraktion-und-objektspeicher.md) · [ADR 0014 · Konsistenz und Dateijournal](decisions/0014-medienkonsistenz-und-dateijournal.md) · [Sicherheit und Datenschutz für Medien](media-security-and-privacy.md) · [Backup und Storage-Migration](media-backup-and-migration.md) · [Schema- und OpenAPI-Abgleich](audit/stage-4.8.1-schema-api-alignment.md)

---

## 1. Zielarchitektur und Betriebsarten

Radix bleibt eine **Local-first-Anwendung** mit einem einzigen Codebestand (React, TypeScript, Go, SQLite). PostgreSQL oder andere Datenbank-Engines sind ausdrücklich nicht Teil der Architektur. Die Fachlogik und der REST-Vertrag `/api/v1` bleiben über alle drei Betriebsarten identisch; lediglich die gewählte Implementierung des `BlobStore` wechselt per Konfiguration.

```mermaid
flowchart TD
    UI["React / TypeScript Frontend"]
    API["Go HTTP API (/api/v1)\nAuth · Rollen · Revision · Range-Streaming"]
    CORE["Genealogischer Kern & Medienservice\nValidierung · SHA-256 · Dateijournal"]
    DB[("SQLite (WAL)\ngenealogy.db · Metadaten · file_journal")]
    IFACE["internal/storage.BlobStore\nPut · Open · OpenRange · Stat · Delete · ListPrefix"]
    LOCAL["LocalFSAdapter\nos.OpenRoot (<data-dir>/blobs)"]
    S3["S3Adapter\nAWS SDK for Go v2 (Path-Style / Custom Endpoint)"]
    SW["SeaweedFS (Self-Hosted / Docker Compose)"]
    CLOUD["Externer S3-kompatibler Object Storage"]

    UI --> API
    API --> CORE
    CORE --> DB
    CORE --> IFACE
    IFACE -->|"Betriebsart 1: Desktop lokal (Standard)"| LOCAL
    IFACE -->|"Betriebsart 2: Self-Hosted (optional)"| S3
    IFACE -->|"Betriebsart 3: Cloud"| S3
    S3 --> SW
    S3 --> CLOUD
```

### Vergleich der drei Betriebsarten

| Eigenschaft | 1. Lokale Desktop-Installation (Standard) | 2. Self-Hosted-Installation | 3. Cloud-Installation |
| --- | --- | --- | --- |
| **Laufzeitkomponenten** | Ein CGO-freies Go-Binary (`bin/radix`) | Go-Binary oder Container + lokales Volume + optional SeaweedFS (Docker Compose) | Go-Container + lokales persistentes Disk-Volume für SQLite + externer S3-Dienst |
| **Datenbank** | SQLite (WAL) im lokalen `<data-dir>` | SQLite (WAL) auf lokalem persistentem Volume | SQLite (WAL) auf lokalem persistentem Block-Volume (kein NFS/SMB) |
| **Binärspeicher (`BlobStore`)** | `local` (`LocalFSAdapter` via `os.OpenRoot`) | `local` **oder** `s3` (z. B. SeaweedFS `weed mini` im internen Compose-Netz) | `s3` (z. B. Hetzner Object Storage, Scaleway, Cloudflare R2, Backblaze B2, AWS S3) |
| **Docker / Internet** | **Nicht erforderlich** (vollständig offline) | Optional (Docker Compose für SeaweedFS) | Externe HTTPS-Verbindung zum S3-Endpunkt |
| **Zugriff auf Medien** | Ausschließlich über Go-API (`/api/v1/.../content`) | Ausschließlich über Go-API hinter HTTPS-Reverse-Proxy | Ausschließlich über Go-API hinter HTTPS-Reverse-Proxy |
| **REST-Vertrag & Fachlogik** | Identisch | Identisch | Identisch |

**Verbindliche Architekturinvariante:** Die gewöhnliche Desktop-Installation startet ohne Zusatzdienste, ohne Docker und ohne S3-Konfiguration. `RADIX_STORAGE_BACKEND=local` ist der feste Standardwert.

---

## 2. Minimale Go-Storage-Abstraktion (`internal/storage`)

### 2.1 Leitprinzipien

1. **Providerneutrale, unveränderliche Objektschlüssel:** Die Fachlogik arbeitet ausschließlich mit logischen, serverseitig generierten Schlüsseln im Format `<scope>/<project-id>/<object-id>[/<variant>]`, z. B.:
   - Originale Medien: `media/<project-uuid>/<media-uuid>` (identisch zum bestehenden SQLite-`CHECK` auf `media.storage_path`!)
   - Spätere private Importoriginale (Etappe 6): `originals/<project-uuid>/<import-run-uuid>.raw`
   - Spätere regenerierbare Derivate (Thumbnails/OCR, ab Etappe 5+/Post-MVP): `derived/<project-uuid>/<media-uuid>/<variant>` (z. B. `thumb-400.webp`)
2. **Keine POSIX-spezifischen Primitiven im Interface:** Das Interface enthält bewusst **kein** `Rename`, `Move`, `Mkdir`, `Chmod`, `StatDir` oder `OpenFile(O_RDWR)`. Object Storage kennt weder atomare Verzeichnis-Renames noch In-Place-Updates; das Interface bildet ausschließlich den kleinsten gemeinsamen Nenner ab, den sowohl lokales Dateisystem als auch S3 sauber garantieren.
3. **Immutabilität pro Objektschlüssel:** Ein einmal veröffentlichter Objektschlüssel wird niemals in-place überschrieben. Korrekturen oder Dateiaustausche erzeugen eine neue UUIDv7 und damit einen neuen Objektschlüssel.
4. **Konstantes Speicherprofil (Streaming-First):** Weder `Put` noch `Open`/`OpenRange` puffern ganze Dateien im RAM (`[]byte` ist für Nutzdaten verboten).

### 2.2 Vorgeschlagene Go-Schnittstelle

```go
package storage

import (
	"context"
	"io"
	"time"
)

// ObjectInfo beschreibt die providerunabhängigen Metadaten eines gespeicherten Binärobjekts.
type ObjectInfo struct {
	Key          string
	Size         int64
	ContentType  string // Optionaler gespeicherter Hinweis; fachlich maßgeblich ist SQLite
	SHA256       string // Optional, falls vom Adapter/Metadatum geliefert (hex, lowercase)
	ETag         string // Opaker Provider-Tag für Diagnose/ETag-Abgleich
	LastModified time.Time
}

// PutOptions beschreibt deterministische Schreibvorgaben für neue, unveränderliche Objekte.
type PutOptions struct {
	Size        int64  // Pflicht: exakte bekannte Nutzdatenlänge in Bytes (>= 1)
	ContentType string // Validierter MIME-Typ (z. B. "application/pdf")
	SHA256      string // Pflicht: hex-kodierte SHA-256-Prüfsumme (64 Kleinbuchstaben)
	IfNotExists bool   // Standard true: schützt vor versehentlichem Überschreiben
}

// ByteRange beschreibt einen inklusiven HTTP-Bytebereich [Start, End] (RFC 9110 §14.1.2).
// Ein negativer End-Wert bedeutet "bis Dateiende" (analog zu bytes=Start-).
type ByteRange struct {
	Start int64
	End   int64 // inklusiv, oder -1 bis Objektende
}

// ObjectStream liefert einen lesbaren Stream samt verbindlicher Metadaten.
// Für Range-Antworten beschreibt RangeLength die Länge des zurückgegebenen Ausschnitts
// und TotalSize die Gesamtgröße des Objekts.
type ObjectStream struct {
	Body        io.ReadCloser
	TotalSize   int64
	RangeStart  int64 // 0 bei Vollabruf
	RangeLength int64 // == TotalSize bei Vollabruf
	ContentType string
	ETag        string
}

// ListOptions begrenzt das Auflisten von Objekten unter einem Präfix (für GC, Backup, Verify, Migration).
type ListOptions struct {
	Prefix    string
	AfterKey  string
	MaxKeys   int // 0 => Adapter-Standard (z. B. 1000)
}

type ListPage struct {
	Objects    []ObjectInfo
	NextCursor string // Letzter Schlüssel für Folgeseite; leer wenn Ende erreicht
	Truncated  bool
}

// BlobStore ist die minimale, providerneutrale Schnittstelle für unveränderliche Binärobjekte.
type BlobStore interface {
	// Put speichert ein neues Objekt per Streaming aus r.
	// Erwartet exakt opts.Size Bytes und verifiziert während des Schreibens bzw. serverseitig
	// die SHA-256-Prüfsumme. Schlägt mit ErrAlreadyExists fehl, wenn opts.IfNotExists gesetzt ist
	// und der Schlüssel bereits existiert (sofern vom Backend unterstützt; siehe Abschnitt 2.4).
	Put(ctx context.Context, key string, r io.Reader, opts PutOptions) (ObjectInfo, error)

	// Stat liest Metadaten ohne Nutzdaten zu übertragen (z. B. Existenz-/Größenprüfung, HEAD).
	Stat(ctx context.Context, key string) (ObjectInfo, error)

	// Open öffnet den vollständigen Objektstream.
	Open(ctx context.Context, key string) (ObjectStream, error)

	// OpenRange öffnet einen inklusiven Bytebereich für HTTP-Range-Requests (insbesondere PDF.js).
	// Ungültige oder außerhalb liegende Bereiche liefern ErrInvalidRange.
	OpenRange(ctx context.Context, key string, rng ByteRange) (ObjectStream, error)

	// Delete entfernt ein Objekt idempotent. Ein nicht vorhandener Schlüssel ist KEIN Fehler (nil).
	Delete(ctx context.Context, key string) error

	// ListPrefix listet gespeicherte Objekte lexikografisch unter einem validierten Präfix auf.
	// Genutzt für Projektlöschung, Konsistenzprüfung (verify), Orphan-GC und Storage-Migration.
	ListPrefix(ctx context.Context, opts ListOptions) (ListPage, error)

	// Close gibt lokale Ressourcen (z. B. os.Root-Handle, idle HTTP-Verbindungen) geordnet frei.
	Close() error
}
```

### 2.3 Begründung des Schnittstellenumfangs

| Methode | Warum enthalten? | Bewusst weggelassen |
| --- | --- | --- |
| `Put` | Einheitliches Streaming-Schreiben mit exakter Länge (`Size`) und `SHA256`. Da der Medienservice Uploads zuvor in einem begrenzten lokalen Staging-Spool validiert und hasht, sind `Size` und `SHA256` vor `Put` immer bekannt — das erlaubt S3-Single-`PutObject` ohne unbekannte Chunked-Trailer-Probleme bei Non-AWS-S3-Providern! | Kein Multipart-Upload-Management im Interface (kann im S3-Adapter intern transparent ab konfigurierbarer Schwelle, z. B. > 64 MiB, genutzt werden; im MVP liegt das Upload-Limit bei 50 MiB, sodass ein einzelnes `PutObject` ausreicht). |
| `Stat` | Prüft Existenz und Größe ohne Download (Wiederanlauf-Recovery, `verify`, `HEAD`-Support, Konsistenzprüfung). | Kein `SetMetadata` / `PatchTags`: Fachmetadaten gehören ausschließlich nach SQLite. |
| `Open` & `OpenRange` | Getrennt von `Open` für klare Typsicherheit bei `200 OK` vs. `206 Partial Content`. Vermeidet `io.ReadSeeker`-Zwang über das Netzwerk (ein S3-Objekt ist kein seekbarer Dateideskriptor). | Kein `PresignURL` im Kern-Interface (Auslieferung erfolgt im MVP über die Go-API; siehe [Sicherheitskonzept](media-security-and-privacy.md#4-api-streaming-vs-signierte-urls)). |
| `Delete` | Idempotentes Einzel-Löschen für Medienlöschung und Journal-Recovery (`404`/`ErrNotExist` → `nil`). | Kein `DeletePrefix` als Einzelmethode, weil S3 kein atomares Verzeichnis-Delete kennt; stattdessen baut der Medienservice `DeletePrefix` explizit auf `ListPrefix` + wiederholbarem `Delete` auf (einheitlich für beide Adapter). |
| `ListPrefix` | Zwingend nötig für: (1) Projektlöschung (`media/<project-id>/`), (2) `storage verify`, (3) Orphan-Bereinigung, (4) Storage-Migration Lokal↔S3. | Keine komplette S3-Bucket-Verwaltung (`CreateBucket`, ACLs, Bucket Policies, Lifecycle) — Bucket-Provisionierung ist Infrastrukturaufgabe. |

### 2.4 Fehlerklassifikation (Sentinel-Fehler)

Alle Adapter bilden interne OS-Fehler (`os.ErrNotExist`, `syscall.ENOSPC`, `syscall.EACCES`) und S3-HTTP-/API-Fehler (`NoSuchKey`, `404`, `412 PreconditionFailed`, `416 InvalidRange`, `403 AccessDenied`, `500/503/SlowDown`, Netzwerk-Timeouts) auf eine kleine, stabile Menge von Sentinel-Fehlern ab:

| Fehler | Bedeutung | Typische HTTP- / Betriebsreaktion |
| --- | --- | --- |
| `ErrInvalidKey` | Schlüssel verstößt gegen strenges Grammatikmuster (keine `..`, führende `/`, Backslashes, Steuerzeichen, nur erlaubte Präfixe/Zeichen) | Interner Programmier-/Konfigurationsfehler (`500 internal_error`), niemals Dateizugriff |
| `ErrNotFound` | Objekt existiert nicht im Storage (`ENOENT` / S3 `404`/`NoSuchKey`) | Bei bekanntem SQLite-Datensatz: `409 media_unavailable` (+ Betriebsdiagnose); bei `Delete`: intern als Erfolg (`nil`) normalisiert |
| `ErrAlreadyExists` | `Put` mit `IfNotExists: true` traf auf ein bereits existierendes Objekt (`EEXIST` / S3 `412 PreconditionFailed`) | Bei identischer `SHA256` & Größe in Recovery prüfbar; bei neuem Upload: Schutz vor Überschreiben (`500`/Abwehr) |
| `ErrInvalidRange` | Bytebereich ungültig oder `Start >= TotalSize` | HTTP `416 Range Not Satisfiable` mit `Content-Range: bytes */<total>` |
| `ErrSizeMismatch` | Gelieferter Stream wich von `opts.Size` ab | Abbruch, temporäre Datei verwerfen, kein DB-Commit |
| `ErrChecksumMismatch` | Berechnete SHA-256 wich von `opts.SHA256` ab | Abbruch, korruptes Ziel verwerfen, Integritätsalarm |
| `ErrPermission` | Fehlende FS-Rechte oder ungültige S3-Credentials / Bucket-Policy (`403`) | `503 temporarily_unavailable` / Startdiagnose (Credentials redigiert loggen!) |
| `ErrTransient` | Netzwerkfehler, Timeout, S3 `503`/`500`/`SlowDown`, vorübergehender I/O-Fehler | Wiederholbar im Journal-Worker / HTTP `503 temporarily_unavailable` |
| `ErrCanceled` | `context.Canceled` oder `context.DeadlineExceeded` vom Aufrufer | Sauberer Stream-Abbruch; keine Fehlmeldung als Korruption, Recovery über Journal |

### 2.5 Semantikvergleich: Lokales Dateisystem vs. S3 Object Storage

| Aspekt | Lokales Dateisystem (`os.OpenRoot`) | S3-kompatibler Object Storage (AWS SDK v2) | Konsequenz für Radix |
| --- | --- | --- | --- |
| **Atomares Schreiben** | Schreiben in Temp-Datei im selben Dateisystem + `Sync()` + `Rename()` (bzw. `Hardlink`/`O_EXCL`) + Parent-Dir-`Sync()` | `PutObject` ist auf Objektebene atomar: ein Objekt ist entweder vollständig sichtbar oder gar nicht | `LocalFSAdapter.Put` kapselt Temp-Datei + `fsync` + atomare Zielerzeugung **intern**. Die Fachschicht sieht bei beiden Adaptern denselben atomaren `Put`-Vertrag. |
| **Überschreibschutz (`PutIfAbsent`)** | Strikt lokal durchsetzbar (`O_CREATE\|O_EXCL` oder Link/Rename-Guard unter Projekt-Mutex) | `If-None-Match: "*"` wird von AWS S3, SeaweedFS `4.60`, R2 und Hetzner unterstützt — **jedoch von Garage ignoriert!** | Dreifache Absicherung im Produktivbetrieb: (1) Schlüssel enthalten frische UUIDv7, (2) das Dateijournal koordiniert jede Schlüsselvergabe exklusiv über SQLite, (3) `S3Adapter` sendet in den produktiven Modi `auto`/`strict` verbindlich `If-None-Match: "*"` (atomare serverseitige Ablehnung mit `412`). Ein ungeprüfter `off`-Modus wird abgelehnt. Der Modus `head_guard` (`HeadObject` vor `PutObject` mit prozesslokaler Sperre) bietet **keine** atomare serverseitige Absicherung gegen parallele/externe Schreiber und ist **nicht für den produktiven Einsatz freigegeben**. |
| **Verzeichnisse & Präfixe** | Echte hierarchische Verzeichnisse; `MkdirAll` nötig; leere Verzeichnisse nach `Delete` ggf. aufräumen | Flacher Key-Namespace; `/` ist nur Namensbestandteil; keine leeren Verzeichnisse | Fachschicht arbeitet nur mit logischen Präfixen (`media/<project-id>/`). `LocalFSAdapter` legt Unterverzeichnisse transparent an und entfernt leere Projektordner beim Aufräumen. |
| **Umbenennen / Verschieben** | `os.Root.Rename` ist O(1) innerhalb desselben FS | **Kein atomares Rename** (nur `CopyObject` + `DeleteObject`, nicht atomar, O(Größe)) | **Verzicht auf `Rename` im `BlobStore`-Interface.** Staging/Validierung geschieht immer lokal im Temp-Spool der Go-Instanz; erst das validierte Objekt wird einmalig auf den finalen Schlüssel geschrieben. |
| **HTTP Range Requests** | `file.Seek(start)` + `io.LimitReader(file, length)` über `os.File` | `GetObject` mit `Range: bytes=start-end` → S3 streamt direkt den angeforderten Teilbereich | Beide Adapter bedienen `OpenRange` effizient ohne Lesen der Gesamtdatei. |
| **Löschen (`Delete`)** | `os.Root.Remove` liefert `fs.ErrNotExist`, wenn bereits gelöscht | `DeleteObject` liefert bei nicht existentem Schlüssel `204 No Content` (idempotent) | `LocalFSAdapter.Delete` mappt `fs.ErrNotExist` auf `nil` → **identische Idempotenz**. |
| **Prüfsummen** | `LocalFSAdapter` berechnet SHA-256 via `io.TeeReader` während des Streamens in die Temp-Datei und prüft vor Veröffentlichung | `PutObject` mit `ChecksumAlgorithm: SHA256` + `ChecksumSHA256` (base64); Vorsicht bei Non-AWS-S3 mit SDK-Defaults (`RequestChecksumCalculationWhenRequired`!) | Radix berechnet SHA-256 immer eigenständig in Go während des Upload-Spools **und** verifiziert im `LocalFSAdapter` vor Zielübernahme sowie im `S3Adapter` optional über `Content-MD5`/SHA-256-Header gemäß Provider-Kompatibilität. |
| **Konsistenz nach Write/Delete** | Sofort lokal sichtbar (nach `fsync` auch crash-sicher) | Moderne S3-Implementierungen (AWS S3, SeaweedFS Filer, Garage) bieten Strong Read-after-Write-Consistency für `Put`/`Delete` | Trotz starker Konsistenz können Netzwerk-Timeouts zu **unklarem Ausgang** führen → Auflösung über `Stat` + `file_journal` (siehe [ADR 0014](decisions/0014-medienkonsistenz-und-dateijournal.md)). |
| **Konkurrierende Operationen** | Paralleles Lesen desselben unveränderlichen Objekts sicher; Delete während aktivem Open auf POSIX sicher (Inode bleibt bis Close), auf Windows kann `Remove` bei offenem Handle fehlschlagen (`ERROR_SHARING_VIOLATION`) | Paralleles Lesen sicher; `DeleteObject` während aktivem `GetObject` stört laufenden Stream in der Regel nicht | Auf Windows muss der Delete-Worker im `file_journal` bei transientem Sharing-Fehler (`ErrTransient`) wiederholbar nachziehen. Backup-Delete-Lease schützt zusätzlich vor vorzeitigem Löschen. |
| **Kontextabbruch & Timeouts** | Datei-I/O in Go prüft `ctx.Err()` zwischen Chunk-Kopien (32–64 KiB Puffer) | HTTP-Request bricht sofort bei `ctx.Done()` ab; konfigurierbare Timeouts je Operation (`Stat`/`Delete` kurz, `Put`/`Open` größenabhängig) | Einheitliches Chunked-Copy mit Kontextprüfung im `LocalFSAdapter`; angepasste HTTP-Deadlines im Server für große Medien. |

---

## 3. Bewertung und Auswahl der Speichertechnologien

Bewertungsgrundlage ist die aktuelle offizielle Dokumentation (Stand Ende 2026 / Januar 2027) für den Zielbetrieb von Radix (1–10 Nutzer, Local-first, einfach wartbar, ARM64- & AMD64-kompatibel).

### 3.1 Kandidaten im Detail

#### A. Lokales Dateisystem mit Go-Standardbibliothek (`os.OpenRoot`)
- **Stand & Wartung:** Kernbestandteil der Go-Standardbibliothek (`os.Root`, eingeführt in Go 1.24, ausgebaut in Go 1.25/1.26 mit `MkdirAll`, `RemoveAll`, `Rename`, `Lstat`, `OpenFile`). Radix baut mit Go `1.26.12` (`CGO_ENABLED=0`) und nutzt `os.OpenRoot` bereits produktiv für das Datenverzeichnis ([apps/api/internal/app/storage.go](../apps/api/internal/app/storage.go)).
- **Lizenz:** BSD-3-Clause (Go Stdlib), keinerlei Zusatzabhängigkeiten.
- **Betrieb & Ressourcen:** Null externe Prozesse, null Netzwerk-Overhead, voller Offline-Betrieb auf macOS, Linux und Windows (AMD64/ARM64).
- **Sicherheit:** Betriebssystemnahe Durchsetzung gegen `../`-Traversal und Symlink-Escapes (TOCTOU-sicher durch `openat2`/`O_NOFOLLOW`-Mechanismen).
- **Bewertung:** **Zwingender Standard für Betriebsart 1 (Desktop) und vollwertige Option für einfache Single-Server-Setups.**

#### B. AWS SDK for Go v2 (`github.com/aws/aws-sdk-go-v2/service/s3`)
- **Stand & Wartung:** Offizielles, aktiv gepflegtes AWS-Go-SDK. Stand 31. Dezember 2026 ist `service/s3` bei **`v1.119.6`**; das modulare Design erlaubt es, ausschließlich die benötigten Teilmodule (`aws`, `config`, `credentials`, `service/s3`) einzubinden, ohne andere AWS-Dienste in das Binary zu ziehen.
- **Lizenz:** Apache-2.0 (kompatibel mit GPLv3 sowie permissiven Lizenzen).
- **Wichtige Kompatibilitätserkenntnis (2025/2026):** Seit `service/s3 v1.73.0` aktiviert das SDK standardmäßig `RequestChecksumCalculation: WhenSupported` und sendet AWS-spezifische Trailer-/CRC32-Header (`STREAMING-UNSIGNED-PAYLOAD-TRAILER`), die von mehreren Non-AWS-S3-Anbietern abgelehnt werden. **Verbindliche Gegenmaßnahme im Radix-`S3Adapter`:** Standardmäßig `o.RequestChecksumCalculation = aws.RequestChecksumCalculationWhenRequired` und `o.ResponseChecksumValidation = aws.ResponseChecksumValidationWhenRequired` setzen sowie `o.BaseEndpoint` und `o.UsePathStyle` explizit konfigurierbar machen. Die SHA-256-Integrität prüft Radix ohnehin Ende-zu-Ende selbst (und kann bei unterstützenden Providern optional `ChecksumAlgorithmSHA256` zusätzlich aktivieren).
- **Alternative `minio-go`:** Bewusst **nicht** bevorzugt — höhere Bindung an MinIO-Konventionen, während AWS SDK for Go v2 der De-facto-Standard gegen alle S3-kompatiblen Dienste (AWS S3, SeaweedFS, Garage, Cloudflare R2, Hetzner, Scaleway, Backblaze B2) ist.
- **Bewertung:** **Empfohlene Go-Client-Bibliothek für den `S3Adapter` in Etappe 4.8.4** (erst in 4.8.4 in `apps/api/go.mod` aufnehmen; nicht schon in 4.8.1–4.8.3!).

#### C. SeaweedFS (bevorzugter Kandidat für selbst gehosteten lokalen S3-Dienst)
- **Projektaktivität & Wartbarkeit:** Sehr aktiv auf GitHub (`seaweedfs/seaweedfs`), kontinuierliche Releases (aktuell `4.x`-Reihe, z. B. `4.60`). In Go geschrieben, breite Produktivnutzung.
- **Lizenz & Weiterverteilung:** **Apache-2.0** im Kern-Repository (inkl. Filer, Volume, Master, S3-Gateway und `weed mini`). Keine Copyleft-Einschränkung beim Hosting oder bei der Kombination mit anderen Diensten. *(Hinweis: Es existieren separate Enterprise-Angebote; Radix nutzt ausschließlich die freie Apache-2.0-Distribution.)*
- **Docker- & ARM64-Unterstützung:** Offizielles Multi-Arch-Image `chrislusf/seaweedfs` mit nativer Unterstützung für `linux/amd64` und `linux/arm64` (Apple Silicon, Raspberry Pi, ARM-VPS).
- **Single-Node-Betrieb & Betriebsaufwand:** Mit **`weed mini -dir=/data`** startet ein **einzelner leichtgewichtiger Prozess** (Master + Volume + Filer + S3-Gateway auf Port `8333`) ohne manuelle Cluster-Layout-Initialisierung. Initiale Zugangsdaten (`AWS_ACCESS_KEY_ID`, `AWS_SECRET_ACCESS_KEY`) und Default-Bucket (`S3_BUCKET`) lassen sich direkt über Umgebungsvariablen oder Konfigurationsdatei bereitstellen — ideal für ein einfaches `docker-compose.yml` und reproduzierbare Integrationstests!
- **Ressourcenbedarf (1–10 Nutzer):** Sehr gering im `weed mini`-Modus (typisch ~50–150 MiB RAM im Leerlauf/Kleingruppenbetrieb, kaum CPU-Last, lokale Volume-Dateien).
- **S3-Kompatibilität für Radix-Operationen:**
  - `PutObject` / `GetObject` / `HeadObject` / `DeleteObject` / `ListObjectsV2`: vollständig unterstützt.
  - **Byte-Range-Requests (`Range: bytes=…`):** Effizient unterstützt (direkter Seek in die interne Needle-Map der Volume-Dateien ohne Vollscan).
  - **Conditional Writes (`If-None-Match: *`):** Unterstützt (über Filer-Metadatenprüfung → `412 Precondition Failed`).
  - **Path-Style-Adressierung:** Nativ unterstützt (`http://seaweedfs:8333/<bucket>/<key>`).
- **Persistenz & Sicherung:** Alle Daten liegen gebündelt unter `-dir=/data` (ein einzelnes persistentes Docker-Volume). Konsistente Sicherung auf Anwendungsebene erfolgt bei Radix ohnehin providerunabhängig über die `BlobStore`-Schnittstelle (Backup-Koordinator liest über `Open` + prüft SHA-256).
- **Sicherheitskonfiguration:** S3-IAM-Konfiguration (Access Key / Secret Key mit bucket-beschränkten Aktionen `Read`, `Write`, `List`), Bindung nur im internen Docker-Netzwerk (kein öffentlicher Port nach außen!), TLS bei Netzwerkbetrieb über Reverse Proxy oder natives S3-TLS.

#### D. Garage (Deuxfleurs, mögliche Alternative)
- **Projektaktivität & Wartbarkeit:** Aktiv gepflegtes Open-Source-Projekt von Deuxfleurs (Rust), aktuelle stabile Generation **`v2.6.0`** (November 2026, inkl. integrierter Web-Admin-UI).
- **Lizenz & Weiterverteilung:** **AGPLv3**. Für reines Self-Hosting unproblematisch; bei Modifikation und Betrieb als Netzwerkdienst greifen AGPLv3-Offenlegungspflichten.
- **Docker- & ARM64-Unterstützung:** Offizielle Multi-Arch-Images (`dxflrs/garage`) für `amd64` und `arm64`.
- **Single-Node-Betrieb & Betriebsaufwand:** Läuft sehr sparsam auf einem Knoten (`replication_factor = 1`, `db_engine = "sqlite"`), erfordert aber **auch im Single-Node-Betrieb zwingend eine mehrstufige manuelle Cluster-Initialisierung** (`garage node id` → `layout assign` → `layout apply` → `bucket create` → `key create` → `bucket allow`) sowie eine `garage.toml` mit `rpc_secret` und `admin_token`. Höherer Betriebs- und Test-Setup-Aufwand als `seaweedfs mini`.
- **Ressourcenbedarf (1–10 Nutzer):** Sehr niedrig (Rust-Binary, typisch ~30–100 MiB RAM).
- **S3-Kompatibilität für Radix-Operationen:**
  - `PutObject` / `GetObject` / `HeadObject` / `DeleteObject` / `ListObjectsV2` / `Range`: unterstützt.
  - **Wichtige Einschränkungen (offizielle Doku):**
    1. **`If-None-Match` auf `PutObject` wird architekturell NICHT unterstützt / ignoriert** (kein verteilter Konsens). Überschreibschutz muss daher im Client/Journal erzwungen werden.
    2. **Große Objekte:** Internes Block-Splitting (Default 1 MiB) skaliert bei sehr vielen Blöcken mit $O(n^2)$ im Metadaten-Update (bei 50 MiB MVP-Limit noch gut handhabbar, aber für spätere größere Medien/Archive zu beachten).
    3. **Fehlende/späte Versionierung** und fehlende objektbezogene ACLs.
- **Persistenz & Sicherung:** Zwei Verzeichnisse (`meta` + `data`), konsistente Anwendungssicherung über `BlobStore` funktioniert identisch.

### 3.2 Zusammenfassende Bewertungsmatrix

| Kriterium | Local FS (`os.OpenRoot`) | SeaweedFS (`weed mini`) | Garage (`v2.6`) | Externes Cloud-S3 |
| --- | --- | --- | --- | --- |
| **Betriebsart** | Desktop (Standard) & einfaches Self-Hosting | Self-Hosting (bevorzugt) & CI-Integrationstest | Self-Hosting (Alternative) | Cloud-Betrieb |
| **Aktivität & Wartung** | Go Stdlib (sehr hoch) | Sehr hoch (`4.x`) | Hoch (`v2.6.0`) | Anbieterabhängig |
| **Lizenz** | BSD-3-Clause | Apache-2.0 | AGPLv3 | Proprietär / SaaS |
| **Docker & ARM64** | Nicht benötigt | Nativ (`linux/arm64`, `amd64`) | Nativ (`linux/arm64`, `amd64`) | N/A (HTTPS-API) |
| **Single-Node-Aufwand** | Minimal (0 Config) | Gering (`weed mini` + Env) | Mittel (`garage.toml` + Layout-CLI) | Gering (Bucket + Key) |
| **RAM (1–10 Nutzer)** | ~0 MiB extra | ~50–150 MiB | ~30–100 MiB | 0 MiB lokal |
| **Range-Requests (PDF)** | Nativ (`Seek`+`Limit`) | Sehr gut (Needle-Map) | Gut (Block-Assembly) | Sehr gut |
| **`If-None-Match: *`** | Nativ (`O_EXCL`) | **Unterstützt** | **Nicht unterstützt** | Meist unterstützt |
| **Vendor Lock-in** | Keiner | Keiner (Standard-S3) | Keiner (Standard-S3) | Keiner (Standard-S3) |

### 3.3 Empfehlung

1. **Standard für Desktop-Installation:** `LocalFSAdapter` mit Go-Standardbibliothek (`os.OpenRoot`). Null Zusatzdienste, 100 % offline.
2. **S3-Client:** `S3Adapter` auf Basis von **AWS SDK for Go v2** (`service/s3`, `RequestChecksumCalculationWhenRequired`, `BaseEndpoint`, `UsePathStyle`).
3. **Bevorzugter lokaler S3-Kandidat (Self-Hosted & Integrationstests in 4.8.4):** **SeaweedFS (`weed mini`)** wegen Apache-2.0-Lizenz, minimalem Single-Node-Setup ohne manuelle Layout-Schritte, `If-None-Match`-Unterstützung und sauberem ARM64-Docker-Image.
4. **Abgrenzung zu Garage & externem Cloud-S3 (Stand 4.8.5):** Live-Prüfungen erfolgten ausschließlich gegen **SeaweedFS `4.60`**. Der `S3Adapter` verzichtet bewusst auf herstellerspezifische S3-Erweiterungen, jedoch gilt **ohne eigene Live-Prüfung weder eine vollständige Garage- noch eine Cloud-S3-Abnahme**. Für produktive S3-Umgebungen ist ein Anbieter mit serverseitig atomarem `If-None-Match: "*"` (`auto`/`strict`) erforderlich; `head_guard` bleibt experimentell und ist nicht für den produktiven Einsatz freigegeben.

---

## 4. Produktives Konfigurationsmodell und Betriebs-Schutzmechanismen (Etappe 4.8.4)

Die Konfiguration ist in `apps/api/internal/app/config.go`, `apps/api/internal/app/storage_guard.go` und `apps/api/internal/storage/s3.go` umgesetzt (CLI-Flags vor Umgebungsvariablen; Zugangsdaten ausschließlich per Umgebungsvariable, `*_FILE`-Secretdatei oder AWS-Standard-Credential-Chain — niemals als CLI-Flag, niemals in SQLite oder Logs):

| Variable / Flag | Standard | Zweck |
| --- | --- | --- |
| `--storage-backend` / `RADIX_STORAGE_BACKEND` | `local` | Aktives Backend: `local` (Desktop-Standard ohne Docker/S3) oder `s3` |
| `--data-dir` / `RADIX_DATA_DIR` | plattformspezifisch | Basis für `genealogy.db`, `tmp/`, lokale `blobs/`-Ablage, `storage-identity.json` und `radix.lock` |
| `--s3-endpoint` / `RADIX_S3_ENDPOINT` | *(leer)* | Custom S3-Endpunkt (z. B. `http://127.0.0.1:8333` oder `https://s3.eu-central.example`) |
| `--s3-region` / `RADIX_S3_REGION` | `us-east-1` | S3-Region für SigV4-Signierung |
| `--s3-bucket` / `RADIX_S3_BUCKET` | *(Pflicht bei `s3`)* | Privater Bucket-Name |
| `--s3-prefix` / `RADIX_S3_PREFIX` | *(leer)* | Optionaler Schlüsselpräfix im Bucket (z. B. `radix-prod/`) |
| `--s3-path-style` / `RADIX_S3_PATH_STYLE` | `true` bei Custom Endpoint, sonst `false` | Erzwingt Path-Style-Adressierung (`<endpoint>/<bucket>/<key>`) |
| `--s3-allow-insecure-http` / `RADIX_S3_ALLOW_INSECURE_HTTP` | `false` | Nur explizit für lokale/interne Endpunkte (`127.0.0.1`, `localhost`, RFC1918/Docker-Intern; Link-Local wie `169.254.169.254` bleibt ausgeschlossen); entfernte Endpunkte erzwingen stets `https://` mit TLS 1.2+ |
| `RADIX_S3_ACCESS_KEY_ID[_FILE]` / `RADIX_S3_SECRET_ACCESS_KEY[_FILE]` / `RADIX_S3_SESSION_TOKEN[_FILE]` | *(oder AWS Default Chain)* | Zugangsdaten ausschließlich per Env/Secretdatei/IAM-Rolle (niemals CLI-Flag, niemals geloggt oder in SQLite gespeichert) |
| `--s3-conditional-writes` / `RADIX_S3_CONDITIONAL_WRITES` | `auto` | `auto`/`strict`: produktiv, erzwingt serverseitiges `If-None-Match: "*"`. `head_guard`: **experimentell / nicht produktiv freigegeben** (prozesslokale Sperre + `HeadObject` vor `PutObject`; keine atomare Absicherung gegen externe Schreiber). Ungeprüftes `off` wird abgelehnt. |
| `RADIX_S3_REQUEST_TIMEOUT` / `RADIX_S3_TRANSFER_TIMEOUT` | `30s` / `5m` | Kontrollierte Timeouts für Metadaten- (`Stat`/`Delete`/`ListPrefix`/`HeadBucket`) bzw. Streaming-Operationen (`Put`/`Open`/`OpenRange`) |

**Startprüfung und Storage-Switch-Guard (vor HTTP-Readiness):**
1. Vor Freigabe des HTTP-Listeners prüft Radix das gewählte Backend (`LocalFS`: `os.OpenRoot`; `S3`: Endpunkt-/TLS-Validierung + `HeadBucket`). Bei einem S3-Fehler startet Radix **nicht** und fällt **niemals** stillschweigend auf einen leeren lokalen Speicher zurück.
2. In `<data-dir>/storage-identity.json` (`0600`) speichert Radix ausschließlich nicht-geheime Ziel-Fingerprints (Backend + gehashter Ziel-Fingerprint aus normalisiertem Endpunkt, Region, Bucket und Präfix ohne Credentials). Ein unbemerkter Wechsel zwischen `local` und `s3` oder auf eine andere Region, einen anderen Bucket oder Präfix wird beim Start abgelehnt. Bei erstmaliger Bindung an eine bestehende Datenbank ohne `storage-identity.json` verifiziert Radix eine Stichprobe von bis zu 5 vorhandenen Medienreferenzen (älteste/neueste `available`-Schlüssel) per `Stat` und blockiert bei offenen `file_journal`-Einträgen eine unbestätigte Bindung für **beide** Backends.
   - **Grenze der Stichprobenprüfung:** Die Start-Stichprobe schützt schnell vor einer versehentlichen Verbindung auf einen leeren oder falschen Speicher, ersetzt aber **keine** vollständige Bestands- oder Prüfsummenprüfung aller Dateien (diese gehört zur späteren Wartungsfunktion `storage verify`). Ein echter Speicherwechsel bleibt der gesonderten Migrationsfunktion vorbehalten.
3. Das reproduzierbare SeaweedFS-Single-Node-Setup (`chrislusf/seaweedfs:4.60`, Apache-2.0, AMD64/ARM64) liegt unter [deploy/seaweedfs/](../deploy/seaweedfs/README.md). Hinweis zum Container-Neustart: Nach einem `docker restart` meldet SeaweedFS `/readyz` und `HeadBucket` bereits nach ~1 s bereit, während die interne Volume-Zuweisung (`assign volume`) für erste `PutObject`-Schreibvorgänge wenige Sekunden Aufwärmzeit benötigen kann; die Standard-Timeouts (`30s`/`5m`) fangen dies ab.
