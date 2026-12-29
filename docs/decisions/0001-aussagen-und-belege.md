# ADR 0001 · Typisierte Aussagen und wiederverwendbare Belege

**Status** · Empfohlen, manuelle Freigabe erforderlich.

**Ausgangslage** · Der Prototyp verknüpft freitextbasierte Angaben und einen Status mit einzelnen Zitaten. Ereignisdaten haben eine weitere, unabhängige Darstellung.

**Anforderungen** · Mehrere mögliche Antworten, mehrere Bewertungen derselben Fundstelle, klare Präferenz und historische Nachvollziehbarkeit. Der einfache Arbeitsablauf soll mit wenigen Eingaben auskommen.

## Alternativen

| Ansatz | Relationale Integrität und Abfragen | GEDCOM und Frontend |
| --- | --- | --- |
| Bestehende Belege um weitere Status ergänzen | Zieltyp, Freitext und Nutzwert bestimmen die Aussage indirekt. Mehrere Belege zum gleichen Inhalt bleiben schwer zuverlässig auflösbar. | Schnell im vorhandenen Formular, aber wechselnde Präferenz und stabile Abbildung pro Fakt bleiben mehrdeutig. |
| Generische Aussagen mit Objekt, Eigenschaft und beliebigem Wert (EAV/JSON) | Flexible Attribute. Typ- und Referenzregeln sowie Sortierung und Vergleiche verlagern sich in Programmcode. Zentrale Abfragen benötigen mehr Filter, Casts und dynamische Joins. | Eine allgemeine Oberfläche hat weniger Fachkontext. Export braucht für jede Eigenschaft eigene Typinterpretation. |
| Vollständige Ereignisversionen je Bericht | Einheitliche Datums-/Ortskombination je Bericht. Identische Teilangaben werden vervielfacht, ein Beleg für einen Teil der Version ist schwer darstellbar. | Ereignisorientierte Formulare und GEDCOM-Strukturen sind naheliegend. Einzelne Fakten konkurrieren in großen Versionen und erhöhen die Vergleichslast. |
| Typisierte Fachfragen und Aussagen mit gemeinsamem Beleganker | Typisierte Fremdschlüssel und Standardabfragen möglich. Mehrere Relationen oder Varianten erfordern eine gezielte Abfragestruktur. | Typisierte Daten lassen sich auf Standardstrukturen projizieren. Einfache Eingabe erzeugt implizit die erste Auswahl, die Forschung kann Varianten ausdrücklich bearbeiten. |

**Empfohlene Entscheidung und Begründung** · Eine eigene Aussage-ID pro typisierter Variante, jeweils einer Fachfrage zugeordnet. Die Auswahl liegt bei der Frage, Fundstellen werden n:m mit Aussagen verbunden. Ein einzelnes Ereignis kann unabhängige Datums- und Ortsfragen enthalten. So bleiben Belegzuordnung, Projektionsentscheidung und tatsächlicher Inhalt einzeln adressierbar.

**Nachteile und Konsequenzen** · Zusätzliche Abfragen und Forschungsdialoge. Gewählte Einzelangaben können unterschiedliche Berichte kombinieren. Fundstellenbezug und Begründung machen solche Kombinationen sichtbar. Zusammengehörige Angaben können atomar ausgewählt werden. GEDCOM-Export muss Präferenz und Belegzuordnung auf die je Version verfügbaren Strukturen projizieren.

**Offene Fragen** · Physischer Aussageanker und Fremdschlüsselstruktur in 3.2. Export von Alternativen und stabile Aussage-Erweiterungen in 3.4. Späterer Bedarf für persistierte Mehrfachszenarien prüfen. [Fachmodell](../domain-model.md#1-identitäten-und-aussagen)
