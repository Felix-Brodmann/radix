# Radix · Ahnenforschung

Radix ist der vorläufige Name einer Open-Source-Anwendung für genealogische Forschung. Der abgenommene React- und Mock-API-Prototyp verwendet das Modern-Heritage-Design. Alle Personen, Orte, Bilder und Belege der Demoprojekte sind fiktiv.

## Lokal starten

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

Der [verbindliche REST-Vertrag 1.0.0](openapi/openapi.yaml) verwendet OpenAPI 3.0.4 und die gleichursprüngliche Basis `/api/v1`. Er beschreibt paginierte Lesemodelle, genealogische Aussagen und Präferenzen, Familien- und Forschungsbefehle, Medien, Merge und maschinenlesbare HTTP-Fehler. Die [API-Konventionen](docs/rest-api.md), der [SQLite-Abgleich](docs/rest-api-persistence.md) und die [fiktiven HTTP-Beispiele](openapi/examples/workflows.json) begleiten den Vertrag.

Die Go-Modelle und Chi-Schnittstellen liegen in `apps/api/internal/httpapi`, die TypeScript-Typen für den neuen Vertrag in `apps/web/src/api/contract`. Go 1.26 oder neuer wird für die Go-Generierung verwendet.

```sh
cd apps/api
go generate ./internal/httpapi
CGO_ENABLED=0 go test -count=1 -v ./internal/httpapi
```

Der startfähige React-Prototyp verwendet bis zur Umstellung weiterhin den [eingefrorenen Vertrag 0.4.1](openapi/legacy/prototype-0.4.1.yaml) mit seinem Demo-Arbeitsbereich und MSW. Seine versionierten Browserdaten und die bisherigen Workflows sind weiterhin prüfbar. Die [Migrationsmatrix](docs/rest-api-migration.md) dokumentiert den Wechsel. Der neue Vertrag enthält in dieser Etappe generierten Transportcode und isolierte Vertragsprüfungen. Der produktive Go-Server folgt in Etappe 4.

## Relationales Schema prüfen

In `apps/api` liegen die Goose-Migrationen (`00001_initial.sql`, `00002_audit_refinements.sql`) mit repräsentativen SQL-Abfragen und isolierten Datenbankprüfungen. Das Go-Modul verwendet ausschließlich fiktive Daten in temporären SQLite-Dateien.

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
- [Technisches Prüfprotokoll Etappe 3.5 & 4.0](docs/audit/verification-report.md)
- [Architekturentscheidungen (ADRs 0001–0012)](docs/decisions/)

Etappen 2, 3.1–3.5 und 4.0 (Architekturkorrekturen F-01 bis F-07) sind umgesetzt. Migration `00002_audit_refinements.sql`, die bereinigte OpenAPI-Spezifikation (`1.0.0`), die reproduzierbare `sqlc`-Pinning-Konfiguration (`v1.32.0`) und der abgeglichene 120-Operationen-Implementierungsplan für Etappe 4 wurden vollständig verifiziert (Go/SQLite-Integritäts- und 50k-Planprüfungen, 47 OpenAPI-Workflow-Beispiele, GEDCOM-Fixtures, Frontend-Lint/Typecheck/Build, 28 Vitest-Tests, `npm audit` mit 0 Befunden, 1 Produktions-Smoke-Test und 54/54 Mock-Browsertests im Playwright-Container). Die erneute Empfehlung lautet **GO für Etappe 4.1**; als Betriebshinweis aus `govulncheck` wird ein Patch-Update der lokalen Go-Toolchain (`go1.26.1` → `go1.26.12+`) vor produktiver Auslieferung empfohlen. Der produktive Go-Server beginnt erst nach Freigabe in Etappe 4.1. Im Repository liegt eine GPLv3-Lizenzdatei; die endgültige Lizenzentscheidung wird weiterhin als offener Punkt geführt. [Technisches Prüfprotokoll](docs/audit/verification-report.md)
