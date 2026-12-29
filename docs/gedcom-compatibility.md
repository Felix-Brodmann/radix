# GEDCOM-Kompatibilitätskonzept · Etappe 3.4

**Status** · Entwurf zur Abnahme auf `feat/data-model`. Nach Freigabe ist dies die Implementierungsgrundlage für Etappe 6. Etappe 3.3 einschließlich 54 bestandener Mock-Browsertests ist freigegeben.

Radix exportiert genealogische Inhalte aus einem konsistenten Projektstand. Es importiert zuerst in einen überprüfbaren Entwurf. Die typisierten Aussagen, Fachfragen, Auswahl und Belegzuordnungen bleiben im Radix-Modell maßgeblich. Eine Austauschdatei, auch GEDZIP, ist kein vollständiges Radix-Backup.

| Entscheidung | Umfang |
| --- | --- |
| Zielformate | GEDCOM 5.5.1 mit veröffentlichten Errata, GEDCOM 7.0 nach Referenzrevision **7.0.18**, GEDZIP 7.0 nach demselben Kapitel 4. 7.0-Dateien mit oder ohne Patchangabe lesen, `VERS 7.0` schreiben. Spätere 7.0-Patches als dieselbe Datensprache lesen und als ungeprüft melden. Andere Minor- und Major-Versionen bleiben in der ersten Implementierung außerhalb des zugesagten Umfangs. |
| Erste Freigabe | GEDCOM 5.5.1 und 7.0 in ein neues Projekt importieren. Ganzes Projekt als .ged kompatibel oder datenschutzreduziert exportieren. GEDZIP ist ein eigener, nachgelagerter Freigabepunkt nach stabiler Dateiverwaltung und Wiederanlauftests. |
| Austausch | Standardexport gibt je Fachfrage die freigegebene Projektion aus. Mehrere belegte Namensformen sind darstellbar. Konkurrierende Ereigniswerte, fehlende Ausdrucksmöglichkeiten und Kontextverluste erscheinen im Bericht. |
| Forschung | Standardzitate nur an genau passenden Aussagen oder mit ihrer tatsächlichen Reichweite. Optionale Forschungsnotizen beschreiben Abweichungen für Menschen. Ein späteres Radix-Profil kann ausgewählte Beziehungen zwischen Forschungsdaten strukturiert erhalten. |
| Originale | Referenzierbares privates Importoriginal mit Prüfsumme plus indexierte Fundorte nicht interpretierter Strukturen. Unbekannte Daten bleiben im Standardexport ausgeschlossen. |
| Implementierung | Go, begrenzter mehrphasiger, datenträgergestützter Import und eigener versionsspezifischer Writer. Unabhängige Validatoren dienen als Prüfinstanz. |
| Architekturgrundlage | Bestehende UUIDv7-Identitäten, explizite Aliasauflösung, Projekt-Revisionen, atomare Befehle und SQLite-Invarianten gelten weiter. Konzept und Fixtures ändern weder Migration noch OpenAPI 1.0.0. |

## Lesepfad

- [Normen, Versionsvergleich, Bibliotheken und Programme](gedcom/references.md)
- [Bidirektionale Mapping-Matrix mit Zielspalten und Suchindex aus Radix-Sicht](gedcom/mapping.md)
- [Familien, Abstammung, Ereignisse, Befundgruppen, historische Werte und Informationsverluste](gedcom/semantics.md)
- [Import, Export, Originaldaten, Datenschutz, GEDZIP, Backup und API-Übergabe](gedcom/architecture.md)
- [Prüfprotokoll und Roundtrip-Kriterien](gedcom/verification.md) · [Fiktive Fixtures und erwartete Ergebnisse](../tests/fixtures/gedcom/README.md)
- [ADR 0010 · Austauschprojektion](decisions/0010-gedcom-projektion.md) · [ADR 0011 · Import und Dateikonsistenz](decisions/0011-gedcom-import-und-medien.md)

## Grundlage im Repository

