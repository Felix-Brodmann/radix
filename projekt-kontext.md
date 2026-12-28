# Projektkontext – Genealogie & Familienforschung

> Arbeitsgrundlage für Codex. Dieses Dokument ersetzt den früheren Projektkontext mit PostgreSQL. Die visuelle Referenz ist [style.md](./style.md). Beide Dokumente vor Beginn und bei größeren Änderungen lesen.

## 1. Vision und Ziele

Eine moderne, eigenständige Ahnenforschungssoftware zur Erfassung, Organisation, Erforschung und Darstellung von Familiengeschichten. Die Anwendung soll das Gefühl eines hochwertigen digitalen Archivs mit der Effizienz moderner Produktivitätssoftware verbinden.

- Zunächst einen interaktiven Frontend-Prototyp mit fiktiven Daten entwickeln und gestalterisch abnehmen.
- Danach eine lokal installierbare, vollständig offline nutzbare Anwendung für private Ahnenforscher bauen.
- Später dieselbe Anwendung ohne Architekturwechsel auf einem Heimserver, NAS oder Cloud-Server betreiben können.
- Erwartete Nutzerzahl insgesamt: etwa 1–10 Personen. Einfachheit ist wichtiger als horizontale Skalierung.
- Offene Austauschformate, nachvollziehbare Quellen, vollständige Datenkontrolle und gute Bedienbarkeit stehen im Mittelpunkt.
- Die Oberfläche soll eigenständig sein; keine Kopie eines bestehenden Ahnenprogramms.

Kein Projektname, keine Lizenz und keine endgültigen Zielplattformen wurden festgelegt. Windows als erster Desktop-Zielkandidat ist eine Empfehlung, keine verbindliche Vorgabe.

## 2. Festgelegte Richtung und technische Empfehlungen

**Festgelegt:** Frontend-first, React + shadcn/ui, Go als Backend, SQLite sowohl lokal als auch auf dem Server, lokale Erstveröffentlichung, optionaler späterer Cloud-Betrieb. Kein PostgreSQL.

| Bereich | Vorgesehene Technologie |
| --- | --- |
| Frontend | React, TypeScript, Vite |
| UI / Styling | shadcn/ui, Tailwind CSS, Lucide Icons |
| Routing | TanStack Router |
| Server-State | TanStack Query |
| Graph / Layout | React Flow, ELK.js oder ergänzendes genealogiespezifisches Layout |
| Mock-API | Mock Service Worker (MSW) |
| Backend | Go, modularer Monolith |
| HTTP-Router | Chi |
| API-Vertrag | REST + JSON, OpenAPI |
| Client-Generierung | openapi-typescript + openapi-fetch |
| Go-API-Generierung | oapi-codegen |
| Datenbank | SQLite |
| Go-Treiber | modernc.org/sqlite (ohne CGO vorgesehen) |
| SQL-Zugriff | sqlc, bei Bedarf gezielt handgeschriebene Queries |
| Migrationen | Goose |
| Medien | Lokales Dateisystem |
| Produktions-Frontend | Statische Vite-Build-Artefakte, eingebettet per go:embed |
| Desktop | Lokaler Go-Webserver und Standardbrowser; Wails optional später |
| Server | Ein Go-Prozess oder ein Docker-Container |
| Tests | Vitest, Testing Library, Playwright, Go testing |
| Datenaustausch | GEDCOM 5.5.1 und 7.0; GEDZIP als Erweiterung |

Die Bibliotheksauswahl außerhalb der festgelegten Richtung ist ein begründeter Vorschlag. Vor Installation Kompatibilität, Laufzeitbedarf und Wartungszustand prüfen, zusammen passende Versionen installieren und Lockfiles committen. Keine zusätzlichen Frameworks ohne konkreten Nutzen einführen.

Nicht vorgesehen: Microservices, Kubernetes, Redis, GraphQL, SSR/Next.js, getrennte Datenbankdienste, S3 als Pflicht, mehrere Datenbank-Engines oder parallele lokale und Cloud-Codebasen.

## 3. Architektur und Betriebsarten

```mermaid
flowchart TD
    UI["React / shadcn/ui"]
    CLIENT["Typisierter REST-Client / TanStack Query"]
    MOCK["MSW: nur Entwicklung und Tests"]
    API["Go HTTP API"]
    CORE["Genealogischer Anwendungskern"]
    DB[("SQLite")]
    FS["Medien-Dateisystem"]
    UI --> CLIENT
    CLIENT -. "Frontend-Prototyp" .-> MOCK
    CLIENT -->|"Produktion: /api/v1"| API
    API --> CORE
    CORE --> DB
    CORE --> FS
```

