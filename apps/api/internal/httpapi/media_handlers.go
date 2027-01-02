package httpapi

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"io"
	"mime"
	"net/http"
	"net/url"
	"strconv"
	"strings"
	"time"
	"unicode/utf8"

	"radix.local/api/internal/database"
	"radix.local/api/internal/database/schemagen"
	"radix.local/api/internal/media"
	"radix.local/api/internal/storage"
)

const mediaStreamTimeout = 5 * time.Minute

type mediaSummaryJSON struct {
	Id                UuidV7       `json:"id"`
	OriginalFilename  string       `json:"originalFilename"`
	MimeType          MimeType     `json:"mimeType"`
	State             MediaSummaryState `json:"state"`
	CreatedAt         string       `json:"createdAt"`
	ByteSize          *int         `json:"byteSize,omitempty"`
	ChecksumSha256    *string      `json:"checksumSha256,omitempty"`
	Title             *string      `json:"title,omitempty"`
	RightsNote        *string      `json:"rightsNote,omitempty"`
	Origin            *MediaOrigin `json:"origin,omitempty"`
	Width             *int         `json:"width,omitempty"`
	Height            *int         `json:"height,omitempty"`
	PageCount         *int         `json:"pageCount,omitempty"`
	SupersedesMediaId *UuidV7      `json:"supersedesMediaId,omitempty"`
}

type mediaDetailJSON struct {
	Media     mediaSummaryJSON `json:"media"`
	LinkCount int              `json:"linkCount"`
}

func mediaSummaryFromRow(row schemagen.Medium) mediaSummaryJSON {
	origin := MediaOrigin(row.Origin)
	summary := mediaSummaryJSON{
		Id:                row.ID,
		OriginalFilename:  row.OriginalFilename,
		MimeType:          MimeType(row.MimeType),
		State:             MediaSummaryState(row.State),
		CreatedAt:         projectTimestamp(row.CreatedAt),
		ChecksumSha256:    nullableText(row.Checksum),
		Title:             nullableText(row.Title),
		RightsNote:        nullableText(row.RightsNote),
		Origin:            &origin,
		SupersedesMediaId: nullableText(row.SupersedesMediaID),
	}
	if row.ByteSize.Valid && row.ByteSize.Int64 > 0 {
		v := int(row.ByteSize.Int64)
		summary.ByteSize = &v
	}
	if row.Width.Valid && row.Height.Valid {
		w, h := int(row.Width.Int64), int(row.Height.Int64)
		summary.Width = &w
		summary.Height = &h
	}
	if row.PageCount.Valid && row.PageCount.Int64 > 0 {
		p := int(row.PageCount.Int64)
		summary.PageCount = &p
	}
	return summary
}

func (s projectServer) ListMedia(w http.ResponseWriter, r *http.Request, tree TreeId, p ListMediaParams) {
	filters, limit, ok := researchQuery(w, r, p.Limit, "limit", "cursor", "targetKind", "targetId")
	if !ok || !researchPath(w, tree) {
		return
	}
	if (p.TargetId == nil) != (p.TargetKind == nil) || (p.TargetKind != nil && !p.TargetKind.Valid()) {
		invalidRequest.write(w)
		return
	}
	targetKind, targetID := string(valueOr(p.TargetKind, "")), valueOr(p.TargetId, "")
	if p.TargetId != nil && !researchPath(w, targetID) {
		return
	}
	readResearchPage(s, w, r, tree, filters, limit, "id", 0,
		func(ctx context.Context, q *schemagen.Queries, pos database.CursorPosition, size int64) ([]mediaSummaryJSON, error) {
			var rows []schemagen.Medium
			var err error
			if targetKind != "" {
				resolved := targetID
				if targetKind == "person" {
					canonical, rerr := q.ResolvePerson(ctx, schemagen.ResolvePersonParams{ProjectID: tree, PersonID: targetID})
					if rerr != nil {
						return nil, absent(rerr)
					}
					resolved = canonical
				} else {
					found, ferr := q.CheckResearchAnchor(ctx, schemagen.CheckResearchAnchorParams{
						ProjectID: tree, SubjectKind: targetKind, SubjectID: targetID,
					})
					if ferr != nil {
						return nil, ferr
					}
					if !found {
						return nil, database.ErrNotFound
					}
				}
				rows, err = q.PageLinkedMedia(ctx, schemagen.PageLinkedMediaParams{
					TargetKind: targetKind, ProjectID: tree, TargetID: textField(resolved),
					AfterID: pos.ID, PageSize: size,
				})
			} else {
				rows, err = q.PageMedia(ctx, schemagen.PageMediaParams{
					ProjectID: tree, AfterID: pos.ID, PageSize: size,
				})
			}
			if err != nil {
				return nil, err
			}
			items := make([]mediaSummaryJSON, 0, len(rows))
			for _, row := range rows {
				items = append(items, mediaSummaryFromRow(row))
			}
			return items, nil
		}, func(item mediaSummaryJSON) database.CursorPosition { return database.CursorPosition{ID: item.Id} })
}

