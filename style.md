# Style Guide – Modern Heritage

> Verbindliche visuelle Arbeitsgrundlage für den ersten Frontend-Prototyp. Fachliche Anforderungen und Reihenfolge der Umsetzung siehe [projekt-kontext.md](./projekt-kontext.md). Die Designsprache ist ein begründeter Entwurf, der anhand der ersten UI-Screens gemeinsam abgenommen und bei Bedarf angepasst wird.

## 1. Designvision

**Modern Heritage** – eine moderne genealogische Forschungsoberfläche, die digitale Archive, hochwertige Editorial-Gestaltung und Produktivitätssoftware verbindet.

Die App soll ruhig, präzise, vertrauenswürdig und persönlich wirken. Familiengeschichten, Quellen und historische Dokumente sind der Mittelpunkt, nicht das Interface selbst. Die Oberfläche darf warm und charaktervoll sein, muss aber genauso schnell bedienbar sein wie ein professionelles Arbeitswerkzeug.

Leitgedanke: **moderne Software mit historischem Charakter, kein künstlich historisches Interface.**

### Visuelle Prinzipien

- Warme, papierähnliche Off-White-Flächen und gedämpfte Waldgrüntöne.
- Zurückhaltende Akzente, klare Hierarchie, feine Linien, großzügige, aber effiziente Abstände.
- Moderne Sans-Serif für produktive Arbeit, eine ausgewählte Serifenschrift für Personenprofile und wichtige Überschriften.
- Historische Originaldokumente und Porträts geben dem Forschungsbereich echten Charakter.
- Baumstruktur, Verbindungslinien, Zeitachsen und Quellenbezüge bilden die visuelle Identität.
- Eigene wiederverwendbare genealogische Komponenten auf Basis von shadcn/ui.

### Vermeiden

- Unveränderten Standard-shadcn-Look oder beliebiges Standard-SaaS-Dashboard.
- Antike Rahmen, Pergamenttexturen, künstliche Alterung, dekorative Siegel, Schriftrollen und flächendeckendes Sepia.
- Glassmorphism, auffällige Verläufe, Neonfarben, übermäßige Schatten und Animationen.
- Verschachtelte Karten für jede einzelne Textzeile, übergroße Pill-Buttons, generische Marketing-Headlines, dekorative Badges und Icons ohne Funktion.
- Exakte visuelle Kopien bestehender Produkte. Referenzen sind Inspiration für Prinzipien, nicht Vorlagen zum Nachbauen.
- Unnötige Karten-/Dashboard-Elemente, die vorgetäuschte Daten oder wenig nützliche Kennzahlen zeigen.

## 2. Farbwelt

Die Palette stammt aus dem Modern-Heritage-Entwurf. Name für Light Mode: Parchment; Dark Mode: Forest. Die folgenden Hex-Werte sind die Ausgangsreferenz. Farbkontraste im tatsächlichen UI prüfen; bei Bedarf Werte leicht justieren, ohne die Identität zu verändern.

| Semantischer Token | Light | Dark | Verwendung |
| --- | --- | --- | --- |
| background | #F8F7F2 | #161C18 | Hauptfläche und Canvas |
| foreground | #29352C | #E9EBE4 | Primärer Text |
| card / popover | #FFFFFF | #222C26 | Karten, Dialoge, Popover |
| card-foreground / popover-foreground | #29352C | #E9EBE4 | Text auf Surface |
| primary | #44654D | #9BB79E | Hauptaktionen, Auswahl, Fokus |
| primary-foreground | #FFFFFF | #161C18 | Text auf primären Buttons |
| secondary | #E8EDE5 | #2C3930 | Neutrale sekundäre Flächen |
| secondary-foreground | #29352C | #E9EBE4 | Text auf Secondary |
| muted | #F0F1EB | #26312A | Abgesetzte, ruhige Bereiche |
| muted-foreground | #5F685F | #ADB8AB | Metadaten, Hilfstext |
| accent | #E2E9DF | #314438 | Hover / ausgewählte Navigation |
| accent-foreground | #29352C | #E9EBE4 | Text auf Accent |
| border | #DFE2DA | #38453B | Kartenränder und Trennlinien |
| input | #858F83 | #718276 | Sichtbare Input-Begrenzung |
| ring | #44654D | #9BB79E | Tastatur-Fokus |
| destructive | #A33E35 | #F09A91 | Löschen, kritische Fehler |
| destructive-foreground | #FFFFFF | #261917 | Kontrast auf Destructive |
| sidebar | #F4F5EF | #1B241E | Navigation |
| sidebar-foreground | #29352C | #E9EBE4 | Sidebar-Text |
| heritage-gold | #AF9365 | #CBB486 | Sparsame historische Akzente |
| heritage-gold-ink | #795D32 | #DCC59C | Lesbarer goldfarbener Text |
| success | #365F45 | #9BC6A7 | Erfolgreiche Aktionen |
| warning | #8A5E25 | #E2B879 | Unklarheiten, Warnungen |
| info | #405C78 | #A9C6E2 | Informative Hinweise |
| graph-edge | #87958B | #829488 | Stammbaum-Verbindungslinien |

