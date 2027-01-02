# Etappe 4.7 · Quellen, Fundstellen, Transkriptionen, Belege und Zitatkontext

## Operationsmatrix vor der Umsetzung

Alle Pfade beginnen mit `/api/v1/trees/{treeId}`. Die Operation-ID entspricht dem jeweiligen großgeschriebenen Chi-Handler. Leseoperationen verwenden einen Viewer-Snapshot. Schreiboperationen verwenden den Editor-Command mit Vorrevision, Operations-ID, Replay und Audit. Die Testspalte benennt den geplanten Prüffall.

| Status | Methode und Pfad | Operation-ID | Fachlicher Command oder Projektion | SQL | Integritätsregel | Test |
| --- | --- | --- | --- | --- | --- | --- |
| MVP | GET `/sources` | listSources | Quellenseite | PageSourceCandidates, SourceSummaries | Titel und UUID, normalisierter Titelpräfix, Typfilter, Cursorbudget | Unicode-Suche, Seitengrenze |
| MVP | POST `/sources` | createSource | Quelle anlegen | InsertSource, InsertResearchDate | UUIDv7, Projektscope, optionale historische Zeitdeutung | Anlage mit Zeitraum und URL |
| MVP | GET `/sources/{sourceId}` | getSource | Quelle mit Zählern | SourceRecord, SourceCounts, ResearchDate | Bestand, Medien und Fundstellen aus einem Snapshot | Detail mit Bestand und Fundstellen |
| MVP | PUT `/sources/{sourceId}` | updateSource | Metadaten ersetzen | ReplaceSource, DeleteUnusedResearchDate | stabile Quellidentität, unbenutztes Datum bereinigen | Wechsel und Weglassen optionaler Felder |
| MVP | DELETE `/sources/{sourceId}` | deleteSource | Quelle kontrolliert löschen | SourceDependencies, RemoveSource | Fundstellen, Aufbewahrungen, Kontexte, Notizen, Medien und Herkunft prüfen | Blocker und unreferenzierte Löschung |
| MVP | GET `/citations` | listCitations | Fundstellenseite mit Quell-/Kontextfilter | PageCitationIDs, PageSourceCitationIDs, PageContextCitationIDs, CitationSummaries | typisiertes Filterpaar, UUID-Reihenfolge | Quellensicht, Kontextfilter, Cursor |
| MVP | POST `/citations` | createCitation | Fundstelle aufnehmen | SourceRecord, SourceHoldingExists, InsertCitation | Aufbewahrung derselben Quelle, neuer Locator-Datensatz | mehrere Fundstellen mit gleichem Locator |
| MVP | GET `/citations/{citationId}` | getCitation | Fundstelle mit Zählern | CitationSummaries | Zähler für Belege, Texte, Medien und Kontexte | Fundstellendetail nach Mehrfachzuordnung |
| MVP | PUT `/citations/{citationId}` | updateCitation | Fundstellenmetadaten ersetzen | CitationRecord, SourceHoldingExists, CitationDependencies, CitationHasTranscriptions, ReplaceCitation | feste Quelle, Identität verwendeter Fundstellen geschützt | redaktionelle Korrektur und Sperre |
| MVP | DELETE `/citations/{citationId}` | deleteCitation | Fundstelle kontrolliert löschen | CitationDependencies, RemoveCitation | Belege, Gruppen, Kontexte, Notizen, Medien und Herkunft prüfen | typisierte Blocker und Besitzkaskade |
| MVP | GET `/citations/{citationId}/transcriptions` | listTranscriptions | Textfassungen auflisten | PageTranscriptions | Zugehörigkeit und Pagination | Unicode, Zeilenumbrüche, mehrere Fassungen |
| MVP | POST `/citations/{citationId}/transcriptions` | createTranscription | Fassung ergänzen | CitationRecord, InsertTranscription | unveränderter Wortlaut, UUIDv7 je Fassung | Mehrzeilentext |
| Komfort | GET `/citations/{citationId}/transcriptions/{transcriptionId}` | getTranscription | Fassung lesen | TranscriptionRecord | Fundstellengleichheit | Detail und fremde Fundstelle |
| MVP | PUT `/citations/{citationId}/transcriptions/{transcriptionId}` | updateTranscription | Fassung bearbeiten | TranscriptionRecord, TranscriptionDependencies, ReplaceTranscription | ausgewerteter Inhalt geschützt | zulässige Bearbeitung und Sperre |
| MVP | DELETE `/citations/{citationId}/transcriptions/{transcriptionId}` | deleteTranscription | Fassung kontrolliert löschen | TranscriptionDependencies, RemoveTranscription | verwendete Fassung bleibt bestehen | Beleg und Befundgruppe als Blocker |
| MVP | GET `/assertions/{assertionId}/evidence` | listAssertionEvidence | Belege einer Aussage | PageAssertionEvidence | Fundstellen-UUID, alle Bewertungen | widersprüchliche Belege und Pagination |
| MVP | GET `/citations/{citationId}/evidence` | listCitationEvidence | Aussagen einer Fundstelle | PageCitationEvidence | Aussage-UUID, auch Alternativen | Geburtsdatum, Geburtsort, Elternschaft |
| MVP | PUT `/assertions/{assertionId}/evidence/{citationId}` | setEvidence | Paar anlegen oder Bewertung ersetzen | ResearchAssertion, CitationRecord, TranscriptionRecord, EvidenceRecord, UpsertEvidence | projektgebundene Paare, begründetes `mixed`, Auswertungssperre aus Schema 4 | Richtungen, Qualität, Präferenz und Gruppen |
| MVP | DELETE `/assertions/{assertionId}/evidence/{citationId}` | removeEvidence | Paar lösen | EvidenceRecord, EvidenceReportDependencies, RemoveEvidence | Befundmitgliedschaft blockiert, Auswertungssperre bleibt bestehen | blockiertes und erlaubtes Lösen |
| MVP | GET `/citations/{citationId}/context` | listCitationContext | Kontexte nach Zieltyp und Ziel-ID | PageCitationContext | Projekt- und Fundstellenbindung | Typreihenfolge und Pagination |
| MVP | PUT `/citations/{citationId}/context/{targetKind}/{targetId}` | setCitationContext | typisierten Kontext setzen | CheckResearchAnchor, UpsertCitationContext | genau ein typisierter Fremdschlüssel | Ersatz, mehrere Zieltypen, Projektisolation |
| MVP | DELETE `/citations/{citationId}/context/{targetKind}/{targetId}` | removeCitationContext | Kontext lösen | RemoveCitationContext | nur adressierter Kontextlink | Entfernen ohne Belegverlust |
| MVP | GET `/persons/{personId}/citations` | listPersonCitations | deduplizierte Personenfundstellen | PersonCitationSelection, CitationSummaries | direkte Personenkontexte, Aussagen der Person und ihrer direkten Ereignisanker | Zähler und Seite stimmen überein |
| Erweiterung 4.4 | POST `/questions/{questionId}/assertions` | createAssertion | neue Aussage mit vorhandenen oder neuen Initialbelegen | InsertResearchAssertion, InsertCitation, UpsertEvidence | atomarer Ablauf, eindeutige Paare, gültige Nachfolge | Rollback, Replay, separates Präferenzkommando |