func (s projectServer) UploadMedia(w http.ResponseWriter, r *http.Request, tree TreeId, p UploadMediaParams) {
	if !projectPath(w, r, tree) || !projectRevision(w, r) {
		return
	}
	if s.media == nil {
		operationPending.write(w)
		return
	}

	// Phase 0 preflight (ADR 0014 §3.1): enforce project isolation, Editor role,
	// Operation-Id scope, and fail-fast revision before touching the upload spool or parsers.
	if err := s.store.PreflightMediaPublish(r.Context(), tree, projectActor(r), p.OperationId, "uploadMedia", &p.IfProjectRevision); err != nil {
		writeOperationError(w, err)
		return
	}

	// Route-specific bounded read AND write deadlines so legitimate up-to-50 MiB uploads
	// (including Phase-2 S3 transfer time) do not trip the global 30s/45s JSON timeouts.
	rc := http.NewResponseController(w)
	deadline := time.Now().Add(mediaStreamTimeout)
	_ = rc.SetReadDeadline(deadline)
	_ = rc.SetWriteDeadline(deadline)

	mr, err := r.MultipartReader()
	if err != nil {
		invalidRequest.write(w)
		return
	}

	var (
		spoolFile    *media.SpoolFile
		rawFilename  string
		declaredMIME string
		title        *string
		rightsNote   *string
		sawFile      bool
		sawTitle     bool
		sawRights    bool
	)
	defer func() {
		if spoolFile != nil {
			_ = spoolFile.Close()
		}
	}()

	for {
		part, err := mr.NextPart()
		if errors.Is(err, io.EOF) {
			break
		}
		if err != nil {
			writeBodyError(w, err)
			return
		}
		name := part.FormName()
		switch name {
		case "file":
			if sawFile {
				_ = part.Close()
				invalidRequest.write(w)
				return
			}
			sawFile = true
			rawFilename = part.FileName()
			declaredMIME = part.Header.Get("Content-Type")
			sf, aerr := s.media.Spool().Acquire(r.Context(), part, media.MaxFileBytes)
			_ = part.Close()
			if aerr != nil {
				writeOperationError(w, aerr)
				return
			}
			spoolFile = sf
		case "title":
			if sawTitle {
				_ = part.Close()
				invalidRequest.write(w)
				return
			}
			sawTitle = true
			val, verr := readFormTextPart(part, 120)
			_ = part.Close()
			if verr != nil {
				writeOperationError(w, verr)
				return
			}
			title = &val
		case "rightsNote":
			if sawRights {
				_ = part.Close()
				invalidRequest.write(w)
				return
			}
			sawRights = true
			val, verr := readFormTextPart(part, 4000)
			_ = part.Close()
			if verr != nil {
				writeOperationError(w, verr)
				return
			}
			rightsNote = &val
		default:
			_ = part.Close()
			invalidRequest.write(w)
			return
		}
	}

	if !sawFile || spoolFile == nil {
		invalidRequest.write(w)
		return
	}
	sanitizedName, err := media.SanitizeFilename(rawFilename)
	if err != nil {
		writeOperationError(w, err)
		return
	}
	if title != nil && strings.TrimSpace(*title) == "" {
		writeOperationError(w, researchValidation("Medientitel benötigt sichtbare Zeichen"))
		return
	}
	if rightsNote != nil && strings.TrimSpace(*rightsNote) == "" {
		writeOperationError(w, researchValidation("Rechtehinweis benötigt sichtbare Zeichen"))
		return
	}

	meta, err := media.InspectFile(spoolFile.File, spoolFile.Size, declaredMIME)
	if err != nil {
		writeOperationError(w, err)
		return
	}
	meta.SHA256 = spoolFile.SHA256

	result, err := s.media.Publish(r.Context(), media.PublishInput{
		ProjectID:        tree,
		ActorID:          projectActor(r),
		OperationID:      p.OperationId,
		ExpectedRevision: p.IfProjectRevision,
		Route:            r.URL.Path,
		OriginalFilename: sanitizedName,
		Title:            title,
		RightsNote:       rightsNote,
		Metadata:         meta,
		Spool:            spoolFile,
	})
	writeProjectResult(w, result, err)
}

