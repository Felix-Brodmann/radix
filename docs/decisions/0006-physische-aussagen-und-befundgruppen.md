# ADR 0006 · Typisierte Wertespalten und Befundgruppen

**Status** · In Etappe 3.2 umgesetzt, zur Abnahme.

**Kontext** · [ADR 0001](0001-aussagen-und-belege.md) und [ADR 0002](0002-familie-und-abstammung.md) geben Aussage-IDs, Fachfragen, Belegbewertungen, Präferenzen und einen azyklischen bevorzugten Graph vor. Die relationale Umsetzung braucht ein gemeinsames, referenzielles Ziel für alle Bewertungen.

**Entscheidung** · Eine gemeinsame Tabelle enthält die zulässigen typisierten Nutzspalten. Typ-FK, Feldmasken und explizite Ziel-FKs erzwingen vollständige und passende Werte am Statementende. Präferenzen liegen physisch an der Variante. Ein partieller Unique-Index je Frage entspricht dem optionalen Auswahlverweis. Für Namen und Elternschaft sind technische Kopien von Fragebezug und Kategorie FK-gesichert. Sie ermöglichen Direktindizes auf die bevorzugten Personenkanten und Namensprojektionen. Die rekursive DB-Prüfung kontrolliert aktivierte Elternkanten. Die Go-Fachmutation prüft den Graph-Endzustand und liefert Konflikte mit Pfad.

Eine Befundgruppe bezeichnet eine Passage aus genau einer Fundstelle zu einem Ereignis. Eine relational gesicherte Zeile pro Gruppenmitglied greift auf ein vorhandenes Aussage–Fundstelle-Paar zurück. Gruppen dokumentieren Herkunft und Zusammengehörigkeit. Für die Projektion entscheidet die fachliche Auswahl je Frage.

**Alternativen** · Vertikale Nutzwerttabellen liefern lokalisierte Spalten und CHECKs. Bei gemeinsamem Aussagekopf brauchen auch alle Pflichtuntertabellen am Commit eine zusätzliche Integritätsprüfung oder bidirektionale FKs. Eine UNION-Sicht über getrennte konkrete Aussagen braucht je Typ weitere Beleglinks oder einen zu synchronisierenden gemeinsamen Anker. Generisches EAV oder JSON macht FKs, Datumsabfragen und Kardinalitäten schwächer. Ein Auswahlverweis in der Frage erfordert für Nachfahrenabfragen den Join zwischen gewählter Aussage und Fragen oder einen zusätzlichen synchronisierten Kantenbestand. Für historische Abschnitte ist eine bloße gemeinsame Fundstelle oft zu grob, vollständige Ereigniskopien wiederholen Werte und Bewertungen.

**Folgen** · Neue Aussagearten ändern den gemeinsamen CHECK-Verbund per Migration. Bevorzugte Ersatzbeziehungen werden zuerst abgewählt und dann gemeinsam aktiviert. Befundgruppen kosten im Detail eine zusätzliche indizierte Lesebeziehung je Mitglied. Die normalen Personen- und Ereignisprojektionen greifen direkt auf ihre Auswahl zu. Eine spätere abstrakte Hypothesen- oder Szenarienverwaltung benötigt eine eigene Entscheidung.