Die ursprüngliche Akzentfarbe Gold ist kein Standard-Button- oder Link-Farbton. Nur gezielt einsetzen (z. B. Forschungsmarkierungen, ausgewähltes Archivdetail). Warnungen und Status nie ausschließlich über Farbe kommunizieren.

### shadcn/ui-Theming

- Globale semantische CSS-Variablen für Light und Dark nutzen; kompatibel mit der tatsächlich installierten Tailwind-/shadcn-Version implementieren.
- Alle shadcn-Variablen einschließlich Sidebar, Charts und ggf. zusätzlicher States sinnvoll belegen; keine Restfarben aus ungeprüften Default-Themes.
- Komponenten über `bg-background`, `text-foreground`, `border-border`, `text-muted-foreground`, `bg-primary` usw. gestalten.
- Keine fest codierten Grün-/Grau-Paletten in einzelnen React-Komponenten.
- Zusatz-Tokens wie `heritage-gold`, `graph-edge` und Statusfarben zentral definieren.
- System-Theme beachten, manuelle Auswahl Light/Dark/System anbieten und lokal speichern.
- Kontrastnormaler Text mindestens 4,5:1 als Ziel; großer Text sowie relevante nicht-textliche Bedien-/Fokusgrenzen mindestens 3:1. Helle dekorative Kartenränder sind keine ausreichende alleinige Kennzeichnung von Eingabefeldern.
- Farben in der Mockup-Abnahme sowie mit Accessibility-Tests verifizieren; die Tabelle ist keine bereits gemessene WCAG-Zertifizierung.

## 3. Typografie

| Rolle | Schriftvorschlag | Verwendung |
| --- | --- | --- |
| UI / Body | Inter (alternativ Geist) | Tabellen, Navigation, Buttons, Formulare, Metadaten |
| Editorial | Source Serif 4 | Große Seitentitel, Name im Personenprofil, Chroniken |
| Monospace | System-Monospace | Referenz-IDs, technische Informationen, optional GEDCOM-Rohansicht |

Eine Sans-Serif wählen, nicht mehrere parallel. Schriftdateien lokal bündeln, einschließlich erforderlicher Lizenz und Umlauten/diakritischen Zeichen; keine externen Google-Fonts-Requests im Offline-Betrieb. Fallback auf System-Sans bzw. Georgia.

| Stil | Größe / Zeilenhöhe | Gewicht |
| --- | --- | --- |
| Personenname / Display | 32–36 / 40–44 px | 500–600, Serif |
| Seitenüberschrift | 26–30 / 34–38 px | 500–600, Serif bei passenden Ansichten |
| Abschnittstitel | 18–20 / 26 px | 600, Sans |
| Karten-/Tabellentitel | 14–16 / 20–24 px | 500–600 |
| UI-/Fließtext | 14–15 / 20–24 px | 400–500 |
| Metadaten | 13 / 18 px | 400–500 |
| Kleine ergänzende Labels | 12 / 16 px | sparsam, nicht für Pflichtinformationen |