func readFormTextPart(r io.Reader, maxRunes int) (string, error) {
	// Cap raw byte read generously for multi-byte UTF-8 (max 4 bytes/rune + 1).
	limit := int64(maxRunes*4 + 4)
	data, err := io.ReadAll(io.LimitReader(r, limit+1))
	if err != nil {
		var maxBytesErr *http.MaxBytesError
		if errors.As(err, &maxBytesErr) {
			return "", media.ErrPayloadTooLarge
		}
		return "", database.ErrInvalidCommand
	}
	if int64(len(data)) > limit || !utf8.Valid(data) {
		return "", database.ErrInvalidCommand
	}
	text := string(data)
	if text == "" || strings.ContainsRune(text, 0) || utf8.RuneCountInString(text) > maxRunes {
		return "", database.ErrInvalidCommand
	}
	return text, nil
}

func (s projectServer) GetMedia(w http.ResponseWriter, r *http.Request, tree TreeId, id MediaId) {
	if !projectPath(w, r, tree) || !researchPath(w, id) {
		return
	}
	s.readResearch(w, r, tree, func(ctx context.Context, q *schemagen.Queries, _ database.Snapshot) (any, error) {
		row, err := q.MediaRecord(ctx, schemagen.MediaRecordParams{ProjectID: tree, ID: id})
		if err != nil {
			return nil, absent(err)
		}
		linkCount, err := q.MediaLinkCount(ctx, schemagen.MediaLinkCountParams{ProjectID: tree, LinkedMediaID: id})
		if err != nil {
			return nil, err
		}
		return mediaDetailJSON{
			Media:     mediaSummaryFromRow(row),
			LinkCount: int(linkCount),
		}, nil
	})
}

func (s projectServer) UpdateMedia(w http.ResponseWriter, r *http.Request, tree TreeId, id MediaId, p UpdateMediaParams) {
	if !researchPath(w, id) {
		return
	}
	body, raw, ok := readResearchBody[MediaEdit](w, r, "MediaEdit")
	if !ok {
		return
	}
	s.writeResearch(w, r, tree, "updateMedia", p.OperationId, p.IfProjectRevision, raw, "", func(m *researchWrite) error {
		if _, err := m.q.MediaRecord(m.ctx, schemagen.MediaRecordParams{ProjectID: tree, ID: id}); err != nil {
			return absent(err)
		}
		if body.Title != nil && strings.TrimSpace(*body.Title) == "" {
			return researchValidation("Medientitel benötigt sichtbare Zeichen")
		}
		if body.RightsNote != nil && strings.TrimSpace(*body.RightsNote) == "" {
			return researchValidation("Rechtehinweis benötigt sichtbare Zeichen")
		}
		if err := m.q.ReplaceMediaMetadata(m.ctx, schemagen.ReplaceMediaMetadataParams{
			Title:      textField(valueOr(body.Title, "")),
			RightsNote: textField(valueOr(body.RightsNote, "")),
			ProjectID:  tree,
			ID:         id,
		}); err != nil {
			return err
		}
		m.affected("media", id)
		return nil
	})
}

