package media

import (
	"bytes"
	"encoding/binary"
	"errors"
	"image/jpeg"
	"image/png"
	"io"
	"mime"
	"net/http"
	"os"
	"path"
	"regexp"
	"strconv"
	"strings"
	"unicode/utf8"
)

const (
	// MaxFileBytes is the authoritative maximum original media file size (50 MiB).
	MaxFileBytes int64 = 50 << 20
	// MaxImageDimension bounds single-axis image dimensions against decompression bombs.
	MaxImageDimension = 25000
	// MaxImagePixels bounds total decoded pixel count (100 MP).
	MaxImagePixels int64 = 100_000_000
	// maxTIFFIFDs prevents cyclic or pathological IFD chains.
	maxTIFFIFDs = 64
	// maxFilenameRunes matches the OpenAPI contract limit for originalFilename.
	maxFilenameRunes = 255
)

var (
	ErrUnsupportedMediaType = errors.New("Dateiformat nicht unterstützt")
	ErrInvalidMedia         = errors.New("Mediendatei ist ungültig oder beschädigt")
	ErrPayloadTooLarge      = errors.New("Datei überschreitet das Größenlimit")
	ErrInvalidFilename      = errors.New("Dateiname ist ungültig")
	ErrSpoolBusy            = errors.New("Upload-Zwischenspeicher vorübergehend ausgelastet")
	ErrMediaUnavailable     = errors.New("Mediendatei im Speicher nicht verfügbar")
)

// FileMetadata holds server-verified properties extracted from the uploaded content.
// Unknown values stay nil and are never fabricated.
type FileMetadata struct {
	MIMEType  string
	ByteSize  int64
	SHA256    string
	Width     *int
	Height    *int
	PageCount *int
}

// IsImageMIME reports whether mimeType is one of the 4 authorized image types eligible for portraits.
func IsImageMIME(mimeType string) bool {
	switch mimeType {
	case "image/jpeg", "image/png", "image/webp", "image/tiff":
		return true
	default:
		return false
	}
}

// SanitizeFilename reduces raw user-provided names to a safe display basename
// without path separators, control characters, or bidi override sequences.
func SanitizeFilename(raw string) (string, error) {
	if !utf8.ValidString(raw) {
		return "", ErrInvalidFilename
	}
	normalized := strings.ReplaceAll(raw, "\\", "/")
	// Strip trailing slashes before taking basename.
	normalized = strings.TrimRight(normalized, "/")
	base := path.Base(normalized)
	if base == "" || base == "." || base == ".." || base == "/" {
		return "", ErrInvalidFilename
	}
	var b strings.Builder
	b.Grow(len(base))
	for _, r := range base {
		if r < 0x20 || r == 0x7f || isBidiControl(r) || r == '/' || r == '\\' {
			continue
		}
		b.WriteRune(r)
	}
	clean := strings.TrimSpace(b.String())
	if clean == "" || clean == "." || clean == ".." {
		return "", ErrInvalidFilename
	}
	if utf8.RuneCountInString(clean) > maxFilenameRunes {
		clean = truncateRunes(clean, maxFilenameRunes)
		clean = strings.TrimSpace(clean)
		if clean == "" || clean == "." || clean == ".." {
			return "", ErrInvalidFilename
		}
	}
	return clean, nil
}

// FormatAttachmentDisposition formats an RFC 6266 / RFC 8187 safe Content-Disposition attachment header.
func FormatAttachmentDisposition(filename string) string {
	safe, err := SanitizeFilename(filename)
	if err != nil {
		safe = "download"
	}
	header := mime.FormatMediaType("attachment", map[string]string{"filename": safe})
	if header == "" {
		return `attachment; filename="download"`
	}
	return header
}

func isBidiControl(r rune) bool {
	return (r >= 0x202A && r <= 0x202E) || (r >= 0x2066 && r <= 0x2069) || r == 0x200E || r == 0x200F || r == 0x061C
}

func truncateRunes(s string, max int) string {
	count := 0
	for i := range s {
		if count == max {
			return s[:i]
		}
		count++
	}
	return s
}

