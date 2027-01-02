/* Generated from openapi/openapi.yaml. Do not edit. */

export interface paths {
    "/trees": {
        parameters: {
            query?: never;
            header?: never;
            path?: never;
            cookie?: never;
        };
        /** Zugängliche Projekte auflisten */
        get: operations["listTrees"];
        put?: never;
        /** Projekt mit eigener Owner-Mitgliedschaft anlegen */
        post: operations["createTree"];
        delete?: never;
        options?: never;
        head?: never;
        patch?: never;
        trace?: never;
    };
    "/trees/{treeId}": {
        parameters: {
            query?: never;
            header?: never;
            path?: never;
            cookie?: never;
        };
        /** Projektübersicht laden */
        get: operations["getTree"];
        /** Projekteinstellungen ersetzen */
        put: operations["updateTree"];
        post?: never;
        /** Projekt nach Bestätigung vollständig löschen */
        delete: operations["deleteTree"];
        options?: never;
        head?: never;
        patch?: never;
        trace?: never;
    };
    "/trees/{treeId}/members": {
        parameters: {
            query?: never;
            header?: never;
            path?: never;
            cookie?: never;
        };
        /** Projektmitgliedschaften lesen */
        get: operations["listProjectMembers"];
        put?: never;
        post?: never;
        delete?: never;
        options?: never;
        head?: never;
        patch?: never;
        trace?: never;
    };
    "/trees/{treeId}/members/{userId}": {
        parameters: {
            query?: never;
            header?: never;
            path?: never;
            cookie?: never;
        };
        get?: never;
        /** Mitglied einem Projekt zuordnen oder Rolle setzen */
        put: operations["setProjectMember"];
        post?: never;
        /** Projektmitgliedschaft entfernen */
        delete: operations["removeProjectMember"];
        options?: never;
        head?: never;
        patch?: never;
        trace?: never;
    };
    "/trees/{treeId}/owner-transfer": {
        parameters: {
            query?: never;
            header?: never;
            path?: never;
            cookie?: never;
        };
        get?: never;
        put?: never;
        /** Eigentümerschaft atomar übergeben */
        post: operations["transferProjectOwnership"];
        delete?: never;
        options?: never;
        head?: never;
        patch?: never;
        trace?: never;
    };
    "/trees/{treeId}/activity": {
        parameters: {
            query?: never;
            header?: never;
            path?: never;
            cookie?: never;
        };
        /**
         * Vollständige kompakte Änderungsnachweise für Owner lesen
         * @description Liefert Audit-Einträge einschließlich Akteur und Begründung ausschließlich für berechtigte Owner. Die Projektübersicht (GET /trees/{treeId}) liefert stattdessen redigierte ProjectActivity-Einträge ohne Akteur und Grund.
         */
        get: operations["listProjectActivity"];
        put?: never;
        post?: never;
        delete?: never;
        options?: never;
        head?: never;
        patch?: never;
        trace?: never;
    };
    "/trees/{treeId}/persons": {
        parameters: {
            query?: never;
            header?: never;
            path?: never;
            cookie?: never;
        };
        /** Personen auflisten und suchen */
        get: operations["listPersons"];
        put?: never;
        /** Person und Namensangaben gemeinsam anlegen */
        post: operations["createPerson"];
        delete?: never;
        options?: never;
        head?: never;
        patch?: never;
        trace?: never;
    };
    "/trees/{treeId}/persons/{personId}": {
        parameters: {
            query?: never;
            header?: never;
            path?: never;
            cookie?: never;
        };
        /** Personenprofil mit kanonischer Identität lesen */
        get: operations["getPerson"];
        put?: never;
        post?: never;
        /**
         * Unreferenzierte Person kontrolliert löschen
         * @description Entfernt eine unreferenzierte Person atomar. Ist die Person aktuell als projects.focus_person_id gesetzt und bestehen keine anderen Blocker, wird der Projektfokus auf NULL zurückgesetzt. Aktive Ziele vorhandener Personenweiterleitungen bleiben über delete_blocked (kind person_redirect) geschützt.
         */
        delete: operations["deletePerson"];
        options?: never;
        head?: never;
        patch?: never;
        trace?: never;
    };
    "/trees/{treeId}/persons/{personId}/resolution": {
        parameters: {
            query?: never;
            header?: never;
            path?: never;
            cookie?: never;
        };
        /** Alte oder aktive Personen-ID projektintern auflösen */
        get: operations["resolvePerson"];
        put?: never;
        post?: never;
        delete?: never;
        options?: never;
        head?: never;
        patch?: never;
        trace?: never;
    };
    "/trees/{treeId}/persons/{personId}/changes": {
        parameters: {
            query?: never;
            header?: never;
            path?: never;
            cookie?: never;
        };
        get?: never;
        put?: never;
        /** Namen und Lebensdaten in einem Personenedit ändern */
        post: operations["applyPersonChanges"];
        delete?: never;
        options?: never;
        head?: never;
        patch?: never;
        trace?: never;
    };
    "/trees/{treeId}/persons/{personId}/display-name": {
        parameters: {
            query?: never;
            header?: never;
            path?: never;
            cookie?: never;
        };
        get?: never;
        /** Bevorzugten Anzeigenamen setzen oder lösen */
        put: operations["setPersonDisplayName"];
        post?: never;
        delete?: never;
        options?: never;
        head?: never;
        patch?: never;
        trace?: never;
    };
    "/trees/{treeId}/persons/{personId}/families": {
        parameters: {
            query?: never;
            header?: never;
            path?: never;
            cookie?: never;
        };
        /** Bevorzugte Familienbezüge der Person lesen */
        get: operations["listPersonFamilies"];
        put?: never;
        post?: never;
        delete?: never;
        options?: never;
        head?: never;
        patch?: never;
        trace?: never;
    };
    "/trees/{treeId}/persons/{personId}/siblings": {
        parameters: {
            query?: never;
            header?: never;
            path?: never;
            cookie?: never;
        };
        /** Abgeleitete biologische Geschwister lesen */
        get: operations["listPersonSiblings"];
        put?: never;
        post?: never;
        delete?: never;
        options?: never;
        head?: never;
        patch?: never;
        trace?: never;
    };
    "/trees/{treeId}/persons/{personId}/timeline": {
        parameters: {
            query?: never;
            header?: never;
            path?: never;
            cookie?: never;
        };
        /** Zeitleiste mit Bevorzugung, Alternativzahl und Befundherkunft lesen */
        get: operations["getPersonTimeline"];
        put?: never;
        post?: never;
        delete?: never;
        options?: never;
        head?: never;
        patch?: never;
        trace?: never;
    };
    "/trees/{treeId}/persons/{personId}/citations": {
        parameters: {
            query?: never;
            header?: never;
            path?: never;
            cookie?: never;
        };
        /** Kontextfundstellen und Belege zu Aussagen der Person auflisten */
        get: operations["listPersonCitations"];
        put?: never;
        post?: never;
        delete?: never;
        options?: never;
        head?: never;
        patch?: never;
        trace?: never;
    };
    "/trees/{treeId}/families": {
        parameters: {
            query?: never;
            header?: never;
            path?: never;
            cookie?: never;
        };
        /** Familienverbände auflisten */
        get: operations["listFamilies"];
        put?: never;
        /** Familienverband mit fachlichem Anhaltspunkt anlegen */
        post: operations["createFamily"];
        delete?: never;
        options?: never;
        head?: never;
        patch?: never;
        trace?: never;
    };
    "/trees/{treeId}/families/{familyId}": {
        parameters: {
            query?: never;
            header?: never;
            path?: never;
            cookie?: never;
        };
        /** Familienprofil lesen */
        get: operations["getFamily"];
        /** Redaktionelles Verbandslabel ersetzen */
        put: operations["updateFamily"];
        post?: never;
        /** Verband nach ausdrücklichem Lösen seiner Bezüge entfernen */
        delete: operations["deleteFamily"];
        options?: never;
        head?: never;
        patch?: never;
        trace?: never;
    };
    "/trees/{treeId}/families/{familyId}/changes": {
        parameters: {
            query?: never;
            header?: never;
            path?: never;
            cookie?: never;
        };
        get?: never;
        put?: never;
        /** Mitgliedschaften, Episoden, Elternfragen und neue Personen gemeinsam ändern */
        post: operations["applyFamilyChanges"];
        delete?: never;
        options?: never;
        head?: never;
        patch?: never;
        trace?: never;
    };
    "/trees/{treeId}/families/{familyId}/memberships": {
        parameters: {
            query?: never;
            header?: never;
            path?: never;
            cookie?: never;
        };
        /** Mitgliedschaftsaussagen des Verbands lesen */
        get: operations["listFamilyMemberships"];
        put?: never;
        post?: never;
        delete?: never;
        options?: never;
        head?: never;
        patch?: never;
        trace?: never;
    };
    "/trees/{treeId}/families/{familyId}/parentages": {
        parameters: {
            query?: never;
            header?: never;
            path?: never;
            cookie?: never;
        };
        /** Explizit dem Verband zugeordnete Elternschaftsaussagen lesen */
        get: operations["listFamilyParentages"];
        put?: never;
        post?: never;
        delete?: never;
        options?: never;
        head?: never;
        patch?: never;
        trace?: never;
    };
    "/trees/{treeId}/families/{familyId}/episodes": {
        parameters: {
            query?: never;
            header?: never;
            path?: never;
            cookie?: never;
        };
        /** Eigenständige Partnerschaftsepisoden auflisten */
        get: operations["listPartnershipEpisodes"];
        put?: never;
        /** Weitere Partnerschaftsepisode anlegen */
        post: operations["createPartnershipEpisode"];
        delete?: never;
        options?: never;
        head?: never;
        patch?: never;
        trace?: never;
    };
    "/trees/{treeId}/families/{familyId}/episodes/{episodeId}": {
        parameters: {
            query?: never;
            header?: never;
            path?: never;
            cookie?: never;
        };
        /** Partnerschaftsepisode lesen */
        get: operations["getPartnershipEpisode"];
        /** Episodenlabel ersetzen */
        put: operations["updatePartnershipEpisode"];
        post?: never;
        /** Partnerschaftsepisode kontrolliert entfernen */
        delete: operations["deletePartnershipEpisode"];
        options?: never;
        head?: never;
        patch?: never;
        trace?: never;
    };
    "/trees/{treeId}/questions": {
        parameters: {
            query?: never;
            header?: never;
            path?: never;
            cookie?: never;
        };
        /** Fachfragen eines Ankers lesen */
        get: operations["listQuestions"];
        put?: never;
        /** Fachfrage optional mit erster Aussage anlegen */
        post: operations["createQuestion"];
        delete?: never;
        options?: never;
        head?: never;
        patch?: never;
        trace?: never;
    };
    "/trees/{treeId}/questions/{questionId}": {
        parameters: {
            query?: never;
            header?: never;
            path?: never;
            cookie?: never;
        };
        /** Fachfrage und ihre aktuelle Auswahl lesen */
        get: operations["getQuestion"];
        put?: never;
        post?: never;
        /** Leere nicht referenzierte Fachfrage entfernen */
        delete: operations["deleteQuestion"];
        options?: never;
        head?: never;
        patch?: never;
        trace?: never;
    };
    "/trees/{treeId}/questions/{questionId}/assertions": {
        parameters: {
            query?: never;
            header?: never;
            path?: never;
            cookie?: never;
        };
        /** Bevorzugte und alternative Aussagen auflisten */
        get: operations["listAssertions"];
        put?: never;
        /** Typisierte Variante optional mit Beleg und Fundstelle erfassen */
        post: operations["createAssertion"];
        delete?: never;
        options?: never;
        head?: never;
        patch?: never;
        trace?: never;
    };
    "/trees/{treeId}/assertions/{assertionId}": {
        parameters: {
            query?: never;
            header?: never;
            path?: never;
            cookie?: never;
        };
        /** Aussage mit stabiler ID lesen */
        get: operations["getAssertion"];
        /** Aussagestatus oder korrigierbare Angabe ersetzen */
        put: operations["updateAssertion"];
        post?: never;
        /** Unreferenzierte abgewählte Variante entfernen */
        delete: operations["deleteAssertion"];
        options?: never;
        head?: never;
        patch?: never;
        trace?: never;
    };
    "/trees/{treeId}/preferences": {
        parameters: {
            query?: never;
            header?: never;
            path?: never;
            cookie?: never;
        };
        get?: never;
        put?: never;
        /** Einzelne oder zusammengehörige Präferenzen gemeinsam wechseln */
        post: operations["changePreferences"];
        delete?: never;
        options?: never;
        head?: never;
        patch?: never;
        trace?: never;
    };
    "/trees/{treeId}/graph": {
        parameters: {
            query?: never;
            header?: never;
            path?: never;
            cookie?: never;
        };
        /** Begrenzten Stammbaumausschnitt lesen */
        get: operations["getGraph"];
        put?: never;
        post?: never;
        delete?: never;
        options?: never;
        head?: never;
        patch?: never;
        trace?: never;
    };
    "/trees/{treeId}/events": {
        parameters: {
            query?: never;
            header?: never;
            path?: never;
            cookie?: never;
        };
        /** Events auflisten */
        get: operations["listEvents"];
        put?: never;
        /** Event anlegen */
        post: operations["createEvent"];
        delete?: never;
        options?: never;
        head?: never;
        patch?: never;
        trace?: never;
    };
    "/trees/{treeId}/events/{eventId}": {
        parameters: {
            query?: never;
            header?: never;
            path?: never;
            cookie?: never;
        };
        /** Event lesen */
        get: operations["getEvent"];
        /** Event bearbeiten */
        put: operations["updateEvent"];
        post?: never;
        /** Event kontrolliert löschen */
        delete: operations["deleteEvent"];
        options?: never;
        head?: never;
        patch?: never;
        trace?: never;
    };
    "/trees/{treeId}/events/{eventId}/report-groups": {
        parameters: {
            query?: never;
            header?: never;
            path?: never;
            cookie?: never;
        };
        /** Befundgruppen einschließlich variantengenauer Mitglieder lesen */
        get: operations["listReportGroups"];
        put?: never;
        /** Zusammen überlieferte Aussagen in einer Befundgruppe verbinden */
        post: operations["createReportGroup"];
        delete?: never;
        options?: never;
        head?: never;
        patch?: never;
        trace?: never;
    };
    "/trees/{treeId}/events/{eventId}/report-groups/{reportId}": {
        parameters: {
            query?: never;
            header?: never;
            path?: never;
            cookie?: never;
        };
        /** Befundgruppe lesen */
        get: operations["getReportGroup"];
        /** Befundgruppe ersetzen */
        put: operations["updateReportGroup"];
        post?: never;
        /** Befundgruppe ohne Aussagen oder Belege entfernen */
        delete: operations["deleteReportGroup"];
        options?: never;
        head?: never;
        patch?: never;
        trace?: never;
    };
    "/trees/{treeId}/places": {
        parameters: {
            query?: never;
            header?: never;
            path?: never;
            cookie?: never;
        };
        /** Places auflisten */
        get: operations["listPlaces"];
        put?: never;
        /** Place anlegen */
        post: operations["createPlace"];
        delete?: never;
        options?: never;
        head?: never;
        patch?: never;
        trace?: never;
    };
    "/trees/{treeId}/places/{placeId}": {
        parameters: {
            query?: never;
            header?: never;
            path?: never;
            cookie?: never;
        };
        /** Place lesen */
        get: operations["getPlace"];
        /** Place bearbeiten */
        put: operations["updatePlace"];
        post?: never;
        /** Place kontrolliert löschen */
        delete: operations["deletePlace"];
        options?: never;
        head?: never;
        patch?: never;
        trace?: never;
    };
    "/trees/{treeId}/places/{placeId}/names": {
        parameters: {
            query?: never;
            header?: never;
            path?: never;
            cookie?: never;
        };
        /** Zugehörige Einträge lesen */
        get: operations["listPlaceNames"];
        put?: never;
        /** Eintrag anlegen */
        post: operations["createPlaceName"];
        delete?: never;
        options?: never;
        head?: never;
        patch?: never;
        trace?: never;
    };
    "/trees/{treeId}/places/{placeId}/names/{placeNameId}": {
        parameters: {
            query?: never;
            header?: never;
            path?: never;
            cookie?: never;
        };
        /** Eintrag lesen */
        get: operations["getPlaceName"];
        /** Eintrag ersetzen */
        put: operations["updatePlaceName"];
        post?: never;
        /** Eintrag kontrolliert löschen */
        delete: operations["deletePlaceName"];
        options?: never;
        head?: never;
        patch?: never;
        trace?: never;
    };
    "/trees/{treeId}/places/{placeId}/hierarchies": {
        parameters: {
            query?: never;
            header?: never;
            path?: never;
            cookie?: never;
        };
        /** Zugehörige Einträge lesen */
        get: operations["listPlaceHierarchies"];
        put?: never;
        /** Eintrag anlegen */
        post: operations["createPlaceHierarchy"];
        delete?: never;
        options?: never;
        head?: never;
        patch?: never;
        trace?: never;
    };
    "/trees/{treeId}/places/{placeId}/hierarchies/{hierarchyId}": {
        parameters: {
            query?: never;
            header?: never;
            path?: never;
            cookie?: never;
        };
        /** Eintrag lesen */
        get: operations["getPlaceHierarchy"];
        /** Eintrag ersetzen */
        put: operations["updatePlaceHierarchy"];
        post?: never;
        /** Eintrag kontrolliert löschen */
        delete: operations["deletePlaceHierarchy"];
        options?: never;
        head?: never;
        patch?: never;
        trace?: never;
    };
    "/trees/{treeId}/sources/{sourceId}/holdings": {
        parameters: {
            query?: never;
            header?: never;
            path?: never;
            cookie?: never;
        };
        /** Zugehörige Einträge lesen */
        get: operations["listHoldings"];
        put?: never;
        /** Eintrag anlegen */
        post: operations["createHolding"];
        delete?: never;
        options?: never;
        head?: never;
        patch?: never;
        trace?: never;
    };
    "/trees/{treeId}/sources/{sourceId}/holdings/{holdingId}": {
        parameters: {
            query?: never;
            header?: never;
            path?: never;
            cookie?: never;
        };
        /** Eintrag lesen */
        get: operations["getHolding"];
        /** Eintrag ersetzen */
        put: operations["updateHolding"];
        post?: never;
        /** Eintrag kontrolliert löschen */
        delete: operations["deleteHolding"];
        options?: never;
        head?: never;
        patch?: never;
        trace?: never;
    };
    "/trees/{treeId}/citations/{citationId}/transcriptions": {
        parameters: {
            query?: never;
            header?: never;
            path?: never;
            cookie?: never;
        };
        /** Zugehörige Einträge lesen */
        get: operations["listTranscriptions"];
        put?: never;
        /** Eintrag anlegen */
        post: operations["createTranscription"];
        delete?: never;
        options?: never;
        head?: never;
        patch?: never;
        trace?: never;
    };
    "/trees/{treeId}/citations/{citationId}/transcriptions/{transcriptionId}": {
        parameters: {
            query?: never;
            header?: never;
            path?: never;
            cookie?: never;
        };
        /** Eintrag lesen */
        get: operations["getTranscription"];
        /** Eintrag ersetzen */
        put: operations["updateTranscription"];
        post?: never;
        /** Eintrag kontrolliert löschen */
        delete: operations["deleteTranscription"];
        options?: never;
        head?: never;
        patch?: never;
        trace?: never;
    };
    "/trees/{treeId}/places/{placeId}/display-name": {
        parameters: {
            query?: never;
            header?: never;
            path?: never;
            cookie?: never;
        };
        get?: never;
        /** Anzeigenamen des Orts setzen oder lösen */
        put: operations["setPlaceDisplayName"];
        post?: never;
        delete?: never;
        options?: never;
        head?: never;
        patch?: never;
        trace?: never;
    };
    "/trees/{treeId}/sources": {
        parameters: {
            query?: never;
            header?: never;
            path?: never;
            cookie?: never;
        };
        /** Sources auflisten */
        get: operations["listSources"];
        put?: never;
        /** Source anlegen */
        post: operations["createSource"];
        delete?: never;
        options?: never;
        head?: never;
        patch?: never;
        trace?: never;
    };
    "/trees/{treeId}/sources/{sourceId}": {
        parameters: {
            query?: never;
            header?: never;
            path?: never;
            cookie?: never;
        };
        /** Source lesen */
        get: operations["getSource"];
        /** Source bearbeiten */
        put: operations["updateSource"];
        post?: never;
        /** Source kontrolliert löschen */
        delete: operations["deleteSource"];
        options?: never;
        head?: never;
        patch?: never;
        trace?: never;
    };
    "/trees/{treeId}/repositories": {
        parameters: {
            query?: never;
            header?: never;
            path?: never;
            cookie?: never;
        };
        /** Repositories auflisten */
        get: operations["listRepositories"];
        put?: never;
        /** Repository anlegen */
        post: operations["createRepository"];
        delete?: never;
        options?: never;
        head?: never;
        patch?: never;
        trace?: never;
    };
    "/trees/{treeId}/repositories/{repositoryId}": {
        parameters: {
            query?: never;
            header?: never;
            path?: never;
            cookie?: never;
        };
        /** Repository lesen */
        get: operations["getRepository"];
        /** Repository bearbeiten */
        put: operations["updateRepository"];
        post?: never;
        /** Repository kontrolliert löschen */
        delete: operations["deleteRepository"];
        options?: never;
        head?: never;
        patch?: never;
        trace?: never;
    };
    "/trees/{treeId}/citations": {
        parameters: {
            query?: never;
            header?: never;
            path?: never;
            cookie?: never;
        };
        /** Fundstellen einer Quelle oder eines typisierten Fachkontexts lesen */
        get: operations["listCitations"];
        put?: never;
        /** Fundstelle der Quelle anlegen */
        post: operations["createCitation"];
        delete?: never;
        options?: never;
        head?: never;
        patch?: never;
        trace?: never;
    };
    "/trees/{treeId}/citations/{citationId}": {
        parameters: {
            query?: never;
            header?: never;
            path?: never;
            cookie?: never;
        };
        /** Fundstelle mit Kennzahlen lesen */
        get: operations["getCitation"];
        /** Redaktionelle Fundstellenmetadaten ersetzen */
        put: operations["updateCitation"];
        post?: never;
        /** Fundstelle mit Referenzprüfung löschen */
        delete: operations["deleteCitation"];
        options?: never;
        head?: never;
        patch?: never;
        trace?: never;
    };
    "/trees/{treeId}/assertions/{assertionId}/evidence": {
        parameters: {
            query?: never;
            header?: never;
            path?: never;
            cookie?: never;
        };
        /** Bewertete Fundstellen zu einer Aussage auflisten */
        get: operations["listAssertionEvidence"];
        put?: never;
        post?: never;
        delete?: never;
        options?: never;
        head?: never;
        patch?: never;
        trace?: never;
    };
    "/trees/{treeId}/citations/{citationId}/evidence": {
        parameters: {
            query?: never;
            header?: never;
            path?: never;
            cookie?: never;
        };
        /** Alle belegten und widersprochenen Aussagen der Fundstelle auflisten */
        get: operations["listCitationEvidence"];
        put?: never;
        post?: never;
        delete?: never;
        options?: never;
        head?: never;
        patch?: never;
        trace?: never;
    };
    "/trees/{treeId}/assertions/{assertionId}/evidence/{citationId}": {
        parameters: {
            query?: never;
            header?: never;
            path?: never;
            cookie?: never;
        };
        get?: never;
        /** Aussage–Fundstelle-Paar anlegen oder Bewertung ersetzen */
        put: operations["setEvidence"];
        post?: never;
        /** Belegpaar kontrolliert lösen */
        delete: operations["removeEvidence"];
        options?: never;
        head?: never;
        patch?: never;
        trace?: never;
    };
    "/trees/{treeId}/citations/{citationId}/context": {
        parameters: {
            query?: never;
            header?: never;
            path?: never;
            cookie?: never;
        };
        /** Allgemeine Fundstellenkontexte lesen */
        get: operations["listCitationContext"];
        put?: never;
        post?: never;
        delete?: never;
        options?: never;
        head?: never;
        patch?: never;
        trace?: never;
    };
    "/trees/{treeId}/citations/{citationId}/context/{targetKind}/{targetId}": {
        parameters: {
            query?: never;
            header?: never;
            path?: never;
            cookie?: never;
        };
        get?: never;
        /** Allgemeinen Fundstellenkontext setzen */
        put: operations["setCitationContext"];
        post?: never;
        /** Allgemeinen Fundstellenkontext lösen */
        delete: operations["removeCitationContext"];
        options?: never;
        head?: never;
        patch?: never;
        trace?: never;
    };
    "/trees/{treeId}/notes": {
        parameters: {
            query?: never;
            header?: never;
            path?: never;
            cookie?: never;
        };
        /** Notes auflisten */
        get: operations["listNotes"];
        put?: never;
        /** Note anlegen */
        post: operations["createNote"];
        delete?: never;
        options?: never;
        head?: never;
        patch?: never;
        trace?: never;
    };
    "/trees/{treeId}/notes/{noteId}": {
        parameters: {
            query?: never;
            header?: never;
            path?: never;
            cookie?: never;
        };
        /** Note lesen */
        get: operations["getNote"];
        /** Note bearbeiten */
        put: operations["updateNote"];
        post?: never;
        /** Note kontrolliert löschen */
        delete: operations["deleteNote"];
        options?: never;
        head?: never;
        patch?: never;
        trace?: never;
    };
    "/trees/{treeId}/media": {
        parameters: {
            query?: never;
            header?: never;
            path?: never;
            cookie?: never;
        };
        /** Projektmedien auflisten */
        get: operations["listMedia"];
        put?: never;
        /** Projektmedium in validiertem Multipart-Upload anlegen */
        post: operations["uploadMedia"];
        delete?: never;
        options?: never;
        head?: never;
        patch?: never;
        trace?: never;
    };
    "/trees/{treeId}/media/{mediaId}": {
        parameters: {
            query?: never;
            header?: never;
            path?: never;
            cookie?: never;
        };
        /** Medienmetadaten lesen */
        get: operations["getMedia"];
        /** Titel und Rechtehinweis ersetzen */
        put: operations["updateMedia"];
        post?: never;
        /** Unverknüpftes Projektmedium löschen */
        delete: operations["deleteMedia"];
        options?: never;
        head?: never;
        patch?: never;
        trace?: never;
    };
    "/trees/{treeId}/media/{mediaId}/content": {
        parameters: {
            query?: never;
            header?: never;
            path?: never;
            cookie?: never;
        };
        /** Projektmedium vollständig oder als Bytebereich herunterladen */
        get: operations["downloadMedia"];
        put?: never;
        post?: never;
        delete?: never;
        options?: never;
        /** Metadaten und Byte-Range-Fähigkeit eines Projektmediums abfragen */
        head: operations["headMedia"];
        patch?: never;
        trace?: never;
    };
    "/trees/{treeId}/media/{mediaId}/links": {
        parameters: {
            query?: never;
            header?: never;
            path?: never;
            cookie?: never;
        };
        /** Fachliche Verknüpfungen des Mediums auflisten */
        get: operations["listMediaLinks"];
        put?: never;
        post?: never;
        delete?: never;
        options?: never;
        head?: never;
        patch?: never;
        trace?: never;
    };
    "/trees/{treeId}/media/{mediaId}/links/{targetKind}/{targetId}": {
        parameters: {
            query?: never;
            header?: never;
            path?: never;
            cookie?: never;
        };
        get?: never;
        /** Medium mit Person, Familie, Ereignis, Quelle oder Fundstelle verknüpfen */
        put: operations["setMediaLink"];
        post?: never;
        /** Medienverknüpfung lösen */
        delete: operations["removeMediaLink"];
        options?: never;
        head?: never;
        patch?: never;
        trace?: never;
    };
    "/trees/{treeId}/person-merges/preview": {
        parameters: {
            query?: never;
            header?: never;
            path?: never;
            cookie?: never;
        };
        get?: never;
        put?: never;
        /** Merge-Vorschau ohne Schreibvorgang berechnen */
        post: operations["previewPersonMerge"];
        delete?: never;
        options?: never;
        head?: never;
        patch?: never;
        trace?: never;
    };
    "/trees/{treeId}/person-merges": {
        parameters: {
            query?: never;
            header?: never;
            path?: never;
            cookie?: never;
        };
        get?: never;
        put?: never;
        /** Erneut geprüften Merge atomar ausführen */
        post: operations["mergePersons"];
        delete?: never;
        options?: never;
        head?: never;
        patch?: never;
        trace?: never;
    };
    "/trees/{treeId}/search": {
        parameters: {
            query?: never;
            header?: never;
            path?: never;
            cookie?: never;
        };
        /** Projektweit nach Quellen, Orten, Personen, Familien, Ereignissen und Notizen suchen */
        get: operations["searchProject"];
        put?: never;
        post?: never;
        delete?: never;
        options?: never;
        head?: never;
        patch?: never;
        trace?: never;
    };
}
export type webhooks = Record<string, never>;
export interface components {
    schemas: {
        UuidV7: string;
        NullableUuidV7: string | null;
        /**
         * Format: int64
         * @description Projektweiter fachlicher Commit-Stand.
         */
        Revision: number;
        /** Format: date-time */
        Timestamp: string;
        Cursor: string;
        LocalRef: string;
        /** @enum {string} */
        ProjectRole: "viewer" | "editor" | "owner";
        /** @enum {string} */
        ResearchStatus: "open" | "provisional" | "reviewed";
        /** @enum {string} */
        AssertionState: "active" | "withdrawn";
        /** @enum {string} */
        ParentageKind: "biological" | "adoptive" | "social" | "unclassified";
        /** @enum {string} */
        MembershipRole: "adult" | "child" | "other";
        /** @enum {string} */
        NameKind: "birth" | "married" | "given" | "alias" | "other";
        /** @description Standardarten birth, death, baptism, burial, marriage, divorce, residence, move, occupation, education oder custom. Weitere registrierte Schlüssel bleiben lesbar. */
        EventKind: string;
        /** @description Standardarten church, certificate, civil, census, newspaper, chronicle, book, website, other. */
        SourceKind: string;
        /** @enum {string} */
        NoteStatus: "open" | "in_progress" | "closed";
        /** @enum {string} */
        EvidenceDirection: "supports" | "contradicts" | "mixed" | "unassessed";
        /** @enum {string} */
        EvidenceQuality: "low" | "medium" | "high";
        /** Format: uri */
        HttpUrl: string;
        /** @enum {string} */
        ObjectKind: "project" | "member" | "person" | "family" | "episode" | "event" | "question" | "assertion" | "place" | "place_name" | "place_hierarchy" | "source" | "repository" | "holding" | "citation" | "transcription" | "report_group" | "note" | "media" | "external_identifier" | "person_redirect" | "audit";
        ResourceRef: {
            kind: components["schemas"]["ObjectKind"];
            id: components["schemas"]["UuidV7"];
        };
        EventTarget: {
            /** @enum {string} */
            kind: "person" | "family" | "episode";
            id: components["schemas"]["UuidV7"];
        };
        NoteTarget: {
            /** @enum {string} */
            kind: "person" | "family" | "episode" | "event" | "place" | "source" | "citation" | "assertion";
            id: components["schemas"]["UuidV7"];
        };
        CitationTarget: {
            /** @enum {string} */
            kind: "person" | "family" | "episode" | "event" | "place" | "place_name" | "place_hierarchy" | "source" | "repository";
            id: components["schemas"]["UuidV7"];
        };
        MediaTarget: {
            /** @enum {string} */
            kind: "person" | "family" | "event" | "source" | "citation";
            id: components["schemas"]["UuidV7"];
        };
        /** @enum {string} */
        ProblemCode: "method_not_allowed" | "invalid_request" | "invalid_cursor" | "session_required" | "permission_denied" | "origin_denied" | "not_found" | "reference_conflict" | "delete_blocked" | "duplicate_relationship" | "duplicate_question" | "duplicate_event" | "invalid_family_change" | "preference_cycle" | "place_cycle" | "assertion_locked" | "transcription_locked" | "merge_conflict" | "person_merged" | "last_owner" | "operation_id_reused" | "cursor_stale" | "media_unavailable" | "citation_locked" | "revision_conflict" | "merge_preview_stale" | "payload_too_large" | "unsupported_media_type" | "range_not_satisfiable" | "validation_failed" | "self_relationship" | "invalid_role" | "invalid_historical_date" | "invalid_selection" | "graph_too_large" | "invalid_media" | "search_too_broad" | "revision_required" | "internal_error" | "temporarily_unavailable";
        /** @description JSON Pointer im Body, sonst Name des Parameters oder Headers. */
        FieldIssue: {
            /** @enum {string} */
            location: "body" | "path" | "query" | "header";
            pointer: string;
            code: string;
            detail: string;
        };
        CycleEdge: {
            assertionId: components["schemas"]["UuidV7"];
            parentId: components["schemas"]["UuidV7"];
            childId: components["schemas"]["UuidV7"];
        };
        /** @description RFC 9457. Codes sind stabil, Übersetzungen liegen in title und detail. Clients ignorieren unbekannte Erweiterungen. */
        Problem: {
            type: string;
            title: string;
            status: number;
            code: components["schemas"]["ProblemCode"];
            detail?: string;
            instance?: string;
            errors?: components["schemas"]["FieldIssue"][];
            currentRevision?: components["schemas"]["Revision"];
            requestedPersonId?: components["schemas"]["UuidV7"];
            canonicalPersonId?: components["schemas"]["UuidV7"];
            blockers?: components["schemas"]["ResourceRef"][];
            moreBlockers?: boolean;
            cycle?: components["schemas"]["CycleEdge"][];
            mergeConflictKeys?: string[];
        };
        /** @description Kalender: gregorian, julian, hebrew, french_republican, unknown oder registrierte Erweiterungskennung. Jahr oder Monat erforderlich. Tag erfordert Monat, Ära erfordert Jahr. Präzision folgt den vorhandenen Komponenten. */
        CalendarPoint: {
            calendar: string;
            year?: number;
            era?: string;
            month?: number;
            day?: number;
        };
        /** @description Einzelangabe, auch mit Teilpräzision. */
        HistoricalSingle: {
            /**
             * @description discriminator enum property added by openapi-typescript
             * @enum {string}
             */
            kind: "single";
            /** @enum {string} */
            qualifier: "unqualified" | "approximate" | "calculated" | "estimated";
            start: components["schemas"]["CalendarPoint"];
            originalText?: string;
            calendarNote?: string;
        };
        /** @description Hinter dem gesamten Präzisionsintervall der Startangabe. */
        HistoricalAfter: {
            /**
             * @description discriminator enum property added by openapi-typescript
             * @enum {string}
             */
            kind: "after";
            /** @enum {string} */
            qualifier: "unqualified" | "approximate" | "calculated" | "estimated";
            start: components["schemas"]["CalendarPoint"];
            originalText?: string;
            calendarNote?: string;
        };
        /** @description Vor Beginn des Präzisionsintervalls der Endangabe. */
        HistoricalBefore: {
            /**
             * @description discriminator enum property added by openapi-typescript
             * @enum {string}
             */
            kind: "before";
            /** @enum {string} */
            qualifier: "unqualified" | "approximate" | "calculated" | "estimated";
            end: components["schemas"]["CalendarPoint"];
            originalText?: string;
            calendarNote?: string;
        };
        /** @description Ungewisser Zeitpunkt zwischen den angegebenen Grenzen. */
        HistoricalBetween: {
            /**
             * @description discriminator enum property added by openapi-typescript
             * @enum {string}
             */
            kind: "between";
            /** @enum {string} */
            qualifier: "unqualified" | "approximate" | "calculated" | "estimated";
            start: components["schemas"]["CalendarPoint"];
            end: components["schemas"]["CalendarPoint"];
            originalText?: string;
            calendarNote?: string;
        };
        /** @description Dauer mit mindestens einer Grenze. */
        HistoricalPeriod: {
            /**
             * @description discriminator enum property added by openapi-typescript
             * @enum {string}
             */
            kind: "period";
            /** @enum {string} */
            qualifier: "unqualified" | "approximate" | "calculated" | "estimated";
            originalText?: string;
            calendarNote?: string;
            start?: components["schemas"]["CalendarPoint"];
            end?: components["schemas"]["CalendarPoint"];
        } | unknown | unknown;
        /** @description Uninterpretierter Originalwortlaut. */
        HistoricalText: {
            /**
             * @description discriminator enum property added by openapi-typescript
             * @enum {string}
             */
            kind: "text";
            /** @enum {string} */
            qualifier: "unqualified" | "approximate" | "calculated" | "estimated";
            originalText: string;
            calendarNote?: string;
        };
        /** @description Ausdrücklich unbekannt. */
        HistoricalUnknown: {
            /**
             * @description discriminator enum property added by openapi-typescript
             * @enum {string}
             */
            kind: "unknown";
            /** @enum {string} */
            qualifier: "unqualified" | "approximate" | "calculated" | "estimated";
            originalText?: string;
            calendarNote?: string;
        };
        HistoricalDate: components["schemas"]["HistoricalSingle"] | components["schemas"]["HistoricalAfter"] | components["schemas"]["HistoricalBefore"] | components["schemas"]["HistoricalBetween"] | components["schemas"]["HistoricalPeriod"] | components["schemas"]["HistoricalText"] | components["schemas"]["HistoricalUnknown"];
        /** @description Regenerierbare ganzzahlige Tagesachse ab 1970-01-01. Fehlt bei unbekannter absoluter Deutung. */
        DateProjection: {
            version: number;
            /** Format: int64 */
            lowerDay?: number;
            /** Format: int64 */
            upperDayExclusive?: number;
            /** Format: int64 */
            sortDay?: number;
        };
        HistoricalDateRead: {
            value: components["schemas"]["HistoricalDate"];
            projection?: components["schemas"]["DateProjection"];
        };
        /** @description Mindestens eine Angabe. Wortlaut bleibt trotz Zuordnung erhalten. */
        PlaceValue: {
            placeId?: components["schemas"]["UuidV7"];
            originalText?: string;
            parts?: string[];
        } | unknown | unknown | unknown;
        PersonName: {
            full: string;
            given?: string;
            surname?: string;
            prefix?: string;
            suffix?: string;
            language?: string;
            script?: string;
            validity?: components["schemas"]["HistoricalDate"];
        };
        PersonNameRead: {
            full: string;
            given?: string;
            surname?: string;
            prefix?: string;
            suffix?: string;
            language?: string;
            script?: string;
            validity?: components["schemas"]["HistoricalDateRead"];
        };
        KnownParent: {
            /**
             * @description discriminator enum property added by openapi-typescript
             * @enum {string}
             */
            kind: "known";
            personId: components["schemas"]["UuidV7"];
        };
        UnknownParent: {
            /**
             * @description discriminator enum property added by openapi-typescript
             * @enum {string}
             */
            kind: "unknown";
            originalText?: string;
        };
        ParentValue: components["schemas"]["KnownParent"] | components["schemas"]["UnknownParent"];
        NameQuestionSpec: {
            /**
             * @description discriminator enum property added by openapi-typescript
             * @enum {string}
             */
            kind: "name";
            personId: components["schemas"]["UuidV7"];
            category: components["schemas"]["NameKind"];
            label?: string;
        };
        NameValue: {
            /**
             * @description discriminator enum property added by openapi-typescript
             * @enum {string}
             */
            kind: "name";
            name: components["schemas"]["PersonName"];
        };
        PropertyQuestionSpec: {
            /**
             * @description discriminator enum property added by openapi-typescript
             * @enum {string}
             */
            kind: "property";
            personId: components["schemas"]["UuidV7"];
            /** @enum {string} */
            category: "occupation" | "education" | "affiliation" | "recorded_sex" | "custom";
            label?: string;
        };
        PropertyValue: {
            /**
             * @description discriminator enum property added by openapi-typescript
             * @enum {string}
             */
            kind: "property";
            text: string;
            validity?: components["schemas"]["HistoricalDate"];
            place?: components["schemas"]["PlaceValue"];
        };
        OccurrenceQuestionSpec: {
            /**
             * @description discriminator enum property added by openapi-typescript
             * @enum {string}
             */
            kind: "occurrence";
            eventId: components["schemas"]["UuidV7"];
            label?: string;
        };
        OccurrenceValue: {
            /**
             * @description discriminator enum property added by openapi-typescript
             * @enum {string}
             */
            kind: "occurrence";
            occurred: boolean;
        };
        EventDateQuestionSpec: {
            /**
             * @description discriminator enum property added by openapi-typescript
             * @enum {string}
             */
            kind: "event_date";
            eventId: components["schemas"]["UuidV7"];
            label?: string;
        };
        EventDateValue: {
            /**
             * @description discriminator enum property added by openapi-typescript
             * @enum {string}
             */
            kind: "event_date";
            date: components["schemas"]["HistoricalDate"];
        };
        EventPlaceQuestionSpec: {
            /**
             * @description discriminator enum property added by openapi-typescript
             * @enum {string}
             */
            kind: "event_place";
            eventId: components["schemas"]["UuidV7"];
            label?: string;
        };
        EventPlaceValue: {
            /**
             * @description discriminator enum property added by openapi-typescript
             * @enum {string}
             */
            kind: "event_place";
            place: components["schemas"]["PlaceValue"];
        };
        ParticipantQuestionSpec: {
            /**
             * @description discriminator enum property added by openapi-typescript
             * @enum {string}
             */
            kind: "participant";
            eventId: components["schemas"]["UuidV7"];
            category: string;
            label?: string;
        };
        ParticipantValue: {
            /**
             * @description discriminator enum property added by openapi-typescript
             * @enum {string}
             */
            kind: "participant";
            personId: components["schemas"]["UuidV7"];
        };
        MembershipQuestionSpec: {
            /**
             * @description discriminator enum property added by openapi-typescript
             * @enum {string}
             */
            kind: "membership";
            personId: components["schemas"]["UuidV7"];
            category: components["schemas"]["MembershipRole"];
            label?: string;
        };
        MembershipValue: {
            /**
             * @description discriminator enum property added by openapi-typescript
             * @enum {string}
             */
            kind: "membership";
            familyId: components["schemas"]["UuidV7"];
            belongs: boolean;
            validity?: components["schemas"]["HistoricalDate"];
        };
        PartnersQuestionSpec: {
            /**
             * @description discriminator enum property added by openapi-typescript
             * @enum {string}
             */
            kind: "partners";
            episodeId: components["schemas"]["UuidV7"];
            label?: string;
        };
        PartnersValue: {
            /**
             * @description discriminator enum property added by openapi-typescript
             * @enum {string}
             */
            kind: "partners";
            personIds: components["schemas"]["UuidV7"][];
        };
        ParentageQuestionSpec: {
            /**
             * @description discriminator enum property added by openapi-typescript
             * @enum {string}
             */
            kind: "parentage";
            personId: components["schemas"]["UuidV7"];
            category: components["schemas"]["ParentageKind"];
            label?: string;
        };
        ParentageValue: {
            /**
             * @description discriminator enum property added by openapi-typescript
             * @enum {string}
             */
            kind: "parentage";
            parent: components["schemas"]["ParentValue"];
            validity?: components["schemas"]["HistoricalDate"];
        };
        BioCoverageQuestionSpec: {
            /**
             * @description discriminator enum property added by openapi-typescript
             * @enum {string}
             */
            kind: "bio_coverage";
            personId: components["schemas"]["UuidV7"];
            label?: string;
        };
        BioCoverageValue: {
            /**
             * @description discriminator enum property added by openapi-typescript
             * @enum {string}
             */
            kind: "bio_coverage";
            complete: boolean;
        };
        QuestionSpec: components["schemas"]["NameQuestionSpec"] | components["schemas"]["PropertyQuestionSpec"] | components["schemas"]["OccurrenceQuestionSpec"] | components["schemas"]["EventDateQuestionSpec"] | components["schemas"]["EventPlaceQuestionSpec"] | components["schemas"]["ParticipantQuestionSpec"] | components["schemas"]["MembershipQuestionSpec"] | components["schemas"]["PartnersQuestionSpec"] | components["schemas"]["ParentageQuestionSpec"] | components["schemas"]["BioCoverageQuestionSpec"];
        AssertionValue: components["schemas"]["NameValue"] | components["schemas"]["PropertyValue"] | components["schemas"]["OccurrenceValue"] | components["schemas"]["EventDateValue"] | components["schemas"]["EventPlaceValue"] | components["schemas"]["ParticipantValue"] | components["schemas"]["MembershipValue"] | components["schemas"]["PartnersValue"] | components["schemas"]["ParentageValue"] | components["schemas"]["BioCoverageValue"];
        NameValueRead: {
            /**
             * @description discriminator enum property added by openapi-typescript
             * @enum {string}
             */
            kind: "name";
            name: components["schemas"]["PersonNameRead"];
        };
        PropertyValueRead: {
            /**
             * @description discriminator enum property added by openapi-typescript
             * @enum {string}
             */
            kind: "property";
            text: string;
            validity?: components["schemas"]["HistoricalDateRead"];
            place?: components["schemas"]["PlaceValue"];
        };
        EventDateValueRead: {
            /**
             * @description discriminator enum property added by openapi-typescript
             * @enum {string}
             */
            kind: "event_date";
            date: components["schemas"]["HistoricalDateRead"];
        };
        MembershipValueRead: {
            /**
             * @description discriminator enum property added by openapi-typescript
             * @enum {string}
             */
            kind: "membership";
            familyId: components["schemas"]["UuidV7"];
            belongs: boolean;
            validity?: components["schemas"]["HistoricalDateRead"];
        };
        ParentageValueRead: {
            /**
             * @description discriminator enum property added by openapi-typescript
             * @enum {string}
             */
            kind: "parentage";
            parent: components["schemas"]["ParentValue"];
            validity?: components["schemas"]["HistoricalDateRead"];
        };
        AssertionValueRead: components["schemas"]["NameValueRead"] | components["schemas"]["PropertyValueRead"] | components["schemas"]["OccurrenceValue"] | components["schemas"]["EventDateValueRead"] | components["schemas"]["EventPlaceValue"] | components["schemas"]["ParticipantValue"] | components["schemas"]["MembershipValueRead"] | components["schemas"]["PartnersValue"] | components["schemas"]["ParentageValueRead"] | components["schemas"]["BioCoverageValue"];
        Question: {
            id: components["schemas"]["UuidV7"];
            spec: components["schemas"]["QuestionSpec"];
            preferredAssertionId: components["schemas"]["NullableUuidV7"];
            assertionCount: number;
        };
        Assertion: {
            id: components["schemas"]["UuidV7"];
            questionId: components["schemas"]["UuidV7"];
            value: components["schemas"]["AssertionValueRead"];
            state: components["schemas"]["AssertionState"];
            researchStatus: components["schemas"]["ResearchStatus"];
            createdAt: components["schemas"]["Timestamp"];
            evidenceCount: number;
            supersedesId?: components["schemas"]["UuidV7"];
        };
        InitialName: {
            ref: components["schemas"]["LocalRef"];
            kind: components["schemas"]["NameKind"];
            name: components["schemas"]["PersonName"];
            researchStatus?: components["schemas"]["ResearchStatus"];
        };
        /** @description Namen erhalten je eine eigene bevorzugte Namensfrage. displayNameRef wählt die Anzeigenamensaussage beim Anlegen. */
        PersonCreate: {
            names: components["schemas"]["InitialName"][];
            displayNameRef?: components["schemas"]["LocalRef"];
        };
        DisplayNameInput: {
            assertionId: components["schemas"]["NullableUuidV7"];
            reason: string;
        };
        AddPersonName: {
            /**
             * @description discriminator enum property added by openapi-typescript
             * @enum {string}
             */
            kind: "add_name";
            ref: components["schemas"]["LocalRef"];
            name: components["schemas"]["PersonName"];
            prefer: boolean;
            nameKind?: components["schemas"]["NameKind"];
            questionId?: components["schemas"]["UuidV7"];
            supersedesId?: components["schemas"]["UuidV7"];
        } & (unknown | unknown);
        DisplayExistingPersonName: {
            /**
             * @description discriminator enum property added by openapi-typescript
             * @enum {string}
             */
            kind: "display_existing";
            assertionId: components["schemas"]["NullableUuidV7"];
        };
        DisplayNewPersonName: {
            /**
             * @description discriminator enum property added by openapi-typescript
             * @enum {string}
             */
            kind: "display_new";
            ref: components["schemas"]["LocalRef"];
        };
        RecordLifeFact: {
            /**
             * @description discriminator enum property added by openapi-typescript
             * @enum {string}
             */
            kind: "record_life";
            /** @enum {string} */
            eventKind: "birth" | "death";
            date?: components["schemas"]["HistoricalDate"];
            place?: components["schemas"]["PlaceValue"];
            occurred?: boolean;
        } | unknown | unknown | unknown;
        SelectPersonAssertion: {
            /**
             * @description discriminator enum property added by openapi-typescript
             * @enum {string}
             */
            kind: "select";
            choice: components["schemas"]["PreferenceChoice"];
        };
        WithdrawPersonAssertion: {
            /**
             * @description discriminator enum property added by openapi-typescript
             * @enum {string}
             */
            kind: "withdraw";
            assertionId: components["schemas"]["UuidV7"];
        };
        PersonChange: components["schemas"]["AddPersonName"] | components["schemas"]["DisplayExistingPersonName"] | components["schemas"]["DisplayNewPersonName"] | components["schemas"]["RecordLifeFact"] | components["schemas"]["SelectPersonAssertion"] | components["schemas"]["WithdrawPersonAssertion"];
        /** @description Atomarer Personenedit für Namensformen und Geburts-/Todesangaben. Nicht genannte Angaben bleiben erhalten. record_life legt fehlende Anker an und erzeugt bei geändertem Inhalt ausgewählte Varianten. Vorhandene Belege verbleiben an ihrer Aussage. */
        PersonChangeSet: {
            changes: components["schemas"]["PersonChange"][];
            reason: string;
        };
        /** @description Optional erste Aussage atomar aufnehmen und auswählen. Die Spezifikation und der Wert müssen zur selben Aussageart gehören. */
        QuestionCreate: {
            spec: components["schemas"]["QuestionSpec"];
            initialAssertion?: components["schemas"]["AssertionValue"];
            preferInitial?: boolean;
            reason?: string;
        };
        /** @description Gemischte Bewertung erfordert einen Grund. Eine Transkription muss zur Fundstelle gehören. */
        EvidenceInput: {
            direction: components["schemas"]["EvidenceDirection"];
            quality?: components["schemas"]["EvidenceQuality"];
            reason?: string;
            excerptLocator?: string;
            transcriptionId?: components["schemas"]["UuidV7"];
        };
        CitationInput: {
            sourceId: components["schemas"]["UuidV7"];
            locator: string;
            holdingId?: components["schemas"]["UuidV7"];
            accessNote?: string;
        };
        InitialEvidence: components["schemas"]["ExistingInitialEvidence"] | components["schemas"]["NewInitialEvidence"];
        ExistingInitialEvidence: {
            /**
             * @description discriminator enum property added by openapi-typescript
             * @enum {string}
             */
            kind: "existing";
            citationId: components["schemas"]["UuidV7"];
            assessment: components["schemas"]["EvidenceInput"];
        };
        NewInitialEvidence: {
            /**
             * @description discriminator enum property added by openapi-typescript
             * @enum {string}
             */
            kind: "new";
            citation: components["schemas"]["CitationInput"];
            assessment: components["schemas"]["EvidenceInput"];
        };
        /** @description Eine Variante mit ihren Fundstellen und Belegzuordnungen atomar anlegen. Ein Nachfolgeverweis wird referenziell in assertions.supersedes_id derselben Fachfrage gespeichert und zusätzlich im Audit dokumentiert. */
        AssertionCreate: {
            value: components["schemas"]["AssertionValue"];
            researchStatus?: components["schemas"]["ResearchStatus"];
            evidence?: components["schemas"]["InitialEvidence"][];
            supersedesId?: components["schemas"]["UuidV7"];
            reason?: string;
        };
        /** @description Auf eine ausgewertete Aussage folgt bei inhaltlicher Änderung eine neue Variante. Status und Forschungseinstufung bleiben adressierbar. */
        AssertionEdit: {
            value: components["schemas"]["AssertionValue"];
            state: components["schemas"]["AssertionState"];
            researchStatus: components["schemas"]["ResearchStatus"];
            reason: string;
        };
        ReportMemberInput: {
            questionId: components["schemas"]["UuidV7"];
            assertionId: components["schemas"]["UuidV7"];
        };
        PreferenceChoice: {
            questionId: components["schemas"]["UuidV7"];
            assertionId: components["schemas"]["NullableUuidV7"];
        };
        /** @description Je Frage höchstens eine Wahl. null hebt die Wahl auf. Geprüft wird die gemeinsame Endauswahl, die Varianten bleiben erhalten. */
        PreferenceChange: {
            choices: components["schemas"]["PreferenceChoice"][];
            reason: string;
        };
        NamedRef: {
            id: components["schemas"]["UuidV7"];
            label: string;
        };
        /** @description Ein historisch eindeutiger Elternort kann je Hierarchie ermittelt werden. Bei Mehrdeutigkeit bleiben die Möglichkeiten ausdrücklich sichtbar. */
        ResolvedPlaceValue: {
            value: components["schemas"]["PlaceValue"];
            displayName?: string;
            possibleParentPlaces?: components["schemas"]["NamedRef"][];
            morePossibleParents?: boolean;
        };
        ReportOrigins: {
            groupIds: components["schemas"]["UuidV7"][];
            moreGroups: boolean;
        };
        /** @description Bei denied fehlen Datum und Ort in dieser Projektion. Offene Vorkommen können bevorzugte Einzelwerte haben. */
        LifeFact: {
            eventId: components["schemas"]["UuidV7"];
            /** @enum {string} */
            occurrence: "affirmed" | "open" | "denied";
            date?: components["schemas"]["HistoricalDateRead"];
            dateAssertionId?: components["schemas"]["UuidV7"];
            place?: components["schemas"]["ResolvedPlaceValue"];
            placeAssertionId?: components["schemas"]["UuidV7"];
        };
        DisplayName: {
            label: string;
            /** @enum {string} */
            selection: "selected" | "suggested" | "unnamed";
            assertionId?: components["schemas"]["UuidV7"];
        };
        /** @description Einheitliche Personenprojektion. portraitMediaId wählt das ausdrücklich als primär markierte verfügbare Bildmedium der Person (isPrimary) und fällt andernfalls deterministisch auf das erste verfügbare, autorisierte Bildmedium (JPEG/PNG/WebP/TIFF) nach Medien-UUID aufsteigend zurück. */
        PersonSummary: {
            id: components["schemas"]["UuidV7"];
            displayName: components["schemas"]["DisplayName"];
            birth?: components["schemas"]["LifeFact"];
            death?: components["schemas"]["LifeFact"];
            portraitMediaId?: components["schemas"]["UuidV7"];
        };
        PersonResolution: {
            requestedPersonId: components["schemas"]["UuidV7"];
            canonicalPersonId: components["schemas"]["UuidV7"];
            /** @enum {string} */
            kind: "active" | "merged";
        };
        PersonDetail: {
            person: components["schemas"]["PersonSummary"];
            resolution: components["schemas"]["PersonResolution"];
            createdAt: components["schemas"]["Timestamp"];
            nameQuestionCount: number;
            familyCount: number;
            noteCount: number;
            citationCount: number;
            timelineCount: number;
            nameQuestions: components["schemas"]["Question"][];
            families: components["schemas"]["FamilySummary"][];
            recentEvents: components["schemas"]["TimelineEntry"][];
        };
        TreeCreate: {
            name: string;
            description?: string;
        };
        TreeEdit: {
            name: string;
            description?: string;
            focusPersonId?: components["schemas"]["UuidV7"];
        };
        TreeSummary: {
            id: components["schemas"]["UuidV7"];
            name: string;
            role: components["schemas"]["ProjectRole"];
        };
        TreePage: {
            items: components["schemas"]["TreeSummary"][];
            nextCursor?: components["schemas"]["Cursor"];
        };
        TreeCounts: {
            persons: number;
            families: number;
            events: number;
            places: number;
            sources: number;
            openNotes: number;
        };
        /** @description Redigierte Aktivitätszusammenfassung für die Projektübersicht (viewer-geeignet; enthält bewusst weder Akteur noch Änderungsgründe oder interne Änderungsdaten). */
        ProjectActivity: {
            id: components["schemas"]["UuidV7"];
            action: string;
            createdAt: components["schemas"]["Timestamp"];
            revision: components["schemas"]["Revision"];
            affected: components["schemas"]["ResourceRef"][];
        };
        /** @description Kompakter Audit-Eintrag ausschließlich für berechtigte Owner (GET /trees/{treeId}/activity). Fehlendes actorUserId kennzeichnet einen Systemvorgang. */
        AuditEntry: {
            id: components["schemas"]["UuidV7"];
            action: string;
            createdAt: components["schemas"]["Timestamp"];
            revision: components["schemas"]["Revision"];
            affected: components["schemas"]["ResourceRef"][];
            actorUserId?: components["schemas"]["UuidV7"];
            reason?: string;
        };
        TreeOverview: {
            tree: components["schemas"]["TreeSummary"];
            createdAt: components["schemas"]["Timestamp"];
            counts: components["schemas"]["TreeCounts"];
            recentActivity: components["schemas"]["ProjectActivity"][];
            description?: string;
            focusPersonId?: components["schemas"]["UuidV7"];
        };
        ProjectMember: {
            userId: components["schemas"]["UuidV7"];
            displayName: string;
            role: components["schemas"]["ProjectRole"];
            /** @enum {string} */
            state: "active" | "disabled";
            createdAt: components["schemas"]["Timestamp"];
        };
        ProjectMemberInput: {
            role: components["schemas"]["ProjectRole"];
            reason: string;
        };
        OwnerTransfer: {
            targetUserId: components["schemas"]["UuidV7"];
            /** @enum {string} */
            formerOwnerRole: "viewer" | "editor";
            reason: string;
        };
        FamilySummary: {
            id: components["schemas"]["UuidV7"];
            label: string;
            adultCount: number;
            childCount: number;
            episodeCount: number;
        };
        /** @description Mindestens ein fachlicher Anhaltspunkt muss im selben Befehl entstehen. */
        FamilyCreate: {
            changes: components["schemas"]["FamilyChangeSet"];
            label?: string;
        };
        FamilyEdit: {
            label?: string;
        };
        FamilyDetail: {
            family: components["schemas"]["FamilySummary"];
            eventCount: number;
            contextParentageCount: number;
            memberships: components["schemas"]["FamilyMembership"][];
            episodes: components["schemas"]["PartnershipEpisode"][];
            recentEvents: components["schemas"]["TimelineEntry"][];
        };
        FamilyMembership: {
            assertionId: components["schemas"]["UuidV7"];
            questionId: components["schemas"]["UuidV7"];
            person: components["schemas"]["PersonSummary"];
            role: components["schemas"]["MembershipRole"];
            belongs: boolean;
            preferred: boolean;
            validity?: components["schemas"]["HistoricalDateRead"];
        };
        EpisodeInput: {
            label?: string;
        };
        PartnershipEpisode: {
            id: components["schemas"]["UuidV7"];
            familyId: components["schemas"]["UuidV7"];
            partnerIds: components["schemas"]["UuidV7"][];
            /** @enum {string} */
            marriageStatus: "affirmed" | "denied" | "open";
            label?: string;
            partnerQuestionId?: components["schemas"]["UuidV7"];
            preferredAssertionId?: components["schemas"]["UuidV7"];
        };
        ParentageEdge: {
            assertionId: components["schemas"]["UuidV7"];
            questionId: components["schemas"]["UuidV7"];
            parentId: components["schemas"]["UuidV7"];
            childId: components["schemas"]["UuidV7"];
            kind: components["schemas"]["ParentageKind"];
            familyIds?: components["schemas"]["UuidV7"][];
            moreFamilies?: boolean;
        };
        ParentageContext: {
            questionId: components["schemas"]["UuidV7"];
            assertionId: components["schemas"]["UuidV7"];
            childId: components["schemas"]["UuidV7"];
            kind: components["schemas"]["ParentageKind"];
            parent: components["schemas"]["ParentValue"];
            preferred: boolean;
        };
        Sibling: {
            person: components["schemas"]["PersonSummary"];
            sharedParents: number;
            /** @enum {string} */
            relationship: "full" | "half" | "shared_parent";
        };
        PersonRef: components["schemas"]["ExistingPersonRef"] | components["schemas"]["NewPersonRef"];
        ExistingPersonRef: {
            /**
             * @description discriminator enum property added by openapi-typescript
             * @enum {string}
             */
            kind: "existing";
            personId: components["schemas"]["UuidV7"];
        };
        NewPersonRef: {
            /**
             * @description discriminator enum property added by openapi-typescript
             * @enum {string}
             */
            kind: "new";
            ref: components["schemas"]["LocalRef"];
        };
        InlinePerson: {
            ref: components["schemas"]["LocalRef"];
            person: components["schemas"]["PersonCreate"];
        };
        AddMembership: {
            /**
             * @description discriminator enum property added by openapi-typescript
             * @enum {string}
             */
            kind: "add_membership";
            person: components["schemas"]["PersonRef"];
            role: components["schemas"]["MembershipRole"];
            belongs: boolean;
            prefer: boolean;
            questionId?: components["schemas"]["UuidV7"];
            validity?: components["schemas"]["HistoricalDate"];
        };
        AddPartnershipEpisode: {
            /**
             * @description discriminator enum property added by openapi-typescript
             * @enum {string}
             */
            kind: "add_episode";
            ref: components["schemas"]["LocalRef"];
            partners: components["schemas"]["PersonRef"][];
            label?: string;
        };
        AddParentage: {
            /**
             * @description discriminator enum property added by openapi-typescript
             * @enum {string}
             */
            kind: "add_parentage";
            child: components["schemas"]["PersonRef"];
            parentageKind: components["schemas"]["ParentageKind"];
            prefer: boolean;
            parent?: components["schemas"]["PersonRef"];
            unknownOriginalText?: string;
            questionId?: components["schemas"]["UuidV7"];
            validity?: components["schemas"]["HistoricalDate"];
        };
        AttachParentage: {
            /**
             * @description discriminator enum property added by openapi-typescript
             * @enum {string}
             */
            kind: "attach_parentage";
            assertionId: components["schemas"]["UuidV7"];
        };
        DetachParentage: {
            /**
             * @description discriminator enum property added by openapi-typescript
             * @enum {string}
             */
            kind: "detach_parentage";
            assertionId: components["schemas"]["UuidV7"];
        };
        SelectFamilyAssertion: {
            /**
             * @description discriminator enum property added by openapi-typescript
             * @enum {string}
             */
            kind: "select";
            choice: components["schemas"]["PreferenceChoice"];
        };
        WithdrawFamilyAssertion: {
            /**
             * @description discriminator enum property added by openapi-typescript
             * @enum {string}
             */
            kind: "withdraw";
            assertionId: components["schemas"]["UuidV7"];
        };
        FamilyChange: components["schemas"]["AddMembership"] | components["schemas"]["AddPartnershipEpisode"] | components["schemas"]["AddParentage"] | components["schemas"]["AttachParentage"] | components["schemas"]["DetachParentage"] | components["schemas"]["SelectFamilyAssertion"] | components["schemas"]["WithdrawFamilyAssertion"];
        /** @description Befehle beziehen sich nur auf den Verband oder ausdrücklich mit ihm verknüpfte Fragen. Nicht genannte Forschungsdaten bleiben erhalten. Validiert wird der Endzustand. */
        FamilyChangeSet: {
            changes: components["schemas"]["FamilyChange"][];
            reason: string;
            newPersons?: components["schemas"]["InlinePerson"][];
        };
        /** @enum {string} */
        GraphDirection: "family" | "ancestors" | "descendants";
        /** @description Eine fachliche Person je Antwort. Generation ist ein relativer Rang der kürzesten Route, keine Layoutkoordinate. */
        GraphNode: {
            person: components["schemas"]["PersonSummary"];
            generation: number;
            sharedAncestor: boolean;
            /** @enum {string} */
            role: "focus" | "relative" | "partner";
        };
        PartnerEdge: {
            episodeId: components["schemas"]["UuidV7"];
            assertionId: components["schemas"]["UuidV7"];
            familyId: components["schemas"]["UuidV7"];
            personIds: components["schemas"]["UuidV7"][];
        };
        GraphFamily: {
            id: components["schemas"]["UuidV7"];
            label: string;
        };
        GraphFrontier: {
            personId: components["schemas"]["UuidV7"];
            /** @enum {string} */
            direction: "ancestors" | "descendants" | "partners";
            /** @enum {string} */
            reason: "depth" | "node_limit" | "state_limit" | "edge_limit";
        };
        Graph: {
            focus: components["schemas"]["PersonResolution"];
            direction: components["schemas"]["GraphDirection"];
            depth: number;
            nodes: components["schemas"]["GraphNode"][];
            parentEdges: components["schemas"]["ParentageEdge"][];
            partnerEdges: components["schemas"]["PartnerEdge"][];
            families: components["schemas"]["GraphFamily"][];
            frontier: components["schemas"]["GraphFrontier"][];
            truncated: boolean;
            ancestorCountsComplete: boolean;
        };
        /** @description Anker samt initialen ausgewählten Aussagen. Fehlende Vorkommensangabe bleibt offen. Der einfache Editor sendet bei bestätigtem Vorkommen occurred=true. */
        EventCreate: {
            kind: components["schemas"]["EventKind"];
            subject: components["schemas"]["EventTarget"];
            title?: string;
            detail?: string;
            occurred?: boolean;
            date?: components["schemas"]["HistoricalDate"];
            place?: components["schemas"]["PlaceValue"];
        };
        /** @description Ersetzt redaktionelle Metadaten. Typ und Hauptbezug behalten ihre Identität. */
        EventEdit: {
            title?: string;
            detail?: string;
        };
        EventSummary: {
            id: components["schemas"]["UuidV7"];
            kind: components["schemas"]["EventKind"];
            subject: components["schemas"]["EventTarget"];
            /** @enum {string} */
            occurrence: "affirmed" | "open" | "denied";
            alternativeCount: number;
            mixedReportOrigins: boolean;
            title?: string;
            occurrenceAssertionId?: components["schemas"]["UuidV7"];
            occurrenceOrigins?: components["schemas"]["ReportOrigins"];
            date?: components["schemas"]["HistoricalDateRead"];
            dateAssertionId?: components["schemas"]["UuidV7"];
            dateOrigins?: components["schemas"]["ReportOrigins"];
            place?: components["schemas"]["ResolvedPlaceValue"];
            placeAssertionId?: components["schemas"]["UuidV7"];
            placeOrigins?: components["schemas"]["ReportOrigins"];
        };
        TimelineAlternative: {
            assertionId: components["schemas"]["UuidV7"];
            questionId: components["schemas"]["UuidV7"];
            value: components["schemas"]["AssertionValueRead"];
            researchStatus: components["schemas"]["ResearchStatus"];
            evidenceCount: number;
        };
        TimelineEntry: {
            event: components["schemas"]["EventSummary"];
            alternatives: components["schemas"]["TimelineAlternative"][];
            moreAlternatives: boolean;
        };
        EventDetail: {
            entry: components["schemas"]["TimelineEntry"];
            questionCount: number;
            reportGroupCount: number;
            citationCount: number;
            questions: components["schemas"]["Question"][];
            detail?: string;
        };
        /** @description Jedes Mitglied benötigt ein vorhandenes Aussage–Fundstelle-Paar für diese Ereignisfrage. Pro Frage genau eine Gruppenvariante. */
        ReportGroupInput: {
            citationId: components["schemas"]["UuidV7"];
            locator: string;
            members: components["schemas"]["ReportMemberInput"][];
            label?: string;
            transcriptionId?: components["schemas"]["UuidV7"];
        };
        ReportMember: {
            questionId: components["schemas"]["UuidV7"];
            assertionId: components["schemas"]["UuidV7"];
            preferred: boolean;
            direction: components["schemas"]["EvidenceDirection"];
        };
        ReportGroup: {
            id: components["schemas"]["UuidV7"];
            eventId: components["schemas"]["UuidV7"];
            citationId: components["schemas"]["UuidV7"];
            locator: string;
            members: components["schemas"]["ReportMember"][];
            label?: string;
            transcriptionId?: components["schemas"]["UuidV7"];
        };
        Coordinates: {
            latitude: number;
            longitude: number;
            accuracyMeters?: number;
        };
        PlaceInput: {
            kind?: string;
            coordinates?: components["schemas"]["Coordinates"];
        };
        PlaceNameInput: {
            name: string;
            /** @enum {string} */
            kind: "current" | "historical" | "variant";
            language?: string;
            script?: string;
            validity?: components["schemas"]["HistoricalDate"];
        };
        PlaceName: {
            id: components["schemas"]["UuidV7"];
            isDisplay: boolean;
            name: string;
            /** @enum {string} */
            kind: "current" | "historical" | "variant";
            language?: string;
            script?: string;
            validity?: components["schemas"]["HistoricalDateRead"];
        };
        PlaceCreate: {
            names: components["schemas"]["PlaceNameInput"][];
            kind?: string;
            coordinates?: components["schemas"]["Coordinates"];
            displayNameIndex?: number;
        };
        PlaceSummary: {
            id: components["schemas"]["UuidV7"];
            displayName: string;
            kind?: string;
            coordinates?: components["schemas"]["Coordinates"];
        };
        PlaceDetail: {
            place: components["schemas"]["PlaceSummary"];
            nameCount: number;
            hierarchyCount: number;
        };
        PlaceHierarchyInput: {
            parentPlaceId: components["schemas"]["UuidV7"];
            kind: string;
            /** @enum {string} */
            state: "confirmed" | "tentative";
            validity?: components["schemas"]["HistoricalDate"];
        };
        PlaceHierarchy: {
            id: components["schemas"]["UuidV7"];
            parentPlaceId: components["schemas"]["UuidV7"];
            kind: string;
            /** @enum {string} */
            state: "confirmed" | "tentative";
            validity?: components["schemas"]["HistoricalDateRead"];
        };
        SourceInput: {
            title: string;
            kind: components["schemas"]["SourceKind"];
            author?: string;
            description?: string;
            url?: components["schemas"]["HttpUrl"];
            period?: components["schemas"]["HistoricalDate"];
        };
        SourceSummary: {
            id: components["schemas"]["UuidV7"];
            citationCount: number;
            title: string;
            kind: components["schemas"]["SourceKind"];
            author?: string;
        };
        SourceDetail: {
            source: components["schemas"]["SourceSummary"];
            holdingCount: number;
            mediaCount: number;
            description?: string;
            url?: components["schemas"]["HttpUrl"];
            period?: components["schemas"]["HistoricalDateRead"];
        };
        RepositoryInput: {
            name: string;
            contact?: string;
            url?: components["schemas"]["HttpUrl"];
        };
        Repository: {
            id: components["schemas"]["UuidV7"];
            name: string;
            contact?: string;
            url?: components["schemas"]["HttpUrl"];
        };
        HoldingInput: {
            repositoryId: components["schemas"]["UuidV7"];
            signature?: string;
            collection?: string;
            url?: components["schemas"]["HttpUrl"];
        };
        Holding: {
            id: components["schemas"]["UuidV7"];
            sourceId: components["schemas"]["UuidV7"];
            repositoryId: components["schemas"]["UuidV7"];
            signature?: string;
            collection?: string;
            url?: components["schemas"]["HttpUrl"];
        };
        /** @description Quellenidentität ist fest. Eine fachlich andere Fundstelle erhält eine neue ID. Bereits verwendete Locator dürfen nur redaktionell korrigiert werden. */
        CitationEdit: {
            locator: string;
            holdingId?: components["schemas"]["UuidV7"];
            accessNote?: string;
        };
        Citation: {
            id: components["schemas"]["UuidV7"];
            sourceId: components["schemas"]["UuidV7"];
            locator: string;
            evidenceCount: number;
            transcriptionCount: number;
            mediaCount: number;
            contextCount: number;
            holdingId?: components["schemas"]["UuidV7"];
            accessNote?: string;
        };
        TranscriptionInput: {
            /** @enum {string} */
            kind: "transcription" | "translation";
            body: string;
            language?: string;
            script?: string;
            label?: string;
        };
        Transcription: {
            id: components["schemas"]["UuidV7"];
            citationId: components["schemas"]["UuidV7"];
            createdAt: components["schemas"]["Timestamp"];
            /** @enum {string} */
            kind: "transcription" | "translation";
            body: string;
            language?: string;
            script?: string;
            label?: string;
        };
        Evidence: {
            assertionId: components["schemas"]["UuidV7"];
            citationId: components["schemas"]["UuidV7"];
            sourceId: components["schemas"]["UuidV7"];
            sourceTitle: string;
            locator: string;
            direction: components["schemas"]["EvidenceDirection"];
            quality?: components["schemas"]["EvidenceQuality"];
            reason?: string;
            excerptLocator?: string;
            transcriptionId?: components["schemas"]["UuidV7"];
        };
        CitationContextInput: {
            originalText?: string;
        };
        CitationContext: {
            citationId: components["schemas"]["UuidV7"];
            target: components["schemas"]["CitationTarget"];
            originalText?: string;
        };
        NoteInput: {
            title: string;
            body: string;
            status: components["schemas"]["NoteStatus"];
            links: components["schemas"]["NoteTarget"][];
        };
        NoteSummary: {
            id: components["schemas"]["UuidV7"];
            title: string;
            status: components["schemas"]["NoteStatus"];
            createdAt?: components["schemas"]["Timestamp"];
            updatedAt?: components["schemas"]["Timestamp"];
            legacyDate?: string;
        };
        Note: {
            id: components["schemas"]["UuidV7"];
            title: string;
            body: string;
            status: components["schemas"]["NoteStatus"];
            links: components["schemas"]["NoteTarget"][];
            createdAt?: components["schemas"]["Timestamp"];
            updatedAt?: components["schemas"]["Timestamp"];
            legacyDate?: string;
        };
        /** @enum {string} */
        MimeType: "image/jpeg" | "image/png" | "image/webp" | "image/tiff" | "application/pdf" | "text/plain";
        /** @enum {string} */
        MediaOrigin: "upload" | "gedcom_import" | "replacement" | "migration";
        MediaUpload: {
            /**
             * Format: binary
             * @description 1 bis 52 428 800 Bytes. Der Server validiert den tatsächlichen Dateityp.
             */
            file: Blob;
            title?: string;
            rightsNote?: string;
        };
        MediaEdit: {
            title?: string;
            rightsNote?: string;
        };
        MediaSummary: {
            id: components["schemas"]["UuidV7"];
            originalFilename: string;
            mimeType: components["schemas"]["MimeType"];
            /** @enum {string} */
            state: "available" | "missing";
            createdAt: components["schemas"]["Timestamp"];
            byteSize?: number;
            checksumSha256?: string;
            title?: string;
            rightsNote?: string;
            origin?: components["schemas"]["MediaOrigin"];
            width?: number;
            height?: number;
            pageCount?: number;
            supersedesMediaId?: components["schemas"]["UuidV7"];
        };
        MediaLink: {
            target: components["schemas"]["MediaTarget"];
            segment?: string;
            label?: string;
            pageStart?: number;
            pageEnd?: number;
            isPrimary?: boolean;
        };
        MediaDetail: {
            media: components["schemas"]["MediaSummary"];
            linkCount: number;
        };
        MergePair: {
            sourcePersonId: components["schemas"]["UuidV7"];
            targetPersonId: components["schemas"]["UuidV7"];
        };
        /** @enum {string} */
        MergeConflictKind: "display_name" | "question_match" | "preference" | "duplicate_relationship" | "self_relationship" | "preference_cycle" | "partnership" | "external_identifier" | "opposed_evidence" | "report_group";
        /** @enum {string} */
        MergeChoiceKind: "keep_target" | "use_source" | "keep_separate" | "combine_question" | "choose_assertion" | "clear_preference" | "withdraw_duplicate" | "unify_evidence";
        /** @description Leere Aktionen blockieren den Merge bis zur fachlichen Klärung außerhalb der Vorschau. */
        MergeConflict: {
            key: string;
            kind: components["schemas"]["MergeConflictKind"];
            message: string;
            affected: components["schemas"]["ResourceRef"][];
            allowedActions: components["schemas"]["MergeChoiceKind"][];
        };
        MergeImpact: {
            names: number;
            questions: number;
            assertions: number;
            events: number;
            memberAssignments: number;
            partnerships: number;
            parentages: number;
            citationContexts: number;
            evidenceLinks: number;
            reportGroups: number;
            notes: number;
            mediaLinks: number;
            externalIdentifiers: number;
            aliases: number;
            movesProjectFocus: boolean;
        };
        MergePreview: {
            pair: components["schemas"]["MergePair"];
            basedOnRevision: components["schemas"]["Revision"];
            source: components["schemas"]["PersonSummary"];
            target: components["schemas"]["PersonSummary"];
            impact: components["schemas"]["MergeImpact"];
            conflicts: components["schemas"]["MergeConflict"][];
            moreConflicts: boolean;
            canCommit: boolean;
        };
        MergeDecision: {
            conflictKey: string;
            action: components["schemas"]["MergeChoiceKind"];
            assertionId?: components["schemas"]["UuidV7"];
            questionId?: components["schemas"]["UuidV7"];
            citationId?: components["schemas"]["UuidV7"];
            evidenceAssessment?: components["schemas"]["EvidenceInput"];
        };
        MergeCommit: {
            previewRevision: components["schemas"]["Revision"];
            pair: components["schemas"]["MergePair"];
            decisions: components["schemas"]["MergeDecision"][];
            reason: string;
        };
        /** @description parentRef ist die Inline-Personenreferenz für einen ihrer lokalen Namensschlüssel. */
        CreatedRef: {
            kind: components["schemas"]["ObjectKind"];
            id: components["schemas"]["UuidV7"];
            ref?: components["schemas"]["LocalRef"];
            parentRef?: components["schemas"]["LocalRef"];
        };
        WriteReceipt: {
            revision: components["schemas"]["Revision"];
            auditId: components["schemas"]["UuidV7"];
            created: components["schemas"]["CreatedRef"][];
            affected: components["schemas"]["ResourceRef"][];
            moreAffected: boolean;
        };
        MergeReceipt: {
            revision: components["schemas"]["Revision"];
            auditId: components["schemas"]["UuidV7"];
            created: components["schemas"]["CreatedRef"][];
            affected: components["schemas"]["ResourceRef"][];
            moreAffected: boolean;
            resolution: components["schemas"]["PersonResolution"];
        };
        SearchPersonHit: {
            /**
             * @description discriminator enum property added by openapi-typescript
             * @enum {string}
             */
            kind: "person";
            item: components["schemas"]["PersonSummary"];
            matchedText: string;
        };
        SearchFamilyHit: {
            /**
             * @description discriminator enum property added by openapi-typescript
             * @enum {string}
             */
            kind: "family";
            item: components["schemas"]["FamilySummary"];
            matchedText: string;
        };
        SearchPlaceHit: {
            /**
             * @description discriminator enum property added by openapi-typescript
             * @enum {string}
             */
            kind: "place";
            item: components["schemas"]["PlaceSummary"];
            matchedText: string;
        };
        SearchSourceHit: {
            /**
             * @description discriminator enum property added by openapi-typescript
             * @enum {string}
             */
            kind: "source";
            item: components["schemas"]["SourceSummary"];
            matchedText: string;
        };
        SearchNoteHit: {
            /**
             * @description discriminator enum property added by openapi-typescript
             * @enum {string}
             */
            kind: "note";
            item: components["schemas"]["NoteSummary"];
            matchedText: string;
        };
        SearchEventHit: {
            /**
             * @description discriminator enum property added by openapi-typescript
             * @enum {string}
             */
            kind: "event";
            item: components["schemas"]["EventSummary"];
            matchedText: string;
        };
        SearchHit: components["schemas"]["SearchPersonHit"] | components["schemas"]["SearchFamilyHit"] | components["schemas"]["SearchPlaceHit"] | components["schemas"]["SearchSourceHit"] | components["schemas"]["SearchNoteHit"] | components["schemas"]["SearchEventHit"];
        ProjectMemberPage: {
            items: components["schemas"]["ProjectMember"][];
            nextCursor?: components["schemas"]["Cursor"];
        };
        ActivityPage: {
            items: components["schemas"]["AuditEntry"][];
            nextCursor?: components["schemas"]["Cursor"];
        };
        PersonPage: {
            items: components["schemas"]["PersonSummary"][];
            nextCursor?: components["schemas"]["Cursor"];
        };
        FamilyPage: {
            items: components["schemas"]["FamilySummary"][];
            nextCursor?: components["schemas"]["Cursor"];
        };
        SiblingPage: {
            items: components["schemas"]["Sibling"][];
            nextCursor?: components["schemas"]["Cursor"];
        };
        TimelinePage: {
            items: components["schemas"]["TimelineEntry"][];
            nextCursor?: components["schemas"]["Cursor"];
        };
        CitationPage: {
            items: components["schemas"]["Citation"][];
            nextCursor?: components["schemas"]["Cursor"];
        };
        FamilyMembershipPage: {
            items: components["schemas"]["FamilyMembership"][];
            nextCursor?: components["schemas"]["Cursor"];
        };
        FamilyParentagePage: {
            items: components["schemas"]["ParentageContext"][];
            nextCursor?: components["schemas"]["Cursor"];
        };
        PartnershipEpisodePage: {
            items: components["schemas"]["PartnershipEpisode"][];
            nextCursor?: components["schemas"]["Cursor"];
        };
        QuestionPage: {
            items: components["schemas"]["Question"][];
            nextCursor?: components["schemas"]["Cursor"];
        };
        AssertionPage: {
            items: components["schemas"]["Assertion"][];
            nextCursor?: components["schemas"]["Cursor"];
        };
        EventPage: {
            items: components["schemas"]["EventSummary"][];
            nextCursor?: components["schemas"]["Cursor"];
        };
        ReportGroupPage: {
            items: components["schemas"]["ReportGroup"][];
            nextCursor?: components["schemas"]["Cursor"];
        };
        PlacePage: {
            items: components["schemas"]["PlaceSummary"][];
            nextCursor?: components["schemas"]["Cursor"];
        };
        PlaceNamePage: {
            items: components["schemas"]["PlaceName"][];
            nextCursor?: components["schemas"]["Cursor"];
        };
        PlaceHierarchyPage: {
            items: components["schemas"]["PlaceHierarchy"][];
            nextCursor?: components["schemas"]["Cursor"];
        };
        HoldingPage: {
            items: components["schemas"]["Holding"][];
            nextCursor?: components["schemas"]["Cursor"];
        };
        TranscriptionPage: {
            items: components["schemas"]["Transcription"][];
            nextCursor?: components["schemas"]["Cursor"];
        };
        PlaceDisplayNameInput: {
            placeNameId: components["schemas"]["NullableUuidV7"];
        };
        SourcePage: {
            items: components["schemas"]["SourceSummary"][];
            nextCursor?: components["schemas"]["Cursor"];
        };
        RepositoryPage: {
            items: components["schemas"]["Repository"][];
            nextCursor?: components["schemas"]["Cursor"];
        };
        EvidencePage: {
            items: components["schemas"]["Evidence"][];
            nextCursor?: components["schemas"]["Cursor"];
        };
        CitationContextPage: {
            items: components["schemas"]["CitationContext"][];
            nextCursor?: components["schemas"]["Cursor"];
        };
        NotePage: {
            items: components["schemas"]["NoteSummary"][];
            nextCursor?: components["schemas"]["Cursor"];
        };
        MediaPage: {
            items: components["schemas"]["MediaSummary"][];
            nextCursor?: components["schemas"]["Cursor"];
        };
        MediaLinkPage: {
            items: components["schemas"]["MediaLink"][];
            nextCursor?: components["schemas"]["Cursor"];
        };
        MediaLinkInput: {
            label?: string;
            pageStart?: number;
            pageEnd?: number;
            isPrimary?: boolean;
        };
        SearchPage: {
            items: components["schemas"]["SearchHit"][];
            nextCursor?: components["schemas"]["Cursor"];
        };
    };
    responses: {
        /** @description invalid_request, invalid_cursor */
        Problem400: {
            headers: {
                [name: string]: unknown;
            };
            content: {
                "application/problem+json": components["schemas"]["Problem"];
            };
        };
        /** @description session_required */
        Problem401: {
            headers: {
                "WWW-Authenticate": components["headers"]["SessionChallenge"];
                [name: string]: unknown;
            };
            content: {
                "application/problem+json": components["schemas"]["Problem"];
            };
        };
        /** @description permission_denied, origin_denied */
        Problem403: {
            headers: {
                [name: string]: unknown;
            };
            content: {
                "application/problem+json": components["schemas"]["Problem"];
            };
        };
        /** @description not_found */
        Problem404: {
            headers: {
                [name: string]: unknown;
            };
            content: {
                "application/problem+json": components["schemas"]["Problem"];
            };
        };
        /** @description method_not_allowed */
        Problem405: {
            headers: {
                Allow: components["headers"]["Allow"];
                [name: string]: unknown;
            };
            content: {
                "application/problem+json": components["schemas"]["Problem"];
            };
        };
        /** @description reference_conflict, delete_blocked, duplicate_relationship, duplicate_question, duplicate_event, invalid_family_change, preference_cycle, place_cycle, assertion_locked, transcription_locked, merge_conflict, person_merged, last_owner, operation_id_reused, cursor_stale, media_unavailable, citation_locked */
        Problem409: {
            headers: {
                [name: string]: unknown;
            };
            content: {
                "application/problem+json": components["schemas"]["Problem"];
            };
        };
        /** @description revision_conflict, merge_preview_stale */
        Problem412: {
            headers: {
                [name: string]: unknown;
            };
            content: {
                "application/problem+json": components["schemas"]["Problem"];
            };
        };
        /** @description payload_too_large */
        Problem413: {
            headers: {
                [name: string]: unknown;
            };
            content: {
                "application/problem+json": components["schemas"]["Problem"];
            };
        };
        /** @description unsupported_media_type */
        Problem415: {
            headers: {
                [name: string]: unknown;
            };
            content: {
                "application/problem+json": components["schemas"]["Problem"];
            };
        };
        /** @description range_not_satisfiable */
        Problem416: {
            headers: {
                "Content-Range": components["headers"]["ContentRange"];
                [name: string]: unknown;
            };
            content: {
                "application/problem+json": components["schemas"]["Problem"];
            };
        };
        /** @description validation_failed, self_relationship, invalid_role, invalid_historical_date, invalid_selection, graph_too_large, invalid_media, search_too_broad */
        Problem422: {
            headers: {
                [name: string]: unknown;
            };
            content: {
                "application/problem+json": components["schemas"]["Problem"];
            };
        };
        /** @description revision_required */
        Problem428: {
            headers: {
                [name: string]: unknown;
            };
            content: {
                "application/problem+json": components["schemas"]["Problem"];
            };
        };
        /** @description internal_error */
        Problem500: {
            headers: {
                [name: string]: unknown;
            };
            content: {
                "application/problem+json": components["schemas"]["Problem"];
            };
        };
        /** @description temporarily_unavailable */
        Problem503: {
            headers: {
                "Retry-After": components["headers"]["RetryAfter"];
                [name: string]: unknown;
            };
            content: {
                "application/problem+json": components["schemas"]["Problem"];
            };
        };
    };
    parameters: {
        TreeId: components["schemas"]["UuidV7"];
        PersonId: components["schemas"]["UuidV7"];
        FamilyId: components["schemas"]["UuidV7"];
        EpisodeId: components["schemas"]["UuidV7"];
        EventId: components["schemas"]["UuidV7"];
        QuestionId: components["schemas"]["UuidV7"];
        AssertionId: components["schemas"]["UuidV7"];
        PlaceId: components["schemas"]["UuidV7"];
        PlaceNameId: components["schemas"]["UuidV7"];
        HierarchyId: components["schemas"]["UuidV7"];
        SourceId: components["schemas"]["UuidV7"];
        RepositoryId: components["schemas"]["UuidV7"];
        HoldingId: components["schemas"]["UuidV7"];
        CitationId: components["schemas"]["UuidV7"];
        TranscriptionId: components["schemas"]["UuidV7"];
        ReportId: components["schemas"]["UuidV7"];
        NoteId: components["schemas"]["UuidV7"];
        MediaId: components["schemas"]["UuidV7"];
        UserId: components["schemas"]["UuidV7"];
        TargetId: components["schemas"]["UuidV7"];
        TargetKind: "person" | "family" | "episode" | "event" | "place" | "place_name" | "place_hierarchy" | "source" | "repository";
        MediaTargetKind: "person" | "family" | "event" | "source" | "citation";
        /** @description Optionaler HTTP-Bytebereich nach RFC 9110 (z. B. bytes=0-65535). */
        RangeHeader: string;
        /** @description Gelesene Projekt-Revision als dezimale Ganzzahl. Fehlt sie, folgt 428. Sie gilt für den gesamten fachlichen Schreibvorgang. */
        ExpectedRevision: components["schemas"]["Revision"];
        /** @description Eine UUIDv7 pro Schreibabsicht. Bei unbekanntem Ergebnis exakt dieselbe Anfrage wiederholen. */
        OperationId: components["schemas"]["UuidV7"];
        /** @description Explizite Bestätigung nach Anzeige des Projektumfangs. */
        Confirmed: "delete";
        /** @description Seitengröße. Der Server liest intern einen zusätzlichen Treffer. */
        Limit: number;
        /** @description Opaker Fortsetzungsschlüssel desselben Abfragestands. */
        Cursor: components["schemas"]["Cursor"];
        /** @description Normalisierter Präfix. Ohne q normaler Listenmodus. */
        SearchPrefix: string;
        /** @description Nur bei einem Fundstellenziel. Fehlend bezeichnet den Link ohne Segment. */
        Segment: string;
    };
    requestBodies: never;
    headers: {
        /** @description Projektstand der Leseantwort oder des ursprünglichen erfolgreichen Commits. */
        ProjectRevision: components["schemas"]["Revision"];
        /** @description Gleichursprünglicher API-Pfad zur angelegten Ressource. */
        Location: string;
        /** @description Sitzung über den lokalen Start bzw. die spätere Anmeldung herstellen. */
        SessionChallenge: "Session realm=\"Radix\"";
        /** @description Bei vorübergehendem Ausfall, Sekunden bis zum nächsten Versuch. */
        RetryAfter: number;
        /** @description Sicherer Downloadname in attachment; filename und bei Bedarf filename*. */
        ContentDisposition: string;
        /** @description Kennzeichnet Unterstützung für HTTP-Byte-Range-Requests. */
        AcceptRanges: "bytes";
        /** @description Exakte Länge der ausgelieferten Nutzdaten in Bytes. */
        ContentLength: number;
        /** @description Ausgelieferter Bytebereich (bytes Start-End/Gesamt) oder Gesamtgröße bei 416 (bytes *\/Gesamt). */
        ContentRange: string;
        NoSniff: "nosniff";
        /** @description Private Projektdaten, Quittungen, Fehler und Downloads dürfen nicht zwischengespeichert werden. */
        CacheControlNoStore: "no-store";
        /** @description Zulässige HTTP-Methoden für den angefragten bekannten API-Pfad (HTTP 405). */
        Allow: string;
    };
    pathItems: never;
}
export type $defs = Record<string, never>;
export interface operations {
    listTrees: {
        parameters: {
            query?: {
                /** @description Seitengröße. Der Server liest intern einen zusätzlichen Treffer. */
                limit?: components["parameters"]["Limit"];
                /** @description Opaker Fortsetzungsschlüssel desselben Abfragestands. */
                cursor?: components["parameters"]["Cursor"];
            };
            header?: never;
            path?: never;
            cookie?: never;
        };
        requestBody?: never;
        responses: {
            /** @description Erfolgreich */
            200: {
                headers: {
                    [name: string]: unknown;
                };
                content: {
                    "application/json": components["schemas"]["TreePage"];
                };
            };
            400: components["responses"]["Problem400"];
            401: components["responses"]["Problem401"];
            403: components["responses"]["Problem403"];
            500: components["responses"]["Problem500"];
            503: components["responses"]["Problem503"];
        };
    };
    createTree: {
        parameters: {
            query?: never;
            header: {
                /** @description Eine UUIDv7 pro Schreibabsicht. Bei unbekanntem Ergebnis exakt dieselbe Anfrage wiederholen. */
                "Operation-Id": components["parameters"]["OperationId"];
            };
            path?: never;
            cookie?: never;
        };
        requestBody: {
            content: {
                "application/json": components["schemas"]["TreeCreate"];
            };
        };
        responses: {
            /** @description Angelegt */
            201: {
                headers: {
                    Location: components["headers"]["Location"];
                    "Project-Revision": components["headers"]["ProjectRevision"];
                    [name: string]: unknown;
                };
                content: {
                    "application/json": components["schemas"]["WriteReceipt"];
                };
            };
            400: components["responses"]["Problem400"];
            401: components["responses"]["Problem401"];
            403: components["responses"]["Problem403"];
            409: components["responses"]["Problem409"];
            413: components["responses"]["Problem413"];
            415: components["responses"]["Problem415"];
            422: components["responses"]["Problem422"];
            500: components["responses"]["Problem500"];
            503: components["responses"]["Problem503"];
        };
    };
    getTree: {
        parameters: {
            query?: never;
            header?: never;
            path: {
                treeId: components["parameters"]["TreeId"];
            };
            cookie?: never;
        };
        requestBody?: never;
        responses: {
            /** @description Erfolgreich */
            200: {
                headers: {
                    "Project-Revision": components["headers"]["ProjectRevision"];
                    [name: string]: unknown;
                };
                content: {
                    "application/json": components["schemas"]["TreeOverview"];
                };
            };
            400: components["responses"]["Problem400"];
            401: components["responses"]["Problem401"];
            403: components["responses"]["Problem403"];
            404: components["responses"]["Problem404"];
            500: components["responses"]["Problem500"];
            503: components["responses"]["Problem503"];
        };
    };
    updateTree: {
        parameters: {
            query?: never;
            header: {
                /** @description Gelesene Projekt-Revision als dezimale Ganzzahl. Fehlt sie, folgt 428. Sie gilt für den gesamten fachlichen Schreibvorgang. */
                "If-Project-Revision": components["parameters"]["ExpectedRevision"];
                /** @description Eine UUIDv7 pro Schreibabsicht. Bei unbekanntem Ergebnis exakt dieselbe Anfrage wiederholen. */
                "Operation-Id": components["parameters"]["OperationId"];
            };
            path: {
                treeId: components["parameters"]["TreeId"];
            };
            cookie?: never;
        };
        requestBody: {
            content: {
                "application/json": components["schemas"]["TreeEdit"];
            };
        };
        responses: {
            /** @description Erfolgreich */
            200: {
                headers: {
                    "Project-Revision": components["headers"]["ProjectRevision"];
                    [name: string]: unknown;
                };
                content: {
                    "application/json": components["schemas"]["WriteReceipt"];
                };
            };
            400: components["responses"]["Problem400"];
            401: components["responses"]["Problem401"];
            403: components["responses"]["Problem403"];
            404: components["responses"]["Problem404"];
            409: components["responses"]["Problem409"];
            412: components["responses"]["Problem412"];
            413: components["responses"]["Problem413"];
            415: components["responses"]["Problem415"];
            422: components["responses"]["Problem422"];
            428: components["responses"]["Problem428"];
            500: components["responses"]["Problem500"];
            503: components["responses"]["Problem503"];
        };
    };
    deleteTree: {
        parameters: {
            query?: never;
            header: {
                /** @description Gelesene Projekt-Revision als dezimale Ganzzahl. Fehlt sie, folgt 428. Sie gilt für den gesamten fachlichen Schreibvorgang. */
                "If-Project-Revision": components["parameters"]["ExpectedRevision"];
                /** @description Explizite Bestätigung nach Anzeige des Projektumfangs. */
                "Confirm-Project-Deletion": components["parameters"]["Confirmed"];
            };
            path: {
                treeId: components["parameters"]["TreeId"];
            };
            cookie?: never;
        };
        requestBody?: never;
        responses: {
            /** @description Gelöscht */
            204: {
                headers: {
                    [name: string]: unknown;
                };
                content?: never;
            };
            400: components["responses"]["Problem400"];
            401: components["responses"]["Problem401"];
            403: components["responses"]["Problem403"];
            404: components["responses"]["Problem404"];
            409: components["responses"]["Problem409"];
            412: components["responses"]["Problem412"];
            428: components["responses"]["Problem428"];
            500: components["responses"]["Problem500"];
            503: components["responses"]["Problem503"];
        };
    };
    listProjectMembers: {
        parameters: {
            query?: {
                /** @description Seitengröße. Der Server liest intern einen zusätzlichen Treffer. */
                limit?: components["parameters"]["Limit"];
                /** @description Opaker Fortsetzungsschlüssel desselben Abfragestands. */
                cursor?: components["parameters"]["Cursor"];
            };
            header?: never;
            path: {
                treeId: components["parameters"]["TreeId"];
            };
            cookie?: never;
        };
        requestBody?: never;
        responses: {
            /** @description Erfolgreich */
            200: {
                headers: {
                    "Project-Revision": components["headers"]["ProjectRevision"];
                    [name: string]: unknown;
                };
                content: {
                    "application/json": components["schemas"]["ProjectMemberPage"];
                };
            };
            400: components["responses"]["Problem400"];
            401: components["responses"]["Problem401"];
            403: components["responses"]["Problem403"];
            404: components["responses"]["Problem404"];
            409: components["responses"]["Problem409"];
            500: components["responses"]["Problem500"];
            503: components["responses"]["Problem503"];
        };
    };
    setProjectMember: {
        parameters: {
            query?: never;
            header: {
                /** @description Gelesene Projekt-Revision als dezimale Ganzzahl. Fehlt sie, folgt 428. Sie gilt für den gesamten fachlichen Schreibvorgang. */
                "If-Project-Revision": components["parameters"]["ExpectedRevision"];
                /** @description Eine UUIDv7 pro Schreibabsicht. Bei unbekanntem Ergebnis exakt dieselbe Anfrage wiederholen. */
                "Operation-Id": components["parameters"]["OperationId"];
            };
            path: {
                treeId: components["parameters"]["TreeId"];
                userId: components["parameters"]["UserId"];
            };
            cookie?: never;
        };
        requestBody: {
            content: {
                "application/json": components["schemas"]["ProjectMemberInput"];
            };
        };
        responses: {
            /** @description Erfolgreich */
            200: {
                headers: {
                    "Project-Revision": components["headers"]["ProjectRevision"];
                    [name: string]: unknown;
                };
                content: {
                    "application/json": components["schemas"]["WriteReceipt"];
                };
            };
            400: components["responses"]["Problem400"];
            401: components["responses"]["Problem401"];
            403: components["responses"]["Problem403"];
            404: components["responses"]["Problem404"];
            409: components["responses"]["Problem409"];
            412: components["responses"]["Problem412"];
            413: components["responses"]["Problem413"];
            415: components["responses"]["Problem415"];
            422: components["responses"]["Problem422"];
            428: components["responses"]["Problem428"];
            500: components["responses"]["Problem500"];
            503: components["responses"]["Problem503"];
        };
    };
    removeProjectMember: {
        parameters: {
            query?: never;
            header: {
                /** @description Gelesene Projekt-Revision als dezimale Ganzzahl. Fehlt sie, folgt 428. Sie gilt für den gesamten fachlichen Schreibvorgang. */
                "If-Project-Revision": components["parameters"]["ExpectedRevision"];
                /** @description Eine UUIDv7 pro Schreibabsicht. Bei unbekanntem Ergebnis exakt dieselbe Anfrage wiederholen. */
                "Operation-Id": components["parameters"]["OperationId"];
            };
            path: {
                treeId: components["parameters"]["TreeId"];
                userId: components["parameters"]["UserId"];
            };
            cookie?: never;
        };
        requestBody?: never;
        responses: {
            /** @description Erfolgreich */
            200: {
                headers: {
                    "Project-Revision": components["headers"]["ProjectRevision"];
                    [name: string]: unknown;
                };
                content: {
                    "application/json": components["schemas"]["WriteReceipt"];
                };
            };
            400: components["responses"]["Problem400"];
            401: components["responses"]["Problem401"];
            403: components["responses"]["Problem403"];
            404: components["responses"]["Problem404"];
            409: components["responses"]["Problem409"];
            412: components["responses"]["Problem412"];
            428: components["responses"]["Problem428"];
            500: components["responses"]["Problem500"];
            503: components["responses"]["Problem503"];
        };
    };
    transferProjectOwnership: {
        parameters: {
            query?: never;
            header: {
                /** @description Gelesene Projekt-Revision als dezimale Ganzzahl. Fehlt sie, folgt 428. Sie gilt für den gesamten fachlichen Schreibvorgang. */
                "If-Project-Revision": components["parameters"]["ExpectedRevision"];
                /** @description Eine UUIDv7 pro Schreibabsicht. Bei unbekanntem Ergebnis exakt dieselbe Anfrage wiederholen. */
                "Operation-Id": components["parameters"]["OperationId"];
            };
            path: {
                treeId: components["parameters"]["TreeId"];
            };
            cookie?: never;
        };
        requestBody: {
            content: {
                "application/json": components["schemas"]["OwnerTransfer"];
            };
        };
        responses: {
            /** @description Erfolgreich */
            200: {
                headers: {
                    "Project-Revision": components["headers"]["ProjectRevision"];
                    [name: string]: unknown;
                };
                content: {
                    "application/json": components["schemas"]["WriteReceipt"];
                };
            };
            400: components["responses"]["Problem400"];
            401: components["responses"]["Problem401"];
            403: components["responses"]["Problem403"];
            404: components["responses"]["Problem404"];
            409: components["responses"]["Problem409"];
            412: components["responses"]["Problem412"];
            413: components["responses"]["Problem413"];
            415: components["responses"]["Problem415"];
            422: components["responses"]["Problem422"];
            428: components["responses"]["Problem428"];
            500: components["responses"]["Problem500"];
            503: components["responses"]["Problem503"];
        };
    };
    listProjectActivity: {
        parameters: {
            query?: {
                /** @description Seitengröße. Der Server liest intern einen zusätzlichen Treffer. */
                limit?: components["parameters"]["Limit"];
                /** @description Opaker Fortsetzungsschlüssel desselben Abfragestands. */
                cursor?: components["parameters"]["Cursor"];
            };
            header?: never;
            path: {
                treeId: components["parameters"]["TreeId"];
            };
            cookie?: never;
        };
        requestBody?: never;
        responses: {
            /** @description Erfolgreich */
            200: {
                headers: {
                    "Project-Revision": components["headers"]["ProjectRevision"];
                    [name: string]: unknown;
                };
                content: {
                    "application/json": components["schemas"]["ActivityPage"];
                };
            };
            400: components["responses"]["Problem400"];
            401: components["responses"]["Problem401"];
            403: components["responses"]["Problem403"];
            404: components["responses"]["Problem404"];
            409: components["responses"]["Problem409"];
            500: components["responses"]["Problem500"];
            503: components["responses"]["Problem503"];
        };
    };
    listPersons: {
        parameters: {
            query?: {
                /** @description Seitengröße. Der Server liest intern einen zusätzlichen Treffer. */
                limit?: components["parameters"]["Limit"];
                /** @description Opaker Fortsetzungsschlüssel desselben Abfragestands. */
                cursor?: components["parameters"]["Cursor"];
                /** @description Normalisierter Präfix. Ohne q normaler Listenmodus. */
                q?: components["parameters"]["SearchPrefix"];
                birthPlaceId?: components["schemas"]["UuidV7"];
                missingBirthDate?: boolean;
                sort?: "id" | "name";
            };
            header?: never;
            path: {
                treeId: components["parameters"]["TreeId"];
            };
            cookie?: never;
        };
        requestBody?: never;
        responses: {
            /** @description Erfolgreich */
            200: {
                headers: {
                    "Project-Revision": components["headers"]["ProjectRevision"];
                    [name: string]: unknown;
                };
                content: {
                    "application/json": components["schemas"]["PersonPage"];
                };
            };
            400: components["responses"]["Problem400"];
            401: components["responses"]["Problem401"];
            403: components["responses"]["Problem403"];
            404: components["responses"]["Problem404"];
            409: components["responses"]["Problem409"];
            422: components["responses"]["Problem422"];
            500: components["responses"]["Problem500"];
            503: components["responses"]["Problem503"];
        };
    };
    createPerson: {
        parameters: {
            query?: never;
            header: {
                /** @description Gelesene Projekt-Revision als dezimale Ganzzahl. Fehlt sie, folgt 428. Sie gilt für den gesamten fachlichen Schreibvorgang. */
                "If-Project-Revision": components["parameters"]["ExpectedRevision"];
                /** @description Eine UUIDv7 pro Schreibabsicht. Bei unbekanntem Ergebnis exakt dieselbe Anfrage wiederholen. */
                "Operation-Id": components["parameters"]["OperationId"];
            };
            path: {
                treeId: components["parameters"]["TreeId"];
            };
            cookie?: never;
        };
        requestBody: {
            content: {
                "application/json": components["schemas"]["PersonCreate"];
            };
        };
        responses: {
            /** @description Angelegt */
            201: {
                headers: {
                    "Project-Revision": components["headers"]["ProjectRevision"];
                    Location: components["headers"]["Location"];
                    [name: string]: unknown;
                };
                content: {
                    "application/json": components["schemas"]["WriteReceipt"];
                };
            };
            400: components["responses"]["Problem400"];
            401: components["responses"]["Problem401"];
            403: components["responses"]["Problem403"];
            404: components["responses"]["Problem404"];
            409: components["responses"]["Problem409"];
            412: components["responses"]["Problem412"];
            413: components["responses"]["Problem413"];
            415: components["responses"]["Problem415"];
            422: components["responses"]["Problem422"];
            428: components["responses"]["Problem428"];
            500: components["responses"]["Problem500"];
            503: components["responses"]["Problem503"];
        };
    };
    getPerson: {
        parameters: {
            query?: never;
            header?: never;
            path: {
                treeId: components["parameters"]["TreeId"];
                personId: components["parameters"]["PersonId"];
            };
            cookie?: never;
        };
        requestBody?: never;
        responses: {
            /** @description Erfolgreich */
            200: {
                headers: {
                    "Project-Revision": components["headers"]["ProjectRevision"];
                    [name: string]: unknown;
                };
                content: {
                    "application/json": components["schemas"]["PersonDetail"];
                };
            };
            400: components["responses"]["Problem400"];
            401: components["responses"]["Problem401"];
            403: components["responses"]["Problem403"];
            404: components["responses"]["Problem404"];
            500: components["responses"]["Problem500"];
            503: components["responses"]["Problem503"];
        };
    };
    deletePerson: {
        parameters: {
            query?: never;
            header: {
                /** @description Gelesene Projekt-Revision als dezimale Ganzzahl. Fehlt sie, folgt 428. Sie gilt für den gesamten fachlichen Schreibvorgang. */
                "If-Project-Revision": components["parameters"]["ExpectedRevision"];
                /** @description Eine UUIDv7 pro Schreibabsicht. Bei unbekanntem Ergebnis exakt dieselbe Anfrage wiederholen. */
                "Operation-Id": components["parameters"]["OperationId"];
            };
            path: {
                treeId: components["parameters"]["TreeId"];
                personId: components["parameters"]["PersonId"];
            };
            cookie?: never;
        };
        requestBody?: never;
        responses: {
            /** @description Erfolgreich */
            200: {
                headers: {
                    "Project-Revision": components["headers"]["ProjectRevision"];
                    [name: string]: unknown;
                };
                content: {
                    "application/json": components["schemas"]["WriteReceipt"];
                };
            };
            400: components["responses"]["Problem400"];
            401: components["responses"]["Problem401"];
            403: components["responses"]["Problem403"];
            404: components["responses"]["Problem404"];
            409: components["responses"]["Problem409"];
            412: components["responses"]["Problem412"];
            428: components["responses"]["Problem428"];
            500: components["responses"]["Problem500"];
            503: components["responses"]["Problem503"];
        };
    };
    resolvePerson: {
        parameters: {
            query?: never;
            header?: never;
            path: {
                treeId: components["parameters"]["TreeId"];
                personId: components["parameters"]["PersonId"];
            };
            cookie?: never;
        };
        requestBody?: never;
        responses: {
            /** @description Erfolgreich */
            200: {
                headers: {
                    "Project-Revision": components["headers"]["ProjectRevision"];
                    [name: string]: unknown;
                };
                content: {
                    "application/json": components["schemas"]["PersonResolution"];
                };
            };
            400: components["responses"]["Problem400"];
            401: components["responses"]["Problem401"];
            403: components["responses"]["Problem403"];
            404: components["responses"]["Problem404"];
            500: components["responses"]["Problem500"];
            503: components["responses"]["Problem503"];
        };
    };
    applyPersonChanges: {
        parameters: {
            query?: never;
            header: {
                /** @description Gelesene Projekt-Revision als dezimale Ganzzahl. Fehlt sie, folgt 428. Sie gilt für den gesamten fachlichen Schreibvorgang. */
                "If-Project-Revision": components["parameters"]["ExpectedRevision"];
                /** @description Eine UUIDv7 pro Schreibabsicht. Bei unbekanntem Ergebnis exakt dieselbe Anfrage wiederholen. */
                "Operation-Id": components["parameters"]["OperationId"];
            };
            path: {
                treeId: components["parameters"]["TreeId"];
                personId: components["parameters"]["PersonId"];
            };
            cookie?: never;
        };
        requestBody: {
            content: {
                "application/json": components["schemas"]["PersonChangeSet"];
            };
        };
        responses: {
            /** @description Erfolgreich */
            200: {
                headers: {
                    "Project-Revision": components["headers"]["ProjectRevision"];
                    [name: string]: unknown;
                };
                content: {
                    "application/json": components["schemas"]["WriteReceipt"];
                };
            };
            400: components["responses"]["Problem400"];
            401: components["responses"]["Problem401"];
            403: components["responses"]["Problem403"];
            404: components["responses"]["Problem404"];
            409: components["responses"]["Problem409"];
            412: components["responses"]["Problem412"];
            413: components["responses"]["Problem413"];
            415: components["responses"]["Problem415"];
            422: components["responses"]["Problem422"];
            428: components["responses"]["Problem428"];
            500: components["responses"]["Problem500"];
            503: components["responses"]["Problem503"];
        };
    };
    setPersonDisplayName: {
        parameters: {
            query?: never;
            header: {
                /** @description Gelesene Projekt-Revision als dezimale Ganzzahl. Fehlt sie, folgt 428. Sie gilt für den gesamten fachlichen Schreibvorgang. */
                "If-Project-Revision": components["parameters"]["ExpectedRevision"];
                /** @description Eine UUIDv7 pro Schreibabsicht. Bei unbekanntem Ergebnis exakt dieselbe Anfrage wiederholen. */
                "Operation-Id": components["parameters"]["OperationId"];
            };
            path: {
                treeId: components["parameters"]["TreeId"];
                personId: components["parameters"]["PersonId"];
            };
            cookie?: never;
        };
        requestBody: {
            content: {
                "application/json": components["schemas"]["DisplayNameInput"];
            };
        };
        responses: {
            /** @description Erfolgreich */
            200: {
                headers: {
                    "Project-Revision": components["headers"]["ProjectRevision"];
                    [name: string]: unknown;
                };
                content: {
                    "application/json": components["schemas"]["WriteReceipt"];
                };
            };
            400: components["responses"]["Problem400"];
            401: components["responses"]["Problem401"];
            403: components["responses"]["Problem403"];
            404: components["responses"]["Problem404"];
            409: components["responses"]["Problem409"];
            412: components["responses"]["Problem412"];
            413: components["responses"]["Problem413"];
            415: components["responses"]["Problem415"];
            422: components["responses"]["Problem422"];
            428: components["responses"]["Problem428"];
            500: components["responses"]["Problem500"];
            503: components["responses"]["Problem503"];
        };
    };
    listPersonFamilies: {
        parameters: {
            query?: {
                /** @description Seitengröße. Der Server liest intern einen zusätzlichen Treffer. */
                limit?: components["parameters"]["Limit"];
                /** @description Opaker Fortsetzungsschlüssel desselben Abfragestands. */
                cursor?: components["parameters"]["Cursor"];
            };
            header?: never;
            path: {
                treeId: components["parameters"]["TreeId"];
                personId: components["parameters"]["PersonId"];
            };
            cookie?: never;
        };
        requestBody?: never;
        responses: {
            /** @description Erfolgreich */
            200: {
                headers: {
                    "Project-Revision": components["headers"]["ProjectRevision"];
                    [name: string]: unknown;
                };
                content: {
                    "application/json": components["schemas"]["FamilyPage"];
                };
            };
            400: components["responses"]["Problem400"];
            401: components["responses"]["Problem401"];
            403: components["responses"]["Problem403"];
            404: components["responses"]["Problem404"];
            409: components["responses"]["Problem409"];
            500: components["responses"]["Problem500"];
            503: components["responses"]["Problem503"];
        };
    };
    listPersonSiblings: {
        parameters: {
            query?: {
                /** @description Seitengröße. Der Server liest intern einen zusätzlichen Treffer. */
                limit?: components["parameters"]["Limit"];
                /** @description Opaker Fortsetzungsschlüssel desselben Abfragestands. */
                cursor?: components["parameters"]["Cursor"];
            };
            header?: never;
            path: {
                treeId: components["parameters"]["TreeId"];
                personId: components["parameters"]["PersonId"];
            };
            cookie?: never;
        };
        requestBody?: never;
        responses: {
            /** @description Erfolgreich */
            200: {
                headers: {
                    "Project-Revision": components["headers"]["ProjectRevision"];
                    [name: string]: unknown;
                };
                content: {
                    "application/json": components["schemas"]["SiblingPage"];
                };
            };
            400: components["responses"]["Problem400"];
            401: components["responses"]["Problem401"];
            403: components["responses"]["Problem403"];
            404: components["responses"]["Problem404"];
            409: components["responses"]["Problem409"];
            500: components["responses"]["Problem500"];
            503: components["responses"]["Problem503"];
        };
    };
    getPersonTimeline: {
        parameters: {
            query?: {
                /** @description Seitengröße. Der Server liest intern einen zusätzlichen Treffer. */
                limit?: components["parameters"]["Limit"];
                /** @description Opaker Fortsetzungsschlüssel desselben Abfragestands. */
                cursor?: components["parameters"]["Cursor"];
                includeDenied?: boolean;
            };
            header?: never;
            path: {
                treeId: components["parameters"]["TreeId"];
                personId: components["parameters"]["PersonId"];
            };
            cookie?: never;
        };
        requestBody?: never;
        responses: {
            /** @description Erfolgreich */
            200: {
                headers: {
                    "Project-Revision": components["headers"]["ProjectRevision"];
                    [name: string]: unknown;
                };
                content: {
                    "application/json": components["schemas"]["TimelinePage"];
                };
            };
            400: components["responses"]["Problem400"];
            401: components["responses"]["Problem401"];
            403: components["responses"]["Problem403"];
            404: components["responses"]["Problem404"];
            409: components["responses"]["Problem409"];
            500: components["responses"]["Problem500"];
            503: components["responses"]["Problem503"];
        };
    };
    listPersonCitations: {
        parameters: {
            query?: {
                /** @description Seitengröße. Der Server liest intern einen zusätzlichen Treffer. */
                limit?: components["parameters"]["Limit"];
                /** @description Opaker Fortsetzungsschlüssel desselben Abfragestands. */
                cursor?: components["parameters"]["Cursor"];
            };
            header?: never;
            path: {
                treeId: components["parameters"]["TreeId"];
                personId: components["parameters"]["PersonId"];
            };
            cookie?: never;
        };
        requestBody?: never;
        responses: {
            /** @description Erfolgreich */
            200: {
                headers: {
                    "Project-Revision": components["headers"]["ProjectRevision"];
                    [name: string]: unknown;
                };
                content: {
                    "application/json": components["schemas"]["CitationPage"];
                };
            };
            400: components["responses"]["Problem400"];
            401: components["responses"]["Problem401"];
            403: components["responses"]["Problem403"];
            404: components["responses"]["Problem404"];
            409: components["responses"]["Problem409"];
            500: components["responses"]["Problem500"];
            503: components["responses"]["Problem503"];
        };
    };
    listFamilies: {
        parameters: {
            query?: {
                /** @description Seitengröße. Der Server liest intern einen zusätzlichen Treffer. */
                limit?: components["parameters"]["Limit"];
                /** @description Opaker Fortsetzungsschlüssel desselben Abfragestands. */
                cursor?: components["parameters"]["Cursor"];
                /** @description Normalisierter Präfix. Ohne q normaler Listenmodus. */
                q?: components["parameters"]["SearchPrefix"];
                marriageStatus?: "affirmed" | "open" | "denied";
            };
            header?: never;
            path: {
                treeId: components["parameters"]["TreeId"];
            };
            cookie?: never;
        };
        requestBody?: never;
        responses: {
            /** @description Erfolgreich */
            200: {
                headers: {
                    "Project-Revision": components["headers"]["ProjectRevision"];
                    [name: string]: unknown;
                };
                content: {
                    "application/json": components["schemas"]["FamilyPage"];
                };
            };
            400: components["responses"]["Problem400"];
            401: components["responses"]["Problem401"];
            403: components["responses"]["Problem403"];
            404: components["responses"]["Problem404"];
            409: components["responses"]["Problem409"];
            422: components["responses"]["Problem422"];
            500: components["responses"]["Problem500"];
            503: components["responses"]["Problem503"];
        };
    };
    createFamily: {
        parameters: {
            query?: never;
            header: {
                /** @description Gelesene Projekt-Revision als dezimale Ganzzahl. Fehlt sie, folgt 428. Sie gilt für den gesamten fachlichen Schreibvorgang. */
                "If-Project-Revision": components["parameters"]["ExpectedRevision"];
                /** @description Eine UUIDv7 pro Schreibabsicht. Bei unbekanntem Ergebnis exakt dieselbe Anfrage wiederholen. */
                "Operation-Id": components["parameters"]["OperationId"];
            };
            path: {
                treeId: components["parameters"]["TreeId"];
            };
            cookie?: never;
        };
        requestBody: {
            content: {
                "application/json": components["schemas"]["FamilyCreate"];
            };
        };
        responses: {
            /** @description Angelegt */
            201: {
                headers: {
                    "Project-Revision": components["headers"]["ProjectRevision"];
                    Location: components["headers"]["Location"];
                    [name: string]: unknown;
                };
                content: {
                    "application/json": components["schemas"]["WriteReceipt"];
                };
            };
            400: components["responses"]["Problem400"];
            401: components["responses"]["Problem401"];
            403: components["responses"]["Problem403"];
            404: components["responses"]["Problem404"];
            409: components["responses"]["Problem409"];
            412: components["responses"]["Problem412"];
            413: components["responses"]["Problem413"];
            415: components["responses"]["Problem415"];
            422: components["responses"]["Problem422"];
            428: components["responses"]["Problem428"];
            500: components["responses"]["Problem500"];
            503: components["responses"]["Problem503"];
        };
    };
    getFamily: {
        parameters: {
            query?: never;
            header?: never;
            path: {
                treeId: components["parameters"]["TreeId"];
                familyId: components["parameters"]["FamilyId"];
            };
            cookie?: never;
        };
        requestBody?: never;
        responses: {
            /** @description Erfolgreich */
            200: {
                headers: {
                    "Project-Revision": components["headers"]["ProjectRevision"];
                    [name: string]: unknown;
                };
                content: {
                    "application/json": components["schemas"]["FamilyDetail"];
                };
            };
            400: components["responses"]["Problem400"];
            401: components["responses"]["Problem401"];
            403: components["responses"]["Problem403"];
            404: components["responses"]["Problem404"];
            500: components["responses"]["Problem500"];
            503: components["responses"]["Problem503"];
        };
    };
    updateFamily: {
        parameters: {
            query?: never;
            header: {
                /** @description Gelesene Projekt-Revision als dezimale Ganzzahl. Fehlt sie, folgt 428. Sie gilt für den gesamten fachlichen Schreibvorgang. */
                "If-Project-Revision": components["parameters"]["ExpectedRevision"];
                /** @description Eine UUIDv7 pro Schreibabsicht. Bei unbekanntem Ergebnis exakt dieselbe Anfrage wiederholen. */
                "Operation-Id": components["parameters"]["OperationId"];
            };
            path: {
                treeId: components["parameters"]["TreeId"];
                familyId: components["parameters"]["FamilyId"];
            };
            cookie?: never;
        };
        requestBody: {
            content: {
                "application/json": components["schemas"]["FamilyEdit"];
            };
        };
        responses: {
            /** @description Erfolgreich */
            200: {
                headers: {
                    "Project-Revision": components["headers"]["ProjectRevision"];
                    [name: string]: unknown;
                };
                content: {
                    "application/json": components["schemas"]["WriteReceipt"];
                };
            };
            400: components["responses"]["Problem400"];
            401: components["responses"]["Problem401"];
            403: components["responses"]["Problem403"];
            404: components["responses"]["Problem404"];
            409: components["responses"]["Problem409"];
            412: components["responses"]["Problem412"];
            413: components["responses"]["Problem413"];
            415: components["responses"]["Problem415"];
            422: components["responses"]["Problem422"];
            428: components["responses"]["Problem428"];
            500: components["responses"]["Problem500"];
            503: components["responses"]["Problem503"];
        };
    };
    deleteFamily: {
        parameters: {
            query?: never;
            header: {
                /** @description Gelesene Projekt-Revision als dezimale Ganzzahl. Fehlt sie, folgt 428. Sie gilt für den gesamten fachlichen Schreibvorgang. */
                "If-Project-Revision": components["parameters"]["ExpectedRevision"];
                /** @description Eine UUIDv7 pro Schreibabsicht. Bei unbekanntem Ergebnis exakt dieselbe Anfrage wiederholen. */
                "Operation-Id": components["parameters"]["OperationId"];
            };
            path: {
                treeId: components["parameters"]["TreeId"];
                familyId: components["parameters"]["FamilyId"];
            };
            cookie?: never;
        };
        requestBody?: never;
        responses: {
            /** @description Erfolgreich */
            200: {
                headers: {
                    "Project-Revision": components["headers"]["ProjectRevision"];
                    [name: string]: unknown;
                };
                content: {
                    "application/json": components["schemas"]["WriteReceipt"];
                };
            };
            400: components["responses"]["Problem400"];
            401: components["responses"]["Problem401"];
            403: components["responses"]["Problem403"];
            404: components["responses"]["Problem404"];
            409: components["responses"]["Problem409"];
            412: components["responses"]["Problem412"];
            428: components["responses"]["Problem428"];
            500: components["responses"]["Problem500"];
            503: components["responses"]["Problem503"];
        };
    };
    applyFamilyChanges: {
        parameters: {
            query?: never;
            header: {
                /** @description Gelesene Projekt-Revision als dezimale Ganzzahl. Fehlt sie, folgt 428. Sie gilt für den gesamten fachlichen Schreibvorgang. */
                "If-Project-Revision": components["parameters"]["ExpectedRevision"];
                /** @description Eine UUIDv7 pro Schreibabsicht. Bei unbekanntem Ergebnis exakt dieselbe Anfrage wiederholen. */
                "Operation-Id": components["parameters"]["OperationId"];
            };
            path: {
                treeId: components["parameters"]["TreeId"];
                familyId: components["parameters"]["FamilyId"];
            };
            cookie?: never;
        };
        requestBody: {
            content: {
                "application/json": components["schemas"]["FamilyChangeSet"];
            };
        };
        responses: {
            /** @description Erfolgreich */
            200: {
                headers: {
                    "Project-Revision": components["headers"]["ProjectRevision"];
                    [name: string]: unknown;
                };
                content: {
                    "application/json": components["schemas"]["WriteReceipt"];
                };
            };
            400: components["responses"]["Problem400"];
            401: components["responses"]["Problem401"];
            403: components["responses"]["Problem403"];
            404: components["responses"]["Problem404"];
            409: components["responses"]["Problem409"];
            412: components["responses"]["Problem412"];
            413: components["responses"]["Problem413"];
            415: components["responses"]["Problem415"];
            422: components["responses"]["Problem422"];
            428: components["responses"]["Problem428"];
            500: components["responses"]["Problem500"];
            503: components["responses"]["Problem503"];
        };
    };
    listFamilyMemberships: {
        parameters: {
            query?: {
                /** @description Seitengröße. Der Server liest intern einen zusätzlichen Treffer. */
                limit?: components["parameters"]["Limit"];
                /** @description Opaker Fortsetzungsschlüssel desselben Abfragestands. */
                cursor?: components["parameters"]["Cursor"];
                includeAlternatives?: boolean;
            };
            header?: never;
            path: {
                treeId: components["parameters"]["TreeId"];
                familyId: components["parameters"]["FamilyId"];
            };
            cookie?: never;
        };
        requestBody?: never;
        responses: {
            /** @description Erfolgreich */
            200: {
                headers: {
                    "Project-Revision": components["headers"]["ProjectRevision"];
                    [name: string]: unknown;
                };
                content: {
                    "application/json": components["schemas"]["FamilyMembershipPage"];
                };
            };
            400: components["responses"]["Problem400"];
            401: components["responses"]["Problem401"];
            403: components["responses"]["Problem403"];
            404: components["responses"]["Problem404"];
            409: components["responses"]["Problem409"];
            500: components["responses"]["Problem500"];
            503: components["responses"]["Problem503"];
        };
    };
    listFamilyParentages: {
        parameters: {
            query?: {
                /** @description Seitengröße. Der Server liest intern einen zusätzlichen Treffer. */
                limit?: components["parameters"]["Limit"];
                /** @description Opaker Fortsetzungsschlüssel desselben Abfragestands. */
                cursor?: components["parameters"]["Cursor"];
                includeAlternatives?: boolean;
            };
            header?: never;
            path: {
                treeId: components["parameters"]["TreeId"];
                familyId: components["parameters"]["FamilyId"];
            };
            cookie?: never;
        };
        requestBody?: never;
        responses: {
            /** @description Erfolgreich */
            200: {
                headers: {
                    "Project-Revision": components["headers"]["ProjectRevision"];
                    [name: string]: unknown;
                };
                content: {
                    "application/json": components["schemas"]["FamilyParentagePage"];
                };
            };
            400: components["responses"]["Problem400"];
            401: components["responses"]["Problem401"];
            403: components["responses"]["Problem403"];
            404: components["responses"]["Problem404"];
            409: components["responses"]["Problem409"];
            500: components["responses"]["Problem500"];
            503: components["responses"]["Problem503"];
        };
    };
    listPartnershipEpisodes: {
        parameters: {
            query?: {
                /** @description Seitengröße. Der Server liest intern einen zusätzlichen Treffer. */
                limit?: components["parameters"]["Limit"];
                /** @description Opaker Fortsetzungsschlüssel desselben Abfragestands. */
                cursor?: components["parameters"]["Cursor"];
            };
            header?: never;
            path: {
                treeId: components["parameters"]["TreeId"];
                familyId: components["parameters"]["FamilyId"];
            };
            cookie?: never;
        };
        requestBody?: never;
        responses: {
            /** @description Erfolgreich */
            200: {
                headers: {
                    "Project-Revision": components["headers"]["ProjectRevision"];
                    [name: string]: unknown;
                };
                content: {
                    "application/json": components["schemas"]["PartnershipEpisodePage"];
                };
            };
            400: components["responses"]["Problem400"];
            401: components["responses"]["Problem401"];
            403: components["responses"]["Problem403"];
            404: components["responses"]["Problem404"];
            409: components["responses"]["Problem409"];
            500: components["responses"]["Problem500"];
            503: components["responses"]["Problem503"];
        };
    };
    createPartnershipEpisode: {
        parameters: {
            query?: never;
            header: {
                /** @description Gelesene Projekt-Revision als dezimale Ganzzahl. Fehlt sie, folgt 428. Sie gilt für den gesamten fachlichen Schreibvorgang. */
                "If-Project-Revision": components["parameters"]["ExpectedRevision"];
                /** @description Eine UUIDv7 pro Schreibabsicht. Bei unbekanntem Ergebnis exakt dieselbe Anfrage wiederholen. */
                "Operation-Id": components["parameters"]["OperationId"];
            };
            path: {
                treeId: components["parameters"]["TreeId"];
                familyId: components["parameters"]["FamilyId"];
            };
            cookie?: never;
        };
        requestBody: {
            content: {
                "application/json": components["schemas"]["EpisodeInput"];
            };
        };
        responses: {
            /** @description Angelegt */
            201: {
                headers: {
                    "Project-Revision": components["headers"]["ProjectRevision"];
                    Location: components["headers"]["Location"];
                    [name: string]: unknown;
                };
                content: {
                    "application/json": components["schemas"]["WriteReceipt"];
                };
            };
            400: components["responses"]["Problem400"];
            401: components["responses"]["Problem401"];
            403: components["responses"]["Problem403"];
            404: components["responses"]["Problem404"];
            409: components["responses"]["Problem409"];
            412: components["responses"]["Problem412"];
            413: components["responses"]["Problem413"];
            415: components["responses"]["Problem415"];
            422: components["responses"]["Problem422"];
            428: components["responses"]["Problem428"];
            500: components["responses"]["Problem500"];
            503: components["responses"]["Problem503"];
        };
    };
    getPartnershipEpisode: {
        parameters: {
            query?: never;
            header?: never;
            path: {
                treeId: components["parameters"]["TreeId"];
                familyId: components["parameters"]["FamilyId"];
                episodeId: components["parameters"]["EpisodeId"];
            };
            cookie?: never;
        };
        requestBody?: never;
        responses: {
            /** @description Erfolgreich */
            200: {
                headers: {
                    "Project-Revision": components["headers"]["ProjectRevision"];
                    [name: string]: unknown;
                };
                content: {
                    "application/json": components["schemas"]["PartnershipEpisode"];
                };
            };
            400: components["responses"]["Problem400"];
            401: components["responses"]["Problem401"];
            403: components["responses"]["Problem403"];
            404: components["responses"]["Problem404"];
            500: components["responses"]["Problem500"];
            503: components["responses"]["Problem503"];
        };
    };
    updatePartnershipEpisode: {
        parameters: {
            query?: never;
            header: {
                /** @description Gelesene Projekt-Revision als dezimale Ganzzahl. Fehlt sie, folgt 428. Sie gilt für den gesamten fachlichen Schreibvorgang. */
                "If-Project-Revision": components["parameters"]["ExpectedRevision"];
                /** @description Eine UUIDv7 pro Schreibabsicht. Bei unbekanntem Ergebnis exakt dieselbe Anfrage wiederholen. */
                "Operation-Id": components["parameters"]["OperationId"];
            };
            path: {
                treeId: components["parameters"]["TreeId"];
                familyId: components["parameters"]["FamilyId"];
                episodeId: components["parameters"]["EpisodeId"];
            };
            cookie?: never;
        };
        requestBody: {
            content: {
                "application/json": components["schemas"]["EpisodeInput"];
            };
        };
        responses: {
            /** @description Erfolgreich */
            200: {
                headers: {
                    "Project-Revision": components["headers"]["ProjectRevision"];
                    [name: string]: unknown;
                };
                content: {
                    "application/json": components["schemas"]["WriteReceipt"];
                };
            };
            400: components["responses"]["Problem400"];
            401: components["responses"]["Problem401"];
            403: components["responses"]["Problem403"];
            404: components["responses"]["Problem404"];
            409: components["responses"]["Problem409"];
            412: components["responses"]["Problem412"];
            413: components["responses"]["Problem413"];
            415: components["responses"]["Problem415"];
            422: components["responses"]["Problem422"];
            428: components["responses"]["Problem428"];
            500: components["responses"]["Problem500"];
            503: components["responses"]["Problem503"];
        };
    };
    deletePartnershipEpisode: {
        parameters: {
            query?: never;
            header: {
                /** @description Gelesene Projekt-Revision als dezimale Ganzzahl. Fehlt sie, folgt 428. Sie gilt für den gesamten fachlichen Schreibvorgang. */
                "If-Project-Revision": components["parameters"]["ExpectedRevision"];
                /** @description Eine UUIDv7 pro Schreibabsicht. Bei unbekanntem Ergebnis exakt dieselbe Anfrage wiederholen. */
                "Operation-Id": components["parameters"]["OperationId"];
            };
            path: {
                treeId: components["parameters"]["TreeId"];
                familyId: components["parameters"]["FamilyId"];
                episodeId: components["parameters"]["EpisodeId"];
            };
            cookie?: never;
        };
        requestBody?: never;
        responses: {
            /** @description Erfolgreich */
            200: {
                headers: {
                    "Project-Revision": components["headers"]["ProjectRevision"];
                    [name: string]: unknown;
                };
                content: {
                    "application/json": components["schemas"]["WriteReceipt"];
                };
            };
            400: components["responses"]["Problem400"];
            401: components["responses"]["Problem401"];
            403: components["responses"]["Problem403"];
            404: components["responses"]["Problem404"];
            409: components["responses"]["Problem409"];
            412: components["responses"]["Problem412"];
            428: components["responses"]["Problem428"];
            500: components["responses"]["Problem500"];
            503: components["responses"]["Problem503"];
        };
    };
    listQuestions: {
        parameters: {
            query: {
                /** @description Seitengröße. Der Server liest intern einen zusätzlichen Treffer. */
                limit?: components["parameters"]["Limit"];
                /** @description Opaker Fortsetzungsschlüssel desselben Abfragestands. */
                cursor?: components["parameters"]["Cursor"];
                subjectKind: "person" | "event" | "episode";
                subjectId: components["schemas"]["UuidV7"];
                kind?: "name" | "property" | "occurrence" | "event_date" | "event_place" | "participant" | "membership" | "partners" | "parentage" | "bio_coverage";
            };
            header?: never;
            path: {
                treeId: components["parameters"]["TreeId"];
            };
            cookie?: never;
        };
        requestBody?: never;
        responses: {
            /** @description Erfolgreich */
            200: {
                headers: {
                    "Project-Revision": components["headers"]["ProjectRevision"];
                    [name: string]: unknown;
                };
                content: {
                    "application/json": components["schemas"]["QuestionPage"];
                };
            };
            400: components["responses"]["Problem400"];
            401: components["responses"]["Problem401"];
            403: components["responses"]["Problem403"];
            404: components["responses"]["Problem404"];
            409: components["responses"]["Problem409"];
            500: components["responses"]["Problem500"];
            503: components["responses"]["Problem503"];
        };
    };
    createQuestion: {
        parameters: {
            query?: never;
            header: {
                /** @description Gelesene Projekt-Revision als dezimale Ganzzahl. Fehlt sie, folgt 428. Sie gilt für den gesamten fachlichen Schreibvorgang. */
                "If-Project-Revision": components["parameters"]["ExpectedRevision"];
                /** @description Eine UUIDv7 pro Schreibabsicht. Bei unbekanntem Ergebnis exakt dieselbe Anfrage wiederholen. */
                "Operation-Id": components["parameters"]["OperationId"];
            };
            path: {
                treeId: components["parameters"]["TreeId"];
            };
            cookie?: never;
        };
        requestBody: {
            content: {
                "application/json": components["schemas"]["QuestionCreate"];
            };
        };
        responses: {
            /** @description Angelegt */
            201: {
                headers: {
                    "Project-Revision": components["headers"]["ProjectRevision"];
                    Location: components["headers"]["Location"];
                    [name: string]: unknown;
                };
                content: {
                    "application/json": components["schemas"]["WriteReceipt"];
                };
            };
            400: components["responses"]["Problem400"];
            401: components["responses"]["Problem401"];
            403: components["responses"]["Problem403"];
            404: components["responses"]["Problem404"];
            409: components["responses"]["Problem409"];
            412: components["responses"]["Problem412"];
            413: components["responses"]["Problem413"];
            415: components["responses"]["Problem415"];
            422: components["responses"]["Problem422"];
            428: components["responses"]["Problem428"];
            500: components["responses"]["Problem500"];
            503: components["responses"]["Problem503"];
        };
    };
    getQuestion: {
        parameters: {
            query?: never;
            header?: never;
            path: {
                treeId: components["parameters"]["TreeId"];
                questionId: components["parameters"]["QuestionId"];
            };
            cookie?: never;
        };
        requestBody?: never;
        responses: {
            /** @description Erfolgreich */
            200: {
                headers: {
                    "Project-Revision": components["headers"]["ProjectRevision"];
                    [name: string]: unknown;
                };
                content: {
                    "application/json": components["schemas"]["Question"];
                };
            };
            400: components["responses"]["Problem400"];
            401: components["responses"]["Problem401"];
            403: components["responses"]["Problem403"];
            404: components["responses"]["Problem404"];
            500: components["responses"]["Problem500"];
            503: components["responses"]["Problem503"];
        };
    };
    deleteQuestion: {
        parameters: {
            query?: never;
            header: {
                /** @description Gelesene Projekt-Revision als dezimale Ganzzahl. Fehlt sie, folgt 428. Sie gilt für den gesamten fachlichen Schreibvorgang. */
                "If-Project-Revision": components["parameters"]["ExpectedRevision"];
                /** @description Eine UUIDv7 pro Schreibabsicht. Bei unbekanntem Ergebnis exakt dieselbe Anfrage wiederholen. */
                "Operation-Id": components["parameters"]["OperationId"];
            };
            path: {
                treeId: components["parameters"]["TreeId"];
                questionId: components["parameters"]["QuestionId"];
            };
            cookie?: never;
        };
        requestBody?: never;
        responses: {
            /** @description Erfolgreich */
            200: {
                headers: {
                    "Project-Revision": components["headers"]["ProjectRevision"];
                    [name: string]: unknown;
                };
                content: {
                    "application/json": components["schemas"]["WriteReceipt"];
                };
            };
            400: components["responses"]["Problem400"];
            401: components["responses"]["Problem401"];
            403: components["responses"]["Problem403"];
            404: components["responses"]["Problem404"];
            409: components["responses"]["Problem409"];
            412: components["responses"]["Problem412"];
            428: components["responses"]["Problem428"];
            500: components["responses"]["Problem500"];
            503: components["responses"]["Problem503"];
        };
    };
    listAssertions: {
        parameters: {
            query?: {
                /** @description Seitengröße. Der Server liest intern einen zusätzlichen Treffer. */
                limit?: components["parameters"]["Limit"];
                /** @description Opaker Fortsetzungsschlüssel desselben Abfragestands. */
                cursor?: components["parameters"]["Cursor"];
                includeWithdrawn?: boolean;
            };
            header?: never;
            path: {
                treeId: components["parameters"]["TreeId"];
                questionId: components["parameters"]["QuestionId"];
            };
            cookie?: never;
        };
        requestBody?: never;
        responses: {
            /** @description Erfolgreich */
            200: {
                headers: {
                    "Project-Revision": components["headers"]["ProjectRevision"];
                    [name: string]: unknown;
                };
                content: {
                    "application/json": components["schemas"]["AssertionPage"];
                };
            };
            400: components["responses"]["Problem400"];
            401: components["responses"]["Problem401"];
            403: components["responses"]["Problem403"];
            404: components["responses"]["Problem404"];
            409: components["responses"]["Problem409"];
            500: components["responses"]["Problem500"];
            503: components["responses"]["Problem503"];
        };
    };
    createAssertion: {
        parameters: {
            query?: never;
            header: {
                /** @description Gelesene Projekt-Revision als dezimale Ganzzahl. Fehlt sie, folgt 428. Sie gilt für den gesamten fachlichen Schreibvorgang. */
                "If-Project-Revision": components["parameters"]["ExpectedRevision"];
                /** @description Eine UUIDv7 pro Schreibabsicht. Bei unbekanntem Ergebnis exakt dieselbe Anfrage wiederholen. */
                "Operation-Id": components["parameters"]["OperationId"];
            };
            path: {
                treeId: components["parameters"]["TreeId"];
                questionId: components["parameters"]["QuestionId"];
            };
            cookie?: never;
        };
        requestBody: {
            content: {
                "application/json": components["schemas"]["AssertionCreate"];
            };
        };
        responses: {
            /** @description Angelegt */
            201: {
                headers: {
                    "Project-Revision": components["headers"]["ProjectRevision"];
                    Location: components["headers"]["Location"];
                    [name: string]: unknown;
                };
                content: {
                    "application/json": components["schemas"]["WriteReceipt"];
                };
            };
            400: components["responses"]["Problem400"];
            401: components["responses"]["Problem401"];
            403: components["responses"]["Problem403"];
            404: components["responses"]["Problem404"];
            409: components["responses"]["Problem409"];
            412: components["responses"]["Problem412"];
            413: components["responses"]["Problem413"];
            415: components["responses"]["Problem415"];
            422: components["responses"]["Problem422"];
            428: components["responses"]["Problem428"];
            500: components["responses"]["Problem500"];
            503: components["responses"]["Problem503"];
        };
    };
    getAssertion: {
        parameters: {
            query?: never;
            header?: never;
            path: {
                treeId: components["parameters"]["TreeId"];
                assertionId: components["parameters"]["AssertionId"];
            };
            cookie?: never;
        };
        requestBody?: never;
        responses: {
            /** @description Erfolgreich */
            200: {
                headers: {
                    "Project-Revision": components["headers"]["ProjectRevision"];
                    [name: string]: unknown;
                };
                content: {
                    "application/json": components["schemas"]["Assertion"];
                };
            };
            400: components["responses"]["Problem400"];
            401: components["responses"]["Problem401"];
            403: components["responses"]["Problem403"];
            404: components["responses"]["Problem404"];
            500: components["responses"]["Problem500"];
            503: components["responses"]["Problem503"];
        };
    };
    updateAssertion: {
        parameters: {
            query?: never;
            header: {
                /** @description Gelesene Projekt-Revision als dezimale Ganzzahl. Fehlt sie, folgt 428. Sie gilt für den gesamten fachlichen Schreibvorgang. */
                "If-Project-Revision": components["parameters"]["ExpectedRevision"];
                /** @description Eine UUIDv7 pro Schreibabsicht. Bei unbekanntem Ergebnis exakt dieselbe Anfrage wiederholen. */
                "Operation-Id": components["parameters"]["OperationId"];
            };
            path: {
                treeId: components["parameters"]["TreeId"];
                assertionId: components["parameters"]["AssertionId"];
            };
            cookie?: never;
        };
        requestBody: {
            content: {
                "application/json": components["schemas"]["AssertionEdit"];
            };
        };
        responses: {
            /** @description Erfolgreich */
            200: {
                headers: {
                    "Project-Revision": components["headers"]["ProjectRevision"];
                    [name: string]: unknown;
                };
                content: {
                    "application/json": components["schemas"]["WriteReceipt"];
                };
            };
            400: components["responses"]["Problem400"];
            401: components["responses"]["Problem401"];
            403: components["responses"]["Problem403"];
            404: components["responses"]["Problem404"];
            409: components["responses"]["Problem409"];
            412: components["responses"]["Problem412"];
            413: components["responses"]["Problem413"];
            415: components["responses"]["Problem415"];
            422: components["responses"]["Problem422"];
            428: components["responses"]["Problem428"];
            500: components["responses"]["Problem500"];
            503: components["responses"]["Problem503"];
        };
    };
    deleteAssertion: {
        parameters: {
            query?: never;
            header: {
                /** @description Gelesene Projekt-Revision als dezimale Ganzzahl. Fehlt sie, folgt 428. Sie gilt für den gesamten fachlichen Schreibvorgang. */
                "If-Project-Revision": components["parameters"]["ExpectedRevision"];
                /** @description Eine UUIDv7 pro Schreibabsicht. Bei unbekanntem Ergebnis exakt dieselbe Anfrage wiederholen. */
                "Operation-Id": components["parameters"]["OperationId"];
            };
            path: {
                treeId: components["parameters"]["TreeId"];
                assertionId: components["parameters"]["AssertionId"];
            };
            cookie?: never;
        };
        requestBody?: never;
        responses: {
            /** @description Erfolgreich */
            200: {
                headers: {
                    "Project-Revision": components["headers"]["ProjectRevision"];
                    [name: string]: unknown;
                };
                content: {
                    "application/json": components["schemas"]["WriteReceipt"];
                };
            };
            400: components["responses"]["Problem400"];
            401: components["responses"]["Problem401"];
            403: components["responses"]["Problem403"];
            404: components["responses"]["Problem404"];
            409: components["responses"]["Problem409"];
            412: components["responses"]["Problem412"];
            428: components["responses"]["Problem428"];
            500: components["responses"]["Problem500"];
            503: components["responses"]["Problem503"];
        };
    };
    changePreferences: {
        parameters: {
            query?: never;
            header: {
                /** @description Gelesene Projekt-Revision als dezimale Ganzzahl. Fehlt sie, folgt 428. Sie gilt für den gesamten fachlichen Schreibvorgang. */
                "If-Project-Revision": components["parameters"]["ExpectedRevision"];
                /** @description Eine UUIDv7 pro Schreibabsicht. Bei unbekanntem Ergebnis exakt dieselbe Anfrage wiederholen. */
                "Operation-Id": components["parameters"]["OperationId"];
            };
            path: {
                treeId: components["parameters"]["TreeId"];
            };
            cookie?: never;
        };
        requestBody: {
            content: {
                "application/json": components["schemas"]["PreferenceChange"];
            };
        };
        responses: {
            /** @description Erfolgreich */
            200: {
                headers: {
                    "Project-Revision": components["headers"]["ProjectRevision"];
                    [name: string]: unknown;
                };
                content: {
                    "application/json": components["schemas"]["WriteReceipt"];
                };
            };
            400: components["responses"]["Problem400"];
            401: components["responses"]["Problem401"];
            403: components["responses"]["Problem403"];
            404: components["responses"]["Problem404"];
            409: components["responses"]["Problem409"];
            412: components["responses"]["Problem412"];
            413: components["responses"]["Problem413"];
            415: components["responses"]["Problem415"];
            422: components["responses"]["Problem422"];
            428: components["responses"]["Problem428"];
            500: components["responses"]["Problem500"];
            503: components["responses"]["Problem503"];
        };
    };
    getGraph: {
        parameters: {
            query: {
                focus: components["schemas"]["UuidV7"];
                direction?: "family" | "ancestors" | "descendants";
                depth?: number;
                maxNodes?: number;
                includePartners?: boolean;
            };
            header?: never;
            path: {
                treeId: components["parameters"]["TreeId"];
            };
            cookie?: never;
        };
        requestBody?: never;
        responses: {
            /** @description Erfolgreich */
            200: {
                headers: {
                    "Project-Revision": components["headers"]["ProjectRevision"];
                    [name: string]: unknown;
                };
                content: {
                    "application/json": components["schemas"]["Graph"];
                };
            };
            400: components["responses"]["Problem400"];
            401: components["responses"]["Problem401"];
            403: components["responses"]["Problem403"];
            404: components["responses"]["Problem404"];
            422: components["responses"]["Problem422"];
            500: components["responses"]["Problem500"];
            503: components["responses"]["Problem503"];
        };
    };
    listEvents: {
        parameters: {
            query?: {
                /** @description Seitengröße. Der Server liest intern einen zusätzlichen Treffer. */
                limit?: components["parameters"]["Limit"];
                /** @description Opaker Fortsetzungsschlüssel desselben Abfragestands. */
                cursor?: components["parameters"]["Cursor"];
                kind?: components["schemas"]["EventKind"];
                subjectKind?: "person" | "family" | "episode";
                subjectId?: components["schemas"]["UuidV7"];
                includeDenied?: boolean;
            };
            header?: never;
            path: {
                treeId: components["parameters"]["TreeId"];
            };
            cookie?: never;
        };
        requestBody?: never;
        responses: {
            /** @description Erfolgreich */
            200: {
                headers: {
                    "Project-Revision": components["headers"]["ProjectRevision"];
                    [name: string]: unknown;
                };
                content: {
                    "application/json": components["schemas"]["EventPage"];
                };
            };
            400: components["responses"]["Problem400"];
            401: components["responses"]["Problem401"];
            403: components["responses"]["Problem403"];
            404: components["responses"]["Problem404"];
            409: components["responses"]["Problem409"];
            500: components["responses"]["Problem500"];
            503: components["responses"]["Problem503"];
        };
    };
    createEvent: {
        parameters: {
            query?: never;
            header: {
                /** @description Gelesene Projekt-Revision als dezimale Ganzzahl. Fehlt sie, folgt 428. Sie gilt für den gesamten fachlichen Schreibvorgang. */
                "If-Project-Revision": components["parameters"]["ExpectedRevision"];
                /** @description Eine UUIDv7 pro Schreibabsicht. Bei unbekanntem Ergebnis exakt dieselbe Anfrage wiederholen. */
                "Operation-Id": components["parameters"]["OperationId"];
            };
            path: {
                treeId: components["parameters"]["TreeId"];
            };
            cookie?: never;
        };
        requestBody: {
            content: {
                "application/json": components["schemas"]["EventCreate"];
            };
        };
        responses: {
            /** @description Angelegt */
            201: {
                headers: {
                    "Project-Revision": components["headers"]["ProjectRevision"];
                    Location: components["headers"]["Location"];
                    [name: string]: unknown;
                };
                content: {
                    "application/json": components["schemas"]["WriteReceipt"];
                };
            };
            400: components["responses"]["Problem400"];
            401: components["responses"]["Problem401"];
            403: components["responses"]["Problem403"];
            404: components["responses"]["Problem404"];
            409: components["responses"]["Problem409"];
            412: components["responses"]["Problem412"];
            413: components["responses"]["Problem413"];
            415: components["responses"]["Problem415"];
            422: components["responses"]["Problem422"];
            428: components["responses"]["Problem428"];
            500: components["responses"]["Problem500"];
            503: components["responses"]["Problem503"];
        };
    };
    getEvent: {
        parameters: {
            query?: never;
            header?: never;
            path: {
                treeId: components["parameters"]["TreeId"];
                eventId: components["parameters"]["EventId"];
            };
            cookie?: never;
        };
        requestBody?: never;
        responses: {
            /** @description Erfolgreich */
            200: {
                headers: {
                    "Project-Revision": components["headers"]["ProjectRevision"];
                    [name: string]: unknown;
                };
                content: {
                    "application/json": components["schemas"]["EventDetail"];
                };
            };
            400: components["responses"]["Problem400"];
            401: components["responses"]["Problem401"];
            403: components["responses"]["Problem403"];
            404: components["responses"]["Problem404"];
            500: components["responses"]["Problem500"];
            503: components["responses"]["Problem503"];
        };
    };
    updateEvent: {
        parameters: {
            query?: never;
            header: {
                /** @description Gelesene Projekt-Revision als dezimale Ganzzahl. Fehlt sie, folgt 428. Sie gilt für den gesamten fachlichen Schreibvorgang. */
                "If-Project-Revision": components["parameters"]["ExpectedRevision"];
                /** @description Eine UUIDv7 pro Schreibabsicht. Bei unbekanntem Ergebnis exakt dieselbe Anfrage wiederholen. */
                "Operation-Id": components["parameters"]["OperationId"];
            };
            path: {
                treeId: components["parameters"]["TreeId"];
                eventId: components["parameters"]["EventId"];
            };
            cookie?: never;
        };
        requestBody: {
            content: {
                "application/json": components["schemas"]["EventEdit"];
            };
        };
        responses: {
            /** @description Erfolgreich */
            200: {
                headers: {
                    "Project-Revision": components["headers"]["ProjectRevision"];
                    [name: string]: unknown;
                };
                content: {
                    "application/json": components["schemas"]["WriteReceipt"];
                };
            };
            400: components["responses"]["Problem400"];
            401: components["responses"]["Problem401"];
            403: components["responses"]["Problem403"];
            404: components["responses"]["Problem404"];
            409: components["responses"]["Problem409"];
            412: components["responses"]["Problem412"];
            413: components["responses"]["Problem413"];
            415: components["responses"]["Problem415"];
            422: components["responses"]["Problem422"];
            428: components["responses"]["Problem428"];
            500: components["responses"]["Problem500"];
            503: components["responses"]["Problem503"];
        };
    };
    deleteEvent: {
        parameters: {
            query?: never;
            header: {
                /** @description Gelesene Projekt-Revision als dezimale Ganzzahl. Fehlt sie, folgt 428. Sie gilt für den gesamten fachlichen Schreibvorgang. */
                "If-Project-Revision": components["parameters"]["ExpectedRevision"];
                /** @description Eine UUIDv7 pro Schreibabsicht. Bei unbekanntem Ergebnis exakt dieselbe Anfrage wiederholen. */
                "Operation-Id": components["parameters"]["OperationId"];
            };
            path: {
                treeId: components["parameters"]["TreeId"];
                eventId: components["parameters"]["EventId"];
            };
            cookie?: never;
        };
        requestBody?: never;
        responses: {
            /** @description Erfolgreich */
            200: {
                headers: {
                    "Project-Revision": components["headers"]["ProjectRevision"];
                    [name: string]: unknown;
                };
                content: {
                    "application/json": components["schemas"]["WriteReceipt"];
                };
            };
            400: components["responses"]["Problem400"];
            401: components["responses"]["Problem401"];
            403: components["responses"]["Problem403"];
            404: components["responses"]["Problem404"];
            409: components["responses"]["Problem409"];
            412: components["responses"]["Problem412"];
            428: components["responses"]["Problem428"];
            500: components["responses"]["Problem500"];
            503: components["responses"]["Problem503"];
        };
    };
    listReportGroups: {
        parameters: {
            query?: {
                /** @description Seitengröße. Der Server liest intern einen zusätzlichen Treffer. */
                limit?: components["parameters"]["Limit"];
                /** @description Opaker Fortsetzungsschlüssel desselben Abfragestands. */
                cursor?: components["parameters"]["Cursor"];
            };
            header?: never;
            path: {
                treeId: components["parameters"]["TreeId"];
                eventId: components["parameters"]["EventId"];
            };
            cookie?: never;
        };
        requestBody?: never;
        responses: {
            /** @description Erfolgreich */
            200: {
                headers: {
                    "Project-Revision": components["headers"]["ProjectRevision"];
                    [name: string]: unknown;
                };
                content: {
                    "application/json": components["schemas"]["ReportGroupPage"];
                };
            };
            400: components["responses"]["Problem400"];
            401: components["responses"]["Problem401"];
            403: components["responses"]["Problem403"];
            404: components["responses"]["Problem404"];
            409: components["responses"]["Problem409"];
            500: components["responses"]["Problem500"];
            503: components["responses"]["Problem503"];
        };
    };
    createReportGroup: {
        parameters: {
            query?: never;
            header: {
                /** @description Gelesene Projekt-Revision als dezimale Ganzzahl. Fehlt sie, folgt 428. Sie gilt für den gesamten fachlichen Schreibvorgang. */
                "If-Project-Revision": components["parameters"]["ExpectedRevision"];
                /** @description Eine UUIDv7 pro Schreibabsicht. Bei unbekanntem Ergebnis exakt dieselbe Anfrage wiederholen. */
                "Operation-Id": components["parameters"]["OperationId"];
            };
            path: {
                treeId: components["parameters"]["TreeId"];
                eventId: components["parameters"]["EventId"];
            };
            cookie?: never;
        };
        requestBody: {
            content: {
                "application/json": components["schemas"]["ReportGroupInput"];
            };
        };
        responses: {
            /** @description Angelegt */
            201: {
                headers: {
                    "Project-Revision": components["headers"]["ProjectRevision"];
                    Location: components["headers"]["Location"];
                    [name: string]: unknown;
                };
                content: {
                    "application/json": components["schemas"]["WriteReceipt"];
                };
            };
            400: components["responses"]["Problem400"];
            401: components["responses"]["Problem401"];
            403: components["responses"]["Problem403"];
            404: components["responses"]["Problem404"];
            409: components["responses"]["Problem409"];
            412: components["responses"]["Problem412"];
            413: components["responses"]["Problem413"];
            415: components["responses"]["Problem415"];
            422: components["responses"]["Problem422"];
            428: components["responses"]["Problem428"];
            500: components["responses"]["Problem500"];
            503: components["responses"]["Problem503"];
        };
    };
    getReportGroup: {
        parameters: {
            query?: never;
            header?: never;
            path: {
                treeId: components["parameters"]["TreeId"];
                eventId: components["parameters"]["EventId"];
                reportId: components["parameters"]["ReportId"];
            };
            cookie?: never;
        };
        requestBody?: never;
        responses: {
            /** @description Erfolgreich */
            200: {
                headers: {
                    "Project-Revision": components["headers"]["ProjectRevision"];
                    [name: string]: unknown;
                };
                content: {
                    "application/json": components["schemas"]["ReportGroup"];
                };
            };
            400: components["responses"]["Problem400"];
            401: components["responses"]["Problem401"];
            403: components["responses"]["Problem403"];
            404: components["responses"]["Problem404"];
            500: components["responses"]["Problem500"];
            503: components["responses"]["Problem503"];
        };
    };
    updateReportGroup: {
        parameters: {
            query?: never;
            header: {
                /** @description Gelesene Projekt-Revision als dezimale Ganzzahl. Fehlt sie, folgt 428. Sie gilt für den gesamten fachlichen Schreibvorgang. */
                "If-Project-Revision": components["parameters"]["ExpectedRevision"];
                /** @description Eine UUIDv7 pro Schreibabsicht. Bei unbekanntem Ergebnis exakt dieselbe Anfrage wiederholen. */
                "Operation-Id": components["parameters"]["OperationId"];
            };
            path: {
                treeId: components["parameters"]["TreeId"];
                eventId: components["parameters"]["EventId"];
                reportId: components["parameters"]["ReportId"];
            };
            cookie?: never;
        };
        requestBody: {
            content: {
                "application/json": components["schemas"]["ReportGroupInput"];
            };
        };
        responses: {
            /** @description Erfolgreich */
            200: {
                headers: {
                    "Project-Revision": components["headers"]["ProjectRevision"];
                    [name: string]: unknown;
                };
                content: {
                    "application/json": components["schemas"]["WriteReceipt"];
                };
            };
            400: components["responses"]["Problem400"];
            401: components["responses"]["Problem401"];
            403: components["responses"]["Problem403"];
            404: components["responses"]["Problem404"];
            409: components["responses"]["Problem409"];
            412: components["responses"]["Problem412"];
            413: components["responses"]["Problem413"];
            415: components["responses"]["Problem415"];
            422: components["responses"]["Problem422"];
            428: components["responses"]["Problem428"];
            500: components["responses"]["Problem500"];
            503: components["responses"]["Problem503"];
        };
    };
    deleteReportGroup: {
        parameters: {
            query?: never;
            header: {
                /** @description Gelesene Projekt-Revision als dezimale Ganzzahl. Fehlt sie, folgt 428. Sie gilt für den gesamten fachlichen Schreibvorgang. */
                "If-Project-Revision": components["parameters"]["ExpectedRevision"];
                /** @description Eine UUIDv7 pro Schreibabsicht. Bei unbekanntem Ergebnis exakt dieselbe Anfrage wiederholen. */
                "Operation-Id": components["parameters"]["OperationId"];
            };
            path: {
                treeId: components["parameters"]["TreeId"];
                eventId: components["parameters"]["EventId"];
                reportId: components["parameters"]["ReportId"];
            };
            cookie?: never;
        };
        requestBody?: never;
        responses: {
            /** @description Erfolgreich */
            200: {
                headers: {
                    "Project-Revision": components["headers"]["ProjectRevision"];
                    [name: string]: unknown;
                };
                content: {
                    "application/json": components["schemas"]["WriteReceipt"];
                };
            };
            400: components["responses"]["Problem400"];
            401: components["responses"]["Problem401"];
            403: components["responses"]["Problem403"];
            404: components["responses"]["Problem404"];
            409: components["responses"]["Problem409"];
            412: components["responses"]["Problem412"];
            428: components["responses"]["Problem428"];
            500: components["responses"]["Problem500"];
            503: components["responses"]["Problem503"];
        };
    };
    listPlaces: {
        parameters: {
            query?: {
                /** @description Seitengröße. Der Server liest intern einen zusätzlichen Treffer. */
                limit?: components["parameters"]["Limit"];
                /** @description Opaker Fortsetzungsschlüssel desselben Abfragestands. */
                cursor?: components["parameters"]["Cursor"];
                /** @description Normalisierter Präfix. Ohne q normaler Listenmodus. */
                q?: components["parameters"]["SearchPrefix"];
            };
            header?: never;
            path: {
                treeId: components["parameters"]["TreeId"];
            };
            cookie?: never;
        };
        requestBody?: never;
        responses: {
            /** @description Erfolgreich */
            200: {
                headers: {
                    "Project-Revision": components["headers"]["ProjectRevision"];
                    [name: string]: unknown;
                };
                content: {
                    "application/json": components["schemas"]["PlacePage"];
                };
            };
            400: components["responses"]["Problem400"];
            401: components["responses"]["Problem401"];
            403: components["responses"]["Problem403"];
            404: components["responses"]["Problem404"];
            409: components["responses"]["Problem409"];
            422: components["responses"]["Problem422"];
            500: components["responses"]["Problem500"];
            503: components["responses"]["Problem503"];
        };
    };
    createPlace: {
        parameters: {
            query?: never;
            header: {
                /** @description Gelesene Projekt-Revision als dezimale Ganzzahl. Fehlt sie, folgt 428. Sie gilt für den gesamten fachlichen Schreibvorgang. */
                "If-Project-Revision": components["parameters"]["ExpectedRevision"];
                /** @description Eine UUIDv7 pro Schreibabsicht. Bei unbekanntem Ergebnis exakt dieselbe Anfrage wiederholen. */
                "Operation-Id": components["parameters"]["OperationId"];
            };
            path: {
                treeId: components["parameters"]["TreeId"];
            };
            cookie?: never;
        };
        requestBody: {
            content: {
                "application/json": components["schemas"]["PlaceCreate"];
            };
        };
        responses: {
            /** @description Angelegt */
            201: {
                headers: {
                    "Project-Revision": components["headers"]["ProjectRevision"];
                    Location: components["headers"]["Location"];
                    [name: string]: unknown;
                };
                content: {
                    "application/json": components["schemas"]["WriteReceipt"];
                };
            };
            400: components["responses"]["Problem400"];
            401: components["responses"]["Problem401"];
            403: components["responses"]["Problem403"];
            404: components["responses"]["Problem404"];
            409: components["responses"]["Problem409"];
            412: components["responses"]["Problem412"];
            413: components["responses"]["Problem413"];
            415: components["responses"]["Problem415"];
            422: components["responses"]["Problem422"];
            428: components["responses"]["Problem428"];
            500: components["responses"]["Problem500"];
            503: components["responses"]["Problem503"];
        };
    };
    getPlace: {
        parameters: {
            query?: never;
            header?: never;
            path: {
                treeId: components["parameters"]["TreeId"];
                placeId: components["parameters"]["PlaceId"];
            };
            cookie?: never;
        };
        requestBody?: never;
        responses: {
            /** @description Erfolgreich */
            200: {
                headers: {
                    "Project-Revision": components["headers"]["ProjectRevision"];
                    [name: string]: unknown;
                };
                content: {
                    "application/json": components["schemas"]["PlaceDetail"];
                };
            };
            400: components["responses"]["Problem400"];
            401: components["responses"]["Problem401"];
            403: components["responses"]["Problem403"];
            404: components["responses"]["Problem404"];
            500: components["responses"]["Problem500"];
            503: components["responses"]["Problem503"];
        };
    };
    updatePlace: {
        parameters: {
            query?: never;
            header: {
                /** @description Gelesene Projekt-Revision als dezimale Ganzzahl. Fehlt sie, folgt 428. Sie gilt für den gesamten fachlichen Schreibvorgang. */
                "If-Project-Revision": components["parameters"]["ExpectedRevision"];
                /** @description Eine UUIDv7 pro Schreibabsicht. Bei unbekanntem Ergebnis exakt dieselbe Anfrage wiederholen. */
                "Operation-Id": components["parameters"]["OperationId"];
            };
            path: {
                treeId: components["parameters"]["TreeId"];
                placeId: components["parameters"]["PlaceId"];
            };
            cookie?: never;
        };
        requestBody: {
            content: {
                "application/json": components["schemas"]["PlaceInput"];
            };
        };
        responses: {
            /** @description Erfolgreich */
            200: {
                headers: {
                    "Project-Revision": components["headers"]["ProjectRevision"];
                    [name: string]: unknown;
                };
                content: {
                    "application/json": components["schemas"]["WriteReceipt"];
                };
            };
            400: components["responses"]["Problem400"];
            401: components["responses"]["Problem401"];
            403: components["responses"]["Problem403"];
            404: components["responses"]["Problem404"];
            409: components["responses"]["Problem409"];
            412: components["responses"]["Problem412"];
            413: components["responses"]["Problem413"];
            415: components["responses"]["Problem415"];
            422: components["responses"]["Problem422"];
            428: components["responses"]["Problem428"];
            500: components["responses"]["Problem500"];
            503: components["responses"]["Problem503"];
        };
    };
    deletePlace: {
        parameters: {
            query?: never;
            header: {
                /** @description Gelesene Projekt-Revision als dezimale Ganzzahl. Fehlt sie, folgt 428. Sie gilt für den gesamten fachlichen Schreibvorgang. */
                "If-Project-Revision": components["parameters"]["ExpectedRevision"];
                /** @description Eine UUIDv7 pro Schreibabsicht. Bei unbekanntem Ergebnis exakt dieselbe Anfrage wiederholen. */
                "Operation-Id": components["parameters"]["OperationId"];
            };
            path: {
                treeId: components["parameters"]["TreeId"];
                placeId: components["parameters"]["PlaceId"];
            };
            cookie?: never;
        };
        requestBody?: never;
        responses: {
            /** @description Erfolgreich */
            200: {
                headers: {
                    "Project-Revision": components["headers"]["ProjectRevision"];
                    [name: string]: unknown;
                };
                content: {
                    "application/json": components["schemas"]["WriteReceipt"];
                };
            };
            400: components["responses"]["Problem400"];
            401: components["responses"]["Problem401"];
            403: components["responses"]["Problem403"];
            404: components["responses"]["Problem404"];
            409: components["responses"]["Problem409"];
            412: components["responses"]["Problem412"];
            428: components["responses"]["Problem428"];
            500: components["responses"]["Problem500"];
            503: components["responses"]["Problem503"];
        };
    };
    listPlaceNames: {
        parameters: {
            query?: {
                /** @description Seitengröße. Der Server liest intern einen zusätzlichen Treffer. */
                limit?: components["parameters"]["Limit"];
                /** @description Opaker Fortsetzungsschlüssel desselben Abfragestands. */
                cursor?: components["parameters"]["Cursor"];
            };
            header?: never;
            path: {
                treeId: components["parameters"]["TreeId"];
                placeId: components["parameters"]["PlaceId"];
            };
            cookie?: never;
        };
        requestBody?: never;
        responses: {
            /** @description Erfolgreich */
            200: {
                headers: {
                    "Project-Revision": components["headers"]["ProjectRevision"];
                    [name: string]: unknown;
                };
                content: {
                    "application/json": components["schemas"]["PlaceNamePage"];
                };
            };
            400: components["responses"]["Problem400"];
            401: components["responses"]["Problem401"];
            403: components["responses"]["Problem403"];
            404: components["responses"]["Problem404"];
            409: components["responses"]["Problem409"];
            500: components["responses"]["Problem500"];
            503: components["responses"]["Problem503"];
        };
    };
    createPlaceName: {
        parameters: {
            query?: never;
            header: {
                /** @description Gelesene Projekt-Revision als dezimale Ganzzahl. Fehlt sie, folgt 428. Sie gilt für den gesamten fachlichen Schreibvorgang. */
                "If-Project-Revision": components["parameters"]["ExpectedRevision"];
                /** @description Eine UUIDv7 pro Schreibabsicht. Bei unbekanntem Ergebnis exakt dieselbe Anfrage wiederholen. */
                "Operation-Id": components["parameters"]["OperationId"];
            };
            path: {
                treeId: components["parameters"]["TreeId"];
                placeId: components["parameters"]["PlaceId"];
            };
            cookie?: never;
        };
        requestBody: {
            content: {
                "application/json": components["schemas"]["PlaceNameInput"];
            };
        };
        responses: {
            /** @description Angelegt */
            201: {
                headers: {
                    "Project-Revision": components["headers"]["ProjectRevision"];
                    Location: components["headers"]["Location"];
                    [name: string]: unknown;
                };
                content: {
                    "application/json": components["schemas"]["WriteReceipt"];
                };
            };
            400: components["responses"]["Problem400"];
            401: components["responses"]["Problem401"];
            403: components["responses"]["Problem403"];
            404: components["responses"]["Problem404"];
            409: components["responses"]["Problem409"];
            412: components["responses"]["Problem412"];
            413: components["responses"]["Problem413"];
            415: components["responses"]["Problem415"];
            422: components["responses"]["Problem422"];
            428: components["responses"]["Problem428"];
            500: components["responses"]["Problem500"];
            503: components["responses"]["Problem503"];
        };
    };
    getPlaceName: {
        parameters: {
            query?: never;
            header?: never;
            path: {
                treeId: components["parameters"]["TreeId"];
                placeId: components["parameters"]["PlaceId"];
                placeNameId: components["parameters"]["PlaceNameId"];
            };
            cookie?: never;
        };
        requestBody?: never;
        responses: {
            /** @description Erfolgreich */
            200: {
                headers: {
                    "Project-Revision": components["headers"]["ProjectRevision"];
                    [name: string]: unknown;
                };
                content: {
                    "application/json": components["schemas"]["PlaceName"];
                };
            };
            400: components["responses"]["Problem400"];
            401: components["responses"]["Problem401"];
            403: components["responses"]["Problem403"];
            404: components["responses"]["Problem404"];
            500: components["responses"]["Problem500"];
            503: components["responses"]["Problem503"];
        };
    };
    updatePlaceName: {
        parameters: {
            query?: never;
            header: {
                /** @description Gelesene Projekt-Revision als dezimale Ganzzahl. Fehlt sie, folgt 428. Sie gilt für den gesamten fachlichen Schreibvorgang. */
                "If-Project-Revision": components["parameters"]["ExpectedRevision"];
                /** @description Eine UUIDv7 pro Schreibabsicht. Bei unbekanntem Ergebnis exakt dieselbe Anfrage wiederholen. */
                "Operation-Id": components["parameters"]["OperationId"];
            };
            path: {
                treeId: components["parameters"]["TreeId"];
                placeId: components["parameters"]["PlaceId"];
                placeNameId: components["parameters"]["PlaceNameId"];
            };
            cookie?: never;
        };
        requestBody: {
            content: {
                "application/json": components["schemas"]["PlaceNameInput"];
            };
        };
        responses: {
            /** @description Erfolgreich */
            200: {
                headers: {
                    "Project-Revision": components["headers"]["ProjectRevision"];
                    [name: string]: unknown;
                };
                content: {
                    "application/json": components["schemas"]["WriteReceipt"];
                };
            };
            400: components["responses"]["Problem400"];
            401: components["responses"]["Problem401"];
            403: components["responses"]["Problem403"];
            404: components["responses"]["Problem404"];
            409: components["responses"]["Problem409"];
            412: components["responses"]["Problem412"];
            413: components["responses"]["Problem413"];
            415: components["responses"]["Problem415"];
            422: components["responses"]["Problem422"];
            428: components["responses"]["Problem428"];
            500: components["responses"]["Problem500"];
            503: components["responses"]["Problem503"];
        };
    };
    deletePlaceName: {
        parameters: {
            query?: never;
            header: {
                /** @description Gelesene Projekt-Revision als dezimale Ganzzahl. Fehlt sie, folgt 428. Sie gilt für den gesamten fachlichen Schreibvorgang. */
                "If-Project-Revision": components["parameters"]["ExpectedRevision"];
                /** @description Eine UUIDv7 pro Schreibabsicht. Bei unbekanntem Ergebnis exakt dieselbe Anfrage wiederholen. */
                "Operation-Id": components["parameters"]["OperationId"];
            };
            path: {
                treeId: components["parameters"]["TreeId"];
                placeId: components["parameters"]["PlaceId"];
                placeNameId: components["parameters"]["PlaceNameId"];
            };
            cookie?: never;
        };
        requestBody?: never;
        responses: {
            /** @description Erfolgreich */
            200: {
                headers: {
                    "Project-Revision": components["headers"]["ProjectRevision"];
                    [name: string]: unknown;
                };
                content: {
                    "application/json": components["schemas"]["WriteReceipt"];
                };
            };
            400: components["responses"]["Problem400"];
            401: components["responses"]["Problem401"];
            403: components["responses"]["Problem403"];
            404: components["responses"]["Problem404"];
            409: components["responses"]["Problem409"];
            412: components["responses"]["Problem412"];
            428: components["responses"]["Problem428"];
            500: components["responses"]["Problem500"];
            503: components["responses"]["Problem503"];
        };
    };
    listPlaceHierarchies: {
        parameters: {
            query?: {
                /** @description Seitengröße. Der Server liest intern einen zusätzlichen Treffer. */
                limit?: components["parameters"]["Limit"];
                /** @description Opaker Fortsetzungsschlüssel desselben Abfragestands. */
                cursor?: components["parameters"]["Cursor"];
            };
            header?: never;
            path: {
                treeId: components["parameters"]["TreeId"];
                placeId: components["parameters"]["PlaceId"];
            };
            cookie?: never;
        };
        requestBody?: never;
        responses: {
            /** @description Erfolgreich */
            200: {
                headers: {
                    "Project-Revision": components["headers"]["ProjectRevision"];
                    [name: string]: unknown;
                };
                content: {
                    "application/json": components["schemas"]["PlaceHierarchyPage"];
                };
            };
            400: components["responses"]["Problem400"];
            401: components["responses"]["Problem401"];
            403: components["responses"]["Problem403"];
            404: components["responses"]["Problem404"];
            409: components["responses"]["Problem409"];
            500: components["responses"]["Problem500"];
            503: components["responses"]["Problem503"];
        };
    };
    createPlaceHierarchy: {
        parameters: {
            query?: never;
            header: {
                /** @description Gelesene Projekt-Revision als dezimale Ganzzahl. Fehlt sie, folgt 428. Sie gilt für den gesamten fachlichen Schreibvorgang. */
                "If-Project-Revision": components["parameters"]["ExpectedRevision"];
                /** @description Eine UUIDv7 pro Schreibabsicht. Bei unbekanntem Ergebnis exakt dieselbe Anfrage wiederholen. */
                "Operation-Id": components["parameters"]["OperationId"];
            };
            path: {
                treeId: components["parameters"]["TreeId"];
                placeId: components["parameters"]["PlaceId"];
            };
            cookie?: never;
        };
        requestBody: {
            content: {
                "application/json": components["schemas"]["PlaceHierarchyInput"];
            };
        };
        responses: {
            /** @description Angelegt */
            201: {
                headers: {
                    "Project-Revision": components["headers"]["ProjectRevision"];
                    Location: components["headers"]["Location"];
                    [name: string]: unknown;
                };
                content: {
                    "application/json": components["schemas"]["WriteReceipt"];
                };
            };
            400: components["responses"]["Problem400"];
            401: components["responses"]["Problem401"];
            403: components["responses"]["Problem403"];
            404: components["responses"]["Problem404"];
            409: components["responses"]["Problem409"];
            412: components["responses"]["Problem412"];
            413: components["responses"]["Problem413"];
            415: components["responses"]["Problem415"];
            422: components["responses"]["Problem422"];
            428: components["responses"]["Problem428"];
            500: components["responses"]["Problem500"];
            503: components["responses"]["Problem503"];
        };
    };
    getPlaceHierarchy: {
        parameters: {
            query?: never;
            header?: never;
            path: {
                treeId: components["parameters"]["TreeId"];
                placeId: components["parameters"]["PlaceId"];
                hierarchyId: components["parameters"]["HierarchyId"];
            };
            cookie?: never;
        };
        requestBody?: never;
        responses: {
            /** @description Erfolgreich */
            200: {
                headers: {
                    "Project-Revision": components["headers"]["ProjectRevision"];
                    [name: string]: unknown;
                };
                content: {
                    "application/json": components["schemas"]["PlaceHierarchy"];
                };
            };
            400: components["responses"]["Problem400"];
            401: components["responses"]["Problem401"];
            403: components["responses"]["Problem403"];
            404: components["responses"]["Problem404"];
            500: components["responses"]["Problem500"];
            503: components["responses"]["Problem503"];
        };
    };
    updatePlaceHierarchy: {
        parameters: {
            query?: never;
            header: {
                /** @description Gelesene Projekt-Revision als dezimale Ganzzahl. Fehlt sie, folgt 428. Sie gilt für den gesamten fachlichen Schreibvorgang. */
                "If-Project-Revision": components["parameters"]["ExpectedRevision"];
                /** @description Eine UUIDv7 pro Schreibabsicht. Bei unbekanntem Ergebnis exakt dieselbe Anfrage wiederholen. */
                "Operation-Id": components["parameters"]["OperationId"];
            };
            path: {
                treeId: components["parameters"]["TreeId"];
                placeId: components["parameters"]["PlaceId"];
                hierarchyId: components["parameters"]["HierarchyId"];
            };
            cookie?: never;
        };
        requestBody: {
            content: {
                "application/json": components["schemas"]["PlaceHierarchyInput"];
            };
        };
        responses: {
            /** @description Erfolgreich */
            200: {
                headers: {
                    "Project-Revision": components["headers"]["ProjectRevision"];
                    [name: string]: unknown;
                };
                content: {
                    "application/json": components["schemas"]["WriteReceipt"];
                };
            };
            400: components["responses"]["Problem400"];
            401: components["responses"]["Problem401"];
            403: components["responses"]["Problem403"];
            404: components["responses"]["Problem404"];
            409: components["responses"]["Problem409"];
            412: components["responses"]["Problem412"];
            413: components["responses"]["Problem413"];
            415: components["responses"]["Problem415"];
            422: components["responses"]["Problem422"];
            428: components["responses"]["Problem428"];
            500: components["responses"]["Problem500"];
            503: components["responses"]["Problem503"];
        };
    };
    deletePlaceHierarchy: {
        parameters: {
            query?: never;
            header: {
                /** @description Gelesene Projekt-Revision als dezimale Ganzzahl. Fehlt sie, folgt 428. Sie gilt für den gesamten fachlichen Schreibvorgang. */
                "If-Project-Revision": components["parameters"]["ExpectedRevision"];
                /** @description Eine UUIDv7 pro Schreibabsicht. Bei unbekanntem Ergebnis exakt dieselbe Anfrage wiederholen. */
                "Operation-Id": components["parameters"]["OperationId"];
            };
            path: {
                treeId: components["parameters"]["TreeId"];
                placeId: components["parameters"]["PlaceId"];
                hierarchyId: components["parameters"]["HierarchyId"];
            };
            cookie?: never;
        };
        requestBody?: never;
        responses: {
            /** @description Erfolgreich */
            200: {
                headers: {
                    "Project-Revision": components["headers"]["ProjectRevision"];
                    [name: string]: unknown;
                };
                content: {
                    "application/json": components["schemas"]["WriteReceipt"];
                };
            };
            400: components["responses"]["Problem400"];
            401: components["responses"]["Problem401"];
            403: components["responses"]["Problem403"];
            404: components["responses"]["Problem404"];
            409: components["responses"]["Problem409"];
            412: components["responses"]["Problem412"];
            428: components["responses"]["Problem428"];
            500: components["responses"]["Problem500"];
            503: components["responses"]["Problem503"];
        };
    };
    listHoldings: {
        parameters: {
            query?: {
                /** @description Seitengröße. Der Server liest intern einen zusätzlichen Treffer. */
                limit?: components["parameters"]["Limit"];
                /** @description Opaker Fortsetzungsschlüssel desselben Abfragestands. */
                cursor?: components["parameters"]["Cursor"];
            };
            header?: never;
            path: {
                treeId: components["parameters"]["TreeId"];
                sourceId: components["parameters"]["SourceId"];
            };
            cookie?: never;
        };
        requestBody?: never;
        responses: {
            /** @description Erfolgreich */
            200: {
                headers: {
                    "Project-Revision": components["headers"]["ProjectRevision"];
                    [name: string]: unknown;
                };
                content: {
                    "application/json": components["schemas"]["HoldingPage"];
                };
            };
            400: components["responses"]["Problem400"];
            401: components["responses"]["Problem401"];
            403: components["responses"]["Problem403"];
            404: components["responses"]["Problem404"];
            409: components["responses"]["Problem409"];
            500: components["responses"]["Problem500"];
            503: components["responses"]["Problem503"];
        };
    };
    createHolding: {
        parameters: {
            query?: never;
            header: {
                /** @description Gelesene Projekt-Revision als dezimale Ganzzahl. Fehlt sie, folgt 428. Sie gilt für den gesamten fachlichen Schreibvorgang. */
                "If-Project-Revision": components["parameters"]["ExpectedRevision"];
                /** @description Eine UUIDv7 pro Schreibabsicht. Bei unbekanntem Ergebnis exakt dieselbe Anfrage wiederholen. */
                "Operation-Id": components["parameters"]["OperationId"];
            };
            path: {
                treeId: components["parameters"]["TreeId"];
                sourceId: components["parameters"]["SourceId"];
            };
            cookie?: never;
        };
        requestBody: {
            content: {
                "application/json": components["schemas"]["HoldingInput"];
            };
        };
        responses: {
            /** @description Angelegt */
            201: {
                headers: {
                    "Project-Revision": components["headers"]["ProjectRevision"];
                    Location: components["headers"]["Location"];
                    [name: string]: unknown;
                };
                content: {
                    "application/json": components["schemas"]["WriteReceipt"];
                };
            };
            400: components["responses"]["Problem400"];
            401: components["responses"]["Problem401"];
            403: components["responses"]["Problem403"];
            404: components["responses"]["Problem404"];
            409: components["responses"]["Problem409"];
            412: components["responses"]["Problem412"];
            413: components["responses"]["Problem413"];
            415: components["responses"]["Problem415"];
            422: components["responses"]["Problem422"];
            428: components["responses"]["Problem428"];
            500: components["responses"]["Problem500"];
            503: components["responses"]["Problem503"];
        };
    };
    getHolding: {
        parameters: {
            query?: never;
            header?: never;
            path: {
                treeId: components["parameters"]["TreeId"];
                sourceId: components["parameters"]["SourceId"];
                holdingId: components["parameters"]["HoldingId"];
            };
            cookie?: never;
        };
        requestBody?: never;
        responses: {
            /** @description Erfolgreich */
            200: {
                headers: {
                    "Project-Revision": components["headers"]["ProjectRevision"];
                    [name: string]: unknown;
                };
                content: {
                    "application/json": components["schemas"]["Holding"];
                };
            };
            400: components["responses"]["Problem400"];
            401: components["responses"]["Problem401"];
            403: components["responses"]["Problem403"];
            404: components["responses"]["Problem404"];
            500: components["responses"]["Problem500"];
            503: components["responses"]["Problem503"];
        };
    };
    updateHolding: {
        parameters: {
            query?: never;
            header: {
                /** @description Gelesene Projekt-Revision als dezimale Ganzzahl. Fehlt sie, folgt 428. Sie gilt für den gesamten fachlichen Schreibvorgang. */
                "If-Project-Revision": components["parameters"]["ExpectedRevision"];
                /** @description Eine UUIDv7 pro Schreibabsicht. Bei unbekanntem Ergebnis exakt dieselbe Anfrage wiederholen. */
                "Operation-Id": components["parameters"]["OperationId"];
            };
            path: {
                treeId: components["parameters"]["TreeId"];
                sourceId: components["parameters"]["SourceId"];
                holdingId: components["parameters"]["HoldingId"];
            };
            cookie?: never;
        };
        requestBody: {
            content: {
                "application/json": components["schemas"]["HoldingInput"];
            };
        };
        responses: {
            /** @description Erfolgreich */
            200: {
                headers: {
                    "Project-Revision": components["headers"]["ProjectRevision"];
                    [name: string]: unknown;
                };
                content: {
                    "application/json": components["schemas"]["WriteReceipt"];
                };
            };
            400: components["responses"]["Problem400"];
            401: components["responses"]["Problem401"];
            403: components["responses"]["Problem403"];
            404: components["responses"]["Problem404"];
            409: components["responses"]["Problem409"];
            412: components["responses"]["Problem412"];
            413: components["responses"]["Problem413"];
            415: components["responses"]["Problem415"];
            422: components["responses"]["Problem422"];
            428: components["responses"]["Problem428"];
            500: components["responses"]["Problem500"];
            503: components["responses"]["Problem503"];
        };
    };
    deleteHolding: {
        parameters: {
            query?: never;
            header: {
                /** @description Gelesene Projekt-Revision als dezimale Ganzzahl. Fehlt sie, folgt 428. Sie gilt für den gesamten fachlichen Schreibvorgang. */
                "If-Project-Revision": components["parameters"]["ExpectedRevision"];
                /** @description Eine UUIDv7 pro Schreibabsicht. Bei unbekanntem Ergebnis exakt dieselbe Anfrage wiederholen. */
                "Operation-Id": components["parameters"]["OperationId"];
            };
            path: {
                treeId: components["parameters"]["TreeId"];
                sourceId: components["parameters"]["SourceId"];
                holdingId: components["parameters"]["HoldingId"];
            };
            cookie?: never;
        };
        requestBody?: never;
        responses: {
            /** @description Erfolgreich */
            200: {
                headers: {
                    "Project-Revision": components["headers"]["ProjectRevision"];
                    [name: string]: unknown;
                };
                content: {
                    "application/json": components["schemas"]["WriteReceipt"];
                };
            };
            400: components["responses"]["Problem400"];
            401: components["responses"]["Problem401"];
            403: components["responses"]["Problem403"];
            404: components["responses"]["Problem404"];
            409: components["responses"]["Problem409"];
            412: components["responses"]["Problem412"];
            428: components["responses"]["Problem428"];
            500: components["responses"]["Problem500"];
            503: components["responses"]["Problem503"];
        };
    };
    listTranscriptions: {
        parameters: {
            query?: {
                /** @description Seitengröße. Der Server liest intern einen zusätzlichen Treffer. */
                limit?: components["parameters"]["Limit"];
                /** @description Opaker Fortsetzungsschlüssel desselben Abfragestands. */
                cursor?: components["parameters"]["Cursor"];
            };
            header?: never;
            path: {
                treeId: components["parameters"]["TreeId"];
                citationId: components["parameters"]["CitationId"];
            };
            cookie?: never;
        };
        requestBody?: never;
        responses: {
            /** @description Erfolgreich */
            200: {
                headers: {
                    "Project-Revision": components["headers"]["ProjectRevision"];
                    [name: string]: unknown;
                };
                content: {
                    "application/json": components["schemas"]["TranscriptionPage"];
                };
            };
            400: components["responses"]["Problem400"];
            401: components["responses"]["Problem401"];
            403: components["responses"]["Problem403"];
            404: components["responses"]["Problem404"];
            409: components["responses"]["Problem409"];
            500: components["responses"]["Problem500"];
            503: components["responses"]["Problem503"];
        };
    };
    createTranscription: {
        parameters: {
            query?: never;
            header: {
                /** @description Gelesene Projekt-Revision als dezimale Ganzzahl. Fehlt sie, folgt 428. Sie gilt für den gesamten fachlichen Schreibvorgang. */
                "If-Project-Revision": components["parameters"]["ExpectedRevision"];
                /** @description Eine UUIDv7 pro Schreibabsicht. Bei unbekanntem Ergebnis exakt dieselbe Anfrage wiederholen. */
                "Operation-Id": components["parameters"]["OperationId"];
            };
            path: {
                treeId: components["parameters"]["TreeId"];
                citationId: components["parameters"]["CitationId"];
            };
            cookie?: never;
        };
        requestBody: {
            content: {
                "application/json": components["schemas"]["TranscriptionInput"];
            };
        };
        responses: {
            /** @description Angelegt */
            201: {
                headers: {
                    "Project-Revision": components["headers"]["ProjectRevision"];
                    Location: components["headers"]["Location"];
                    [name: string]: unknown;
                };
                content: {
                    "application/json": components["schemas"]["WriteReceipt"];
                };
            };
            400: components["responses"]["Problem400"];
            401: components["responses"]["Problem401"];
            403: components["responses"]["Problem403"];
            404: components["responses"]["Problem404"];
            409: components["responses"]["Problem409"];
            412: components["responses"]["Problem412"];
            413: components["responses"]["Problem413"];
            415: components["responses"]["Problem415"];
            422: components["responses"]["Problem422"];
            428: components["responses"]["Problem428"];
            500: components["responses"]["Problem500"];
            503: components["responses"]["Problem503"];
        };
    };
    getTranscription: {
        parameters: {
            query?: never;
            header?: never;
            path: {
                treeId: components["parameters"]["TreeId"];
                citationId: components["parameters"]["CitationId"];
                transcriptionId: components["parameters"]["TranscriptionId"];
            };
            cookie?: never;
        };
        requestBody?: never;
        responses: {
            /** @description Erfolgreich */
            200: {
                headers: {
                    "Project-Revision": components["headers"]["ProjectRevision"];
                    [name: string]: unknown;
                };
                content: {
                    "application/json": components["schemas"]["Transcription"];
                };
            };
            400: components["responses"]["Problem400"];
            401: components["responses"]["Problem401"];
            403: components["responses"]["Problem403"];
            404: components["responses"]["Problem404"];
            500: components["responses"]["Problem500"];
            503: components["responses"]["Problem503"];
        };
    };
    updateTranscription: {
        parameters: {
            query?: never;
            header: {
                /** @description Gelesene Projekt-Revision als dezimale Ganzzahl. Fehlt sie, folgt 428. Sie gilt für den gesamten fachlichen Schreibvorgang. */
                "If-Project-Revision": components["parameters"]["ExpectedRevision"];
                /** @description Eine UUIDv7 pro Schreibabsicht. Bei unbekanntem Ergebnis exakt dieselbe Anfrage wiederholen. */
                "Operation-Id": components["parameters"]["OperationId"];
            };
            path: {
                treeId: components["parameters"]["TreeId"];
                citationId: components["parameters"]["CitationId"];
                transcriptionId: components["parameters"]["TranscriptionId"];
            };
            cookie?: never;
        };
        requestBody: {
            content: {
                "application/json": components["schemas"]["TranscriptionInput"];
            };
        };
        responses: {
            /** @description Erfolgreich */
            200: {
                headers: {
                    "Project-Revision": components["headers"]["ProjectRevision"];
                    [name: string]: unknown;
                };
                content: {
                    "application/json": components["schemas"]["WriteReceipt"];
                };
            };
            400: components["responses"]["Problem400"];
            401: components["responses"]["Problem401"];
            403: components["responses"]["Problem403"];
            404: components["responses"]["Problem404"];
            409: components["responses"]["Problem409"];
            412: components["responses"]["Problem412"];
            413: components["responses"]["Problem413"];
            415: components["responses"]["Problem415"];
            422: components["responses"]["Problem422"];
            428: components["responses"]["Problem428"];
            500: components["responses"]["Problem500"];
            503: components["responses"]["Problem503"];
        };
    };
    deleteTranscription: {
        parameters: {
            query?: never;
            header: {
                /** @description Gelesene Projekt-Revision als dezimale Ganzzahl. Fehlt sie, folgt 428. Sie gilt für den gesamten fachlichen Schreibvorgang. */
                "If-Project-Revision": components["parameters"]["ExpectedRevision"];
                /** @description Eine UUIDv7 pro Schreibabsicht. Bei unbekanntem Ergebnis exakt dieselbe Anfrage wiederholen. */
                "Operation-Id": components["parameters"]["OperationId"];
            };
            path: {
                treeId: components["parameters"]["TreeId"];
                citationId: components["parameters"]["CitationId"];
                transcriptionId: components["parameters"]["TranscriptionId"];
            };
            cookie?: never;
        };
        requestBody?: never;
        responses: {
            /** @description Erfolgreich */
            200: {
                headers: {
                    "Project-Revision": components["headers"]["ProjectRevision"];
                    [name: string]: unknown;
                };
                content: {
                    "application/json": components["schemas"]["WriteReceipt"];
                };
            };
            400: components["responses"]["Problem400"];
            401: components["responses"]["Problem401"];
            403: components["responses"]["Problem403"];
            404: components["responses"]["Problem404"];
            409: components["responses"]["Problem409"];
            412: components["responses"]["Problem412"];
            428: components["responses"]["Problem428"];
            500: components["responses"]["Problem500"];
            503: components["responses"]["Problem503"];
        };
    };
    setPlaceDisplayName: {
        parameters: {
            query?: never;
            header: {
                /** @description Gelesene Projekt-Revision als dezimale Ganzzahl. Fehlt sie, folgt 428. Sie gilt für den gesamten fachlichen Schreibvorgang. */
                "If-Project-Revision": components["parameters"]["ExpectedRevision"];
                /** @description Eine UUIDv7 pro Schreibabsicht. Bei unbekanntem Ergebnis exakt dieselbe Anfrage wiederholen. */
                "Operation-Id": components["parameters"]["OperationId"];
            };
            path: {
                treeId: components["parameters"]["TreeId"];
                placeId: components["parameters"]["PlaceId"];
            };
            cookie?: never;
        };
        requestBody: {
            content: {
                "application/json": components["schemas"]["PlaceDisplayNameInput"];
            };
        };
        responses: {
            /** @description Erfolgreich */
            200: {
                headers: {
                    "Project-Revision": components["headers"]["ProjectRevision"];
                    [name: string]: unknown;
                };
                content: {
                    "application/json": components["schemas"]["WriteReceipt"];
                };
            };
            400: components["responses"]["Problem400"];
            401: components["responses"]["Problem401"];
            403: components["responses"]["Problem403"];
            404: components["responses"]["Problem404"];
            409: components["responses"]["Problem409"];
            412: components["responses"]["Problem412"];
            413: components["responses"]["Problem413"];
            415: components["responses"]["Problem415"];
            422: components["responses"]["Problem422"];
            428: components["responses"]["Problem428"];
            500: components["responses"]["Problem500"];
            503: components["responses"]["Problem503"];
        };
    };
    listSources: {
        parameters: {
            query?: {
                /** @description Seitengröße. Der Server liest intern einen zusätzlichen Treffer. */
                limit?: components["parameters"]["Limit"];
                /** @description Opaker Fortsetzungsschlüssel desselben Abfragestands. */
                cursor?: components["parameters"]["Cursor"];
                /** @description Normalisierter Präfix. Ohne q normaler Listenmodus. */
                q?: components["parameters"]["SearchPrefix"];
                kind?: components["schemas"]["SourceKind"];
            };
            header?: never;
            path: {
                treeId: components["parameters"]["TreeId"];
            };
            cookie?: never;
        };
        requestBody?: never;
        responses: {
            /** @description Erfolgreich */
            200: {
                headers: {
                    "Project-Revision": components["headers"]["ProjectRevision"];
                    [name: string]: unknown;
                };
                content: {
                    "application/json": components["schemas"]["SourcePage"];
                };
            };
            400: components["responses"]["Problem400"];
            401: components["responses"]["Problem401"];
            403: components["responses"]["Problem403"];
            404: components["responses"]["Problem404"];
            409: components["responses"]["Problem409"];
            422: components["responses"]["Problem422"];
            500: components["responses"]["Problem500"];
            503: components["responses"]["Problem503"];
        };
    };
    createSource: {
        parameters: {
            query?: never;
            header: {
                /** @description Gelesene Projekt-Revision als dezimale Ganzzahl. Fehlt sie, folgt 428. Sie gilt für den gesamten fachlichen Schreibvorgang. */
                "If-Project-Revision": components["parameters"]["ExpectedRevision"];
                /** @description Eine UUIDv7 pro Schreibabsicht. Bei unbekanntem Ergebnis exakt dieselbe Anfrage wiederholen. */
                "Operation-Id": components["parameters"]["OperationId"];
            };
            path: {
                treeId: components["parameters"]["TreeId"];
            };
            cookie?: never;
        };
        requestBody: {
            content: {
                "application/json": components["schemas"]["SourceInput"];
            };
        };
        responses: {
            /** @description Angelegt */
            201: {
                headers: {
                    "Project-Revision": components["headers"]["ProjectRevision"];
                    Location: components["headers"]["Location"];
                    [name: string]: unknown;
                };
                content: {
                    "application/json": components["schemas"]["WriteReceipt"];
                };
            };
            400: components["responses"]["Problem400"];
            401: components["responses"]["Problem401"];
            403: components["responses"]["Problem403"];
            404: components["responses"]["Problem404"];
            409: components["responses"]["Problem409"];
            412: components["responses"]["Problem412"];
            413: components["responses"]["Problem413"];
            415: components["responses"]["Problem415"];
            422: components["responses"]["Problem422"];
            428: components["responses"]["Problem428"];
            500: components["responses"]["Problem500"];
            503: components["responses"]["Problem503"];
        };
    };
    getSource: {
        parameters: {
            query?: never;
            header?: never;
            path: {
                treeId: components["parameters"]["TreeId"];
                sourceId: components["parameters"]["SourceId"];
            };
            cookie?: never;
        };
        requestBody?: never;
        responses: {
            /** @description Erfolgreich */
            200: {
                headers: {
                    "Project-Revision": components["headers"]["ProjectRevision"];
                    [name: string]: unknown;
                };
                content: {
                    "application/json": components["schemas"]["SourceDetail"];
                };
            };
            400: components["responses"]["Problem400"];
            401: components["responses"]["Problem401"];
            403: components["responses"]["Problem403"];
            404: components["responses"]["Problem404"];
            500: components["responses"]["Problem500"];
            503: components["responses"]["Problem503"];
        };
    };
    updateSource: {
        parameters: {
            query?: never;
            header: {
                /** @description Gelesene Projekt-Revision als dezimale Ganzzahl. Fehlt sie, folgt 428. Sie gilt für den gesamten fachlichen Schreibvorgang. */
                "If-Project-Revision": components["parameters"]["ExpectedRevision"];
                /** @description Eine UUIDv7 pro Schreibabsicht. Bei unbekanntem Ergebnis exakt dieselbe Anfrage wiederholen. */
                "Operation-Id": components["parameters"]["OperationId"];
            };
            path: {
                treeId: components["parameters"]["TreeId"];
                sourceId: components["parameters"]["SourceId"];
            };
            cookie?: never;
        };
        requestBody: {
            content: {
                "application/json": components["schemas"]["SourceInput"];
            };
        };
        responses: {
            /** @description Erfolgreich */
            200: {
                headers: {
                    "Project-Revision": components["headers"]["ProjectRevision"];
                    [name: string]: unknown;
                };
                content: {
                    "application/json": components["schemas"]["WriteReceipt"];
                };
            };
            400: components["responses"]["Problem400"];
            401: components["responses"]["Problem401"];
            403: components["responses"]["Problem403"];
            404: components["responses"]["Problem404"];
            409: components["responses"]["Problem409"];
            412: components["responses"]["Problem412"];
            413: components["responses"]["Problem413"];
            415: components["responses"]["Problem415"];
            422: components["responses"]["Problem422"];
            428: components["responses"]["Problem428"];
            500: components["responses"]["Problem500"];
            503: components["responses"]["Problem503"];
        };
    };
    deleteSource: {
        parameters: {
            query?: never;
            header: {
                /** @description Gelesene Projekt-Revision als dezimale Ganzzahl. Fehlt sie, folgt 428. Sie gilt für den gesamten fachlichen Schreibvorgang. */
                "If-Project-Revision": components["parameters"]["ExpectedRevision"];
                /** @description Eine UUIDv7 pro Schreibabsicht. Bei unbekanntem Ergebnis exakt dieselbe Anfrage wiederholen. */
                "Operation-Id": components["parameters"]["OperationId"];
            };
            path: {
                treeId: components["parameters"]["TreeId"];
                sourceId: components["parameters"]["SourceId"];
            };
            cookie?: never;
        };
        requestBody?: never;
        responses: {
            /** @description Erfolgreich */
            200: {
                headers: {
                    "Project-Revision": components["headers"]["ProjectRevision"];
                    [name: string]: unknown;
                };
                content: {
                    "application/json": components["schemas"]["WriteReceipt"];
                };
            };
            400: components["responses"]["Problem400"];
            401: components["responses"]["Problem401"];
            403: components["responses"]["Problem403"];
            404: components["responses"]["Problem404"];
            409: components["responses"]["Problem409"];
            412: components["responses"]["Problem412"];
            428: components["responses"]["Problem428"];
            500: components["responses"]["Problem500"];
            503: components["responses"]["Problem503"];
        };
    };
    listRepositories: {
        parameters: {
            query?: {
                /** @description Seitengröße. Der Server liest intern einen zusätzlichen Treffer. */
                limit?: components["parameters"]["Limit"];
                /** @description Opaker Fortsetzungsschlüssel desselben Abfragestands. */
                cursor?: components["parameters"]["Cursor"];
            };
            header?: never;
            path: {
                treeId: components["parameters"]["TreeId"];
            };
            cookie?: never;
        };
        requestBody?: never;
        responses: {
            /** @description Erfolgreich */
            200: {
                headers: {
                    "Project-Revision": components["headers"]["ProjectRevision"];
                    [name: string]: unknown;
                };
                content: {
                    "application/json": components["schemas"]["RepositoryPage"];
                };
            };
            400: components["responses"]["Problem400"];
            401: components["responses"]["Problem401"];
            403: components["responses"]["Problem403"];
            404: components["responses"]["Problem404"];
            409: components["responses"]["Problem409"];
            500: components["responses"]["Problem500"];
            503: components["responses"]["Problem503"];
        };
    };
    createRepository: {
        parameters: {
            query?: never;
            header: {
                /** @description Gelesene Projekt-Revision als dezimale Ganzzahl. Fehlt sie, folgt 428. Sie gilt für den gesamten fachlichen Schreibvorgang. */
                "If-Project-Revision": components["parameters"]["ExpectedRevision"];
                /** @description Eine UUIDv7 pro Schreibabsicht. Bei unbekanntem Ergebnis exakt dieselbe Anfrage wiederholen. */
                "Operation-Id": components["parameters"]["OperationId"];
            };
            path: {
                treeId: components["parameters"]["TreeId"];
            };
            cookie?: never;
        };
        requestBody: {
            content: {
                "application/json": components["schemas"]["RepositoryInput"];
            };
        };
        responses: {
            /** @description Angelegt */
            201: {
                headers: {
                    "Project-Revision": components["headers"]["ProjectRevision"];
                    Location: components["headers"]["Location"];
                    [name: string]: unknown;
                };
                content: {
                    "application/json": components["schemas"]["WriteReceipt"];
                };
            };
            400: components["responses"]["Problem400"];
            401: components["responses"]["Problem401"];
            403: components["responses"]["Problem403"];
            404: components["responses"]["Problem404"];
            409: components["responses"]["Problem409"];
            412: components["responses"]["Problem412"];
            413: components["responses"]["Problem413"];
            415: components["responses"]["Problem415"];
            422: components["responses"]["Problem422"];
            428: components["responses"]["Problem428"];
            500: components["responses"]["Problem500"];
            503: components["responses"]["Problem503"];
        };
    };
    getRepository: {
        parameters: {
            query?: never;
            header?: never;
            path: {
                treeId: components["parameters"]["TreeId"];
                repositoryId: components["parameters"]["RepositoryId"];
            };
            cookie?: never;
        };
        requestBody?: never;
        responses: {
            /** @description Erfolgreich */
            200: {
                headers: {
                    "Project-Revision": components["headers"]["ProjectRevision"];
                    [name: string]: unknown;
                };
                content: {
                    "application/json": components["schemas"]["Repository"];
                };
            };
            400: components["responses"]["Problem400"];
            401: components["responses"]["Problem401"];
            403: components["responses"]["Problem403"];
            404: components["responses"]["Problem404"];
            500: components["responses"]["Problem500"];
            503: components["responses"]["Problem503"];
        };
    };
    updateRepository: {
        parameters: {
            query?: never;
            header: {
                /** @description Gelesene Projekt-Revision als dezimale Ganzzahl. Fehlt sie, folgt 428. Sie gilt für den gesamten fachlichen Schreibvorgang. */
                "If-Project-Revision": components["parameters"]["ExpectedRevision"];
                /** @description Eine UUIDv7 pro Schreibabsicht. Bei unbekanntem Ergebnis exakt dieselbe Anfrage wiederholen. */
                "Operation-Id": components["parameters"]["OperationId"];
            };
            path: {
                treeId: components["parameters"]["TreeId"];
                repositoryId: components["parameters"]["RepositoryId"];
            };
            cookie?: never;
        };
        requestBody: {
            content: {
                "application/json": components["schemas"]["RepositoryInput"];
            };
        };
        responses: {
            /** @description Erfolgreich */
            200: {
                headers: {
                    "Project-Revision": components["headers"]["ProjectRevision"];
                    [name: string]: unknown;
                };
                content: {
                    "application/json": components["schemas"]["WriteReceipt"];
                };
            };
            400: components["responses"]["Problem400"];
            401: components["responses"]["Problem401"];
            403: components["responses"]["Problem403"];
            404: components["responses"]["Problem404"];
            409: components["responses"]["Problem409"];
            412: components["responses"]["Problem412"];
            413: components["responses"]["Problem413"];
            415: components["responses"]["Problem415"];
            422: components["responses"]["Problem422"];
            428: components["responses"]["Problem428"];
            500: components["responses"]["Problem500"];
            503: components["responses"]["Problem503"];
        };
    };
    deleteRepository: {
        parameters: {
            query?: never;
            header: {
                /** @description Gelesene Projekt-Revision als dezimale Ganzzahl. Fehlt sie, folgt 428. Sie gilt für den gesamten fachlichen Schreibvorgang. */
                "If-Project-Revision": components["parameters"]["ExpectedRevision"];
                /** @description Eine UUIDv7 pro Schreibabsicht. Bei unbekanntem Ergebnis exakt dieselbe Anfrage wiederholen. */
                "Operation-Id": components["parameters"]["OperationId"];
            };
            path: {
                treeId: components["parameters"]["TreeId"];
                repositoryId: components["parameters"]["RepositoryId"];
            };
            cookie?: never;
        };
        requestBody?: never;
        responses: {
            /** @description Erfolgreich */
            200: {
                headers: {
                    "Project-Revision": components["headers"]["ProjectRevision"];
                    [name: string]: unknown;
                };
                content: {
                    "application/json": components["schemas"]["WriteReceipt"];
                };
            };
            400: components["responses"]["Problem400"];
            401: components["responses"]["Problem401"];
            403: components["responses"]["Problem403"];
            404: components["responses"]["Problem404"];
            409: components["responses"]["Problem409"];
            412: components["responses"]["Problem412"];
            428: components["responses"]["Problem428"];
            500: components["responses"]["Problem500"];
            503: components["responses"]["Problem503"];
        };
    };
    listCitations: {
        parameters: {
            query?: {
                /** @description Seitengröße. Der Server liest intern einen zusätzlichen Treffer. */
                limit?: components["parameters"]["Limit"];
                /** @description Opaker Fortsetzungsschlüssel desselben Abfragestands. */
                cursor?: components["parameters"]["Cursor"];
                sourceId?: components["schemas"]["UuidV7"];
                targetKind?: "person" | "family" | "episode" | "event" | "place" | "place_name" | "place_hierarchy" | "source" | "repository";
                targetId?: components["schemas"]["UuidV7"];
            };
            header?: never;
            path: {
                treeId: components["parameters"]["TreeId"];
            };
            cookie?: never;
        };
        requestBody?: never;
        responses: {
            /** @description Erfolgreich */
            200: {
                headers: {
                    "Project-Revision": components["headers"]["ProjectRevision"];
                    [name: string]: unknown;
                };
                content: {
                    "application/json": components["schemas"]["CitationPage"];
                };
            };
            400: components["responses"]["Problem400"];
            401: components["responses"]["Problem401"];
            403: components["responses"]["Problem403"];
            404: components["responses"]["Problem404"];
            409: components["responses"]["Problem409"];
            500: components["responses"]["Problem500"];
            503: components["responses"]["Problem503"];
        };
    };
    createCitation: {
        parameters: {
            query?: never;
            header: {
                /** @description Gelesene Projekt-Revision als dezimale Ganzzahl. Fehlt sie, folgt 428. Sie gilt für den gesamten fachlichen Schreibvorgang. */
                "If-Project-Revision": components["parameters"]["ExpectedRevision"];
                /** @description Eine UUIDv7 pro Schreibabsicht. Bei unbekanntem Ergebnis exakt dieselbe Anfrage wiederholen. */
                "Operation-Id": components["parameters"]["OperationId"];
            };
            path: {
                treeId: components["parameters"]["TreeId"];
            };
            cookie?: never;
        };
        requestBody: {
            content: {
                "application/json": components["schemas"]["CitationInput"];
            };
        };
        responses: {
            /** @description Angelegt */
            201: {
                headers: {
                    "Project-Revision": components["headers"]["ProjectRevision"];
                    Location: components["headers"]["Location"];
                    [name: string]: unknown;
                };
                content: {
                    "application/json": components["schemas"]["WriteReceipt"];
                };
            };
            400: components["responses"]["Problem400"];
            401: components["responses"]["Problem401"];
            403: components["responses"]["Problem403"];
            404: components["responses"]["Problem404"];
            409: components["responses"]["Problem409"];
            412: components["responses"]["Problem412"];
            413: components["responses"]["Problem413"];
            415: components["responses"]["Problem415"];
            422: components["responses"]["Problem422"];
            428: components["responses"]["Problem428"];
            500: components["responses"]["Problem500"];
            503: components["responses"]["Problem503"];
        };
    };
    getCitation: {
        parameters: {
            query?: never;
            header?: never;
            path: {
                treeId: components["parameters"]["TreeId"];
                citationId: components["parameters"]["CitationId"];
            };
            cookie?: never;
        };
        requestBody?: never;
        responses: {
            /** @description Erfolgreich */
            200: {
                headers: {
                    "Project-Revision": components["headers"]["ProjectRevision"];
                    [name: string]: unknown;
                };
                content: {
                    "application/json": components["schemas"]["Citation"];
                };
            };
            400: components["responses"]["Problem400"];
            401: components["responses"]["Problem401"];
            403: components["responses"]["Problem403"];
            404: components["responses"]["Problem404"];
            500: components["responses"]["Problem500"];
            503: components["responses"]["Problem503"];
        };
    };
    updateCitation: {
        parameters: {
            query?: never;
            header: {
                /** @description Gelesene Projekt-Revision als dezimale Ganzzahl. Fehlt sie, folgt 428. Sie gilt für den gesamten fachlichen Schreibvorgang. */
                "If-Project-Revision": components["parameters"]["ExpectedRevision"];
                /** @description Eine UUIDv7 pro Schreibabsicht. Bei unbekanntem Ergebnis exakt dieselbe Anfrage wiederholen. */
                "Operation-Id": components["parameters"]["OperationId"];
            };
            path: {
                treeId: components["parameters"]["TreeId"];
                citationId: components["parameters"]["CitationId"];
            };
            cookie?: never;
        };
        requestBody: {
            content: {
                "application/json": components["schemas"]["CitationEdit"];
            };
        };
        responses: {
            /** @description Erfolgreich */
            200: {
                headers: {
                    "Project-Revision": components["headers"]["ProjectRevision"];
                    [name: string]: unknown;
                };
                content: {
                    "application/json": components["schemas"]["WriteReceipt"];
                };
            };
            400: components["responses"]["Problem400"];
            401: components["responses"]["Problem401"];
            403: components["responses"]["Problem403"];
            404: components["responses"]["Problem404"];
            409: components["responses"]["Problem409"];
            412: components["responses"]["Problem412"];
            413: components["responses"]["Problem413"];
            415: components["responses"]["Problem415"];
            422: components["responses"]["Problem422"];
            428: components["responses"]["Problem428"];
            500: components["responses"]["Problem500"];
            503: components["responses"]["Problem503"];
        };
    };
    deleteCitation: {
        parameters: {
            query?: never;
            header: {
                /** @description Gelesene Projekt-Revision als dezimale Ganzzahl. Fehlt sie, folgt 428. Sie gilt für den gesamten fachlichen Schreibvorgang. */
                "If-Project-Revision": components["parameters"]["ExpectedRevision"];
                /** @description Eine UUIDv7 pro Schreibabsicht. Bei unbekanntem Ergebnis exakt dieselbe Anfrage wiederholen. */
                "Operation-Id": components["parameters"]["OperationId"];
            };
            path: {
                treeId: components["parameters"]["TreeId"];
                citationId: components["parameters"]["CitationId"];
            };
            cookie?: never;
        };
        requestBody?: never;
        responses: {
            /** @description Erfolgreich */
            200: {
                headers: {
                    "Project-Revision": components["headers"]["ProjectRevision"];
                    [name: string]: unknown;
                };
                content: {
                    "application/json": components["schemas"]["WriteReceipt"];
                };
            };
            400: components["responses"]["Problem400"];
            401: components["responses"]["Problem401"];
            403: components["responses"]["Problem403"];
            404: components["responses"]["Problem404"];
            409: components["responses"]["Problem409"];
            412: components["responses"]["Problem412"];
            428: components["responses"]["Problem428"];
            500: components["responses"]["Problem500"];
            503: components["responses"]["Problem503"];
        };
    };
    listAssertionEvidence: {
        parameters: {
            query?: {
                /** @description Seitengröße. Der Server liest intern einen zusätzlichen Treffer. */
                limit?: components["parameters"]["Limit"];
                /** @description Opaker Fortsetzungsschlüssel desselben Abfragestands. */
                cursor?: components["parameters"]["Cursor"];
            };
            header?: never;
            path: {
                treeId: components["parameters"]["TreeId"];
                assertionId: components["parameters"]["AssertionId"];
            };
            cookie?: never;
        };
        requestBody?: never;
        responses: {
            /** @description Erfolgreich */
            200: {
                headers: {
                    "Project-Revision": components["headers"]["ProjectRevision"];
                    [name: string]: unknown;
                };
                content: {
                    "application/json": components["schemas"]["EvidencePage"];
                };
            };
            400: components["responses"]["Problem400"];
            401: components["responses"]["Problem401"];
            403: components["responses"]["Problem403"];
            404: components["responses"]["Problem404"];
            409: components["responses"]["Problem409"];
            500: components["responses"]["Problem500"];
            503: components["responses"]["Problem503"];
        };
    };
    listCitationEvidence: {
        parameters: {
            query?: {
                /** @description Seitengröße. Der Server liest intern einen zusätzlichen Treffer. */
                limit?: components["parameters"]["Limit"];
                /** @description Opaker Fortsetzungsschlüssel desselben Abfragestands. */
                cursor?: components["parameters"]["Cursor"];
            };
            header?: never;
            path: {
                treeId: components["parameters"]["TreeId"];
                citationId: components["parameters"]["CitationId"];
            };
            cookie?: never;
        };
        requestBody?: never;
        responses: {
            /** @description Erfolgreich */
            200: {
                headers: {
                    "Project-Revision": components["headers"]["ProjectRevision"];
                    [name: string]: unknown;
                };
                content: {
                    "application/json": components["schemas"]["EvidencePage"];
                };
            };
            400: components["responses"]["Problem400"];
            401: components["responses"]["Problem401"];
            403: components["responses"]["Problem403"];
            404: components["responses"]["Problem404"];
            409: components["responses"]["Problem409"];
            500: components["responses"]["Problem500"];
            503: components["responses"]["Problem503"];
        };
    };
    setEvidence: {
        parameters: {
            query?: never;
            header: {
                /** @description Gelesene Projekt-Revision als dezimale Ganzzahl. Fehlt sie, folgt 428. Sie gilt für den gesamten fachlichen Schreibvorgang. */
                "If-Project-Revision": components["parameters"]["ExpectedRevision"];
                /** @description Eine UUIDv7 pro Schreibabsicht. Bei unbekanntem Ergebnis exakt dieselbe Anfrage wiederholen. */
                "Operation-Id": components["parameters"]["OperationId"];
            };
            path: {
                treeId: components["parameters"]["TreeId"];
                assertionId: components["parameters"]["AssertionId"];
                citationId: components["parameters"]["CitationId"];
            };
            cookie?: never;
        };
        requestBody: {
            content: {
                "application/json": components["schemas"]["EvidenceInput"];
            };
        };
        responses: {
            /** @description Erfolgreich */
            200: {
                headers: {
                    "Project-Revision": components["headers"]["ProjectRevision"];
                    [name: string]: unknown;
                };
                content: {
                    "application/json": components["schemas"]["WriteReceipt"];
                };
            };
            400: components["responses"]["Problem400"];
            401: components["responses"]["Problem401"];
            403: components["responses"]["Problem403"];
            404: components["responses"]["Problem404"];
            409: components["responses"]["Problem409"];
            412: components["responses"]["Problem412"];
            413: components["responses"]["Problem413"];
            415: components["responses"]["Problem415"];
            422: components["responses"]["Problem422"];
            428: components["responses"]["Problem428"];
            500: components["responses"]["Problem500"];
            503: components["responses"]["Problem503"];
        };
    };
    removeEvidence: {
        parameters: {
            query?: never;
            header: {
                /** @description Gelesene Projekt-Revision als dezimale Ganzzahl. Fehlt sie, folgt 428. Sie gilt für den gesamten fachlichen Schreibvorgang. */
                "If-Project-Revision": components["parameters"]["ExpectedRevision"];
                /** @description Eine UUIDv7 pro Schreibabsicht. Bei unbekanntem Ergebnis exakt dieselbe Anfrage wiederholen. */
                "Operation-Id": components["parameters"]["OperationId"];
            };
            path: {
                treeId: components["parameters"]["TreeId"];
                assertionId: components["parameters"]["AssertionId"];
                citationId: components["parameters"]["CitationId"];
            };
            cookie?: never;
        };
        requestBody?: never;
        responses: {
            /** @description Erfolgreich */
            200: {
                headers: {
                    "Project-Revision": components["headers"]["ProjectRevision"];
                    [name: string]: unknown;
                };
                content: {
                    "application/json": components["schemas"]["WriteReceipt"];
                };
            };
            400: components["responses"]["Problem400"];
            401: components["responses"]["Problem401"];
            403: components["responses"]["Problem403"];
            404: components["responses"]["Problem404"];
            409: components["responses"]["Problem409"];
            412: components["responses"]["Problem412"];
            428: components["responses"]["Problem428"];
            500: components["responses"]["Problem500"];
            503: components["responses"]["Problem503"];
        };
    };
    listCitationContext: {
        parameters: {
            query?: {
                /** @description Seitengröße. Der Server liest intern einen zusätzlichen Treffer. */
                limit?: components["parameters"]["Limit"];
                /** @description Opaker Fortsetzungsschlüssel desselben Abfragestands. */
                cursor?: components["parameters"]["Cursor"];
            };
            header?: never;
            path: {
                treeId: components["parameters"]["TreeId"];
                citationId: components["parameters"]["CitationId"];
            };
            cookie?: never;
        };
        requestBody?: never;
        responses: {
            /** @description Erfolgreich */
            200: {
                headers: {
                    "Project-Revision": components["headers"]["ProjectRevision"];
                    [name: string]: unknown;
                };
                content: {
                    "application/json": components["schemas"]["CitationContextPage"];
                };
            };
            400: components["responses"]["Problem400"];
            401: components["responses"]["Problem401"];
            403: components["responses"]["Problem403"];
            404: components["responses"]["Problem404"];
            409: components["responses"]["Problem409"];
            500: components["responses"]["Problem500"];
            503: components["responses"]["Problem503"];
        };
    };
    setCitationContext: {
        parameters: {
            query?: never;
            header: {
                /** @description Gelesene Projekt-Revision als dezimale Ganzzahl. Fehlt sie, folgt 428. Sie gilt für den gesamten fachlichen Schreibvorgang. */
                "If-Project-Revision": components["parameters"]["ExpectedRevision"];
                /** @description Eine UUIDv7 pro Schreibabsicht. Bei unbekanntem Ergebnis exakt dieselbe Anfrage wiederholen. */
                "Operation-Id": components["parameters"]["OperationId"];
            };
            path: {
                treeId: components["parameters"]["TreeId"];
                citationId: components["parameters"]["CitationId"];
                targetKind: components["parameters"]["TargetKind"];
                targetId: components["parameters"]["TargetId"];
            };
            cookie?: never;
        };
        requestBody: {
            content: {
                "application/json": components["schemas"]["CitationContextInput"];
            };
        };
        responses: {
            /** @description Erfolgreich */
            200: {
                headers: {
                    "Project-Revision": components["headers"]["ProjectRevision"];
                    [name: string]: unknown;
                };
                content: {
                    "application/json": components["schemas"]["WriteReceipt"];
                };
            };
            400: components["responses"]["Problem400"];
            401: components["responses"]["Problem401"];
            403: components["responses"]["Problem403"];
            404: components["responses"]["Problem404"];
            409: components["responses"]["Problem409"];
            412: components["responses"]["Problem412"];
            413: components["responses"]["Problem413"];
            415: components["responses"]["Problem415"];
            422: components["responses"]["Problem422"];
            428: components["responses"]["Problem428"];
            500: components["responses"]["Problem500"];
            503: components["responses"]["Problem503"];
        };
    };
    removeCitationContext: {
        parameters: {
            query?: never;
            header: {
                /** @description Gelesene Projekt-Revision als dezimale Ganzzahl. Fehlt sie, folgt 428. Sie gilt für den gesamten fachlichen Schreibvorgang. */
                "If-Project-Revision": components["parameters"]["ExpectedRevision"];
                /** @description Eine UUIDv7 pro Schreibabsicht. Bei unbekanntem Ergebnis exakt dieselbe Anfrage wiederholen. */
                "Operation-Id": components["parameters"]["OperationId"];
            };
            path: {
                treeId: components["parameters"]["TreeId"];
                citationId: components["parameters"]["CitationId"];
                targetKind: components["parameters"]["TargetKind"];
                targetId: components["parameters"]["TargetId"];
            };
            cookie?: never;
        };
        requestBody?: never;
        responses: {
            /** @description Erfolgreich */
            200: {
                headers: {
                    "Project-Revision": components["headers"]["ProjectRevision"];
                    [name: string]: unknown;
                };
                content: {
                    "application/json": components["schemas"]["WriteReceipt"];
                };
            };
            400: components["responses"]["Problem400"];
            401: components["responses"]["Problem401"];
            403: components["responses"]["Problem403"];
            404: components["responses"]["Problem404"];
            409: components["responses"]["Problem409"];
            412: components["responses"]["Problem412"];
            428: components["responses"]["Problem428"];
            500: components["responses"]["Problem500"];
            503: components["responses"]["Problem503"];
        };
    };
    listNotes: {
        parameters: {
            query?: {
                /** @description Seitengröße. Der Server liest intern einen zusätzlichen Treffer. */
                limit?: components["parameters"]["Limit"];
                /** @description Opaker Fortsetzungsschlüssel desselben Abfragestands. */
                cursor?: components["parameters"]["Cursor"];
                /** @description Normalisierter Präfix. Ohne q normaler Listenmodus. */
                q?: components["parameters"]["SearchPrefix"];
                status?: components["schemas"]["NoteStatus"];
                targetKind?: "person" | "family" | "episode" | "event" | "place" | "source" | "citation" | "assertion";
                targetId?: components["schemas"]["UuidV7"];
            };
            header?: never;
            path: {
                treeId: components["parameters"]["TreeId"];
            };
            cookie?: never;
        };
        requestBody?: never;
        responses: {
            /** @description Erfolgreich */
            200: {
                headers: {
                    "Project-Revision": components["headers"]["ProjectRevision"];
                    [name: string]: unknown;
                };
                content: {
                    "application/json": components["schemas"]["NotePage"];
                };
            };
            400: components["responses"]["Problem400"];
            401: components["responses"]["Problem401"];
            403: components["responses"]["Problem403"];
            404: components["responses"]["Problem404"];
            409: components["responses"]["Problem409"];
            422: components["responses"]["Problem422"];
            500: components["responses"]["Problem500"];
            503: components["responses"]["Problem503"];
        };
    };
    createNote: {
        parameters: {
            query?: never;
            header: {
                /** @description Gelesene Projekt-Revision als dezimale Ganzzahl. Fehlt sie, folgt 428. Sie gilt für den gesamten fachlichen Schreibvorgang. */
                "If-Project-Revision": components["parameters"]["ExpectedRevision"];
                /** @description Eine UUIDv7 pro Schreibabsicht. Bei unbekanntem Ergebnis exakt dieselbe Anfrage wiederholen. */
                "Operation-Id": components["parameters"]["OperationId"];
            };
            path: {
                treeId: components["parameters"]["TreeId"];
            };
            cookie?: never;
        };
        requestBody: {
            content: {
                "application/json": components["schemas"]["NoteInput"];
            };
        };
        responses: {
            /** @description Angelegt */
            201: {
                headers: {
                    "Project-Revision": components["headers"]["ProjectRevision"];
                    Location: components["headers"]["Location"];
                    [name: string]: unknown;
                };
                content: {
                    "application/json": components["schemas"]["WriteReceipt"];
                };
            };
            400: components["responses"]["Problem400"];
            401: components["responses"]["Problem401"];
            403: components["responses"]["Problem403"];
            404: components["responses"]["Problem404"];
            409: components["responses"]["Problem409"];
            412: components["responses"]["Problem412"];
            413: components["responses"]["Problem413"];
            415: components["responses"]["Problem415"];
            422: components["responses"]["Problem422"];
            428: components["responses"]["Problem428"];
            500: components["responses"]["Problem500"];
            503: components["responses"]["Problem503"];
        };
    };
    getNote: {
        parameters: {
            query?: never;
            header?: never;
            path: {
                treeId: components["parameters"]["TreeId"];
                noteId: components["parameters"]["NoteId"];
            };
            cookie?: never;
        };
        requestBody?: never;
        responses: {
            /** @description Erfolgreich */
            200: {
                headers: {
                    "Project-Revision": components["headers"]["ProjectRevision"];
                    [name: string]: unknown;
                };
                content: {
                    "application/json": components["schemas"]["Note"];
                };
            };
            400: components["responses"]["Problem400"];
            401: components["responses"]["Problem401"];
            403: components["responses"]["Problem403"];
            404: components["responses"]["Problem404"];
            500: components["responses"]["Problem500"];
            503: components["responses"]["Problem503"];
        };
    };
    updateNote: {
        parameters: {
            query?: never;
            header: {
                /** @description Gelesene Projekt-Revision als dezimale Ganzzahl. Fehlt sie, folgt 428. Sie gilt für den gesamten fachlichen Schreibvorgang. */
                "If-Project-Revision": components["parameters"]["ExpectedRevision"];
                /** @description Eine UUIDv7 pro Schreibabsicht. Bei unbekanntem Ergebnis exakt dieselbe Anfrage wiederholen. */
                "Operation-Id": components["parameters"]["OperationId"];
            };
            path: {
                treeId: components["parameters"]["TreeId"];
                noteId: components["parameters"]["NoteId"];
            };
            cookie?: never;
        };
        requestBody: {
            content: {
                "application/json": components["schemas"]["NoteInput"];
            };
        };
        responses: {
            /** @description Erfolgreich */
            200: {
                headers: {
                    "Project-Revision": components["headers"]["ProjectRevision"];
                    [name: string]: unknown;
                };
                content: {
                    "application/json": components["schemas"]["WriteReceipt"];
                };
            };
            400: components["responses"]["Problem400"];
            401: components["responses"]["Problem401"];
            403: components["responses"]["Problem403"];
            404: components["responses"]["Problem404"];
            409: components["responses"]["Problem409"];
            412: components["responses"]["Problem412"];
            413: components["responses"]["Problem413"];
            415: components["responses"]["Problem415"];
            422: components["responses"]["Problem422"];
            428: components["responses"]["Problem428"];
            500: components["responses"]["Problem500"];
            503: components["responses"]["Problem503"];
        };
    };
    deleteNote: {
        parameters: {
            query?: never;
            header: {
                /** @description Gelesene Projekt-Revision als dezimale Ganzzahl. Fehlt sie, folgt 428. Sie gilt für den gesamten fachlichen Schreibvorgang. */
                "If-Project-Revision": components["parameters"]["ExpectedRevision"];
                /** @description Eine UUIDv7 pro Schreibabsicht. Bei unbekanntem Ergebnis exakt dieselbe Anfrage wiederholen. */
                "Operation-Id": components["parameters"]["OperationId"];
            };
            path: {
                treeId: components["parameters"]["TreeId"];
                noteId: components["parameters"]["NoteId"];
            };
            cookie?: never;
        };
        requestBody?: never;
        responses: {
            /** @description Erfolgreich */
            200: {
                headers: {
                    "Project-Revision": components["headers"]["ProjectRevision"];
                    [name: string]: unknown;
                };
                content: {
                    "application/json": components["schemas"]["WriteReceipt"];
                };
            };
            400: components["responses"]["Problem400"];
            401: components["responses"]["Problem401"];
            403: components["responses"]["Problem403"];
            404: components["responses"]["Problem404"];
            409: components["responses"]["Problem409"];
            412: components["responses"]["Problem412"];
            428: components["responses"]["Problem428"];
            500: components["responses"]["Problem500"];
            503: components["responses"]["Problem503"];
        };
    };
    listMedia: {
        parameters: {
            query?: {
                /** @description Seitengröße. Der Server liest intern einen zusätzlichen Treffer. */
                limit?: components["parameters"]["Limit"];
                /** @description Opaker Fortsetzungsschlüssel desselben Abfragestands. */
                cursor?: components["parameters"]["Cursor"];
                targetKind?: "person" | "family" | "event" | "source" | "citation";
                targetId?: components["schemas"]["UuidV7"];
            };
            header?: never;
            path: {
                treeId: components["parameters"]["TreeId"];
            };
            cookie?: never;
        };
        requestBody?: never;
        responses: {
            /** @description Erfolgreich */
            200: {
                headers: {
                    "Project-Revision": components["headers"]["ProjectRevision"];
                    [name: string]: unknown;
                };
                content: {
                    "application/json": components["schemas"]["MediaPage"];
                };
            };
            400: components["responses"]["Problem400"];
            401: components["responses"]["Problem401"];
            403: components["responses"]["Problem403"];
            404: components["responses"]["Problem404"];
            409: components["responses"]["Problem409"];
            500: components["responses"]["Problem500"];
            503: components["responses"]["Problem503"];
        };
    };
    uploadMedia: {
        parameters: {
            query?: never;
            header: {
                /** @description Gelesene Projekt-Revision als dezimale Ganzzahl. Fehlt sie, folgt 428. Sie gilt für den gesamten fachlichen Schreibvorgang. */
                "If-Project-Revision": components["parameters"]["ExpectedRevision"];
                /** @description Eine UUIDv7 pro Schreibabsicht. Bei unbekanntem Ergebnis exakt dieselbe Anfrage wiederholen. */
                "Operation-Id": components["parameters"]["OperationId"];
            };
            path: {
                treeId: components["parameters"]["TreeId"];
            };
            cookie?: never;
        };
        requestBody: {
            content: {
                "multipart/form-data": components["schemas"]["MediaUpload"];
            };
        };
        responses: {
            /** @description Angelegt */
            201: {
                headers: {
                    "Project-Revision": components["headers"]["ProjectRevision"];
                    Location: components["headers"]["Location"];
                    [name: string]: unknown;
                };
                content: {
                    "application/json": components["schemas"]["WriteReceipt"];
                };
            };
            400: components["responses"]["Problem400"];
            401: components["responses"]["Problem401"];
            403: components["responses"]["Problem403"];
            404: components["responses"]["Problem404"];
            409: components["responses"]["Problem409"];
            412: components["responses"]["Problem412"];
            413: components["responses"]["Problem413"];
            415: components["responses"]["Problem415"];
            422: components["responses"]["Problem422"];
            428: components["responses"]["Problem428"];
            500: components["responses"]["Problem500"];
            503: components["responses"]["Problem503"];
        };
    };
    getMedia: {
        parameters: {
            query?: never;
            header?: never;
            path: {
                treeId: components["parameters"]["TreeId"];
                mediaId: components["parameters"]["MediaId"];
            };
            cookie?: never;
        };
        requestBody?: never;
        responses: {
            /** @description Erfolgreich */
            200: {
                headers: {
                    "Project-Revision": components["headers"]["ProjectRevision"];
                    [name: string]: unknown;
                };
                content: {
                    "application/json": components["schemas"]["MediaDetail"];
                };
            };
            400: components["responses"]["Problem400"];
            401: components["responses"]["Problem401"];
            403: components["responses"]["Problem403"];
            404: components["responses"]["Problem404"];
            500: components["responses"]["Problem500"];
            503: components["responses"]["Problem503"];
        };
    };
    updateMedia: {
        parameters: {
            query?: never;
            header: {
                /** @description Gelesene Projekt-Revision als dezimale Ganzzahl. Fehlt sie, folgt 428. Sie gilt für den gesamten fachlichen Schreibvorgang. */
                "If-Project-Revision": components["parameters"]["ExpectedRevision"];
                /** @description Eine UUIDv7 pro Schreibabsicht. Bei unbekanntem Ergebnis exakt dieselbe Anfrage wiederholen. */
                "Operation-Id": components["parameters"]["OperationId"];
            };
            path: {
                treeId: components["parameters"]["TreeId"];
                mediaId: components["parameters"]["MediaId"];
            };
            cookie?: never;
        };
        requestBody: {
            content: {
                "application/json": components["schemas"]["MediaEdit"];
            };
        };
        responses: {
            /** @description Erfolgreich */
            200: {
                headers: {
                    "Project-Revision": components["headers"]["ProjectRevision"];
                    [name: string]: unknown;
                };
                content: {
                    "application/json": components["schemas"]["WriteReceipt"];
                };
            };
            400: components["responses"]["Problem400"];
            401: components["responses"]["Problem401"];
            403: components["responses"]["Problem403"];
            404: components["responses"]["Problem404"];
            409: components["responses"]["Problem409"];
            412: components["responses"]["Problem412"];
            413: components["responses"]["Problem413"];
            415: components["responses"]["Problem415"];
            422: components["responses"]["Problem422"];
            428: components["responses"]["Problem428"];
            500: components["responses"]["Problem500"];
            503: components["responses"]["Problem503"];
        };
    };
    deleteMedia: {
        parameters: {
            query?: never;
            header: {
                /** @description Gelesene Projekt-Revision als dezimale Ganzzahl. Fehlt sie, folgt 428. Sie gilt für den gesamten fachlichen Schreibvorgang. */
                "If-Project-Revision": components["parameters"]["ExpectedRevision"];
                /** @description Eine UUIDv7 pro Schreibabsicht. Bei unbekanntem Ergebnis exakt dieselbe Anfrage wiederholen. */
                "Operation-Id": components["parameters"]["OperationId"];
            };
            path: {
                treeId: components["parameters"]["TreeId"];
                mediaId: components["parameters"]["MediaId"];
            };
            cookie?: never;
        };
        requestBody?: never;
        responses: {
            /** @description Erfolgreich */
            200: {
                headers: {
                    "Project-Revision": components["headers"]["ProjectRevision"];
                    [name: string]: unknown;
                };
                content: {
                    "application/json": components["schemas"]["WriteReceipt"];
                };
            };
            400: components["responses"]["Problem400"];
            401: components["responses"]["Problem401"];
            403: components["responses"]["Problem403"];
            404: components["responses"]["Problem404"];
            409: components["responses"]["Problem409"];
            412: components["responses"]["Problem412"];
            428: components["responses"]["Problem428"];
            500: components["responses"]["Problem500"];
            503: components["responses"]["Problem503"];
        };
    };
    downloadMedia: {
        parameters: {
            query?: never;
            header?: {
                /** @description Optionaler HTTP-Bytebereich nach RFC 9110 (z. B. bytes=0-65535). */
                Range?: components["parameters"]["RangeHeader"];
            };
            path: {
                treeId: components["parameters"]["TreeId"];
                mediaId: components["parameters"]["MediaId"];
            };
            cookie?: never;
        };
        requestBody?: never;
        responses: {
            /** @description Erfolgreich (vollständige Originaldatei) */
            200: {
                headers: {
                    "Project-Revision": components["headers"]["ProjectRevision"];
                    "Accept-Ranges": components["headers"]["AcceptRanges"];
                    "Content-Length": components["headers"]["ContentLength"];
                    "Content-Disposition": components["headers"]["ContentDisposition"];
                    "X-Content-Type-Options": components["headers"]["NoSniff"];
                    [name: string]: unknown;
                };
                content: {
                    "image/jpeg": Blob;
                    "image/png": Blob;
                    "image/webp": Blob;
                    "image/tiff": Blob;
                    "application/pdf": Blob;
                    "text/plain": Blob;
                };
            };
            /** @description Erfolgreich (angeforderter Bytebereich) */
            206: {
                headers: {
                    "Project-Revision": components["headers"]["ProjectRevision"];
                    "Accept-Ranges": components["headers"]["AcceptRanges"];
                    "Content-Range": components["headers"]["ContentRange"];
                    "Content-Length": components["headers"]["ContentLength"];
                    "Content-Disposition": components["headers"]["ContentDisposition"];
                    "X-Content-Type-Options": components["headers"]["NoSniff"];
                    [name: string]: unknown;
                };
                content: {
                    "image/jpeg": Blob;
                    "image/png": Blob;
                    "image/webp": Blob;
                    "image/tiff": Blob;
                    "application/pdf": Blob;
                    "text/plain": Blob;
                };
            };
            400: components["responses"]["Problem400"];
            401: components["responses"]["Problem401"];
            403: components["responses"]["Problem403"];
            404: components["responses"]["Problem404"];
            409: components["responses"]["Problem409"];
            416: components["responses"]["Problem416"];
            500: components["responses"]["Problem500"];
            503: components["responses"]["Problem503"];
        };
    };
    headMedia: {
        parameters: {
            query?: never;
            header?: never;
            path: {
                treeId: components["parameters"]["TreeId"];
                mediaId: components["parameters"]["MediaId"];
            };
            cookie?: never;
        };
        requestBody?: never;
        responses: {
            /** @description Erfolgreich (Metadaten ohne Nutzdaten) */
            200: {
                headers: {
                    "Project-Revision": components["headers"]["ProjectRevision"];
                    "Accept-Ranges": components["headers"]["AcceptRanges"];
                    "Content-Length": components["headers"]["ContentLength"];
                    "Content-Disposition": components["headers"]["ContentDisposition"];
                    "X-Content-Type-Options": components["headers"]["NoSniff"];
                    [name: string]: unknown;
                };
                content?: never;
            };
            400: components["responses"]["Problem400"];
            401: components["responses"]["Problem401"];
            403: components["responses"]["Problem403"];
            404: components["responses"]["Problem404"];
            409: components["responses"]["Problem409"];
            500: components["responses"]["Problem500"];
            503: components["responses"]["Problem503"];
        };
    };
    listMediaLinks: {
        parameters: {
            query?: {
                /** @description Seitengröße. Der Server liest intern einen zusätzlichen Treffer. */
                limit?: components["parameters"]["Limit"];
                /** @description Opaker Fortsetzungsschlüssel desselben Abfragestands. */
                cursor?: components["parameters"]["Cursor"];
            };
            header?: never;
            path: {
                treeId: components["parameters"]["TreeId"];
                mediaId: components["parameters"]["MediaId"];
            };
            cookie?: never;
        };
        requestBody?: never;
        responses: {
            /** @description Erfolgreich */
            200: {
                headers: {
                    "Project-Revision": components["headers"]["ProjectRevision"];
                    [name: string]: unknown;
                };
                content: {
                    "application/json": components["schemas"]["MediaLinkPage"];
                };
            };
            400: components["responses"]["Problem400"];
            401: components["responses"]["Problem401"];
            403: components["responses"]["Problem403"];
            404: components["responses"]["Problem404"];
            409: components["responses"]["Problem409"];
            500: components["responses"]["Problem500"];
            503: components["responses"]["Problem503"];
        };
    };
    setMediaLink: {
        parameters: {
            query?: {
                /** @description Nur bei einem Fundstellenziel. Fehlend bezeichnet den Link ohne Segment. */
                segment?: components["parameters"]["Segment"];
            };
            header: {
                /** @description Gelesene Projekt-Revision als dezimale Ganzzahl. Fehlt sie, folgt 428. Sie gilt für den gesamten fachlichen Schreibvorgang. */
                "If-Project-Revision": components["parameters"]["ExpectedRevision"];
                /** @description Eine UUIDv7 pro Schreibabsicht. Bei unbekanntem Ergebnis exakt dieselbe Anfrage wiederholen. */
                "Operation-Id": components["parameters"]["OperationId"];
            };
            path: {
                treeId: components["parameters"]["TreeId"];
                mediaId: components["parameters"]["MediaId"];
                targetKind: components["parameters"]["MediaTargetKind"];
                targetId: components["parameters"]["TargetId"];
            };
            cookie?: never;
        };
        requestBody: {
            content: {
                "application/json": components["schemas"]["MediaLinkInput"];
            };
        };
        responses: {
            /** @description Erfolgreich */
            200: {
                headers: {
                    "Project-Revision": components["headers"]["ProjectRevision"];
                    [name: string]: unknown;
                };
                content: {
                    "application/json": components["schemas"]["WriteReceipt"];
                };
            };
            400: components["responses"]["Problem400"];
            401: components["responses"]["Problem401"];
            403: components["responses"]["Problem403"];
            404: components["responses"]["Problem404"];
            409: components["responses"]["Problem409"];
            412: components["responses"]["Problem412"];
            413: components["responses"]["Problem413"];
            415: components["responses"]["Problem415"];
            422: components["responses"]["Problem422"];
            428: components["responses"]["Problem428"];
            500: components["responses"]["Problem500"];
            503: components["responses"]["Problem503"];
        };
    };
    removeMediaLink: {
        parameters: {
            query?: {
                /** @description Nur bei einem Fundstellenziel. Fehlend bezeichnet den Link ohne Segment. */
                segment?: components["parameters"]["Segment"];
            };
            header: {
                /** @description Gelesene Projekt-Revision als dezimale Ganzzahl. Fehlt sie, folgt 428. Sie gilt für den gesamten fachlichen Schreibvorgang. */
                "If-Project-Revision": components["parameters"]["ExpectedRevision"];
                /** @description Eine UUIDv7 pro Schreibabsicht. Bei unbekanntem Ergebnis exakt dieselbe Anfrage wiederholen. */
                "Operation-Id": components["parameters"]["OperationId"];
            };
            path: {
                treeId: components["parameters"]["TreeId"];
                mediaId: components["parameters"]["MediaId"];
                targetKind: components["parameters"]["MediaTargetKind"];
                targetId: components["parameters"]["TargetId"];
            };
            cookie?: never;
        };
        requestBody?: never;
        responses: {
            /** @description Erfolgreich */
            200: {
                headers: {
                    "Project-Revision": components["headers"]["ProjectRevision"];
                    [name: string]: unknown;
                };
                content: {
                    "application/json": components["schemas"]["WriteReceipt"];
                };
            };
            400: components["responses"]["Problem400"];
            401: components["responses"]["Problem401"];
            403: components["responses"]["Problem403"];
            404: components["responses"]["Problem404"];
            409: components["responses"]["Problem409"];
            412: components["responses"]["Problem412"];
            428: components["responses"]["Problem428"];
            500: components["responses"]["Problem500"];
            503: components["responses"]["Problem503"];
        };
    };
    previewPersonMerge: {
        parameters: {
            query?: never;
            header?: never;
            path: {
                treeId: components["parameters"]["TreeId"];
            };
            cookie?: never;
        };
        requestBody: {
            content: {
                "application/json": components["schemas"]["MergePair"];
            };
        };
        responses: {
            /** @description Erfolgreich */
            200: {
                headers: {
                    "Project-Revision": components["headers"]["ProjectRevision"];
                    [name: string]: unknown;
                };
                content: {
                    "application/json": components["schemas"]["MergePreview"];
                };
            };
            400: components["responses"]["Problem400"];
            401: components["responses"]["Problem401"];
            403: components["responses"]["Problem403"];
            404: components["responses"]["Problem404"];
            409: components["responses"]["Problem409"];
            413: components["responses"]["Problem413"];
            415: components["responses"]["Problem415"];
            422: components["responses"]["Problem422"];
            500: components["responses"]["Problem500"];
            503: components["responses"]["Problem503"];
        };
    };
    mergePersons: {
        parameters: {
            query?: never;
            header: {
                /** @description Gelesene Projekt-Revision als dezimale Ganzzahl. Fehlt sie, folgt 428. Sie gilt für den gesamten fachlichen Schreibvorgang. */
                "If-Project-Revision": components["parameters"]["ExpectedRevision"];
                /** @description Eine UUIDv7 pro Schreibabsicht. Bei unbekanntem Ergebnis exakt dieselbe Anfrage wiederholen. */
                "Operation-Id": components["parameters"]["OperationId"];
            };
            path: {
                treeId: components["parameters"]["TreeId"];
            };
            cookie?: never;
        };
        requestBody: {
            content: {
                "application/json": components["schemas"]["MergeCommit"];
            };
        };
        responses: {
            /** @description Erfolgreich */
            200: {
                headers: {
                    "Project-Revision": components["headers"]["ProjectRevision"];
                    [name: string]: unknown;
                };
                content: {
                    "application/json": components["schemas"]["MergeReceipt"];
                };
            };
            400: components["responses"]["Problem400"];
            401: components["responses"]["Problem401"];
            403: components["responses"]["Problem403"];
            404: components["responses"]["Problem404"];
            409: components["responses"]["Problem409"];
            412: components["responses"]["Problem412"];
            413: components["responses"]["Problem413"];
            415: components["responses"]["Problem415"];
            422: components["responses"]["Problem422"];
            428: components["responses"]["Problem428"];
            500: components["responses"]["Problem500"];
            503: components["responses"]["Problem503"];
        };
    };
    searchProject: {
        parameters: {
            query: {
                /** @description Seitengröße. Der Server liest intern einen zusätzlichen Treffer. */
                limit?: components["parameters"]["Limit"];
                /** @description Opaker Fortsetzungsschlüssel desselben Abfragestands. */
                cursor?: components["parameters"]["Cursor"];
                q: string;
                kind?: "person" | "family" | "place" | "source" | "note" | "event";
            };
            header?: never;
            path: {
                treeId: components["parameters"]["TreeId"];
            };
            cookie?: never;
        };
        requestBody?: never;
        responses: {
            /** @description Erfolgreich */
            200: {
                headers: {
                    "Project-Revision": components["headers"]["ProjectRevision"];
                    [name: string]: unknown;
                };
                content: {
                    "application/json": components["schemas"]["SearchPage"];
                };
            };
            400: components["responses"]["Problem400"];
            401: components["responses"]["Problem401"];
            403: components["responses"]["Problem403"];
            404: components["responses"]["Problem404"];
            409: components["responses"]["Problem409"];
            422: components["responses"]["Problem422"];
            500: components["responses"]["Problem500"];
            503: components["responses"]["Problem503"];
        };
    };
}
