package storage

import (
	"context"
	"crypto/sha256"
	"crypto/tls"
	"encoding/hex"
	"errors"
	"fmt"
	"hash"
	"io"
	"net"
	"net/http"
	"net/url"
	"strconv"
	"strings"
	"sync"
	"time"

	"github.com/aws/aws-sdk-go-v2/aws"
	v4 "github.com/aws/aws-sdk-go-v2/aws/signer/v4"
	awsconfig "github.com/aws/aws-sdk-go-v2/config"
	"github.com/aws/aws-sdk-go-v2/credentials"
	"github.com/aws/aws-sdk-go-v2/service/s3"
	"github.com/aws/smithy-go"
	smithyhttp "github.com/aws/smithy-go/transport/http"
)

const (
	DefaultS3Region          = "us-east-1"
	DefaultS3RequestTimeout  = 30 * time.Second
	DefaultS3TransferTimeout = 5 * time.Minute

	// ConditionalWritesAuto uses server-side If-None-Match: "*" when IfNotExists is requested.
	ConditionalWritesAuto = "auto"
	// ConditionalWritesStrict requires server-side If-None-Match: "*" enforcement.
	ConditionalWritesStrict = "strict"
	// ConditionalWritesHeadGuard performs an in-process per-key lock plus HeadObject check before
	// PutObject for providers that ignore If-None-Match.
	// IMPORTANT: Separate HeadObject + PutObject is NOT an atomic server-side compare-and-swap.
	// It cannot prevent concurrent overwrites by external writers or multiple instances and is
	// therefore NOT approved for production or multi-writer deployments.
	ConditionalWritesHeadGuard = "head_guard"
)

// S3Config holds provider-neutral configuration for S3-compatible object storage (ADR 0013).
// Credentials are never logged, persisted to SQLite, or exposed in error messages.
type S3Config struct {
	Endpoint          string
	Region            string
	Bucket            string
	Prefix            string
	PathStyle         *bool
	AllowInsecureHTTP bool
	ConditionalWrites string
	AccessKeyID       string
	SecretAccessKey   string
	SessionToken      string
	RequestTimeout    time.Duration
	TransferTimeout   time.Duration
	HTTPClient        *http.Client
}

// Normalized returns a validated copy of S3Config with defaults applied.
func (c S3Config) Normalized() (S3Config, error) {
	out := c
	out.Endpoint = strings.TrimSpace(out.Endpoint)
	out.Region = strings.TrimSpace(out.Region)
	out.Bucket = strings.TrimSpace(out.Bucket)
	out.Prefix = strings.TrimSpace(out.Prefix)
	out.ConditionalWrites = strings.ToLower(strings.TrimSpace(out.ConditionalWrites))

	if out.Region == "" {
		out.Region = DefaultS3Region
	}
	if err := validateBucketName(out.Bucket); err != nil {
		return S3Config{}, err
	}
	if out.Prefix != "" {
		prefix, err := normalizeBucketPrefix(out.Prefix)
		if err != nil {
			return S3Config{}, err
		}
		out.Prefix = prefix
	}
	if out.Endpoint != "" {
		if err := validateS3Endpoint(out.Endpoint, out.AllowInsecureHTTP); err != nil {
			return S3Config{}, err
		}
	}
	if out.PathStyle == nil {
		ps := out.Endpoint != ""
		out.PathStyle = &ps
	}
	switch out.ConditionalWrites {
	case "", ConditionalWritesAuto:
		out.ConditionalWrites = ConditionalWritesAuto
	case ConditionalWritesStrict, ConditionalWritesHeadGuard:
	default:
		return S3Config{}, fmt.Errorf("%w: RADIX_S3_CONDITIONAL_WRITES muss auto, strict oder head_guard sein", ErrInvalidKey)
	}
	if (out.AccessKeyID == "") != (out.SecretAccessKey == "") {
		return S3Config{}, fmt.Errorf("%w: S3-Zugangsdaten müssen Access Key und Secret Key gemeinsam angeben", ErrPermission)
	}
	if out.RequestTimeout <= 0 {
		out.RequestTimeout = DefaultS3RequestTimeout
	}
	if out.TransferTimeout <= 0 {
		out.TransferTimeout = DefaultS3TransferTimeout
	}
	return out, nil
}

