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

// pendingOperation is attached to matched generated operations after Chi has bound
// transport parameters. It is replaced by the corresponding handler as features land.
func pendingOperation(_ http.Handler) http.Handler {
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
		if r.Method == http.MethodPost || r.Method == http.MethodPut {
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
		operationPending.write(w)
	})
}

func checkPendingBody(w http.ResponseWriter, r *http.Request, upload bool) bool {
	contentType, params, err := mime.ParseMediaType(r.Header.Get("Content-Type"))
	want := "application/json"
	if upload {
		want = "multipart/form-data"
	}
	if err != nil || contentType != want || len(r.Header.Values("Content-Type")) != 1 ||
		len(r.Header.Values("Content-Encoding")) != 0 {
		unsupportedMediaType.write(w)
		return false
	}
	if r.Body == nil || r.Body == http.NoBody {
		invalidRequest.write(w)
		return false
	}
	if upload {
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