- Ein Repository, ein Frontend, ein Backend, ein Datenbankschema.
- Go enthält die Fachlogik, Validierung, Berechtigungsprüfungen, Persistenz und GEDCOM-Verarbeitung.
- Frontend greift nur über die API auf fachliche Daten zu. Keine direkte SQLite- oder Dateisystem-Anbindung aus React.
- OpenAPI definiert den gemeinsamen Vertrag. Generierte TypeScript-Typen und Go-Schnittstellen nicht manuell verändern.
- Im Entwicklungsmodus Vite mit API-Proxy; beim Prototyp MSW mit denselben relativen API-Pfaden.
- Im Produktionsmodus liefert Go die eingebetteten React-Assets und API unter derselben Origin aus. SPA-Fallback nur für Frontend-Routen, nicht für unbekannte API-Endpunkte.
- MSW ist in Produktions-Builds nicht aktiv. Keine fiktiven Daten als echte Nutzerdaten ausliefern.
- Keine fest codierten Hosts, Ports, Datenpfade oder Cloud-Abhängigkeiten.

### 3.1 Lokaler Erstbetrieb

Ziel aus Nutzersicht: herunterladen, installieren oder portable Datei starten, Anwendung öffnet sich im Browser, Stammbaum erstellen oder importieren. Keine separate Node-, Go-, Docker- oder Datenbankinstallation, kein verpflichtendes Konto, kein Internetzugang.

1. Go-Programm startet und bestimmt ein beschreibbares, plattformgerechtes Nutzerdatenverzeichnis.
2. Startprüfung, Datenverzeichnis und SQLite initialisieren; Migrationen ausführen.
3. HTTP-Server ausschließlich an Loopback (127.0.0.1) binden; Portkonflikte sicher behandeln.
4. App-URL im Standardbrowser öffnen; bei Fehlschlag URL zur manuellen Nutzung anzeigen.
5. Einzelinstanz, verständlicher Beenden-/Neustartmechanismus und geordneter Shutdown.
6. Daten über Neustarts und Anwendungsversionen hinweg erhalten.

Das Schließen eines Browser-Tabs beendet den Server nicht automatisch; der gewählte Launcher muss dies verständlich handhaben. Wails oder ein Tray-Launcher sind mögliche spätere Komfortfunktionen, keine Voraussetzung für das MVP.

Lokaler Betrieb ist nicht automatisch sicher: Host-/Origin-Prüfung, Schutz zustandsverändernder Requests, keine permissive CORS-Konfiguration und eine angemessene lokale Sitzung (z. B. kurzlebiger Launch-Token, gegen Browser-/CSRF-Angriffe abgeschirmt) vor der Auslieferung implementieren und testen. Keine extern erreichbare Bindung im lokalen Standardmodus.

### 3.2 Späterer Server-/Cloud-Betrieb

Dasselbe Go-Binary inklusive App kann auf dem Server ohne Browser-Launcher gestartet werden. Ein Browser auf einem beliebigen Client greift dann auf die gehostete Oberfläche zu. API und UI bleiben gleich.

- Expliziter Headless-/Servermodus mit konfigurierbarer Bind-Adresse und persistentem Datenverzeichnis.
- Reverse Proxy mit HTTPS, echte Benutzeranmeldung, sichere Sitzungen und serverseitige Autorisierung aller Projekt-, Medien- und Änderungsoperationen.
- Standardmäßig keine öffentliche Registrierung. Benutzer werden bewusst angelegt/eingeladen.
- Eine Backend-Instanz mit lokalem, dauerhaftem SQLite-Dateisystem; in Docker ein persistentes Volume. Kein gemeinsam gemountetes SQLite-WAL auf einem Netzlaufwerk, keine mehreren Replikate auf derselben Datenbankdatei.
- Medien mit Serverdaten zusammen sichern, Dateizugriffe autorisieren, Betrieb und Updates dokumentieren.
- Datenübernahme aus der lokalen Installation per konsistentem Backup/Restore. Vorher sichern, Ziel prüfen, nachher Verifikation durchführen.

**Wichtig:** Das ist Portabilität zwischen Betriebsarten, keine automatische Synchronisierung zwischen zwei aktiven Installationen. Lokale und gehostete Datenbestände sind getrennt. Offline-Multi-Device-Sync, Konfliktauflösung und ein Desktop-Client, der beliebige Remote-APIs verbindet, gehören nicht zum ersten Release.