// TargetFingerprint returns a non-secret deterministic identifier for the configured S3 target
// (normalized endpoint, region, bucket, prefix) used to guard against unnoticed storage switches.
func (c S3Config) TargetFingerprint() string {
	norm, err := c.Normalized()
	if err != nil {
		return ""
	}
	ep := strings.TrimRight(strings.ToLower(norm.Endpoint), "/")
	raw := ep + "|" + strings.ToLower(norm.Region) + "|" + norm.Bucket + "|" + norm.Prefix
	sum := sha256.Sum256([]byte(raw))
	return "s3:" + hex.EncodeToString(sum[:16])
}

// S3Adapter implements BlobStore against any S3-compatible object storage using AWS SDK for Go v2.
type S3Adapter struct {
	cfg        S3Config
	client     *s3.Client
	httpClient *http.Client
	ownsHTTP   bool
	headLocks  keyLocker
}

type keyLocker struct {
	mu    sync.Mutex
	locks map[string]*keyLockEntry
}

type keyLockEntry struct {
	mu   sync.Mutex
	refs int
}

func (k *keyLocker) lock(key string) func() {
	k.mu.Lock()
	if k.locks == nil {
		k.locks = make(map[string]*keyLockEntry)
	}
	entry, ok := k.locks[key]
	if !ok {
		entry = &keyLockEntry{}
		k.locks[key] = entry
	}
	entry.refs++
	k.mu.Unlock()

	entry.mu.Lock()
	return func() {
		entry.mu.Unlock()
		k.mu.Lock()
		entry.refs--
		if entry.refs == 0 {
			delete(k.locks, key)
		}
		k.mu.Unlock()
	}
}

// OpenS3 validates cfg, builds the AWS SDK for Go v2 S3 client with non-AWS compatibility
// defaults (RequestChecksumCalculationWhenRequired, Path-Style/BaseEndpoint, TLS 1.2+),
// and returns a ready S3Adapter. Call CheckHealth before serving traffic.
func OpenS3(ctx context.Context, cfg S3Config) (*S3Adapter, error) {
	norm, err := cfg.Normalized()
	if err != nil {
		return nil, err
	}

	httpClient := norm.HTTPClient
	ownsHTTP := false
	if httpClient == nil {
		transport := &http.Transport{
			Proxy: http.ProxyFromEnvironment,
			DialContext: (&net.Dialer{
				Timeout:   10 * time.Second,
				KeepAlive: 30 * time.Second,
			}).DialContext,
			ForceAttemptHTTP2:     true,
			MaxIdleConns:          32,
			MaxIdleConnsPerHost:   16,
			IdleConnTimeout:       60 * time.Second,
			TLSHandshakeTimeout:   10 * time.Second,
			ResponseHeaderTimeout: norm.RequestTimeout,
			ExpectContinueTimeout: 1 * time.Second,
			TLSClientConfig: &tls.Config{
				MinVersion: tls.VersionTLS12,
			},
		}
		httpClient = &http.Client{Transport: transport}
		ownsHTTP = true
	}

	loadOpts := []func(*awsconfig.LoadOptions) error{
		awsconfig.WithRegion(norm.Region),
		awsconfig.WithHTTPClient(httpClient),
		awsconfig.WithRequestChecksumCalculation(aws.RequestChecksumCalculationWhenRequired),
		awsconfig.WithResponseChecksumValidation(aws.ResponseChecksumValidationWhenRequired),
	}
	if norm.AccessKeyID != "" {
		loadOpts = append(loadOpts, awsconfig.WithCredentialsProvider(
			credentials.NewStaticCredentialsProvider(norm.AccessKeyID, norm.SecretAccessKey, norm.SessionToken),
		))
	}

	awsCfg, err := awsconfig.LoadDefaultConfig(ctx, loadOpts...)
	if err != nil {
		if ownsHTTP {
			httpClient.CloseIdleConnections()
		}
		return nil, fmt.Errorf("%w: S3-Konfiguration konnte nicht geladen werden", ErrPermission)
	}

	client := s3.NewFromConfig(awsCfg, func(o *s3.Options) {
		o.UsePathStyle = *norm.PathStyle
		o.RequestChecksumCalculation = aws.RequestChecksumCalculationWhenRequired
		o.ResponseChecksumValidation = aws.ResponseChecksumValidationWhenRequired
		if norm.Endpoint != "" {
			o.BaseEndpoint = aws.String(norm.Endpoint)
		}
	})

	return &S3Adapter{
		cfg:        norm,
		client:     client,
		httpClient: httpClient,
		ownsHTTP:   ownsHTTP,
	}, nil
}

