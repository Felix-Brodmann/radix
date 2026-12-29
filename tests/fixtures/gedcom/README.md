# Fiktive GEDCOM-Fixtures · Etappe 3.4

Sämtliche Personen, Stammbäume, Orte, Signaturen, Schriftstücke und Bilddaten sind synthetisch. `example.invalid` kennzeichnet illustrative URIs. Die Suffixe `-5` und `-7` bezeichnen 5.5.1 und 7.0. Die meisten 7-Dateien schreiben `VERS 7.0`, die Datei `dates-7.ged` prüft zusätzlich die Patchangabe 7.0.18. Die Ergebnisse sind Sollwerte für Etappe 6. Tatsächlich ausgeführte Teilschritte stehen im [Prüfprotokoll](../../../docs/gedcom/verification.md).

## Standardstruktur und fachliche Erwartungen

| Dateien in `standard/` | Abgedeckte Fälle, erwarteter Import und erwarteter Exportverlust |
| --- | --- |
| `minimal-5.ged`, `minimal-7.ged` | Eine Person, ein Name, keine Familien, kein erfundenes Geburtsdatum und keine Lückenwarnung für optionale Daten. Zwei Importe in getrennte Projekte ergeben unabhängige interne UUIDs. Wiederholte Bestätigung derselben Operation liefert dasselbe Resultat. |
| `families-5.ged`, `families-7.ged` | Vier Generationsebenen. I1/I2 sind gemeinsame Vorfahren über I3 und I4 sowie I5 und I6. I5/I6 F4 mit Ehe/Scheidung und F6 mit Wiederheirat bleiben zunächst zwei FAM-Kontexte. Prüfvorschlag verbindet sie zu einem Verband mit getrennten Episoden. I5/I14 repräsentieren eine weitere Verbindung mit Kind. I6 hat in F3 nur eine bekannte Elternperson. I7 hat eine belegte F4-Geburtsfamilie, separate Einzeladoption F7 und F8 als angefochtenen Kandidaten. I13 steht in einem Pflegekontext. I7/I8 haben I5 gemeinsam. Ohne Bestätigung biologischer Vollständigkeit heißt die Lesesicht „gemeinsamer Elternteil“. 7 enthält zusätzlich eine kinderlose gleichgeschlechtliche Ehe. Erwartete Warnungen sind F8 ohne Auswahl, Pflegeart-/Rollentiefe und Gruppierung des wiederkehrenden Paars. Die 5-Ausgabe kann gleichgeschlechtliche Slots, alternative Forschungszuordnung, Gültigkeit und Verbandsidentität nicht vollständig projizieren. |
| `cycle-5.ged`, `cycle-7.ged` | Referenziell geschlossen, zwei explizite Geburtskontexte mit zyklischer Anfangshypothese. Kein aktiver Zyklus. Kandidaten im Vorschaukonflikt zeigen, ungewählte Hypothesen und Original erhalten. Keine ungültige Topologie exportieren. |
| `research-5.ged`, `research-7.ged` | Drei Namensformen, fehlende Namen bei I3, ein Geburtsevent mit je zwei konkurrierenden Datums-/Ortsaussagen, zwei Zitate aus einer Quelle, ein Zitat wiederholt am Namen, Archiveintrag und Medienlinks. Kapitel [Forschungsregeln](../../../docs/gedcom/semantics.md) steuert Zuordnung: der Blatt-14-Block belegt beide Werte erst nach bestätigter Reichweite. Prüfung auf Wiederholung ist kein automatischer Zitat-Merge. Mehrfachnotiz mit Umlaut, Ligatur und polnischem Ł. Erweiterung mit Unterstrich, in 7 dokumentierte Beispiel-URI, die Radix nicht interpretiert. Ein fiktiver Fall mit vertraulicher lebender/unklarer Person und Notiz. Kompatible Ausgabe mit einem Geburtsblock, Verlustbericht für Alternativen und Gruppen · reduzierter Export lässt geschützte und unklare Personen sowie sensible Notizen/Dateien aus. |
| `dates-5.ged`, `dates-7.ged` | Genauigkeit und Grammatik für julianischen Schalttag, Näherung, Berechnung, Schätzung, vor/nach, Dauer, Datumsspanne, unbestimmte Phrase und INT-Konversion. 7 enthält zusätzlich hebräischen und republikanischen Kalender und NO mit Zeitraum. Unklare Grenzsemantik, unbekannte Kalenderprojektion und Negationsreichweite getrennt berichten. |
| `encoding-ascii-5.ged`, `encoding-ansel-5.ged`, `encoding-utf16le-5.ged` | ASCII, ANSEL mit nicht-spatieller Diaerese vor A und UTF-16LE mit BOM. ANSEL und UTF-16 dekodieren denselben fiktiven Namen. Ausgabe des kompatiblen Writers ist UTF-8. |
| `media-bundle-7.ged`, `media-bundle-7.gdz`, `medien/Blatt 1.png`, `medien/Blatt1.gif` | Fiktive 1×1-Dateien. .ged allein fordert bewusste Medienbereitstellung. .gdz enthält exakt `gedcom.ged` und das PNG. `FILE medien/Blatt%201.png` löst auf den unkodierten Eintrag auf. Die GIF-Datei ist die separate Fixture-Referenz für den 5er Forschungsdatensatz. Kompatible GEDZIP-Ausgabe darf Dateinamen ändern, die gleichen freigegebenen Bytes müssen im passenden Kontext ankommen. |

