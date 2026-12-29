# Vorläufiges genealogisches Datenmodell

> Dieser Stand dokumentiert die Mock-API aus Etappe 2. Die Grundlage für den Fachkern bilden das [Domänenmodell aus Etappe 3.1](domain-model.md) und seine [relationale Umsetzung aus Etappe 3.2](relational-data-model.md).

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
- Ereignisse können einer Person, einer Familie oder beiden zugeordnet sein. Beim Löschen eines Verbands bleiben Ereignisse mit Personenbezug erhalten. Eigenständige Familienereignisse, Notizverknüpfungen und Belege zu einer Kante schützen den Verband vor der Löschung.

## Integrität, API und Speicherung

Das Projekt ist die Gültigkeitsgrenze für Personen-IDs. MSW prüft bei jedem Schreibzugriff Rollen, Selbstzuordnungen, Duplikate und gerichtete Zyklen über alle Elternschaftstypen zusammen. Die Validierung verwendet weder Alter noch Geschlecht. Eine inline erfasste Person und ihre Zuordnung werden in derselben Mutation gespeichert. Ein Validierungs- oder Speicherfehler belässt den gesamten gespeicherten Stand beim vorherigen Wert.

Ein Verband wird über `POST /trees/{treeId}/families` angelegt und über `PUT` oder `DELETE` auf der einzelnen Familienressource geändert. Das PUT ersetzt die Rollenlisten und Kanten des Verbands. Rollenwahl und Elternschaft sind getrennte Eingaben. Das Entfernen einer Kante oder eines Verbands löscht keine Personen. Solange eine Person in einem Verband referenziert ist, verhindert die API deren Löschung. Das Entfernen einer Mitgliedschaft mit verknüpftem Familienereignis wird abgewiesen. Beim bestätigten Auflösen des ganzen Verbands verbleiben diese Ereignisse in den Personenprofilen.

Der Mock-Speicher lädt den jeweils neuesten Stand. Stände aus `radix-demo-v1` und `radix-demo-v2` werden beim Lesen auf das Forschungsmodell migriert und beim nächsten Schreibzugriff unter `radix-demo-v3` gespeichert. Ältere Schlüssel bleiben als Vorgängerversion erhalten. Jede erfolgreiche Mutation liefert den Arbeitsbereich für TanStack Query und invalidiert den Graph des Projekts. Der Speicher ist browser- und originbezogen. Parallele Bearbeitung über mehrere Tabs bleibt ohne Konfliktabgleich.

## Stammbaum

Die Sicht wird über Fokus, Richtung und Tiefe abgefragt. Generationen folgen den gerichteten Kanten. Partner teilen sich eine Zeile, sofern dies die Abstammungsordnung erhält. React Flow behält die Perspektive bei Änderungen derselben Abfrage. Eine Personen-ID erhält genau einen Knoten; ein gemeinsamer biologischer Vorfahr im gewählten Ausschnitt kann über mehrere Linien erreicht werden und ist entsprechend markiert. Geroutete Linien nutzen Zeilenzwischenräume und bei größeren Abständen die äußere Kante. Biologische, adoptive und soziale Elternschaft sind anhand der Linienart und in der Legende unterscheidbar. Sehr dichte Ausschnitte können weiterhin Linienkreuzungen aufweisen.

## GEDCOM-Abbildung für Etappe 3

Ein späterer Import kann einen GEDCOM-`FAM`-Datensatz auf einen Familienverband abbilden. Partner- und Kindreferenzen bestimmen zunächst die Mitgliedschaft. Elternschaftstypen werden aus der jeweiligen Version und den vorhandenen Angaben abgeleitet. Der Import muss unbekannte oder unklare Abstammung als solche erhalten. Beim Export werden die kanonischen Kanten sowie Familienrollen zusammen ausgewertet. Paarbezogene und gemischte Elternschaftstypen können je nach GEDCOM-Version auf Familienebene nicht verlustfrei darstellbar sein. Solche Fälle brauchen explizite Abbildungsregeln und einen Bericht.

Offen bleiben Mehrdeutigkeiten in importierten Rollen, weitere soziale Rollen, Wiederverheiratung desselben Paars und das Layout sehr großer Ausschnitte.

## Forschungsmodell · Etappe 2.4

