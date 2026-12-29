# Radix · Abschlussbericht zur Frontend- und Mock-API-Phase

## Funktionsstand

Radix verbindet Projekt- und Personenverwaltung, Familienbeziehungen und genealogische Forschung in einer lokalen Demo. Die Modern-Heritage-Oberfläche bietet Übersicht, Suche, Light-, Dark- und Systemtheme, responsive Navigation und zugängliche Grundinteraktionen. Nach bestätigten Änderungen beziehen alle Arbeitsansichten ihre Daten aus demselben Projektstand.

- **Personen und Familien.** Personennamen und historische Lebensdaten, stabile Profile, Familienverbände, mehrere Partnerschaften, fehlende Eltern und biologische, adoptive oder soziale Elternschaft. Geschwister werden aus bekannten biologischen Beziehungen abgeleitet.
- **Stammbaum.** Fokusperson, Vorfahren und Nachfahren, zwei Generationentiefen, Zoom, Verschieben, Listenalternative und markierte gemeinsame Vorfahren.
- **Forschung.** Ereignisse mit Originaldatum, wiederverwendbare historische Orte, Quellen mit separaten Fundstellen, bevorzugte, alternative oder widersprüchliche Angaben sowie verknüpfbare Plaintext-Forschungsnotizen.
- **Simulierter Betrieb.** Lokale Browserpersistenz mit Migration älterer Stände und bestätigtem Zurücksetzen der fiktiven Daten.

## Technische Bestandsaufnahme

Der Vertrag und seine generierten Typen bilden die Schnittstelle zwischen React und REST. TanStack Query verwaltet Serverzustand und Mutationen. UI-Komponenten greifen auf Fachfunktionen und den Client zu. Der persistente Demo-Datenspeicher bleibt hinter MSW. Im Produktions-Build sprechen dieselben Abfragen eine API auf derselben Origin an. [OpenAPI-Vertrag](../openapi/legacy/prototype-0.4.1.yaml) · [Entitäten, Kardinalitäten, API und SQLite-Anforderungen](backend-bestandsaufnahme.md)

Die direkten Laufzeitabhängigkeiten tragen aktuelle Funktionen. Die vorhandenen Bibliotheken für UI, Query, Routing, Graph und Tests bleiben im Einsatz. Es kamen keine neuen npm-Pakete hinzu. Die Prüfung deckte sowohl Quellcode und Abhängigkeitsbaum als auch das tatsächlich erzeugte Produktionsbundle ab.

## Behobene Fehler

| Befund | Korrektur |
| --- | --- |
| Beschädigte JSON- oder unvollständige Projektstrukturen konnten untypisierte Fehler auslösen. | Der Speicher prüft Struktur, IDs und wesentliche Referenzen nach dem Lesen oder Migrieren. Bei einem Fehler liefert MSW einen typisierten Fehler. Die Wiederherstellungsansicht bietet Wiederholen und einen bestätigten Reset. Bis zur Bestätigung bleibt das Original unverändert. |
| Eine laufende Graphabfrage konnte sich mit einem Cache-Wechsel nach einer Mutation überschneiden. | Aktualisierungen beenden laufende Abfragen des betroffenen Projekts, ersetzen den Arbeitsbereich aus der Schreibantwort und invalidieren dessen Graph. Schreiboperationen werden in derselben App-Instanz serialisiert. |
| Favoriten waren nur anhand der Personen-ID gruppiert. Fehler- und Leerseiten konnten das Theme erst mit der geladenen AppShell übernehmen. | Favoriten sind nach Projekt gruppiert. Das Theme greift bereits während des Ladens und in Fehlerzuständen. |
| Lange Texte konnten in schmalen Arbeitsansichten überlaufen. | Explizite Umbruchregeln für Projektwahl, Personenliste, Forschungsinhalte und Metadaten. Der Integrationslauf verwendet ungetrennte lange Namen im echten Workflow. |
| Beim Zusammenführen der Modusabfrage entstand kurzzeitig ein erreichbarer, inaktiver Mock-Chunk im Produktionsartefakt. | Build-Flags stehen direkt am dynamischen Import. Der Produktionstest prüft zusätzlich zur REST-Verbindung und zum fehlenden Service Worker die JavaScript-Bundles. |

## Manuelle Gesamtabnahme

1. Starte in `apps/web` nach `npm ci` mit `npm run dev`. Lege im Projektwähler ein leeres Projekt an. Verwende nur fiktive Daten.
2. Erfasse eine Person und ordne in **Familien** mindestens drei Generationen zu. Ergänze eine Partnerschaft und eine Adoption. Prüfe Fokus, Richtung, Tiefe und Listenansicht im **Stammbaum**.
3. Erfasse in **Orte** einen historischen Ortsnamen. Verwende den Ort bei Geburt und Taufe und trage ein unsicheres Originaldatum ein.
4. Lege in **Quellen** ein Kirchenbuch an. Erfasse zwei widersprüchliche Geburtsangaben am selben Ereignis und einen Beleg an der Adoptivbeziehung. Vergleiche Anzeige und Belege im Personen- und Familienprofil. Versuche anschließend, die referenzierte Quelle zu löschen.
5. Lege eine verknüpfte Forschungsnotiz an und setze sie auf **Abgeschlossen**. Suche nach der Person, kontrolliere die Projektstatistik und lade die Seite neu. Wechsle zu einem anderen Projekt und zurück. Prüfe, dass beide Datenstände getrennt bleiben.
6. Stelle Hell, Dunkel und System ein. Prüfe die Tastaturbedienung sowie die Darstellung bei 1440 × 900, 1280 × 800 und 390 × 844.