### 3.3 Datenverzeichnis und Betrieb

```text
<data-dir>/
├── genealogy.db
├── media/
│   ├── images/
│   └── documents/
├── backups/
└── config.yaml         # sofern eine Datei benötigt wird
```

- WAL, Foreign Keys und angemessenen Busy Timeout verwenden; verbindungsbezogene SQLite-PRAGMAs auf allen relevanten Verbindungen sicherstellen.
- Schreibtransaktionen kurz halten; DB-Verbindungspool und parallele Schreibvorgänge bewusst konfigurieren und testen.
- SQLite unterstützt rekursive CTEs für Vorfahren/Nachfahren; zunächst keine Graphdatenbank.
- Medienmetadaten und relative, generierte Speicherpfade in SQLite; Originaldateinamen nur als Metadaten.
- Keine Benutzerdaten im Installationsordner oder Git. Keine absoluten Medienpfade in exportierten Backups.
- Konsistente Backups inklusive Datenbank und Medien, Manifest und Schema-Version; SQLite Backup API oder entsprechend abgesichertes Verfahren verwenden. Im laufenden WAL-Betrieb nicht einfach nur die .db-Datei kopieren.
- Restore prüfen, keine bestehende Installation ungefragt überschreiben. Vor Schema-Upgrades Backup erstellen.
- Keine Telemetrie, externe Fonts/CDNs oder erforderlichen Netzwerkzugriffe im lokalen Standardmodus.

## 4. Genealogisches Domänenmodell

GEDCOM ist das Austauschformat, nicht das interne Datenmodell. Genealogie ist ein Graph, kein einfacher Baum; mehrere Beziehungen, gemeinsame Vorfahren und widersprüchliche historische Angaben sind normal.

### 4.1 Vorgesehene Entitäten

| Entität / mögliche Tabelle | Verantwortung |
| --- | --- |
| `trees` | Genealogische Projekte / Datenbestände |
| `persons` | Personen, stabile ID, ausgewählte Anzeigeinformationen |
| `person_names` | Geburts-, Ehe-, alternative Namen, Originalschreibweise |
| `families` | Familienverbände / Partnerschaften |
| `family_members` | Rollen und Zugehörigkeit zu Familien |
| `relationships` | Explizite typisierte Eltern-Kind- und weitere fachliche Beziehungen, sofern benötigt |
| `events` | Geburt, Tod, Taufe, Heirat, Wohnort, Beruf usw. |
| `event_participants` | Teilnehmer und Rollen von Personen oder Familien |
| `places` | Orte, historische und moderne Namensformen, optionale Koordinaten |
| `sources` | Quellen, z. B. Kirchenbuch, Register, Urkunde |
| `citations` | Konkreter Beleg / Fundstelle, Seite, Eintrag, Transkription |
| `repositories` | Archive, Bibliotheken, Kirchenarchive |
| `media` | Dateimetadaten und fachliche Verknüpfungen |
| `notes` | Forschungsnotizen |
| `users`, `tree_members` | Benutzer und Projektberechtigungen (spätere Serveretappe) |
| `audit_log` | Änderungshistorie (Ausbaustufe) |

Dies ist kein fertiges SQL-Schema. Vor der Backend-Implementierung ein ER-Diagramm und verbindliche Kardinalitäten erstellen. Festlegen, welche Beziehungen kanonisch gespeichert und welche abgeleitet werden. Familienmitgliedschaften und direkte Beziehungen dürfen nicht unkontrolliert dieselbe Information doppelt speichern. Stabile IDs, Fremdschlüssel, Indizes, projektbezogene Integrität und Löschregeln definieren.

### 4.2 Personen und Familien

- Mehrere Partnerschaften, auch unverheiratete Eltern, Alleinerziehende und unbekannte Eltern.
- Biologische, adoptive, soziale und weitere Elternschaftstypen, soweit fachlich erforderlich.
- Halbgeschwister, Patchworkfamilien, Ahnenimplex (identische Vorfahren in mehreren Zweigen).
- Keine implizite Annahme eines bestimmten Geschlechts, zweier bekannter Eltern, einer Ehe oder eindeutiger Namensform.
- Unbekannt nicht als erfundenen Standardwert (z. B. 1. Januar) hinterlegen.
- Selbstbeziehungen, versehentliche Abstammungszyklen und projektfremde Referenzen verhindern; in Graphabfragen zusätzliche Schutzgrenzen.
- Konflikte aufgrund historischer Angaben als separate Aussagen erfassen und belegbar halten, nicht stillschweigend überschreiben.
- Bei gedoppelter Darstellung desselben Vorfahren mehrere visuelle Instanzen mit derselben fachlichen Personen-ID unterscheiden.