// CheckHealth verifies bucket reachability and credentials with a read-only HeadBucket call
// before HTTP readiness (ADR 0013).
func (s *S3Adapter) CheckHealth(ctx context.Context) error {
	reqCtx, cancel := withBoundedTimeout(ctx, s.cfg.RequestTimeout)
	defer cancel()
	_, err := s.client.HeadBucket(reqCtx, &s3.HeadBucketInput{
		Bucket: aws.String(s.cfg.Bucket),
	})
	if err != nil {
		return mapS3Error(ctx, err)
	}
	return nil
}

// Close releases idle HTTP connections managed by the adapter.
func (s *S3Adapter) Close() error {
	if s.ownsHTTP && s.httpClient != nil {
		s.httpClient.CloseIdleConnections()
	}
	return nil
}

// Put streams an immutable object to S3 while enforcing exact length and SHA-256 integrity
// before the final byte is released to the transport.
func (s *S3Adapter) Put(ctx context.Context, key string, r io.Reader, opts PutOptions) (ObjectInfo, error) {
	if err := ctx.Err(); err != nil {
		return ObjectInfo{}, ClassifyContextErr(err)
	}
	if err := ValidateKey(key); err != nil {
		return ObjectInfo{}, err
	}
	if r == nil || opts.Size <= 0 || !ValidateSHA256(opts.SHA256) {
		return ObjectInfo{}, fmt.Errorf("%w: ungültige Put-Optionen", ErrInvalidKey)
	}

	full := s.fullKey(key)

	// Guard against accidental overwrites when provider uses experimental head_guard mode instead
	// of server-side If-None-Match. Serialize same-key in-process puts so single-instance concurrency
	// cannot TOCTOU-race HeadObject + PutObject; note that this still provides no server-side
	// atomicity against external writers.
	if opts.IfNotExists && s.cfg.ConditionalWrites == ConditionalWritesHeadGuard {
		unlock := s.headLocks.lock(full)
		defer unlock()
		_, err := s.Stat(ctx, key)
		if err == nil {
			return ObjectInfo{}, ErrAlreadyExists
		}
		if !errors.Is(err, ErrNotFound) {
			return ObjectInfo{}, err
		}
	}

	transferCtx, cancel := withBoundedTimeout(ctx, s.cfg.TransferTimeout)
	defer cancel()

	verifier := newVerifyingReader(transferCtx, r, opts.Size, opts.SHA256)
	input := &s3.PutObjectInput{
		Bucket:        aws.String(s.cfg.Bucket),
		Key:           aws.String(full),
		Body:          verifier,
		ContentLength: aws.Int64(opts.Size),
	}
	if opts.ContentType != "" {
		input.ContentType = aws.String(opts.ContentType)
	}
	if opts.IfNotExists && s.cfg.ConditionalWrites != ConditionalWritesHeadGuard {
		input.IfNoneMatch = aws.String("*")
	}

	out, err := s.client.PutObject(transferCtx, input, func(o *s3.Options) {
		// Non-seekable streaming body: never retry mid-stream inside SDK; file_journal coordinates retries.
		o.RetryMaxAttempts = 1
	}, s3.WithAPIOptions(v4.SwapComputePayloadSHA256ForUnsignedPayloadMiddleware))
	if err != nil {
		if verr := verifier.ValidationErr(); verr != nil {
			return ObjectInfo{}, verr
		}
		return ObjectInfo{}, mapS3Error(ctx, err)
	}
	if verr := verifier.ValidationErr(); verr != nil {
		return ObjectInfo{}, verr
	}
	if !verifier.Verified() {
		return ObjectInfo{}, ErrSizeMismatch
	}

	// Never treat ETag as a cryptographic SHA-256 checksum; store only as opaque provider tag.
	return ObjectInfo{
		Key:         key,
		Size:        opts.Size,
		ContentType: opts.ContentType,
		SHA256:      opts.SHA256,
		ETag:        aws.ToString(out.ETag),
	}, nil
}