- Namen und Ortsnamen großzügig behandeln, bei Bedarf umbrechen oder vollständigen Wert zugänglich machen.
- Serif nicht für dicht gepackte Buttons, Tabellen, Sidebar oder alle Labels nutzen.
- Tabellarische Zahlen für Daten, Kennzahlen und Tabellen einsetzen.
- Datum passend zur gewählten Sprache ausgeben; im Deutschen z. B. „12. März 1850“, „um 1850“, „vor 1820“, niemals falsche Präzision.
- Ruhige, sachliche Sprache; „Quelle hinzufügen“, „Eltern zuordnen“, „Unbekannt“ statt unnötiger Marketing-Texte.
- Benutzeroberfläche zunächst auf Deutsch; Strings strukturiert halten, damit spätere Übersetzung möglich ist.

## 4. Layout, Abstände und Komponenten

- 4-px-Spacingsystem; Standardabstände 8, 12, 16, 24, 32 px.
- App-Content-Padding 24 px auf normalen Desktop-Views, 32 px auf großen Displays, 16 px auf schmalen Viewports.
- Sidebar 232–256 px, einklappbar auf schmale Icon-Leiste; im mobilen Layout als Drawer.
- Header-/Toolbar-Höhe etwa 52–60 px, bei Bedarf umbruchfähig.
- Content-Maximalbreiten bewusst einsetzen: Profile gut lesbar, Personenlisten und Graph nutzen verfügbare Breite.
- Radius: 8 px für Eingaben/Buttons, 10–12 px für Karten und Panels; Pill-Form nur für geeignete Chips/Status und runde Avatare.
- Karten mit dünnem Rand; Schatten sparsam, vorrangig für tatsächlich schwebende Dialoge/Popover.
- Buttons üblicherweise 36–40 px hoch; auf Touch größere Ziele. Icons in der UI überwiegend 16–20 px.
- Tabellenzeilen ca. 44–52 px; bei zusätzlichen Daten höher. Platz für lange Namen.
- Lesbare Detailflächen, klarer Keyboard-Fokus, sinnvolle responsive Umbrüche.
- Animationen ca. 120–200 ms bei Zustandswechseln; reduzierte Bewegung respektieren, kein Layoutsprung und kein dekoratives Daueranimieren.

### Komponentenbasis

shadcn/ui (Button, Input, Select, Dialog, Sheet, Sidebar, DropdownMenu, Command, Table, Tabs, Badge, Tooltip, Separator, Alert, AlertDialog, Skeleton, Toast usw.) nach tatsächlichem Bedarf. Keine komplette Komponentenbibliothek ungefragt installieren.

Keep UI primitives in `components/ui/`. Fachkomponenten in `components/genealogy/`, umfangreiche Szenen in `features/`. Reusable Varianten statt mehrfach kopierter Komponenten.

## 5. Informationsarchitektur und AppShell

Desktop-orientierte Arbeitsanwendung, auf Tablets und schmalen Bildschirmen weiterhin gut bedienbar.

- Linke Sidebar: Branding/neutraler Projektname, Projektwähler, Hauptnavigation, Einstellungen unten.
- Hauptnavigation in sinnvollen Gruppen: Übersicht, Stammbaum, Personen, Familien; danach Ereignisse, Orte, Quellen, Medien, Forschungsnotizen; Statistik bei verfügbarer Funktion.
- Global kompakte Suche (z. B. Cmd/Ctrl+K, bei Bedarf Command-Palette) und kontextabhängige Hauptaktion.
- Aktiver Navigationseintrag erhält getönte Fläche und erkennbaren Zustand.
- Kontextbezogene Titel, Breadcrumbs wo sie Orientierung schaffen, passende Aktionen in der Toolbar. Keine redundanten Ober-/Untertitel.
- Optionaler rechter Detail-Inspector für Graph, Personen- oder Quellenauswahl; einklappbar und auf schmalen Displays als Sheet/Dialog.
- Nicht implementierte Funktionen im Prototyp klar als Vorschau markieren oder aus der aktiven Navigation herauslassen; keine scheinbar funktionierenden toten Buttons.

### 5.1 Übersicht

Ein einladender, sachlicher Einstieg ins aktuelle Familienprojekt.

- Projektname und „Person hinzufügen“ / sinnvolle primäre Aktion.
- Wenige nützliche Kennzahlen (Personen, Familien, Quellen, Generationen, sofern tatsächlich ableitbar).
- Zuletzt bearbeitete Personen, offene Forschungsnotizen oder fehlende Belege je nach vorhandenen Daten.
- Direkter Zugang zu Stammbaum und Import.
- Für ein neues Projekt verständlicher Einstieg: erste Person erstellen oder GEDCOM importieren. Keine Marketing-Hero-Fläche.

