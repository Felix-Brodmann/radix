# Radix · Ahnenforschung

Radix ist der vorläufige Name einer Open-Source-Anwendung für genealogische Forschung. Der abgenommene React- und Mock-API-Prototyp verwendet das Modern-Heritage-Design. Alle Personen, Orte, Bilder und Belege der Demoprojekte sind fiktiv.

## Lokale Radix-Anwendung bauen und starten

Vorausgesetzt werden Node.js 24 oder 26, npm 11 und ein Go-Kommando mit Toolchain-Auswahl. Das Go-Modul und der Release-Build verwenden Go **1.26.12**. Der Build lädt diese Version bei Bedarf in den Go-Modulcache. [Offizielle Go-Downloads](https://go.dev/dl/#go1.26.12)

Vom Repository-Stamm aus starten.

```sh
npm --prefix apps/web run build:radix
./bin/radix
```

Der Befehl installiert die Frontend-Abhängigkeiten mit `npm ci`, baut die Vite-Produktion, übernimmt die Assets nach `apps/api/internal/webassets/dist/` und kompiliert `bin/radix` (Windows `bin/radix.exe`) mit `CGO_ENABLED=0`. Das Binary liefert React, Schriftdateien und Bilder offline aus. Es benötigt zur Laufzeit weder Node noch einen Vite-Server.

Radix bindet nur an `127.0.0.1` und wählt standardmäßig einen freien Port. Es öffnet im Standardbrowser einen Einmal-Link, der 120 Sekunden gültig ist. Bei Startproblemen im Browser benutze ein privates Terminal und `./bin/radix --no-browser`. Öffne dort den ausgegebenen Link. Enter erstellt bei Bedarf einen neuen Link. Die Ausgabe des Einmal-Links gehört zum Launcher und sollte vertraulich bleiben. Strg+C beendet Radix. Ein geschlossener Browser-Tab lässt den Prozess weiterlaufen.

| Einstellung | Vorgabe |
| --- | --- |
| `--data-dir` / `RADIX_DATA_DIR` | macOS `~/Library/Application Support/Radix`, Windows `%LOCALAPPDATA%\Radix`, Linux `$XDG_DATA_HOME/radix` oder `~/.local/share/radix` |
| `--listen` / `RADIX_LISTEN` | `127.0.0.1:0`. Alternativ einen freien Port wie `127.0.0.1:48141` wählen. Port 80 ist wegen der exakten Host-Prüfung ausgeschlossen. |
| `--no-browser` | Manueller Start auf derselben Loopback-Adresse. Der Einmal-Link erscheint auf stdout und die Diagnosen auf stderr. |
| `--storage-backend` / `RADIX_STORAGE_BACKEND` | `local` (Desktop-Standard ohne Docker/S3). Optional `s3` für S3-kompatible Objektspeicher (SeaweedFS / Cloud-S3). |
| `--s3-endpoint` / `RADIX_S3_ENDPOINT`, `--s3-bucket` / `RADIX_S3_BUCKET`, `--s3-region` / `RADIX_S3_REGION`, `--s3-prefix` / `RADIX_S3_PREFIX` | Nur bei `RADIX_STORAGE_BACKEND=s3`. Zugangsdaten ausschließlich per Umgebungsvariable (`RADIX_S3_ACCESS_KEY_ID[_FILE]`, `RADIX_S3_SECRET_ACCESS_KEY[_FILE]`) oder AWS-Standard-Chain. Entfernte Endpunkte erzwingen HTTPS (TLS 1.2+). |
| `--debug` | HTTP-Diagnosen mit Bereich, Status und Dauer |

CLI-Flags haben Vorrang vor den Umgebungsvariablen. Verwende ein privates Datenverzeichnis auf einem lokalen Dateisystem außerhalb des Repositorys und Installationsordners. Pro Datenverzeichnis läuft eine Instanz.

Vor HTTP-Bereitschaft initialisiert Radix `genealogy.db` oder migriert eine unterstützte ältere Datenbank vorwärts auf Schema 7. Der Start legt den lokalen Benutzer an, öffnet das gewählte Storage-Backend (standardmäßig `LocalFSAdapter` auf `<data-dir>/blobs` via `os.OpenRoot`, optional `S3Adapter` mit `HeadBucket`-Readiness-Check und Storage-Switch-Guard über `<data-dir>/storage-identity.json`), bereinigt temporäre Upload-Spools (`<data-dir>/tmp/uploads`) und führt die Startup-Recovery des Dateijournals (`file_journal`) aus. Die lokale Desktop-Installation funktioniert weiterhin vollständig ohne Docker, S3 oder Internetverbindung. Die Migrationen liegen im Binary. Schema 7 ergänzt `file_journal`, erweiterte Medienmetadaten, Familien-/Ereignis-Medienlinks, digitale PDF-Seitenbereiche und manuelle primäre Personenporträts. Zur Freigabe muss der Datenbank- und Storage-Start erfolgreich sein; bei einem S3-Fehler erfolgt kein stiller Rückfall auf einen leeren lokalen Speicher. Sichere vorhandene Daten vor einem Upgrade bei gestopptem Prozess mit einem SQLite-konsistenten Verfahren. [SQLite-Betrieb und Migrationen](docs/sqlite-operation.md) · [Storage-Architektur](docs/storage-architecture.md) · [SeaweedFS-Testsetup](deploy/seaweedfs/README.md)

Die authentifizierte REST-API unter `/api/v1` verwaltet Projekte, Personen, Fachfragen, Aussagen und Familien in SQLite. Sie unterstützt Familienverbände mit typisierten Mitgliedschaften, getrennten Partnerschaftsepisoden und expliziter Elternschaft. Ein Familienbündel kann Personen und Beziehungen atomar anlegen. Aus der bevorzugten Abstammung entstehen azyklische Eltern-Kind-Kanten und abgeleitete biologische Geschwister. Eine neue Installation hat eine leere Projektliste. [Projekt-API](docs/rest-api-persistence.md#projekt-api-in-etappe-43) · [Personen- und Aussagen-API](docs/rest-api-persistence.md#personen-und-aussagen-api-in-etappe-44) · [Familien-API](docs/rest-api-persistence.md#familien-api-in-etappe-45)

Das eingebettete Release-Frontend zeigt den Hinweis zur Projekt-API. Die regulären Projekt- und Genealogie-Workflows der Oberfläche verwenden den eingefrorenen Prototyp-Vertrag im separaten Mock-Modus. Die lokale HTTP-API bietet 93 produktive Operationen für Projekte, Personen, Aussagen, Familien, Ereignisse, Zeitleisten, Orte, quellenorientierte Forschung, Forschungsnotizen, Medienverwaltung, Stammbaum und projektweite Suche (identisch für `LocalFSAdapter` und `S3Adapter`). Medien unterstützen validierte Multipart-Uploads (JPEG, PNG, WebP, TIFF, PDF, `text/plain` bis 50 MiB), unveränderliche Originaldateien im lokalen `os.OpenRoot`- oder S3-kompatiblen Speicher, crash-sicheres Dateijournal, Verknüpfungen mit Personen, Familien, Ereignissen, Quellen und Fundstellen (inkl. digitaler PDF-Seitenbereiche und manueller Porträtauswahl) sowie autorisiertes HTTP-Range-Streaming (`200`/`206`/`416`/`HEAD`). Produktive S3-Umgebungen verwenden serverseitig atomares `If-None-Match: "*"` (`auto`/`strict`); `head_guard` ist experimentell und nicht für den produktiven Einsatz freigegeben. Ausstehende Fachoperationen melden `503 temporarily_unavailable`. [Quellen-API](docs/rest-api-persistence.md#quellen-und-belege-in-etappe-47) · [Forschungsnotizen](docs/rest-api-persistence.md#forschungsnotizen-in-etappe-482) · [Medienverwaltung](docs/rest-api-persistence.md#lokaler-dateispeicher-medienverwaltung-und-dateijournal-in-etappe-483) · [Übergabe Etappe 5](docs/rest-api-migration.md#umsetzungsreihenfolge-und-abnahme-für-etappe-5) · [Gesamtabnahme 4.8.5](docs/audit/stage-4.8.5-acceptance.md) · [Historische Datumswerte](docs/historical-dates.md)

### Build direkt prüfen

```sh
GOTOOLCHAIN=go1.26.12 go version -m bin/radix
cd apps/web
npx playwright install chromium firefox webkit
npm run test:local
```

Die Build-Metadaten weisen `go1.26.12`, `radix_release` und `CGO_ENABLED=0` aus. Die Browser-Suite startet ausschließlich das gebaute Binary, prüft den Einmal-Link, navigiert direkt zu `/personen` und überprüft Fetch-Aufrufe, lokale Assets, Themes und den fehlenden Service Worker. Die Go-Prozesstests prüfen Projekt-, Personen-, Familien- und Ereignisworkflows mit Neustart.

```sh
cd apps/api
GOTOOLCHAIN=go1.26.12 CGO_ENABLED=0 go test -count=1 -v ./cmd/radix -run TestProjectWorkflowAcrossProcessRestart
RADIX_RELEASE_BINARY="$PWD/../../bin/radix" GOTOOLCHAIN=go1.26.12 CGO_ENABLED=0 go test -count=1 -v ./cmd/radix -run 'Test(Person|Family|Event)WorkflowAcrossProcessRestart'
```

[Befehle und Ergebnisse](docs/audit/verification-report.md#etappe-46--ereignisse-historische-daten-und-orte)

## Mock-Prototyp lokal starten

Vorausgesetzt werden Node.js 24 oder 26 und npm 11. Mit installiertem nvm wählt `nvm use` Node.js 24 aus `.nvmrc`.

```sh
cd apps/web
npm ci
npm run dev
```

Öffne die im Terminal ausgegebene lokale URL im Browser. Der Dev-Server nutzt MSW für die fiktiven API-Antworten. `Ctrl+C` beendet den Dev-Server.

## Prototyp ausprobieren

1. Öffne in der Übersicht der Familie Ahrens den **Stammbaum**. Verschiebe und zoome die Ansicht. Wähle Emil Heller aus und wechsle zwischen Familiendiagramm, Vorfahren und Listenansicht.
2. Vergleiche in Emils Profil das Geburtsregister von 1911 mit der abweichenden Angabe im Schulregister. Prüfe die Adoption durch Otto Weber.
3. Suche mit `⌘ K` oder `Strg K` nach „Clara Heller“. Beide Namensformen führen zum Profil von Clara Ahrens. Filtere unter **Personen** nach Geburtsort und Forschungsstand.
4. Wechsle zwischen Hell, Dunkel und System sowie über den Projektwähler zur Familie Möller. Bei schmalem Fenster öffnet das Menü die Navigation.

## Personen und Projekte verwalten

- Öffne den Projektwähler und wähle **Neues Projekt**. Die Übersicht eines leeren Projekts bietet den Einstieg über **Person hinzufügen**.
- Im Personenprofil lassen sich Anzeigename, Geburtsname, Ehename, alternative Namen und grundlegende Lebensdaten bearbeiten. Historische Datumsangaben wie „um 1850“ bleiben als Text erhalten. Alternative Namen sind in der Suche auffindbar.
- Personen ohne Verknüpfungen lassen sich im Profil nach Bestätigung löschen. Bestehende Familienbeziehungen, Belege und Notizen schützen eine Person vor Löschung.
- Der Projektwähler bietet Umbenennen und Löschen. Beim Löschen eines Projekts werden nach Bestätigung alle zugehörigen Daten entfernt.

Im simulierten Betrieb bleiben Änderungen pro Browserprofil und Origin über einen Reload erhalten. Favoriten gelten bis zum Neuladen. Unter **Einstellungen → Demodaten zurücksetzen** stellt Radix nach Bestätigung die ursprünglichen fiktiven Projekte wieder her und löscht lokale Änderungen. Verwende ausschließlich fiktive Daten. Bei einer Fehlermeldung zu beschädigten Demodaten bleiben die vorhandenen Daten bis zur Bestätigung des angebotenen Resets erhalten.

## Familien und Verwandtschaft verwalten

1. Öffne **Familien**. In der Ahrens-Demo kannst du nach „Clara Heller“ suchen oder nach **Ehe** filtern. Das Familienprofil zeigt Mitglieder, Elternschaftstypen und vorhandene Ereignisse.
2. Wähle **Familie anlegen**, bestimme den Verbandstyp und ordne Personen zu. Über **Neu** kannst du eine fiktive Person direkt im Dialog erfassen. Leere Erwachsenenplätze bleiben unbekannt. Die Elternschaft wird für jedes Kind ausdrücklich gesetzt.
3. Öffne **Stammbaum**, wähle eine Person und ordne im Detailbereich Eltern, einen Partner oder Kinder zu. Dort lassen sich vorhandene Familienzuordnungen bearbeiten. Die Linienlegende unterscheidet biologische, adoptive und soziale Elternschaft.
4. Eine Eltern-Kind-Kante entfernst du im Familieneditor über **Keine Zuordnung**. Das Familienprofil bietet außerdem das bestätigte Löschen des ganzen Verbands. Personen und vorhandene Ereignisse bleiben erhalten.
5. Lade die Seite neu und prüfe den gespeicherten Stand. Vor Änderungen kannst du die fiktiven Ausgangsdaten unter **Einstellungen → Demodaten zurücksetzen** wiederherstellen.

[Beziehungsmodell des Prototyps](docs/data-model.md)

## Quellenorientiert forschen

1. Starte mit `npm run dev` in `apps/web`. Lege unter **Orte** einen fiktiven Ort mit historischem Namen an.
2. Erfasse unter **Ereignisse** oder im Personenprofil eine Geburt und eine Taufe. Verwende denselben Ort und eine Originalangabe wie „um 1887“.
3. Lege unter **Quellen** ein fiktives Kirchenbuch an. Öffne es und erfasse eine konkrete Fundstelle. Wähle als Bezug ein Ereignis, eine Person oder eine Eltern-Kind-Beziehung.
4. Öffne Emil Hellers Zeitleiste und vergleiche die überlieferten Geburtsdaten von 1911 und 1912. Die bevorzugte und die widersprüchliche Angabe sind am selben Ereignis sichtbar.
5. Lege unter **Forschungsnotizen** eine offene Frage an, verknüpfe die Quelle und markiere die Recherche nach der Bearbeitung als abgeschlossen. Prüfe den Stand nach einem Reload.

## Prüfen und bauen

Diese Befehle laufen in `apps/web`.

| Befehl | Zweck |
| --- | --- |
| `npm run lint` | ESLint für Quellcode, Tests und Konfiguration |
| `npm run typecheck` | Strikte TypeScript-Prüfung |
| `npm run test` | Vitest für Prototyp, Beziehungen, Cache und den neuen REST-Transport |
| `npm run api:generate` | TypeScript-Typen des verbindlichen REST-Vertrags erzeugen |
| `npm run api:check` | Aktualität der neuen und eingefrorenen TypeScript-Typen prüfen |
| `npm run api:legacy` | Eingefrorene Typen für den bestehenden Prototyp reproduzieren |
| `npm run build` | Typecheck und statischer Vite-Produktions-Build nach `dist/` |
| `npm run build:mock` | Demo-Build mit MSW nach `dist-mock/` |
| `npm run preview -- --mode mock` | Lokale Vorschau des zuvor gebauten Demo-Frontends |
| `npm run test:prod` | Produktions-Build mit gleichursprünglichen REST-Testantworten, ohne aktive Mock-API |
| `npm run test:e2e` | Playwright mit Chromium und axe-core auf dem Demo-Build bei drei Bildschirmgrößen |

Einmalig für Playwright den Testbrowser installieren und dann die Browser-Tests ausführen.

```sh
npx playwright install chromium --only-shell
npm run test:e2e
```

Die Browser-Tests belegen lokal Port 4173 und schreiben Screenshots der Kernansichten und Verwaltungsdialoge sowie der Familienkonstellationen nach `test-results/`.

## REST-API

Der [verbindliche REST-Vertrag 1.1.0](openapi/openapi.yaml) verwendet OpenAPI 3.0.4 und die gleichursprüngliche Basis `/api/v1`. Der aktive Teil umfasst alle 88 ursprünglichen MVP-Operationen, die vier ursprünglichen optionalen Operationen und das additiv eingeführte Medien-`HEAD`. Er beschreibt paginierte Lesemodelle, genealogische Aussagen und Präferenzen, Familien- und Forschungsbefehle, Medien (inkl. Byte-Ranges, `HEAD`, Familien-/Ereignislinks, PDF-Seitenbereiche und Porträtauswahl), Merge und maschinenlesbare HTTP-Fehler. Die [API-Konventionen](docs/rest-api.md), der [SQLite-Abgleich](docs/rest-api-persistence.md) und die [fiktiven HTTP-Beispiele](openapi/examples/workflows.json) begleiten den Vertrag.

Die Go-Modelle und Chi-Schnittstellen liegen in `apps/api/internal/httpapi`, die TypeScript-Typen für den neuen Vertrag in `apps/web/src/api/contract`. Die verifizierte Go-Toolchain für Generierung, Tests und Release ist Go 1.26.12.

```sh
cd apps/api
export GOTOOLCHAIN=go1.26.12
go generate ./internal/httpapi
CGO_ENABLED=0 go test -count=1 -v ./internal/httpapi
```

Der startfähige React-Prototyp verwendet bis zur Umstellung weiterhin den [eingefrorenen Vertrag 0.4.1](openapi/legacy/prototype-0.4.1.yaml) mit seinem Demo-Arbeitsbereich und MSW. Seine versionierten Browserdaten und die bisherigen Workflows sind weiterhin prüfbar. Die [Migrationsmatrix](docs/rest-api-migration.md) dokumentiert den Wechsel. Der Go-Server bindet die generierten Chi-Routen. Ausstehende Fachoperationen antworten mit `503 temporarily_unavailable`.

## Relationales Schema prüfen

In `apps/api` liegen die Goose-Migrationen (SQL-Migrationen 1–4 und Go-Migration 5), der SQLite-Transaktionskern und die generierten sqlc-Abfragen. Beim normalen Release-Build stehen die generierten Go-Dateien bereits im Repository. Das Go-Modul verwendet ausschließlich fiktive Daten in temporären SQLite-Dateien.

```sh
cd apps/api
CGO_ENABLED=0 go test -count=1 -v ./...
RADIX_SCHEMA_BENCH=1 CGO_ENABLED=0 go test -count=1 -v ./internal/database -run 'TestQueryPlansAndSyntheticScale|TestUUIDStorageComparison'
./scripts/sqlc.sh compile
./scripts/sqlc.sh generate
```

[Werkzeugversionen, Messergebnisse und Testabdeckung](docs/sqlite-verification.md) · [Datenmodell und Wörterbuch](docs/relational-data-model.md) · [Betriebs- und Transaktionskonzept](docs/sqlite-operation.md)

## Projektstand und Grundlagen

- [Projektkontext und Roadmap](projekt-kontext.md)
- [Modern-Heritage-Styleguide](style.md)
- [Arbeitsanweisungen](AGENTS.md)
- [Entwicklungslog mit Prüfprotokoll](docs/development-log.md)
- [Plan für den fiktiven Demo-Datensatz](docs/demo-daten-plan.md)
- [Abschlussbericht zum Frontend- und Mock-API-Prototyp](docs/frontend-abschlussbericht.md)
- [Technische Bestandsaufnahme für Etappe 3](docs/backend-bestandsaufnahme.md)
- [Domänenmodell und offene Entscheidungen für Etappe 3.1](docs/domain-model.md)
- [Fachliches Glossar](docs/domain-glossary.md) und [zwölf Modellierungsbeispiele](docs/domain-model-examples.md)
- [Abgleich des Domänenmodells mit Mock-API und Frontend](docs/domain-model-transition.md)
- [GEDCOM-Kompatibilitätskonzept](docs/gedcom-compatibility.md), [Fixtures](tests/fixtures/gedcom/README.md) und [Prüfprotokoll](docs/gedcom/verification.md)
- [Architekturprüfung Etappe 3.5 & Stand nach Etappe 4.0 (GO für Etappe 4.1)](docs/audit/architecture-review.md)
- [Traceability-Matrix, Schema-, Vertrags- & Berechtigungsprüfung](docs/audit/traceability-and-contracts.md)
- [Threat Model, Sicherheit, Datenschutz & Betriebskonzept](docs/audit/security-and-operations.md)
- [Konkretisierung offener GEDCOM-Architekturentscheidungen](docs/audit/gedcom-decisions.md)
- [MVP-Abgrenzung, Implementierungspläne (Etappe 4 & 5) & Teststrategie](docs/audit/roadmap-and-testing.md)
- [Technisches Prüfprotokoll bis Etappe 4.7](docs/audit/verification-report.md)
- [Abschlussberichte und Operationsmatrizen für Etappe 4.4](docs/audit/stage-4.4-operations.md) und [Etappe 4.5](docs/audit/stage-4.5-operations.md) · [Etappe 4.6](docs/audit/stage-4.6-operations.md) · [Etappe 4.7](docs/audit/stage-4.7-operations.md) · [Etappe 4.8.2](docs/audit/stage-4.8.2-operations.md) · [Etappe 4.8.3](docs/audit/stage-4.8.3-operations.md) · [Etappe 4.8.4](docs/audit/stage-4.8.4-operations.md)
- [Storage-Architektur](docs/storage-architecture.md), [Medien- und Dokumentenkonzept](docs/media-concept.md), [Medien-Sicherheit und Datenschutz](docs/media-security-and-privacy.md), [Backup und Storage-Migration](docs/media-backup-and-migration.md), [SeaweedFS-Testsetup](deploy/seaweedfs/README.md), [Schema-/OpenAPI-Abgleich 4.8.1](docs/audit/stage-4.8.1-schema-api-alignment.md) und [Detailplan 4.8.2–4.8.5](docs/audit/stage-4.8-plan.md)
- [Architekturentscheidungen (ADRs 0001–0014)](docs/decisions/)

Etappe 4.0 ist in `main` integriert. Etappen 4.1 bis 4.8.5 sind abgenommen bzw. freigegeben. Etappe 4.10 schließt den Backend-MVP ab. Der Arbeitsstand von Etappe 5 wartet auf Freigabe. Etappe 4.8.4 ergänzt den produktiven `S3Adapter` (AWS SDK for Go v2), die Backend-Konfiguration inkl. Storage-Switch-Guard sowie das reproduzierbare SeaweedFS-4.60-Docker-Compose-Setup mit Live-Integrationstests bei unverändert offline lauffähigem Desktop-Standard (`RADIX_STORAGE_BACKEND=local`). Im Repository liegt eine GPLv3-Lizenzdatei. Die endgültige Lizenzentscheidung ist offen. [Entwicklungslog](docs/development-log.md) · [Backend-Abschluss 4.10](docs/audit/stage-4.10-acceptance.md)