// Stat reads object metadata via HeadObject without downloading content.
func (s *S3Adapter) Stat(ctx context.Context, key string) (ObjectInfo, error) {
	if err := ctx.Err(); err != nil {
		return ObjectInfo{}, ClassifyContextErr(err)
	}
	if err := ValidateKey(key); err != nil {
		return ObjectInfo{}, err
	}
	reqCtx, cancel := withBoundedTimeout(ctx, s.cfg.RequestTimeout)
	defer cancel()

	out, err := s.client.HeadObject(reqCtx, &s3.HeadObjectInput{
		Bucket: aws.String(s.cfg.Bucket),
		Key:    aws.String(s.fullKey(key)),
	})
	if err != nil {
		return ObjectInfo{}, mapS3Error(ctx, err)
	}
	return ObjectInfo{
		Key:          key,
		Size:         aws.ToInt64(out.ContentLength),
		ContentType:  aws.ToString(out.ContentType),
		ETag:         aws.ToString(out.ETag),
		LastModified: aws.ToTime(out.LastModified).UTC(),
	}, nil
}

// Open streams the full object body from S3.
func (s *S3Adapter) Open(ctx context.Context, key string) (ObjectStream, error) {
	if err := ctx.Err(); err != nil {
		return ObjectStream{}, ClassifyContextErr(err)
	}
	if err := ValidateKey(key); err != nil {
		return ObjectStream{}, err
	}
	transferCtx, cancel := withBoundedTimeout(ctx, s.cfg.TransferTimeout)
	out, err := s.client.GetObject(transferCtx, &s3.GetObjectInput{
		Bucket: aws.String(s.cfg.Bucket),
		Key:    aws.String(s.fullKey(key)),
	})
	if err != nil {
		cancel()
		return ObjectStream{}, mapS3Error(ctx, err)
	}
	size := aws.ToInt64(out.ContentLength)
	return ObjectStream{
		Body:        &cancelReadCloser{ctx: transferCtx, rc: out.Body, cancel: cancel},
		TotalSize:   size,
		RangeStart:  0,
		RangeLength: size,
		ContentType: aws.ToString(out.ContentType),
		ETag:        aws.ToString(out.ETag),
	}, nil
}

// OpenRange streams an inclusive byte range [Start, End] (End < 0 means until EOF).
func (s *S3Adapter) OpenRange(ctx context.Context, key string, rng ByteRange) (ObjectStream, error) {
	if err := ctx.Err(); err != nil {
		return ObjectStream{}, ClassifyContextErr(err)
	}
	if err := ValidateKey(key); err != nil {
		return ObjectStream{}, err
	}
	if rng.Start < 0 || (rng.End >= 0 && rng.End < rng.Start) {
		return ObjectStream{}, ErrInvalidRange
	}

	var rangeHeader string
	if rng.End < 0 {
		rangeHeader = fmt.Sprintf("bytes=%d-", rng.Start)
	} else {
		rangeHeader = fmt.Sprintf("bytes=%d-%d", rng.Start, rng.End)
	}

	transferCtx, cancel := withBoundedTimeout(ctx, s.cfg.TransferTimeout)
	out, err := s.client.GetObject(transferCtx, &s3.GetObjectInput{
		Bucket: aws.String(s.cfg.Bucket),
		Key:    aws.String(s.fullKey(key)),
		Range:  aws.String(rangeHeader),
	})
	if err != nil {
		cancel()
		return ObjectStream{}, mapS3Error(ctx, err)
	}

	rangeStart := rng.Start
	rangeLen := aws.ToInt64(out.ContentLength)
	totalSize := rangeLen

	if cr := aws.ToString(out.ContentRange); cr != "" {
		start, end, total, ok := parseS3ContentRange(cr)
		if !ok {
			_ = out.Body.Close()
			cancel()
			return ObjectStream{}, ErrTransient
		}
		rangeStart = start
		rangeLen = end - start + 1
		totalSize = total
	} else {
		// Server responded without Content-Range (200 OK full object). Never fabricate a
		// shifted RangeStart for a non-zero offset or partial end request.
		if totalSize <= 0 || rng.Start >= totalSize {
			_ = out.Body.Close()
			cancel()
			return ObjectStream{}, ErrInvalidRange
		}
		if rng.Start != 0 || (rng.End >= 0 && rng.End < totalSize-1) {
			_ = out.Body.Close()
			cancel()
			return ObjectStream{}, fmt.Errorf("%w: S3-Server lieferte keinen gültigen Content-Range-Header", ErrTransient)
		}
		rangeStart = 0
		rangeLen = totalSize
	}

	return ObjectStream{
		Body:        &cancelReadCloser{ctx: transferCtx, rc: out.Body, cancel: cancel},
		TotalSize:   totalSize,
		RangeStart:  rangeStart,
		RangeLength: rangeLen,
		ContentType: aws.ToString(out.ContentType),
		ETag:        aws.ToString(out.ETag),
	}, nil
}

