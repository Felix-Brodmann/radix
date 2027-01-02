package httpapi

import (
	"io/fs"
	"log/slog"
	"net/http"
	"net/url"
	"strings"
	"time"

	"github.com/go-chi/chi/v5"
	"github.com/go-chi/chi/v5/middleware"

	"radix.local/api/internal/auth"
	"radix.local/api/internal/database"
	"radix.local/api/internal/media"
)

const apiPrefix = "/api/v1"

type localHandler struct {
	host    string
	origin  string
	session *auth.LocalSession
	logger  *slog.Logger
}

func LocalHandler(host string, session *auth.LocalSession, assets fs.FS, logger *slog.Logger, store *database.Store, mediaSvc ...*media.Service) http.Handler {
	var svc *media.Service
	if len(mediaSvc) > 0 {
		svc = mediaSvc[0]
	}
	local := localHandler{host: host, origin: "http://" + host, session: session, logger: logger}
	api := chi.NewRouter()
	api.NotFound(func(w http.ResponseWriter, _ *http.Request) { notFound.write(w) })
	api.MethodNotAllowed(func(w http.ResponseWriter, r *http.Request) {
		allowed := allowedMethods(api, r)
		if len(allowed) == 0 {
			notFound.write(w)
			return
		}
		writeMethodNotAllowed(w, allowed...)
	})
	HandlerWithOptions(projectServer{store: store, media: svc}, ChiServerOptions{
		BaseURL:          apiPrefix,
		BaseRouter:       api,
		Middlewares:      []MiddlewareFunc{operationTransport(store != nil, svc != nil)},
		ErrorHandlerFunc: writeBindingError,
	})

	frontend := frontendHandler(assets)
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		securityHeaders(w.Header())
		if r.Host != local.host || r.URL.IsAbs() {
			local.logger.Warn("HTTP-Anfrage abgewiesen", "grund", "host")
			hostDenied.write(w)
			return
		}

		area := "frontend"
		var handler http.Handler = frontend
		switch {
		case inNamespace(r.URL.Path, "/api"):
			area, handler = "api", http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				local.serveAPI(w, r, api)
			})
		case r.URL.Path == "/auth/local":
			area, handler = "bootstrap", http.HandlerFunc(local.bootstrap)
		case inNamespace(r.URL.Path, "/auth"):
			area, handler = "auth", http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) { notFound.write(w) })
		case r.URL.Path == "/healthz":
			area, handler = "health", http.HandlerFunc(health)
		}
		local.serveLogged(w, r, area, handler)
	})
}

func inNamespace(path, namespace string) bool {
	return path == namespace || strings.HasPrefix(path, namespace+"/")
}

func allowedMethods(router *chi.Mux, r *http.Request) []string {
	var methods []string
	for _, method := range []string{http.MethodGet, http.MethodHead, http.MethodPost, http.MethodPut,
		http.MethodPatch, http.MethodDelete, http.MethodOptions} {
		if router.Match(chi.NewRouteContext(), method, r.URL.EscapedPath()) {
			methods = append(methods, method)
		}
	}
	return methods
}

func (l localHandler) serveAPI(w http.ResponseWriter, r *http.Request, api http.Handler) {
	cookies := r.CookiesNamed(auth.CookieName)
	if len(cookies) != 1 {
		sessionRequired.write(w)
		return
	}
	principal, ok := l.session.Authenticate(cookies[0].Value)
	if !ok {
		sessionRequired.write(w)
		return
	}

	// Fetch Metadata also blocks same-site requests from another loopback port.
	// Safe methods do not require Origin, which browsers commonly omit on GET.
	switch r.Method {
	case http.MethodGet, http.MethodHead, http.MethodOptions:
		if !l.validOrigin(r.Header, false) {
			originDenied.write(w)
			return
		}
	default:
		if !l.validOrigin(r.Header, true) {
			originDenied.write(w)
			return
		}
	}
	api.ServeHTTP(w, r.WithContext(auth.WithPrincipal(r.Context(), principal)))
}

func (l localHandler) validOrigin(header http.Header, required bool) bool {
	origins := header.Values("Origin")
	return ((len(origins) == 0 && !required) || (len(origins) == 1 && origins[0] == l.origin)) &&
		optionalHeader(header, "Sec-Fetch-Site", "same-origin", "none")
}

func optionalHeader(header http.Header, name string, allowed ...string) bool {
	values := header.Values(name)
	if len(values) == 0 {
		return true
	}
	if len(values) == 1 {
		for _, value := range allowed {
			if values[0] == value {
				return true
			}
		}
	}
	return false
}

func (l localHandler) bootstrap(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		writeMethodNotAllowed(w, http.MethodGet)
		return
	}
	if !l.validOrigin(r.Header, false) ||
		!optionalHeader(r.Header, "Sec-Fetch-Mode", "navigate") ||
		!optionalHeader(r.Header, "Sec-Fetch-Dest", "document") ||
		len(r.Header.Values("Sec-Purpose")) != 0 || len(r.Header.Values("Purpose")) != 0 {
		originDenied.write(w)
		return
	}
	query, err := url.ParseQuery(r.URL.RawQuery)
	tokens := query["token"]
	if err != nil || len(query) != 1 || len(tokens) != 1 {
		sessionRequired.write(w)
		return
	}
	id, ok := l.session.RedeemLaunch(tokens[0])
	if !ok {
		sessionRequired.write(w)
		return
	}
	http.SetCookie(w, &http.Cookie{
		Name: auth.CookieName, Value: id, Path: "/", HttpOnly: true, SameSite: http.SameSiteStrictMode,
	})
	http.Redirect(w, r, "/", http.StatusSeeOther)
}

func health(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet && r.Method != http.MethodHead {
		writeMethodNotAllowed(w, http.MethodGet, http.MethodHead)
		return
	}
	w.WriteHeader(http.StatusNoContent)
}

func securityHeaders(header http.Header) {
	header.Set("Cache-Control", "no-store")
	header.Set("Content-Security-Policy", "default-src 'self'; script-src 'self'; style-src 'self' 'unsafe-inline'; img-src 'self' data:; font-src 'self'; object-src 'none'; base-uri 'none'; frame-ancestors 'none'; form-action 'self'; worker-src 'none'")
	header.Set("Cross-Origin-Resource-Policy", "same-origin")
	header.Set("Referrer-Policy", "no-referrer")
	header.Set("X-Content-Type-Options", "nosniff")
	header.Set("X-Frame-Options", "DENY")
}

func (l localHandler) serveLogged(w http.ResponseWriter, r *http.Request, area string, handler http.Handler) {
	started := time.Now()
	wrapped := middleware.NewWrapResponseWriter(w, r.ProtoMajor)
	defer func() {
		if recovered := recover(); recovered != nil {
			if recovered == http.ErrAbortHandler {
				panic(recovered)
			}
			l.logger.Error("HTTP-Handler abgebrochen", "bereich", area)
			if wrapped.Status() != 0 {
				panic(http.ErrAbortHandler)
			}
			internalError.write(wrapped)
		}

		level := slog.LevelDebug
		if wrapped.Status() == http.StatusUnauthorized || wrapped.Status() == http.StatusForbidden {
			level = slog.LevelWarn
		}
		l.logger.Log(r.Context(), level, "HTTP-Anfrage", "bereich", area,
			"status", wrapped.Status(), "dauer", time.Since(started))
	}()
	handler.ServeHTTP(wrapped, r)
}
