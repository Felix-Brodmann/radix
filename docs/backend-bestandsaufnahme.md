# Technische Bestandsaufnahme für Etappe 3

Stand nach dem Frontend- und Mock-API-Prototyp. Die offenen Fragen beschreiben Entscheidungspunkte für das Fachmodell und die spätere SQLite-Integration. [API-Vertrag](../openapi/legacy/prototype-0.4.1.yaml) · [Vorläufiges Datenmodell](data-model.md)

## Entitäten und Verantwortlichkeiten

| Entität | Bestand im Prototyp | Beziehungen und Kardinalitäten |
| --- | --- | --- |
| Projekt | Stabile ID, Name, optionaler Ortsanzeigetext, Standardfokus | Besitzt 0 bis n Personen, Familien, Ereignisse, Orte, Quellen, Belege und Notizen. Fokus verweist bei einem befüllten Projekt auf eine Person desselben Projekts. |
| Person | Anzeigename, Geburtsname, Ehename, alternative Namen, historischer Geburts- und Todesfreitext als Rückfallwerte, Beruf, Porträtindex, Bearbeitungsanzeige | Gehört zu genau einem Projekt. Optionaler Geburtsort. Kann mehreren Familien angehören und mehreren Ereignissen zugeordnet sein. |
| Familienverband | Typ Ehe, Partnerschaft, Elternverband oder unbekannter Status. Optionaler Familienname. | 0 bis 2 Erwachsene und 0 bis n Kinder, mit mindestens einem Kind oder zwei Partnern. Ehe und Partnerschaft verlangen zwei Erwachsene. |
| Mitgliedschaft | Die Rollenlisten für Erwachsene und Kinder im Familienverband. | Eine Person einmal je Verband und Rolle. Keine gleichzeitige Erwachsenen- und Kindrolle im selben Verband. |
| Elternschaft | Kanonische gerichtete Kante mit Typ biologisch, adoptiv oder sozial. | Genau ein Verband, ein Erwachsener und ein Kind dieses Verbands. Pro Projekt höchstens eine Kante für dasselbe Eltern-Kind-Paar. Geschwister werden aus diesem Bestand abgeleitet. |
| Ereignis | Typ, optionale Bezeichnung, Beschreibung, Originaldatum, optionale Genauigkeit | Mindestens ein Bezug zu einer Person oder einer Familie. Je höchstens eine Person, Familie und ein Ort. Bei doppeltem Bezug muss die Person Mitglied der Familie sein. |
| Ort | Name, Alternativnamen, geografische Freitextzuordnung, optionales Koordinatenpaar | 0 bis n Personen oder Ereignisse dürfen denselben Ort referenzieren. |
| Quelle | Titel, Kategorie, Autor oder Herausgeber, Archiv, Signatur, Zeitraum, optionale URL und Beschreibung | 0 bis n Belege, optional von Notizen referenziert. |
| Beleg | Fundstelle, Transkription, Belegnotiz, Aussagebezeichnung und Wert, Einordnung, optionaler Vertrauenswert | Genau eine Quelle und genau ein Bezug. Ziele sind Person, Ereignis oder Elternschaft über das Tripel Familie, Eltern-ID, Kind-ID. |
| Forschungsnotiz | Titel, Plaintext, Status, Erstellungs- und Änderungszeit, optional übernommener relativer Zeittext | 0 bis n Links zu Personen, Familien, Ereignissen und Quellen im selben Projekt. |
| Graphausschnitt | Abgeleitete Generationsreihen und Markierung gemeinsamer Vorfahren | Projektion für Fokus, Richtung und Tiefe. Keine eigene Persistenz und keine duplizierten Personen. |

Theme, Projektwahl, Listenfilter und Favoriten gehören zum UI-Zustand. Auswahl und Theme nutzen Web Storage, Favoriten und Filter leben im Arbeitsspeicher. Porträts der Demo sind statische Assets. Benutzerkonten, Medienobjekte, echte Archive als eigene Entitäten und Importaufträge sind fachliche Ausbaustufen.

## REST-Verantwortlichkeiten