// Delete removes an object idempotently (missing key returns nil).
func (s *S3Adapter) Delete(ctx context.Context, key string) error {
	if err := ctx.Err(); err != nil {
		return ClassifyContextErr(err)
	}
	if err := ValidateKey(key); err != nil {
		return err
	}
	reqCtx, cancel := withBoundedTimeout(ctx, s.cfg.RequestTimeout)
	defer cancel()

	_, err := s.client.DeleteObject(reqCtx, &s3.DeleteObjectInput{
		Bucket: aws.String(s.cfg.Bucket),
		Key:    aws.String(s.fullKey(key)),
	})
	if err != nil {
		mapped := mapS3Error(ctx, err)
		if errors.Is(mapped, ErrNotFound) {
			return nil
		}
		return mapped
	}
	return nil
}

// ListPrefix lists objects lexicographically beneath opts.Prefix with full keyset pagination.
func (s *S3Adapter) ListPrefix(ctx context.Context, opts ListOptions) (ListPage, error) {
	if err := ctx.Err(); err != nil {
		return ListPage{}, ClassifyContextErr(err)
	}
	if err := ValidatePrefix(opts.Prefix); err != nil {
		return ListPage{}, err
	}
	maxKeys := opts.MaxKeys
	if maxKeys <= 0 || maxKeys > DefaultListMaxKeys {
		maxKeys = DefaultListMaxKeys
	}

	reqCtx, cancel := withBoundedTimeout(ctx, s.cfg.RequestTimeout)
	defer cancel()

	objects := make([]ObjectInfo, 0, maxKeys)
	var contToken *string
	var truncated bool

	for {
		input := &s3.ListObjectsV2Input{
			Bucket:  aws.String(s.cfg.Bucket),
			Prefix:  aws.String(s.fullKey(opts.Prefix)),
			MaxKeys: aws.Int32(int32(maxKeys)),
		}
		if contToken != nil {
			input.ContinuationToken = contToken
		} else if opts.AfterKey != "" {
			input.StartAfter = aws.String(s.fullKey(opts.AfterKey))
		}

		out, err := s.client.ListObjectsV2(reqCtx, input)
		if err != nil {
			return ListPage{}, mapS3Error(ctx, err)
		}

		for _, item := range out.Contents {
			rawKey := aws.ToString(item.Key)
			logicalKey, ok := s.stripPrefix(rawKey)
			if !ok || !strings.HasPrefix(logicalKey, opts.Prefix) || logicalKey <= opts.AfterKey {
				continue
			}
			if ValidateKey(logicalKey) != nil {
				continue
			}
			objects = append(objects, ObjectInfo{
				Key:          logicalKey,
				Size:         aws.ToInt64(item.Size),
				ETag:         aws.ToString(item.ETag),
				LastModified: aws.ToTime(item.LastModified).UTC(),
			})
		}

		truncated = aws.ToBool(out.IsTruncated)
		nextToken := aws.ToString(out.NextContinuationToken)
		// If a truncated S3 page contained only skipped entries (e.g. directory marker keys),
		// advance using ContinuationToken instead of silently truncating valid subsequent keys.
		if truncated && len(objects) == 0 && nextToken != "" {
			contToken = aws.String(nextToken)
			continue
		}
		break
	}

	page := ListPage{
		Objects:   objects,
		Truncated: truncated,
	}
	if page.Truncated && len(objects) > 0 {
		page.NextCursor = objects[len(objects)-1].Key
	} else {
		page.Truncated = false
	}
	return page, nil
}

func (s *S3Adapter) fullKey(key string) string {
	if s.cfg.Prefix == "" {
		return key
	}
	return s.cfg.Prefix + key
}

func (s *S3Adapter) stripPrefix(full string) (string, bool) {
	if s.cfg.Prefix == "" {
		return full, true
	}
	if !strings.HasPrefix(full, s.cfg.Prefix) {
		return "", false
	}
	return strings.TrimPrefix(full, s.cfg.Prefix), true
}