func (s projectServer) DeleteMedia(w http.ResponseWriter, r *http.Request, tree TreeId, id MediaId, p DeleteMediaParams) {
	if !projectPath(w, r, tree) || !researchPath(w, id) || !projectRevision(w, r) {
		return
	}
	if s.media == nil {
		operationPending.write(w)
		return
	}
	var journalID string
	result, err := s.store.WithProjectWrite(r.Context(), database.WriteCommand{
		ProjectID:        tree,
		ActorID:          projectActor(r),
		MinimumRole:      database.Editor,
		ExpectedRevision: &p.IfProjectRevision,
		OperationID:      p.OperationId,
		Action:           "deleteMedia",
		Request:          database.CommandRequest{Method: r.Method, Route: r.URL.Path},
	}, func(ctx context.Context, q *schemagen.Queries, _ database.Snapshot) (database.Change, error) {
		row, err := q.MediaRecord(ctx, schemagen.MediaRecordParams{ProjectID: tree, ID: id})
		if err != nil {
			return database.Change{}, absent(err)
		}
		deps, err := q.MediaDependencies(ctx, schemagen.MediaDependenciesParams{ProjectID: tree, MediaID: id})
		if err != nil {
			return database.Change{}, err
		}
		if len(deps) != 0 {
			refs := make([]ResourceRef, 0, len(deps))
			for _, d := range deps {
				refs = append(refs, ResourceRef{Kind: ObjectKind(d.Kind), Id: d.ID})
			}
			return database.Change{}, blockedResearchDelete(refs)
		}
		if err := q.RemoveMedia(ctx, schemagen.RemoveMediaParams{ProjectID: tree, ID: id}); err != nil {
			return database.Change{}, err
		}
		jid, err := media.ScheduleDeleteObject(ctx, q, tree, id, row.StoragePath, time.Now().UnixMilli())
		if err != nil {
			return database.Change{}, err
		}
		journalID = jid
		return database.Change{Affected: []database.ObjectRef{{Kind: "media", ID: id}}}, nil
	})
	if err == nil && journalID != "" {
		s.media.DrainJournalEntry(r.Context(), journalID)
	}
	writeProjectResult(w, result, err)
}

func (s projectServer) HeadMedia(w http.ResponseWriter, r *http.Request, tree TreeId, id MediaId) {
	s.serveMediaContent(w, r, tree, id, true)
}

func (s projectServer) DownloadMedia(w http.ResponseWriter, r *http.Request, tree TreeId, id MediaId, _ DownloadMediaParams) {
	s.serveMediaContent(w, r, tree, id, false)
}

func (s projectServer) serveMediaContent(w http.ResponseWriter, r *http.Request, tree TreeId, id MediaId, headOnly bool) {
	if !projectPath(w, r, tree) || !researchPath(w, id) {
		return
	}
	if s.media == nil {
		operationPending.write(w)
		return
	}

	var (
		row      schemagen.Medium
		revision int64
	)
	err := s.store.WithProjectRead(r.Context(), tree, projectActor(r), database.Viewer,
		func(ctx context.Context, q *schemagen.Queries, snap database.Snapshot) error {
			revision = snap.Revision
			var rerr error
			row, rerr = q.MediaRecord(ctx, schemagen.MediaRecordParams{ProjectID: tree, ID: id})
			return absent(rerr)
		})
	if err != nil {
		writeOperationError(w, err)
		return
	}
	if row.State != "available" {
		writeOperationError(w, media.ErrMediaUnavailable)
		return
	}

	rc := http.NewResponseController(w)
	_ = rc.SetWriteDeadline(time.Now().Add(mediaStreamTimeout))

	if headOnly {
		info, err := s.media.BlobStore().Stat(r.Context(), row.StoragePath)
		if errors.Is(err, storage.ErrNotFound) {
			writeOperationError(w, media.ErrMediaUnavailable)
			return
		}
		if err != nil {
			writeOperationError(w, err)
			return
		}
		setMediaContentHeaders(w.Header(), row, revision, info.Size)
		w.WriteHeader(http.StatusOK)
		return
	}

	rangeHeader := strings.TrimSpace(r.Header.Get("Range"))
	if len(r.Header.Values("Range")) > 1 {
		// Reject ambiguous duplicate Range headers consistently as 416.
		s.writeRangeNotSatisfiable(w, r, row.StoragePath)
		return
	}

	if rangeHeader != "" {
		parsed, mode := parseHTTPByteRange(rangeHeader)
		switch mode {
		case rangeInvalid:
			s.writeRangeNotSatisfiable(w, r, row.StoragePath)
			return
		case rangeMulti:
			// Per RFC 9110 §14.2, ignore multi-range requests and return the full 200 representation
			// to avoid multipart/byteranges complexity and range-amplification DoS.
		case rangeSingle:
			var stream storage.ObjectStream
			if parsed.suffix {
				info, serr := s.media.BlobStore().Stat(r.Context(), row.StoragePath)
				if errors.Is(serr, storage.ErrNotFound) {
					writeOperationError(w, media.ErrMediaUnavailable)
					return
				}
				if serr != nil {
					writeOperationError(w, serr)
					return
				}
				if info.Size <= 0 || parsed.suffixLen <= 0 {
					writeRange416(w, info.Size)
					return
				}
				start := info.Size - parsed.suffixLen
				if start < 0 {
					start = 0
				}
				stream, err = s.media.BlobStore().OpenRange(r.Context(), row.StoragePath, storage.ByteRange{Start: start, End: info.Size - 1})
			} else {
				stream, err = s.media.BlobStore().OpenRange(r.Context(), row.StoragePath, storage.ByteRange{Start: parsed.start, End: parsed.end})
			}
			if errors.Is(err, storage.ErrNotFound) {
				writeOperationError(w, media.ErrMediaUnavailable)
				return
			}
			if errors.Is(err, storage.ErrInvalidRange) {
				s.writeRangeNotSatisfiable(w, r, row.StoragePath)
				return
			}
			if err != nil {
				writeOperationError(w, err)
				return
			}
			defer stream.Body.Close()

			endByte := stream.RangeStart + stream.RangeLength - 1
			setMediaContentHeaders(w.Header(), row, revision, stream.RangeLength)
			w.Header().Set("Content-Range", fmt.Sprintf("bytes %d-%d/%d", stream.RangeStart, endByte, stream.TotalSize))
			w.WriteHeader(http.StatusPartialContent)
			_, _ = storage.CopyWithContext(r.Context(), w, stream.Body)
			return
		}
	}

	stream, err := s.media.BlobStore().Open(r.Context(), row.StoragePath)
	if errors.Is(err, storage.ErrNotFound) {
		writeOperationError(w, media.ErrMediaUnavailable)
		return
	}
	if err != nil {
		writeOperationError(w, err)
		return
	}
	defer stream.Body.Close()

	setMediaContentHeaders(w.Header(), row, revision, stream.TotalSize)
	w.WriteHeader(http.StatusOK)
	_, _ = storage.CopyWithContext(r.Context(), w, stream.Body)
}

