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

## 28. Dezember 2026 · Etappe 1 · Designsystem und interaktiver Prototyp

Radix ist der vorläufige Projektname. Die Übersicht, der Stammbaum, die Personenliste und das Profil sind über TanStack Router miteinander verknüpft. Die Anleitung zur [manuellen Abnahme](../README.md#prototyp-ausprobieren) führt durch das Projekt.

### Gestaltung und Umsetzung

- Semantische CSS-Variablen für helle und dunkle Flächen, Text, Rahmen, Fokus, Zustände, Diagramme und Navigation bilden die Grundlage für Tailwind und die lokalen UI-Komponenten. Die Systemdarstellung folgt Änderungen des Betriebssystems. Inter und Source Serif 4 werden über Fontsource lokal ausgeliefert. Die Schriftlizenzen liegen in `apps/web/public/licenses/`.
- Die AppShell verbindet einklappbare Navigation, mobiles Menü, Favoriten, Projektwahl und globale Suche nach Namen, Orten und Quellen. Radix Dialog steuert Fokus, Tastaturbedienung und Rückkehr zum Auslöser. Die Suche berücksichtigt abweichende Namensformen.
- Die Übersicht kombiniert eine fiktive Ortsansicht, verlinkte Kennzahlen, zuletzt bearbeitete Personen und Forschungsnotizen. Die synthetischen Porträts und die Ortsansicht wurden per integrierter Bildgenerierung erstellt und liegen unter `apps/web/public/demo/`. Bei fehlendem Porträt erscheinen Initialen.
- Die Personenliste behält Suchbegriff, Sortierung und Filter beim Profilbesuch bei. Das Profil verbindet Ereignisse, Verwandtschaft und synthetische Belegauszüge. Für Emil bleiben die Geburtsangaben 1911 und 1912 nebeneinander nachvollziehbar.
- React Flow wird beim Öffnen des Stammbaums geladen. Das Layout gruppiert die geordneten Demofamilien nach Generation. Es zeigt Adoptionen gestrichelt und erlaubt Verschieben, Zoomen, Einpassen, Personenauswahl, Fokuswechsel, Richtung und Generationentiefe. Eine Liste bietet einen zweiten Zugang zu den Personen.
- Das [Demo-Projekt Ahrens](demo-daten-plan.md) hat sieben Personen, drei Familienverbände, drei Generationen und drei Quellen. Die Familie Möller dient dem Projektwechsel und der Prüfung langer Namen sowie fehlender Daten. Beide Projekte verwenden lokale TypeScript-Daten ohne API. Projektwahl und Theme liegen in Session- bzw. Local Storage. Neu angelegte Personen und Favoritenänderungen bleiben im Arbeitsspeicher.

### Prüfprotokoll

| Prüfung | Befehl / Umgebung | Ergebnis |
| --- | --- | --- |
| Installation | `npm ci --offline --cache /tmp/radix-npm-cache` auf macOS arm64, Node 24.10.0 und npm 11.6.0 | Bestanden. Wie in Etappe 0 war für den Download zuvor eine temporäre DNS-Auflösung nötig. |
| Lokaler Start | `npm run dev -- --host 127.0.0.1 --port 5173 --strictPort` | In Yab geöffnet und Navigation, Stammbaum, Detailansicht und Profil geprüft. |
| Lint und Typen | `npm run lint`, `npm run typecheck` | Beide bestanden. |
| Unit- und DOM-Tests | `npm run test` | 4 von 4 bestanden. Geprüft wurden Einstieg, Namensformen, Verwandtschaft, Quellen und Generationenauswahl. |
| Produktions-Build | `npm run build` | Bestanden. Vite warnt bei der indirekten Abhängigkeit `react-compiler-runtime` zur Direktive `"use no memo"`. Die Anwendung setzt keinen React Compiler ein. |
| Chromium | `npm ci`, `npm run test:e2e` im lokalen Container `mcr.microsoft.com/playwright:v1.66.1-noble`, Node 26.15.1 und npm 11.21.3 | 15 von 15 bestanden. Die Tests bauen das Frontend und starten die Vorschau auf Port 4173. |
| Sichtprüfung und Barrierefreiheit | Übersicht, Stammbaum, Personenliste, Emil Hellers Profil jeweils hell und dunkel bei 1440 × 900, 1280 × 800 und 390 × 844 | 24 ganzseitige Screenshots geprüft. Kein horizontaler Seitenüberlauf, keine ungefangenen Seitenfehler, keine von axe-core erkannten Verstöße mit WCAG-2.0/2.1-Tags A und AA. |

Die Browser-Tests prüfen auch Projektwechsel, Tastatursuche, Fokus nach Escape, gespeicherte Darstellung, Filterrückkehr, Belegdialog, temporäre neue Personen und die Bedienung des Stammbaums. Die native Chromium-Ausführung auf diesem Mac war bereits in Etappe 0 am Browserstart gescheitert. Für die automatisierte Prüfung kam deshalb der lokale Linux-Container zum Einsatz. Die Mobilgröße ist eine Chromium-Simulation mit Touch-Unterstützung. Echte Mobilgeräte, weitere Browser-Engines und ein umfassender manueller WCAG-Test stehen aus.

Bei der Sichtprüfung wurden die Übersicht für 1280 × 800 verdichtet, die Zeitspanne von Martas Geburt deutlicher vom Todesjahr getrennt und mobile Baumkarten angepasst. Bei der Interaktionsprüfung fielen blockierte Klicks auf Personenkarten und eine abgeschnittene Adoptionslinie bei offenem Detailbereich auf. Beides wurde behoben und mit einem erneuten Browserlauf geprüft. Die zugängliche Beschriftung der Suche wurde korrigiert.

Die lokale Galerie liegt unter `apps/web/playwright-report/etappe-1/index.html`, das Archiv unter `apps/web/playwright-report/Radix-Etappe-1.zip`. Beide sind von Git ausgenommen. Ein neuer Playwright-Lauf erzeugt die Einzelaufnahmen unter `apps/web/test-results/`.

### Grenzen und Abnahme

Das Layout ist auf die kleinen, geordneten Demofamilien mit bis zu zwei Generationen Abstand zur Fokusperson ausgelegt. Große Stammbäume und mehrfach auftretende Vorfahren sind offen. Für die Abnahme sind besonders die Lesbarkeit der kompakten Baumkarten und die Wahl zwischen Diagramm und Liste als mobilem Einstieg relevant. Quellen zeigen synthetische Textauszüge. Eine vollständige Mock-API, Go-Backend und SQLite sind nicht Teil dieser Etappe.

Etappe 1 ist zur Abnahme bereit. Etappe 2 wartet auf Freigabe.

## 28. Dezember 2026 · Etappe 2 · API-Lesegrundlage

- [OpenAPI 3.1 des Prototyps](../openapi/legacy/prototype-0.4.1.yaml) beschreibt drei GET-Endpunkte unter `/api/v1`. Die Projektliste liefert ID und Name, der Arbeitsbereich bündelt die Daten für Übersicht, Personenliste, Profile, globale Suche und Archiv. Der Graph liefert sichtbare Personen-IDs nach Generation und nimmt Fokus, Richtung und Tiefe entgegen.
- `npm run api:generate` erzeugt `apps/web/src/api/schema.d.ts`. openapi-fetch verwendet diesen Typvertrag. TanStack Query verwaltet Cache und Ladezustände mit projektbezogenen Schlüsseln und gibt Abbruchsignale an den Client weiter. Die Oberfläche zeigt Ladefehler mit einer Aktion zum Wiederholen.
- Die MSW-Handler beziehen ihre Antworten aus `apps/web/src/mocks/store.ts`. Browser-MSW ist im Vite-Dev-Modus und im ausdrücklich gebauten Demo-Modus aktiv. Der Demo-Build schreibt nach `dist-mock/`. Der Produktions-Build schreibt nach `dist/` und erwartet eine gleichursprüngliche API. Node-MSW nutzt in Tests dieselben Handler.
- Der Arbeitsbereich liefert bewusst den vollständigen kleinen Demo-Datensatz. Für größere Datenbestände sind paginierte oder gezielte Einzelabfragen vorgesehen. Die bestehende temporäre Personenerfassung und Favoriten bleiben lokaler Zustand im Tab.
- Aufgelöste Versionen sind TanStack Query 5.109.0, openapi-fetch 0.17.0, openapi-typescript 7.13.0 und MSW 2.15.0. Der OpenAPI-Generator deklariert TypeScript 5 als Peer. Ein auf den Generator begrenzter npm-Override behält TypeScript 6.0.3 bei. Typgenerierung und Kompatibilität wurden mit der installierten Version geprüft.

| Prüfung | Befehl / Umgebung | Ergebnis |
| --- | --- | --- |
| Saubere Installation | `npm ci` im Playwright-Container mit Node 26.15.1 und npm 11.21.3 | Bestanden. npm meldete einen Hinweis zum MSW-Installationsskript. Der bereits erzeugte Worker liegt im Repository. |
| API-Typen | `npm run api:generate`, `npm run api:check` | Reproduzierbar, generierte Datei aktuell. |
| Lint und Typen | `npm run lint`, `npm run typecheck` | Beide bestanden. |
| Unit-, DOM- und API-Tests | `npm run test` | 7 von 7 bestanden. Enthält Projektgrenzen, Abfrageparameter, HTTP 400 und 404 sowie Wiederholen nach HTTP 500. |
| Produktions-Build | `npm run build` | Bestanden. Die bekannten Vite-Hinweise zur Direktive `"use no memo"` bestehen fort. Die JavaScript-Bundles enthalten weder die Demo-Familiennamen noch die MSW-Initialisierung. |
| Browser | `npm run test:e2e` in Chromium im lokalen Playwright-Container `mcr.microsoft.com/playwright:v1.66.1-noble` | 15 von 15 bestanden. Der gefilterte Stammbaumaufruf wurde im Browser bis zur Antwort des Service Workers geprüft. Der native Start von Chromium auf macOS endete zuvor mit SIGTRAP. |
| Gerenderte Ansichten | 24 Playwright-Screenshots bei 1440 × 900, 1280 × 800 und 390 × 844 in Hell und Dunkel | Sichtgeprüft, kein horizontaler Seitenüberlauf und keine von axe-core erkannten Verstöße. Aufnahmen liegen lokal in `apps/web/playwright-report/api-grundlage/`. |

Die API-Lesegrundlage ist verifiziert. Die weiteren Workflows der Etappe 2 warten auf Freigabe.

## 28. Dezember 2026 · Etappe 2.2 · Personen- und Projektverwaltung

- OpenAPI 0.2.0 ergänzt die Schreiboperationen für Projekte und Personen sowie das Zurücksetzen der Demo. openapi-typescript erzeugt den Typvertrag. Alle Formulare verwenden openapi-fetch und TanStack Query.
- Personen führen Anzeigename, Geburtsname, Ehename und bis zu zehn alternative Namensformen. Die Suche berücksichtigt alle Namensformen. Lebensdaten bleiben historische Freitextangaben. Die API prüft Pflichtfelder, Längen, Jahresangaben, exakte ISO-Daten und die Reihenfolge zweier reiner Jahreszahlen. Eine vollständige Interpretation historischer Angaben folgt mit dem Fachmodell.
- Personenmutationen liefern den aktualisierten Arbeitsbereich, ersetzen den betroffenen Cache-Eintrag und invalidieren Graphabfragen für dasselbe Projekt. Das bisherige temporäre Formular speichert jetzt als Mutation. Der Fokus des Stammbaums wechselt beim Löschen seiner bisherigen Fokusperson zur nächsten verfügbaren Person.
- Beim Löschen verknüpfter Personen antwortet die API mit HTTP 409. So bleiben Familienbeziehungen, Adoptionen, Belege und Notizen erhalten. Beim bestätigten Löschen eines Projekts werden die zugehörigen Daten gemeinsam entfernt. Das Löschen des letzten Projekts führt zu einem Einstieg für ein neues Projekt.
- Der MSW-Datenspeicher speichert den Zustand unter `radix-demo-v1` in Local Storage. Pro Schreibzugriff wird der zuletzt gespeicherte Stand gelesen und als Ganzes aktualisiert. Der Simulationsmodus ist in der Navigation und in den Einstellungen sichtbar. Ein bestätigter Reset stellt beide Demoprojekte wieder her. Gleichzeitige Bearbeitung über mehrere Tabs, Sicherung und Migration künftiger Speicherformate sind für diesen Prototyp offen.
- Die Dialoge verwenden die vorhandenen Radix- und Modern-Heritage-Komponenten. Struktur und Navigation der abgenommenen Ansichten wurden beibehalten. In der Sichtprüfung wurde die Reset-Bestätigung aus dem verschachtelten Dialog gelöst. In schmalen Personenformularen bleiben die Aktionen beim Scrollen sichtbar. Ein erster Browserlauf fand eine abweichende zugängliche Beschriftung für den Simulationshinweis. Die Beschriftung wurde korrigiert.

| Prüfung | Befehl / Umgebung | Ergebnis |
| --- | --- | --- |
| API-Typen | `npm run api:generate`, `npm run api:check` | Bestanden. Generierte Typen entsprechen dem Vertrag. |
| Lint, Typen und Patch | `npm run lint`, `npm run typecheck`, `git diff --check` | Bestanden. |
| Unit-, DOM- und API-Tests | `npm run test` | 10 von 10 bestanden. Geprüft wurden unter anderem Projektgrenzen, ungültige Daten, Löschschutz, leerer Projektbestand und Reset. |
| Produktions-Build | `npm run build` | Bestanden. Vite meldet weiterhin den bekannten Hinweis zur Direktive `"use no memo"` aus `react-compiler-runtime`. |
| Browser | `npm ci`, `npm run test:e2e` im lokalen Playwright-Container `mcr.microsoft.com/playwright:v1.66.1-noble`, Node 26.15.1 und npm 11.21.3 | 21 von 21 bestanden. Die neue Suite prüft Projekt- und Personenänderungen, Profil, Liste, Suche, Graph, Kennzahlen, Reload, Projekttrennung, Löschschutz und Wiederholen nach simuliertem Speicherfehler mit unveränderten Eingaben. |
| Gerenderte Ansichten | 1440 × 900, 1280 × 800 und 390 × 844, Light und Dark | 48 Aufnahmen der Dialoge und 24 Aufnahmen der Kernansichten erzeugt. Die Dialoge wurden visuell geprüft. Keine in den Tests erkannten axe-core-Verstöße. Mobilgröße in Chromium simuliert. |

Die Dialogaufnahmen liegen in `apps/web/playwright-report/etappe-2-2/`, das Archiv unter `apps/web/playwright-report/Radix-Etappe-2-2.zip`. Beide sind von Git ausgenommen. Etappe 2.2 ist zur Abnahme bereit und die weiteren Workflows warten auf Freigabe.

## 28. Dezember 2026 · Etappe 2.3 · Familien und Verwandtschaft

- Familienübersicht mit Namenssuche, Verbandstyp und Kinderfilter. Das Familienprofil zeigt Mitglieder, explizite Elternschaftstypen und vorhandene Ereignisse. Familienlinks sind in Personenprofilen und der globalen Suche verfügbar.
- Familienverwaltung und Zuordnungen laufen über OpenAPI 0.3.0, den typisierten Client, TanStack Query und MSW. Inline erfasste Personen werden gemeinsam mit dem Familienverband gespeichert. Die Mock-API validiert Projektgrenzen, Rollen, Selbstbeziehungen, Duplikate und Zyklen für den gesamten betroffenen Projektgraphen. Beim Entfernen einer Kante oder eines Verbands bleiben Personen und Ereignisse erhalten.
- Der versionierte Speicher überführt Etappe 2.2 beim Lesen in das neue Modell und schreibt bei der nächsten Mutation nach `radix-demo-v2`. Der bestehende Reset stellt die aktualisierten Ausgangsdaten wieder her. Kardinalitäten, kanonische Kanten, Ableitung von Geschwistern, Löschregeln und vorläufige GEDCOM-Abbildung stehen im [Datenmodell](data-model.md).
- React Flow bleibt Grundlage des Stammbaums. Die Generationen folgen dem Abstammungsgraphen. Gemeinsame Vorfahren erscheinen einmal mit mehreren Verbindungen. Aus dem Detailbereich lassen sich Familienzuordnungen öffnen, ergänzen und entfernen. Die Ansicht behält Fokus, Tiefe, Zoom und Verschiebung bei Änderungen derselben Abfrage bei. Bei neuen Fokuspersonen wird der neue Ausschnitt eingepasst.
- Im Browser wurden die Ergebnisgruppen der globalen Suche und die Feldnamen im Familieneditor präzisiert. Bei der visuellen Prüfung wurden der Text gemeinsamer Vorfahren für kleine Karten verdichtet, Anschlüsse von Partnerschafts- und Abstammungslinien getrennt und der Titel des scrollbaren Familieneditors sichtbar gehalten.

| Prüfung | Befehl / Umgebung | Ergebnis |
| --- | --- | --- |
| API-Typen und Patch | `npm run api:generate`, `npm run api:check`, `git diff --check` | Bestanden. |
| Frontend | `npm run lint`, `npm run typecheck`, `npm run build` | Bestanden. Der bekannte Vite-Hinweis zur Direktive `"use no memo"` bleibt bestehen. |
| Unit-, DOM- und API-Tests | `npm run test` | 16 von 16 bestanden. Enthält Voll- und Halbgeschwister, Adoption und soziale Elternschaft, Lebenszyklus eines Verbands, gemeinsame Vorfahren, Integritätsfehler und Speicherupgrade aus Etappe 2.2. |
| Browser | `npm ci`, `npm run test:e2e -- --workers=3` in Chromium im lokalen Playwright-Container `mcr.microsoft.com/playwright:v1.66.1-noble`, Node 26.15.1 und npm 11.21.3 | Final 33 von 33 bestanden. E2E deckt Mehrkind- und Patchworkfamilien, Adoption, fehlende Eltern, Bearbeiten im Graph, Persistenz, Löschung und einen simulierten Speicherfehler mit erfolgreichem Wiederholen ab. Frühere Läufe zeigten mehrdeutige Selektoren und Zeitüberschreitungen in konkurrierenden Läufen. |
| Sichtprüfung und axe-core | Hell und Dunkel bei 1440 × 900, 1280 × 800 und 390 × 844 | 30 Aufnahmen der neuen Ansichten und Dialoge archiviert. Sichtprüfung einschließlich der finalen Linienführung und mobilen Karten. Keine automatisiert erkannten axe-core-Verstöße im abschließenden Lauf. Schmaler Viewport in Chromium simuliert. |

Die lokale [Screenshot-Galerie](../apps/web/playwright-report/etappe-2-3/index.html) und das ZIP-Archiv liegen im von Git ausgenommenen `apps/web/playwright-report/`. Die Stammbaumtiefe ist im Prototyp auf zwei Generationen begrenzt. Dichte Graphen können Linienkreuzungen enthalten. Die offenen Fragen zu widersprüchlichen Elternschaftsaussagen, Wiederverheiratung desselben Paars und zur GEDCOM-Abbildung sind im Datenmodell festgehalten. Etappe 2.3 ist zur Abnahme bereit.

## 28. Dezember 2026 · Etappe 2.4 · Ereignisse, Orte, Quellen und Forschungsnotizen

- OpenAPI 0.4.0 ergänzt projektbezogene Schreiboperationen und Lesedaten für Ereignisse, Orte, Quellenbeschreibungen, Belege und Notizen. Die Formulare nutzen openapi-fetch und TanStack Query. Änderungen liefern den aktualisierten Arbeitsbereich.
- Die Lebenszeitleiste und Familienprofile zeigen bearbeitbare Ereignisse. Historische Datumsangaben bleiben im Original erhalten und können zusätzlich als genau, teilweise bekannt, ungefähr, Zeitraum oder unbekannt eingeordnet werden. Neu erfasste Geburts- und Todesereignisse bestimmen die kompakte Anzeige. Bestehende Personfelder bleiben als Fallback erhalten.
- Orte besitzen historische Namen, eine geografische Freitextzuordnung, optionale Koordinaten und Verweise auf betroffene Personen und Ereignisse. Die Ortsauswahl in Formularen verwendet diese Projektliste.
- Quellenbeschreibungen und einzelne Fundstellen haben getrennte IDs. Ein Beleg kann eine Person, ein Ereignis oder eine konkrete Eltern-Kind-Kante referenzieren. Vergleichbare Angaben bleiben nebeneinander erhalten. Eine bevorzugte Angabe je Ziel und Aussagebezeichnung wird zentral erzwungen. Sie schreibt das Ereignisdatum nicht um.
- MSW speichert den erweiterten Arbeitsbereich unter `radix-demo-v3`. Migrationen lesen vorhandene Stände aus `radix-demo-v1` und `radix-demo-v2` und erhalten Originaltext und Referenzen. Alte relative Notizdaten bleiben als Anzeige erhalten. Die Migration erfindet keine Erstellungsdaten.
- Die Mock-API validiert Projektgrenzen und schützt referenzierte Quellen, Orte, Ereignisse und Elternschaftskanten. Ein bevorzugter Beleg muss vor dem Löschen umgestuft werden. Forschungsnotizen verwenden Plaintext und unterstützen mehrere Verknüpfungen.
- Bei der Sichtprüfung wurden die Aktionen der Lebenszeitleiste gebündelt. Die offenen Fragen zu Aussage-IDs, Konflikten, Orts-Hierarchien, Kalendern und Ereignisbeteiligten stehen im [Datenmodell](data-model.md).

| Prüfung | Befehl / Umgebung | Ergebnis |
| --- | --- | --- |
| API-Typen und Patch | `npm run api:generate`, `npm run api:check`, `git diff --check` | Bestanden. |
| Frontend | `npm run lint`, `npm run typecheck`, `npm run build` | Bestanden. Der bekannte Vite-Hinweis zur Direktive `"use no memo"` bleibt bestehen. |
| Unit-, DOM- und API-Tests | `npm run test` | 20 von 20 bestanden. Abgedeckt sind Originaldatum, wiederverwendbare Orte, konkurrierende Angaben, Referenzintegrität, provisorische Speichermigration, Projektgrenzen sowie Bearbeiten und Löschen ungebundener Datensätze. |
| Browser | `npm ci`, `npm run test:e2e -- --workers=3` in Chromium im lokalen Playwright-Container `mcr.microsoft.com/playwright:v1.66.1-noble`, Node 26.15.1 und npm 11.21.3 | Final 39 von 39 bestanden. Enthält unsichere Geburt, Taufe am selben Ort, Kirchenbuch und Taufeintrag, widersprüchliche Geburtsbelege, Beleg zu einer Adoption, Notizabschluss, Löschschutz und Wiederholen nach simuliertem Speicherfehler. Vor dem Reload wartet der Notiztest auf die bestätigte Mutation. |
| Sichtprüfung und axe-core | Hell und Dunkel bei 1440 × 900, 1280 × 800 und 390 × 844 | 42 Aufnahmen der Arbeitsansichten und Ereignisdialoge archiviert. Kein horizontaler Seitenüberlauf und keine automatisiert erkannten axe-core-Verstöße in den geprüften Ansichten. Der schmale Viewport wurde in Chromium simuliert. |

Die lokale [Screenshot-Galerie](../apps/web/playwright-report/etappe-2-4/index.html) und das ZIP-Archiv liegen im von Git ausgenommenen `apps/web/playwright-report/`. Etappe 2.4 ist zur Abnahme bereit.

## 28. Dezember 2026 · Etappe 2.5 · Integration und Qualitätssicherung

- Der [Abschlussbericht](frontend-abschlussbericht.md) bündelt Funktionsstand, Fehlerkorrekturen, Abnahme, Screenshots und offene Grenzen. Die [Bestandsaufnahme](backend-bestandsaufnahme.md) erfasst Entitäten, Kardinalitäten, 28 REST-Operationen, Validierung und Transaktionsanforderungen für Etappe 3.
- OpenAPI 0.4.1 und MSW verwenden einen typisierten Fehler für beschädigte Demo-Speicherstände. Schemaform, zentrale Referenzen und der Abstammungsgraph werden nach dem Lesen bzw. Migrieren geprüft. Lesen, Schreibversuche und Abbrechen des Reset-Dialogs lassen beschädigte Daten unverändert. Der bestätigte Reset stellt die zwei fiktiven Ausgangsprojekte wieder her.
- Begonnene Graphabfragen werden beim Ersetzen des Projektcaches abgebrochen. Mutationen laufen innerhalb der App-Instanz serialisiert. Favoriten sind nach Projekt gruppiert. Leere und fehlerhafte Ansichten greifen auf dieselbe Theme-Auswahl zu. Lange Namen und Freitexte umbrechen an geprüften Engstellen.
- Der vollständige E2E-Ablauf erstellt drei Generationen, eine zusätzliche Partnerschaft und eine Adoption, erfasst Orte, Ereignisse und Belege einschließlich Widerspruch, schließt eine Notiz ab und vergleicht den Arbeitsbereich nach Reload und Projektwechsel. Ergänzende Tests prüfen bis zu 51 fiktive Personen über die API und einen gerenderten Ausschnitt mit 26 Knoten.
- Der Produktions-Smoke-Test steuert dieselbe Origin mit REST-Testantworten an und prüft Browserregistrierungen und Build-Artefakte. Nach einer Korrektur der Build-Bedingung an der dynamischen Importstelle entfällt der zuvor mitgebaute Mock-Chunk. Das generische, statisch kopierte Worker-Skript bleibt inaktiv.
- `npm explain react-compiler-runtime` führt den Build-Hinweis auf die direkte Graphabhängigkeit `@xyflow/react@13.1.0` und deren Laufzeitpaket `react-compiler-runtime@1.0.0` zurück. Die Direktive ist ein Compile-Hinweis in der Abhängigkeit. Der geprüfte Produktions-Build und die Graphinteraktionen sind erfolgreich. Es wurde kein Vendor-Patch eingeführt.

| Prüfung | Ergebnis |
| --- | --- |
| `npm ci`, `npm run api:generate`, `npm run api:check`, `npm run lint`, `npm run typecheck`, `npm run build`, `git diff --check` | Bestanden. Saubere Installation im offiziellen Playwright-Container. |
| `npm run test` | 24 von 24 bestanden. |
| `npm run test:prod` und `npm run test:e2e -- --workers=3` | 1 von 1 Produktions-Smoke-Tests und 54 von 54 Mock-Browsertests bestanden. |
| Visueller Audit und axe-core | Hell und Dunkel bei 1440 × 900, 1280 × 800 und 390 × 844 geprüft. Keine automatisiert erkannten Verstöße. 90 Aufnahmen im lokalen Prüfarchiv. |

Der Frontend- und Mock-API-Prototyp ist als Referenz für Etappe 3 zur Abnahme bereit.

## 29. Dezember 2026 · Etappe 3.1 · Genealogisches Domänenmodell

- Arbeitsbranch `feat/data-model` wurde vom integrierten Stand der Etappe 2 (`f8922a4`) erstellt. Der [Abgleich des Prototyps](domain-model-transition.md) basiert auf dem OpenAPI-Vertrag 0.4.1 sowie Formularen, Abfragen, Projektionen, MSW-Schreibpfaden und Local-Storage-Migrationen.
- Das [Domänenmodell](domain-model.md) schlägt typisierte Aussagen mit stabiler ID, einen Auswahlverweis je Fachfrage und n:m-Bewertungen konkreter Fundstellen vor. Familienmitgliedschaft, Partnerschaftsepisode und Elternschaft haben getrennte Verantwortlichkeiten. Historische Datums- und Ortsangaben bewahren den Wortlaut und lassen ihn getrennt von Deutung und Suchprojektion prüfen.
- Vier ER-Diagramme, ein Abstammungsdiagramm, ein [Glossar](domain-glossary.md) und [zwölf fiktive Verifikationsfälle](domain-model-examples.md) begleiten den Entwurf. Die [GEDCOM-Matrix](gedcom-compatibility.md) basiert auf FamilySearch GEDCOM 5.5.1 mit Errata, GEDCOM 7.0.18 und der zugehörigen GEDZIP-Spezifikation. Konkrete Programmkompatibilität und Roundtrip-Prüfung folgen mit der GEDCOM-Abbildung.
- Fünf [ADRs](decisions/) dokumentieren Alternativen und Folgen. Aussage-/Belegmodell, Graphsemantik, stabile UUIDv7-Identitäten mit Merge sowie Rollen- und Auditgrenzen sind ausdrücklich zur manuellen Freigabe markiert.
- Der Umfang des Branches ist auf Repository-Dokumentation beschränkt. SQLite-Schema, API-Vertrag, Go-Fachlogik, GEDCOM-Umsetzung und UI bleiben in ihren jeweiligen Folgeetappen. Etappe 3.2 wartet auf Freigabe.

| Prüfung | Befehl / Ergebnis |
| --- | --- |
| Bestehende Unit-, DOM- und API-Tests | `cd apps/web` und `npm run test` mit Node 24.10.0. **24 von 24 bestanden.** |
| Generierte API-Typen | `cd apps/web` und `npm run api:check` bestanden. `git diff --exit-code HEAD -- apps openapi` bestätigt den unveränderten Implementierungs- und Vertragsstand. |
| Diagramme | `node /tmp/radix-domain-diagrams/check.mjs docs/domain-model.md docs/domain-model-examples.md` hat fünf Blöcke mit Mermaid 11 geparst und mit jsdom als SVG ausgegeben. Temporäre Installation außerhalb des Repositorys. Textmaße sind simuliert, die Darstellung auf GitHub wurde nicht visuell geprüft. |
| Dokumentation und Fallprüfung | `python3 /tmp/radix-domain-diagrams/check-docs.py` und `git diff --check` bestanden. Temporärer Dokumentencheck für Links, zwölf Fallüberschriften, fünf ADRs und Leerraum. Separate Berechnung des julianischen Beispiels und Pfadprüfung der zyklischen Hypothese bestanden. Die Fälle prüfen den fachlichen Vorschlag und sind keine Backend-Tests. |
| Frontend-Abnahme | Lint, Typecheck, Build und Browser-Matrix wurden für diese Dokumentationsetappe nicht erneut ausgeführt. Die letzte vollständige App-Abnahme steht im [Abschlussbericht der Etappe 2](frontend-abschlussbericht.md). |

## 29. Dezember 2026 · Etappe 3.2 · Relationales SQLite-Datenmodell

- Auf `feat/data-model` wurde das freigegebene Domänenmodell in 31 STRICT-Tabellen, zwei Lesesichten und Datenbankregeln für Präferenzen, projektgebundene Belege, Graphzyklen und Personenweiterleitungen überführt. Die Goose-Migration ist die ausführbare Definition. [Datenmodell, ER-Diagramme und Wörterbuch](relational-data-model.md)
- Aussagen verwenden einen gemeinsamen typisierten Anker. Überlieferte Datums- und Ortsangaben werden an vorhandenen Belegpaaren in Befundgruppen gebündelt. Die reguläre Lebensdatenprojektion liest die einzeln bevorzugten Werte. [ADR 0006](decisions/0006-physische-aussagen-und-befundgruppen.md)
- UUIDv7 bleibt kanonischer TEXT. Die Vergleichsmessung beziffert den höheren Platzbedarf gegenüber BLOB. Projektlöschung, direkte Aliasziele und atomisches Audit sind relational vorbereitet. SQLite-WAL, Wiederherstellung und koordinierte Medienbereinigung haben ein gemeinsames Betriebskonzept. [ADR 0007](decisions/0007-sqlite-identitaeten-und-transaktionen.md) · [SQLite-Betrieb](sqlite-operation.md)
- Die [API-Übergabe](domain-model-transition.md#übergabe-aus-etappe-32) konkretisiert die spätere Projektion von Lebensdaten, Familienepisoden, bevorzugten Kanten, Belegen und Notizen. OpenAPI 0.4.1 und `apps/web` stimmen mit dem freigegebenen Ausgangsstand überein.

| Prüfung | Befehl und Ergebnis |
| --- | --- |
| Goose und Integrität | `CGO_ENABLED=0 go test -count=1 -v ./...` in `apps/api` gegen temporäre SQLite-Dateien, Go 1.26.1, Goose 3.24.3 und modernc 1.64.0 mit SQLite 3.54.1. Up, wiederholtes Up, abgewiesenes Down bei Daten, Down bei leerem Testbestand, anschließendes Up und sämtliche 18 Fachfälle bestanden. `PRAGMA integrity_check` meldete `ok`. `foreign_key_check` blieb leer. |
| Abfragen und Werkzeugkette | `go mod verify` und `CGO_ENABLED=0 go vet ./...` bestanden. `sqlc compile` und `sqlc generate` mit 1.32.0 bestanden, 17 erzeugte Abfragen kompiliert. Zwei rekursive SQL-Abfragen laufen direkt mit dem SQLite-Treiber und sind in der Suite enthalten. FTS5-Sondierung bestanden. Die Aufnahme des Indexes in eine spätere Suchfunktion ist offen. |
| Messung | `RADIX_SCHEMA_BENCH=1 CGO_ENABLED=0 go test -count=1 -v ./internal/database -run 'TestQueryPlansAndSyntheticScale|TestUUIDStorageComparison'`. 100, 5.000 und 50.000 Personen, jeweils mit analysiertem Abfrageplan und warmem Laufzeitmedian. Gesonderter UUID-Vergleich. [Messwerte und Grenzen](sqlite-verification.md#abfragekosten) |
| Frontend lokal | `npm run lint`, `npm run typecheck`, `npm run test`, `npm run build` und `npm run api:check` in `apps/web`, Node 24.10.0 und npm 11.6.0. Alle erfolgreich, 24 von 24 Tests. Der bekannte Vite-Hinweis zur Direktive `"use no memo"` besteht fort. |
| Frontend im Browser | Sauberes `npm ci`, `npm run test:prod` und `npm run test:e2e -- --workers=3` in `mcr.microsoft.com/playwright:v1.66.1-noble`, Node 26.15.1 und npm 11.21.3. 1 Produktions-Smoke-Test und 54 Mock-Browsertests bestanden, inklusive Hell/Dunkel, axe-core und 1440 × 900, 1280 × 800 und 390 × 844. Mobiler Dark-Stammbaum und Desktop-Profil im Light Mode stichprobenartig visuell geprüft. |
| Entwicklungsstand | `git diff --exit-code HEAD -- apps/web openapi`, `git diff --check` und Mermaid-11-Prüfung. Drei neue ER-Blöcke geparst und mit jsdom als SVG gerendert. Die Textmaße der Diagrammprüfung sind simuliert. |

Die ausdrücklich offenen Fachregeln stehen bei den [Integritätszuständigkeiten](relational-data-model.md#aufteilung-der-invarianten). Die relationale Etappe liegt zur Abnahme vor. Der REST-Vertrag folgt nach Freigabe.

## 29. Dezember 2026 · Etappe 3.3 · Verbindliche REST-API

- `feat/data-model` enthält den [REST-Vertrag 1.0.0](../openapi/openapi.yaml) mit 120 Operationen auf 64 Pfaden. Die gemeinsame Basis ist `/api/v1` mit UUIDv7, paginierten Fachlisten, projektbezogenen Lesemodellen, Revisionsvorbedingungen und RFC-9457-Problemen. Personen bieten atomare Namen-/Lebensdatenänderungen. Familienbefehle erfassen Mitgliedschaft, Episode und Elternschaft getrennt. Präferenzwechsel und Befundherkunft bleiben je Aussage sichtbar. Medien und Merge haben eigene HTTP-Abläufe. [Konventionen, Rollen und Fehler](rest-api.md)
- oapi-codegen 2.9.0, runtime 1.10.1, nullable 1.2.0, Chi 5.5.0 und kin-openapi 0.153.0 sind über das Go-Modul und seine Prüfsummen gebunden. Der Web-Generator bleibt bei openapi-typescript 7.13.0 mit openapi-fetch 0.17.0 und bestehendem npm-Lockfile. [Werkzeugentscheidung](decisions/0008-rest-contract-and-tooling.md) · [Fachbefehle, Revision und Alias](decisions/0009-rest-commands.md)
- Der bisherige Prototyp erzeugt und nutzt seinen eigenen eingefrorenen Typvertrag 0.4.1. Die [Migrationsmatrix](rest-api-migration.md) ordnet alle Altoperationen ein und beschreibt die spätere Umstellung von Daten, Views, MSW und Caches. [Abfragen, Transaktionen und Grenzen des SQLite-Modells](rest-api-persistence.md) dokumentiert u. a. bevorzugte Verneinung in `PreferredLifeFacts`, Graphaufwand, Löschschutz historischer Familienzuordnungen und Merge-Blocker für strukturelle Selbsthypothesen. Die freigegebene Goose-Migration und die vorhandenen SQL-Dateien sind identisch zum Ausgangsstand.

| Prüfung | Befehl und Ergebnis |
| --- | --- |
| Verbindlicher OpenAPI-Vertrag | `CGO_ENABLED=0 go test -count=1 -v ./internal/httpapi` in `apps/api`. Formale Validierung von 120 Operationen, Rollenmetadaten und Problemformaten. **42 fiktive HTTP-Beispiele** validiert, darunter **9 absichtlich ungültige Requests** und **18 Problemantworten**. Die Beispiele prüfen u. a. mehrere Namen, widersprüchliche Geburtsdaten, Befundgruppen, Präferenzen, Adoption, zyklische Hypothesen, gemeinsame Vorfahren, Kalender, Projektisolation, Referenzschutz, Merge, Alt-IDs, Revision und Suche. |
| Go-Codegen und isolierter Transport | `go generate ./internal/httpapi` und `cmp` gegen den vorigen Output bestanden. Go 1.26.1 auf macOS arm64, CGO aus. Drei tatsächliche Aufrufe am generierten Chi-Testadapter prüfen Personenanlage-Transport, explizit leere Präferenz mit typisierter Konfliktantwort und Multipart-Upload eines synthetischen Dokuments. Ein Typprüfungstest prüft ausgelassen/null/Wert und geschachtelte Go-Union. Die Testantworten stammen aus Fixtures, es läuft kein produktiver Handler. |
| Alternative OpenAPI-Versionen | Temporäre 3.1.2-Kopie mit Standard-Nullbarkeit erzeugte in beiden Generatoren Typen und bestand den isolierten Go-Vertragslauf. Eine 3.2.0-Probe erzeugte in Go eine `QUERY`-Operation, die der TypeScript-Generator in seinem Ergebnis ausließ. Der endgültige Vertrag bleibt bei 3.0.4. |
| SQLite und sqlc | `go mod verify`, `CGO_ENABLED=0 go test -count=1 -v ./...` und `CGO_ENABLED=0 go vet ./...` bestanden. Bestehende Goose-, Fremdschlüssel-, WAL-, Integritäts-, Forschung-, Elternschafts- und Merge-Suite unter SQLite 3.54.1. `sqlc compile` und `sqlc generate` mit sqlc 1.32.0 bestanden, kompletter Go-Testlauf kompiliert die 17 generierten Abfragen. |
| SQLite-Messregression | `RADIX_SCHEMA_BENCH=1 CGO_ENABLED=0 go test -count=1 ./internal/database -run 'TestQueryPlansAndSyntheticScale\|TestUUIDStorageComparison'` bestanden. Bestehende synthetische Größenstufen und UUID-Vergleich. |
| Web und OpenAPI-Typen | `npm run lint`, `npm run typecheck`, `npm run api:generate`, `npm run api:check`, `npm run test` und `npm run build` in `apps/web` bestanden. Node 24.10.0 und npm 11.6.0. **27/27** Vitest-Tests, davon drei neue openapi-fetch-Transporttests und 24 bestehende Prototyptests. Der bekannte Vite-Hinweis zur Direktive `use no memo` besteht fort. |
| Produktions-Smoke im Browser | **1/1 bestanden** im lokal vorhandenen `mcr.microsoft.com/playwright:v1.66.1-noble`, Node 26.15.1, npm 11.21.3. Nach `npm ci --no-audit --no-fund --fetch-retries=1` prüfte `npm run test:prod` die gleichursprünglichen REST-Testantworten und den fehlenden aktiven Service Worker. |
| Browserregression, erster Lauf | `npm run test:e2e -- --workers=3` im selben Container gestartet. Drei dokumentierte Fälle bestanden, drei Fälle meldeten Fehler, anschließend verlor der Docker-Dienst die Verbindung (`unexpected EOF`). Lokale Chromium- und Edge-Ersatzläufe brachen bereits beim Browserstart ab (`SIGTRAP` bzw. `SIGABRT`). Der vollständige Wiederholungslauf steht im nachfolgenden Prüfprotokoll. |
| Ergänzende Browser-Sichtprüfung | `npm run dev -- --host 127.0.0.1 --port 5173 --strictPort` in `apps/web`. In Yab die Übersicht, Emils Profil und den widersprüchlichen Schulregisterbeleg geöffnet, Fokuswechsel zum Stammbaum mit sichtbarer Adoptionslinie und Listenansicht geprüft. Systemdarstellung dunkel, Graph in Hell und abschließend Rückkehr zu System. Screenshots von Belegdialog und Graph visuell geprüft. Diese Stichprobe deckt die vollständige Geräte- und axe-Matrix nicht ab. |
| Bestand und Patch | `git diff --check` und Vergleich mit `HEAD` bestanden. Legacy-YAML und eingefrorene TypeScript-Typen bleiben bytegleich. Keine Frontend-Ansicht und kein MSW-Handler mussten für den neuen Vertrag umgebaut werden. |

Die Vertragsproben ersetzen keine produktiven Fachoperationen. Etappe 4 benötigt insbesondere die echte Projekt-/Revisionsprüfung, die Ausführung der SQLite-Transaktionen, Fehlerabbildung, Kalenderarithmetik und Dateiveröffentlichung.

### Prüfprotokoll der Browser-Nachprüfung für Etappe 3.3

Docker Engine 29.0.1 war wieder erreichbar und meldete 8 CPUs sowie rund 6 GiB RAM. Der vollständige Lauf nutzte das lokal vorhandene Image `mcr.microsoft.com/playwright:v1.66.1-noble` für Linux arm64 mit Playwright 1.66.1, Chromium Headless Shell 161.0.8219.4, Node 26.15.1 und npm 11.21.3. Das Repository war schreibgeschützt eingebunden. Die Installation und der Mock-Build liefen in einer frischen Kopie im Container. Der Container erhielt 3 CPUs, 3 GiB RAM und 512 MiB Shared Memory.

```sh
npm ci --no-audit --no-fund --fetch-retries=1
npm run test:e2e -- --workers=1 --retries=0 --reporter=line,json
```

| Playwright-Projekt | Viewport | Ergebnis |
| --- | --- | --- |
| `desktop-1440` | 1440 × 900 | 18 von 18 bestanden |
| `desktop-1280` | 1280 × 800 | 18 von 18 bestanden |
| `schmal-390` | 390 × 844 mit Touch-Simulation | 18 von 18 bestanden |
| Gesamt | Hell, Dunkel und Systemdarstellung mit den vorhandenen axe-core-Prüfungen | **54 von 54 bestanden** in 2 Min. 48 Sek. Kein ausgelassener, wiederholter oder fehlgeschlagener Test. |

Die drei zuvor fehlgeschlagenen Fälle bei 1440 × 900 bestanden im ersten Versuch. Das waren die Personen- und Projektverwaltung in Hell, die Zuordnung gemeinsamer Vorfahren in Hell und der größere Familiengraph mit begrenzter Tiefe. Testfälle, Playwright-Konfiguration, Abhängigkeiten und ausgeführter Mock-Frontendcode entsprachen dem Stand vor Etappe 3.3. Der vollständige Wiederholungslauf ergab keinen Hinweis auf eine Regression aus Etappe 3.3. Die freigegebenen Architekturentscheidungen bleiben gültig.

Der Lauf erzeugte 234 Screenshots. Das helle Desktop-Personenprofil und der dunkle mobile Stammbaum wurden stichprobenartig visuell geprüft. Die Artefakte liegen im lokal von Git ignorierten Playwright-Verzeichnis. [JSON-Bericht](../apps/web/playwright-report/stage33-acceptance/report.json) · [Konsolenprotokoll](../apps/web/playwright-report/stage33-acceptance/playwright.log) · [Personenprofil](../apps/web/playwright-report/stage33-acceptance/test-results/ui-audit-Arbeitsansichten-im-Systemtheme-·-light-desktop-1440/personenprofil.png) · [Mobiler Stammbaum](../apps/web/playwright-report/stage33-acceptance/test-results/ui-audit-Arbeitsansichten-im-Systemtheme-·-dark-schmal-390/stammbaum.png)

Der Browser-Volltest ist abgeschlossen. Der Nutzer hat Etappe 3.3 einschließlich Architekturentscheidungen und Browser-Nachprüfung für abgeschlossen erklärt und Etappe 3.4 freigegeben.

## 29. Dezember 2026 · Etappe 3.4 · GEDCOM-Kompatibilitätskonzept

- Das [Konzept](gedcom-compatibility.md) legt als Ziele 5.5.1 mit Errata, 7.0 nach Referenzrevision 7.0.18 und GEDZIP 7.0 fest. [Mapping](gedcom/mapping.md), [fachliche Transformationen](gedcom/semantics.md), [Import-/Exportarchitektur](gedcom/architecture.md) und [Quellen](gedcom/references.md) basieren auf dem Ist-Stand der Goose-Migration, den SQL-Projektionen und dem freigegebenen REST-Vertrag.
- Kompatibler Export projiziert bevorzugte Werte und legitime zusätzliche Namensformen. Alternativen und unvollständig übertragbare Befundgruppen erscheinen im Bericht. Die vorgeschlagene Forschungsoption beschreibt Alternativen explizit. Im Import bleiben Rohstrukturen und Herkunft projektgebunden. GEDZIP ist ein nachgelagerter Freigabepunkt für Medien, die native Sicherung enthält SQLite und Medienbestand.
- [ADR 0010](decisions/0010-gedcom-projektion.md) und [ADR 0011](decisions/0011-gedcom-import-und-medien.md) liegen zur Freigabe vor. Originalbestand und Dateijournal, strukturierte Datumsgrenzen, Datenschutz- und REST-Funktionen brauchen spätere ausdrückliche Freigabe. Etappe 3.4 enthält keine produktiven Änderungen an Modell, Schema, Vertrag oder Oberfläche.

| Prüfung | Ergebnis |
| --- | --- |
| `node tests/gedcom/independent_validator.cjs /tmp/radix-gedcom-validation` | @domorium/validator 2.4.0 ohne Diagnosen für 12 von 12 geprüften Standarddateien. Fehlende XREFs, Ebenen- und Datumsfehler erkannt. Doppelte XREFs, legacy Zeichensatzdeklaration und 7er CONC nicht lückenlos erkannt. |
| `python3 tests/gedcom/check_fixtures.py`, `python3 tests/gedcom/binary_fixtures.py` | 30 Testtexte inkl. Binärkodierungen, 8 reproduzierbare Artefakte, GEDZIP und Kalenderrechenprobe geprüft. Lokale Projektion aus zwei Geburtsblöcken über die echte SQLite-Migration und Prüfung der Befundgruppenzuordnung bestanden. |
| `GOCACHE=/tmp/radix-go-build go test -count=1 -v tests/gedcom/stream_test.go` | Zwei isolierte Go-Proben für 50.000 Personenmarker und Abbruch bei überlanger Zeile bestanden. |
| `CGO_ENABLED=0 GOMODCACHE=/tmp/radix-go-mod GOCACHE=/tmp/radix-go-build go test -count=1 -v ./...` und `go vet ./...` mit denselben Variablen in `apps/api`, `/tmp/radix-sqlc-1.32/sqlc compile` | SQLite-, REST- und SQL-Prüfungen bestanden. |
| `npm run lint`, `npm run typecheck`, `npm run api:check`, `npm run test`, `npm run build` in `apps/web` | Bestanden, 27 von 27 Vitest-Tests. Bekannter Vite-Hinweis bleibt. Die bereits freigegebene Browser-Matrix wurde für die Dokumentationsetappe nicht erneut ausgeführt. |

[Prüfgrenzen und Roundtrip-Abnahme](gedcom/verification.md) · [Fiktive Testdateien und erwartete Ergebnisse](../tests/fixtures/gedcom/README.md). Etappe 3.4 ist abgeschlossen und grundsätzlich freigegeben.

## 29. Dezember 2026 · Etappe 3.5 · Architekturprüfung und Freigabevorbereitung

- Unabhängiger Architektur- und Qualitätsaudit über Domänenmodell, SQLite-Schema (31 STRICT-Tabellen), SQL-Abfragen, REST-Vertrag 1.0.0 (120 Operationen auf 64 Pfaden), GEDCOM-Strategie, Sicherheit, Datenschutz, Betrieb/Backup, Frontend-Prototyp und Werkzeugkette auf `feat/data-model` (Ausgangscommit `ca05cf0`).
- **Abschlussempfehlung: `CONDITIONAL GO`** für Etappe 4. Die Grundarchitektur (Domänenmodell, SQLite-Integrität, Local-first-Stack, GEDCOM-Konzept) ist tragfähig; fünf konkrete, nachgewiesene Ebenenbrüche bzw. offene Punkte müssen vor Start bzw. im jeweiligen Etappe-4-Teilabschnitt ausdrücklich freigegeben werden:
  1. `Assertion.supersedesId` ohne DB-Spalte (R-01) und fehlender Index `audit_log(operation_id)` für `POST /trees` (R-05) sowie ungenutzter Autoindex `sqlite_autoindex_questions_2` (17,66 MiB bei 50k, R-08).
  2. Rollen- und Inhaltswiderspruch zwischen `TreeOverview.recentActivity` (`viewer`) und `GET /trees/{treeId}/activity` (`owner`, R-02).
  3. Lokaler Loopback-Sitzungs-Bootstrap (`radix_session` via Einmal-Launch-Token + Host-/Origin-Middleware), konkretisiert in [ADR 0012](decisions/0012-sicherheit-und-lokale-sitzung.md) (R-06).
  4. Permanente Unlöschbarkeit aktiver Merge-Ziele + fehlendes `person_redirect` in `ObjectKind` (R-03), `focus_person_id`-Löschverhalten (R-09), `portraitMediaId`-Projektion (R-04) und Tippfehler `listPlaceHierarchys` (R-15).
  5. Freigabe des gestaffelten Etappe-4-MVP-Schnitts (72 priorisierte Kernoperationen zuerst) sowie Pinning von `sqlc 1.32.0` (R-10).
- Die sechs offenen GEDCOM-Architekturentscheidungen (Importoriginale, Aufträge, Dateijournal, Datumsgrenzen, Datenschutzfelder, additive REST-Endpunkte & UI) wurden konkretisiert ([gedcom-decisions.md](audit/gedcom-decisions.md)); nur das Dateijournal empfiehlt sich bereits ab Etappe 4.8 für Medien, der Rest bleibt sauber in Etappe 6.
- Es wurden keine produktiven Schema-, API- oder Anwendungscode-Änderungen vorgenommen; alle isolierten DB-Messproben liefen außerhalb des Repositories über `go test -overlay`.

| Prüfung | Ergebnis |
| --- | --- |
| `go mod verify`, `go generate ./internal/httpapi` + `cmp`, `CGO_ENABLED=0 go vet ./...`, `CGO_ENABLED=0 go test -count=1 -v ./...` in `apps/api` (Go 1.26.1, SQLite 3.54.1, `GOMODCACHE=/tmp/radix-go-mod`) | **Bestanden.** Byte-identische Codegen; alle SQLite-Integritäts-, Migrations-, WAL-, Merge-, Zyklus-, FTS5- und 42 OpenAPI-Vertragstests grün. |
| `/tmp/radix-sqlc-1.32/sqlc compile && sqlc generate` (`sqlc 1.32.0`) | **Bestanden** (17 Abfragen; `traversal.sql` handgeschrieben). |
| Isolierte Audit-Proben (`dbstat` bei 5k/50k Personen; `ON UPDATE CASCADE`-Triggerprüfung) | **Bestanden.** 50k = 461,55 MiB (nach `VACUUM` 423,09 MiB), 75,7 % Indizes (349,53 MiB). `ON UPDATE CASCADE` feuert `preferred_ancestry_update` (kein Zyklus-Bypass); drei geringe CHECK-Feinlücken (`start_era=''`, Whitespace-`place_text`, `place_parts='[]'`) nachgewiesen. |
| `python3 tests/gedcom/binary_fixtures.py`, `check_fixtures.py`, `node tests/gedcom/independent_validator.cjs /tmp/radix-gedcom-validation`, `go test tests/gedcom/stream_test.go` | **Bestanden.** 8 Binärartefakte, 30 Fixtures, 12/12 Standarddateien ohne Diagnosen (`@domorium/validator 2.4.0`), 50.000-Zeilen-Stream-Probe grün. |
| `npm run api:check`, `npm run lint`, `npm run typecheck`, `npm run test`, `npm run build`, `npm run build:mock` in `apps/web` (Node 24.10.0, npm 11.6.0) | **Bestanden.** **27/27** Vitest-Tests; beide Builds grün (bekannter Hinweis `use no memo` ohne Risiko). |
| Sauberes `npm ci`, `npm run test:prod` und `npm run test:e2e -- --workers=1 --retries=0` im Docker-Container `mcr.microsoft.com/playwright:v1.66.1-noble` (Node 26.15.1, npm 11.21.3) | **Bestanden.** 401 Pakete sauber installiert, **1/1** Produktions-Smoke-Test, **54/54** Mock-Browsertests in 3,2 min (0 Retries, 0 Fehler, Hell/Dunkel/System + `axe-core`). |
| Online-CVE-Prüfung (`govulncheck`, `npm audit`) | **Offen** (Offline-Sandbox ohne Registry-Zugang; in Etappe 4.1 / CI nachzuholen). |

[Architekturprüfbericht & Abschlussbericht Etappe 3](audit/architecture-review.md) · [Traceability, Schema & REST](audit/traceability-and-contracts.md) · [Sicherheit & Betrieb](audit/security-and-operations.md) · [GEDCOM-Entscheidungen](audit/gedcom-decisions.md) · [MVP, Etappe 4/5 & Tests](audit/roadmap-and-testing.md) · [Technisches Prüfprotokoll](audit/verification-report.md). Etappe 3.5 wurde abgenommen (`CONDITIONAL GO`).

## 29. Dezember 2026 · Etappe 4.0 · Architekturkorrekturen und Vorbereitung der Backend-Implementierung

- Umsetzung aller sieben freigegebenen Korrekturpunkte aus dem Architekturaudit (`F-01` bis `F-07`) ohne Beginn des produktiven HTTP-Servers (Etappe 4.1 bleibt explizit offen):
  - **F-01 (`assertions.supersedes_id`):** Additive Folgemigration `apps/api/internal/database/migrations/00002_audit_refinements.sql` (ohne Änderung an `00001_initial.sql`) ergänzt `supersedes_id` mit zusammengesetztem FK `(project_id, question_id, supersedes_id)`, CHECK gegen Selbstreferenz, Zyklustriggern (`assertions_supersedes_no_cycle_insert/update`) und partiellem Index `assertions_by_supersedes`.
  - **F-02 (`ProjectActivity` vs. `AuditEntry`):** Trennung der redigierten Viewer-Übersichtsaktivität (`ProjectActivity` in `TreeOverview.recentActivity`) von der vollständigen Owner-Audit-Ansicht (`AuditEntry` inkl. `actorUserId` und `reason` in `GET /trees/{treeId}/activity`).
  - **F-03 ([ADR 0012](decisions/0012-sicherheit-und-lokale-sitzung.md)):** Lokaler Loopback-Sitzungs-Bootstrap (Einmal-Launch-Token, `HttpOnly; SameSite=Strict`-Cookie, `Host`-Allowlist, `Origin`/`Sec-Fetch-Site`) konsolidiert und als freigegeben markiert; Umsetzung & Sicherheitstests folgen in Etappe 4.1.
  - **F-04 (Indizes & Idempotenz):** Installationsweiter partieller `UNIQUE`-Index `audit_by_operation_id` auf `audit_log(operation_id)` plus verschärfter `audit_no_replace`-Trigger und `FindAuditByOperationId`; Entfernung des nachweislich unreferenzierten `UNIQUE(project_id, id)` auf `questions` senkt die 50k-Datenbankdatei real von **461,55 MiB** auf **443,89 MiB** (−17,66 MiB / −3,8 %; nach `VACUUM` 407,59 MiB) bei vollständig erhaltenen Index-Abfrageplänen.
  - **F-05 (Löschregeln):** `DELETE /persons/{personId}` darf `projects.focus_person_id` atomar auf `NULL` setzen; aktive Merge-Ziele bleiben für das MVP direkt löschgeschützt; `ObjectKind` ergänzt `person_redirect` für konsistente `409 delete_blocked`-Antworten; vollständige Projektlöschung entfernt Weiterleitungen weiterhin kaskadierend.
  - **F-06 (Personenporträts):** Deterministische MVP-Projektion (`ResolvePersonPortrait`: erstes verfügbares, autorisiertes Bildmedium der Person nach Medien-UUID aufsteigend); manuelle Porträtauswahl als spätere Erweiterung dokumentiert.
  - **F-07 (OpenAPI & Codegen):** `listPlaceHierarchys` → `listPlaceHierarchies`, Ergänzung von `CacheControlNoStore`, `Allow` und `Problem405` (`method_not_allowed`); Go- (`contract.gen.go`) und TypeScript-Schnittstellen (`apps/web/src/api/contract/schema.d.ts`) reproduzierbar neu generiert; Legacy-Vertrag `0.4.1` und `apps/web/src/api/schema.d.ts` blieben unverändert.
- **Audit-Konsistenz & Werkzeugkette:** Alle 120 OpenAPI-Operationen wurden maschinell gegen genau einen Implementierungsabschnitt summengeprüft (**88 MVP + 4 Optional = 92** in 4.3–4.8 + 4.10, **24 MVP+** in 4.6b/4.7b/4.9, **4 Etappe 8** = **120**); `sqlc v1.32.0` wurde über `apps/api/scripts/sqlc.sh` reproduzierbar im Repository gepinnt; `npm audit` und `govulncheck` wurden nachgeholt.

| Prüfung | Ergebnis |
| --- | --- |
| `./scripts/sqlc.sh version && ./scripts/sqlc.sh compile && ./scripts/sqlc.sh generate` in `apps/api` (`sqlc v1.32.0`) | **Bestanden.** 19 benannte SQL-Abfragen kompiliert & generiert (`SupersedesID sql.NullString`, `ResolvePersonPortrait`, `FindAuditByOperationId`). |
| `go mod verify`, `go generate ./internal/httpapi` + `cmp`, `CGO_ENABLED=0 go vet ./...`, `CGO_ENABLED=0 go test -count=1 -v ./...` in `apps/api` (Go 1.26.1, SQLite 3.54.1) | **Bestanden.** Byte-identische Go-Codegen; alle Migrations-, Integritäts- (`integrity_check`/`foreign_key_check`), Regressions- (`TestStage40AuditRefinements`, `TestStage40ContractRefinements`) und **47/47** OpenAPI-Workflow-Tests grün. |
| `RADIX_SCHEMA_BENCH=1 CGO_ENABLED=0 go test -count=1 -v ./internal/database -run TestQueryPlansAndSyntheticScale` & isolierte `dbstat`-Overlay-Probe (50.000 Personen, Schema v2) | **Bestanden.** 443,89 MiB (465.453.056 B, −17,66 MiB ggü. v1; nach `VACUUM` 407,59 MiB); alle 21 Abfragen indiziert (`ResolvePersonPortrait` 65 µs, `FindAuditByOperationId` 29 µs, `ListPersonTimeline` 364 µs). |
| `python3 tests/gedcom/binary_fixtures.py`, `check_fixtures.py`, `node tests/gedcom/independent_validator.cjs /tmp/radix-gedcom-validation`, `CGO_ENABLED=0 go test -count=1 -v tests/gedcom/stream_test.go` | **Bestanden.** 8 Binärartefakte, 30 Text-Fixtures, 12/12 Standarddateien ohne Diagnosen, 50k-Stream-Probe grün. |
| `npm run api:generate`, `npm run api:check`, `npm run lint`, `npm run typecheck`, `npm run test`, `npm run build`, `npm run build:mock` in `apps/web` | **Bestanden.** **28/28** Vitest-Tests, 0 Lint-/Typecheck-Fehler, beide Builds grün, Legacy `0.4.1` unverändert. |
| `cd apps/web && npm audit --audit-level=low`; `cd apps/api && CGO_ENABLED=0 go run golang.org/x/vuln/cmd/govulncheck@latest ./...` | **`npm audit`: 0 Schwachstellen.** **`govulncheck`: 0** betroffene Drittanbieter-Module, aber **9 Standardbibliothek-CVEs** in der lokalen Host-Go-Toolchain `go1.26.1` (behoben in `go1.26.4`–`go1.26.12`; empfohlenes Patch-Update vor Release, R-14). |
| Docker-Verfügbarkeit vor & nach Containerlauf + `mcr.microsoft.com/playwright:v1.66.1-noble` (`npm ci`, `npm run test:prod`, `npm run test:e2e -- --workers=1 --retries=0`) | **Bestanden.** Docker vor- und nachher stabil (`29.0.1`), 401 Pakete sauber installiert (15 s), **1/1** Produktions-Smoke-Test (9,9 s), **54/54** Mock-Browsertests (3,7 min, 0 Retries, 0 Fehler). |

**Verbleibende offene Punkte:** Produktive Implementierung von ADR 0012 in Etappe 4.1 (R-06), Update der lokalen Host-Go-Toolchain auf `go1.26.12+` vor Release (R-14), Dateijournal in Etappe 4.8 (R-11) sowie GEDCOM-Erweiterungen in Etappe 6. [Aktualisierter Prüfbericht](audit/architecture-review.md) · [Prüfprotokoll](audit/verification-report.md). Etappe 4.0 ist abgeschlossen (**GO für Etappe 4.1**) und wartet auf ausdrückliche Freigabe.

## 30. Dezember 2026 · Etappe 4.1 · Lokaler Go-Server

- `cmd/radix` startet den Loopback-HTTP-Server mit privatem Anwendungsdatenverzeichnis, Betriebssystem-Sperre pro Datenverzeichnis, verständlichen Portfehlern und geordnetem Signal-Shutdown.
- Chi bindet die generierten REST-1.0.0-Routen. Die middleware-geprüften, ausstehenden Fachoperationen melden RFC 9457 mit `503 temporarily_unavailable`. Der lokale Akteur steht nach erfolgreicher Authentifizierung im Request-Kontext.
- ADR 0012 ist für den HTTP-Lokalbetrieb umgesetzt. Der Launcher erzeugt kurzlebige Einmal-Links. Die Sitzung verwendet ein `HttpOnly; SameSite=Strict`-Cookie. Exakter Host, Origin und Fetch-Metadata werden geprüft. Die HTTP-Diagnosen verzichten auf Pfade, Querys, Cookies und Nutzlasten.
- `npm --prefix apps/web run build:radix` erstellt den CGO-freien Release-Build mit Go 1.26.12 und bettet die Vite-Ausgabe ein. Die React-Oberfläche zeigt verständliche Zustände bei fehlender Sitzung und ausstehenden Fachoperationen. Der separate Mock-Start ist in der README beschrieben.
- `go test`, `go vet`, SQLite-Schematests, Vertragsgenerierung und `go mod verify` bestanden. Frontend-Lint und Typecheck, 28 Vitest-Tests, der Produktions-Smoke und alle 54 Mock-Browserfälle wurden erfolgreich ausgeführt. Alle drei Sicherheitstests am Release-Binary bestanden in Chromium, der ermöglichte auch die Sichtprüfung bei 1440 × 900, 1280 × 800 und 390 × 844. Yab bestätigte die lokale Sitzung zusätzlich. Der fehlgeschlagene OS-Browseraufruf wurde im Pseudoterminal über den manuellen Einmal-Link aufgefangen. Für Playwright war auf diesem Host eine isolierte Chromium-Prozesskonfiguration erforderlich.
- Der erneute `govulncheck` meldete mit Go 1.26.12 im Quellcode, in der Go-Testsuite und im eingebetteten macOS-Release-Binary keine Befunde. Die Cross-Builds für Windows amd64 und Linux amd64 bestanden. [Befehle, Browserbefunde und Dateiliste](audit/verification-report.md#etappe-41--laufzeit-und-sicherheit)

Etappe 4.2 benötigt die SQLite-Pools mit Startprüfungen, eingebettete Goose-Migrationen, Schreib- und Lesetransaktionsgrenzen sowie Revision, Replay und Audit. Die Auflösung des lokalen Akteurs beginnt auf dieser Persistenzgrundlage. Die erste produktive Projekt-API folgt in Etappe 4.3.

## 30. Dezember 2026 · Etappe 4.2 · SQLite und Transaktionen

- Radix öffnet die feste Datei `genealogy.db` unter der Einzelinstanz-Sperre. Der Readiness-Endpunkt wird erst nach eingebetteter Goose-Migration und Prüfung der Datenbank erreichbar. Das Backend nutzt einen IMMEDIATE-Writer und vier Read-only-Reader mit WAL, FULL-Synchronisation, Fremdschlüsseln je Verbindung, 5000 ms Busy-Timeout und einem automatischen Checkpoint nach 1000 WAL-Seiten.
- Migration 00002 verwendet den geprüften SQL-Tabellenumbau. Ein Fehler im Goose-Versionseintrag rollt Umbau und Schemaänderungen gemeinsam zurück. Die produktiven Pools übernehmen ihre PRAGMAs pro physischer Verbindung. [SQLite-Betrieb](sqlite-operation.md#umsetzung-in-etappe-42)
- Der Transaktionskern prüft Rolle, Replay und Vorrevision in dieser Reihenfolge. Eine Mutation und ihr Audit committen mit genau einer Revisionsanhebung. Die Anlage erhält Revision 1 und Erst-Owner gemeinsam. Bestätigte Projektlöschung entfernt auch ihren Replay-Bestand. Cursor binden Route, Akteur, Projekt, Filter und Sortierung und tragen die gelesene Projekt-Revision. [REST-Persistenz](rest-api-persistence.md#transaktionskern-in-etappe-42)
- Go-Tests und Race Detector, Go-Vet, Schema- und Integritätstests, Abfragepläne bis 50.000 Personen, reproduzierte sqlc- und OpenAPI-Ausgaben, GEDCOM-Fixtures, Frontend-Lint und Typecheck sowie 28 Vitest-Tests bestanden. Der CGO-freie Build bestand alle drei Release-Browserprüfungen. Auch der Produktions-Smoke-Test und alle 54 Mock-Browserfälle bestanden. Docker blieb beim Vorher-/Nachher-Check unerreichbar. Der Prüfhost nutzte isolierte Chromium-Prozesse. [Befehle, Grenzen und Dateiliste](audit/verification-report.md#etappe-42--sqlite-und-transaktionen)

**GO für die Abnahme von 4.2.** Etappe 4.3 bindet die lokale Sitzung an die gespeicherte Identität und schaltet die Projekt-API mit transaktionaler Rollenprüfung und End-to-End-Abnahme frei. Die SQLite-Vorab-Sicherung bleibt ein Freigabepunkt des ersten produktiven Releases.

## 31. Dezember 2026 · Etappe 4.3 · Produktive Projektverwaltung

- Goose-Migration 00003 markiert den lokalen Akteur in `users`. Das Programm provisioniert dessen UUIDv7 unter der Prozesssperre und verwendet sie bei späteren Starts erneut. Die lokale Sitzung überträgt die serverseitig bestimmte ID an die HTTP-Handler.
- Die fünf generierten Chi-Operationen `listTrees`, `createTree`, `getTree`, `updateTree` und `deleteTree` arbeiten mit SQLite. Die Liste paginiert über aktuelle Mitgliedschaften. Die Übersicht liest reale Zähler und redigierte Aktivitäten in einem Snapshot. Projekteinstellungen verwenden vollständigen `PUT`. `DELETE` berücksichtigt Rollen, Revision, Kaskaden und Dateiverweise.
- Die Quittung einer Anlage wird nach Neustart für denselben lokalen Akteur wiederholt. Ein fehlgeschlagenes Audit rollt die Projektänderung zurück. Revisionskonflikte, parallele Wiederholung, Projektisolation, Referenzprüfung und Medienblocker wurden am produktiven Router getestet.
- Go, Vet und Race Detector, SQL- und OpenAPI-Codegenerierung, Integritätsprüfungen, GEDCOM-Fixtures, Quellen- und Binary-Schwachstellenscan sowie Frontend-Build bestanden. Der vollständige Ablauf wurde zusätzlich am CGO-freien Release-Binary ausgeführt. 28 Vitest-Tests, drei Release-Browserprüfungen, ein Produktions-Smoke und 54 Mock-Browserfälle waren erfolgreich.
- Die eingebettete Oberfläche weist bei einer REST-1.0.0-Projektliste auf die getrennte Projekt-API hin. Der Legacy-Mock-Modus bleibt der Weg für alle regulären Oberflächen-Workflows. [Prüfprotokoll, Einschränkungen und Dateien](audit/verification-report.md#etappe-43--projekt-api-und-lokaler-akteur)

**GO für die Abnahme von 4.3.** Etappe 4.4 baut auf den vorhandenen Projektrollen, Transaktionen und HTTP-Konventionen die Personen-, Namens- und Aussageoperationen auf.

## 31. Dezember 2026 · Etappe 4.4 · Personen, Namen und genealogische Aussagen

Die lokale API stellt die sechs Personenoperationen und die zehn Operationen für Fragen, Aussagen und Präferenzen bereit. HTTP-Kommandos verwenden die projektgebundene Rolle, Revision, Operation-Id und Auditquittung des vorhandenen Transaktionskerns. Schema 4 ergänzt den dauerhaften Auswertungsschutz. Die Namens-, Lebensdaten-, Porträt- und Profilprojektionen lesen SQLite-Snapshots. Varianten, Befundgruppen und Belege bleiben beim Auswahlwechsel miteinander verknüpft.

Die Personenliste nutzt nach UUID ein Seitenlimit vor der Projektion. Die Messung an 100, 5.000 und 50.000 Personen dokumentiert unterschiedliche Abfragekosten für UUID-, Namens- und Filterpfade. Die neue Etappe benötigt keine zusätzlichen Indizes. [Abfragepläne und Messwerte](sqlite-verification.md#produktive-personenabfragen-in-etappe-44)

Die vollständige Go- und Race-Suite, Go-Vet, Codegeneratoren, Vertragsprüfung, GEDCOM-Fixtures, Frontend-Prüfungen und der CGO-freie Build sind im technischen Prüfprotokoll dokumentiert. Das Release wurde mit echter lokaler Sitzung zweimal gestartet, einschließlich Namenswechsel, widersprüchlicher Geburtsdaten, aufgehobener Präferenz, Replay und erlaubter sowie blockierter Löschung. Docker war vor und nach den Browserläufen nicht erreichbar. Natives Chromium führte drei Release-Tests, den Produktions-Smoke-Test und alle 54 Mock-Browsertests aus. [Technisches Prüfprotokoll](audit/verification-report.md#etappe-44--personen-und-genealogische-aussagen)

**GO für die Abnahme von 4.4.** Die UI-Workflows verbleiben beim Mock-Vertrag. Etappe 4.5 kann nach Freigabe den zentralen Präferenzbefehl um die familiären Endzustandsregeln und den DAG-Diagnosepfad ergänzen. [Operationsmatrix und Abschlussbericht](audit/stage-4.4-operations.md)

## 1. Januar 2027 · Etappe 4.5 · Familien und Abstammung

Die produktive lokale API unterstützt alle 13 MVP- und beide Komfortoperationen der Etappe. Familienbündel können Inline-Personen, Mitgliedschaften, Episoden, alternative Elternaussagen und Kontexte gemeinsam anlegen. Präferenzwechsel prüfen Mindestkontext, Dubletten, biologischen Erfassungsstand und den azyklischen Endzustand im bestehenden Writer. Die Leseprojektionen liefern Familienprofile, paginierte Unterlisten und biologische Geschwister. Schema 4 und die Vertragsversion 1.0.0 tragen die Umsetzung. [Operationsmatrix und Abschlussbericht](audit/stage-4.5-operations.md)

Bestanden sind Go-Tests und Race Detector, Go-Vet, reproduzierte Generatoren, Vertragsregression, GEDCOM-Fixtures, Frontend-Lint und Typecheck, 28 Vitest-Tests, der CGO-freie Build sowie der kompilierte Familienworkflow mit Neustart und SQLite-Prüfung. Das native Chromium führte drei Release-Tests, den Produktions-Smoke-Test und alle 54 Mock-Browserfälle aus. Docker meldete vor und nach den Läufen einen fehlenden Socket. Die Leistungsprüfung umfasst drei Größen bis 50.000 Personen mit verwandtschaftlich verbundenen synthetischen Daten. Der aktuelle Namensabfrageplan nutzt bestehende Indizes. [Prüfprotokoll](audit/verification-report.md#etappe-45--familien-und-abstammung) · [Leistungsmessungen](sqlite-verification.md#produktive-familienabfragen-in-etappe-45)

**CONDITIONAL GO für die Abnahme von Etappe 4.5.** Die Online-Schwachstellenprüfung ist nach fehlgeschlagenem DNS-Abruf offen. Der lokale offizielle Snapshot vom 16. Dezember 2026 ergab keine Befunde. Etappe 4.6 folgt nach ausdrücklicher Freigabe.

### 2. Januar 2027 · Online-Nachprüfung zu Etappe 4.5

**GO für Etappe 4.5.** Die offizielle Go-Schwachstellendatenbank wurde am Prüftag per HTTPS frisch abgerufen. Der offizielle Index meldete als letzten Datenbankstand den 16. Dezember 2026, 21:59:06 UTC. `govulncheck` 1.11.0 prüfte Quellcode einschließlich Tests mit und ohne Release-Tag und das CGO-freie Release-Binary. Alle drei Prüfungen endeten mit Exitcode 0 und ohne Befund. Damit ist die Bedingung aus der Prüfung vom 1. Januar erfüllt. [Befehle und Prüfsummen](audit/verification-report.md#online-nachprüfung-der-go-schwachstellen)

## 2. Januar 2027 · Etappe 4.6 · Ereignisse, historische Daten und Orte

Radix liefert 17 neue produktive Operationen für Ereignisse, Personenzeitleisten, Orte und historische Namensformen. Die 16 Pflichtoperationen und die optionale Ortsnamen-Detailroute nutzen die vorhandene lokale Sitzung und den Transaktionskern. Ereignisanker, Vorkommen, bevorzugte Datums- und Ortswerte, alternative Aussagen, Belege und Befundgruppen bleiben getrennt. Personen- und Familienprojektionen lesen bevorzugte Angaben aus demselben Bestand. [Operationsmatrix und Abschlussbericht](audit/stage-4.6-operations.md)

Die historische Datums-Engine validiert Kalender, Teilpräzision und Grenzen, erhält den Originalwortlaut und setzt regenerierbare Tageswerte. Die Go-Migration 5 projiziert bereits vorhandene interpretierbare Daten. Die hebräischen Monate und die historisch begrenzte republikanische Konkordanz lösen die Monatskonvention des Architekturaudits ein. [Kalender-Referenzen und Grenzen](historical-dates.md)

Go-Suite, Race Detector, Go-Vet, Codegeneratoren, Vertragsprüfung, GEDCOM-Fixtures, Frontend-Lint und Typecheck, 28 Vitest-Tests sowie CGO-freier Release-Build bestanden. Der Ereignisworkflow erreichte Revision 11 und bestätigte nach Neustart Persistenz, identischen Replay und SQLite-Integrität. Natives Chromium führte wegen des fehlenden Docker-Sockets drei Release-Fälle, den Produktions-Smoke-Test und alle 54 Mock-Browserfälle aus. Die Sicherheitsanalyse verwendete am Prüftag frisch abgerufene Daten von `vuln.go.dev` und meldete in allen drei Läufen keine Befunde. [Prüfbefehle und Ergebnisse](audit/verification-report.md#etappe-46--ereignisse-historische-daten-und-orte)

Die vollständige Messreihe nutzte 100, 5.000 und 50.000 synthetische Personen. Im größten Bestand benötigten die allgemeine Ereignisseite rund 215 ms und die Personenzeitleiste rund 0,58 ms. [Datensatzgrößen und SQL-Pläne](sqlite-verification.md#produktive-ereignis-und-ortsabfragen-in-etappe-46)

**GO für die Abnahme von Etappe 4.6.** Die kompilierten lokalen API-Workflows und der Mock-Prototyp sind geprüft. Die weitere Etappe wartet auf Freigabe.

## 2. Januar 2027 · Etappe 4.7 · Quellen, Fundstellen, Transkriptionen und Belege

Die lokale REST-API unterstützt 22 neue MVP-Operationen sowie die Transkriptions-Detailroute. Aussagen können ihre Initialbelege gemeinsam mit vorhandenen oder neuen Fundstellen anlegen. Mehrfachzuordnungen, widersprüchliche Bewertungen, getrennte Aussagen und ausdrückliche Präferenzen wurden am produktiven SQLite-Router geprüft. Der dauerhafte Auswertungsschutz aus Schema 4 bleibt beim Lösen eines Belegs erhalten. Bestehende Befundgruppen schützen ihre Mitgliedschaften. Profil, Zeitleiste und Familienprojektionen liefern die vorhandene Befundherkunft und konsistente Belegzahlen. [Operationsmatrix und Abschlussbericht](audit/stage-4.7-operations.md)

Schema 6 ergänzt zwei Indizes für UUID-Seiten nach Quelle und nach Fundstelle. Die Messreihen mit und ohne SQLite-Statistiken liefen mit 100, 5.000 und 50.000 synthetischen Personen. Bei 50.000 Personen enthielt der Bestand 100.000 Fundstellen und 200.000 Belege. Ohne Statistiken lagen die SQL-Seiten einer großen Quelle und einer stark verknüpften Fundstelle bei 23 und 86 µs. [Abfragepläne und Datensatzgrößen](sqlite-verification.md#produktive-quellenabfragen-in-etappe-47)

Go-Suite, Race Detector, Go-Vet, Integritätsprüfungen, reproduzierte Generatoren, OpenAPI- und GEDCOM-Prüfungen, Lint, Typecheck, 28 Vitest-Tests und CGO-freier Build bestanden. Der Release-Workflow erreichte Revision 18 mit zwei widersprüchlichen Datierungen, fünf Belegen, Präferenzwechsel, Neustart und identischem Replay. Natives Chromium führte drei Release-Tests, den Produktions-Smoke-Test und alle 54 Mock-Browserfälle aus. Docker meldete vor und nach dem Lauf einen fehlenden Daemon-Socket. Die frisch abgerufene offizielle Go-Schwachstellendatenbank lieferte in allen drei Scans keine Befunde. [Befehle, Prüfergebnisse und Sicherheitsnachweis](audit/verification-report.md#etappe-47--quellen-fundstellen-transkriptionen-belege-und-zitatkontext)

**GO für die Abnahme von Etappe 4.7.** Die Ausbaustufen für Archiv-, Aufbewahrungs- und Befundgruppenverwaltung sowie Etappe 4.8 warten auf ausdrückliche Freigabe.

## 2. Januar 2027 · Etappe 4.8.1 · Storage-Architektur und Medienkonzept

Etappe 4.7 ist ausdrücklich freigegeben. Etappe 4.8 wurde aufgrund erweiterter Medien- und Objektspeicheranforderungen in die Unteretappen **4.8.1 bis 4.8.5** aufgeteilt. Etappe 4.8.1 erarbeitet ausschließlich Architektur, Konzepte, ADRs, Schema-/API-Abgleich und isolierte Machbarkeitsproben ohne produktive Code-, Schema- oder Vertragsänderungen.

- **Storage-Architektur und Betriebsarten ([storage-architecture.md](storage-architecture.md), [ADR 0013](decisions/0013-storage-abstraktion-und-objektspeicher.md)):** Ein einziger Fach- und REST-Kern bedient drei Betriebsarten (Desktop lokal mit `os.OpenRoot` ohne Docker/Internet; Self-Hosted mit optionalem SeaweedFS `weed mini` unter Apache-2.0; Cloud mit externem S3-kompatiblem Object Storage) über eine minimale Go-Schnittstelle `BlobStore` (`Put`, `Stat`, `Open`, `OpenRange`, `Delete`, `ListPrefix`, `Close`) und unveränderliche, serverseitig erzeugte Schlüssel (`media/<project-id>/<media-id>`). AWS SDK for Go v2 (`service/s3`, `BaseEndpoint`, `UsePathStyle`, `RequestChecksumCalculationWhenRequired`) ist der empfohlene S3-Client ab 4.8.4; Garage (`v2.6`, AGPLv3) bleibt als kompatible Alternative nutzbar (ohne `If-None-Match`-Zwang).
- **Konsistenz und Dateijournal ([ADR 0014](decisions/0014-medienkonsistenz-und-dateijournal.md)):** Zwei-Stufen-Freigabe ohne lange SQLite-Schreiblocks (lokaler Temp-Spool mit Validierung & SHA-256 → kurze Journal-Reservierung → `BlobStore.Put` → finale `WithProjectWrite`-Transaktion mit Revisionsprüfung, `media='available'`, Audit & `Operation-Id`-Replay). Überarbeitetes `file_journal` deckt Upload, Einzel- und Projektlöschung (`delete_prefix`), Crash-Recovery („Goldene Recovery-Regel“), Netzwerk-Timeouts und Backup-Delete-Leases einheitlich für Local FS und S3 ab.
- **Medien-, Sicherheits- und Backupkonzept ([media-concept.md](media-concept.md), [media-security-and-privacy.md](media-security-and-privacy.md), [media-backup-and-migration.md](media-backup-and-migration.md)):** Überprüfung der 9 genealogischen Medienabläufe unter strikter Beibehaltung der Trennung Quelle/Fundstelle/Transkription/Aussage/Beleg; klare Empfehlung gegen physische Blob-Deduplikation (1:1-Objekt je `media.id` + optionaler projektinterner SHA-256-Duplikathinweis) und **für** API-Streaming statt Presigned URLs; konkrete Codebasis-Befunde zu `local.go` (`worker-src 'none'` für PDF.js) und `app.go` (`ReadTimeout`/`WriteTimeout` für 50-MiB-Streams); providerneutrales Backup/Restore und verlustfreie Migration Lokal ↔ S3 ↔ S3 unter Erhalt aller Medien-IDs und Belege.
- **Schema-/OpenAPI-Abgleich & Roadmap ([stage-4.8.1-schema-api-alignment.md](audit/stage-4.8.1-schema-api-alignment.md), [stage-4.8-plan.md](audit/stage-4.8-plan.md), [roadmap-and-testing.md](audit/roadmap-and-testing.md)):** Etappe 4.8.2 (Forschungsnotizen) benötigt keine Schema- oder Vertragsänderung. Für Etappe 4.8.3 wurden additive Schema-Erweiterungen (`S-01` `file_journal`, `S-02` `media`-Herkunft/Format/Nachfolge, `S-03` `media_links` für `family`/`event` und PDF-Seitenbereiche) und OpenAPI-Erweiterungen (`A-01` HTTP-Range `206`/`416` + optional `HEAD`, `A-02`–`A-05`) klar zur Freigabe abgegrenzt.

| Prüfung | Ergebnis |
| --- | --- |
| Isolierte Storage-Proben (`tests/storage/probe_test.go`, `CGO_ENABLED=0` & `-race`) | **Bestanden** (0,497 s bzw. 1,634 s). Verifiziert `os.OpenRoot`, Symlink-/Traversal-Abwehr, `PutIfAbsent` inkl. Parallel-Race, SHA-256-/Größenvalidierung, HTTP-Range-Endpoint (`206`/`416`), unterbrochene Operationen & Journal-Recovery, S3-Path-Style-Wire-Protokoll (In-Process) sowie 25-MiB-PDF-Streaming (`78 KiB` Heap-Delta, `84 µs` pro 64-KiB-Range). |
| Live-Test AWS SDK for Go v2 + SeaweedFS-Container | **Offen (Etappe 4.8.4).** Kein Docker-Daemon und kein externer Modul-Download im Offline-Sandbox-Prüfumfeld; `apps/api/go.mod` blieb in 4.8.1 bewusst unverändert. |
| Bestehende Regressionen (`apps/api`, `sqlc`, GEDCOM, `apps/web`) | **Bestanden.** `go mod verify`, `go vet ./...`, `go test ./internal/...`, `sqlc compile`, GEDCOM-Fixtures & `@domorium/validator 2.4.0`, `npm run lint`, `typecheck`, `api:check`, **28/28** Vitest-Tests und Vite-Build grün; `apps/` und `openapi/` blieben unverändert. [Prüfprotokoll](audit/verification-report.md#etappe-481--storage-architektur-und-medienkonzept) |

**Empfehlung: CONDITIONAL GO** (Freigabe der Architektur- und Schema-/OpenAPI-Punkte vor 4.8.3; Etappe 4.8.2 Forschungsnotizen ist direkt startbereit nach Freigabe; Live-SeaweedFS-/AWS-SDK-Prüfung erfolgt planmäßig in 4.8.4). Etappe 4.8.1 stoppt hier und wartet auf ausdrückliche Freigabe.

## 2. Januar 2027 · Etappe 4.8.2 · Produktive Forschungsnotizen

Etappe 4.8.1 wurde ausdrücklich freigegeben (einschließlich ADR 0013, ADR 0014, `S-01`–`S-04` inkl. maximal einem primären Porträt pro Person und `supersedes_media_id`-Grundlage sowie `A-01`–`A-04`; `A-05` bleibt zurückgestellt; S3-Liveprüfungen bleiben Abnahmekriterium für 4.8.4). Die Freigaben sind in den ADRs und im Projektplan dokumentiert.

- **Produktive Notiz-API (5 MVP-Operationen, gesamt 81 produktive Operationen):** `listNotes`, `createNote`, `getNote`, `updateNote` und `deleteNote` laufen über den bestehenden Chi-Router und Transaktionskern auf unverändertem Schema 6 und OpenAPI 1.0.0 ([Operationsmatrix](audit/stage-4.8.2-operations.md), [Persistenzregeln](rest-api-persistence.md#forschungsnotizen-in-etappe-482)).
- **Fachregeln & Integrität:** Mehrzeilige Unicode-Plaintext-Notizen, Forschungsstatus (`open`, `in_progress`, `closed`), Erstellungs-/Änderungszeitpunkte (`legacyDate` ohne erfundene Zeitstempel erhalten), atomare Link-Ersetzung über alle acht Zieltypen (`person`, `family`, `episode`, `event`, `place`, `source`, `citation`, `assertion`), deterministisch sortierte Linkausgabe, Keyset-Pagination nach `updated_at DESC NULLS LAST, id ASC` (mit Nullklasse), normalisierte Titelpräfixsuche (`q`), Alt-ID-Auflösung beim Lesen vs. `409 person_merged` beim Schreiben, `external_identifiers`-Löschschutz und vollständiger Rollback bei Auditfehler.
- **Prüfungen:** Go-Gesamtsuite (`CGO_ENABLED=0` & `-race`), `go vet` (mit und ohne `radix_release`), `go mod verify`, `sqlc`, OpenAPI-Codegen-Check (Go `1.26.12`), GEDCOM-Fixtures, Storage-Machbarkeitsproben, Frontend (`lint`, `typecheck`, `api:check`, **28/28** Vitest, Build), CGO-freies Release-Binary (`bin/radix`, `TestNoteWorkflowAcrossProcessRestart` mit Neustart, Replay & SQLite-Integrität), Browsertests (**3/3** Release, **1/1** Produktion, **54/54** Mock) sowie `govulncheck` (Quellcode, Release-Tag, Binary: 0 Befunde) bestanden. [Prüfprotokoll](audit/verification-report.md#etappe-482--produktive-forschungsnotizen)

**GO für die Abnahme von Etappe 4.8.2.** Etappe 4.8.3 (Lokaler Dateispeicher, Medienverwaltung und Dateijournal) wartet auf ausdrückliche Freigabe.

## 2. Januar 2027 · Etappe 4.8.3 · Lokaler Dateispeicher, Medienverwaltung und Dateijournal

Etappe 4.8.2 wurde ausdrücklich freigegeben. Etappe 4.8.3 implementiert die produktive lokale Medienverwaltung auf Basis von ADR 0013, ADR 0014, Schema-Erweiterungen `S-01`–`S-04` und OpenAPI-Erweiterungen `A-01`–`A-04` (`A-05` bleibt zurückgestellt; keine neuen Go-Abhängigkeiten).

- **SQLite-Migration `00007` (Schema 7) & OpenAPI `1.1.0`:** Persistentes `file_journal` (ohne `ON DELETE CASCADE` auf `project_id`), erweiterte `media`-Metadaten (`origin`, `width`, `height`, `page_count`, `verified_at`, `supersedes_media_id` inkl. Zyklusschutz), `media_links` für 5 Zieltypen (`person`, `family`, `event`, `source`, `citation`) mit getrennten digitalen PDF-Seitenbereichen (`page_start`, `page_end`) und manueller primärer Personenporträtauswahl (`is_primary`, höchstens eines pro Person). Go- und TypeScript-Verträge reproduzierbar regeneriert ([Operationsmatrix und Abschlussbericht](audit/stage-4.8.3-operations.md)).
- **`BlobStore`, `LocalFSAdapter` & Vertragstests (`apps/api/internal/storage`):** Providerneutrale Schnittstelle (`Put`, `Stat`, `Open`, `OpenRange`, `Delete`, `ListPrefix`, `Close`) mit 9 Sentinel-Fehlern; `LocalFSAdapter` auf `os.OpenRoot` (`<data-dir>/blobs`), atomares Schreiben mit `fsync` + `Link`/`Rename` + Parent-Dir-Sync, Symlink-/Traversal-Abwehr und gemeinsame Compliance-Testsuite `storage/contracttest` (unverändert für `S3Adapter` in 4.8.4 wiederverwendbar).
- **Upload-Validierung, Temp-Spool & Zwei-Stufen-Dateijournal (`apps/api/internal/media`):** Begrenzter Temp-Spool (`<data-dir>/tmp/uploads`, 4 parallele Slots, 256 MiB Budget, 50 MiB/Datei), echte Inhaltsprüfung für JPEG, PNG, WebP, TIFF, PDF und UTF-8-Plaintext inkl. 25.000 px / 100 MP Limit, Zwei-Stufen-Veröffentlichung ohne SQLite-Lock während `BlobStore.Put`, Startup-Recovery und Hintergrund-Worker mit Goldener Recovery-Regel, Backup-Delete-Leases und journalgestützter Projektlöschung (`delete_prefix`, ersetzt die vorläufige 4.3-Sperre).
- **Produktive Medien-API (10 Ops, gesamt 91 produktive Operationen):** `listMedia`, `uploadMedia`, `getMedia`, `updateMedia`, `deleteMedia`, `downloadMedia` (`200`, `206`, `416`, Multi-Range → `200`, `Accept-Ranges: bytes`, `Content-Disposition: attachment`, `nosniff`, `no-store`), `headMedia`, `listMediaLinks`, `setMediaLink` und `removeMediaLink` inkl. gezielter `multipart/form-data`-Transportregel und 5-min-Streaming-Deadlines.
- **Prüfungen:** Go-Gesamtsuite (`CGO_ENABLED=0` & `-race`, inkl. 4 echter `SIGKILL`-Prozessabbruchtests und 50-MiB-Performance-Messungen mit konstant `35,5 KiB` Download-Heap-Delta und max. `451 µs` parallelen SQLite-Writes), `go vet`, `go mod verify`, `sqlc`, OpenAPI-Codegen, GEDCOM, Frontend (`lint`, `typecheck`, `api:check`, **28/28** Vitest, `build`), CGO-freies Release-Binary (`bin/radix`, `TestMediaWorkflowAcrossProcessRestart`), Browsertests (**3/3** Release, **1/1** Produktion, **54/54** Mock) sowie frischer `govulncheck` (3/3 ohne Befund) bestanden. [Prüfprotokoll](audit/verification-report.md#etappe-483--lokaler-dateispeicher-medienverwaltung-und-dateijournal)

**GO für die Abnahme von Etappe 4.8.3.** Etappe 4.8.4 (`S3Adapter` + SeaweedFS-Integrationstests) wartet auf ausdrückliche Freigabe.

## 2. Januar 2027 · Etappe 4.8.4 · S3Adapter und produktive S3-Integration

Etappe 4.8.3 wurde ausdrücklich freigegeben. Etappe 4.8.4 implementiert den produktiven S3-kompatiblen Storage-Adapter auf Basis der bestehenden `BlobStore`-Abstraktion bei unverändert vollständig offline lauffähigem Desktop-Standard (`RADIX_STORAGE_BACKEND=local`). Schema 7, OpenAPI `1.1.0` und die 91 produktiven Fachoperationen blieben unverändert.

- **`S3Adapter` ([apps/api/internal/storage/s3.go](../apps/api/internal/storage/s3.go)):** Minimale offizielle AWS-SDK-for-Go-v2-Module (`aws-sdk-go-v2 v1.51.5`, `config v1.34.6`, `credentials v1.22.6`, `service/s3 v1.119.6`, sämtlich Apache-2.0); vollständige Implementierung von `Put`, `Stat`, `Open`, `OpenRange`, `Delete`, `ListPrefix`, `Close` und `CheckHealth` (`HeadBucket`). Streaming mit `verifyingReader` (1-Byte-Holdback für exakte Größe & SHA-256 vor Transportabschluss), `RequestChecksumCalculationWhenRequired`/`ResponseChecksumValidationWhenRequired` für Non-AWS-S3, Path-Style/Virtual-Hosted, TLS 1.2+ für alle externen Endpunkte (`RADIX_S3_ALLOW_INSECURE_HTTP` nur für lokale/interne Hosts), bedingte Schreiboperationen (`auto`/`strict` mit `If-None-Match: "*"`, `head_guard` für Garage-kompatible Anbieter, strikte Ablehnung von ungeprüftem `off`), idempotentes `Delete`, vollständige Mehrseiten-Pagination und stabile Sentinel-Fehler.
- **Konfiguration & Storage-Switch-Guard ([config.go](../apps/api/internal/app/config.go), [storage_guard.go](../apps/api/internal/app/storage_guard.go), [app.go](../apps/api/internal/app/app.go)):** Auswahl `local` (Standard) vs. `s3`, Credentials ausschließlich per Umgebungsvariable/`*_FILE`/AWS-Chain (niemals CLI-Flag, SQLite oder Logs), `HeadBucket`-Readiness-Check vor HTTP-Start ohne stillen Fallback auf leeren lokalen Speicher, sowie Persistenz der nicht-geheimen Zielidentität in `<data-dir>/storage-identity.json` gegen unbemerkte Storage-Wechsel.
- **SeaweedFS-`4.60`-Docker-Compose ([deploy/seaweedfs/](../deploy/seaweedfs/README.md)):** Gepinntes Multi-Arch-Image `chrislusf/seaweedfs:4.60` (Apache-2.0, AMD64/ARM64), Loopback-Portbindung, abgeschaltete Admin-/WebDAV-/Iceberg-/Lance-/MQ-Dienste, privater Bucket, authentifizierter S3-Zugriff, persistentes Volume und `/readyz`-Healthcheck.
- **Live-Integration, Absturz-, Performance- & Regressionstests:** Unveränderte `storage/contracttest`-Suite auf LocalFS und Live-SeaweedFS bestanden; realer TCP-Abbruch nach SeaweedFS-`PutObject`-Commit (Orphan-Cleanup + Retry), 3 echte OS-`SIGKILL`-Prozessabstürze gegen SeaweedFS, lokale Vergleichsmessungen bis ~50 MiB (`71,6 KiB` Download-Heap-Delta bei 50 MiB über S3), CGO-freies Release-Binary (`bin/radix`) End-to-End im Lokalbetrieb (ohne S3-Config) und Live-S3-Betrieb (inkl. Radix-Neustart, Storage-Switch-Guard, SeaweedFS-Container-Neustart, temporärer Ausfall-Wiederverbindung ohne Radix-Neustart, Replay `201`/`409`/`412` und projektisolierter Präfixlöschung), vollständige Go-Suite (`CGO_ENABLED=0` & `-race` mit Live-S3), `go vet`, `sqlc`, OpenAPI, Frontend (`lint`, `typecheck`, **28/28** Vitest, `build`), Playwright (**3/3** Release, **1/1** Produktion, **54/54** Mock) und `govulncheck` (0 Befunde über Quellcode, Release-Tag und Binary). [Abschlussbericht](audit/stage-4.8.4-operations.md) · [Prüfprotokoll](audit/verification-report.md#etappe-484--s3adapter-und-produktive-s3-integration)

**GO für die Abnahme von Etappe 4.8.4.** Etappe 4.8.5 (Gesamtabnahme Etappe 4.8) wartet auf ausdrückliche Freigabe.

## 2. Januar 2027 · Etappe 4.8.5 · Gesamtabnahme der Medien- und Storage-Architektur

Etappe 4.8.4 wurde ausdrücklich freigegeben. Etappe 4.8.5 schließt Etappe 4.8 mit einer unabhängigen Gesamtabnahme, kritischer Codeprüfung, gezielten Fehlerkorrekturen, durchgängigen Release-Workflows für `LocalFS` und `SeaweedFS` sowie der technischen Übergabedokumentation an Etappe 5 ab.

- **Kritische Codeprüfung & behobene Befunde (`F-01`–`F-09`):**
  - `F-01` *(Hoch)*: Read-only Phase-0-Upload-Preflight (`PreflightMediaPublish` in [transactions.go](../apps/api/internal/database/transactions.go) & [media_handlers.go](../apps/api/internal/httpapi/media_handlers.go)) prüft `Editor`-Rolle, Projektzugehörigkeit, `Operation-Id`-Scope und veraltete Revisionen **vor** dem Multipart-Spooling und Dateiparsing.
  - `F-02` *(Hoch)*: Prozesslokale Per-Key-Serialisierung für `head_guard` in [s3.go](../apps/api/internal/storage/s3.go), Startup-Warnlog in [storage_guard.go](../apps/api/internal/app/storage_guard.go) sowie ausdrückliche Einstufung von `head_guard` als **nicht für den produktiven Einsatz freigegeben** (keine atomare serverseitige Absicherung gegen externe Schreiber); Korrektur früherer pauschaler Garage-/Cloud-S3-Aussagen in [storage-architecture.md](storage-architecture.md).
  - `F-03` *(Hoch)*: Cursor-Pagination `(created_at, id)` in `ListPendingFileJournal` ([media.sql](../apps/api/internal/database/queries/media.sql)) und deterministische Terminierung in `Service.Recover` ([service.go](../apps/api/internal/media/service.go)) verhindern Endlosschleifen und Verhungern bei ≥ 100 ge-leasten Journal-Einträgen.
  - `F-04`–`F-09` *(Mittel/Niedrig)*: `SetWriteDeadline(5m)` in `UploadMedia`, Schutz vor stillem `200 OK` ohne `Content-Range` in `S3Adapter.OpenRange`, `ListPrefix`-Fortsetzung über S3-Verzeichnismarker, `storage.ErrPermission` → `503 temporarily_unavailable`, Ausschluss von Link-Local-IPs (`169.254.169.254`), normalisierter Endpunkt-/Regions-Fingerprint, 5-Schlüssel-Stichprobe & Open-Journal-Guard für beide Backends sowie Timeout-Dokuabgleich (`30s`).
- **Verifikation & nachgeholte Prüfungen:** Identische Storage-Vertragssuite auf `LocalFS` und Live-`SeaweedFS 4.60`, neuer 17-Schritte-Genealogie-Abnahmeworkflow am CGO-freien Release-Binary `bin/radix` (`ca562316…`, `31 MiB`) für beide Backends inkl. Radix- & SeaweedFS-Neustart, Test für Projektlöschung während laufendem Upload, vollständige Go-Suite (`CGO_ENABLED=0` & `-race` mit Live-SeaweedFS, **0 Data Races**), `go vet`, `sqlc`, OpenAPI-Codegen, **nachgeholter unabhängiger GEDCOM-Validator (`@domorium/validator 2.4.0`, 12/12 Standarddateien ohne Diagnosen)**, Frontend (`lint`, `typecheck`, `api:check`, **28/28** Vitest, `build`), Browsertests (**3/3** Release, **1/1** Produktion, **54/54** Mock), CGO-freie Cross-Compilation für 6 Zielplattformen (`darwin/linux/windows`, `amd64/arm64`) sowie frischer `govulncheck` (**0 Schwachstellen**).
- **Übergabe & Abschlussdokumente:** Kompakte technische Übergabedokumentation für Etappe 5 unter [docs/media-frontend-handover.md](media-frontend-handover.md); vollständiger Gesamtabnahmebericht unter [docs/audit/stage-4.8.5-acceptance.md](audit/stage-4.8.5-acceptance.md). [Prüfprotokoll](audit/verification-report.md#etappe-485--unabhängige-gesamtabnahme-der-medien--und-storage-architektur)

**GO für die Gesamtabnahme von Etappe 4.8 (4.8.1–4.8.5).** Stopp nach Abschluss von Etappe 4.8.5; Etappe 4.10 wartet auf ausdrückliche Freigabe.

## 2. Januar 2027 · Etappe 4.10 · Backend-MVP-Abschluss

Die Freigabe für 4.8.5 und der Beginn von 4.10 wurden bestätigt. Der Beginn der produktiven Frontend-Anbindung in Etappe 5 hängt von einer separaten Freigabe ab.

- `getGraph` liefert den autorisierten Stammbaumausschnitt aus bevorzugten Elternschaftskanten und Partnerschaftsepisoden. Graphknoten verwenden kanonische UUIDv7, gemeinsame Vorfahren bleiben auch bei mehreren Pfaden eine Person. Arbeit, Zustände, Antwortkanten und JSON-Nutzlast sind begrenzt. Offene Zweige werden mit Richtung und Grund ausgewiesen.
- `searchProject` bietet alle sechs vertraglichen Trefferarten, Unicode-Präfixsuche und revisionsgebundene Keyset-Pagination. Der gemeinsame Personenpfad projiziert bevorzugte Lebensdaten, historischen Ort und primäres Porträt. Die Namen- und kombinierte Geburtsfilterabfrage nutzen bestehende Indizes effizienter.
- OpenAPI 1.1.0 umfasst 121 Operationen. Produktiv sind alle 88 ursprünglichen MVP-Operationen, vier ursprüngliche optionale Operationen und das additive Medien-`HEAD`. Die 28 nachgelagerten Operationen wurden im Laufzeitabgleich getrennt erfasst.
- Die 47 Vertragsfixtures und der kombinierte Workflow mit LocalFS und SeaweedFS wurden mit dem CGO-freien Release-Binary geprüft. Die reproduzierbaren Befehle, verbleibende Grenzen, Dateiliste und die nächste Migrationsreihenfolge stehen im Abschluss. [Prüfprotokoll](audit/verification-report.md#etappe-410--backend-mvp-gesamtabnahme) · [SQLite-Messungen und Pläne](sqlite-verification.md#backend-mvp-messreihe-in-etappe-410) · [Backend-Abschluss](audit/stage-4.10-acceptance.md)