func withBoundedTimeout(ctx context.Context, timeout time.Duration) (context.Context, context.CancelFunc) {
	if timeout <= 0 {
		return ctx, func() {}
	}
	if deadline, ok := ctx.Deadline(); ok && time.Until(deadline) <= timeout {
		return ctx, func() {}
	}
	return context.WithTimeout(ctx, timeout)
}

func validateBucketName(bucket string) error {
	if len(bucket) < 3 || len(bucket) > 63 {
		return fmt.Errorf("%w: S3-Bucket-Name muss 3 bis 63 Zeichen lang sein", ErrInvalidKey)
	}
	if strings.Contains(bucket, "..") || strings.HasPrefix(bucket, "-") || strings.HasSuffix(bucket, "-") ||
		strings.HasPrefix(bucket, ".") || strings.HasSuffix(bucket, ".") {
		return fmt.Errorf("%w: ungültiger S3-Bucket-Name", ErrInvalidKey)
	}
	for i := 0; i < len(bucket); i++ {
		c := bucket[i]
		valid := (c >= 'a' && c <= 'z') || (c >= '0' && c <= '9') || c == '-' || c == '.'
		if !valid {
			return fmt.Errorf("%w: S3-Bucket-Name enthält unzulässige Zeichen", ErrInvalidKey)
		}
	}
	return nil
}

func normalizeBucketPrefix(prefix string) (string, error) {
	if strings.HasPrefix(prefix, "/") || strings.Contains(prefix, "\\") ||
		strings.Contains(prefix, "..") || strings.Contains(prefix, "\x00") {
		return "", fmt.Errorf("%w: ungültiger S3-Präfix", ErrInvalidKey)
	}
	trimmed := strings.TrimSuffix(prefix, "/")
	if trimmed == "" {
		return "", nil
	}
	for _, seg := range strings.Split(trimmed, "/") {
		if !validKeySegment(seg) {
			return "", fmt.Errorf("%w: ungültiger S3-Präfix", ErrInvalidKey)
		}
	}
	return trimmed + "/", nil
}

func validateS3Endpoint(endpoint string, allowInsecureHTTP bool) error {
	u, err := url.Parse(endpoint)
	if err != nil || u.Host == "" || u.User != nil || u.RawQuery != "" || u.Fragment != "" {
		return fmt.Errorf("%w: ungültiger S3-Endpunkt", ErrInvalidKey)
	}
	switch strings.ToLower(u.Scheme) {
	case "https":
		return nil
	case "http":
		if !allowInsecureHTTP {
			return fmt.Errorf("%w: unverschlüsseltes HTTP für S3 erfordert ausdrückliche Freigabe (RADIX_S3_ALLOW_INSECURE_HTTP=true) nur für lokale/interne Endpunkte", ErrPermission)
		}
		if !isLocalOrInternalHost(u.Hostname()) {
			return fmt.Errorf("%w: unverschlüsseltes HTTP ist für entfernte S3-Endpunkte nicht zulässig", ErrPermission)
		}
		return nil
	default:
		return fmt.Errorf("%w: S3-Endpunkt muss https:// (oder lokal freigegebenes http://) verwenden", ErrInvalidKey)
	}
}

func isLocalOrInternalHost(host string) bool {
	h := strings.ToLower(strings.TrimSpace(host))
	if h == "" {
		return false
	}
	if h == "localhost" || strings.HasSuffix(h, ".localhost") ||
		strings.HasSuffix(h, ".local") || strings.HasSuffix(h, ".internal") {
		return true
	}
	if ip := net.ParseIP(h); ip != nil {
		// Explicitly disallow link-local unicast (e.g. 169.254.169.254 cloud metadata IPs).
		return ip.IsLoopback() || ip.IsPrivate()
	}
	// Single-label hostname (e.g. Docker Compose service name "seaweedfs" without public TLD).
	return !strings.Contains(h, ".")
}

func parseS3ContentRange(header string) (start, end, total int64, ok bool) {
	if !strings.HasPrefix(header, "bytes ") {
		return 0, 0, 0, false
	}
	body := strings.TrimSpace(strings.TrimPrefix(header, "bytes "))
	rangePart, totalStr, hasSlash := strings.Cut(body, "/")
	if !hasSlash || totalStr == "*" {
		return 0, 0, 0, false
	}
	startStr, endStr, hasDash := strings.Cut(rangePart, "-")
	if !hasDash {
		return 0, 0, 0, false
	}
	s, err1 := strconv.ParseInt(startStr, 10, 64)
	e, err2 := strconv.ParseInt(endStr, 10, 64)
	t, err3 := strconv.ParseInt(totalStr, 10, 64)
	if err1 != nil || err2 != nil || err3 != nil || s < 0 || e < s || t <= 0 || e >= t {
		return 0, 0, 0, false
	}
	return s, e, t, true
}