func (s projectServer) writeRangeNotSatisfiable(w http.ResponseWriter, r *http.Request, objectKey string) {
	info, err := s.media.BlobStore().Stat(r.Context(), objectKey)
	if errors.Is(err, storage.ErrNotFound) {
		writeOperationError(w, media.ErrMediaUnavailable)
		return
	}
	if err != nil {
		writeOperationError(w, err)
		return
	}
	writeRange416(w, info.Size)
}

func writeRange416(w http.ResponseWriter, totalSize int64) {
	w.Header().Set("Content-Range", fmt.Sprintf("bytes */%d", totalSize))
	problem{
		status: http.StatusRequestedRangeNotSatisfiable,
		code:   ProblemCodeRangeNotSatisfiable,
		title:  "Angeforderter Bytebereich ist nicht erfüllbar",
	}.write(w)
}

func setMediaContentHeaders(header http.Header, row schemagen.Medium, revision, contentLength int64) {
	header.Set("Content-Type", row.MimeType)
	header.Set("Content-Disposition", media.FormatAttachmentDisposition(row.OriginalFilename))
	header.Set("X-Content-Type-Options", "nosniff")
	header.Set("Cache-Control", "no-store")
	header.Set("Cross-Origin-Resource-Policy", "same-origin")
	header.Set("Accept-Ranges", "bytes")
	header.Set("Content-Length", strconv.FormatInt(contentLength, 10))
	header.Set("Project-Revision", strconv.FormatInt(revision, 10))
}

type rangeParseMode uint8

const (
	rangeInvalid rangeParseMode = iota
	rangeSingle
	rangeMulti
)

type parsedByteRange struct {
	start     int64
	end       int64 // inclusive, or -1 for open-ended
	suffix    bool
	suffixLen int64
}

func parseHTTPByteRange(header string) (parsedByteRange, rangeParseMode) {
	if !strings.HasPrefix(header, "bytes=") {
		return parsedByteRange{}, rangeInvalid
	}
	spec := strings.TrimSpace(strings.TrimPrefix(header, "bytes="))
	if spec == "" {
		return parsedByteRange{}, rangeInvalid
	}
	parts := strings.Split(spec, ",")
	if len(parts) > 1 {
		// Validate that each comma-separated part has a plausible range shape; reject nonsense
		// as invalid, otherwise treat valid multi-range specs as rangeMulti (serve 200 OK).
		for _, part := range parts {
			if _, ok := parseSingleRangeSpec(strings.TrimSpace(part)); !ok {
				return parsedByteRange{}, rangeInvalid
			}
		}
		return parsedByteRange{}, rangeMulti
	}
	rng, ok := parseSingleRangeSpec(spec)
	if !ok {
		return parsedByteRange{}, rangeInvalid
	}
	return rng, rangeSingle
}

