# ADR 0004 · UUIDs, Importherkunft und Zusammenführung

**Status** · Empfohlen, manuelle Freigabe erforderlich.

**Ausgangslage** · Der Mock nutzt sprechende Alt-IDs, temporäre Formularreferenzen und zufällige UUIDs. GEDCOM-Querverweise sind dateilokal.

**Anforderungen** · Interne Identitäten müssen stabil, migrationsfähig und projektbezogen auflösbar sein. Externe Kennungen und Duplikatvorschläge brauchen nachprüfbare Herkunft.

| Betrachtete Alternative | Folgen |
| --- | --- |
| SQLite-Integer als Fach-ID | Kleine, effiziente Schlüssel. Projekt- oder Installationskopien brauchen Namensräume oder konsequente Neuzuordnung aller Links. Integer kann in 3.2 als rein physischer Schlüssel geprüft werden. |
| UUIDv4 | Einfache opake Zufallsidentität ohne Erzeugungszeit im Wert. Zufällige Einfügereihenfolge kann bei größeren Indizes schlechtere Lokalität ergeben. Für kleine Datenbestände ein praktikabler Rückfall. |
| UUIDv7 | Opake fachliche Identität und zeitlich gruppierbare Erzeugung. Gibt einen Erzeugungszeitpunkt preis und liefert keine exakte Transaktionsreihenfolge. |
| Externe ID oder Inhaltswert | Für Import-Matching übersichtlich. Herkunft, Personeneigenschaften und Zugehörigkeiten können sich ändern. Dateilokale Zeiger kollidieren zwischen Importen. |

**Empfohlene Entscheidung und Begründung** · Intern UUIDv7, externe Kennungen als separate Zuordnung mit Namensraum und Herkunft. Die API fordert keinen Zeitbezug des Werts. Bei einem bestätigten Merge werden Bezüge kontrolliert weitergeleitet und die aufgegebene ID als Alias erhalten. Eine ID, Ähnlichkeit oder Namensgleichheit kann einen Kandidaten identifizieren, begründet allein keine Vereinigung. [RFC 9562](https://www.rfc-editor.org/rfc/rfc9562.html#section-5.7)

**Nachteile und Konsequenzen** · Schlüssel sind größer als lokale Integer. UUIDs in GEDCOM-Erweiterungen könnten über Projektgrenzen vergleichbar werden. Merge und Aliasauflösung wirken langfristig und brauchen Konfliktvorschau sowie Änderungsnachweis.

**Offene Fragen** · Physische Kodierung und Größenmessung in 3.2, Behandlung mehrdeutiger externer Zuordnungen in der Importvorschau, optionale Publikation interner IDs in 3.4 und fachlicher Umfang eines späteren Merge-Undo. [Fachmodell](../domain-model.md#6-identität-projektgrenzen-und-mehrbenutzerbetrieb)
