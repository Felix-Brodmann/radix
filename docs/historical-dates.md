# Historische Datumswerte in Radix

Die REST-API speichert `HistoricalDate` im Wortlaut und in strukturierten Komponenten. Ein Wert kann einen oder zwei Kalenderpunkte, eine Qualifikation und einen Kalenderhinweis tragen. Die Eingabeform `text` erhält eine historisch lesbare, uninterpretierte Angabe. `unknown` steht für ausdrücklich unbekannte Datierung. Ein Jahr ohne Monat und Tag sowie ein Monat oder Monatstag ohne Jahr bleiben eigenständige Präzisionsfälle. `originalText` und `calendarNote` behalten ihren übergebenen Inhalt. [Domänenmodell](domain-model.md#3-historische-datumsangaben) · [REST-Vertrag](../openapi/openapi.yaml)

`internal/histdate` prüft die Interpretation rund um alle produktiven fachlichen Datumswrites. Form und vorhandene Grenzen müssen zusammenpassen. Ein Tag erfordert einen Monat, eine Ära ein Jahr. Jahr oder Monat genügt für einen Kalenderpunkt. Die nach Vertrag unabhängigen Qualifikatoren `unqualified`, `approximate`, `calculated` und `estimated` gelten für jede Datumsform. Vergleichbare Grenzen sind widersprüchlich, wenn der früheste mögliche Start am oder hinter dem exklusiven Ende liegt. Überlappende teilweise bekannte Grenzen können einen möglichen Zeitraum ergeben. Für strukturierte Fehler liefert der Write nach gültiger JSON-Schema-Prüfung `422 invalid_historical_date`. Unsichere Jahresstile und ungewöhnliche Kalenderangaben können mit Originaltext oder Kalenderhinweis erfasst werden.

## Vergleich und zeitliche Reihenfolge

Die versionierte Projektion verwendet ganze Tage ab dem gregorianischen 1. Januar 1970. Sie ist eine Funktion der Interpretation. SQLite speichert sie in den vorhandenen Feldern `lower_day`, `upper_day`, `sort_day` und `projection_version`. `HistoricalDateRead.projection` zeigt die verfügbare Ableitung. Die vorwärtsgerichtete Go-Migration 5 ergänzt beim Start die fehlenden Projektionen älterer gültiger Werte. Bereits versionierte Werte, fachliche IDs, historische Texte und Audit bleiben erhalten.

| Form | Halboffene Grenzen und Sortieranker |
| --- | --- |
| Einzelangabe | Ganzer Tag, Monat oder ganzes Jahr. Sortiert nach dem mittleren enthaltenen Tag, abgerundet. |
| Vor / nach | Vor beginnt mit offener Untergrenze und endet exklusiv am Beginn der Randpräzision. Nach beginnt mit dem ersten Tag nach der Randpräzision und hat ein offenes Ende. Der Vergleich sortiert am jeweiligen Grenztag. |
| Zwischen / Zeitraum | Start am frühesten Anfangstag, Obergrenze nach dem letzten möglichen Endtag. Geschlossene Angaben sortieren nach ihrer Mitte, einseitige Zeiträume an ihrer vorhandenen Grenze. |
| Ungefähr / berechnet / geschätzt | Bei verfügbarer Deutung erscheint der Sortieranker. Belastbare Suchgrenzen bleiben leer, damit aus dem Qualifikator keine falsche zeitliche Sicherheit folgt. |
| Text, unbekannt oder absolute Deutung fehlt | Keine Tagesprojektion. Intervallgrenzen, die strukturiert überliefert, aber zeitlich unvergleichbar sind, bleiben im Wert erhalten. |

Ereignisliste und eigenständige Personenzeitleiste sortieren nach Tagesanker aufsteigend, anschließend fehlende Sortiertage, innerhalb jedes Gleichstands nach UUID aufsteigend. Die Profilvorschauen zeigen die jüngsten vergleichbaren Ereignisse zuerst. Die chronologische Tagesachse bleibt bei Teilpräzision eine technische Ansicht des ganzen Intervalls. Die fachliche Angabe „Geburtsjahr 1900“ erscheint mit Jahr und optionaler Projektion über 365 Tage. Damit wird kein Geburtstag am 1. Januar erzeugt. Eine Präferenzänderung ändert sofort die angewandte Tagesachse. Cursor einer älteren Projektrevision sind ungültig.

## Kalender und Ären

| Kalender | Umfang | Konvention und validierter Bereich |
| --- | --- | --- |
| `gregorian` | Vollständige proleptische Interpretation | Monate Januar bis Dezember = 1–12. Schaltjahr durch 4 teilbar, Jahrhundertjahre nur bei Teilbarkeit durch 400. Jahre 1–999.999 n. Chr. oder v. Chr. |
| `julian` | Vollständige proleptische Interpretation | Dieselben Monatsnummern, Schaltjahr alle vier Jahre. Jahre 1–999.999 n. Chr. oder v. Chr. Der Tagesachsenoffset wird kalenderarithmetisch berechnet. |
| `french_republican` | Eingeschränkte Interpretation | Die Konkordanz gilt von 1 Vendémiaire I (22.09.1792) bis 10 Nivôse XIV (31.12.1805), mit leerer Ära oder `an`. Monate 1–12 sind VEND, BRUM, FRIM, NIVO, PLUV, VENT, GERM, FLOR, PRAI, MESS, THER, FRUC und haben 30 Tage. Monat 13 COMP hat fünf Ergänzungstage und in den Jahren III, VII, XI sechs. Jahr XIV und Nivôse XIV enden an der historisch belegten Abbruchgrenze. Andere Jahreszahlen, Ären und spätere Wiederverwendung bleiben strukturiert und ohne absolute Deutung. |
| `hebrew` | Eingeschränkte Interpretation | Radix speichert eine eindeutige zivile Monatsfolge ab Tishrei. Für AM 4600–999.999 sind die Regeln des festen Kalenders auf die Monatsprüfung anwendbar, mit leerer Ära, `AM` oder `A.M.`. Die absolute Tagesprojektion bleibt leer. Frühere Jahre, unbekannte Ären und Fragmente verwenden die maximal möglichen Monatslängen und behalten die Komponenten. |
| `unknown` und Erweiterungen | Reine Bewahrung | Komponentenform und Wertebereiche des REST-Vertrags sind prüfbar. Die konkrete Kalendersemantik bleibt unbestimmt. |

Gregorianische und julianische Ären erkennen ohne Groß-/Kleinschreibung `AD`/`CE`, `BC`/`BCE` und die dokumentierten gepunkteten Formen. Positive Jahre ohne Ära zählen n. Chr. Die Berechnung verwendet intern astronomisches Jahr 0 für 1 v. Chr. Die API erhält die historische Ära und positive Jahreszahl. Regionale Wechsel, Doppeljahre und abweichender Jahresbeginn wie ein alter Märzjahrstil brauchen eine ausdrücklich eingegebene Interpretation. Für Monate ohne bekanntes Jahr kann der Februar den 29. Tag enthalten. Unbekannte Ären bleiben ohne Tagesachse.

| Radix-Monat | Hebräischer Name | GEDCOM 7 | Tage |
| ---: | --- | --- | ---: |
| 1 | Tishrei | TSH | 30 |
| 2 | Cheshvan | CSH | 29 oder 30 |
| 3 | Kislev | KSL | 29 oder 30 |
| 4 | Tevet | TVT | 29 |
| 5 | Shevat | SHV | 30 |
| 6 | Adar im Gemeinjahr, Adar I im Schaltjahr | ADS im Gemeinjahr, ADR im Schaltjahr | 29 im Gemeinjahr, 30 im Schaltjahr |
| 7 | Adar II im Schaltjahr | ADS im Schaltjahr | 29 |
| 8 | Nisan | NSN | 30 |
| 9 | Iyar | IYR | 29 |
| 10 | Sivan | SVN | 30 |
| 11 | Tammuz | TMZ | 29 |
| 12 | Av | AAV | 30 |
| 13 | Elul | ELL | 29 |

Schaltjahre sind im 19-Jahres-Zyklus die Jahre 3, 6, 8, 11, 14, 17 und 19. Monat 7 entfällt im Gemeinjahr. Die Molad- und Verschiebungsregeln des US Naval Observatory bestimmen die Länge von Cheshvan und Kislev aus den aufeinanderfolgenden Jahresanfängen. Der Tishrei-Jahreswechsel und der Tageswechsel bei Sonnenuntergang gehören zur historischen Deutung. Der MVP verzichtet hier auf eine Zuordnung zu einer absoluten gregorianischen Tagesachse. Für die Tests wurden die unabhängig veröffentlichten Jahresanfänge von 5784, 5785 und 5786 herangezogen. [USNO zum jüdischen Kalender](https://aa.usno.navy.mil/faq/jewish) · [Hebcal 5784](https://www.hebcal.com/converter?gd=16&gm=9&gy=2023) · [Hebcal 5785 und 5786](https://www.hebcal.com/converter?h2g=1&hd=1&hm=Tishrei&hy=5785)

Die Berechnungen und Tests für die Sonnenkalender verwenden die publizierten Epochen, Schalttage und Konkordanzen, darunter den julianischen 4. Oktober 1582, den julianischen 29. Februar 1700 und 7 Ventôse V. [USNO Tagesachse und Kalenderübergang](https://aa.usno.navy.mil/data/JulianDate) · [USNO Schaltjahre](https://aa.usno.navy.mil/faq/leap_years) · [Explanatory Supplement, Calendars](https://aa.usno.navy.mil/downloads/c15_usb_online.pdf) · [Französischer Senat, Konkordanztabelle](https://www.senat.fr/connaitre-le-senat/lhistoire-du-senat/dossiers-dhistoire/le-senat-conservateur/tableau-de-concordance-entre-les-calendriers-republicain-et-gregorien.html)

## GEDCOM-Abbildung

Die Zahlenslots sind interne Kalenderpunkte. GEDCOM nutzt seine eigenen Monatskürzel und Ären. Für hebräisches Adar entscheidet das Jahr über die Zuordnung von ADS zu Radix 6 oder 7 gemäß der Tabelle. Für unklare historische Angaben gehören Wortlaut und eine Diagnose in die spätere GEDCOM-Projektion. Die Radix-Tagesgrenzen für Vor/Nach folgen der fachlichen API. Die versionstypische GEDCOM-Inklusivität und zusätzliche Metadaten werden in Etappe 6 getrennt behandelt. [FamilySearch GEDCOM 7, Appendix A](https://gedcom.io/specifications/FamilySearchGEDCOMv7.html#known-calendars-and-dates) · [GEDCOM-Mapping G11](gedcom/mapping.md) · [GEDCOM-Architekturentscheidungen](audit/gedcom-decisions.md#4-strukturierte-historische-datumsgrenzen--kalenderkonvention)