## Varianten und bewusst ungültige Dateien

| Gruppe und Dateiname | Erwartetes Ergebnis für Radix |
| --- | --- |
| `variants/v55-media-and-id-5.ged` | Gemeldete 5.5-Struktur `OBJE.FORM` neben FILE innerhalb einer 5.5.1-Datei und herstellertypisches `_UID`. Nur im bestätigten Toleranzmodus abbilden, wenn der Block eindeutig ist. Kennung privat bewahren, kein Match ohne Ursprung. |
| `variants/v55-continuation-in-v7-7.ged` | 5er CONC in 7 ist eine nicht standardkonforme Textfortsetzung. Vorschau meldet getrenntes Rohfragment, optional bewusst korrigieren, nie ungeprüft als 7 ausgeben. |
| `invalid/hierarchy-{5,7}.ged` | Sprung von Ebene 0 direkt auf 3. Fehlende Elternstruktur sichtbar machen. Kein Commit bei unklarem Unterbaum. |
| `invalid/xref-duplicate-{5,7}.ged` | Doppelter Record-XREF blockiert. Kein First-/Last-Wins. |
| `invalid/xref-missing-{5,7}.ged` | Fehlendes Ziel mit Pfad zeigen. Teilimport nur ohne kaputten Link und nach ausdrücklicher Bestätigung. |
| `invalid/unknown-standard-tag-{5,7}.ged` | Unbekannter unpräfixierter Tag ohne zulässige Deklaration. Original lokal bewahren, im Standardexport nicht ausgeben. |
| `invalid/unsupported-encoding-{5,7}.ged` | 5: unzulässige Charset-Deklaration, keine implizite Codepage. 7: unzulässige CHAR-Struktur, trotz ASCII-Bytes kein sauberer 7-Header. Expliziter Recovery-Entwurf höchstens nach diagnostizierter Abweichung. |
| `invalid/encoding-utf8-{5,7}.ged` | FF-Byte in deklariertem beziehungsweise vorgeschriebenem UTF-8 blockiert. Kein Ersatzzeichen. |
| `invalid/date-{5,7}.ged` | Unmöglicher 31. Februar. Wortlaut nach Bestätigung als Text · keine Datumsprojektion. |

## Testentscheidungen für Etappe 6

- Im Forschungsfall bevorzugtes Datum aus Blatt 14 und bevorzugten Ort aus Blatt 51 bestätigen. A und B getrennt zuordnen. B widerspricht anschließend dem ersten Datum und bleibt am zweiten Datum stützend. Standardausgabe darf kein Zitat über die gesamte gemischte Konstruktion hängen.
- Dieselbe fiktive Quelle an mehreren Stellen importieren. Ein gleicher PAGE-Wert am Namen und am Ereignis bleibt zunächst zwei Fundstellenvorkommen. Kontrolliert als derselbe Auszug verbinden und prüfen, dass alle Zielbezüge erhalten sind.
- Auf dem Familienfall F8 als ungewählte Hypothese erhalten, den bevorzugten Graph, den geteilten Vorfahren und die Halbgeschwisterprojektion nach expliziter Vollständigkeitsentscheidung prüfen.
- Minimaldatei zweimal absenden, einmal mit gleicher Operations-ID, dann bewusst als neues Projekt. Zusätzlich veraltete Bestätigung, parallelen Start und Abbruch vor bzw. nach Commit simulieren.
- Reduzierten Export mit geschützten Zwischenpersonen und geteilter Notiz prüfen. Weder ursprünglicher XREF noch Name werden über Familien, Berichte, Notizen oder Medien erneut sichtbar.
- GEDZIP in Etappe 6 ergänzend mit fehlendem Asset, falschem MIME, Symbolic-Link-Eintrag, doppeltem Namen, Wegausbruch, Budgetüberschreitung und Dateioperationsabbruch verifizieren. Diese Etappe enthält ein kleines sicheres Paket ohne aktive Inhalte.

Für die Binärdateien ist `python3 tests/gedcom/binary_fixtures.py` der reproduzierbare Prüfbefehl. Mit `--write` wird genau dieser Fixture-Satz aus Text und synthetischen Pixeln regeneriert.