// InspectFile validates the real binary content of a spooled file without buffering the
// entire file in memory. Client-declared MIME types are treated only as untrusted hints.
func InspectFile(f *os.File, size int64, declaredMIME string) (FileMetadata, error) {
	if size <= 0 {
		return FileMetadata{}, ErrInvalidMedia
	}
	if size > MaxFileBytes {
		return FileMetadata{}, ErrPayloadTooLarge
	}
	if _, err := f.Seek(0, io.SeekStart); err != nil {
		return FileMetadata{}, err
	}
	header := make([]byte, min(int64(512), size))
	n, err := io.ReadFull(f, header)
	if err != nil && !errors.Is(err, io.ErrUnexpectedEOF) && !errors.Is(err, io.EOF) {
		return FileMetadata{}, err
	}
	header = header[:n]

	declared := normalizeDeclaredMIME(declaredMIME)

	switch {
	case len(header) >= 3 && header[0] == 0xFF && header[1] == 0xD8 && header[2] == 0xFF:
		w, h, err := validateJPEG(f, size)
		if err != nil {
			return FileMetadata{}, err
		}
		return FileMetadata{MIMEType: "image/jpeg", ByteSize: size, Width: &w, Height: &h}, nil

	case len(header) >= 8 && bytes.Equal(header[:8], []byte{0x89, 'P', 'N', 'G', 0x0D, 0x0A, 0x1A, 0x0A}):
		w, h, err := validatePNG(f, size)
		if err != nil {
			return FileMetadata{}, err
		}
		return FileMetadata{MIMEType: "image/png", ByteSize: size, Width: &w, Height: &h}, nil

	case len(header) >= 12 && bytes.Equal(header[:4], []byte("RIFF")) && bytes.Equal(header[8:12], []byte("WEBP")):
		w, h, err := validateWebP(f, size)
		if err != nil {
			return FileMetadata{}, err
		}
		return FileMetadata{MIMEType: "image/webp", ByteSize: size, Width: &w, Height: &h}, nil

	case len(header) >= 4 && (bytes.Equal(header[:4], []byte{'I', 'I', 0x2A, 0x00}) || bytes.Equal(header[:4], []byte{'M', 'M', 0x00, 0x2A})):
		w, h, err := validateTIFF(f, size)
		if err != nil {
			return FileMetadata{}, err
		}
		return FileMetadata{MIMEType: "image/tiff", ByteSize: size, Width: &w, Height: &h}, nil

	case len(header) >= 5 && bytes.Equal(header[:5], []byte("%PDF-")):
		pages, err := validatePDF(f, size, header)
		if err != nil {
			return FileMetadata{}, err
		}
		return FileMetadata{MIMEType: "application/pdf", ByteSize: size, PageCount: pages}, nil
	}

	// Reject known forbidden binary / active signatures before checking text/plain.
	if isForbiddenMagic(header) {
		return FileMetadata{}, ErrUnsupportedMediaType
	}

	// Check whether the file is safe UTF-8 plaintext without NUL bytes or active markup.
	if ok, active := validatePlainText(f, size, header); ok {
		if active {
			return FileMetadata{}, ErrUnsupportedMediaType
		}
		// Reject mismatched binary MIME declarations claiming an image or PDF while carrying plaintext.
		if declared != "" && declared != "text/plain" && declared != "application/octet-stream" {
			return FileMetadata{}, ErrUnsupportedMediaType
		}
		return FileMetadata{MIMEType: "text/plain", ByteSize: size}, nil
	}

	return FileMetadata{}, ErrUnsupportedMediaType
}

func normalizeDeclaredMIME(raw string) string {
	if raw == "" {
		return ""
	}
	mediaType, _, err := mime.ParseMediaType(raw)
	if err != nil {
		return ""
	}
	return strings.ToLower(strings.TrimSpace(mediaType))
}

func checkImageBounds(w, h int) error {
	if w <= 0 || h <= 0 || w > MaxImageDimension || h > MaxImageDimension {
		return ErrInvalidMedia
	}
	if int64(w)*int64(h) > MaxImagePixels {
		return ErrInvalidMedia
	}
	return nil
}

