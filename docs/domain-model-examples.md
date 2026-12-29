# Fachliche Verifikation an zwölf fiktiven Fällen

Alle Namen, Orte, Datenzusammenhänge und Dokumente sind synthetisch. Kurze IDs stehen für die dauerhaften Fachidentitäten. Pfeile in Graphen zeigen vom Elternteil zum Kind. Die Fälle prüfen den fachlichen Entwurf anhand der dargestellten Datensätze und ihrer erwarteten Projektionen.

## 1. Mehrere Namen einer Person

`P1` hat drei Namensfragen. Aussagen `N1` „Clara Ahrens“ (Geburt), `N2` „Clara Heller“ (Ehe) und `N3` „Klara Heller“ (Schreibvariante) sind getrennt belegbar. `N2` verweist auf einen bekannten Zeitraum, `N3` auf die Schreibweise eines Melderegisters. Die Anzeige verweist auf `N1`. Suche nach allen drei Formen liefert dieselbe Person. Ein Anzeigenamenwechsel ändert weder Namen noch Belege.

## 2. Zwei widersprüchliche Geburtsdaten

`E1` ist die Geburt von Emil (`P2`), deren Vorkommen bejaht ist. Ihre Datumsfrage `Q1` enthält `A1` „12. März 1911“ und `A2` „12. März 1912“. Drei Fundstellen aus zwei Registerquellen dokumentieren die Datierung.

| Fundstelle | Aussage | Bewertung |
| --- | --- | --- |
| `F1` Geburtsregister, Eintrag 14 | `A1` | unterstützt |
| `F3` Randnachtrag der Taufmatrikel, Blatt 5 | `A1` | unterstützt |
| `F2` Schulregister, Eintrag 51 | `A2` | unterstützt |
| `F2` Schulregister, Eintrag 51 | `A1` | widerspricht |

`Q1` zeigt zuerst auf `A1`. Wenn die Herkunft des ersten Eintrags neu bewertet wird, kann die Auswahl atomar zu `A2` wechseln. Anschließend zeigen Karte, Liste und Profil die Angabe von 1912 samt Status. Alle vier Bewertungen bleiben erhalten. Wird die Auswahl aufgehoben, erscheint die offene Datumsfrage mit zwei möglichen Angaben.

## 3. Biologische und adoptive Eltern

Emil (`P2`) hat zwei bevorzugte biologische Kanten von Clara (`P1`) und Paul (`P3`) sowie eine bevorzugte Adoptivkante von Otto (`P4`). Jede Kante entsteht aus einer eigenen Elternfrage. Der Adoptionsbeschluss belegt die konkrete Aussage über Otto. Ein optionaler Adoptionsvorgang in der Zeitleiste beschreibt den historischen Akt, der Beschluss kann zusätzlich dessen Datum stützen. Emils Zugehörigkeit zu Geburts- und Adoptivfamilie sind zwei unabhängig ausgewählte Mitgliedschaften. Zwei konkurrierende Zuordnungen derselben vorläufigen Unterbringung können daneben in einer gemeinsamen Mitgliedschaftsfrage stehen. Die Ahnenansicht kann biologische Vorfahren filtern, während das Profil beide Beziehungstypen zeigt.

## 4. Alternative Elternschaft mit Zyklusprüfung

In der biologischen Elternfrage `Q2` für Emil ist Paul (`P3`) bevorzugt. Eine unsichere Lesart nennt Ernst (`P5`). Sie ist alternative Aussage `A5` und bleibt samt Beleg ohne zusätzliche Standardkante. Der bevorzugte Graph enthält zugleich `Emil → Ida → Ernst`. Ein Wechsel zu `Ernst → Emil` würde einen Zyklus schließen. Die Änderung wird abgewiesen, `A5` bleibt erforschbar. Eine spätere, begründete Korrektur von `Ida → Ernst` kann gemeinsam mit der Auswahl von `A5` vorgenommen werden, sofern der Endzustand azyklisch ist. Fehlen alle Kandidaten, bleibt die Frage offen. „Vater unbekannt“ kann ausdrücklich dokumentiert werden, ohne einen Personenknoten anzulegen.

## 5. Wiederverheiratung nach Scheidung

Verband `V1` enthält die Episoden `EP1` und `EP2`. Beide haben bevorzugte Beteiligungsaussagen über Rosa (`P6`) und Karl (`P7`). In `EP1` sind Heirat 1909 und Scheidung 1915 je ein eigenes Ereignis. In `EP2` steht die zweite Heirat 1918. Ein gemeinsam zugeordnetes Kind kann eine Mitgliedschaft in `V1` haben und ist unabhängig über seine Elternfragen verknüpft. Dasselbe Modell trägt zwei kinderlose Ehen. Eine Listenzeile je Episode kann beide Phasen zeigen, die Baumansicht kann die Partnerlinie desselben Paars bündeln und die Episoden im Detail öffnen.

## 6. Halbgeschwister und Ahnenimplex

Die bevorzugten biologischen Eltern von Lia seien Anna und Ben, jene von Tim Anna und Ole. Für Lia und Tim sind die jeweils zwei Zuordnungen vollständig geklärt. Daraus folgt „Halbgeschwister“. Liegt von Tim nur Anna vor, bleibt der weitere Elternteil offen. Zwei Kinder mit denselben zwei vollständig geklärten Eltern sind Vollgeschwister.

