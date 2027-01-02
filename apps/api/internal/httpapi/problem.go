package httpapi

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"strings"

	"radix.local/api/internal/database"
	"radix.local/api/internal/media"
	"radix.local/api/internal/storage"
)

type problem struct {
	status int
	code   ProblemCode
	title  string
}

var (
	invalidRequest       = problem{http.StatusBadRequest, ProblemCodeInvalidRequest, "Ungültige Anfrage"}
	sessionRequired      = problem{http.StatusUnauthorized, ProblemCodeSessionRequired, "Lokale Sitzung erforderlich"}
	hostDenied           = problem{http.StatusForbidden, ProblemCodePermissionDenied, "Nicht zugelassener Host"}
	originDenied         = problem{http.StatusForbidden, ProblemCodeOriginDenied, "Nicht zugelassener Ursprung"}
	notFound             = problem{http.StatusNotFound, ProblemCodeNotFound, "Endpunkt oder Datei nicht gefunden"}
	methodNotAllowed     = problem{http.StatusMethodNotAllowed, ProblemCodeMethodNotAllowed, "HTTP-Methode nicht unterstützt"}
	bodyTooLarge         = problem{http.StatusRequestEntityTooLarge, ProblemCodePayloadTooLarge, "Anfrage überschreitet das Größenlimit"}
	unsupportedMediaType = problem{http.StatusUnsupportedMediaType, ProblemCodeUnsupportedMediaType, "Anfrageformat nicht unterstützt"}
	internalError        = problem{http.StatusInternalServerError, ProblemCodeInternalError, "Interner Serverfehler"}
	operationPending     = problem{http.StatusServiceUnavailable, ProblemCodeTemporarilyUnavailable, "Diese API-Funktion ist noch nicht implementiert"}
	assetsMissing        = problem{http.StatusServiceUnavailable, ProblemCodeTemporarilyUnavailable, "Frontend fehlt. Erstelle das Radix-Release-Binary."}
)

func (p problem) write(w http.ResponseWriter) {
	p.writeWithRevision(w, nil)
}

func (p problem) writeWithRevision(w http.ResponseWriter, current *Revision) {
	p.writePayload(w, Problem{CurrentRevision: current})
}

func (p problem) writePayload(w http.ResponseWriter, payload Problem) {
	w.Header().Set("Content-Type", "application/problem+json")
	w.Header().Set("Cache-Control", "no-store")
	if p.code == ProblemCodeSessionRequired {
		w.Header().Set("WWW-Authenticate", `Session realm="Radix"`)
	}
	payload.Code, payload.Type, payload.Status, payload.Title = p.code, "/api/problems/"+string(p.code), p.status, p.title
	w.WriteHeader(p.status)
	_ = json.NewEncoder(w).Encode(payload)
}

func writeMethodNotAllowed(w http.ResponseWriter, methods ...string) {
	w.Header().Set("Allow", strings.Join(methods, ", "))
	methodNotAllowed.write(w)
}