func validateJPEG(f *os.File, size int64) (int, int, error) {
	if _, err := f.Seek(0, io.SeekStart); err != nil {
		return 0, 0, err
	}
	cfg, err := jpeg.DecodeConfig(f)
	if err != nil {
		return 0, 0, ErrInvalidMedia
	}
	if err := checkImageBounds(cfg.Width, cfg.Height); err != nil {
		return 0, 0, err
	}
	// Verify JPEG EOI marker (FF D9) near the end of the file (allowing trailing padding bytes).
	tailLen := min(size, int64(64))
	if _, err := f.Seek(size-tailLen, io.SeekStart); err != nil {
		return 0, 0, err
	}
	tail := make([]byte, tailLen)
	if _, err := io.ReadFull(f, tail); err != nil {
		return 0, 0, ErrInvalidMedia
	}
	if !bytes.Contains(tail, []byte{0xFF, 0xD9}) {
		return 0, 0, ErrInvalidMedia
	}
	return cfg.Width, cfg.Height, nil
}

func validatePNG(f *os.File, size int64) (int, int, error) {
	if size < 33 { // 8-byte sig + 25-byte IHDR minimum
		return 0, 0, ErrInvalidMedia
	}
	if _, err := f.Seek(0, io.SeekStart); err != nil {
		return 0, 0, err
	}
	cfg, err := png.DecodeConfig(f)
	if err != nil {
		return 0, 0, ErrInvalidMedia
	}
	if err := checkImageBounds(cfg.Width, cfg.Height); err != nil {
		return 0, 0, err
	}
	// Verify PNG chunk chain reaches a valid IEND chunk without full pixel decode.
	if _, err := f.Seek(8, io.SeekStart); err != nil {
		return 0, 0, err
	}
	var chunkHeader [8]byte
	pos := int64(8)
	foundIEND := false
	for chunks := 0; chunks < 4096 && pos < size; chunks++ {
		if _, err := io.ReadFull(f, chunkHeader[:]); err != nil {
			return 0, 0, ErrInvalidMedia
		}
		chunkLen := int64(binary.BigEndian.Uint32(chunkHeader[0:4]))
		chunkType := string(chunkHeader[4:8])
		nextPos := pos + 8 + chunkLen + 4 // header + data + CRC
		if chunkLen < 0 || nextPos > size {
			return 0, 0, ErrInvalidMedia
		}
		if chunkType == "IEND" {
			if chunkLen != 0 {
				return 0, 0, ErrInvalidMedia
			}
			foundIEND = true
			break
		}
		pos = nextPos
		if _, err := f.Seek(pos, io.SeekStart); err != nil {
			return 0, 0, ErrInvalidMedia
		}
	}
	if !foundIEND {
		return 0, 0, ErrInvalidMedia
	}
	return cfg.Width, cfg.Height, nil
}

func validateWebP(f *os.File, size int64) (int, int, error) {
	if size < 30 {
		return 0, 0, ErrInvalidMedia
	}
	if _, err := f.Seek(0, io.SeekStart); err != nil {
		return 0, 0, err
	}
	buf := make([]byte, min(size, int64(64)))
	if _, err := io.ReadFull(f, buf); err != nil {
		return 0, 0, ErrInvalidMedia
	}
	riffSize := int64(binary.LittleEndian.Uint32(buf[4:8]))
	if riffSize+8 > size || riffSize < 12 {
		return 0, 0, ErrInvalidMedia
	}
	chunk := string(buf[12:16])
	chunkSize := int64(binary.LittleEndian.Uint32(buf[16:20]))
	if chunkSize <= 0 || 20+chunkSize > size {
		return 0, 0, ErrInvalidMedia
	}
	var w, h int
	switch chunk {
	case "VP8 ":
		// Lossy VP8 bitstream header: 3-byte frame tag + 3-byte start code 0x9D 0x01 0x2A + 2B width + 2B height.
		if len(buf) < 30 || buf[23] != 0x9D || buf[24] != 0x01 || buf[25] != 0x2A {
			return 0, 0, ErrInvalidMedia
		}
		w = int(binary.LittleEndian.Uint16(buf[26:28]) & 0x3FFF)
		h = int(binary.LittleEndian.Uint16(buf[28:30]) & 0x3FFF)
	case "VP8L":
		// Lossless VP8L: signature byte 0x2F followed by 28 bits (14-bit width-1, 14-bit height-1).
		if len(buf) < 25 || buf[20] != 0x2F {
			return 0, 0, ErrInvalidMedia
		}
		bits := binary.LittleEndian.Uint32(buf[21:25])
		w = int(bits&0x3FFF) + 1
		h = int((bits>>14)&0x3FFF) + 1
	case "VP8X":
		// Extended WebP: 4-byte flags + 24-bit canvas width-1 + 24-bit canvas height-1.
		if len(buf) < 30 || chunkSize < 10 {
			return 0, 0, ErrInvalidMedia
		}
		w = int(uint32(buf[24])|uint32(buf[25])<<8|uint32(buf[26])<<16) + 1
		h = int(uint32(buf[27])|uint32(buf[28])<<8|uint32(buf[29])<<16) + 1
	default:
		return 0, 0, ErrInvalidMedia
	}
	if err := checkImageBounds(w, h); err != nil {
		return 0, 0, err
	}
	return w, h, nil
}