### 5.2 Stammbaum – wichtigste Arbeitsansicht

- Der Canvas erhält den größten Teil der verfügbaren Fläche; warmer, ruhiger Hintergrund mit optional sehr dezentem Punktraster.
- Toolbar mit Fokusperson, Vorfahren/Nachfahren/Familienansicht, Generationentiefe, Zoom/Fit, Filter.
- Personenknoten kompakt, klar lesbar, mit Name, Lebensdaten und optionalem Porträt/Fallback.
- Ausgewählter Knoten sichtbar durch grünen Rand, Fokuszustand und Detailpanel; optional dezente Hervorhebung des betrachteten Zweigs.
- Elternschaft und Partnerschaften in nachvollziehbarer grafischer Grammatik darstellen. Verbindungsarten unterscheiden, ggf. gestrichelte Linien plus zugängliche Legende/Label.
- Kein pauschales Blau/Rosa als Geschlechtskodierung. Unterschiedliche Beziehungen über Semantik und geeignete Labels zeigen.
- Wiederholte Darstellung eines Vorfahren kenntlich machen, ohne eine neue fachliche Person anzulegen.
- Unbekannte Eltern nur als echte hilfreiche Aktion oder klaren Platzhalter zeigen; keine falschen Personen erzeugen.
- Interaktionen: Klick öffnet Detailpanel, Fokus neu setzen, Zoom und Pan; wichtige Aktionen auch per Tastatur/alternativer Liste erreichbar.
- ELK.js als Ausgangspunkt; Layout anhand komplexer genealogischer Fälle testen und ergänzen.
- Große Graphen nach Tiefe/Ausschnitt begrenzen. Keine Überladung durch vollständig ausgeklappte Datenbestände.
- Im schmalen Viewport Canvas-Steuerung kompakt; alternativ gut zugängliche Listen-/Profilnavigation.

### 5.3 Personenliste und Suche

- Such- und Filterleiste, sinnvolle Spalten (Name, Lebensdaten, Ort, ggf. Forschungsstand/Quellen), gut sortierbare Daten.
- Dichte, elegante Tabelle für schnelle Forschung statt großer dekorativer Profilkarten.
- Zeile führt zum Personenprofil. Auswahlaktionen nur, wenn funktional implementiert.
- Leere Liste, keine Suchergebnisse und Ladefehler unterscheiden.
- Suchbegriff, Filter und Sortierung nach Navigation sinnvoll beibehalten.

### 5.4 Personenprofil

- Prominenter Name in Serif, Lebensdaten direkt darunter, Porträt oder dezenter Initialen-Fallback.
- Kompakte Aktionen (Bearbeiten, im Stammbaum ansehen, weitere Aktionen).
- Klare Unterteilung: Überblick, Familie, Ereignisse/Zeitachse, Quellen, Medien, Notizen.
- Lebenslauf/Zeitachse ist biografisch lesbar, nicht lediglich JSON-/Tabellenansicht.
- Quellenbelege nahe der Aussage anzeigen, auf die sie sich beziehen.
- Widersprüchliche Angaben und unsichere Datums-/Ortsinformationen ausdrücklich kennzeichnen, nicht farblich allein.
- Keine erfundenen Porträts als echte historische Bilder ausgeben.

### 5.5 Familie, Ereignisse und Orte

- Familie zeigt Partner und Kinder mit klaren Beziehungstypen, zugehörigen Ereignissen und Quellen.
- Zuordnungsdialoge verwenden Personensuche und ermöglichen legitime unbekannte Eltern.
- Historische Datumsfelder unterstützen freie Angaben, Präzision, Qualifikatoren und Intervalle; nicht auf Datepicker reduzieren.
- Ortsansicht trennt Original-Ortsbezeichnung, heutige Zuordnung und gegebenenfalls historische Varianten.
- Karten erst bei tatsächlicher Funktion und Daten. Lokaler Offline-Betrieb darf nicht von Online-Kartenkacheln abhängen.

### 5.6 Quellen und Medien