func parseSingleRangeSpec(spec string) (parsedByteRange, bool) {
	startStr, endStr, hasDash := strings.Cut(spec, "-")
	if !hasDash {
		return parsedByteRange{}, false
	}
	startStr = strings.TrimSpace(startStr)
	endStr = strings.TrimSpace(endStr)
	if startStr == "" {
		// Suffix byte range: "-<suffixLen>"
		if endStr == "" || !allDigits(endStr) {
			return parsedByteRange{}, false
		}
		n, err := strconv.ParseInt(endStr, 10, 64)
		if err != nil || n <= 0 {
			return parsedByteRange{}, false
		}
		return parsedByteRange{suffix: true, suffixLen: n}, true
	}
	if !allDigits(startStr) {
		return parsedByteRange{}, false
	}
	start, err := strconv.ParseInt(startStr, 10, 64)
	if err != nil || start < 0 {
		return parsedByteRange{}, false
	}
	if endStr == "" {
		return parsedByteRange{start: start, end: -1}, true
	}
	if !allDigits(endStr) {
		return parsedByteRange{}, false
	}
	end, err := strconv.ParseInt(endStr, 10, 64)
	if err != nil || end < start {
		return parsedByteRange{}, false
	}
	return parsedByteRange{start: start, end: end}, true
}

func allDigits(s string) bool {
	if s == "" {
		return false
	}
	for i := 0; i < len(s); i++ {
		if s[i] < '0' || s[i] > '9' {
			return false
		}
	}
	return true
}

func (s projectServer) ListMediaLinks(w http.ResponseWriter, r *http.Request, tree TreeId, id MediaId, p ListMediaLinksParams) {
	filters, limit, ok := researchQuery(w, r, p.Limit, "limit", "cursor")
	if !ok || !researchPath(w, tree, id) {
		return
	}
	readResearchPage(s, w, r, tree, filters, limit, "targetKind,targetId,segment", 2,
		func(ctx context.Context, q *schemagen.Queries, pos database.CursorPosition, size int64) ([]MediaLink, error) {
			if _, err := q.MediaRecord(ctx, schemagen.MediaRecordParams{ProjectID: tree, ID: id}); err != nil {
				return nil, absent(err)
			}
			afterTarget, afterSegment := "", ""
			if pos.ID != "" {
				afterTarget = pos.Values[0] + ":" + pos.ID
				afterSegment = pos.Values[1]
			}
			rows, err := q.PageMediaLinks(ctx, schemagen.PageMediaLinksParams{
				ProjectID: tree, MediaID: id, AfterTarget: sql.NullString{String: afterTarget, Valid: true}, AfterSegment: afterSegment, PageSize: size,
			})
			if err != nil {
				return nil, err
			}
			items := make([]MediaLink, 0, len(rows))
			for _, row := range rows {
				kind, target, _ := strings.Cut(row.TargetKey, ":")
				item := MediaLink{
					Target: MediaTarget{Kind: MediaTargetKind(kind), Id: target},
					Label:  nullableText(row.Label),
				}
				if row.Segment != "" {
					seg := row.Segment
					item.Segment = &seg
				}
				if row.PageStart.Valid {
					ps := int(row.PageStart.Int64)
					item.PageStart = &ps
				}
				if row.PageEnd.Valid {
					pe := int(row.PageEnd.Int64)
					item.PageEnd = &pe
				}
				if kind == "person" {
					primary := row.IsPrimary != 0
					item.IsPrimary = &primary
				}
				items = append(items, item)
			}
			return items, nil
		}, func(item MediaLink) database.CursorPosition {
			return database.CursorPosition{
				ID:     item.Target.Id,
				Values: []string{string(item.Target.Kind), valueOr(item.Segment, "")},
			}
		})
}