func validateTIFF(f *os.File, size int64) (int, int, error) {
	if size < 16 {
		return 0, 0, ErrInvalidMedia
	}
	if _, err := f.Seek(0, io.SeekStart); err != nil {
		return 0, 0, err
	}
	var hdr [8]byte
	if _, err := io.ReadFull(f, hdr[:]); err != nil {
		return 0, 0, ErrInvalidMedia
	}
	var order binary.ByteOrder
	switch string(hdr[0:2]) {
	case "II":
		order = binary.LittleEndian
	case "MM":
		order = binary.BigEndian
	default:
		return 0, 0, ErrInvalidMedia
	}
	if order.Uint16(hdr[2:4]) != 42 {
		return 0, 0, ErrInvalidMedia
	}

	ifdOffset := int64(order.Uint32(hdr[4:8]))
	if ifdOffset < 8 || ifdOffset >= size {
		return 0, 0, ErrInvalidMedia
	}

	visited := make(map[int64]bool)
	firstW, firstH := 0, 0
	for count := 0; ifdOffset != 0; count++ {
		if count >= maxTIFFIFDs || visited[ifdOffset] || ifdOffset+2 > size {
			return 0, 0, ErrInvalidMedia
		}
		visited[ifdOffset] = true
		if _, err := f.Seek(ifdOffset, io.SeekStart); err != nil {
			return 0, 0, ErrInvalidMedia
		}
		var numBuf [2]byte
		if _, err := io.ReadFull(f, numBuf[:]); err != nil {
			return 0, 0, ErrInvalidMedia
		}
		entries := int(order.Uint16(numBuf[:]))
		if entries == 0 || entries > 1024 {
			return 0, 0, ErrInvalidMedia
		}
		tableBytes := int64(entries)*12 + 4
		if ifdOffset+2+tableBytes > size {
			return 0, 0, ErrInvalidMedia
		}
		table := make([]byte, tableBytes)
		if _, err := io.ReadFull(f, table); err != nil {
			return 0, 0, ErrInvalidMedia
		}
		w, h := 0, 0
		for i := 0; i < entries; i++ {
			entry := table[i*12 : (i+1)*12]
			tag := order.Uint16(entry[0:2])
			typ := order.Uint16(entry[2:4])
			valCount := order.Uint32(entry[4:8])
			if (tag == 256 || tag == 257) && valCount == 1 {
				val, ok := readTIFFScalar(order, typ, entry[8:12])
				if !ok {
					return 0, 0, ErrInvalidMedia
				}
				if tag == 256 {
					w = val
				} else {
					h = val
				}
			}
		}
		if err := checkImageBounds(w, h); err != nil {
			return 0, 0, err
		}
		if count == 0 {
			firstW, firstH = w, h
		}
		ifdOffset = int64(order.Uint32(table[entries*12 : entries*12+4]))
	}
	if firstW == 0 || firstH == 0 {
		return 0, 0, ErrInvalidMedia
	}
	return firstW, firstH, nil
}

