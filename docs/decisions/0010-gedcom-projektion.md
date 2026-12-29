# ADR 0010 · GEDCOM als fachliche Austauschprojektion

**Status** · Vorgeschlagen in Etappe 3.4 zur ausdrücklichen Freigabe.

Radix trennt Ereignisanker, typisierte Aussagen, Präferenzen, Fundstellen und Befundgruppen. GEDCOM-5.5.1- und -7.0-Strukturen sind in der Reichweite anders aufgebaut. Insbesondere können Familienlinks andere Aussagen bedeuten als einzelne Elternkanten und wiederholte Ereignisstrukturen falsch als unabhängige Vorkommnisse gelesen werden.

Wir empfehlen GEDCOM 5.5.1 mit Errata und 7.0 nach Referenzrevision 7.0.18. Der kompatible Export verwendet eine eindeutige bevorzugte Projektion mit passenden Fundstellen. Er meldet ausgelassene Alternativen, Kontextverluste und Transformationen. Radix setzt keine zusätzliche biologische Kante aus Familienmitgliedschaft und übernimmt keine widersprüchliche oder zyklische Hypothese als bevorzugten Graph. Datenschutzreduzierte Ausgabe filtert vor Projektion und Zeigererzeugung. Ein späteres Forschungsprofil bietet erklärende Notizen oder explizit gewählte zusätzliche Standardstrukturen. Ein optionales strukturiertes Radix-Profil für 7 braucht eine gesonderte Freigabe.

Alternativen waren ein möglichst unveränderter Rohdatenexport, sämtliche Varianten als Ereignisstrukturen und eine eigene Forschungsdaten-Nutzlast als Standard. Der erste Ansatz bildet aktuelle Radix-Daten unzuverlässig ab. Der zweite überträgt wiederholbare Ereignisse und Elternhypothesen mehrdeutig. Der dritte erhöht die Empfängerabhängigkeit. Radix bewahrt Originale separat und zeigt die Grenzen je Profil und Datensatz. Ein vollständiger Restore stützt sich auf SQLite und Medienbestand.

[Kompatibilitätskonzept](../gedcom-compatibility.md) · [Fachregeln und Verluste](../gedcom/semantics.md)