func mapS3Error(callerCtx context.Context, err error) error {
	if err == nil {
		return nil
	}
	if errors.Is(err, ErrInvalidKey) || errors.Is(err, ErrNotFound) || errors.Is(err, ErrAlreadyExists) ||
		errors.Is(err, ErrInvalidRange) || errors.Is(err, ErrSizeMismatch) || errors.Is(err, ErrChecksumMismatch) ||
		errors.Is(err, ErrPermission) || errors.Is(err, ErrTransient) || errors.Is(err, ErrCanceled) {
		return err
	}
	if callerCtx != nil && callerCtx.Err() != nil {
		return ClassifyContextErr(callerCtx.Err())
	}
	if errors.Is(err, context.Canceled) {
		return ClassifyContextErr(err)
	}
	if errors.Is(err, context.DeadlineExceeded) {
		return fmt.Errorf("%w: S3-Zeitüberschreitung", ErrTransient)
	}

	var respErr *smithyhttp.ResponseError
	if errors.As(err, &respErr) {
		switch respErr.HTTPStatusCode() {
		case http.StatusNotFound:
			return ErrNotFound
		case http.StatusPreconditionFailed, http.StatusConflict:
			return ErrAlreadyExists
		case http.StatusRequestedRangeNotSatisfiable:
			return ErrInvalidRange
		case http.StatusUnauthorized, http.StatusForbidden:
			return ErrPermission
		case http.StatusRequestTimeout, http.StatusTooManyRequests,
			http.StatusInternalServerError, http.StatusBadGateway,
			http.StatusServiceUnavailable, http.StatusGatewayTimeout:
			return fmt.Errorf("%w: S3 HTTP %d", ErrTransient, respErr.HTTPStatusCode())
		}
	}

	var apiErr smithy.APIError
	if errors.As(err, &apiErr) {
		switch apiErr.ErrorCode() {
		case "NoSuchKey", "NotFound", "NoSuchBucket":
			return ErrNotFound
		case "PreconditionFailed", "ConditionalRequestConflict":
			return ErrAlreadyExists
		case "InvalidRange":
			return ErrInvalidRange
		case "AccessDenied", "Forbidden", "InvalidAccessKeyId", "SignatureDoesNotMatch",
			"ExpiredToken", "InvalidToken", "AuthorizationHeaderMalformed":
			return ErrPermission
		case "SlowDown", "ServiceUnavailable", "InternalError", "RequestTimeout", "OperationAborted":
			return fmt.Errorf("%w: S3 %s", ErrTransient, apiErr.ErrorCode())
		}
	}

	var netErr net.Error
	if errors.As(err, &netErr) || errors.Is(err, io.EOF) || errors.Is(err, io.ErrUnexpectedEOF) {
		return fmt.Errorf("%w: S3-Netzwerkfehler", ErrTransient)
	}
	// Do not leak raw SDK/URL details that might contain query strings or tokens.
	return fmt.Errorf("%w: S3-Operation fehlgeschlagen", ErrTransient)
}

// verifyingReader streams r with O(1) memory while holding back the final 1 byte until
// EOF confirms exact byte count == expectedSize and SHA-256 == expectedSHA256.
// Any mismatch aborts the HTTP request before completion so S3 never publishes corrupt objects.
type verifyingReader struct {
	ctx            context.Context
	src            io.Reader
	expectedSize   int64
	expectedSHA256 string

	hasher     hash.Hash
	readCount  int64
	hasPending bool
	pending    byte
	verified   bool
	done       bool
	valErr     error
	buf        []byte
}

func newVerifyingReader(ctx context.Context, src io.Reader, size int64, sum string) *verifyingReader {
	return &verifyingReader{
		ctx:            ctx,
		src:            src,
		expectedSize:   size,
		expectedSHA256: sum,
		hasher:         sha256.New(),
		buf:            make([]byte, copyBufSize),
	}
}

func (v *verifyingReader) ValidationErr() error { return v.valErr }
func (v *verifyingReader) Verified() bool       { return v.verified }