func readTIFFScalar(order binary.ByteOrder, typ uint16, raw []byte) (int, bool) {
	switch typ {
	case 3: // SHORT (uint16 stored left-aligned in the 4-byte value field)
		return int(order.Uint16(raw[0:2])), true
	case 4: // LONG (uint32)
		v := order.Uint32(raw[0:4])
		if v > MaxImageDimension {
			return 0, false
		}
		return int(v), true
	default:
		return 0, false
	}
}

var (
	pdfHeaderPattern = regexp.MustCompile(`^%PDF-(1\.[0-7]|2\.0)[\r\n ]`)
	pdfCountPattern  = regexp.MustCompile(`/Count\s+(\d+)`)
	pdfPagesRefPat   = regexp.MustCompile(`/Pages\s+(\d+)\s+(\d+)\s+R`)
	pdfRootRefPat    = regexp.MustCompile(`/Root\s+(\d+)\s+(\d+)\s+R`)
	pdfEncryptPat    = regexp.MustCompile(`/Encrypt\b`)
	pdfObjStreamPat  = regexp.MustCompile(`/Type\s*/ObjStm\b`)
)

func validatePDF(f *os.File, size int64, header []byte) (*int, error) {
	if size < 64 || !pdfHeaderPattern.Match(header) {
		return nil, ErrInvalidMedia
	}
	tailLen := min(size, int64(4096))
	if _, err := f.Seek(size-tailLen, io.SeekStart); err != nil {
		return nil, err
	}
	tail := make([]byte, tailLen)
	if _, err := io.ReadFull(f, tail); err != nil {
		return nil, ErrInvalidMedia
	}
	if !bytes.Contains(tail, []byte("%%EOF")) {
		return nil, ErrInvalidMedia
	}
	if !bytes.Contains(tail, []byte("startxref")) {
		return nil, ErrInvalidMedia
	}
	// Verify at least one PDF object/xref structural token exists in the document.
	hasObj := bytes.Contains(header, []byte(" obj")) || bytes.Contains(tail, []byte("xref")) || bytes.Contains(tail, []byte("/Root"))
	if !hasObj {
		return nil, ErrInvalidMedia
	}
	pages := extractPDFPageCount(f, size, tail)
	return pages, nil
}

// extractPDFPageCount conservatively extracts the page count only when classical uncompressed
// PDF structures (/Root -> /Pages -> /Count N) can be verified without ambiguity.
// For encrypted or compressed-object-stream PDFs where reliable parsing would require a full
// PDF parser, it returns nil ("unknown") rather than guessing.
func extractPDFPageCount(f *os.File, size int64, tail []byte) *int {
	if pdfEncryptPat.Match(tail) {
		return nil
	}
	// Try classical trailer /Root + xref lookup first.
	if rootMatch := pdfRootRefPat.FindSubmatch(tail); len(rootMatch) == 3 {
		rootObj, err := strconv.Atoi(string(rootMatch[1]))
		if err == nil && rootObj > 0 {
			if offsets, ok := parseClassicXRef(f, size, tail); ok {
				if rootOff, ok := offsets[rootObj]; ok {
					if rootDict, ok := readPDFObjectSnippet(f, size, rootOff, 4096); ok {
						if pagesMatch := pdfPagesRefPat.FindSubmatch(rootDict); len(pagesMatch) == 3 {
							pagesObj, err := strconv.Atoi(string(pagesMatch[1]))
							if err == nil && pagesObj > 0 {
								if pagesOff, ok := offsets[pagesObj]; ok {
									if pagesDict, ok := readPDFObjectSnippet(f, size, pagesOff, 4096); ok && bytes.Contains(pagesDict, []byte("/Pages")) {
										if cnt := matchPositiveCount(pagesDict); cnt != nil {
											return cnt
										}
									}
								}
							}
						}
					}
				}
			}
		}
	}

	// Fallback for small/medium uncompressed PDFs without object streams: scan bounded chunks
	// for a single unambiguous /Type /Pages root node (no /Parent entry).
	if size <= 2<<20 {
		if _, err := f.Seek(0, io.SeekStart); err != nil {
			return nil
		}
		data, err := io.ReadAll(io.LimitReader(f, 2<<20))
		if err != nil || pdfEncryptPat.Match(data) || pdfObjStreamPat.Match(data) {
			return nil
		}
		return findUnambiguousRootPagesCount(data)
	}
	return nil
}

