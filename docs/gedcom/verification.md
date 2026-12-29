# Prüfnachweis und Roundtrip-Abnahme

Stand **29. Dezember 2026**, Branch `feat/data-model`, Ausgangscommit `4710274`. Der Übergabestand von Etappe 3.3 umfasst den bereits abgenommenen Browserlauf mit 54 von 54 Tests. Etappe 3.4 ergänzt Dokumente und isolierte Prüfmittel. Datenbankschema, SQL-Abfragen, OpenAPI und produktiver Go-/Frontend-Code sind die bestehende Implementierungsgrundlage.

## Tatsächlich ausgeführt

Die offiziellen Quellen zu 5.5.1 mit Errata, 7.0.18 einschließlich Kapitel 4, dem 5.5.1→7.0-Migrationsleitfaden, Standardtypen und Releasenotes wurden über Webzugriff ausgewertet. Relevante Stellen sind im [Quellenverzeichnis](references.md) und in der [Mapping-Matrix](mapping.md) verknüpft. Die Quellenprüfung ist von Werkzeugläufen und Konzeptregeln getrennt.

| Befehl und Werkzeug | Ergebnis und Grenze |
| --- | --- |
| `node tests/gedcom/independent_validator.cjs /tmp/radix-gedcom-validation` mit Node 24.10.0, **@domorium/validator 2.4.0** | **12 von 12** geprüfte Standard-.ged-Dateien ohne Diagnosen, einschließlich Julianisch, Hebräisch, republikanischem Kalender, 7.0.18, Adoption und Erweiterung. Zwei binär kodierte Standarddateien und zwei absichtlich nicht UTF-8-kodierte Dateien wurden vom String-Validator ausgelassen. Bei den ungültigen Texten fand er falsche Ebenen, fehlende Ziel-XREFs, unbekannte Standardtags, den 7er CHAR-Tag und den 31. Februar. Doppelte XREFs, `CHAR WINDOWS-1252` im 5er Text und `CONC` in 7 erkannte er in diesem Lauf nicht. |
| Erste unabhängige Sondierung mit **@gedcom/validator 0.1.3** | Vorläufer meldete u. a. für `JULIAN 29 FEB 1700` eine gregorianische Datumsanforderung und für 5.5.1-Inline-NOTE einen Pointerfehler. Beide sind gegen die zulässigen Syntaxvarianten der offiziellen Ausgaben geprüft. Der Nachfolger meldet den julianischen Standardwert nicht als Fehler. Die 5er Forschungsdatei nutzt für die vertrauliche Notiz einen gemeinsamen NOTE-Datensatz · die anfängliche Inline-Diagnose gilt dem früheren Entwurf. |
| `python3 tests/gedcom/check_fixtures.py`, Python 3.10.4 und SQLite 3.51.0 der lokalen Python-Laufzeit | 14 Standardtexte, 2 Varianten, 14 absichtlich ungültige Text-/Kodierungsfälle geprüft. Begrenzte lokale Prüfung von Header, Test-XREFs inkl. doppelter und fehlender IDs, Hierarchie, ASCII, UTF-8 strict, UTF-16LE mit BOM und dem konkret verwendeten ANSEL-Diaeresezeichen. Datumskalenderprüfung ergab Julianisch 29.02.1700 = Gregorianisch 11.03.1700. Der Übergang verschiedener Kalendergrenzen und die vollständige ANSEL-Tabelle bleiben Implementierungsarbeit. |
| Gleiche Probe, ZIP und Migration | `gedcom.ged` stimmt mit der Textfixture überein. Prozentkodierter FILE-Verweis, Eintragsnamen, PNG-Bytes und CRC geprüft. Die echte Up-SQL der Goose-Migration erstellt die SQLite-Fachtabellen in einer temporären Datei. Zwei ausgewählte Geburtsblöcke aus der 7er Fixture ergeben einen Geburtsanker, vier Varianten, zwei Befundgruppen und fünf gerichtete Belegpaare. Die bevorzugte Lesesicht kombiniert Datum und Ort aus verschiedenen Gruppen · referenzielle und strukturelle SQLite-Prüfung bestanden. Die Zuordnung zu den Gruppen setzt absichtlich bestätigte Quellenreichweite voraus. |
| `python3 tests/gedcom/binary_fixtures.py` | 8 erzeugte Text-/Bild-/Archivartefakte stimmen bytegenau mit ihren Generatorinputs überein. ZIP-SHA-256 `2e19e2e773764efd3f58c9548f95ea0cea1326670517fa853d2f8f90b71767fd`. `file` identifizierte GIF87a und RGB-PNG, beide 1×1. |
| `GOCACHE=/tmp/radix-go-build go test -count=1 -v tests/gedcom/stream_test.go`, Go 1.26.1 macOS arm64 | Zeilenprobe mit 50.000 Personenmarkern, 100.004 Zeilen und 2.327.820 Bytes aus einer temporären Datei bestanden. Ein überlanger Eingabesatz wird beim konfigurierten Testlimit von 64 KiB abgewiesen. Die Probe enthält weder Grammatikprüfung noch Spool-Index oder Speicherbenchmark. |
| `CGO_ENABLED=0 GOMODCACHE=/tmp/radix-go-mod GOCACHE=/tmp/radix-go-build go test -count=1 -v ./...` und `go vet ./...` mit denselben Variablen in `apps/api` | Bestanden, einschließlich Goose und SQLite 3.54.1 über modernc 1.64.0, Projektionen, FK-/Merge-/Zyklustests und REST 1.0.0 mit 120 Operationen und 42 HTTP-Beispielen. |
| `/tmp/radix-sqlc-1.32/sqlc compile` in `apps/api` | Bestanden mit sqlc 1.32.0. |
| `npm run lint`, `npm run typecheck`, `npm run api:check`, `npm run test`, `npm run build` in `apps/web` | Bestanden mit Node 24.10.0 und npm 11.6.0. **27 von 27** Vitest-Tests. Bekannter Vite-Build-Hinweis zur Direktive `use no memo` in einer bestehenden Abhängigkeit. |
| `git diff --check` und Vergleich der produktiven Pfade mit HEAD | Bestanden. 50 geänderte oder neue Dateien, darunter 35 Fixture-Dateien und zugehörige Metadaten. Lokale Dokumentlinks, Tabellenform, Binärattribute und Sichtbarkeit des vollständigen Fixture-Satzes für Git geprüft. |