Die [Goose-Migration](../apps/api/internal/database/migrations/00001_initial.sql) enthält feste Ereignisanker für Geburt und Tod, die projektgebundenen FK-Bezüge in Forschung und Herkunft, die Zyklustrigger auf bevorzugten Elternkanten sowie die Schutzregeln für Personenweiterleitungen. Die SQL-Abfragen lesen Karten und Lebensdaten über [Anzeigename und `event_facts`](../apps/api/internal/database/queries/people.sql), Eltern und Episoden über die [Familienprojektion](../apps/api/internal/database/queries/families.sql), Aussagen und Befundgruppen über [Forschungsabfragen](../apps/api/internal/database/queries/research.sql) und Vorfahren über [begrenzte rekursive Abfragen](../apps/api/internal/database/queries/traversal.sql). Der Export braucht eine eigene snapshotgebundene Leseoperation, die Alternativen und ihre Gründe für den Bericht einschließt. Die paginierten HTTP-Karten können die Beziehungskonsistenz eines vollständigen Exports nicht herstellen.

Das [Domänenmodell](domain-model.md), das [relationale Wörterbuch](relational-data-model.md), der [REST-Vertrag](../openapi/openapi.yaml), der [Persistenzabgleich](rest-api-persistence.md) und die [Übergabe vom Mock](rest-api-migration.md) legen das Integrationsziel fest. Der vorhandene Medien-Upload und Merge-Vorschau liefern Muster für neue Vorgänge. Ein GEDCOM-Import ist kein Durchlauf vorhandener Einzel-HTTP-Befehle, weil er einen einzigen fachlichen Commit erfordert.

## Zur Freigabe

| Entscheidung | Vorgeschlagene Änderung für eine spätere Etappe |
| --- | --- |
| Pflicht für belastbare Originalbewahrung und Jobs | Projektgebundener Originalbestand, strukturierte Herkunftsanker, Warnungs-/Entwurfsstand und wiederanlauffähiges Dateijournal. Bestehende `import_runs` und `external_identifiers` weiterverwenden. Umfang, Aufbewahrung und Löschung freigeben. |
| Historische Grenzen | Strukturierte Inklusivität und Format-/Kalenderherkunft für `BEF/AFT`, wenn das Formatwissen in Wert und Projektion überleben soll. Bis dahin Herkunft separat bewahren und bei Mehrdeutigkeit oder nicht darstellbaren Grenzen als Text übernehmen. |
| Datenschutzkennzeichnung | Expliziter Lebensstatus und exportbezogene Vertraulichkeit für Personen, Notizen, Quellen, Medien und importierte Einschränkungen. Vor Freigabe dieser Felder nur konservative Ableitung, explizite Exportauswahl und enger reduzierter Export. |
| Zusätzliche Fachpräzision | Nicht als MVP-Abhängigkeit geplant. Bei nachgewiesenem Bedarf wiederholbare Namensbestandteile, zeitbezogene Name-Übersetzungslinks, Pflege-/Vormundschaft, bibliografische Veröffentlichung, typengetreue Teilnehmer- und Medienbezüge auf Ereignisse/Familien, Rohwert für Zitatqualität und titel-/seitenlose Importe gesondert bewerten. |
| Radix-Erweiterungsprofil | Optionales GEDCOM-7-Profil, Namensraum erst nach Entscheidung über dauerhaft betreibbare URIs, veröffentlichte Schema-Version und Offenlegungsregeln. Kein automatischer Export interner Identitäten. |
| API und Oberfläche | Neue Job-, Vorschau-, Bestätigungs-, Abbruch-, Berichts- und Download-Endpunkte. Vertragsentwicklung und Frontend-Workflows folgen nach Freigabe in der Implementierungsetappe. |
| Roadmap und Medien | GEDZIP als nachgelagerte Etappe-6-Erweiterung bzw. spätere Auslieferung bestätigen. Import in bestehende Projekte, kontrollierter Merge, Teilexport und optionales Forschungsprofil separat freigeben. |

Konkrete DDL, Vertragserweiterungen, produktive Parser-/Writer-Funktionen und Oberflächen ergeben sich erst aus dieser Freigabe. Die [Testkriterien](gedcom/verification.md) definieren, wie ihre spätere Funktion nachgewiesen wird.