func parseClassicXRef(f *os.File, size int64, tail []byte) (map[int]int64, bool) {
	idx := bytes.LastIndex(tail, []byte("startxref"))
	if idx < 0 {
		return nil, false
	}
	fields := strings.Fields(string(tail[idx+len("startxref"):]))
	if len(fields) == 0 {
		return nil, false
	}
	xrefOff, err := strconv.ParseInt(fields[0], 10, 64)
	if err != nil || xrefOff <= 0 || xrefOff >= size {
		return nil, false
	}
	// Read up to 256 KiB of classic xref table (bounded memory).
	maxRead := min(size-xrefOff, int64(256<<10))
	if _, err := f.Seek(xrefOff, io.SeekStart); err != nil {
		return nil, false
	}
	buf := make([]byte, maxRead)
	if _, err := io.ReadFull(f, buf); err != nil {
		return nil, false
	}
	if !bytes.HasPrefix(bytes.TrimLeft(buf, " \t\r\n"), []byte("xref")) {
		return nil, false
	}
	lines := strings.Split(strings.ReplaceAll(string(buf), "\r\n", "\n"), "\n")
	offsets := make(map[int]int64)
	i := 0
	for i < len(lines) && strings.TrimSpace(lines[i]) != "xref" {
		i++
	}
	if i >= len(lines) {
		return nil, false
	}
	i++
	for i < len(lines) {
		line := strings.TrimSpace(lines[i])
		if line == "" {
			i++
			continue
		}
		if strings.HasPrefix(line, "trailer") {
			break
		}
		parts := strings.Fields(line)
		if len(parts) != 2 {
			return nil, false
		}
		firstObj, err1 := strconv.Atoi(parts[0])
		count, err2 := strconv.Atoi(parts[1])
		if err1 != nil || err2 != nil || firstObj < 0 || count < 0 || count > 20000 {
			return nil, false
		}
		i++
		for j := 0; j < count && i < len(lines); j++ {
			entry := strings.Fields(lines[i])
			i++
			if len(entry) >= 3 && entry[2] == "n" {
				if off, err := strconv.ParseInt(entry[0], 10, 64); err == nil && off > 0 && off < size {
					offsets[firstObj+j] = off
				}
			}
		}
	}
	return offsets, len(offsets) > 0
}

func readPDFObjectSnippet(f *os.File, size, offset, maxLen int64) ([]byte, bool) {
	if offset < 0 || offset >= size {
		return nil, false
	}
	if _, err := f.Seek(offset, io.SeekStart); err != nil {
		return nil, false
	}
	n := min(size-offset, maxLen)
	buf := make([]byte, n)
	if _, err := io.ReadFull(f, buf); err != nil {
		return nil, false
	}
	if end := bytes.Index(buf, []byte("endobj")); end > 0 {
		buf = buf[:end]
	}
	return buf, true
}

func matchPositiveCount(dict []byte) *int {
	m := pdfCountPattern.FindSubmatch(dict)
	if len(m) != 2 {
		return nil
	}
	v, err := strconv.Atoi(string(m[1]))
	if err != nil || v <= 0 || v > 1_000_000 {
		return nil
	}
	return &v
}

var pdfPagesNodePat = regexp.MustCompile(`(?s)<<[^>]*?/Type\s*/Pages\b[^>]*?>>`)

func findUnambiguousRootPagesCount(data []byte) *int {
	matches := pdfPagesNodePat.FindAll(data, 64)
	var found *int
	for _, dict := range matches {
		if bytes.Contains(dict, []byte("/Parent")) {
			continue
		}
		cnt := matchPositiveCount(dict)
		if cnt == nil {
			continue
		}
		if found != nil && *found != *cnt {
			return nil // ambiguous
		}
		found = cnt
	}
	return found
}

