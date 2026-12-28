# Entwicklungslog

## 28. Dezember 2026 · Etappe 0 · Projektgrundlage

- `apps/web` ist ein eigenständiges npm-Paket mit Lockfile. Node.js 24 und npm 11 bilden die lokale Entwicklungsbasis, Node.js 26 ist ebenfalls durch den Browserlauf geprüft.
- React mit striktem TypeScript und Vite liefert eine kleine deutschsprachige Startansicht. TanStack Router definiert die wenigen Routen direkt im Code. Bei wachsender Routenzahl kann die Entscheidung für dateibasiertes Routing neu bewertet werden.
- Tailwind CSS 4 verarbeitet semantische Variablen aus der Parchment-Palette. Die lokal gepflegte shadcn/ui-Komponente verwendet Radix Slot und Lucide-Icons. System-Sans und Georgia bilden die Schriftenbasis dieser Etappe.
- ESLint prüft TypeScript und React Hooks. Vitest mit Testing Library prüft den Einstieg im DOM. Playwright prüft Navigation, Fokus und Layout im Browser.
- Die [Demo-Datenplanung](demo-daten-plan.md) beschreibt drei Generationen, mehrere Familienverbände, Adoption, historische Datumsformen und widersprüchliche Belege.

### Prüfprotokoll

| Prüfung | Befehl / Umgebung | Ergebnis |
| --- | --- | --- |
| Saubere Installation | `npm ci --offline --cache /tmp/radix-npm-cache` auf macOS arm64, Node 24.10.0 und npm 11.6.0 | Bestanden. Das npm-Cache-Verzeichnis wurde zuvor aus der öffentlichen Registry befüllt. Der System-DNS war in der Testsitzung nicht verfügbar, daher wurde die Registry bei der Erstinstallation temporär separat aufgelöst. |
| Lokaler Dev-Start | `npm run dev -- --host 127.0.0.1 --port 5173 --strictPort` | Bestanden. Startseite, Hin- und Rücknavigation und die Fehlerseite wurden in Yab geprüft. |
| Lint | `npm run lint` | Bestanden. |
| Typecheck | `npm run typecheck` | Bestanden. |
| DOM-Smoke-Test | `npm run test` | 1 von 1 bestanden. |
| Produktions-Build | `npm run build` | Bestanden. Statische Dateien in `apps/web/dist/`. |
| Browser-Smoke-Test | `npm ci` und `npm run test:e2e` im temporären offiziellen Playwright-Image `mcr.microsoft.com/playwright:v1.66.1-noble`, Node 26.15.1 und npm 11.21.3 | 3 von 3 bestanden. Chromium prüfte den Produktions-Build bei 1440 × 900, 1280 × 800 und 390 × 844. |
| Sichtprüfung und Kontrast | Startseiten-Screenshots bei allen drei Größen, gerenderte Farben in Yab | Kein horizontaler Überlauf. Text und Begleittext auf Parchment erreichten 11,94:1 und 5,39:1. Die Primäraktion erreichte 6,53:1, der Fokusring zur Seitenfläche 6,09:1. |

Der native Playwright-Lauf scheiterte auf diesem Mac beim Start des Browserprozesses. Der abschließende Chromium-Lauf im lokalen Container war erfolgreich. Er prüfte Tastaturfokus, Hin- und Rücknavigation, das Neuladen der zweiten Route und JavaScript-Laufzeitfehler. Die Screenshots liegen im lokal ignorierten Verzeichnis `apps/web/test-results/screenshots/`.

Der endgültige Projektname, die Zielplattformen und die Bestätigung der vorhandenen GPLv3-Lizenzdatei sind offen.

Etappe 1 umfasst die Abnahme des vollständigen Modern-Heritage-Designsystems und der vier Kernansichten Übersicht, Personenliste, Personenprofil und Stammbaum.
