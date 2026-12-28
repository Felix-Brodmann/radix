# Radix · Ahnenforschung

Radix ist der vorläufige Name einer Open-Source-Anwendung für genealogische Forschung. Etappe 1 liefert einen interaktiven React-Prototyp im Modern-Heritage-Design. Alle Personen, Orte, Bilder und Belege der Demoprojekte sind fiktiv.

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

Der Browser merkt sich die Darstellung lokal und die Projektwahl im aktuellen Tab. Hinzugefügte Personen und Änderungen an Favoriten gehen beim Neuladen verloren. Verwende ausschließlich fiktive Daten.

## Prüfen und bauen

Diese Befehle laufen in `apps/web`.

| Befehl | Zweck |
| --- | --- |
| `npm run lint` | ESLint für Quellcode, Tests und Konfiguration |
| `npm run typecheck` | Strikte TypeScript-Prüfung |
| `npm run test` | Vitest für Einstieg, Demo-Daten, Beziehungen und Baumlayout |
| `npm run api:generate` | TypeScript-Typen aus `openapi/openapi.yaml` erzeugen |
| `npm run api:check` | Prüfen, ob die generierten Typen aktuell sind |
| `npm run build` | Typecheck und statischer Vite-Produktions-Build nach `dist/` |
| `npm run build:mock` | Demo-Build mit MSW nach `dist-mock/` |
| `npm run preview -- --mode mock` | Lokale Vorschau des zuvor gebauten Demo-Frontends |
| `npm run test:e2e` | Playwright mit Chromium und axe-core auf dem Demo-Build bei drei Bildschirmgrößen |

Einmalig für Playwright den Testbrowser installieren und dann die Browser-Tests ausführen.

```sh
npx playwright install chromium --only-shell
npm run test:e2e
```

Die Browser-Tests belegen lokal Port 4173 und schreiben 24 ganzseitige Screenshots nach `test-results/` (vier Ansichten, zwei Farbschemata, drei Bildschirmgrößen).

## API-Grundlage

Der [OpenAPI-Vertrag](openapi/openapi.yaml) beschreibt die Lesezugriffe unter `/api/v1`. Der generierte Typvertrag liegt in `apps/web/src/api/schema.d.ts`. Die App ruft über openapi-fetch und TanStack Query die Projektliste, den Arbeitsbereich eines Demoprojekts und den Stammbaum mit Fokus, Richtung und Tiefe ab. Der Arbeitsbereich enthält den kleinen, vollständigen Demo-Datensatz für Profile, Suche, Archiv und Übersicht. Größere Projekte benötigen später begrenzte Abfragen und paginierte Listen.

MSW greift auf einen zentralen fiktiven Datenspeicher zu. Entwicklungsserver und expliziter Demo-Build aktivieren den Worker. Der Produktions-Build erwartet eine gleichursprüngliche API. Das bisherige Formular zum temporären Anlegen einer Person und Favoriten bleiben lokaler Zustand im Tab.

## Projektstand und Grundlagen

- [Projektkontext und Roadmap](projekt-kontext.md)
- [Modern-Heritage-Styleguide](style.md)
- [Arbeitsanweisungen](AGENTS.md)
- [Entwicklungslog mit Prüfprotokoll](docs/development-log.md)
- [Plan für den fiktiven Demo-Datensatz](docs/demo-daten-plan.md)

Etappe 2 ist bis zur API-Lesegrundlage umgesetzt. Im Repository liegt eine GPLv3-Lizenzdatei. Die Projektvorgaben führen die endgültige Lizenzentscheidung noch als offen.