func isForbiddenMagic(header []byte) bool {
	if len(header) >= 2 && bytes.Equal(header[:2], []byte("MZ")) { // PE/EXE
		return true
	}
	if len(header) >= 4 {
		switch {
		case bytes.Equal(header[:4], []byte{0x7F, 'E', 'L', 'F'}), // ELF
			bytes.Equal(header[:4], []byte{0xCF, 0xFA, 0xED, 0xFE}), // Mach-O 64 LE
			bytes.Equal(header[:4], []byte{0xFE, 0xED, 0xFA, 0xCF}), // Mach-O 64 BE
			bytes.Equal(header[:4], []byte{0xCA, 0xFE, 0xBA, 0xBE}), // Mach-O Universal / Java class
			bytes.Equal(header[:4], []byte{'P', 'K', 0x03, 0x04}),   // ZIP / DOCX / ODT / JAR
			bytes.Equal(header[:4], []byte{'P', 'K', 0x05, 0x06}),   // Empty ZIP
			bytes.Equal(header[:4], []byte{'R', 'a', 'r', '!'}),     // RAR
			bytes.Equal(header[:4], []byte{'G', 'I', 'F', '8'}),     // GIF
			bytes.Equal(header[:4], []byte{'%', '!', 'P', 'S'}):     // PostScript
			return true
		}
	}
	if len(header) >= 2 && header[0] == 0x1F && header[1] == 0x8B { // GZIP
		return true
	}
	if len(header) >= 2 && bytes.Equal(header[:2], []byte("BM")) { // BMP
		return true
	}
	return false
}

func validatePlainText(f *os.File, size int64, header []byte) (isValidUTF8 bool, isActiveMarkup bool) {
	// Check leading bytes (after optional UTF-8 BOM + whitespace) for active markup / scripts.
	trimmed := bytes.TrimPrefix(header, []byte{0xEF, 0xBB, 0xBF})
	trimmed = bytes.TrimLeft(trimmed, " \t\r\n")
	lower := strings.ToLower(string(trimmed))
	for _, prefix := range []string{"<!doctype", "<html", "<svg", "<script", "<?xml", "<iframe", "<object", "<embed", "<?php"} {
		if strings.HasPrefix(lower, prefix) {
			return true, true
		}
	}
	sniffed := http.DetectContentType(header)
	if strings.HasPrefix(sniffed, "text/html") || strings.HasPrefix(sniffed, "text/xml") || strings.HasPrefix(sniffed, "application/xml") {
		return true, true
	}

	// Stream the whole file in 32 KiB chunks to validate UTF-8 and absence of NUL bytes
	// without loading up to 50 MiB into memory.
	if _, err := f.Seek(0, io.SeekStart); err != nil {
		return false, false
	}
	buf := make([]byte, 32*1024)
	var carry []byte
	var total int64
	for {
		n, err := f.Read(buf)
		if n > 0 {
			chunk := buf[:n]
			total += int64(n)
			if bytes.IndexByte(chunk, 0) >= 0 {
				return false, false
			}
			var combined []byte
			if len(carry) > 0 {
				combined = append(carry, chunk...)
				carry = nil
			} else {
				combined = chunk
			}
			// Keep up to 3 trailing incomplete UTF-8 sequence bytes across chunk boundary.
			if err != io.EOF {
				split := len(combined)
				for back := 1; back <= 3 && back <= len(combined); back++ {
					b := combined[len(combined)-back]
					if b < 0x80 {
						break
					}
					if b&0xC0 == 0xC0 { // UTF-8 lead byte
						if !utf8.FullRune(combined[len(combined)-back:]) {
							split = len(combined) - back
						}
						break
					}
				}
				if split < len(combined) {
					carry = append([]byte(nil), combined[split:]...)
					combined = combined[:split]
				}
			}
			if !utf8.Valid(combined) {
				return false, false
			}
		}
		if err == io.EOF {
			break
		}
		if err != nil {
			return false, false
		}
	}
	if len(carry) > 0 && !utf8.Valid(carry) {
		return false, false
	}
	return total == size, false
}