## Abhängigkeiten und Umfang

`SourceInput` enthält Titel, Art, Autor, Beschreibung, URL und historischen Zeitraum. Angaben zur Veröffentlichung finden im vorhandenen Beschreibungsfeld Platz. Teilidentifizierte Quellen können mit Titel und Art erfasst werden. Die URL wird als Metadatum gespeichert. Seiten, Registereinträge und Signaturen im Originalwortlaut gehören zum Locator. Strukturierte Signatur und Sammlung gehören zur vorhandenen Aufbewahrung. Fundstellen ohne Aufbewahrung sind gültig. Eine angegebene Aufbewahrung muss bereits existieren und derselben Quelle angehören.

Vorhandene Befundgruppen erscheinen in der Zeitleiste über ihre gespeicherten Mitglieder. Ihre Belegpaare lassen sich neu bewerten. Zum Lösen eines Gruppenbelegs muss zuerst die Gruppenreferenz aufgehoben werden. Die dafür vorgesehene separate Gruppenoperation sowie die Archiv- und Aufbewahrungsoperationen gehören zu 4.7b. Für die 22 Pflichtoperationen ist keine zusätzliche Verwaltungsroute erforderlich. Die Tests legen bestehende Gruppen und Aufbewahrungen als synthetischen SQLite-Bestand an.

## Produktiver Forschungsablauf