## Bekannte Grenzen und technische Schulden

- Local Storage ist ein lokaler Testbestand. Parallele Änderungen mehrerer Tabs und produktive Wiederherstellung erfordern eigene Konzepte. Ein Reset ersetzt den aktuellen Stand. Die beiden ursprünglichen Demoprojekte folgen aus den fiktiven Ausgangsdaten.
- Der Client lädt einen vollständigen Arbeitsbereich. Große Projekte brauchen später Paginierung oder gezielte Abfragen. Der Graph begrenzt die Tiefe, die Anzahl pro Generation kann trotzdem groß werden. Dichte Kurven und sehr breite Zeilen erfordern Pan/Zoom oder die Listenansicht.
- Der Build-Hinweis `MODULE_LEVEL_DIRECTIVE` entsteht in der Distributionsdatei von `react-compiler-runtime@1.0.0`, die `@xyflow/react@13.1.0` benötigt. Rolldown weist auf die mögliche Verschiebung der modullokalen Direktive `"use no memo"` beim Bündeln hin. Radix setzt im Vite-Setup keinen React Compiler ein. Der Build und die geprüften Graphinteraktionen funktionieren. Ein Patch an der indirekten Abhängigkeit oder das Ausblenden der Warnung wäre hier unverhältnismäßig.
- Chromium prüft den schmalen Viewport mit Touch-Simulation. Automatisierte axe-core-Prüfungen decken ausgewählte Kriterien ab. Weitere Browser und echte Endgeräte bleiben für die spätere Produktabnahme relevant.

## Bereitschaft für Etappe 3

Der Frontend- und Mock-Prototyp ist als Referenz für die Fachmodell- und Backend-Arbeit geeignet. Der durchgängige Forschungsworkflow und die gleichursprüngliche REST-Verbindung liefern reproduzierbare Prüfpunkte. Vor einer produktiven Implementation sind insbesondere Aussage-IDs, widersprüchliche Elternschaft, Wiederverheiratung, historische Kalender und Orte, stabile Belegziele und GEDCOM-Abbildung fachlich zu entscheiden. [Entscheidungspunkte und Transaktionsanforderungen](backend-bestandsaufnahme.md#offene-entscheidungen-vor-dem-relationalen-entwurf)

## Durchgeführte Prüfungen

| Prüfung | Befehl und Ergebnis |
| --- | --- |
| Saubere Installation | `npm ci` im lokalen Playwright-Container mit Node 26.15.1 und npm 11.21.3 bestanden. npm meldete den bekannten Hinweis zum Installationsskript von MSW. |
| Typgenerierung und statische Prüfungen | `npm run api:generate`, `npm run api:check`, `npm run lint`, `npm run typecheck`, `git diff --check` bestanden. `npm ls --depth=0` zeigt den erwarteten Abhängigkeitsbaum. |
| Unit-, DOM- und API-Tests | `npm run test` mit **24 von 24** bestanden. Enthält Cache-Abbruch und Cache-Isolation, ungültige Speicherstände, Legacy-Migration, Referenzschutz und 51 fiktive Personen im API-Stresstest. |
| Mock-Browser-Suite | `npm run test:e2e -- --workers=3` mit **54 von 54** bestanden. Der durchgängige Forschungsablauf nutzt in jedem der drei Viewports ein neu angelegtes Projekt. Der vollständige Arbeitsbereich stimmt nach dem Reload und nach dem Projektwechsel mit dem zuvor gespeicherten Stand überein. |
| Produktionsprüfung | `npm run build` und `npm run test:prod` bestanden. Der Browser lud Projektliste und Arbeitsbereich über die angegebene Origin. Die produktiven JavaScript-Bundles enthalten weder den Mock-Speicher noch seine Worker-Initialisierung. Vite kopiert das generische Worker-Skript aus `public/` als statisches Asset. Die Produktions-App lädt und registriert dieses Skript nicht. |
| Sicht- und Barrierefreiheitsprüfung | 84 Aufnahmen der Arbeitsansichten bei 1440 × 900, 1280 × 800 und 390 × 844 in Hell und Dunkel plus sechs Grenzfallaufnahmen. axe-core erkannte in der abschließenden Suite keine Verstöße. Die Browserläufe verwenden Chromium aus `mcr.microsoft.com/playwright:v1.66.1-noble`. |

Die Browser-Nachprüfung für Etappe 3.3 bestätigt **54 von 54** Mock-Browsertests in den drei Projekt-Viewports. Der vollständige Lauf erfolgte im Playwright-Container mit einem Worker und ohne automatische Wiederholungen. [Prüfprotokoll der Nachprüfung](development-log.md#prüfprotokoll-der-browser-nachprüfung-für-etappe-33)

## Screenshots

[Galerie mit allen 90 Aufnahmen](../apps/web/playwright-report/etappe-2-5/index.html) · [ZIP-Archiv](../apps/web/playwright-report/Radix-Etappe-2-5.zip)

- [Personenprofil mit widersprüchlichen Belegen](../apps/web/playwright-report/etappe-2-5/desktop-1440/light/personenprofil.png)
- [Mobiler Stammbaum im Dark Mode](../apps/web/playwright-report/etappe-2-5/schmal-390/dark/stammbaum.png)
- [Grenzfall mit 26 sichtbaren Knoten](../apps/web/playwright-report/etappe-2-5/schmal-390/grenzfaelle/groesserer-stammbaum.png). Bei Mindestzoom bleibt der breite Ausschnitt verschiebbar. Generationentiefe und Liste bieten kompaktere Zugänge.
