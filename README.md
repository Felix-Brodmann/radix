# Ahnenforschung

Eine moderne Open-Source-Anwendung für genealogische Forschung. Der aktuelle Stand ist die technische Grundlage für den interaktiven Frontend-Prototyp im Modern-Heritage-Design.

## Lokal starten

Vorausgesetzt werden Node.js 24 oder 26 und npm 11. Mit installiertem nvm wählt `nvm use` Node.js 24 aus `.nvmrc`.

```sh
cd apps/web
npm ci
npm run dev
```

Öffne die im Terminal ausgegebene lokale URL im Browser. Über **Projektstand ansehen** gelangst du zu einer zweiten Route. `Ctrl+C` beendet den Dev-Server.

## Prüfen und bauen

Diese Befehle laufen in `apps/web`.

| Befehl | Zweck |
| --- | --- |
| `npm run lint` | ESLint für Quellcode, Tests und Konfiguration |
| `npm run typecheck` | Strikte TypeScript-Prüfung |
| `npm run test` | Vitest-Smoke-Test mit Testing Library |
| `npm run build` | Typecheck und statischer Vite-Produktions-Build nach `dist/` |
| `npm run preview` | Lokale Vorschau des gebauten Frontends |
| `npm run test:e2e` | Playwright-Smoke-Test auf einer lokalen Vorschau des Produktions-Builds in drei Viewport-Größen |

Einmalig für Playwright den Testbrowser installieren und dann die Browser-Tests ausführen.

```sh
npx playwright install chromium --only-shell
npm run test:e2e
```

Die Browser-Tests belegen lokal Port 4173 und schreiben Screenshots nach `test-results/`.

## Projektstand und Grundlagen

- [Projektkontext und Roadmap](projekt-kontext.md)
- [Modern-Heritage-Styleguide](style.md)
- [Arbeitsanweisungen](AGENTS.md)
- [Entwicklungslog mit Prüfprotokoll](docs/development-log.md)
- [Plan für den fiktiven Demo-Datensatz](docs/demo-daten-plan.md)

Die Startansicht prüft den Aufbau und die Navigation. Die genealogischen Ansichten und das vollständige Designsystem folgen nach Freigabe von Etappe 1. Im Repository liegt eine GPLv3-Lizenzdatei. Die Projektvorgaben führen die endgültige Lizenzentscheidung noch als offen.
