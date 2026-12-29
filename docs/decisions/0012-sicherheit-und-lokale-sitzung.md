# ADR 0012 · Loopback-Sicherheit, lokale Sitzung und Dateijournal-Grenze

**Status** · Vorgeschlagen in Etappe 3.5 zur ausdrücklichen Freigabe vor Etappe 4.1.

**Kontext** · Radix startet im Erstbetrieb als lokaler Go-HTTP-Server auf Loopback (`127.0.0.1`) mit eingebettetem React-Frontend (`go:embed`). Der REST-Vertrag 1.0.0 verlangt das Cookie `radix_session` auf allen `/api/v1/*`-Endpunkten sowie Host-/Origin-Prüfungen (`docs/rest-api.md`), spezifiziert aber noch nicht, wie der lokale Browser beim Start sicher an diese Sitzung gelangt. Zudem erfordert die Medienverwaltung ab Etappe 4.8 ein konsistentes Verfahren zwischen SQLite und Dateisystem.

**Betrachtete Alternativen für den lokalen Zugriffsschutz:**
1. *Verzicht auf Sitzung auf `127.0.0.1` („Localhost ist sicher“):* Verworfen. Fremde Websites im selben Browser können per CSRF, Form-POST oder DNS Rebinding auf lokale Loopback-Ports zugreifen und Projekte verändern oder auslesen.
2. *Bearer-Token im `localStorage` / URL-Fragment:* Verworfen. Erhöht XSS-Exposition und weicht vom freigegebenen `SessionCookie`-Schema im REST-Vertrag ab, was zwei verschiedene Client-Auth-Pfade für Lokal- und Serverbetrieb erzwingen würde.
3. *Kurzlebiger Einmal-Launch-Token → `HttpOnly; SameSite=Strict` Session-Cookie:* Gewählt. Einheitlicher Cookie-Mechanismus für Lokal- und Serverbetrieb ohne Konto- oder Passwortpflicht im Lokalmodus.

**Entscheidung:**
1. **Host-Allowlist als erste Middleware:** Der lokale Server bindet ausschließlich an `127.0.0.1:<port>` (dynamischer freier Port oder konfigurierter Loopback-Port) und lehnt jeden Request mit abweichendem `Host`-Header sofort mit `403` ab (Schutz vor DNS Rebinding).
2. **Lokaler Sitzungs-Bootstrap:** Beim Start erzeugt Go ein kryptografisch zufälliges Sitzungsgeheimnis (`crypto/rand`, 256 Bit, gebunden an den lokalen Owner-Datensatz in `users`) sowie einen kurzlebigen Einmal-Launch-Token (TTL 120 s). Der Browser wird mit `http://127.0.0.1:<port>/auth/local?token=<einmal-token>` geöffnet. Der Server prüft den Token in konstanter Zeit, entwertet ihn sofort (einmalige Verwendung; bei manuellem Neustart/Link-Anzeige per CLI erneuerbar), setzt `Set-Cookie: radix_session=<session-id>; Path=/; HttpOnly; SameSite=Strict` und leitet per `303 See Other` mit `Referrer-Policy: no-referrer` und `Cache-Control: no-store` auf `/` weiter (Token bleibt nicht in der sichtbaren URL).
3. **Origin- & Fetch-Metadata-Schutz:** Alle zustandsverändernden Requests (`POST`, `PUT`, `DELETE`, einschließlich Uploads und Merge-Preview) prüfen zusätzlich zum Cookie den exakten `Origin`-Header gegen die zulässige App-Origin (`http://127.0.0.1:<port>` lokal bzw. konfigurierte HTTPS-Origin im Servermodus) sowie optional `Sec-Fetch-Site`. Fehlender oder fremder `Origin` führt zu `403 origin_denied`. Keine permissiven CORS-Header.
4. **Sichere Dateizugriffe & Dateijournal:** Sämtliche Dateisystemoperationen unter `<data-dir>/media/` und `<data-dir>/originals/` erfolgen über `os.OpenRoot` (Go 1.24+) gegen Pfad- und Symlink-Ausbrüche. Ab Etappe 4.8 protokolliert eine kleine interne Tabelle `file_journal` Medienveröffentlichungen und -löschungen für deterministische Crash-Recovery und Backup-Konsistenz.

**Konsequenzen:**
- Im Entwicklungsmodus (Vite Dev Server + Proxy auf Go) muss ein dedizierter Dev-Proxy-Bootstrap oder ein per Env konfigurierter lokaler Dev-Sitzungsendpunkt nur unter explizitem `-dev`-Flag auf Loopback verfügbar sein — im Produktions-Binary ist dieser Flag nicht aktiv.
- E2E- und HTTP-Integrationstests rufen denselben Bootstrap-Endpunkt oder einen sauber injizierten Test-Session-Store auf; es gibt keine ungeschützte Bypass-Route im Produktionscode.
- Im späteren Serverbetrieb (Etappe 8) wird ausschließlich der Bootstrap-Endpunkt durch echte Benutzeranmeldung (`POST /auth/login`) + `Secure`-Cookie ersetzt; alle `/api/v1/*`-Handler bleiben unverändert.