Alle Pfade sind relativ zu `/api/v1`. Der Vertrag 0.4.1 enthält 28 Operationen.

| Pfad | Methoden und Antwort |
| --- | --- |
| `/trees` | GET liefert Projekt-ID und Name. POST legt ein leeres Projekt an und liefert den Arbeitsbereich. |
| `/trees/{treeId}` | PATCH benennt um und liefert den Arbeitsbereich. DELETE löscht das bestätigte Projekt mit allen projektbezogenen Daten und liefert die verbleibende Projektliste. |
| `/trees/{treeId}/workspace` | GET liefert den vollständigen kleinen Projektbestand für die Arbeitsansichten. |
| `/trees/{treeId}/graph` | GET liefert den Ausschnitt mit Fokusperson, Richtung und Tiefe 1 oder 2. |
| `/trees/{treeId}/persons[/{personId}]` | POST auf der Sammlung, PUT und DELETE an der Einzelressource. Antworten enthalten den aktualisierten Arbeitsbereich. |
| `/trees/{treeId}/families[/{familyId}]` | POST, PUT und DELETE. Familien schreiben Mitgliedschaften und Elternschaften gemeinsam mit optional inline angelegten Personen. |
| `/trees/{treeId}/{events,places,sources,citations,notes}[/{recordId}]` | Je Sammlung POST, je Einzelressource PUT und DELETE. Rückgabe ist der aktualisierte Arbeitsbereich. |
| `/demo/reset` | POST ersetzt die Mock-Daten nach UI-Bestätigung und liefert die Projektliste. Die Aktion ist für den Demobetrieb vorgesehen. |

Openapi-typescript erzeugt die Typen. Openapi-fetch spricht dieselbe Origin an. TanStack Query trennt Projektliste, Arbeitsbereich und Graph anhand ihrer Schlüssel. Mutationen aktualisieren Arbeitsbereich und Projektliste aus der Antwort und invalidieren abhängige Graphabfragen. Begonnene Graphabfragen werden vor dem Cache-Wechsel abgebrochen. Die Browser-App nutzt MSW im Entwicklungs- und expliziten Demo-Modus. Der Produktions-Smoke-Test verwendet Antworten an derselben Origin und prüft, dass der Browser keinen Service Worker registriert.

## Validierung und Integrität

- Pflichttexte, Längen und Enum-Werte werden im simulierten Backend geprüft. Personen unterstützen bis zu zehn Namensvarianten, Orte bis zu 30 alternative Namen. Freitext für Ereignisdaten bleibt erhalten. Bei den bisherigen Personenfeldern werden exakte ISO-Daten und die Reihenfolge einfacher Jahresangaben geprüft. Koordinaten müssen paarweise und innerhalb der geografischen Grenzen vorliegen. Quellenlinks verwenden HTTP oder HTTPS.
- IDs sind im Kontext des Projekts aufzulösen. Familienmitgliedschaften, Elternrollen, Belegziele und Notizlinks werden gegen das aktuelle Projekt geprüft. Dubletten, Selbstbeziehungen und Abstammungszyklen werden für den gesamten Projektgraphen abgewiesen. Alter und Geschlecht begrenzen die Zuordnung nicht.
- Belegte Elternschaftskanten können erst nach Auflösung ihrer Belegverknüpfungen geändert werden. Belegte Ereignisse dürfen bei unverändertem Ziel weiter präzisiert werden. Referenzierte Personen, Orte, Quellen und Ereignisse sind vor Löschung geschützt. Bevorzugte Belege benötigen vor Löschung eine Umstufung. Verknüpfte Ereignisse mit Personenbezug bleiben bei einer zulässigen Familienlöschung erhalten. Familienbezogene Notizen und Belege sowie eigenständige Familienereignisse können die Löschung blockieren.
- Eine bevorzugte Angabe je Ziel und Aussagebezeichnung ist zulässig. Mehrere andere oder widersprüchliche Belege bleiben erhalten. Die Einordnung als bevorzugt ändert weder Originaldatum noch andere Datensätze.
- Die API verwendet 400 für ungültige Eingaben, 404 für unbekannte Route-Ressourcen, 409 für fachliche Konflikte und 500 für unerwartete Fehler. Der Mock-Code `invalid_mock_snapshot` wird bei beschädigtem oder inkonsistentem Local Storage verwendet. Die UI bietet Wiederholen und einen bestätigten Reset an. Leseversuche, Fehler und Abbruch lassen den vorhandenen Wert unverändert.