### 4.3 Historische Datums- und Ortsangaben

Ein genealogischer Datumstyp muss Originaltext, Präzision, Qualifikator, Grenzen und ggf. Kalender enthalten. Beispiele: „um 1850“, „vor März 1820“, „zwischen 1750 und 1760“, „vermutlich 1825“, „März 1842“, „unbekannt“.

- Originale Schreibweise behalten; abgeleitete Sortier-/Filterwerte gesondert speichern.
- Exakt, teilweise bekannt, geschätzt, vor/nach, zwischen, Zeitraum und unbekannt abbilden.
- Kalenderinformationen erhalten; nicht unterstützte Umrechnungen transparent kennzeichnen.
- Orte mit Originalnamen, Hierarchie, historischen Namensvarianten und optionalen Koordinaten modellieren. Moderne Verwaltungsgrenzen nicht ungefragt auf alte Ereignisse übertragen.

### 4.4 Quellenorientierte Forschung

- Quellen und konkrete Belege trennen (Kirchenbuch vs. bestimmter Taufeintrag).
- Quellenbelege mit einzelnen Aussagen, Ereignissen und Beziehungen verknüpfen, nicht nur pauschal mit Personen.
- Transkription, Fundstelle, Originalscan, Notiz, ggf. Vertrauens-/Forschungsstatus unterscheiden.
- Widersprüchliche Angaben parallel erfassen können; eine bevorzugte Anzeige explizit auswählen.
- „Belegt“ und „wahr“ sind nicht gleichbedeutend. Forschungsstatus differenziert kommunizieren.

## 5. Funktionen und Priorisierung

### MVP – lokaler Erstbetrieb

- Projekt anlegen, auswählen und verwalten.
- Übersicht des aktuellen Projekts mit sinnvollen Statistiken und letzten Änderungen.
- Personenliste, Suche/Filter, Personenprofil, Personen anlegen/bearbeiten/löschen.
- Familien und Beziehungen, Eltern/Partner/Kinder zuordnen und bearbeiten.
- Interaktiver Stammbaum mit Fokusperson, Vorfahren-/Nachfahrenansicht, Generationentiefe, Pan/Zoom, Fit View, Navigation zum Profil.
- Lebensereignisse, flexible Datumsangaben, einfache Ortsverwaltung.
- Quellen und Belege, Forschungsnotizen, Foto-/Dokumentzuordnung.
- GEDCOM-Import und -Export für 5.5.1 und 7.0 mit ehrlichem Bericht über nicht unterstützte Inhalte.
- Backup und Restore inklusive Medien; Einstellungen, Theme und lokaler Betrieb ohne Loginpflicht.

### Später

- Servermodus, sichere Konten und projektbezogene Rechte, Zusammenarbeit und Änderungshistorie.
- GEDZIP, erweiterte GEDCOM-Abdeckung, Duplikaterkennung und kontrolliertes Zusammenführen.
- Geografische Ansichten (historische/aktuelle Orte, Migration), erweiterte Statistiken und Berichte.
- Druckansichten, Familienchroniken, PDF-Export, Ahnen- und Nachfahrentafeln.
- Native Desktop-Hülle, plattformspezifische Installer, optional Update-Mechanismus.
- Komplexe Forschungsworkflows und erweiterte Archivverwaltung.

Kein Cloud-Sync, keine KI-Funktionen, keine Cloud-Abhängigkeit, keine öffentlichen Familienprofile als implizite MVP-Anforderung.

## 6. GEDCOM-Strategie

Standard: GEDCOM (Genealogical Data Communication), Spezifikation: https://gedcom.io/

