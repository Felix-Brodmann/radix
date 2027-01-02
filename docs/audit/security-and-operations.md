# Threat Model, Sicherheit, Datenschutz & Betriebskonzept

Dieses Dokument konkretisiert das pragmatische Threat Model (§13), die minimalen Sicherheitsanforderungen für Etappe 4, die technischen Datenschutzmaßnahmen (§14) sowie das SQLite-Betriebs-, Backup- und Wiederherstellungskonzept (§15).

---

## 1. Pragmatisches Threat Model (§13)

Radix ist im Erstbetrieb eine **lokale Einzelbenutzer-Anwendung** (Go-Binary auf `127.0.0.1` + Standardbrowser) und später optional eine **selbst gehostete Kleingruppen-Anwendung** (1–10 Nutzer, eine Instanz hinter HTTPS-Reverse-Proxy). Auch der lokale Loopback-Betrieb ist **nicht automatisch sicher**, weil der Browser des Nutzers gleichzeitig beliebige fremde Websites ausführt, die Anfragen an `127.0.0.1:<port>` stellen oder DNS-Rebinding versuchen können.

### 1.1 Vertrauensgrenzen und Angriffsflächen

| Betriebs-/Vorgangsbereich | Vertrauensgrenze | Hauptbedrohungen |
| --- | --- | --- |
| **Lokaler Einzelbenutzerbetrieb** | Lokaler OS-Nutzer & Dateisystem gelten als vertrauenswürdig; **fremde Browser-Tabs und fremde Websites gelten als nicht vertrauenswürdig**. | Cross-Site-Zugriff fremder Websites auf `127.0.0.1` (CSRF, DNS Rebinding, fehlende Host-/Origin-Prüfung), Port-Scanning/Zugriff lokaler fremder Browser-Profile. |
| **Optionaler Serverbetrieb (Etappe 8)** | HTTPS-Reverse-Proxy → Go-App; authentifizierte Benutzer sind auf ihre zugewiesenen Projekte begrenzt. | Unautorisierte Zugriffe, IDOR/BOLA über Projektgrenzen, Session-Hijacking, Brute-Force, fehlende Autorisierung bei Medien-Downloads. |
| **Import fremder Dateien (Etappe 6)** | Jede GEDCOM-/GEDZIP-Datei ist **untrusted Input**. | Dekompressionsbomben (ZIP-Bomben), Pfadmanipulation (`../`, Symlinks, Drive-Letters), Ressourcenerschöpfung (RAM/CPU/Disk), XSS durch HTML in GEDCOM-7-Notizen (`MIME text/html`), ungültige Kodierungen. |
| **Export vertraulicher Daten (Etappe 6)** | Ausgegebene Dateien verlassen die Zugriffskontrolle von Radix unwiderruflich. | Unbeabsichtigte Offenlegung lebender Personen, privater Forschungsnotizen, interner Dateipfade, fremder Importoriginale oder Audit-/Benutzerdaten. |
| **Medienverarbeitung (Etappe 4.8)** | Hochgeladene Scans/PDFs/Bilder sind **untrusted Input**. | MIME-Spoofing, SVG/HTML-XSS bei Inline-Auslieferung, Path Traversal über Dateinamen, Symlink-Escape aus dem Datenverzeichnis, Speichererschöpfung (Decompression Bombs in PNG/TIFF). |
| **Native Backups (Etappe 6/7)** | Backup-Archive enthalten die gesamte SQLite-DB inkl. aller Projekte, Audit und privater Originale. | Unverschlüsselte Ablage an unsicheren Orten, manipulierte Restore-Archive (Zip-Slip), Inkonsistenz zwischen DB und Medienbestand, ungewolltes Überschreiben produktiver Daten. |

### 1.2 Bedrohungs- und Gegenmaßnahmen-Matrix

