# Vorläufiges Beziehungsmodell · Etappe 2.3

```mermaid
erDiagram
    PROJEKT ||--o{ PERSON : enthaelt
    PROJEKT ||--o{ FAMILIENVERBAND : enthaelt
    FAMILIENVERBAND ||--|{ MITGLIEDSCHAFT : gruppiert
    PERSON ||--o{ MITGLIEDSCHAFT : nimmt_teil
    FAMILIENVERBAND ||--o{ ELTERNSCHAFT : besitzt
    PERSON ||--o{ ELTERNSCHAFT : als_Elternteil
    PERSON ||--o{ ELTERNSCHAFT : als_Kind
    PERSON ||--o{ EREIGNIS : hat
    FAMILIENVERBAND o|--o{ EREIGNIS : ordnet_optional_zu
```

Das Diagramm beschreibt den fachlichen Stand des Prototyps. Im JSON-Vertrag liegen die Mitgliedschaften als Rollenlisten `adults` und `children` am Familienverband. Ein Verband hat höchstens zwei Erwachsenenplätze und beliebig viele Kinder. Ehe, Partnerschaft ohne Ehe, Elternverband und unbekannter Partnerschaftsstatus sind unterscheidbar. Ein Erwachsenenplatz im Elternverband begründet keine Partnerschaft.

## Kanonische Beziehungen

- `Family.parentages` ist die einzige Quelle für Eltern-Kind-Beziehungen. Eine Kante verbindet einen Erwachsenen und ein Kind desselben Verbands. Sie trägt den Typ biologisch, adoptiv oder sozial. Familienmitgliedschaft allein erzeugt keine Abstammungskante.
- Unbekannte Eltern brauchen keinen Personendatensatz. Ein Kind kann einem Verband zugeordnet sein, obwohl nur ein Elternteil bekannt ist oder alle Elternangaben fehlen. Ein Kind kann mehreren Verbänden angehören, etwa seiner Geburts- und Adoptivfamilie.
- Geschwister werden aus der Menge bekannter biologischer Eltern abgeleitet. Zwei identische, vollständig bekannte Elternmengen ergeben Vollgeschwister. Ein bekannter gemeinsamer Elternteil und vollständig bekannte abweichende Eltern ergeben Halbgeschwister. Bei fehlenden Angaben bleibt die genauere Einstufung offen.
- Ein Eltern-Kind-Paar hat in dieser Etappe projektweit genau einen Typ und einen besitzenden Verband. Zwei Erwachsenen-IDs bilden höchstens einen Partnerschaftsverband. Mehrere Partnerschaften einer Person mit verschiedenen Personen sind möglich. Wiederverheiratungen desselben Paars, konkurrierende Aussagen und die zeitliche Gültigkeit von Beziehungen sind Modellfragen für Etappe 3.
- Vorhandene Ereignisse bleiben personengebunden. Die optionale Referenz `familyId` macht sie im Familienprofil auffindbar. Die Migration ordnet die bekannten Ehe- und Adoptionsereignisse der Ahrens-Demo zu. Beim Löschen des Verbands wird die Referenz gelöst, das Ereignis bleibt erhalten.

## Integrität, API und Speicherung

Das Projekt ist die Gültigkeitsgrenze für Personen-IDs. MSW prüft bei jedem Schreibzugriff Rollen, Selbstzuordnungen, Duplikate und gerichtete Zyklen über alle Elternschaftstypen zusammen. Die Validierung verwendet weder Alter noch Geschlecht. Eine inline erfasste Person und ihre Zuordnung werden in derselben Mutation gespeichert. Ein Validierungs- oder Speicherfehler belässt den gesamten gespeicherten Stand beim vorherigen Wert.

Ein Verband wird über `POST /trees/{treeId}/families` angelegt und über `PUT` oder `DELETE` auf der einzelnen Familienressource geändert. Das PUT ersetzt die Rollenlisten und Kanten des Verbands. Rollenwahl und Elternschaft sind getrennte Eingaben. Das Entfernen einer Kante oder eines Verbands löscht keine Personen. Solange eine Person in einem Verband referenziert ist, verhindert die API deren Löschung. Das Entfernen einer Mitgliedschaft mit verknüpftem Familienereignis wird abgewiesen. Beim bestätigten Auflösen des ganzen Verbands verbleiben diese Ereignisse in den Personenprofilen.

Der Mock-Speicher liest `radix-demo-v2` oder leitet beim ersten Zugriff die neue Struktur aus `radix-demo-v1` ab. Beim nächsten Schreibzugriff wird der migrierte Stand unter dem neuen Schlüssel gespeichert. Der alte Stand bleibt als Vorgängerversion erhalten. Jede erfolgreiche Mutation liefert den Arbeitsbereich für TanStack Query und invalidiert den Graph des Projekts. Der Speicher ist browser- und originbezogen. Parallele Bearbeitung über mehrere Tabs bleibt ohne Konfliktabgleich.

## Stammbaum

Die Sicht wird über Fokus, Richtung und Tiefe abgefragt. Generationen folgen den gerichteten Kanten. Partner teilen sich eine Zeile, sofern dies die Abstammungsordnung erhält. React Flow behält die Perspektive bei Änderungen derselben Abfrage. Eine Personen-ID erhält genau einen Knoten; ein gemeinsamer biologischer Vorfahr im gewählten Ausschnitt kann über mehrere Linien erreicht werden und ist entsprechend markiert. Geroutete Linien nutzen Zeilenzwischenräume und bei größeren Abständen die äußere Kante. Biologische, adoptive und soziale Elternschaft sind anhand der Linienart und in der Legende unterscheidbar. Sehr dichte Ausschnitte können weiterhin Linienkreuzungen aufweisen.

## GEDCOM-Abbildung für Etappe 3

Ein späterer Import kann einen GEDCOM-`FAM`-Datensatz auf einen Familienverband abbilden. Partner- und Kindreferenzen bestimmen zunächst die Mitgliedschaft. Elternschaftstypen werden aus der jeweiligen Version und den vorhandenen Angaben abgeleitet. Der Import muss unbekannte oder unklare Abstammung als solche erhalten. Beim Export werden die kanonischen Kanten sowie Familienrollen zusammen ausgewertet. Paarbezogene und gemischte Elternschaftstypen können je nach GEDCOM-Version auf Familienebene nicht verlustfrei darstellbar sein. Solche Fälle brauchen explizite Abbildungsregeln und einen Bericht.

Offen bleiben insbesondere stabile Belegverknüpfungen zu einzelnen Elternschaftsaussagen, Mehrdeutigkeiten in importierten Rollen, Halbgeschwister bei lückenhaften Angaben, weitere soziale Rollen, Wiederverheiratung desselben Paars und das Layout sehr großer Ausschnitte.