- GEDCOM 5.5.1 (.ged) ist eine wichtige Kompatibilitätsversion; GEDCOM 7.0 (.ged) ist das moderne Zielformat.
- GEDZIP (.gdz) bündelt GEDCOM und Medien, später implementieren.
- Ahnenblatt (.ahn) ist ein proprietäres Programmformat; Gramps XML ist ein offenes programmspezifisches Format. Direkte Unterstützung ist nicht gefordert.
- Parser von Domänenabbildung trennen. Import zuerst analysieren, Warnungen und Vorschau zeigen, erst nach Bestätigung atomar in ein neues Projekt übernehmen.
- Externe Referenz-IDs auf interne stabile IDs abbilden. Unbekannte Tags, Erweiterungen, Originaldaten und Encoding soweit unterstützt erhalten oder transparent melden.
- Kein stiller Datenverlust, keine Behauptung vollständiger GEDCOM-Konformität ohne entsprechende Tests.
- Export aus dem internen Modell generieren; nicht nur die ursprüngliche Importdatei zurückgeben.
- Testfixtures mit selbst erstellten/fiktiven genealogischen Daten, komplexen Familien, Quellen, Umlauten, unsicheren Datumsangaben und unbekannten Tags verwenden.
- Bei Dateien und Medien Größenlimits, ungültige Referenzen, Pfadmanipulationen und fehlerhafte Archive berücksichtigen.

## 7. Vorgeschlagene Repository-Struktur

```text
genealogy/
├── projekt-kontext.md
├── style.md
├── README.md
├── AGENTS.md                  # kurze Verweise & Projekt-Arbeitsregeln
├── apps/
│   ├── web/
│   │   ├── src/
│   │   │   ├── app/            # Startup, Provider, AppShell
│   │   │   ├── routes/
│   │   │   ├── components/ui/  # shadcn/ui
│   │   │   ├── components/genealogy/
│   │   │   ├── features/       # people, tree, families, sources ...
│   │   │   ├── api/            # Client, generierte Typen
│   │   │   ├── mocks/          # MSW + Fixtures
│   │   │   ├── styles/
│   │   │   └── lib/
│   │   └── package.json
│   └── api/
│       ├── cmd/genealogy/
│       ├── internal/
│       │   ├── app/
│       │   ├── person/
│       │   ├── family/
│       │   ├── event/
│       │   ├── source/
│       │   ├── place/
│       │   ├── media/
│       │   ├── gedcom/
│       │   ├── httpapi/
│       │   ├── storage/
│       │   ├── database/
│       │   │   ├── migrations/
│       │   │   └── queries/
│       │   ├── auth/
│       │   └── webassets/      # Build-Artefakte für go:embed
│       └── go.mod
├── openapi/openapi.yaml
├── tests/fixtures/
├── docs/
│   ├── decisions/             # kurze ADRs
│   ├── development-log.md
│   └── data-model.md
└── scripts/
```

Nur Verzeichnisse/Module anlegen, die in der jeweiligen Etappe tatsächlich gebraucht werden. Produktions-Build soll die Vite-Ausgabe vor dem Go-Build in einen gültigen Embed-Pfad im Go-Paket übernehmen. Migrationen ebenfalls eingebettet ausliefern. Dockerfile/Compose erst ergänzen, wenn Serverbetrieb benötigt wird.

## 8. API- und Implementierungsregeln

- Versionierte relative REST-Endpunkte, z. B. /api/v1/trees, /api/v1/trees/{treeId}/persons und /api/v1/trees/{treeId}/graph.
- OpenAPI inkrementell entsprechend den tatsächlich implementierten Workflows ausarbeiten; nicht sämtliche hypothetischen Endpunkte vorab festschreiben.
- Gemeinsame Definition für Validierungsfehler, nicht gefunden, Konflikte, unerwartete Fehler. Frontend zeigt verständliche Meldungen.
- Personenlisten paginieren bzw. begrenzen, Graphen mit Fokus, Richtung und Generationentiefe laden; nicht unbeschränkt die ganze DB rendern.
- Import/Export und Mehrfachänderungen auf geeignete Transaktionen bzw. sichere Verarbeitung begrenzen.
- Ladevorgänge, leere Zustände, Fehler, Erfolg und ungespeicherte Änderungen sind Teil jedes Workflows.
- Frontend-Prototyp darf Daten in einem bewusst simulierten Speicher halten; keine fachlichen Schreiboperationen nur als dekorative Buttons.
- Ausschließlich fiktive Demo-Daten und synthetische Dokumente verwenden. Reale Familiendaten nie in Git oder Tests übernehmen.

## 9. Schritt-für-Schritt-Plan mit Abnahmepunkten

Regel für Codex: jeweils **eine Etappe** umsetzen. Vor Änderungen einen kurzen Plan und die vorgesehenen Tests nennen. Am Etappenende Ergebnisse zeigen, tatsächliche Testergebnisse dokumentieren, offene Punkte nennen und auf Freigabe zur nächsten Etappe warten. Bei fehlgeschlagenen Pflichtprüfungen nicht einfach fortfahren. Keine zukünftigen Etappen ungefragt implementieren.

