# SQLite-Verifikation · Etappe 3.2

Alle Daten werden für den jeweiligen Test erzeugt und liegen in temporären SQLite-Dateien. Die Suite betreibt den geplanten CGO-freien Go-Treiber über `database/sql` und führt die echte Goose-SQL-Migration gegen eine neue Datei aus. Sie enthält keinen Server, REST-Handler oder produktiven Schreibdienst.

## Reproduktion

```sh
cd apps/api
go mod verify
CGO_ENABLED=0 go test -count=1 -v ./...
RADIX_SCHEMA_BENCH=1 CGO_ENABLED=0 go test -count=1 -v ./internal/database -run 'TestQueryPlansAndSyntheticScale|TestUUIDStorageComparison'
sqlc compile
sqlc generate
CGO_ENABLED=0 go test -count=1 ./...
```

Der Prüflauf verwendete macOS 26.6 (arm64), Go 1.26.1 mit `CGO_ENABLED=0`, Goose 3.24.3 und `modernc.org/sqlite` 1.64.0 mit der eingebetteten Engine SQLite 3.54.1. Das Modul setzt Go 1.26 voraus und führt die geprüften Modul-Prüfsummen mit. `go mod verify` und `go vet ./...` waren erfolgreich. sqlc 1.32.0 wird separat als Entwicklungswerkzeug verwendet. Die Prüfungen erstrecken sich auf diese Go-Plattform. [Goose-Provider](https://pkg.go.dev/github.com/pressly/goose/v3) · [modernc-Treiber](https://pkg.go.dev/modernc.org/sqlite) · [sqlc-Releases](https://github.com/sqlc-dev/sqlc/releases)

`sqlc compile` und `sqlc generate` lesen die Goose-Migration direkt und verarbeiten 17 Abfragen. Die beiden rekursiven CTEs in `queries/traversal.sql` bleiben handgeschriebene SQL-Abfragen. Beim probeweisen Einschluss meldeten sqlc 1.29.0 und 1.32.0 einen unbekannten rekursiven Alias. SQLite führt beide Abfragen erfolgreich aus. Der letzte Befehl kompiliert auch den zuvor generierten Go-Abfragecode. Das Testprogramm lädt die benannten SQL-Abfragen aus den tatsächlichen Dateien und ersetzt nur die sqlc-Parameterdarstellung durch native SQLite-Parameter. Es liest alle Ergebniszeilen. Die Versionen und das Laufprotokoll stehen unten.

Das Schema nutzt STRICT-Tabellen (seit SQLite 3.37) sowie standardmäßig verfügbare JSON-Funktionen und `unixepoch()` (seit 3.38). Partielle Indizes, rekursive CTEs, Tupelvergleiche und `NULLS LAST` sind älter. Die optionale UUID-Messung verwendet zusätzlich `unhex()` und `dbstat`. Der technische Mindestumfang der SQL-Syntax ist vom betrieblichen Pin mit WAL-Korrektur zu unterscheiden. [SQLite-STRICT-Dokumentation](https://sqlite.org/stricttables.html) · [SQLite 3.38.0](https://sqlite.org/releaselog/3_38_0.html) · [SQLite WAL](https://sqlite.org/wal.html)

## Automatisierte Verifikationsmatrix

| Fall | Konkrete Prüfung |
| --- | --- |
| 1 · Leeres Projekt | Projekteintrag mit null Personen. Die Anwendung wird den lokalen Owner atomar mit der Projektanlage zuordnen. Fremdschlüssel lehnen fehlende Projekte ab. |
| 2 · Mehrere Namen | Zwei Namensfragen derselben Person, genau ein Anzeigename, Suche über aktive Namen, abgelehnte falsche Frage und abgelehnter sachfremder Nutzwert. |
| 3 · Widersprüchliche Geburtsdaten | Eine Geburt und eine Datumsfrage, zwei Varianten mit verschiedenen Fundstellen. Ein zweiter Geburtsanker wird abgewiesen. |
| 4 · Präferenzwechsel | Vorher-/Nachher-Projektion über `event_facts`, vollständige Belegzahl nach dem Wechsel. Zweite gleichzeitige Auswahl und Rückzug der aktuell gewählten Aussage abgewiesen. |
| 5 · Zusammengehörige Angaben | Datum und unaufgelöster Ort desselben Geburtsereignisses aus derselben Passage. Falsche Fundstelle, fehlendes Belegpaar, falsche Frage und fremdes Ereignis werden abgewiesen. |
| 6 · Partnerschaftsepisoden | Dasselbe Paar mit zwei Episoden, Heirat, Scheidung und erneuter Heirat. Dieselbe Person auf beiden Paarseiten wird abgewiesen. |
| 7 · Biologische und adoptive Eltern | Beide Arten und zusätzliche Sozialkante derselben biologischen Elternperson. Kontextlink zum Verband erzeugt keine Kante. |
| 8 · Alternative und unbekannte Eltern | Alternative Kandidaten in derselben Frage, zurückgestellte zyklische Hypothese und eine bevorzugte unbekannte Elternperson ohne Knoten. |
| 9 · Bevorzugte Zyklen | Trigger lehnen sowohl INSERT mit bevorzugtem Zyklus als auch Aktivierung bzw. Umschreiben einer Kante ab. Die Prüfung umfasst mehrere Elternschaftstypen, Selbstkante und doppelte bevorzugte Kante. |
| 10 · Halbgeschwister und Ahnenimplex | SQL-Projektion für Halbgeschwister mit bestätigtem Erfassungsstand. Zwei biologische Pfade zur gleichen Vorfahren-ID geprüft. Pfadzählung im kleinen Test-DAG, rekursiver Zustandsausschnitt für die Leseabfrage. |
| 11 · Historische Datumswerte | Julianischer Schalttag mit unverändertem Original, gregorianische Projektion, hebräisches Monatsfragment, offene Grenzen. Inkonsistente Komponenten und vertauschte Suchgrenzen abgewiesen. |
| 12 · Wechselnde Ortszugehörigkeit | Verschiedene Verwaltungsbezüge vor und nach einer Zeitgrenze, historischer Ortsname und unaufgelöster Wortlaut. Die zeitliche Überlappungs- und Zyklusprüfung folgt in Go. |
| 13 · Wiederverwendbare Fundstelle | Ein Beleg stützt Datum und Ort. Eine andere Fundstelle stützt die zweite Variante und widerspricht der ersten. Unpassende Transkriptionsfassung und Aufbewahrung abgewiesen. |
| 14 · Datenisolation | Projektfremde Belegpaare, Elternperson, Aliasziel, Notizlink und Fokus abgewiesen. Gleiche GEDCOM-XREF in zwei getrennten Importen erlaubt, Doppel-XREF im selben Lauf abgewiesen. Auch unzulässige UUID und angehängtes NUL werden abgewiesen. |
| 15 · Löschschutz | Referenzierte Person, Quelle, Fundstelle, Aussage, Belegverknüpfung und Medium geschützt. Versuche, Audit oder Redirects am Besitzweg vorbei umzuschreiben bzw. zu löschen, abgewiesen. |
| 16 · Personenmerge | Relationale Schritte für zwei Geburtsanker mit konkurrierenden Aussagen, Befundgruppe, Beleg, Importkennung, Forschungsnotiz und Fokus. Namens- und Elternfrage mit den bisherigen Aussage-IDs verschieben. SQLite aktualisiert die gespiegelten Fragebezüge und weist einen unabhängigen Schreibversuch auf einen inkonsistenten Bezug ab. Älteren Alias direkt umbiegen, neue Alt-ID auflösen und aktive Aliasquellen, fremde Aliasziele und Alias-Ketten abweisen. Diese Fixture belegt die Transaktionsoperationen, sie implementiert keine Merge-Vorschau. |
| 17 · Rollback | Nach einem gelungenen Wechsel innerhalb derselben Transaktion einen zyklischen Wechsel versuchen. Gesamte Transaktion zurückrollen und ursprüngliche Auswahl danach lesen. |
| 18 · Projektlöschung | Gefüllte Projekte mit Forschung, Medienmetadaten, Links sowie Audit und Alias kaskadieren vollständig. Test durchläuft automatisch alle projektbezogenen Tabellen. Daten des zweiten Projekts und Installationsbenutzer bleiben vorhanden. |
| Weitere DB-Prüfungen | Up, wiederholtes Up, abgewiesenes Down mit Daten, Down auf leerem Testbestand, anschließendes Up. STRICT, FK-Konfiguration, SQLite-Single-Writer mit WAL und paralleler Leseverbindung. `PRAGMA integrity_check` liefert `ok`. `PRAGMA foreign_key_check` liefert keine Zeilen. |

Die Tests verifizieren Datenbankgarantien und ausgewählte Leseprojektionen. Produktive Anwendungsschichten bleiben insbesondere für Kalenderarithmetik, zeitabhängige Ortszyklen, Ownership und Zugriffsrechte, Erfassungsstand nach Auswahländerungen, fachliche Dubletten, Merge-Vorschau und Revisionslogik, Import-/Exportregeln, Dateiverarbeitung sowie Backup/Restore zuständig. [Matrix aller Schichten](relational-data-model.md#aufteilung-der-invarianten)

## Abfragekosten

Die Schreibprüfung verwendet `CROSS JOIN` innerhalb der rekursiven CTE, damit SQLite für die jeweils erreichte Person die ausgehenden Kanten im Index sucht. In einem Vorlauf mit SQLite 3.50.3 benötigte der synthetische Aufbau mit 5.000 Personen und frei gewählter Join-Reihenfolge 38,17 s. Mit der geänderten Join-Reihenfolge und dem angepasst sortierten Frageindex benötigte dieselbe Fixture mit dieser Engine 1,30 s. Das sind End-to-End-Zeiten für das Laden und Analysieren der Fixture und keine isolierten Trigger-Mikrobenchmarks. Der Ausführungsplan der alten Triggerform enthielt nur den Projektfilter und eine Untergrenze am Elternindex. Nach der Korrektur nutzt er die konkrete Eltern-ID als Gleichheitsbedingung.

Die Namen verwenden eine binär sortierte, später in Go Unicode-normalisierte Suchprojektion. Die Messung sucht nach dem Anfang einer aktiven Namensform mit einem halb offenen Präfixintervall. Substring, Suche nach einem inneren Wort und sprachspezifische Sortierung sind mögliche spätere API-/Suchanforderungen. Personenliste und Quellenübersicht verwenden stabile Cursor. Die Prüfprojektion für Namenssuche begrenzt die Trefferzahl. Die normale Zeitleiste sortiert die betroffenen Zeilen nach optionaler Suchzeit und UUID. Für ein öffentliches größeres Zeitachsenfenster wäre ein Kurspunkt mit Richtung oder Datumsintervall zu wählen. Das Traversierungsbudget begrenzt ausgegebene Zustände. Ein Knoten mit sehr vielen direkten Kanten kann trotzdem eine größere Zwischenmenge erzeugen.

Die Messung verwendet `EXPLAIN QUERY PLAN` auf denselben Statement-Texten und Parametern wie im Test, nach `ANALYZE`. Laufzeitmessungen sind Mediane aus 21 warmen Einzelabfragen nach einem Einlauflauf. Sie umfassen Treiber und das Materialisieren sämtlicher Ergebniszeilen. Größen sind die Hauptdateien nach abgeschlossenem Commit, ANALYZE und WAL-Checkpoint. Das synthetische Muster enthält mehrere Namensformen, Belege, alternative Datumswerte, Notizen, Episoden, Befundgruppen und einen verzweigten DAG. Der Test fährt eine Instanz mit einer Messverbindung. Die Zahlen sind keine Produktions- oder Kaltstartmessungen.

### Messlauf mit SQLite 3.54.1

| Personen | Aussagen | Elternkanten | Fundstellen | Bewertungen | Notizen | SQLite-Datei | Laden und ANALYZE |
| ---: | ---: | ---: | ---: | ---: | ---: | ---: | ---: |
| 100 | 408 | 148 | 100 | 120 | 10 | 1,84 MiB | 28 ms |
| 5.000 | 20.498 | 7.498 | 5.000 | 6.000 | 500 | 46,72 MiB | 1,011 s |
| 50.000 | 204.998 | 74.998 | 50.000 | 60.000 | 5.000 | 461,55 MiB | 15,694 s |

| Abfrage | 100 Personen | 5.000 Personen | 50.000 Personen |
| --- | ---: | ---: | ---: |
| `ListPersons` | 88 µs · 50 | 78 µs · 50 | 83 µs · 50 |
| `SearchPersons` | 105 µs · 5 | 842 µs · 50 | 9,993 ms · 50 |
| `PreferredLifeFacts` | 325 µs · 1 | 233 µs · 1 | 245 µs · 1 |
| `ListQuestionAssertions` | 55 µs · 2 | 52 µs · 2 | 53 µs · 2 |
| `ListFamilyMembers` | 67 µs · 1 | 64 µs · 1 | 64 µs · 1 |
| `ListPartnershipEpisodes` | 66 µs · 1 | 59 µs · 1 | 62 µs · 1 |
| `ListParents` | 41 µs · 2 | 36 µs · 2 | 38 µs · 2 |
| `ListChildren` | 43 µs · 3 | 39 µs · 3 | 40 µs · 3 |
| `ListBiologicalSiblings` | 308 µs · 2 | 263 µs · 2 | 267 µs · 2 |
| `ListAncestors` | 92 µs · 12 | 101 µs · 24 | 107 µs · 25 |
| `ListDescendants` | 395 µs · 157 | 1,913 ms · 513 | 2,043 ms · 513 |
| `ListAssertionEvidence` | 64 µs · 1 | 59 µs · 1 | 58 µs · 1 |
| `ListEventReports` | 86 µs · 1 | 81 µs · 1 | 80 µs · 1 |
| `ListPersonTimeline` | 337 µs · 1 | 323 µs · 1 | 319 µs · 1 |
| `ListSources` | 47 µs · 10 | 111 µs · 50 | 113 µs · 50 |
| `ListResearchNotes` | 26 µs · 10 | 52 µs · 50 | 53 µs · 50 |

Je Zelle stehen Median und Zahl der gelesenen Ergebniszeilen. Beim Nachfahrenausschnitt liegt das Testbudget bei 513 Zuständen.

### Beobachtete Indexpfade bei 50.000 Personen

| Zugriff | Ausführungsplan und Kosten |
| --- | --- |
| Personenliste | Projekt und UUID-Cursor über den abdeckenden eindeutigen Personenindex. Anzeigename per partiellem Index `assertions_one_display_name`. |
| Namenssuche | Bereichssuche auf `assertions_name_search`, danach Personen- und Anzeigenamensschlüssel. `DISTINCT` und ID-Sortierung verwenden temporäre B-Trees. Der selektierte Präfix trifft in der größten Fixture rund 2.500 Namensformen, die vor Anwendung des Limits als Kandidaten anfallen. |
| Lebensdaten | `events_by_person`, je Feld `questions_by_event` und Index der Frageauswahl, anschließend projektbezogener Zugriff auf `historical_dates`. |
| Eltern, Kinder und Geschwister | `parent_edges_by_child` und `parent_edges_by_parent` für direkte Abfragen. Die Geschwisterabfrage kombiniert beide Richtungen und gruppiert die Kandidaten. |
| Rekursion | Fokus per Projektschlüssel, je Zustand Kind- bzw. Elternindex. SQLite verwendet je nach Abfrage `parent_edges_by_child`, `parent_edges_by_parent` oder den allgemeinen Index `assertions_person_value` mit exakter Eltern-ID. |
| Beleg und Befundgruppe | Belegpaar über den Primärschlüssel. Fundstelle und Quelle über eindeutige Projektschlüssel. `reports_by_event` begrenzt Gruppen, dann Gruppenmitglied und vorhandenes Belegpaar per Schlüssel. |
| Zeitleiste | Indexierter Personen- bzw. Beteiligungsbezug, temporäre Deduplikation der Ereignisse, indizierte Faktprojektion und temporäre Sortierung. Die gemessene Person hat eine Zeitleistenzeile. Dieser Fall misst keine dichten Einzelbiografien. |
| Quellenübersicht | Tupelbereich auf `sources_by_title`. Belegzahl je gefundener Quelle per abdeckendem `citations_by_source`. |

### FTS5

Die Testdatenbank prüft FTS5 mit `unicode61 remove_diacritics 2` und Präfixsuche. Bei »Änne« trifft `anne*`, bei »Müller« trifft `muller`, während »Straße« und `strasse` in diesem Tokenizer unterschiedlich bleiben. Eine spätere globale Suche über Namen, Quellen, Orte und Forschungsnotizen kann ein projektspezifisches Suchdokument mit mehreren Textfeldern materialisieren. Projektgrenzen gehören in jede Trefferausgabe und der Index braucht eine nachprüfbare Aktualisierung und Löschung. Die tatsächliche Mehrfeldsuche, Abfragegrammatik und sprachliche Normalisierung sind künftig zu testen. sqlc 1.32.0 akzeptierte in einem separaten Probe-Schema die spaltenbezogene Form `name MATCH …`, meldete beim tabellenbezogenen `search_probe MATCH …` aber eine unbekannte Spalte. Eine Mehrfeldsuche muss deshalb später auch gegen den konkreten generierten oder handgeschriebenen SQL-Pfad geprüft werden. Das Initialschema bleibt bei indizierter Präfixsuche. [SQLite FTS5](https://sqlite.org/fts5.html)

### UUID-Kodierung

Die isolierte Vergleichstabelle hält 50.000 identische Schlüsselwerte und Namen. In beiden Formen liegen ein Primärschlüssel, ein eindeutiger Projekt-ID-Verbund und ein Suchindex mit Projekt, Name und ID vor. Die von `dbstat` gemessenen Seiten enthalten die Schlüsselwerte, B-Tree-Metadaten und freie Positionen. Der BLOB-Zugriff des Vergleichs bindet einen kanonischen Textwert und wandelt ihn in der Abfrage zur einfach reproduzierbaren Binärform um. Ein späterer Go-BLOB-Client würde direkt 16 Bytes binden.

| B-Tree-Seiten bei 50.000 UUIDs | TEXT | BLOB |
| --- | ---: | ---: |
| Tabelle | 4,56 MiB | 2,64 MiB |
| Primärschlüssel | 2,44 MiB | 1,34 MiB |
| Projekt+ID | 4,48 MiB | 2,27 MiB |
| Projekt+Name+ID | 5,20 MiB | 3,03 MiB |
| Summe | 16,67 MiB | 9,27 MiB |
| Warmer Schlüsselzugriff | 8 µs | 11 µs |

BLOB beansprucht in diesem isolierten Vergleich 44 % weniger Seitenplatz. Der Einzelzugriff ist wegen Messrauschen und der BLOB-Konversion im SQL kein belastbarer Geschwindigkeitsvergleich.

## Produktive Personenabfragen in Etappe 4.4

Die Messung verwendet die produktiven SQL-Statements aus [person_projections.sql](../apps/api/internal/database/queries/person_projections.sql). SQLite 3.54.1 lief unter Go 1.26.12 mit `CGO_ENABLED=0` auf macOS 26.6 (arm64). Die synthetische Verteilung enthält zehn Prozent unbenannte Personen, 20 Namenspräfixklassen, Geburtsanker für jede zweite Person, Ortsbezug und Datumsfrage für jede vierte Person sowie ausdrücklich unbekannte Daten für jede achte Person. Gemessen wurden 21 warme Ausführungen einschließlich Row-Scan nach `ANALYZE`. Das Seitenlimit im SQL beträgt 51 inklusive Fortsetzungsmarker. Die Messung erfasst weder HTTP noch die nachgelagerte Batch-Anreicherung.

| Produktive Abfrage, Median in ms | 100 Personen | 5.000 Personen | 50.000 Personen |
| --- | ---: | ---: | ---: |
| UUID, erste Seite | 1,010 | 0,795 | 0,824 |
| UUID, Seite ab 50 | 0,842 | 0,850 | 0,857 |
| Sichtbarer Name | 1,011 | 26,761 | 220,851 |
| Indizierter Präfix und sichtbarer Name | 0,933 | 11,985 | 42,270 |
| UUID und Geburtsort | 2,108 | 2,700 | 1,446 |
| UUID und fehlendes Geburtsdatum | 1,222 | 2,342 | 1,045 |
| Sichtbarer Name, Geburtsort und fehlendes Datum | 2,252 | 46,414 | 358,001 |
| SQLite-Dateigröße in Bytes nach WAL-Checkpoint | 1.191.936 | 15.130.624 | 143.372.288 |

Der endgültige Lauf lief parallel zur Regression und schwankte stärker. In der vorangehenden vergleichbaren Einzelmessung sank die UUID-Seite bei 50.000 Personen von 183,841 auf 0,735 ms durch das Verschieben der Seitengrenze vor den Namenslookup. Der Median der Namenssortierung lag dort bei 189,921 ms und der kombinierte Namens-/Geburtsfilter bei 305,685 ms.

`EXPLAIN QUERY PLAN` zeigte beim UUID-Pfad `MATERIALIZE page` und einen Bereichszugriff über `sqlite_autoindex_persons_2 (project_id=? AND id>?)`. Die Namenspräfix-Suche benutzt `assertions_name_search (project_id=? AND search_key>? AND search_key<?)`. Namen kommen aus `questions_by_person` und `assertions_by_question`. Geburtsfilter benutzen `events_by_person`, `questions_by_event` und `assertions_by_question` für die bevorzugten Werte. Die Namensreihenfolge benötigt einen temporären B-Baum über die gefilterten Personen. Alle drei Fixtures meldeten `integrity_check=ok` und leere Fremdschlüsselprüfungen.

Es wurde kein Index ergänzt. Damit fallen für die Verbesserung des UUID-Pfads weder zusätzliche Indexseiten noch Indexschreibvorgänge an. Schema 4 speichert einen Inhaltsstatus und aktualisiert ihn bei der ersten Auswertung, Auswahl oder Belegung. Ein dauerhaft materialisierter Namenssortierschlüssel hätte zusätzliche Schreibkosten. Die Messung weist die Größenordnung der gegenwärtigen Namenssortierung aus. Der Präfixpfad liefert `search_too_broad` oberhalb von 50.000 passenden Namensaussagen.

```sh
cd apps/api
RADIX_PEOPLE_BENCH=1 GOTOOLCHAIN=go1.26.12 CGO_ENABLED=0 go test -count=1 -v ./internal/database -run '^TestProductionPersonQueryPlans$'
```

## Produktive Familienabfragen in Etappe 4.5

`RADIX_FAMILY_BENCH=1 CGO_ENABLED=0 go test -count=1 -v ./internal/database -run '^TestProductionFamilyQueryPlans$'` aus `apps/api` erzeugt Datenbanken mit 100, 5.000 und 50.000 Personen und führt `ANALYZE` aus. Die synthetischen Familienzweige enthalten biologische Geschwister, Adoptionen, soziale Kanten, wiederholte Episoden und zwei Abstammungswege zu gemeinsamen Vorfahren. Je 100 Zehnergruppen entsteht ein mehrgenerationiger verbundener Teilgraph. Der größte Bestand umfasst 20.000 Verbände, 25.000 Episoden und knapp 70.000 bevorzugte Elternkanten. Die Datenbanken belegten 1.798.144, 45.133.824 und 444.719.104 Bytes. Die Messung läuft in Go 1.26.12 mit SQLite 3.54.1 über modernc.org/sqlite auf macOS arm64. Werte sind warme Mediane aus 21 Ausführungen einschließlich Scan und Aufbereitung der SQL-Zeilen. Die HTTP-Projektion und JSON-Serialisierung kommen zusätzlich hinzu.

| SQL-Probe | 100 | 5.000 | 50.000 |
| --- | ---: | ---: | ---: |
| Familienseite, bis 31 Zeilen | 0,757 ms | 0,748 ms | 0,690 ms |
| Familiennamen mit Heiratsfilter, mittlere UUID-Seite | 0,896 ms | 0,943 ms | 0,894 ms |
| Fehlender Namenspräfix, je bis 256 Kandidaten | 1,466 ms | 5,145 ms | 5,016 ms |
| Verbände einer Person über fünf indizierte Zweige | 0,446 ms | 0,451 ms | 0,423 ms |
| Mitgliedschaften nach Rolle und Person | 0,274 ms | 0,114 ms | 0,107 ms |
| Elternschaftskontexte mit Alternativen | 0,106 ms | 0,102 ms | 0,096 ms |
| Episoden mit Heiratsstatus | 0,145 ms | 0,150 ms | 0,139 ms |
| Bevorzugte Eltern | 0,039 ms | 0,039 ms | 0,037 ms |
| Bevorzugte Kinder | 0,041 ms | 0,041 ms | 0,039 ms |
| Geschwister mit Vollständigkeitsprüfung | 0,732 ms | 0,303 ms | 0,281 ms |
| DAG-Erreichbarkeit, getroffen | 0,139 ms | 1,250 ms | 1,291 ms |
| DAG-Erreichbarkeit, ausgeschöpft | 0,138 ms | 1,385 ms | 1,293 ms |
| Diagnoseabfrage, eine BFS-Schicht mit vier Kanten | 0,051 ms | 0,073 ms | 0,048 ms |

`EXPLAIN QUERY PLAN` zeigt folgende Zugriffe im 50.000er-Datensatz.

| Projektion | Relevante Zugriffe |
| --- | --- |
| Familienseite und Präfix | Keyset über `sqlite_autoindex_families_2`. Einstieg über `assertions_family_value` und `episodes_by_family`, Namensfragen lokal je verknüpfter Person über `questions_by_person` und Varianten über `assertions_by_question`. Beim früheren Präfixplan über `assertions_name_search` je Familie lag die breite mittlere Seite bei 91,597 ms. Der aktuelle Plan normalisiert Familienlabels für die begrenzten Kandidaten in Go. |
| Verbände einer Person | Familienmitgliedschaft und Kindkontext über `questions_by_person`, erster Partner oder Elternteil über `assertions_person_value`, zweiter Partner über `assertions_second_partner`. SQLite dedupliziert die Verbands-IDs mit temporären Sortierstrukturen. |
| Mitgliedschaft und Elternschaftskontext | `assertions_family_value` plus temporäre Sortierung pro Verband für Mitgliedschaften. `parentage_context_by_family` bedient den Keyset für Kontexte, die jeweilige Aussage folgt über den Projektschlüssel. |
| Episoden und Heiratsstatus | `episodes_by_family` und `questions_by_episode`, Vorkommen über `events_by_episode`, `questions_by_event` und `assertions_by_question`. |
| Eltern, Kinder und Geschwister | `parent_edges_by_child`, `parent_edges_by_parent` und `assertions_person_value`. Bei Geschwistern folgt die Aggregation gemeinsamer Eltern und punktueller Zugriff auf Vollständigkeitspräferenzen. |
| Erreichbarkeit und Diagnose | `assertions_person_value` mit Projekt und Vorgängerknoten, rekursive Deduplikation nach Person. Dieselbe Indexrichtung bedient die gebündelte Diagnose pro Schicht. |

Die Familiennamenssuche kann bei seltenen Treffern viele Kandidaten prüfen. Sie liest dafür Blöcke von höchstens 256 und antwortet mit `search_too_broad`, falls unter 50.000 Kandidaten keine eindeutige Seite feststeht. Der Heiratsfilter kann bei wenigen Treffern viele Episoden prüfen. Mitgliedschaftsseiten mit vielen Rollen und Geschwisterseiten mit sehr vielen Kindern eines Elternteils benötigen zusätzliche Sortier- bzw. Aggregationsarbeit vor dem Seitenlimit. Die DAG-Prüfung wächst mit dem erreichbaren Teilgraphen. Bei einem Konflikt wächst die Pfadsuche zusätzlich mit dessen Breite und Tiefe. Ein HTTP-Test mit 205 Personen bestätigt die gerichtete Pfadfolge und die Obergrenze von 200 Diagnosekanten. Die gezeigten Messungen belegen für diese Profile keinen Bedarf an weiteren Indizes. Die Namenssortierung und kombinierten Personenfilter aus 4.4 bleiben ein Optimierungspunkt für Etappe 4.10.

## Produktive Ereignis- und Ortsabfragen in Etappe 4.6

```sh
cd apps/api
RADIX_EVENT_BENCH=1 CGO_ENABLED=0 go test -count=1 -v ./internal/database -run '^TestProductionEventQueryPlans$'
```

Der Test verwendet die produktiven SQL-Statements aus dem Repository mit gebundenen Parametern, eine temporäre SQLite-Datei, `ANALYZE`, WAL-Checkpoint und je 21 warme Ausführungen. Gemessen wurde auf macOS arm64 mit Go 1.26.12 und modernc SQLite 3.54.1. Die Datensätze enthalten eine Geburt je Person, Wohnorte, zusätzliche Ereignisse für eine stärker belegte Person, Familien- und Episodenereignisse, explizite Beteiligungen, fehlende Datierungen, gemeinsam referenzierte Orte und drei Namensformen je Ort.

| Umfang | 100 Personen | 5.000 Personen | 50.000 Personen |
| --- | ---: | ---: | ---: |
| Ereignisanker | 185 | 7.290 | 72.540 |
| Ortsidentitäten / Namen | 20 / 60 | 1.000 / 3.000 | 10.000 / 30.000 |
| Historische Datumswerte | 90 | 4.500 | 45.000 |
| SQLite-Datei | 1.466.368 B | 25.014.272 B | 242.327.552 B |
| Datenanlage, Analyse und Checkpoint | 22 ms | 476 ms | 5,537 s |

| Abfrage | 100 | 5.000 | 50.000 | Plan beim größten Bestand |
| --- | ---: | ---: | ---: | --- |
| Projektweite Ereignisseite | 1,025 ms | 18,948 ms | 214,946 ms | Projektindex, schmale materialisierte Seite und temporärer Sortierbaum |
| Ereignisse mit Typfilter Geburt | 0,875 ms | 16,158 ms | 179,927 ms | Typfilter vor Datumsjoins, materialisierte Seite |
| Direkt am Familienverband | 0,512 ms | 0,517 ms | 0,522 ms | `events_by_family` |
| Heirat am Episodenanker | 0,575 ms | 0,515 ms | 0,555 ms | `events_by_episode` |
| Personenzeitleiste mit 31 Zeilen | 0,623 ms | 0,535 ms | 0,582 ms | `events_by_person`, `assertions_person_value`, deduplizierte Kandidaten |
| Familienprofil-Ereignisvorschau | 0,434 ms | 0,359 ms | 0,373 ms | `events_by_family`, `episodes_by_family`, `events_by_episode` |
| Historischer Ortspräfix, häufig | 0,115 ms | 0,122 ms | 0,137 ms | `place_names_by_place` für die UUID-begrenzte breite Seite |
| Historischer Ortspräfix, seltener Treffer | 0,077 ms | 0,057 ms | 0,063 ms | Range-Scan auf `place_names_search` |
| Ortsnamensseite | 0,042 ms | 0,035 ms | 0,037 ms | `place_names_by_place` |
| Ortsseite ohne Suche | 0,031 ms | 0,032 ms | 0,034 ms | Projekt/UUID-Schlüssel |
| Anzeigenamen für zwei Orte | 0,051 ms | 0,039 ms | 0,040 ms | Orts-PK und `place_names_by_place` |
| Ortslöschschutz, 23 Bezüge | 0,197 ms | 0,157 ms | 0,170 ms | Orts-, Aussage-, Hierarchie- und Kontextindizes |
| Ereignislöschschutz, zwei Bezüge | 0,111 ms | 0,100 ms | 0,102 ms | `questions_by_event`, `reports_by_event`, Kontextindizes |
| Bevorzugte Lebensdaten für zwei Personen | 0,247 ms | 0,232 ms | 0,229 ms | Lebensanker-, Fragen-, Aussage- und Datumsschlüssel |

Die erste SQL-Fassung benötigte für die projektweite Seite im 50.000er Bestand 394,562 ms. Die finale Fassung sortiert nur UUID und bevorzugten Tag für die Kandidaten, grenzt die Seite in SQLite ein und ergänzt die vollständigen Feldwerte danach. Der globale Sortieraufwand wächst mit der Zahl der Ereignisanker, da die Projektpräferenz über mehrere Tabellen aufgelöst wird. Keyset-Cursor begrenzen Speicher und Antwortgröße, ein globaler Sortierindex wird in dieser Etappe nicht vorausgesetzt. Batchprojektionen für Namensformen, Alternativen, Beleganzahl und Befundherkunft sind nach der Seite begrenzt. Die SQL-Zeiten enthalten weder HTTP/JSON noch den Aufbau von sehr großen Forschungsvorschauen. Die gemessene Person hat über 31 relevante Anker. Sammlungen mit außergewöhnlich vielen Ereignisbeteiligungen, Varianten oder Fundstellen können mehr Arbeit pro Objekt verursachen.

Der Query-Plan für seltene Namensformen nutzt die vorhandene Suchrange. Die breiten Präfixe können in UUID-Reihenfolge früh abbrechen. Die drei Integritätsprüfungen ergaben jeweils `integrity_check=ok` und keine Fremdschlüsselverletzungen. Etappe 4.6 verwendet die bestehenden Indizes.

## Produktive Quellenabfragen in Etappe 4.7

`TestProductionSourceQueryPlans` liest die produktiven SQL-Definitionen, prüft erwartete Zeilenzahlen und erfasst je Abfrage den Median aus 21 warmen Läufen nach einem Aufwärmlauf. Der Test zeigt die vollständigen `EXPLAIN QUERY PLAN`-Ausgaben für den größten Bestand. Gemessen wurde unter macOS arm64 mit CGO-freiem Go 1.26.12 und SQLite 3.54.1. Die erste Reihe läuft ohne `ANALYZE` wie eine frisch migrierte produktive Datenbank. Die Vergleichsreihe baut SQLite-Statistiken auf.

```sh
RADIX_SOURCE_BENCH=1 RADIX_SOURCE_NO_ANALYZE=1 CGO_ENABLED=0 go -C apps/api test -count=1 -v ./internal/database -run '^TestProductionSourceQueryPlans$'
RADIX_SOURCE_BENCH=1 CGO_ENABLED=0 go -C apps/api test -count=1 -v ./internal/database -run '^TestProductionSourceQueryPlans$'
```

| Personen | Quellen | Fundstellen | Transkriptionen | Belegzuordnungen | Befundgruppen | Zitatkontexte | SQLite ohne Statistik |
| ---: | ---: | ---: | ---: | ---: | ---: | ---: | ---: |
| 100 | 5 | 200 | 100 | 400 | 10 | 100 | 1.716.224 Bytes |
| 5.000 | 201 | 10.000 | 5.000 | 20.000 | 500 | 5.000 | 44.437.504 Bytes |
| 50.000 | 2.001 | 100.000 | 50.000 | 200.000 | 5.000 | 50.000 | 438.603.776 Bytes |

Je Person entstehen zwei Fundstellen, zwei Aussagen zum Geburtsereignis, gerichtete Belege und ein Kontext. Jede zehnte Person hat einen gemeinsamen Befund mit zwei Mitgliedern. Die größte Quelle enthält 60.001 Fundstellen. Die stark wiederverwendete Fundstelle hat 50.001 Aussagezuordnungen. Die Messungen umfassen kleine und große inverse Mengen sowie das Ende stark belegter Seitenfolgen.

| SQL-Abfrage | 100 | 5.000 | 50.000 | 50.000 mit Statistik |
| --- | ---: | ---: | ---: | ---: |
| Quellenliste nach Titel und UUID | 25 µs | 34 µs | 37 µs | 37 µs |
| Kandidatenblock der Präfixsuche | 25 µs | 101 µs | 129 µs | 129 µs |
| Quellenprojektion mit Fundstellenzahlen | 29 µs | 318 µs | 4,983 ms | 5,411 ms |
| Quellendetailzähler | 27 µs | 324 µs | 4,995 ms | 5,221 ms |
| Fundstellen einer üblichen Quelle | 21 µs | 20 µs | 22 µs | 33 µs |
| Fundstellen der großen Quelle | 23 µs | 23 µs | 23 µs | 35 µs |
| Fundstellenprojektion mit Zählern | 57 µs | 299 µs | 4,332 ms | 4,274 ms |
| Belege einer Aussage | 66 µs | 69 µs | 70 µs | 115 µs |
| Aussagen einer üblichen Fundstelle | 61 µs | 60 µs | 62 µs | 85 µs |
| Aussagen der stark belegten Fundstelle | 79 µs | 81 µs | 86 µs | 105 µs |
| Letzte Seite der stark belegten Fundstelle | 56 µs | 58 µs | 61 µs | 82 µs |
| Letzte Seite der großen Quelle | 17 µs | 18 µs | 18 µs | 31 µs |
| Transkriptionsseite | 23 µs | 24 µs | 25 µs | 35 µs |
| Zitatkontextseite | 43 µs | 43 µs | 45 µs | 57 µs |
| Fundstellen nach Personenkontext | 484 µs | 480 µs | 486 µs | 611 µs |
| Deduplizierte Personenfundstellen | 217 µs | 219 µs | 223 µs | 303 µs |
| Forschungszähler eines Ereignisses | 63 µs | 67 µs | 71 µs | 151 µs |
| Löschblocker einer Quelle | 107 µs | 106 µs | 112 µs | 190 µs |
| Löschblocker einer Fundstelle | 93 µs | 133 µs | 507 µs | 192 µs |
| Löschblocker einer Transkription | 28 µs | 32 µs | 30 µs | 67 µs |
| Befundblocker eines Belegpaars | 11 µs | 13 µs | 13 µs | 20 µs |

| Abfragepfad | Beobachteter Plan und Skalierung |
| --- | --- |
| Quellenliste und Details | `sources_by_title` liest das Titel-/UUID-Intervall. Die Zähler werden erst für die Seite berechnet. Für die Textsuche normalisiert Go Kandidaten in 256er-Blöcken. Gemessen ist die SQL-Kandidatenabfrage, ohne Go-Normalisierung und HTTP-Laufzeit. Das Suchbudget ist 50.000 Kandidaten je Anfrage. |
| Fundstellen nach Quelle und Aussagen nach Fundstelle | `citations_by_source_id` und `evidence_by_citation_assertion` liefern die Seitenreihenfolge direkt aus dem Index. Ohne die Änderungen benötigten die entsprechenden normalen Abfragen bei 5.000 Personen 2,451 ms und 3,092 ms. Mit Schema 6 lagen sie bei 20 µs und 60 µs. Bei 50.000 Personen wächst die Datei gegenüber der Vergleichsreihe mit Statistiken von 398.028.800 auf 438.812.672 Bytes. |
| Kontext, Personenfundstellen und Ereignisforschung | Die Suche beginnt an den vorhandenen typisierten Kontext- und Ankerindizes. Die Belege werden per Aussage-Primärschlüssel zugeordnet. Temporäre SQLite-Bäume deduplizieren und ordnen Treffer des jeweiligen Fachbezugs. Der frühe Baseline-Lauf ohne Statistik erreichte beim unoptimierten Kontextpfad das Testzeitlimit. Beide finalen Messreihen bestanden vollständig. |
| Löschschutz | Begrenzte Referenzpfade verwenden die vorhandenen Projekt- und Zielindizes. Die häufigsten Zweige prüfen vor der Zusammenführung höchstens 51 passende UUIDs. Der Befundschutz sucht über `report_members_by_evidence`. Der Löschschutz für Transkriptionen nutzt `evidence_by_citation` und `reports_by_citation`. |
| Zähler und Datenmenge im Einzelfall | Seiten übertragen höchstens 100 Elemente. Ein exakter Zähler läuft über alle Links des betreffenden Objekts, etwa 60.001 Fundstellen eines Bandes oder 50.001 Belege derselben Fundstelle. Die Kosten einer stark verknüpften Person hängen von ihrer eigenen Treffer- und Deduplizierungsmenge ab. |

Alle sechs Datenbanken bestanden `PRAGMA integrity_check` und `PRAGMA foreign_key_check`. Der produktive Start liest und aktualisiert Schema 5 → 6 separat im Migrationstest. [Operationsmatrix](audit/stage-4.7-operations.md)

## Backend-MVP-Messreihe in Etappe 4.10

Gemessen am 2. Januar 2027 auf macOS arm64 mit Go 1.26.12, `CGO_ENABLED=0` und modernc SQLite 3.54.1. Alle Daten sind synthetisch. Die drei SQL-Fixtures für Personen, Ereignisse und Familien haben je 100, 5.000 und 50.000 Personen und verwenden die aus dem Repository gelesenen Statement-Texte. Nach Commit und `ANALYZE` lief ein Aufwärmlauf, anschließend 21 vollständig konsumierte Abfragen über jeweils eine Datenbankverbindung. Der HTTP-Messlauf verwendet frische Datenbanken ohne `ANALYZE`, den echten Router mit Sitzung, davon einen Aufwärmlauf und sieben wiederholte Reads. Die Messung im Prozess umfasst SQLite, Projektion und JSON-Serialisierung. Sie enthält keine Browser- oder Netzwerkzeit. Die Werte hängen vom Seed, Cache und der Auslastung des Hosts ab.

```sh
CGO_ENABLED=0 RADIX_PEOPLE_BENCH=1 RADIX_EVENT_BENCH=1 RADIX_FAMILY_BENCH=1 \
  go -C apps/api test -v -count=1 ./internal/database -run 'TestProduction(Person|Family|Event)QueryPlans'
CGO_ENABLED=0 RADIX_GRAPH_SEARCH_BENCH=1 \
  go -C apps/api test -v -count=1 ./internal/httpapi -run '^TestGraphSearchScale$'
```

### SQL-Abfragen und Vergleich zum Ausgangsstand

| SQL-Abfrage | 100 | 5.000 | 50.000 | Ausgangsstand 50.000 in 4.10 | Historischer Wert 50.000 |
| --- | ---: | ---: | ---: | ---: | ---: |
| Personen nach UUID, 51 Zeilen | 0,70 ms | 0,87 ms | **0,74 ms** | 1,01 ms | – |
| Personen nach Name, 51 Zeilen | 1,48 ms | 1,78 ms | **1,42 ms** | 417,30 ms | ca. 221 ms |
| Name + Geburtsort + fehlendes Datum | 1,82 ms | 15,60 ms | **144,00 ms** | 1.391,75 ms | ca. 358 ms |
| Namenskandidaten für Projektsuche | 0,09 ms | 0,61 ms | **7,09 ms** | – | – |
| Projektweite chronologische Ereignisseite, 31 Zeilen | 1,21 ms | 25,46 ms | **311,95 ms** | 284,88 ms | ca. 215 ms |
| Personenzeitleiste, 31 Zeilen | 0,66 ms | 0,71 ms | **0,87 ms** | 0,74 ms | ca. 0,58 ms |
| Familienseite, 31 Zeilen | 0,91 ms | 0,98 ms | **0,79 ms** | 0,82 ms | – |
| Chronologische Familienereignisseite | 0,64 ms | 0,70 ms | **0,70 ms** | – | – |
| Graph-Eltern- / Kinderbatch, je 2 Kanten | 0,05 / 0,06 ms | 0,06 / 0,07 ms | **0,04 / 0,05 ms** | – | – |

Die SQL-Ausgangsmessung verwendet die entsprechenden Abfragen vor den Änderungen in 4.10. Die historischen Werte stammen aus getrennten früheren Läufen. Das Verhältnis zwischen Ausgangsmessung und Abschlusslauf ist ein lokaler Vergleich und kein zugesichertes Laufzeitziel.

- **Personen nach UUID.** `MATERIALIZE page` und Bereichszugriff über `sqlite_autoindex_persons_2 (project_id=? AND id>?)`. Die Namensprojektion beginnt nach der Seitengrenze.
- **Personen nach Namen.** Der vorhandene partielle `assertions_name_search` liefert aktive Namensschlüssel indexgeordnet. Der sichtbare Name folgt dem Anzeigenamensvorrang über `questions_by_person` und `assertions_by_question`. `named` materialisiert höchstens eine Seite. `unnamed` füllt verbleibende Plätze und startet nach einem Cursor im unbenannten Bereich nach UUID. Ein abschließender temporärer B-Baum vereinigt die zwei begrenzten Ergebnisse.
- **Kombinierte Filter.** `assertions_by_place` liefert bevorzugte Ortsaussagen. Die Datumsprüfung nutzt `events_by_person`, `questions_by_event`, `assertions_by_question` und den Datums-Fremdschlüssel. Die explizite Verneinung wird direkt geprüft. Davor expandierte dieselbe Abfrage die vollständige `event_facts`-Projektion wiederholt für Ort und Datum. Die Kombination bleibt mit wachsenden Mengen passender Orts- und Datumswerte teurer als die einfache Namensseite.
- **Gemeinsame Personenprojektion.** Die Messung ohne Statistiken zeigte im ersten Graphlauf trotz neun Knoten am 50.000er-Datensatz den 500-ms-Abbruch. Die Nachbarschaftsabfrage endete zuvor in rund 10 ms. Der korrigierte Plan materialisiert eindeutige angeforderte Personen und ermittelt ihre Namensauswahl je Person einmal über indizierte Fragen und Aussagen. Die finalen Graph- und Suchmessungen verwenden diesen Pfad. `PersonDisplayProjection` erzwingt im Einzelprofil dieselbe indizierte Join-Reihenfolge.
- **Globale Suche.** `assertions_name_search (project_id=? AND search_key>? AND search_key<?)` und `place_names_search` begrenzen den Präfixbereich. Die Auswahl des Trefferwortlauts je Identität und der UUID-Seitenschnitt nutzen temporäre Sortierung auf den ermittelten Kandidaten. Explizite Titel und Labels werden projektbezogen in Blöcken von maximal 256 geprüft. Ein gemeinsames Budget von 50.000 Kandidaten begrenzt die Arbeit. 50.001 passende Namensaussagen ergeben reproduzierbar `422 search_too_broad`.
- **Graph.** `SCAN frontier VIRTUAL TABLE INDEX` betrifft nur die übergebenen JSON-IDs. Eltern lesen `parent_edges_by_child`, Kinder je nach Plan `assertions_person_value` oder `parent_edges_by_parent`. Partner verwenden `assertions_person_value` und `assertions_second_partner` in getrennten Zweigen. Die Grenzen werden vor einer SQL-Sortierung angewandt. Die Identität wird in Go dedupliziert. Kantendaten bleiben bei der Deduplizierung erhalten.
- **Projektweite Ereignisseite.** Die Seitenauswahl `MATERIALIZE page` sucht die bevorzugten Vorkommens- und Datumswerte über `questions_by_event`, `assertions_by_question` und `sqlite_autoindex_historical_dates_2`; `USE TEMP B-TREE FOR ORDER BY` bleibt über den chronologischen Kandidaten nötig. Die erweiterte Orts- und Fachprojektion erfolgt erst nach dem Limit. Für eine ablauffeste chronologische Reihenfolge der fachlich auswählbaren Werte wäre eine schreibseitig gepflegte Zeitprojektion mit zusätzlicher Migration erforderlich. Die vorliegenden Messungen zeigen bei Personen- und Familienzeitlinien keinen vergleichbaren Engpass. Die projektweite chronologische Seite bleibt mit rund 0,31 s auf dem größten Prüfbestand ein bekannter Engpass.

Schema 7 und die bestehenden Indizes blieben im Abschlussstand erhalten. Die drei SQL-Fixtures bestanden ihre `integrity_check`- und Fremdschlüsselprüfungen. [Backend-Abschluss und Release-Prüfungen](audit/stage-4.10-acceptance.md)

### HTTP-Ausschnitte und Ressourcenbedarf

| Synthetisches HTTP-Szenario | Median 100 | Median 5.000 | Median 50.000 | Max. 50.000 | JSON bei 50.000 | Go-Allokationen je Anfrage bei 50.000 |
| --- | ---: | ---: | ---: | ---: | ---: | ---: |
| Tiefe Linie, acht Generationen geladen | 2,17 ms | 1,33 ms | 1,87 ms | 2,33 ms | 4.355 B | ca. 78 kB |
| Breiter Fächer mit bis zu 7.000 Kindern, auf 500 Knoten begrenzt | 2,11 ms | 19,26 ms | 32,74 ms | 45,41 ms | 232.671 B | ca. 14,3 MB |
| Dichte Schichten mit gemeinsamen Nachfahren, auf 2.000 Kanten begrenzt | 7,39 ms | 18,44 ms | 28,86 ms | 32,50 ms | 489.501 B | ca. 11,3 MB |
| Zwei Episoden desselben Paares, weitere Partnerschaft, Episode mit einem bekannten Partner | 1,03 ms | 0,92 ms | 1,58 ms | 1,95 ms | 2.016 B | ca. 42 kB |
| Personenprofil mit Namensprojektion und Verbandsvorschau | 3,73 ms | 11,54 ms | 110,38 ms | 178,47 ms | 852 B | ca. 28 kB |
| Globale Suche mit Namenspräfix, bis zu 30 Treffer | 2,27 ms | 2,76 ms | 35,65 ms | 41,18 ms | 7.452 B | ca. 80 kB |

Die Allokationen sind die mittleren während der sieben Requests allokierten Go-Bytes aus `runtime.MemStats.TotalAlloc`, kein gemessener Spitzenbedarf des Prozesses. Hohe Werte beim breiten und dichten Graphen entstehen in den Nachbarzeilen, Zustandssätzen und der JSON-Projektion. Der Test bestätigt eine Verbindung zum Fokus für jeden ausgelieferten Knoten. Die große Release-Fixture mit 50.001 bevorzugten Kanten prüft den kontrollierten `422 graph_too_large`. Die isolierten Funktionsfixtures halten ausdrücklich unbekannte Eltern, zwei unabhängige biologische Pfade zum selben Vorfahren und eine alternative zyklische Hypothese fest. Der Graph enthält ausschließlich bekannte, bevorzugte Kanten. Die Projektion im Profil wird zusätzlich in den Konsistenztests nach Änderungen an Lebensdaten, Namensformen, Ortsbezeichnungen und Porträts geprüft.