func mediaLinkSegment(w http.ResponseWriter, r *http.Request, targetKind MediaTargetKind, segment *Segment) (url.Values, string, bool) {
	values, err := url.ParseQuery(r.URL.RawQuery)
	if err != nil {
		invalidRequest.write(w)
		return nil, "", false
	}
	for key, entries := range values {
		if key != "segment" || len(entries) != 1 || entries[0] == "" {
			invalidRequest.write(w)
			return nil, "", false
		}
	}
	seg := valueOr(segment, "")
	if seg == "" {
		return values, "", true
	}
	if targetKind != MediaTargetKindCitation {
		invalidRequest.write(w)
		return nil, "", false
	}
	if !utf8.ValidString(seg) || strings.ContainsRune(seg, 0) || utf8.RuneCountInString(seg) > 120 {
		invalidRequest.write(w)
		return nil, "", false
	}
	if strings.TrimSpace(seg) == "" {
		writeOperationError(w, researchValidation("Segmentangabe benötigt sichtbare Zeichen"))
		return nil, "", false
	}
	return values, seg, true
}

func (s projectServer) SetMediaLink(w http.ResponseWriter, r *http.Request, tree TreeId, id MediaId, rawTargetKind SetMediaLinkParamsTargetKind, targetId TargetId, p SetMediaLinkParams) {
	if !researchPath(w, tree, id, targetId) || !projectRevision(w, r) {
		return
	}
	targetKind := MediaTargetKind(rawTargetKind)
	if !targetKind.Valid() {
		invalidRequest.write(w)
		return
	}
	query, segment, ok := mediaLinkSegment(w, r, targetKind, p.Segment)
	if !ok {
		return
	}
	body, raw, ok := readResearchBody[MediaLinkInput](w, r, "MediaLinkInput")
	if !ok {
		return
	}

	result, err := s.store.WithProjectWrite(r.Context(), database.WriteCommand{
		ProjectID:        tree,
		ActorID:          projectActor(r),
		MinimumRole:      database.Editor,
		ExpectedRevision: &p.IfProjectRevision,
		OperationID:      p.OperationId,
		Action:           "setMediaLink",
		Request:          database.CommandRequest{Method: r.Method, Route: r.URL.Path, Query: query, Payload: raw},
	}, func(ctx context.Context, q *schemagen.Queries, _ database.Snapshot) (database.Change, error) {
		m := researchWrite{ctx: ctx, q: q, project: tree, now: time.Now().UnixMilli()}
		row, err := q.MediaRecord(ctx, schemagen.MediaRecordParams{ProjectID: tree, ID: id})
		if err != nil {
			return database.Change{}, absent(err)
		}
		if err := m.checkAnchor(string(targetKind), targetId); err != nil {
			return database.Change{}, err
		}
		if body.Label != nil && strings.TrimSpace(*body.Label) == "" {
			return database.Change{}, researchValidation("Linkbezeichnung benötigt sichtbare Zeichen")
		}
		if body.PageEnd != nil && body.PageStart == nil {
			return database.Change{}, researchValidation("pageEnd erfordert die Angabe von pageStart")
		}
		if body.PageStart != nil {
			if body.PageEnd != nil && *body.PageEnd < *body.PageStart {
				return database.Change{}, researchValidation("pageEnd darf nicht kleiner als pageStart sein")
			}
			if targetKind != MediaTargetKindCitation && targetKind != MediaTargetKindSource && targetKind != MediaTargetKindEvent {
				return database.Change{}, researchValidation("PDF-Seitenbereiche sind nur bei Quellen-, Fundstellen- und Ereignisverknüpfungen zulässig")
			}
			if row.MimeType != "application/pdf" {
				return database.Change{}, researchValidation("Digitale Seitenbereiche sind nur für PDF-Dokumente zulässig")
			}
			if row.PageCount.Valid {
				if int64(*body.PageStart) > row.PageCount.Int64 || (body.PageEnd != nil && int64(*body.PageEnd) > row.PageCount.Int64) {
					return database.Change{}, researchValidation("Angegebener Seitenbereich überschreitet die ermittelte PDF-Seitenanzahl")
				}
			}
		}
		var isPrimary int64
		if body.IsPrimary != nil {
			if targetKind != MediaTargetKindPerson {
				return database.Change{}, researchValidation("isPrimary ist nur für Personenverknüpfungen zulässig")
			}
			if *body.IsPrimary {
				if !media.IsImageMIME(row.MimeType) {
					return database.Change{}, researchValidation("Nur unterstützte Bildmedien können als primäres Personenporträt gewählt werden")
				}
				if row.State != "available" {
					return database.Change{}, media.ErrMediaUnavailable
				}
				isPrimary = 1
				if err := q.ClearPersonPrimaryPortrait(ctx, schemagen.ClearPersonPrimaryPortraitParams{
					ProjectID: tree, PersonID: textField(targetId),
				}); err != nil {
					return database.Change{}, err
				}
			}
		}

		linkID, err := newResearchID()
		if err != nil {
			return database.Change{}, err
		}
		var pageStart, pageEnd sql.NullInt64
		if body.PageStart != nil {
			pageStart = sql.NullInt64{Int64: int64(*body.PageStart), Valid: true}
		}
		if body.PageEnd != nil {
			pageEnd = sql.NullInt64{Int64: int64(*body.PageEnd), Valid: true}
		}
		if err := q.UpsertMediaLink(ctx, schemagen.UpsertMediaLinkParams{
			ProjectID:  tree,
			ID:         linkID,
			MediaID:    id,
			Segment:    segment,
			Label:      textField(valueOr(body.Label, "")),
			PageStart:  pageStart,
			PageEnd:    pageEnd,
			IsPrimary:  isPrimary,
			TargetKind: string(targetKind),
			TargetID:   targetId,
		}); err != nil {
			return database.Change{}, err
		}
		m.affected("media", id)
		m.affected(string(targetKind), targetId)
		return m.change, nil
	})
	writeProjectResult(w, result, err)
}