### Etappe 0 – Projektgrundlage und Arbeitsumgebung

**Umsetzen**
- Repository prüfen; vorhandene Dateien und Anweisungen respektieren.
- React/TypeScript/Vite, shadcn/ui, Routing, Test-Setup installieren.
- Gemeinsame Scripts für Entwicklung, Lint, Typecheck, Test und Build anlegen.
- README mit reproduzierbarer Einrichtung; kurze AGENTS.md mit Verweisen auf beide Kontextdateien.
- Kleine fiktive Datenbasis mit mindestens drei Generationen, mehreren Familien und unsicheren Datumsangaben planen.

**Abnahme**
- Dev-Server startet aus sauberer Installation.
- Typecheck, Lint, mindestens ein Smoke-Test und Produktions-Build laufen.
- Noch kein Go-Backend und keine SQLite-Datenbank nötig.
- Nutzer kann die erste App in seinem Browser öffnen.

### Etappe 1 – Designsystem und interaktiver UI-Prototyp

**Umsetzen**
- style.md in shadcn-Tokens, Schriften, AppShell, Komponenten und Themes übersetzen.
- Visuellen Review zunächst anhand von Übersichtsseite, Personenliste, Personenprofil und Stammbaum-Canvas ermöglichen.
- Sidebar, Projektwähler, Navigation, Suchdialog, Formulare und Detailpanel als tatsächliche Interaktionen umsetzen.
- Light/Dark Mode, Tastaturbedienung und responsive Basis.
- Mit realistischen fiktiven Personen und Dokumenten arbeiten; noch keine Backend-Implementierung.

**Abnahme**
- Vier Kernansichten bei 1440×900 und 1280×800 in Light Mode; mindestens dieselben Kernansichten in Dark Mode visuell prüfen.
- Screenshots zeigen; zudem schmalen Viewport (390 px) für Navigation und Profile prüfen.
- Kein horizontaler Seitenüberlauf, keine abgeschnittenen Inhalte, keine generische unveränderte shadcn-Optik.
- Projektwechsel und Seitenwechsel funktionieren; sichtbare, noch nicht umgesetzte Aktionen ausdrücklich als nicht verfügbar kennzeichnen.
- Nutzer bestätigt die visuelle Richtung vor den nächsten großen UI-Ausbauarbeiten.

### Etappe 2 – Frontend-Workflows mit Mock-API

**Umsetzen**
- Kleinen vorläufigen OpenAPI-Vertrag für Personen, Projekte, Familien, Graph, Ereignisse und Belege erstellen.
- Typisierten API-Client, TanStack Query, MSW-Handler und konsistente Demo-Fixtures verbinden.
- Personen CRUD, Familienzuordnung, Ereignisse, Quellen und Stammbaum-Interaktionen als zusammenhängende Abläufe implementieren.
- Stammbaumfokus, Generationstiefe, Pan/Zoom und Wiedererkennung identischer Vorfahren.
- Lade-, Leer-, Validierungs-, Fehler- und Bestätigungszustände, GEDCOM-Dialog zunächst nur als klar gekennzeichneter Mock.

**Abnahme**
- Im Browser eine Person erstellen, bearbeiten, mit Eltern verbinden und im Graph sehen, anschließend eine Quelle/einen Beleg hinzufügen.
- Fehler simulieren und prüfen, dass UI und Daten konsistent bleiben.
- Diese Abläufe mindestens teilweise durch Playwright abdecken. Mock-Datenverhalten nach Reload klar dokumentieren; keine echte dauerhafte Speicherung vortäuschen.
- Mock-Frontend ohne Go-Server vollständig demonstrierbar. Nutzer nimmt Benutzerführung und Interaktionen ab.

### Etappe 3 – Fachmodell, API und SQLite-Design finalisieren

**Umsetzen**
- ER-Diagramm, Beziehungskardinalitäten, Integritätsregeln und Datumstyp anhand der Mock-Workflows ausarbeiten.
- Besitz von Beziehungen, Löschregeln, Projektgrenzen und importierte GEDCOM-Informationen definieren.
- OpenAPI für die nächste Backend-Etappe finalisieren; Codegenerierung einrichten.
- Schema-Migrationen, Testdaten und Datenbankzugriffsstrategie planen; ADRs für offene Entscheidungen.