func writeOperationError(w http.ResponseWriter, err error) {
	var domain *researchError
	var revision *database.RevisionConflict
	var stale *database.CursorStale
	var fileReferences *database.ProjectFilesBlockDeletion
	switch {
	case errors.As(err, &domain):
		domain.writePayload(w, domain.payload)
	case errors.As(err, &revision):
		problem{http.StatusPreconditionFailed, ProblemCodeRevisionConflict, "Der Projektstand hat sich geändert"}.
			writeWithRevision(w, &revision.Current)
	case errors.As(err, &stale):
		problem{http.StatusConflict, ProblemCodeCursorStale, "Der Abfragestand hat sich geändert"}.
			writeWithRevision(w, &stale.Current)
	case errors.Is(err, database.ErrRevisionRequired):
		problem{http.StatusPreconditionRequired, ProblemCodeRevisionRequired, "Projekt-Revision erforderlich"}.write(w)
	case errors.Is(err, database.ErrOperationReused):
		problem{http.StatusConflict, ProblemCodeOperationIdReused, "Operations-ID bereits vergeben"}.write(w)
	case errors.Is(err, database.ErrInvalidCursor):
		problem{http.StatusBadRequest, ProblemCodeInvalidCursor, "Ungültiger Cursor"}.write(w)
	case errors.Is(err, database.ErrReferenceConflict):
		problem{http.StatusConflict, ProblemCodeReferenceConflict, "Projektbezug konnte nicht aufgelöst werden"}.write(w)
	case errors.As(err, &fileReferences):
		limit := min(len(fileReferences.MediaIDs), 50)
		more := len(fileReferences.MediaIDs) > limit
		refs := make([]ResourceRef, 0, limit)
		for _, id := range fileReferences.MediaIDs[:limit] {
			refs = append(refs, ResourceRef{Id: id, Kind: "media"})
		}
		problem{http.StatusConflict, ProblemCodeDeleteBlocked, "Dateiverweise blockieren die Projektlöschung"}.
			writePayload(w, Problem{Blockers: &refs, MoreBlockers: &more})
	case errors.Is(err, database.ErrInvalidCommand):
		invalidRequest.write(w)
	case errors.Is(err, database.ErrNotFound):
		notFound.write(w)
	case errors.Is(err, database.ErrInactiveActor):
		sessionRequired.write(w)
	case errors.Is(err, database.ErrPermissionDenied):
		problem{http.StatusForbidden, ProblemCodePermissionDenied, "Projektrolle reicht nicht aus"}.write(w)
	case errors.Is(err, media.ErrPayloadTooLarge):
		bodyTooLarge.write(w)
	case errors.Is(err, media.ErrUnsupportedMediaType):
		unsupportedMediaType.write(w)
	case errors.Is(err, media.ErrInvalidMedia):
		problem{http.StatusUnprocessableEntity, ProblemCodeInvalidMedia, "Mediendatei ist ungültig oder beschädigt"}.write(w)
	case errors.Is(err, media.ErrInvalidFilename):
		invalidRequest.write(w)
	case errors.Is(err, media.ErrMediaUnavailable):
		problem{http.StatusConflict, ProblemCodeMediaUnavailable, "Mediendatei ist im Speicher nicht verfügbar"}.write(w)
	case errors.Is(err, media.ErrSpoolBusy), errors.Is(err, storage.ErrTransient):
		w.Header().Set("Retry-After", "1")
		problem{http.StatusServiceUnavailable, ProblemCodeTemporarilyUnavailable, "Medienspeicher ist vorübergehend nicht verfügbar"}.write(w)
	case errors.Is(err, storage.ErrPermission):
		problem{http.StatusServiceUnavailable, ProblemCodeTemporarilyUnavailable, "Medienspeicher ist aufgrund fehlender Berechtigungen nicht verfügbar"}.write(w)
	case errors.Is(err, storage.ErrCanceled):
		problem{http.StatusServiceUnavailable, ProblemCodeTemporarilyUnavailable, "Anfrage vorübergehend nicht verfügbar"}.write(w)
	case errors.Is(err, database.ErrBusy):
		w.Header().Set("Retry-After", "1")
		problem{http.StatusServiceUnavailable, ProblemCodeTemporarilyUnavailable, "Datenbank ist vorübergehend belegt"}.write(w)
	case errors.Is(err, context.DeadlineExceeded), errors.Is(err, context.Canceled):
		problem{http.StatusServiceUnavailable, ProblemCodeTemporarilyUnavailable, "Anfrage vorübergehend nicht verfügbar"}.write(w)
	default:
		internalError.write(w)
	}
}

func writeBindingError(w http.ResponseWriter, _ *http.Request, err error) {
	var missing *RequiredHeaderError
	if errors.As(err, &missing) && strings.EqualFold(missing.ParamName, "If-Project-Revision") {
		writeOperationError(w, database.ErrRevisionRequired)
		return
	}
	invalidRequest.write(w)
}