func (s projectServer) RemoveMediaLink(w http.ResponseWriter, r *http.Request, tree TreeId, id MediaId, rawTargetKind RemoveMediaLinkParamsTargetKind, targetId TargetId, p RemoveMediaLinkParams) {
	if !researchPath(w, tree, id, targetId) || !projectRevision(w, r) {
		return
	}
	targetKind := MediaTargetKind(rawTargetKind)
	if !targetKind.Valid() {
		invalidRequest.write(w)
		return
	}
	query, segment, ok := mediaLinkSegment(w, r, targetKind, p.Segment)
	if !ok {
		return
	}

	result, err := s.store.WithProjectWrite(r.Context(), database.WriteCommand{
		ProjectID:        tree,
		ActorID:          projectActor(r),
		MinimumRole:      database.Editor,
		ExpectedRevision: &p.IfProjectRevision,
		OperationID:      p.OperationId,
		Action:           "removeMediaLink",
		Request:          database.CommandRequest{Method: r.Method, Route: r.URL.Path, Query: query},
	}, func(ctx context.Context, q *schemagen.Queries, _ database.Snapshot) (database.Change, error) {
		m := researchWrite{ctx: ctx, q: q, project: tree, now: time.Now().UnixMilli()}
		if _, err := q.MediaRecord(ctx, schemagen.MediaRecordParams{ProjectID: tree, ID: id}); err != nil {
			return database.Change{}, absent(err)
		}
		if targetKind == MediaTargetKindPerson {
			if canonical, err := q.ResolvePerson(ctx, schemagen.ResolvePersonParams{ProjectID: tree, PersonID: targetId}); err == nil && canonical != targetId {
				return database.Change{}, researchConflict(ProblemCodePersonMerged, "Die angefragte Personen-ID wurde zusammengeführt")
			}
		}
		removed, err := q.RemoveMediaLink(ctx, schemagen.RemoveMediaLinkParams{
			ProjectID: tree,
			MediaID:   id,
			TargetKey: textField(string(targetKind) + ":" + targetId),
			Segment:   segment,
		})
		if err != nil {
			return database.Change{}, err
		}
		if removed != 1 {
			return database.Change{}, database.ErrNotFound
		}
		m.affected("media", id)
		m.affected(string(targetKind), targetId)
		return m.change, nil
	})
	writeProjectResult(w, result, err)
}

func validMultipartHeader(w http.ResponseWriter, r *http.Request) bool {
	contentType, params, err := mime.ParseMediaType(r.Header.Get("Content-Type"))
	if err != nil || contentType != "multipart/form-data" || len(r.Header.Values("Content-Type")) != 1 ||
		len(r.Header.Values("Content-Encoding")) != 0 {
		unsupportedMediaType.write(w)
		return false
	}
	if params["boundary"] == "" || r.Body == nil || r.Body == http.NoBody {
		invalidRequest.write(w)
		return false
	}
	return true
}