Die 22 MVP-Operationen und die optionale Transkriptions-Detailroute sind produktiv. Zusammen mit den 53 zuvor produktiven Routen sind damit 76 Fachoperationen verfügbar. `createAssertion` unterstützt zusätzlich vorhandene und neu anzulegende Fundstellen im Feld `evidence`. Ein solcher Befehl erzeugt je neuer Aussage und Fundstelle eine UUIDv7 und eine gemeinsame Quittung. Quellen und Fundstellen bleiben getrennte fachliche Ressourcen. Mehrzeilige Transkriptionen erhalten ihren Wortlaut einschließlich Unicode, Kombinationszeichen, Einrückung und Zeilenenden. Gleiche Locator oder Texte können unterschiedlichen Fundstellen gehören. [Persistenzregeln](../rest-api-persistence.md#quellen-und-belege-in-etappe-47)

Ein Belegpaar kann `supports`, `contradicts`, begründetes `mixed` oder `unassessed` tragen. Die optionale Qualität, der Forschungsstatus einer Aussage und ihre bevorzugte Auswahl bleiben eigenständig. Der Router-Test legt widersprüchliche Geburtsdatierungen, gemeinsam überlieferten Ort und Datum und Belege für eine Elternschaft an. Direkte Personen- und Ereigniskontexte, Bewertungen und die vorhandene Befundherkunft bleiben über Projekt- und Aussage-IDs nachvollziehbar. Schreibt der Nutzer eine neue Lesart, hält `supersedesId` den Bezug zur ausgewerteten Vorgängeraussage. Deren Belege und deren ursprüngliche ID bleiben erhalten. Ausdrückliches Entknüpfen ändert weder den Inhaltsschutz aus Migration 00004 noch die Präferenz.

## Zugriff, Löschen und Grenzen

Viewer lesen, Editor und Owner schreiben. Projekte prüfen ihre aktuelle Rolle vor dem Replay. Fremde Referenzen ergeben einen neutralen Referenzkonflikt oder bei adressierten Ressourcen `not_found`. Die Antwort enthält keine Daten der fremden Quelle. Jede produktive Operation verwendet das etablierte Sitzungs- und Fehlerformat. Die HTTP-Kommandos schreiben fachliche Daten, Projekt-Revision und Audit atomar. Eine misslungene zusammengesetzte Aussageanlage verwirft auch die zuvor im selben Befehl erzeugte Fundstelle. Ein Replay gibt die ursprüngliche Quittung zurück.

Löschblocker verwenden die vorhandenen `ObjectKind`-Werte. Ein Quellenlöschen berücksichtigt auch gespeicherte Aufbewahrungen. Ein Fundstellenlöschen berücksichtigt Belegpaare, Gruppen, Kontexte, Notizen, Medien und Herkunftsdaten. Unreferenzierte Transkriptionen sind Besitzdaten der Fundstelle. Eine Gruppenreferenz blockiert das Lösen ihres Belegpaars. Der explizite Projektschluss entfernt den relationalen Bestand eines Projekts. Vorhandene Medienbezüge behalten ihren bisherigen Schutz.

Die 15 Operationen aus 4.7b liefern weiterhin den vorgesehenen Status `503`. Im Regelbetrieb können Benutzer auf vorhandene Aufbewahrungen verweisen. Die Gruppenprojektion liest vorhandene Gruppen und deren Mitglieder. Produktions- und Mock-Frontend behalten ihren jeweiligen Vertrag und können im getesteten Zustand gestartet werden. Die produktive Quellenoberfläche gehört zur späteren Integration. Präfixsuche und Zähler haben die im Messbericht dokumentierten Grenzen. Die Browserabnahme gilt für Chromium unter macOS arm64. Firefox, WebKit und weitere Betriebssysteme wurden in dieser Etappe nicht ausgeführt. [Messwerte und Grenzen](../sqlite-verification.md#produktive-quellenabfragen-in-etappe-47)

## Release, Tests und Sicherheitsprüfung

Der Prozessworkflow am CGO-freien Binary erreichte Revision 18 mit zwei Quellen, zwei Fundstellen, zwei Unicode-Transkriptionen und fünf Belegen. Der Präferenzwechsel ließ beide Datierungen und ihre Bewertungen bestehen. Ein Löschversuch wurde blockiert. Nach Neustart blieben die Projektionen identisch. Der Replay der Aussageanlage wiederholte Quittung und Location. SQLite bestätigte die Integrität und meldete keine Fremdschlüsselverletzung.

Go-Suite, Race Detector, Go-Vet, sqlc, OpenAPI und GEDCOM-Fixtures bestanden. Die SQL-Abfragepläne wurden für drei Datenmengen bis 50.000 Personen jeweils mit und ohne Statistiken geprüft. Frontend-Lint, Typecheck, 28 Vitest-Tests und der Produktions-Build bestanden. Natives Chromium bestand 3 Release-, 1 Produktions- und 54 Mock-Browserfälle. Docker war vor und nach den Browserläufen unerreichbar. Der frisch abgerufene offizielle Schwachstellendatenbestand lieferte bei Quellcode, Tests und Release-Binary keine Befunde. [Befehle, Ergebnisse und geprüfte SHA-256](verification-report.md#etappe-47--quellen-fundstellen-transkriptionen-belege-und-zitatkontext)

## Offene Punkte und Empfehlung

Etappe 4.7b kann nach eigener Freigabe die Verwaltungsrouten für Archive, Aufbewahrungen und Befundgruppen ergänzen. Für 4.8 stehen produktive Forschungsnotizen, Medien- und Dateijournaltransaktionen, sichere Uploads und Download-Autorisierung an. Die vorhandenen Zielreferenzen und Löschblocker bilden dabei die Schnittstelle zum Quellenbestand. GEDCOM-Import und -Export sowie die vollständige Frontend-Migration folgen in ihren jeweiligen Etappen.

**GO für die Abnahme von Etappe 4.7.** Die Pflichtoperationen und die Komfortoperation sind umgesetzt. Die vollständige Regression, der Neustart-Ablauf, die Integritätsprüfung und der aktuelle Sicherheitsscan sind bestanden. Die nächsten Etappen benötigen ausdrückliche Freigabe.

## Dateien

### Erstellt

- [apps/api/cmd/radix/source_workflow_test.go](../../apps/api/cmd/radix/source_workflow_test.go)
- [apps/api/internal/database/migrations/00006_source_pagination.sql](../../apps/api/internal/database/migrations/00006_source_pagination.sql)
- [apps/api/internal/database/queries/citations.sql](../../apps/api/internal/database/queries/citations.sql)
- [apps/api/internal/database/queries/sources.sql](../../apps/api/internal/database/queries/sources.sql)
- [apps/api/internal/database/schemagen/citations.sql.go](../../apps/api/internal/database/schemagen/citations.sql.go)
- [apps/api/internal/database/schemagen/sources.sql.go](../../apps/api/internal/database/schemagen/sources.sql.go)
- [apps/api/internal/database/source_migration_test.go](../../apps/api/internal/database/source_migration_test.go)
- [apps/api/internal/database/source_scale_test.go](../../apps/api/internal/database/source_scale_test.go)
- [apps/api/internal/httpapi/citation_commands.go](../../apps/api/internal/httpapi/citation_commands.go)
- [apps/api/internal/httpapi/citation_reads.go](../../apps/api/internal/httpapi/citation_reads.go)
- [apps/api/internal/httpapi/evidence_commands.go](../../apps/api/internal/httpapi/evidence_commands.go)
- [apps/api/internal/httpapi/source_handlers.go](../../apps/api/internal/httpapi/source_handlers.go)
- [apps/api/internal/httpapi/source_workflow_test.go](../../apps/api/internal/httpapi/source_workflow_test.go)
- [docs/audit/stage-4.7-operations.md](../../docs/audit/stage-4.7-operations.md)

### Geändert

- [README.md](../../README.md)
- [apps/api/internal/database/migrate.go](../../apps/api/internal/database/migrate.go)
- [apps/api/internal/database/queries/events.sql](../../apps/api/internal/database/queries/events.sql)
- [apps/api/internal/database/queries/person_commands.sql](../../apps/api/internal/database/queries/person_commands.sql)
- [apps/api/internal/database/queries/person_projections.sql](../../apps/api/internal/database/queries/person_projections.sql)
- [apps/api/internal/database/schemagen/events.sql.go](../../apps/api/internal/database/schemagen/events.sql.go)
- [apps/api/internal/database/schemagen/person_commands.sql.go](../../apps/api/internal/database/schemagen/person_commands.sql.go)
- [apps/api/internal/database/schemagen/person_projections.sql.go](../../apps/api/internal/database/schemagen/person_projections.sql.go)
- [apps/api/internal/httpapi/pending.go](../../apps/api/internal/httpapi/pending.go)
- [apps/api/internal/httpapi/person_reads.go](../../apps/api/internal/httpapi/person_reads.go)
- [apps/api/internal/httpapi/research_handlers.go](../../apps/api/internal/httpapi/research_handlers.go)
- [apps/api/sqlc.yaml](../../apps/api/sqlc.yaml)
- [docs/audit/verification-report.md](../../docs/audit/verification-report.md)
- [docs/development-log.md](../../docs/development-log.md)
- [docs/relational-data-model.md](../../docs/relational-data-model.md)
- [docs/rest-api-persistence.md](../../docs/rest-api-persistence.md)
- [docs/sqlite-operation.md](../../docs/sqlite-operation.md)
- [docs/sqlite-verification.md](../../docs/sqlite-verification.md)
