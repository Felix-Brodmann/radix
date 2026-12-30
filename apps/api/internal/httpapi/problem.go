package httpapi

import (
	"encoding/json"
	"net/http"
	"strings"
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
	w.Header().Set("Content-Type", "application/problem+json")
	w.Header().Set("Cache-Control", "no-store")
	if p.code == ProblemCodeSessionRequired {
		w.Header().Set("WWW-Authenticate", `Session realm="Radix"`)
	}
	w.WriteHeader(p.status)
	_ = json.NewEncoder(w).Encode(Problem{
		Code: p.code, Type: "/api/problems/" + string(p.code), Status: p.status, Title: p.title,
	})
}

func writeMethodNotAllowed(w http.ResponseWriter, methods ...string) {
	w.Header().Set("Allow", strings.Join(methods, ", "))
	methodNotAllowed.write(w)
}