- Quellenliste mit Titel, Archiv/Repository, Quellentyp und konkreten Fundstellen.
- SourceViewer als charakteristische Forschungsansicht: Originalscan/Dokument auf der einen Seite, Metadaten, Transkription, Fundstelle und verknüpfte Aussagen auf der anderen.
- An schmalen Displays gestapelte Ansichten.
- Zoom/Pan und Vollbild für umfangreiche Dokumente; PDF/Bild entsprechend realer Unterstützung.
- Historisches Material visuell prominent, UI-Umgebung ruhig und neutral. Originaldarstellung nicht verfälschen.
- Upload-Status, fehlende Dateien und nicht unterstützte Formate verständlich handhaben.

### 5.7 Einstellungen und Datenaustausch

- Projekte, Theme, Datenverzeichnis, Backups, Import/Export und Informationen zur aktuell lokalen bzw. gehosteten Betriebsart.
- GEDCOM-Import als Schrittfolge: Datei auswählen → überprüfen → Vorschau/Warnungen → bestätigen → Ergebnis.
- Im Mock-Modus explizit „Vorschau – noch kein echter Import“, im echten Betrieb tatsächlichen Importbericht anzeigen.
- Restore-/Löschvorgänge mit klarer Konsequenz und Bestätigung; keine unauffälligen destruktiven Aktionen.

## 6. Fachkomponenten (inkrementell entwickeln)

| Komponente | Zweck |
| --- | --- |
| `PersonNode` | Einheitlicher genealogischer Graphknoten |
| `PersonAvatar` | Porträt oder deterministischer, neutraler Fallback |
| `PersonSelector` | Suche und Auswahl bestehender Personen |
| `PersonProfileHeader` | Biografischer Titel, Lebensdaten, Aktionen |
| `FamilyCard` | Familienverband und Beziehungstypen |
| `RelationshipBadge` | Typisierte Beziehung, nicht ausschließlich Farbe |
| `GenealogicalDateField` | Historische, teilweise bekannte und qualifizierte Datumsangaben |
| `LifeTimeline` | Chronologisch eingeordnete Lebensereignisse |
| `CitationCard` | Konkreter Beleg, Fundstelle und Bezug zur Aussage |
| `SourceViewer` | Dokument, Metadaten, Transkription, Zuordnung |
| `ResearchStatus` | Nachvollziehbarer Forschungsstatus |
| `HistoricalPlacePicker` | Ortsauswahl und ursprüngliche Ortsbezeichnung |
| `AncestorChart` | Stammbaum-, Ahnen- oder Nachfahrenansicht (je nach Funktionsumfang) |
| `EmptyState` / `ErrorState` | Konsistente, handlungsorientierte Zustände |

Nicht alle Komponenten vorab bauen. Sobald mindestens ein konkreter Workflow eine Komponente benötigt, normal implementieren; danach bei Bedarf extrahieren.

## 7. Zustände, Barrierefreiheit und Interaktion

Ziel WCAG 2.2 AA; eine vollständige Konformität ist gesondert nachzuweisen.

- Native semantische HTML-Elemente bzw. zugängliche shadcn-Primitives; Labels an Eingaben, sinnvolle Rollen, klare Namen bei Icon-Buttons.
- Tastaturnavigation, sichtbarer Fokus, Fokus-Rückgabe bei Dialogen, Escape zum Schließen wo sinnvoll.
- Nicht nur Hover-Interaktionen; relevante Aktionen müssen per Tastatur und Touch verfügbar sein.
- Ladezustände und Skeletons passend zum Layout, leere Zustände mit einer konkreten sinnvollen Aktion, Fehler mit Wiederholungsoption.
- Inline-Validierung ohne Verlust bereits eingegebener Daten. Rückfragen bei ungespeicherten Änderungen und destruktiven Aktionen.
- Status und Forschungssicherheit über Text und Icon ergänzen; keine Farbe als einziges Signal.
- Textvergrößerung und reduzierte Bewegung respektieren. Horizontales Scrollen gezielt nur in dafür vorgesehenen Bereichen (z. B. breite Tabelle oder Canvas), nicht für die gesamte Seite.
- In Graphvisualisierungen alternative Zugänge zu denselben Personen und Beziehungen anbieten.

## 8. Bildsprache und Demo-Daten