**Abnahme**
- Beispielkonstellationen im Modell nachweisbar: Adoption, Halbgeschwister, zwei Partnerschaften, unbekannte Eltern, gemeinsamer Vorfahr und widersprüchlicher Geburtsbeleg.
- Keine doppelten kanonischen Beziehungsdaten. Ungültige projektübergreifende Verbindungen und Zyklen haben klare Regeln.
- Nutzer kann Schema-/API-Entscheidungen vor größeren Implementierungsarbeiten prüfen.

### Etappe 4 – Reales Go-/SQLite-Backend

**Umsetzen**
- Go-Modul, Chi-Router, API-Generierung, Konfiguration, SQLite und Migrationen.
- Kleinste vertikale Scheibe zuerst: Projekt → Person → Persistenz → API → Test.
- Danach Familie, Beziehung, Ereignisse, Quellen/Belege, Notizen und Orte hinzufügen.
- Transaktionsregeln, Graphabfragen und Medienverwaltung ergänzen.
- Integrations- und Domänentests mit temporären Datenverzeichnissen.

**Abnahme**
- Neuer leerer Datenspeicher wird automatisch initialisiert; erneuter Start führt Migrationen nicht doppelt aus.
- CRUD und Graph-Endpunkte geben vertragskonforme Daten zurück, auch bei ungültigen Eingaben.
- Daten bleiben nach Neustart erhalten. Tests für ungültige Beziehungen, rekursive Graphen und Quellenkonflikte bestehen.
- API lässt sich unabhängig vom Frontend testen.

### Etappe 5 – Reales Frontend und Backend zusammenführen

**Umsetzen**
- MSW im Produktionspfad deaktivieren; denselben Client an Go anbinden.
- Mock- und echte API anhand desselben Vertrags testen.
- Filesystem-Medien, Fehlermeldungen, Cache-Invalidierung, Bestätigungen und persistente Einstellungen vervollständigen.
- App mit Produktions-Frontend im Go-Server einbetten.

**Abnahme**
- End-to-End: neues Projekt, Ahnen anlegen, Beziehungen setzen, Lebensereignis, Beleg und Medien speichern, nach Backend-Neustart alles erneut anzeigen.
- MVP-Workflows aus Etappe 2 auf realem Backend wiederholen; Mock-Tests weiter nutzbar.
- Keine echten API-Aufrufe werden stillschweigend durch Mocks beantwortet.
- Build startet als Go-Artefakt ohne separaten Vite-Server.

### Etappe 6 – GEDCOM, Backup und Wiederherstellung

**Umsetzen**
- Unterstützte GEDCOM-5.5.1-/7.0-Teilmenge definieren, Parser, Importvorschau, transaktionalen Import, Export und Berichte implementieren.
- Abdeckung mit synthetischen Testdateien schrittweise erweitern.
- Konsistente vollständige Datensicherungen inklusive Medien, verifizierbares Restore.

**Abnahme**
- Die dokumentierte GEDCOM-Teilmenge besteht Import-/Export-/Reimport-Tests inklusive Familien, Datum, Umlauten und Quellen.
- Fehler und nicht unterstützte Tags werden angezeigt; fehlerhafter oder abgebrochener Import hinterlässt keine Teilprojekte.
- Backup einer Installation in ein frisches Datenverzeichnis wiederherstellen und Personen, Beziehungen, Belege und Dateien auf Übereinstimmung prüfen.

### Etappe 7 – Lokale Veröffentlichung (MVP)

**Umsetzen**
- Lokalen Launcher, Loopback-Sicherheit, Datenverzeichnisse, Port- und Einzelinstanzbehandlung, Shutdown.
- Build-Script und Release-Artefakt für vereinbarte Zielplattform; eine portable Version zuerst, Installer optional.
- Kein erforderlicher Internetzugang. Datensicherheit bei Updates und Fehlern beachten.
- Kurzanleitung: Start, Datenort, Beenden, Backup, Restore, Fehlerbehebung.

**Abnahme**
- Auf einer sauberen Zielplattform ohne Entwicklerwerkzeuge, Node.js, Go oder Datenbankserver starten.
- Anwendung öffnet sich, offline funktionieren alle MVP-Funktionen; Persistenz nach Neustart.
- Kein öffentlich gebundener Server im Lokalmodus; lokale Schutzmaßnahmen getestet.
- Neustart, belegter Port, ungültiges Datenverzeichnis und Upgrade aus vorherigem Schema sind getestet.
- Release erst nach manueller Nutzerabnahme. Nicht getestete Plattformen als solche benennen.

