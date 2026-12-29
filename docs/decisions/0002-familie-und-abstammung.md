# ADR 0002 · Familie, Partnerschaftsepisoden und Elternfragen

**Status** · Empfohlen, manuelle Freigabe erforderlich.

**Ausgangslage** · Im Prototyp besitzt ein Familienverband seine Eltern-Kind-Kanten. Zwei Erwachsene dürfen nur einen gemeinsamen Partnerschaftsverband haben, Kanten sind pro Eltern-Kind-Paar einmalig.

**Anforderungen** · Wiederheirat, mehrere Elternschaftstypen, fehlende Personen, konkurrierende Hypothesen und ein darstellbarer, azyklischer bevorzugter Graph.

**Betrachtete Alternativen** · Elternschaft automatisch aus Familienrollen ableiten lässt sich leicht auf einfache FAM-Datensätze abbilden, ist bei gemischten Rollen unzuverlässig. Kanten weiter vom Verband besitzen lassen hält das bisherige Formular einfach, kann bei mehrfachem Bezug Kanten und Belege duplizieren. Ein nur kantenbasierter Graph erschwert Gruppierung, historische Familienbezüge und Episoden.

**Empfohlene Entscheidung und Begründung** · Familienmitgliedschaften beschreiben Zugehörigkeit, Partnerschaftsepisoden beschreiben die historische Phase und Elternfragen bestimmen die kanonischen Kanten. Mehrere Episoden desselben Paars sind zulässig. Expliziter Familienkontext an einer Aussage hilft bei Anzeige und Austausch. Die DAG-Invariante gilt für die Projektauswahl, während alternative Hypothesen separat prüfbar bleiben. Selbstkanten bleiben auch als strukturierte Hypothesen ungültig.

**Nachteile und Konsequenzen** · Der Familieneditor braucht fachlich getrennte Aktionen. GEDCOM-Zuordnungen benötigen eine bewusste Transformation. Mehrere ausgewählte Elternarten können im Baum überlagerte Linien ergeben. Separate Projektions- und Rollenregeln werden daher Teil der späteren Abnahme.

**Offene Fragen** · Bündelung von Linien und Episoden im bestehenden Layout, Abbildung gemischter Elternschaft und historisch uneindeutiger FAM-Kontexte, Verfeinerung zeitlicher sozialer Zugehörigkeit. [Fachmodell](../domain-model.md#2-familie-und-abstammung)