Die unabhängigen Prüfpakete liegen nur in `/tmp/radix-gedcom-validation`. Beispiel für Reproduktion mit erreichbarem npm-Register:

```sh
npm install --prefix /tmp/radix-gedcom-validation --ignore-scripts --no-audit --no-fund @domorium/validator@2.4.0
node tests/gedcom/independent_validator.cjs /tmp/radix-gedcom-validation
python3 tests/gedcom/binary_fixtures.py
python3 tests/gedcom/check_fixtures.py
go test -count=1 -v tests/gedcom/stream_test.go
```

Der direkte Shell-Download der Spezifikations-HTML scheiterte am DNS, der offizielle Inhalt war über Webrecherche zugänglich. Der erste npm-Zugriff über Standard-DNS scheiterte ebenfalls. Die temporäre Installation gelang danach über die vorhandene freigegebene npm-Netzkonfiguration. Es wurden keine Bibliotheken ins Produktivmodul übernommen. js-gedcom und GED-inline wurden als Kandidaten recherchiert und hier nicht ausgeführt. Die Prüfläufe erfassten keine 7er Darstellungsprüfung in Fremdprogrammen, keine vollständigen Kanonisierungstests historischer Kalender, keine produktiven Import-/Exportpfade, keine Dateisystem-Crashsimulation und keinen vollständigen GEDCOM-Roundtrip. Da kein Frontend verändert wurde, stammt die Browser-Matrix weiterhin aus der abgenommenen Etappe 3.3. [Entwicklungslog](../development-log.md#prüfprotokoll-der-browser-nachprüfung-für-etappe-33)

## Roundtrip-Kriterien für Etappe 6

**Byteidentität** gilt für archiviertes Original und übernommene Medienbytes sowie optional deterministische wiederholte Ausgabe desselben Snapshots. Ein neues GEDCOM-Dokument kann eine andere XREF-Nummerierung, Zeilentrennung, Headerdaten und Strukturreihenfolge verwenden. **Strukturelle Äquivalenz** lässt solche Änderungen nach kanonischer Sortierung und Zeigerumbenennung zu, erhält aber relevante Baumstruktur, Version, Position gleichartiger Strukturen und Referenztypen. **Semantische Äquivalenz** prüft die genealogische Projektion, zulässige explizite Verluste und Schutz ausgesparter Daten.

| Richtung | Vergleich | Bewusst akzeptierte Einschränkung |
| --- | --- | --- |
| 5.5.1 → Radix → 5.5.1 | Validierte Zielsyntax, gleiche Namensformen, korrekte Rollen, Datum-/Ortspräzision, Quell-/Archiv- und Zitatreichweite, Auflösung aller verbleibenden Zeiger. | Unterschiedliche Kodierung/Fortsetzung, neue XREFs. Abweichende Befunde bleiben privat, im Verlustbericht oder optional als Notiz. |
| 7.0 → Radix → 7.0 | Zusätzlich Name-/TRAN-Reihenfolge, SNOTE, zugelassene Kalender/PHRASE, kompatible Familienrollen und Geltung von NO. | Separate Fachpräferenzen, Wahl ohne Präferenz, neue Objekt-IDs, vorsichtig ausgelassene Fremdstrukturen. |
| 5.5.1 → Radix → 7.0 | DATE- und Textkonversion, NOTE/SNOTE, EXID-Autorität, FILE-/FORM-Unterschied und Umformung zulässiger Namensvarianten. | Unklare Grenzsemantik, unbekannte Kalender, irrelevante Einreichungsmetadaten und herstellerspezifische IDs müssen als Verluste/Transformationen erscheinen. |
| 7.0 → Radix → 5.5.1 | Ziel nach 5.5.1 validieren. Zulässige Name-/Event-/Quellensemantik und alle konkurrierenden/fehlenden Darstellungen ausweisen. | Kein standardisiertes NO, begrenzte nicht traditionelle Paarrollen, SEX X, MEDI/MIME, moderner FilePath und Renderingvarianten. Keine falschen Ersatzinhalte. |
| GEDZIP → Radix → GEDZIP | Root-Stream validieren, alle lokalen FilePaths und Datei-Digests vergleichen. Titel, Medienrolle, Links, Datenschutz und Ablauf bei fehlenden Assets prüfen. | ZIP-Kompression, Eintragsreihenfolge, Pfadkodierung und Dateinamen dürfen mit gleichem Inhalt und sauberer Referenzzuordnung variieren. |
| Radix → GEDCOM → neues Radix-Projekt | Daten gegen die angekündigte Projektion aus dem ersten Radix-Snapshot prüfen. Neue UUIDs, vorhandene fachliche Objektzahl, alternative Pfade und gemeinsame Vorfahren über ID-Isomorphie vergleichen. | Ohne Erweiterung keine Erhaltung von Fachfrage-/Aussage-IDs, Belegbewertungen, Präferenzen je Fachfrage, Befundgruppen, Historie, Importherkunft, Ortsgraph, Projektrollen oder Redirects. |

### Fachlicher Vergleich

- Personen: gleiche ausgetauschte Anzahl und erkennbare Recordidentität über Testschlüssel, kein Personen-Merge aus Dateikennung. Namen: gleiche überlieferte Form, Teile, Sprache, Typen und Reihenfolge, soweit Zielformat sie trägt.
- Familien: kanonischer Personenbezug, zulässige Rollen, Beziehungen pro Kind, eindeutig getrennte Episoden, bewusste Zuordnung wiederkehrender Paare. Stammbäume auf gemeinsame Vorfahren, Halbgeschwisterfälle und ausgeschlossenes Aktivieren von Zyklen prüfen. Die abgeleitete Vollständigkeit darf beim Reimport sinken und muss sachlich sichtbar bleiben.
- Ereignisse und Aussagen: pro Fachanker Projektion vergleichen. Vergleich exakter Datumskomponenten/Qualifikatoren/Grenzen/Kalender, Präzision und Ortswortlaut. Wiederholte echte Ereignisse zählen. Mehrfache BIRT-Schilderungen bleiben ein Anker.
- Quellen und Fundstellen: Quelle, Archiv und Signatur, Locator, Transkription und Zitatreichweite vergleichen. Prüfen, ob ein Zitat erhalten, mehrfach ausgegeben, als Notiz gelöst oder mit Grund ausgelassen wurde. Ein übereinstimmender Text genügt nicht zum Nachweis einer gemeinsamen Fundstellenidentität.
- Medien: Anzahl und SHA-256 der weitergegebenen Dateien sowie jede Verbindung, fehlende Dateien und ZIP-Pfadsemantik. Bei reduziertem Export prüfen, dass das Ausgabeartefakt und ein teilbarer Bericht keine gesperrten Werte enthalten.
- Forschung: Im Zusatzprofil mit eigener Freigabe eindeutige Fragen, Alternativen, gewählte Variante, Richtung/Qualität/Grund und Befundmitgliedschaft als Isomorphie prüfen. Keine implizite Befundgruppe aus übereinstimmendem PAGE.
- Ausgaben zweier Läufe mit identischem Snapshot und gleicher Regelversion vergleichen. Ein bewusster Verlust muss mit dem erwarteten Berichtscode auftreten. Unerwarteter Verlust, falsche Tatsache, kaputter Zeiger oder vertrauliche Ausgabe gilt als Fehler.
- Neue Fehlerfälle bei Dateidaten, Großlast, Budgetüberschreitung und Unterbrechung sowie Absturzfenster vor Dateiveröffentlichung, zwischen Dateiveröffentlichung und DB-Commit und nach DB-Commit durchspielen. Tests verifizieren mehrfachen Wiederanlauf und Projekt-Revisions-/Operationsverhalten. Für ZIP strukturierte Fälle mit abgewiesenen Pfaden, doppelten Einträgen, Dateitypvertuschung und Größenquoten verwenden.
- Interoperabilität mit mindestens einem Referenzprodukt je primärer Version und einer unabhängigen GEDZIP-Anwendung. Versionen, Plattform, Schalter und tatsächliche Differenzen dokumentieren. Daten dürfen den synthetischen Testbestand nicht verlassen, soweit ein Upload/Testkonto nicht ausdrücklich autorisiert ist.

## Dateiliste der Etappe

**Geändert** sind `.gitignore`, `README.md`, `docs/development-log.md` und `docs/gedcom-compatibility.md`. Die Git-Ausnahme ist auf synthetische Fixtures begrenzt. Bestehende Regeln für andere GEDCOM-Dateien gelten weiter.

**Neu** sind `docs/decisions/0010-gedcom-projektion.md`, `docs/decisions/0011-gedcom-import-und-medien.md` und `docs/gedcom/{architecture,mapping,references,semantics,verification}.md`. Die Prüfwerkzeuge sind `tests/gedcom/{binary_fixtures.py,check_fixtures.py,independent_validator.cjs,stream_test.go}`.

**Neue Fixtures** unter [tests/fixtures/gedcom](../../tests/fixtures/gedcom/README.md) mit `.gitattributes` für stabile Text- und Binärdaten:

- `standard/{minimal,families,cycle,research,dates}-{5,7}.ged`, `standard/encoding-{ansel,ascii,utf16le}-5.ged`, `standard/media-bundle-7.{ged,gdz}`, `standard/medien/Blatt 1.png` und `standard/medien/Blatt1.gif`.
- `variants/v55-media-and-id-5.ged` und `variants/v55-continuation-in-v7-7.ged`.
- `invalid/{date,encoding-utf8,hierarchy,unknown-standard-tag,unsupported-encoding,xref-duplicate,xref-missing}-{5,7}.ged`.
- `README.md` im Fixture-Verzeichnis mit Zuordnung aller Fälle und erwarteten Effekten.