## Konsequenzen für Go und SQLite

1. **Transaktionsgrenzen.** Familienanlage mit neuen Personen, Mitgliedschaften und Kanten, Familienauflösung mit erlaubtem Lösen von Referenzen sowie Projektlöschung jeweils in einer Transaktion. Die API liefert den gesicherten Stand nach dem Commit. Für Teilfehler muss der ursprüngliche Stand vollständig erhalten bleiben.
2. **Erzwingbare Projektgrenzen.** Für abhängige Tabellen projektbezogene Fremdschlüssel und Eindeutigkeit prüfen. Die Beziehung zwischen Verbandsmitgliedschaft und Elternschaft soll über eindeutige Referenzen verankert werden. Rekursive Zyklusprüfung und Änderung müssen denselben transaktionalen Stand verwenden.
3. **Referenzschutz und Indizes.** Restriktives Löschen für belegte Entitäten, gezielte Auflösung für optionale Referenzen und ausdrücklich bestätigtes Entfernen eines ganzen Projekts. Indizes für Projekt, Eltern- und Kindreferenzen, Beteiligungen und Belegzuordnungen sind für Tiefenabfragen und Löschschutz relevant. Polymorphe Belegziele brauchen im endgültigen Schema eine referenziell erzwingbare Abbildung.
4. **Datenbankbetrieb.** Fremdschlüssel je Verbindung, Migrationen und Versionsprüfung, kurze Schreibtransaktionen sowie konsistente Backups inklusive späterer Medienablage planen. Das lokale Demo-JSON ist Testmaterial und kein produktives Austauschformat.
5. **HTTP-Vertrag.** Detailabfragen und Paginierung für größere Projekte, strukturierte Backend-Validierungsfehler, Revisions- oder Konfliktstrategie und Trennung der produktiven API vom Demoreset konkretisieren. Fehlerhafte API-Routen sollen eine JSON-Fehlerantwort liefern. Die SPA-Fallback-Regel ist auf UI-Routen zu begrenzen.

## Offene Entscheidungen vor dem relationalen Entwurf

- Aussage-IDs für mehrere Belege zur selben Aussage und eine fachliche Trennung zwischen Aussage, Bewertung und ausgewählter Anzeige.
- Widersprüchliche Elternschaftsaussagen, mehrere mögliche Elternrollen und die Ableitung aus lückenhaften Quellen. Der aktuelle kanonische Graph akzeptiert eine Kante je Eltern-Kind-Paar.
- Wiederverheiratungen desselben Paars, historische Gültigkeit sowie mehrere Beteiligte an einem Ereignis.
- Historische Datumsqualifikatoren, Kalender, Originalangaben und getrennte Sortiergrenzen. Strukturierte Orts-Hierarchien mit historischer Gültigkeit und Namensvarianten.
- Größere und dichtere Graphen, Zeilenordnung, Sichtbarkeitsbudget jenseits der Tiefenbegrenzung und Darstellung gemeinsamer Vorfahren.
- GEDCOM-Abbildung von `FAM`-Rollen, mehrdeutiger Zugehörigkeit, gemischten Elternschaftstypen, Quellenzitaten und unbekannten Daten. Unterschiedliche Fähigkeiten der Zielformate erfordern dokumentierte Abbildung und Verlusthinweise.
- Zugriffsschutz, Revisionsprüfung und Transaktionskonflikte im späteren Betrieb. Der Mock-Speicher sichert Reload innerhalb eines Browserprofils und einer Origin. Gleichzeitige Bearbeitung über mehrere Tabs und produktive Wiederherstellung sind eigene Funktionen.