```mermaid
erDiagram
    PROJEKT ||--o{ ORT : verwaltet
    ORT o|--o{ PERSON : geburtsort
    ORT o|--o{ EREIGNIS : findet_statt
    PERSON o|--o{ EREIGNIS : beteiligt
    FAMILIENVERBAND o|--o{ EREIGNIS : betrifft
    PROJEKT ||--o{ QUELLE : verwaltet
    QUELLE ||--o{ BELEG : enthaelt
    BELEG }o--|| AUSSAGEBEZUG : dokumentiert
    PROJEKT ||--o{ FORSCHUNGSNOTIZ : verwaltet
    FORSCHUNGSNOTIZ ||--o{ NOTIZVERKNUEPFUNG : verknuepft
```

- **Ereignis.** Typ, optionale Bezeichnung, Beschreibung, Ort und Originaldatum. Eine optionale Genauigkeit stammt aus der Eingabe. Sortierung in der Zeitleiste orientiert sich am ersten erkennbaren Jahr. Mindestens eine Person oder Familie ist erforderlich. Bei beiden Bezügen muss die Person Mitglied der Familie sein. Explizite Geburts- und Todesereignisse bestimmen die kompakte Anzeige. Die bisherigen Personfelder bleiben als Fallback erhalten.
- **Ort.** Projektbezogener wiederverwendbarer Datensatz mit historischen Namen, geografischer Zuordnung als Text und optionalem Koordinatenpaar. Personen und Ereignisse referenzieren seine ID. Historische Verwaltungsgrenzen und Orts-Hierarchien bleiben Modellfragen.
- **Quelle und Beleg.** Eine Quellenbeschreibung kann viele konkrete Fundstellen haben. Der Beleg enthält Fundstelle, transkribierten Text, Forschungsnotiz, Aussagebezeichnung und überlieferten Wert. Der Typ des Zielbezugs bestimmt, ob eine Personen-ID, eine Ereignis-ID oder das Tripel aus Familie, Eltern-ID und Kind-ID verwendet wird. Die API verifiziert Ziel und Quelle innerhalb desselben Projekts.
- **Aussagen und Widersprüche.** Pro Ziel und gleich benannter Aussage ist eine bevorzugte Angabe zulässig. Alternative, widersprüchliche und unbewertete Angaben bleiben sichtbar und behalten ihren eigenen überlieferten Wortlaut. Die Einordnung eines Belegs verändert das erfasste Ereignisdatum nicht. Ein Vertrauenswert ist eine optionale Einschätzung.
- **Forschungsnotiz.** Plaintext, Status und beliebige projektbezogene Links zu Personen, Familien, Ereignissen und Quellen. Neue Notizen speichern Erstellungs- und Änderungszeitpunkte. Migrierte Angaben wie „Gestern“ bleiben Originaltext. Ein exakter Erstellungszeitpunkt wird nur bei neuen Notizen gespeichert.
- **Integrität.** Referenzierte Quellen, Orte und Ereignisse werden vor Löschung geschützt. Bevorzugte Belege müssen vor dem Löschen umgestuft werden. Belegte Elternschaftskanten können erst nach dem Lösen ihrer Belege geändert werden. Änderungen an Belegziel, Fundstelle und Einordnung erfolgen über die Belegbearbeitung.

### Offene Fragen für Etappe 3

Eigenständige Aussage-IDs und mehrere Belege pro Aussage, differenzierte Widerspruchsbeziehungen statt eines einzelnen Status pro Fundstelle, zeitabhängige Ortszuordnung, stabile IDs für Elternschaftskanten, mehrere Ereignisbeteiligte sowie strukturierte historische Datumswerte und Kalender. Die aktuelle API ist ein Prototypvertrag. Sie übernimmt Freitext und vorhandene Präzisionsangaben ohne Kalenderumrechnung.


## Integration und Übergabe

Der Mock-Speicher prüft beim Lesen die Version, die erforderlichen Felder und Listen, eindeutige IDs und zentrale referenzielle Regeln des migrierten Stands. Die jeweils neueste vorhandene Version ist maßgeblich. Fehler lassen den gespeicherten Wert bis zu einem bestätigten Reset unverändert. Die Browser-App hält Cache und Projektzustand getrennt. Das Datenmodell bleibt vorläufig.

Die vollständige Verantwortlichkeitsübersicht der Entitäten und Endpunkte einschließlich Transaktionsgrenzen, Löschregeln, GEDCOM-Fragen und Entscheidungspunkten für SQLite steht in der [technischen Bestandsaufnahme](backend-bestandsaufnahme.md).
