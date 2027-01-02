package httpapi

import (
	"bytes"
	"encoding/json"
	"errors"
	"io"
	"mime"
	"net/http"
)

const (
	jsonLimit  = 512 << 10
	mediaLimit = 51 << 20
)

// operationTransport applies size and format checks to matched generated routes.
func operationTransport(projectsEnabled, mediaEnabled bool) MiddlewareFunc {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			upload := r.Method == http.MethodPost && r.Pattern == apiPrefix+"/trees/{treeId}/media"
			limit := int64(jsonLimit)
			if upload {
				limit = mediaLimit
			}
			if r.ContentLength > limit {
				bodyTooLarge.write(w)
				return
			}
			if r.Body != nil && r.Body != http.NoBody {
				r.Body = http.MaxBytesReader(w, r.Body, limit)
				defer r.Body.Close()
			}
			active := projectsEnabled && productionRoute(r.Pattern, mediaEnabled)
			if r.Method == http.MethodPost || r.Method == http.MethodPut {
				if active {
					if upload {
						if validMultipartHeader(w, r) {
							next.ServeHTTP(w, r)
						}
						return
					}
					if validOperationBody(w, r, "application/json") {
						next.ServeHTTP(w, r)
					}
					return
				}
				if !checkPendingBody(w, r, upload) {
					return
				}
			} else if r.Body != nil && r.Body != http.NoBody {
				if _, err := io.Copy(io.Discard, r.Body); err != nil {
					writeBodyError(w, err)
					return
				}
				invalidRequest.write(w)
				return
			}
			if active {
				next.ServeHTTP(w, r)
				return
			}
			operationPending.write(w)
		})
	}
}

func productionRoute(pattern string, mediaEnabled bool) bool {
	switch pattern {
	case apiPrefix + "/trees/{treeId}/media",
		apiPrefix + "/trees/{treeId}/media/{mediaId}",
		apiPrefix + "/trees/{treeId}/media/{mediaId}/content",
		apiPrefix + "/trees/{treeId}/media/{mediaId}/links",
		apiPrefix + "/trees/{treeId}/media/{mediaId}/links/{targetKind}/{targetId}":
		return mediaEnabled
	case apiPrefix + "/trees",
		apiPrefix + "/trees/{treeId}",
		apiPrefix + "/trees/{treeId}/graph",
		apiPrefix + "/trees/{treeId}/search",
		apiPrefix + "/trees/{treeId}/persons",
		apiPrefix + "/trees/{treeId}/persons/{personId}",
		apiPrefix + "/trees/{treeId}/persons/{personId}/changes",
		apiPrefix + "/trees/{treeId}/persons/{personId}/display-name",
		apiPrefix + "/trees/{treeId}/persons/{personId}/families",
		apiPrefix + "/trees/{treeId}/persons/{personId}/siblings",
		apiPrefix + "/trees/{treeId}/families",
		apiPrefix + "/trees/{treeId}/families/{familyId}",
		apiPrefix + "/trees/{treeId}/families/{familyId}/changes",
		apiPrefix + "/trees/{treeId}/families/{familyId}/memberships",
		apiPrefix + "/trees/{treeId}/families/{familyId}/parentages",
		apiPrefix + "/trees/{treeId}/families/{familyId}/episodes",
		apiPrefix + "/trees/{treeId}/families/{familyId}/episodes/{episodeId}",
		apiPrefix + "/trees/{treeId}/questions",
		apiPrefix + "/trees/{treeId}/questions/{questionId}",
		apiPrefix + "/trees/{treeId}/questions/{questionId}/assertions",
		apiPrefix + "/trees/{treeId}/assertions/{assertionId}",
		apiPrefix + "/trees/{treeId}/persons/{personId}/timeline",
		apiPrefix + "/trees/{treeId}/events",
		apiPrefix + "/trees/{treeId}/events/{eventId}",
		apiPrefix + "/trees/{treeId}/places",
		apiPrefix + "/trees/{treeId}/places/{placeId}",
		apiPrefix + "/trees/{treeId}/places/{placeId}/names",
		apiPrefix + "/trees/{treeId}/places/{placeId}/names/{placeNameId}",
		apiPrefix + "/trees/{treeId}/places/{placeId}/display-name",
		apiPrefix + "/trees/{treeId}/preferences",
		apiPrefix + "/trees/{treeId}/sources",
		apiPrefix + "/trees/{treeId}/sources/{sourceId}",
		apiPrefix + "/trees/{treeId}/citations",
		apiPrefix + "/trees/{treeId}/citations/{citationId}",
		apiPrefix + "/trees/{treeId}/citations/{citationId}/transcriptions",
		apiPrefix + "/trees/{treeId}/citations/{citationId}/transcriptions/{transcriptionId}",
		apiPrefix + "/trees/{treeId}/assertions/{assertionId}/evidence",
		apiPrefix + "/trees/{treeId}/assertions/{assertionId}/evidence/{citationId}",
		apiPrefix + "/trees/{treeId}/citations/{citationId}/evidence",
		apiPrefix + "/trees/{treeId}/citations/{citationId}/context",
		apiPrefix + "/trees/{treeId}/citations/{citationId}/context/{targetKind}/{targetId}",
		apiPrefix + "/trees/{treeId}/persons/{personId}/citations",
		apiPrefix + "/trees/{treeId}/notes",
		apiPrefix + "/trees/{treeId}/notes/{noteId}":
		return true
	default:
		return false
	}
}

func validOperationBody(w http.ResponseWriter, r *http.Request, want string) bool {
	contentType, _, err := mime.ParseMediaType(r.Header.Get("Content-Type"))
	if err != nil || contentType != want || len(r.Header.Values("Content-Type")) != 1 ||
		len(r.Header.Values("Content-Encoding")) != 0 {
		unsupportedMediaType.write(w)
		return false
	}
	if r.Body == nil || r.Body == http.NoBody {
		invalidRequest.write(w)
		return false
	}
	return true
}

func checkPendingBody(w http.ResponseWriter, r *http.Request, upload bool) bool {
	want := "application/json"
	if upload {
		want = "multipart/form-data"
	}
	if !validOperationBody(w, r, want) {
		return false
	}
	if upload {
		_, params, _ := mime.ParseMediaType(r.Header.Get("Content-Type"))
		if params["boundary"] == "" {
			invalidRequest.write(w)
			return false
		}
		// During this stage we only enforce the transport limit. The media handler
		// will stream and validate multipart parts before accepting any upload.
		if _, err := io.Copy(io.Discard, r.Body); err != nil {
			writeBodyError(w, err)
			return false
		}
		return true
	}
	data, err := io.ReadAll(r.Body)
	if err != nil {
		writeBodyError(w, err)
		return false
	}
	data = bytes.TrimSpace(data)
	if len(data) == 0 || data[0] != '{' || !json.Valid(data) {
		invalidRequest.write(w)
		return false
	}
	return true
}

func writeBodyError(w http.ResponseWriter, err error) {
	var sizeError *http.MaxBytesError
	if errors.As(err, &sizeError) {
		bodyTooLarge.write(w)
		return
	}
	invalidRequest.write(w)
}
