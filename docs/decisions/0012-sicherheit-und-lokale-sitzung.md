# ADR 0012 · Loopback-Sicherheit, lokale Sitzung und Dateijournal-Grenze

**Status** · In Etappe 4.0 freigegeben. Lokale HTTP-Sitzung und Schutzmaßnahmen in Etappe 4.1 abgenommen. Etappe 4.3 bindet die Sitzung an den persistenten lokalen Akteur. Das Dateijournal folgt in Etappe 4.8.

**Kontext** · Radix startet im Erstbetrieb als lokaler Go-HTTP-Server auf Loopback (`127.0.0.1`) mit eingebettetem React-Frontend (`go:embed`). Der REST-Vertrag 1.0.0 verlangt das Cookie `radix_session` auf allen `/api/v1/*`-Endpunkten sowie Host-/Origin-Prüfungen (`docs/rest-api.md`). Auch auf Loopback können fremde Browser-Tabs oder DNS-Rebinding-Angriffe ungeschützte lokale HTTP-Ports angreifen. Zudem erfordert die Medienverwaltung ab Etappe 4.8 ein konsistentes Verfahren zwischen SQLite und Dateisystem.

**Betrachtete Alternativen für den lokalen Zugriffsschutz:**
1. *Verzicht auf Sitzung auf `127.0.0.1` („Localhost ist sicher“):* Verworfen. Fremde Websites im selben Browser können per CSRF, Form-POST oder DNS Rebinding auf lokale Loopback-Ports zugreifen und Projekte verändern oder auslesen.
2. *Bearer-Token im `localStorage` / URL-Fragment:* Verworfen. Erhöht XSS-Exposition und weicht vom freigegebenen `SessionCookie`-Schema im REST-Vertrag ab, was zwei verschiedene Client-Auth-Pfade für Lokal- und Serverbetrieb erzwingen würde.
3. *Kurzlebiger Einmal-Launch-Token → `HttpOnly; SameSite=Strict` Session-Cookie:* Gewählt. Einheitlicher Cookie-Mechanismus für Lokal- und Serverbetrieb ohne Konto- oder Passwortpflicht im Lokalmodus.

**Konsolidierte Anforderungen (verbindlich für Etappe 4.1):**
1. **Loopback-Bindung & Host-Allowlist (erste Middleware):** Der lokale Server bindet standardmäßig ausschließlich an `127.0.0.1:<port>` (dynamisch freier Port oder explizit konfigurierter Loopback-Port). Die erste HTTP-Middleware vergleicht den `Host`-Header exakt gegen die zugelassene Liste (`127.0.0.1:<port>`, optional `[::1]:<port>`). Jeder andere `Host` (auch beliebige DNS-Namen oder abweichende Ports) wird vor Router, Bootstrap und Cookie-Ausgabe mit `403`/`421` abgewiesen (Schutz vor DNS Rebinding).
2. **Lokaler Sitzungs-Bootstrap (`GET /auth/local?token=<einmal-token>`):**
   - Beim Start erzeugt Go eine kryptografisch zufällige Sitzungs-ID (`crypto/rand`, 256 Bit, gebunden an den lokalen Owner-Datensatz in `users`) sowie einen kurzlebigen Einmal-Launch-Token (256 Bit, TTL 120 s, ausschließlich im Speicher des Prozesses, niemals im URL-Log oder in der Datenbank).
   - Der Server öffnet bzw. zeigt `http://127.0.0.1:<port>/auth/local?token=<einmal-token>`.
   - Der Bootstrap-Endpunkt prüft den Token in konstanter Zeit (`crypto/subtle.ConstantTimeCompare`), entwertet ihn sofort beim ersten erfolgreichen Einlösen (Wiederverwendung oder Ablauf → `401 session_required`), setzt `Set-Cookie: radix_session=<session-id>; Path=/; HttpOnly; SameSite=Strict` (im HTTPS-Serverbetrieb ab Etappe 8 zusätzlich `Secure`) und antwortet mit `303 See Other` auf `/`, `Referrer-Policy: no-referrer` und `Cache-Control: no-store` (Token verbleibt nicht in der Browser-Adresszeile oder im Referrer).
   - Bei Bedarf (z. B. nach Ablauf der 120 s) kann der laufende lokale Launcher einen neuen Einmal-Token für denselben lokalen Benutzer ausgeben.