func (v *verifyingReader) Read(p []byte) (int, error) {
	if v.valErr != nil {
		return 0, v.valErr
	}
	if v.done {
		return 0, io.EOF
	}
	if err := v.ctx.Err(); err != nil {
		v.valErr = ClassifyContextErr(err)
		return 0, v.valErr
	}
	if len(p) == 0 {
		return 0, nil
	}
	// If already verified and only the held-back final byte remains, emit it now.
	if v.verified {
		if v.hasPending {
			p[0] = v.pending
			v.hasPending = false
			v.done = true
			return 1, io.EOF
		}
		v.done = true
		return 0, io.EOF
	}

	for {
		if err := v.ctx.Err(); err != nil {
			v.valErr = ClassifyContextErr(err)
			return 0, v.valErr
		}
		maxRead := len(p)
		if maxRead > len(v.buf) {
			maxRead = len(v.buf)
		}
		// Never read more than remaining+1 bytes so we detect oversize immediately.
		remaining := v.expectedSize - v.readCount
		if int64(maxRead) > remaining+1 {
			maxRead = int(remaining + 1)
		}
		n, rerr := v.src.Read(v.buf[:maxRead])
		if n > 0 {
			chunk := v.buf[:n]
			v.readCount += int64(n)
			if v.readCount > v.expectedSize {
				v.valErr = ErrSizeMismatch
				return 0, v.valErr
			}
			_, _ = v.hasher.Write(chunk)

			emitted := 0
			if v.hasPending {
				p[0] = v.pending
				emitted = 1
			}
			if n > 1 {
				copy(p[emitted:], chunk[:n-1])
				emitted += n - 1
			}
			v.pending = chunk[n-1]
			v.hasPending = true

			if v.readCount == v.expectedSize {
				if rerr != io.EOF {
					if err := v.confirmEOF(); err != nil {
						v.valErr = err
						return 0, v.valErr
					}
				}
				if err := v.finalizeChecksum(); err != nil {
					v.valErr = err
					return 0, v.valErr
				}
				if emitted < len(p) && v.hasPending {
					p[emitted] = v.pending
					emitted++
					v.hasPending = false
					v.done = true
					return emitted, io.EOF
				}
				return emitted, nil
			}
			if rerr == io.EOF {
				v.valErr = ErrSizeMismatch
				return 0, v.valErr
			}
			if rerr != nil {
				v.valErr = ClassifyContextErr(rerr)
				return 0, v.valErr
			}
			if emitted > 0 {
				return emitted, nil
			}
			continue
		}
		if rerr == io.EOF {
			if v.readCount != v.expectedSize {
				v.valErr = ErrSizeMismatch
				return 0, v.valErr
			}
			if err := v.finalizeChecksum(); err != nil {
				v.valErr = err
				return 0, v.valErr
			}
			if v.hasPending {
				p[0] = v.pending
				v.hasPending = false
				v.done = true
				return 1, io.EOF
			}
			v.done = true
			return 0, io.EOF
		}
		if rerr != nil {
			v.valErr = ClassifyContextErr(rerr)
			return 0, v.valErr
		}
	}
}

func (v *verifyingReader) confirmEOF() error {
	var probe [1]byte
	for {
		if err := v.ctx.Err(); err != nil {
			return ClassifyContextErr(err)
		}
		n, err := v.src.Read(probe[:])
		if n > 0 {
			return ErrSizeMismatch
		}
		if err == io.EOF {
			return nil
		}
		if err != nil {
			return ClassifyContextErr(err)
		}
	}
}

func (v *verifyingReader) finalizeChecksum() error {
	if hex.EncodeToString(v.hasher.Sum(nil)) != v.expectedSHA256 {
		return ErrChecksumMismatch
	}
	v.verified = true
	return nil
}

type cancelReadCloser struct {
	ctx    context.Context
	rc     io.ReadCloser
	cancel context.CancelFunc
}

func (c *cancelReadCloser) Read(p []byte) (int, error) {
	if err := c.ctx.Err(); err != nil {
		return 0, ClassifyContextErr(err)
	}
	n, err := c.rc.Read(p)
	if err != nil && err != io.EOF && c.ctx.Err() != nil {
		return n, ClassifyContextErr(c.ctx.Err())
	}
	return n, err
}

func (c *cancelReadCloser) Close() error {
	err := c.rc.Close()
	c.cancel()
	return err
}