- Historische Porträts, Register, Karten und Dokumente sind funktionale Inhalte, keine Tapete. Für den Prototyp fiktive oder rechtmäßig nutzbare, gekennzeichnete Materialien lokal einbinden.
- Platzhalter bei fehlendem Porträt: stilisierte Initialen auf getönter Surface oder neutrales User-Icon. Keine ungefragte Zuordnung generierter Gesichter zu realen Vorfahren.
- Fiktive Demo-Familie mit deutschsprachigen Namen (z. B. Müller, Weber, Schmidt), mindestens drei Generationen, Namensvarianten, mehreren Partnerschaften, Adoptionsbeziehung, fehlendem Datum, Quellen und Notizen.
- Keine reale Forschungsgeschichte vortäuschen und keine sensiblen personenbezogenen Daten in Fixtures ablegen.
- Grafiken benötigen passende Alternativtexte oder sind explizit dekorativ.

## 9. Visuelle Verifikation pro Frontend-Etappe

Nicht nur Code anschauen: App tatsächlich starten, Screenshots erstellen, Kerninteraktionen ausführen und visuell kontrollieren.

| Prüfbereich | Erwartung |
| --- | --- |
| 1440 × 900 | Vollständige Desktop-Arbeitsansicht; angenehme Dichte |
| 1280 × 800 | Sidebar, Toolbar, Hauptinhalt und Detailpanel funktionieren |
| 390 px Breite | Sidebar-Drawer, lesbare Profile/Formulare, bedienbarer Graph oder alternative Ansicht |
| Light / Dark / System | Alle geänderten Kernansichten konsistent, keine ungewollten Standardfarben |
| Zustände | Normal, Hover, Fokus, ausgewählt, deaktiviert, Loading, Empty, Error |
| Datenstress | Lange Namen/Orte, keine Fotos, fehlende Daten, mehrere Beziehungen |
| Interaktion | Maus, Tastatur, Formulare, Dialoge, Suche, Graphzoom |
| Accessibility | Kontraste, Labels, Fokusreihenfolge, bevorzugt automatisierter Basistest plus manuelle Prüfung |

Erste verbindliche Designabnahme: Übersicht, Personenliste, Personenprofil und Stammbaum jeweils in Light/Dark. Screenshots ohne dekorative Browser- oder Geräte-Mockups, auf Wunsch mit Vergleich alter/neuer Variante. Vor der Abnahme Layoutfehler, unleserliche Labels, abgeschnittene Inhalte und versehentliche Überläufe beheben.

## 10. Anweisungen für Codex und Design-Skills

- Dieses Designsystem bleibt die Single Source of Truth für visuelle Entscheidungen. Ergänzende Skills für Frontend Design, Design Systems, shadcn/ui, UI/UX, Accessibility, Visual Testing und React Flow können die Umsetzung verbessern.
- Keine konkurrierenden automatischen Theme-Systeme einführen. Vor installierten Skills oder Design-Tools deren tatsächliche Anweisungen prüfen und auf diesen Kontext abstimmen.
- Verfügbare Skills nutzen, sofern sie dem Projekt dienen; neue Skills oder Abhängigkeiten nicht blind voraussetzen.
- Keine fertigen fremden UI-Kopien und keine generischen Dashboards. Eigenständige hochwertige Gestaltung mit realen Workflows.
- Bei Designänderungen zuerst Tokens/Komponenten aktualisieren, anschließend betroffene Screens testen.
- Architektur- und Implementierungsstand aus projekt-kontext.md beachten; keine Funktionen vortäuschen, keine zukünftigen Etappen vorziehen.

### Kurzbriefing für Design-/Frontend-Agenten

Build a contemporary genealogy research application with a distinctive Modern Heritage design language. Combine the efficiency of modern productivity software with the quiet warmth of historical archives and restrained editorial typography. Use shadcn/ui as a component foundation, but establish a custom identity through semantic design tokens, muted forest greens, warm off-white surfaces, selective serif typography, and purpose-built genealogy components. Prioritize a generous interactive family-tree canvas, biographical profiles and source-first research workflows. Avoid generic SaaS dashboards, artificial vintage decoration, excessive gradients, glassmorphism, and decorative clutter. Use realistic fictional fixtures and working interactions. Verify the actual rendered interface in both themes and on the agreed viewport sizes before asking for review.