### Etappe 8 – Optionaler Cloud-/Serverbetrieb

**Umsetzen**
- Headless-Modus, persistentes Volume, Dockerfile, Compose-Beispiel, HTTPS-Reverse-Proxy.
- Benutzeranmeldung, sichere Sitzungen, Projektrollen und Autorisierung inkl. Dateizugriff. Keine lokalen Auth-Ausnahmen im Servermodus.
- Backup/Restore, Betriebsdokumentation, kontrollierte Benutzeranlage.
- Optional Zusammenarbeit, Änderungshistorie und weitere Funktionen.

**Abnahme**
- Lokale Datensicherung auf separater Serverinstanz wiederherstellen und im Browser mit derselben App öffnen.
- Unauthentifizierte/unerlaubte Projekt- und Medienzugriffe werden abgewiesen.
- Daten über Container-Neustart erhalten; Backups wiederherstellbar.
- Test mit wenigen gleichzeitig lesenden und schreibenden Nutzern, Fehler bei DB-Sperre werden sauber behandelt.
- Kein paralleler zweiter Anwendungskern, kein Wechsel zu PostgreSQL.

## 10. Gemeinsame Qualitätsregeln / Definition of Done

Für jede Etappe passende Prüfungen ausführen und konkrete Befehle plus Ergebnis dokumentieren. Noch nicht vorhandene Scripts im jeweiligen Setup anlegen; Beispiele (keine Behauptung, dass Dateien bereits existieren):

- Frontend: `npm run lint`, `npm run typecheck`, `npm run test`, `npm run build` im Web-Paket.
- E2E: `npm run test:e2e` oder definierter Playwright-Aufruf.
- Backend ab Etappe 4: `go test ./...`, `go vet ./...`, `go build ./cmd/genealogy` im Go-Modul (für Release über das Build-Script mit Embed-Assets).
- OpenAPI-Generierung reproduzierbar; keine ungewollte Änderung generierter Dateien nach erneutem Lauf.
- Geänderte UI visuell prüfen, normale und Fehlerzustände und Light/Dark berücksichtigen.
- Sicherheits- und Datenschutzanforderungen der jeweiligen Betriebsart testen.
- README, relevante Entscheidungen und Fortschritt in `docs/development-log.md` aktuell halten.
- Nur tatsächlich durchgeführte Tests als bestanden melden. Fehlende Umgebung, Testdaten oder Plattform explizit nennen. Keine destruktiven Aufräumaktionen oder ungefragten Deployments.

### Etappenbericht an den Nutzer

1. Kurz: Ziel und erledigte Funktionen.
2. Geänderte Dateien, Architekturentscheidungen und Abweichungen.
3. Verifikationsmatrix: Prüfung / Befehl / Ergebnis (bestanden, fehlgeschlagen, nicht durchgeführt).
4. Screenshot(s) bzw. konkrete manuelle Testschritte.
5. Bekannte Grenzen und offener Punkt.
6. Vorschlag für die nächste Etappe und Bitte um Freigabe.

## 11. Offene Entscheidungen

- Projektname, endgültige Zielplattformen und Lizenz.
- Genaues relationales Modell für Beziehungen, Quellen/Behauptungen und Datumsqualifikatoren.
- Konkrete GEDCOM-Kompatibilitätsmatrix.
- Projekt- und Mediengrenzen, endgültiges Speicherkonzept und Backup-Format.
- Umgang mit grafischen Duplikat-Knoten und Layout bei sehr großen Stammbäumen.
- Lokaler Launcher, Installer und späterer Server-Zugriffsschutz im Detail.
- Optionale Wails-Hülle, Karten und erweiterte Exporte.

## 12. Startanweisung für Codex

Lies dieses Dokument und style.md vollständig. Prüfe das vorhandene Repository und die verfügbaren Design-Skills. Beginne ausschließlich mit Etappe 0, sofern ich keine andere Etappe freigebe. Der erste Schwerpunkt ist ein hochwertiger, interaktiver Frontend-Prototyp. Implementiere nicht vorzeitig das Backend. Nutze fachlich plausible fiktive Daten. Schlage Änderungen an den Vorgaben zunächst begründet vor. Führe die passenden Prüfungen durch und zeige mir einen überprüfbaren Zwischenstand, bevor du mit der nächsten Etappe fortfährst.