| Bedrohung | Relevanz | Konkrete Gegenmaßnahme in Radix | Etappe |
| --- | --- | --- | --- |
| **Zugriff fremder Websites auf Loopback-Server / CSRF** | **Kritisch** | Serverseitiges `HttpOnly; SameSite=Strict` Sitzungscookie (`radix_session`), erzeugt über einmaligen, kurzlebigen Launch-Token (siehe [ADR 0012](../decisions/0012-sicherheit-und-lokale-sitzung.md)). Zusätzlich bei **allen** nicht-idempotenten Methoden (`POST`, `PUT`, `DELETE`, inkl. Upload & Merge-Preview): exakter Vergleich des `Origin`-Headers gegen die zulässige App-Origin (`http://127.0.0.1:<port>` bzw. konfigurierte HTTPS-Origin); fehlender `Origin` → `403 origin_denied`. Ergänzend `Sec-Fetch-Site` prüfen (`same-origin` oder `none`). | **4.1** |
| **DNS Rebinding & unzulässige Host-Header** | **Kritisch** | Strenge `Host`-Header-Allowlist als erste HTTP-Middleware: im Lokalmodus ausschließlich `127.0.0.1:<port>` (bzw. `[::1]:<port>`), niemals beliebige Hostnamen (auch nicht `*.localhost` ohne Freigabe). Jeder andere `Host` → sofort `403`/`421` vor Router und Cookie-Ausgabe. | **4.1** |
| **CORS-Fehlkonfiguration** | **Hoch** | **Kein** `Access-Control-Allow-Origin: *`, keine permissiven CORS-Header. Frontend und API laufen stets same-origin (`go:embed` in Produktion, Vite-Proxy im Dev-Modus). | **4.1** |
| **Unautorisierte Zugriffe / Session-Klau** | **Hoch** | Krypto-Zufalls-Token (`crypto/rand`, 256 Bit) in `radix_session`; im Servermodus zusätzlich `Secure`, Session-Ablauf und Rotation bei Login; `Cache-Control: no-store` auf allen `/api/v1/*`-Antworten. | **4.1 / 8** |
| **Projektübergreifende Zugriffe & IDOR / BOLA** | **Hoch** | Doppelte Absicherung: (1) Go-Middleware/Service prüft für jede Anfrage Sitzung + Projektmitgliedschaft + Mindestrolle (`x-radix-role`), fremde/unbekannte `treeId` liefert `404 not_found`; (2) jeder SQL-Query und jeder zusammengesetzte SQLite-FK bindet `project_id` hart. | **4.3** |
| **SQL-Injection** | **Hoch** | Ausschließlich parametrisierte Abfragen (`sqlc` und gebundene Parameter in handgeschriebenen Queries); kein String-Konkatenieren von Nutzereingaben in SQL. | **4.2** |
| **Cross-Site Scripting (XSS)** | **Hoch** | React-Standard-Escaping ohne `dangerouslySetInnerHTML`; Forschungsnotizen und GEDCOM-7-`text/html`-Notizen werden als Plaintext gerendert; strikte Content-Security-Policy (`default-src 'self'; script-src 'self'; object-src 'none'; base-uri 'none'; frame-ancestors 'none'`). | **4.1 / 5 / 6** |
| **Unsichere Medieninhalte (SVG/HTML/PDF/Korrupt)** | **Hoch** | Zulässige Allowlist aus REST 1.0.0: JPEG, PNG, WebP, TIFF, PDF, `text/plain` (kein SVG, kein HTML!). Serverseitige Magic-Byte- und Strukturprüfung (inkl. Bildabmessungslimits gegen Pixel-Flooding); Auslieferung über `GET /media/{id}/content` zwingend mit `Content-Disposition: attachment`, `X-Content-Type-Options: nosniff`, gespeichertem MIME-Typ und `Cache-Control: no-store`. | **4.8** |
| **Pfadmanipulation, Symlinks, unsichere Dateinamen** | **Hoch** | Server generiert interne Pfade ausschließlich als `media/<project-uuid>/<media-uuid>` (durch SQLite-`CHECK` zusätzlich erzwungen). Originaldateinamen bleiben bereinigte Metadaten (max. 255 Zeichen, Basisname ohne Steuerzeichen/`/`/`\`). Dateizugriffe im Go-Backend nutzen `os.OpenRoot` (Go 1.24+), um Symlink- und `../`-Ausbrüche auf Betriebssystemebene zu verhindern. | **4.8 / 6** |
| **GEDZIP-Dekompressionsbomben & Ressourcenerschöpfung** | **Hoch** | Harte HTTP-Body-Limits (`512 KiB` JSON, `51 MiB` Medien-Upload, `128 MiB` `.ged`, `512 MiB` `.gdz`); `archive/zip`-Prüfung auf Eintragszahl (≤ 10.000), unkomprimierte Einzel-/Gesamtgröße (≤ 128 MiB / 2 GiB), Expansionsverhältnis (≤ 200:1 ab 1 MiB), keine Symlinks, keine doppelten Pfade; Graph-Budget (50.000 Kanten / 500 ms) und Such-Budget (50.000 Kandidaten). | **4.1 / 4.8 / 6** |
| **Unbeabsichtigte Offenlegung privater Daten** | **Hoch** | `Cache-Control: no-store`; konservative Export-Vorgaben (lebende/unklare Personen, Originale, Notizen, interne UUIDv7, Audit und Dateipfade bleiben standardmäßig ausgeschlossen); `viewer` erhält keine sensiblen Auditdetails (R-02 klären). | **4.3 / 6** |
| **Unsichere Fehlerantworten** | **Mittel** | Zentraler HTTP-Fehleradapter mappt alle DB-/IO-/Decode-Fehler auf RFC-9457-`Problem` mit festem `ProblemCode`. Keine SQL-Meldungen, Dateisystempfade oder Stacktraces in HTTP-Antworten; detaillierte Diagnose nur im lokalen Serverlog ohne sensible Nutzlasten. | **4.1** |
| **Manipulierte Importdateien** | **Mittel** | Strikte Dekodierung (kein stilles `U+FFFD`), begrenzter Zeilenleser (`1 MiB`), max. Verschachtelungstiefe (64), Staging vor Commit, Vorschau + ausdrückliche Bestätigung vor jedem DB-Write. | **6** |

---

## 2. Minimale verbindliche Sicherheitsanforderungen ab Etappe 4 (§13)

Bereits beim **ersten startbaren Go-Backend in Etappe 4** (nicht erst in Etappe 7 oder 8!) müssen folgende sechs Sicherheitsbausteine aktiv und automatisiert getestet sein:

1. **Loopback-Bindung als Standard:** Server bindet im Lokalmodus ausschließlich an `127.0.0.1:<port>` (niemals `0.0.0.0` ohne expliziten Headless-Server-Flag ab Etappe 8).
2. **`Host`-Header- & `Origin`/`Sec-Fetch-Site`-Middleware (ab 4.1):** Lehnt fremde `Host`-Header sofort ab; prüft bei allen `POST`/`PUT`/`DELETE`-Anfragen den exakten `Origin`-Header und weist fehlende oder abweichende Origins mit `403 origin_denied` ab. Keine CORS-Wildcards.
3. **Lokale Sitzung (`radix_session`, ab 4.1 gemäß ADR 0012):** Alle `/api/v1/*`-Endpunkte verlangen das gültige `HttpOnly; SameSite=Strict`-Cookie; ohne gültiges Cookie → `401 session_required` + `WWW-Authenticate: Session realm="Radix"`. Keine ungeschützte „Localhost-Bypass“-Hintertür!
4. **Harte HTTP- & Header-Hygiene (ab 4.1):** `http.MaxBytesReader` (`512 KiB` JSON, `51 MiB` Multipart-Medien), `Cache-Control: no-store` auf allen API-Antworten, `X-Content-Type-Options: nosniff`, restriktive CSP für eingebettete UI-Assets, typisierte 404/405-API-Fehler (kein SPA-Fallback für `/api/*`), keine internen Fehlertexte im Body.
5. **Serverseitige Projektisolation & Rollenprüfung (ab 4.3):** Jede Anfrage unter `/trees/{treeId}/...` prüft Akteur → Mitgliedschaft → Mindestrolle (`x-radix-role`) innerhalb derselben Datenbanksicht; unberechtigte `treeId` ergibt `404 not_found`, unzureichende Rolle `403 permission_denied`.
6. **Sichere Medienverarbeitung (ab 4.8):** `os.OpenRoot` auf das Projekt-Medienverzeichnis, serverseitige Pfadgenerierung, Magic-Byte- und Formatprüfung für die 6 erlaubten MIME-Typen, `Content-Disposition: attachment` beim Download.

---

### Radix lokal · Umsetzung in Etappe 4.1

Der Listener akzeptiert ausschließlich IPv4-Loopback. Die Host-Allowlist enthält den tatsächlich gebundenen Port. Die Start-URL mit Einmal-Token gilt 120 Sekunden und wird atomar eingelöst. Das prozessgebundene Cookie ist hostgebunden und trägt `Path=/`, `HttpOnly` und `SameSite=Strict`. Der `303` führt auf `/`. Die Seite selbst und ihre statischen Assets können vor der Anmeldung geladen werden. Die Fach-API prüft jede Anfrage auf die Sitzung. Der lokale HTTP-Betrieb verwendet das Cookie gemäß ADR ohne `Secure`. HTTPS im späteren Servermodus erfordert dieses Attribut. [ADR 0012](../decisions/0012-sicherheit-und-lokale-sitzung.md)

Der Launcher verwendet auf macOS `open`, auf Linux `xdg-open` und unter Windows `ShellExecuteW`. Der Link wird dem OS-Browseraufruf oder gezielt dem manuellen Launcher-Kanal übergeben und gehört zu den vertraulichen Laufzeitdaten. Betriebssystem, Prozesse desselben Benutzers und das Browserprofil liegen in der lokalen Vertrauensgrenze. Browser-Cookies sind hostgebunden, ihre Gültigkeit ist nicht auf einen TCP-Port beschränkt. Der Server prüft deshalb zusätzlich Origin und Fetch-Metadata. Die Test- und Diagnoseausgabe enthält keine echten genealogischen Daten oder Sitzungswerte.

API-Fehler benutzen RFC 9457, `Cache-Control: no-store` und `nosniff`. Die CSP erlaubt gebündelte Skripte und Fonts derselben Origin. Inline-Stile bleiben für React-Komponenten möglich. Einbettung in fremde Frames und Worker sind gesperrt. `/healthz` meldet lokal die HTTP-Bereitschaft mit `204`. JSON und der Medien-Upload-Transport sind auf 512 KiB bzw. 51 MiB begrenzt. HTML ist ungecacht, gehashte Vite-Assets sind unveränderlich cachebar.

Das private lokale Verzeichnis und eine Betriebssystem-Sperre auf `radix.lock` halten den späteren SQLite-Standort exklusiv. Der Dateiname bleibt als stabiler Sperranker bestehen. Das Betriebssystem gibt die Sperre bei Prozessende oder Absturz frei. Auf macOS und Linux prüft Radix Eigentümer und POSIX-Modus, auf Windows Eigentümer und NTFS-ACL. Die Datenbank und automatische Migrationen folgen in Etappe 4.2.

---

## 3. Datenschutz – Technische Maßnahmen vs. rechtliche Grenze (§14)

**Wichtige Abgrenzung:** Die folgenden Maßnahmen sind **technische Datenschutz- und Datensparsamkeitsmechanismen** (Privacy by Design). Sie stellen ausdrücklich **keine Rechtsberatung und keine Zertifizierung der DSGVO- oder sonstigen Rechtskonformität** dar. Die rechtliche Verantwortung für Erhebung, Speicherung, Weitergabe und Löschung personenbezogener Daten (insbesondere lebender Verwandter) liegt beim jeweiligen Betreiber/Nutzer.

- **Lebende Personen und unbekannter Lebensstatus:** Bis zur Einführung expliziter Datenschutzfelder in Etappe 6 ([gedcom-decisions.md](gedcom-decisions.md#5-datenschutzfelder)) gilt das konservative Vorsichtsprinzip: Personen ohne belastbares Todesereignis gelten als *unbekannt* und werden im datenschutzreduzierten Export vollständig ausgeschlossen (inkl. ihrer verwaisten Zitate, Notizlinks und Medien). Eine reine Altersheuristik darf Personen nicht stillschweigend als „verstorben“ freigeben.
- **Private Importoriginale, Medien, Notizen & Exportberichte:**
  - Importoriginale liegen streng projektgebunden im privaten Datenverzeichnis, niemals unter öffentlichen Pfaden und niemals im Standardexport.
  - Medien werden ausschließlich über autorisierte Endpunkte (`GET /media/{id}/content`) ausgeliefert.
  - Forschungsnotizen und Transkriptionen können unstrukturiert sensible Daten Dritter enthalten → im datenschutzreduzierten Export standardmäßig ausgeschlossen; Import-/Exportberichte werden vor Weitergabe aggregiert (keine Originalzitate, keine XREFs geschützter Personen).
  - Audit-Einträge speichern knappe, zweckgebundene IDs und Änderungsgründe, aber **keine** vollständigen Transkriptions- oder Medieninhalte; bei bestätigter Projektlöschung wird der gesamte projektbezogene Auditbestand mitentfernt. Ein späterer Redaktionsworkflow für Einzellöschungen personenbezogener Daten im Audit bleibt vor dem Mehrbenutzer-Serverbetrieb (Etappe 8) zu regeln.

---

## 4. SQLite-Betrieb, konsistentes Backup & Wiederherstellung (§15)

### 4.1 Verbindungs- und Pool-Architektur (Etappe 4.2)

Die in `docs/sqlite-operation.md` festgelegte Basis wird durch das Audit bestätigt und in drei Details präzisiert:

| Parameter | Writer-Pool (`*sql.DB`) | Reader-Pool (`*sql.DB`) | Begründung & Prüfpflicht |
| --- | --- | --- | --- |
| `MaxOpenConns` | **1** (dedizierter Single-Writer) | **4** (Startwert; spätere Betriebsoption 2–8) | Vermeidet Go-interne `SQLITE_BUSY`-Stürme zwischen parallelen Schreib-Goroutinen; Reader arbeiten im WAL-Modus konkurrierend ohne Writer zu blockieren. |
| `MaxIdleConns` | **1** | **4** | Verhindert häufiges Neuöffnen von Verbindungen inkl. PRAGMA-Overhead. |
| `foreign_keys` | `1` (per DSN `_pragma=foreign_keys(1)`) | `1` (per DSN) | Muss pro physischer Verbindung aktiv sein; beim Start auf beiden Pools per `PRAGMA foreign_keys` verifizieren. |
| `journal_mode` | `WAL` (einmalig exklusiv vor Pool-Start) | erbt WAL aus DB-Datei | Ergebnis `wal` beim Start zwingend prüfen; bei Fehlschlag (z. B. read-only/unpassendes FS) Start abbrechen. |
| `busy_timeout` | `5000` ms | `5000` ms | Begrenzt Sperrwartezeit; bei Überschreitung liefert HTTP-Adapter `503 temporarily_unavailable` + `Retry-After`. |
| `synchronous` | `FULL` | `FULL` (irrelevant bei `query_only=ON`) | Maximale Absturzsicherheit für unersetzliche Forschungsdaten; `NORMAL` nur als dokumentierte spätere Option nach Messung. |
| Transaktionsmodus | `_txlock=immediate` | `_pragma=query_only(1)` + `DEFERRED` | Writer reserviert Schreibsperre sofort beim Transaktionsbeginn (verhindert Deadlocks durch Read-to-Write-Upgrades). Reader erzwingt reine Lesezugriffe auf DB-Ebene. |
| `temp_store` / `cache_size` | Standard (`FILE`/Default) | Standard, optional `-16000` (~16 MiB) | Verhindert unkontrollierten RAM-Verbrauch; bei 50k-Beständen messbar optimierbar. |

**Datenbankmigrationen:** Goose läuft beim Anwendungsstart **exklusiv vor** dem Öffnen des Reader-Pools und vor Start des HTTP-Listeners. Ab dem ersten produktiven Release erstellt der Start-Manager vor jeder Schema-Hochstufung automatisch eine Vorab-Sicherung (mindestens SQLite-Backup-Kopie) im Datenverzeichnis. Etappe 4.2 prüft `integrity_check` und `foreign_key_check` im Schema-2-Commit. Bei normalen Starts kommen `quick_check(1)` und `foreign_key_check` zum Einsatz. [SQLite-Start und Migration](../sqlite-operation.md#umsetzung-in-etappe-42)

### 4.2 Konsistenter Backup-Zeitpunkt (SQLite + Medien + Importoriginale)

**Das Kernproblem:** Wenn SQLite per Online Backup API kopiert wird und parallel ein Medien-Upload oder eine Medien-/Projektlöschung läuft, kann das Backup eine DB enthalten, die auf eine Mediendatei verweist, die im Backup fehlt (oder bereits gelöscht wurde).

**Pragmatische Lösung für Radix (1–10 Nutzer, eine Go-Instanz):**

```mermaid
sequenceDiagram
    participant B as Backup-Koordinator
    participant M as Go-Schreib-/Medien-Barrier (RWMutex)
    participant DB as SQLite (WAL)
    participant FS as Dateisystem (media/ + originals/)
    participant T as Temp-Backup-Verzeichnis

    B->>M: Lock() (kurze exklusive Schreib- & GC-Barriere; Reader laufen weiter!)
    B->>DB: VACUUM INTO '<temp>/genealogy.db' (oder SQLite Backup API)
    Note over B,DB: Konsistenter DB-Snapshot steht fest (ms–wenige s)
    B->>DB: Lese Inventar aller 'available' Medien & aktiven Importoriginale aus Snapshot-DB
    B->>M: Halte Media-GC/Delete-Lease für Inventar-IDs; Unlock() für normale DB-Writes!
    Note over B,FS: Bestehende Medien sind immutable (UUID-Pfade werden nie überschrieben!)
    B->>FS: Kopiere alle Inventar-Dateien ins Temp-Backup & prüfe SHA-256 + byte_size
    B->>T: Schreibe manifest.json (Schema-Version, App-Version, SHA-256 DB & aller Dateien, fehlende Medien)
    B->>T: Verifiziere Snapshot-DB (integrity_check + foreign_key_check) & atomares Rename ins backups/-Ziel
    B->>M: Release Media-GC/Delete-Lease
```

**Warum dieser Ablauf extrem robust und einfach ist:**
- Weil veröffentlichte Mediendateien unter `media/<project-id>/<media-id>` **unveränderlich (immutable)** sind (Inhalte werden nie in-place geändert, nur neu angelegt oder nach Löschung bereinigt), reicht eine **sehr kurze Schreibbarriere** für den SQLite-Snapshot plus ein **Delete-/GC-Lease** auf die referenzierten Pfade während des Dateikopierens!
- Eine Medienlöschung während eines laufenden Backups entfernt zwar den DB-Eintrag (für den aktuellen Live-Stand), darf aber die physische Datei erst nach Freigabe des Backup-Leases löschen → **das Backup referenziert niemals eine fehlende Datei!**
- Im WAL-Betrieb wird **niemals** einfach `genealogy.db` auf Dateiebene kopiert, sondern ausschließlich über `VACUUM INTO` (kompakt, prüfbar, einzeldatei-konsistent) oder die SQLite Online Backup API gesichert.

### 4.3 Dateisysteme, Docker-Volumes & Netzwerkdateisysteme

- **Unterstützt:** Lokale POSIX-/NTFS-Dateisysteme (APFS, ext4, XFS, NTFS) sowie im späteren Serverbetrieb ein lokales persistentes Docker-Volume (`bind` auf lokale Disk oder lokales Named Volume), gemountet für **genau eine** Radix-Containerinstanz.
- **Ausdrücklich verboten:** Gemeinsam gemountete SQLite-WAL-Dateien auf NFS, SMB/CIFS, WebDAV, iCloud Drive, Dropbox, OneDrive oder Google Drive! (Risiko stiller DB-Korruption durch defektes File-Locking und fehlende Shared-Memory-Semantik für `-shm`). Der lokale Launcher (Etappe 7) sollte bekannte Cloud-Sync-Pfade erkennen und warnen; niemals zwei Instanzen auf demselben Datenverzeichnis starten (Lockfile `radix.lock` im Datenverzeichnis erzwingen!).

### 4.4 Minimales Konzept für Wiederherstellungstests (Etappe 6/7)

Jeder Backup-Implementierungspfad muss automatisiert (ohne produktive Daten) folgende 5 Restore-Tests bestehen:
1. **Vollständiger Roundtrip:** Synthetisches Projekt mit Personen, Familien, Ereignissen, Quellen, Medien (Bild + PDF), Notizen, Audit und Redirects sichern → in ein **frisches, leeres** Datenverzeichnis wiederherstellen → `PRAGMA integrity_check`, `PRAGMA foreign_key_check`, exakte Zeilenzahlen aller Tabellen und SHA-256 jeder Mediendatei vergleichen.
2. **Schutz vor Überschreiben:** Restore in ein nicht-leeres bestehendes Datenverzeichnis ohne explizite Bestätigung/Rollback-Kopie wird abgewiesen; Original bleibt bytegleich.
3. **Manipuliertes / defektes Backup:** Zip-Slip-Pfad (`../evil`), verfälschte SHA-256 im Manifest, fehlende im Manifest deklarierte Mediendatei und beschädigte SQLite-Datei werden vor Aktivierung erkannt und abgewiesen.
4. **Upgrade-Restore:** Backup aus einer älteren Schema-Version (z. B. `00001`) auf neuerer Version wiederherstellen → automatische Goose-Migration auf der Restore-Kopie läuft sauber durch und besteht Integritätsprüfungen.
5. **Neustart-Persistenz:** Wiederhergestellte Instanz starten, per HTTP-API lesen, neue Mutation committen, Prozess stoppen und neu starten → alte und neue Daten sind vollständig vorhanden.