3. **Sitzungsprüfung & browserübergreifender Zugriffsschutz:**
   - Alle `/api/v1/*`-Endpunkte verlangen das gültige `radix_session`-Cookie; fehlt es oder ist es ungültig → `401 session_required` + `WWW-Authenticate: Session realm="Radix"`. Keine ungeschützte Localhost-Bypass-Route im Produktionscode.
   - Alle zustandsverändernden Requests (`POST`, `PUT`, `DELETE`, einschließlich Medien-Uploads und Merge-Preview) prüfen zusätzlich den exakten `Origin`-Header gegen die erlaubte App-Origin (`http://127.0.0.1:<port>` lokal bzw. konfigurierte HTTPS-Origin im Servermodus) sowie `Sec-Fetch-Site` (`same-origin` oder `none`, sofern gesendet). Fehlender oder fremder `Origin` → `403 origin_denied`.
   - Keine permissiven CORS-Header (`Access-Control-Allow-Origin: *` verboten). Alle API-Antworten tragen `Cache-Control: no-store` und `X-Content-Type-Options: nosniff`; UI-Dokumente tragen eine restriktive CSP (`default-src 'self'; script-src 'self'; object-src 'none'; base-uri 'none'; frame-ancestors 'none'`).
4. **Sichere Dateizugriffe & Dateijournal (Etappe 4.8):** Sämtliche Dateisystemoperationen unter `<data-dir>/media/` und `<data-dir>/originals/` erfolgen über `os.OpenRoot` (Go 1.24+) gegen Pfad- und Symlink-Ausbrüche. Ab Etappe 4.8 protokolliert eine kleine interne Tabelle `file_journal` Medienveröffentlichungen und -löschungen für deterministische Crash-Recovery und Backup-Konsistenz.

**Konsequenzen:**
- Im Entwicklungsmodus (Vite Dev Server + Proxy auf Go) ist ein explizit per `-dev`-Flag auf Loopback aktivierter Dev-Sitzungspfad zulässig; das Produktions-Binary deaktiviert diesen Flag vollständig.
- E2E- und HTTP-Integrationstests in Etappe 4.1 testen sämtliche Schutzmaßnahmen direkt (fremder `Host`, fehlender/fremder `Origin`, fehlendes Cookie, abgelaufener/wiederverwendeter Launch-Token, `Sec-Fetch-Site: cross-site`).
- Im späteren Serverbetrieb (Etappe 8) wird ausschließlich der lokale Bootstrap-Endpunkt durch echte Benutzeranmeldung (`POST /auth/login`) + `Secure`-Cookie ersetzt; alle `/api/v1/*`-Handler bleiben unverändert.

## Umsetzung in Etappe 4.1

- Der kanonische Host enthält die tatsächliche Portnummer. Der Launcher bindet nur IPv4-Loopback. Die strikte Prüfung lehnt auch absolute HTTP-Request-Targets ab. Weiterleitungsheader fließen nicht in die Vertrauensentscheidung ein.
- Der Laufzeit-Akteur `LocalOwner` gelangt aus der bestätigten Sitzung in den Request-Kontext. Der Start öffnet in dieser Etappe keine Datenbank. Die Bindung dieses Akteurs an den lokalen `users`-Datensatz folgt mit SQLite-Initialisierung und Projektverwaltung.
- Der Bootstrap akzeptiert direkte Navigation und gleichursprüngliche Dokumentnavigation. Vorhandene Fetch-Metadata muss dazu passen. Iframes, Fremdseiten und Prefetch dürfen den Einmal-Link nicht einlösen. Der Prozess hält maximal einen offenen Launch-Token. Enter am Launcher ersetzt ihn bei Bedarf. Eine bestehende Sitzung bleibt für die Dauer desselben Prozesses gültig.
- Für Schreibzugriffe dienen das Sitzungscookie, der exakt übereinstimmende `Origin` und zulässige Fetch-Metadata gemeinsam als CSRF-Schutz. API-Lesezugriffe weisen abweichende mitgesendete Origins und fremde Fetch-Metadata ebenfalls ab. Der private Launcher-Kanal und der Standardbrowser erhalten den Bootstrap-Link. Die HTTP- und Anwendungsdiagnosen enthalten keine Token oder Cookie-Werte.
- Das Release enthält keinen Dev-Sitzungsweg. Die Mock-Oberfläche nutzt den eigenen Vite-/MSW-Ablauf. [Prüfprotokoll](../audit/verification-report.md#etappe-41--laufzeit-und-sicherheit)


## Zuordnung in Etappe 4.3

Migration 00003 ermöglicht eine eindeutige Markierung des lokalen Benutzers in `users`. Das Programm liest oder erstellt dessen UUIDv7 vor dem Öffnen des HTTP-Listeners. Erfolgreich authentifizierte Requests übernehmen diese ID aus der prozessgebundenen Sitzung. Projektrollen stammen aus der aktuellen SQLite-Mitgliedschaft innerhalb der Lese- oder Schreibtransaktion. Nach Neustart bleibt die Benutzer-ID bestehen, während sich das Sitzungscookie erneuert.
