# ADR 0003 · Originaltext, Interpretation und Suchprojektion

**Status** · Empfohlen.

**Ausgangslage** · Datumsfreitext wird anhand des ersten Jahres sortiert. Orte besitzen Alternativnamen und eine Region als Freitext.

**Anforderungen** · Historische Formulierungen erhalten, Unsicherheit und Kalender ausdrücken sowie Datums- und Ortsabfragen mit nachvollziehbarer Präzision ermöglichen.

**Betrachtete Alternativen** · Nur Freitext ist schnell erfassbar, liefert schwache Genealogie- und Suchregeln. Normalisierung auf ein ISO-Datum oder auf aktuelle Verwaltungsgrenzen erleichtert Abfragen, verliert aber wichtige Kalender- und Quelleninformationen. Eine universelle Kalender- und historische Geodateninfrastruktur hätte hohe Pflegekosten und geringe Anfangsnutzung.

**Empfohlene Entscheidung und Begründung** · Originaltext neben einem typisierten, optionalen Deutungswert speichern. Historische Datumsformen werden getrennt von Tagesgrenzen gespeichert. Ortsangaben können auf projektbezogene Orte mit Namensvarianten und zeitlichen Hierarchiekanten verweisen. Die Identifizierung bleibt bei fehlender Evidenz offen. Das Modell bewahrt alle Eingaben und erlaubt gezielte Abfragen, sobald ihre Interpretation hinreichend sicher ist.

**Nachteile und Konsequenzen** · Uninterpretierte Daten brauchen sichtbare Zustände und separate Behandlung bei Filtern. Trotz jahrgenauer Repräsentation kann eine automatische Sortiergrenze fehlen. Geografische Hierarchiekonflikte benötigen eine fachliche Prüfung.

**Offene Fragen** · Kalenderbibliothek, unterstützter Umrechnungsbereich, Suchsemantik für ungefähre Werte, Normalisierung von Namensschreibweisen und Ortsbezug, präzises Verhalten bei bekannten Extremen der Kalendermodelle. [Datumsangaben](../domain-model.md#3-historische-datumsangaben) · [Orte](../domain-model.md#4-historische-orte)