Für Mara gilt zusätzlich folgender fiktiver, azyklischer Ausschnitt.

```mermaid
flowchart TD
    G["Gerda"]
    B["Ben"]
    O["Ole"]
    A["Anna"]
    L["Lia"]
    T["Tim"]
    M["Mara"]
    G --> B
    G --> O
    B --> L
    O --> T
    A --> L
    A --> T
    L --> M
    T --> M
```

Gerda liegt auf den Pfaden Gerda → Ben → Lia → Mara und Gerda → Ole → Tim → Mara. Beide Pfade verweisen auf eine Personen-ID. Eine Tafel kann zwei Instanzen derselben Person zeigen. Die Verwandtschaft von Maras Eltern löst keine Alters-, Ehe- oder Abstammungssperre aus. Eine zusätzliche Kante Mara → Gerda wäre dagegen zyklisch.

## 7. Julianisches Datum

Eine fiktive Taufmatrikel schreibt „am 29. Februarii 1700 alten Stils“. Die Datumsaussage übernimmt exakt den Wortlaut, interpretiert die Grenze mit Kalender julianisch, Jahreszahl 1700, Monat 2 und Tag 29 und vermerkt den Stil. Für die kalendarische Suche entspricht das dem 11. März 1700 im proleptisch gregorianischen Kalender. Diese Projektion bleibt getrennt und ändert den Originaltag nicht. „Februarii 1700“ in derselben Überlieferung hätte Monatspräzision. Eine unlesbare Wendung „nach der Lücke im Register“ bleibt ohne berechnete Sortiergrenze.

## 8. Ort mit wechselnder Verwaltungszugehörigkeit

`O1` ist das fiktive Uferfelde. Die Namensform „Uferfeldt“ gilt nach den vorhandenen Belegen vor 1880. Auf der administrativen Ebene führt eine Zuordnung von `O1` zum Amt Westufer bis Ende 1880 und die folgende ab Anfang 1881 zum Kreis Mühlgrund. Die präsentierte Taufe 1877 zeigt den damaligen Bezug. Bei einer unsicheren Datierung zwischen 1879 und 1882 bleibt der Verwaltungsbezug offen und beide Möglichkeiten können angezeigt werden. „Uferfeldt bey der Mühle“ kann zunächst ohne Orts-ID stehen und später als Deutung auf `O1` verweisen.

## 9. Ein Kirchenbucheintrag für mehrere Aussagen

Kirchenbuch `S1` hat den Eintrag `F10` auf Blatt 22 und eine Transkription `T1`. Die Fundstelle stützt die Geburt am 12. März, die Taufe am 18. März, eine Namensform und die Aussage über eine biologische Elternrolle. Vier Belegzuordnungen verwenden dieselbe Fundstellen-ID. Wird nur die Lesart des Elternnamens strittig, können Bewertung und Ausnahmebegründung allein an diesem Beleglink geändert werden.

## 10. Ein digitales Dokument für mehrere Fundstellen

`M1` ist der synthetische PDF-Scan eines Registerbands. Fundstelle `F10` referenziert Seite 6 und `F11` Seite 7 innerhalb der Datei. `F10` kann zusätzlich ein Foto von Blatt 22 referenzieren. Metadaten und Segmente unterscheiden den Abruf, die Fachbelege bleiben unabhängig von der Datei. Das Entfernen der Verknüpfung `F10–M1` lässt `F11–M1` bestehen. Der Löschversuch für `M1` wird wegen dieser verbleibenden Referenz abgewiesen.

## 11. Zwei getrennte Projekte

Projekt `T-A` und Projekt `T-B` haben jeweils eine „Clara Ahrens“ und importieren aus unterschiedlichen Dateien eine externe Referenz `@I17@`. Beide Personen behalten separate interne IDs. Alex besitzt `T-A` und darf in `T-B` nur lesen. Der Versuch, Claras Fundstelle aus `T-B` an eine Aussage in `T-A` zu binden, wird abgewiesen. Das gilt auch für ein bekanntes Medien-ID-Pfadpaar ohne Projektmitgliedschaft. Projektstatistik und Suche bleiben getrennt.

## 12. Kontrolliertes Zusammenführen

`P21` „Grete Sand“ und `P22` „Margarethe Sand“ im selben Projekt fallen durch Namensformen, dieselbe Taufquelle und zusammenpassende Ortsangaben auf. Die Vorschau zeigt beide Profile, eine konkurrierende Geburt, zwei Elternfragen und Links aus einer Forschungsnotiz. Der Benutzer bestätigt `P21` als Ziel, ordnet dieselben Elternfragen einander zu und entscheidet ausdrücklich über die bevorzugte Datumsangabe. Die Fachfragen erhalten die bisherigen Aussage-IDs und Belege. Ein fachlich identischer aktiver Kantenkandidat wird konsolidiert, frühere ID, Bezüge und Herkunft bleiben im historischen Zustand erreichbar. Notiz und Fokus zeigen auf `P21`. Die alte Personen-ID `P22` führt projektintern ebenfalls zu `P21`. Der Merge wird protokolliert. Würde der vereinigte Bestand eine Selbstkante oder einen Zyklus im bevorzugten Graph erzeugen, muss die Vorschau eine auflösbare Neuklassifikation bzw. Aufhebung der Auswahl verlangen. Ohne valide Entscheidung bleibt der gesamte Bestand im Ausgangszustand.
