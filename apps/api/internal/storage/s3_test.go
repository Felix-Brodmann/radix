package storage_test

import (
	"bytes"
	"context"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"io"
	"net/http"
	"strings"
	"sync/atomic"
	"testing"

	"radix.local/api/internal/storage"
)

type roundTripFunc func(*http.Request) (*http.Response, error)

func (f roundTripFunc) RoundTrip(r *http.Request) (*http.Response, error) {
	return f(r)
}

func TestS3ConfigValidationAndSecurity(t *testing.T) {
	// Remote HTTP endpoint must be rejected even when AllowInsecureHTTP is true.
	if _, err := (storage.S3Config{
		Endpoint:          "http://s3.example.com",
		Bucket:            "radix-media",
		AllowInsecureHTTP: true,
	}).Normalized(); !errors.Is(err, storage.ErrPermission) {
		t.Fatalf("remote http endpoint should be rejected with ErrPermission, got: %v", err)
	}

	// Local HTTP endpoint must be rejected unless AllowInsecureHTTP is explicitly enabled.
	if _, err := (storage.S3Config{
		Endpoint:          "http://127.0.0.1:8333",
		Bucket:            "radix-media",
		AllowInsecureHTTP: false,
	}).Normalized(); !errors.Is(err, storage.ErrPermission) {
		t.Fatalf("local http without opt-in should fail with ErrPermission, got: %v", err)
	}

	// Local HTTP with opt-in succeeds and defaults PathStyle=true.
	norm, err := (storage.S3Config{
		Endpoint:          "http://127.0.0.1:8333",
		Bucket:            "radix-media",
		Prefix:            "env/test",
		AllowInsecureHTTP: true,
		AccessKeyID:       "ak-secret-value",
		SecretAccessKey:   "sk-secret-value",
	}).Normalized()
	if err != nil {
		t.Fatalf("valid local S3Config rejected: %v", err)
	}
	if norm.PathStyle == nil || !*norm.PathStyle || norm.Prefix != "env/test/" || norm.Region != storage.DefaultS3Region {
		t.Fatalf("unexpected normalized config: %+v", norm)
	}
	// Fingerprint must be deterministic and must never leak credentials.
	fp := norm.TargetFingerprint()
	if !strings.HasPrefix(fp, "s3:") || strings.Contains(fp, "ak-secret") || strings.Contains(fp, "sk-secret") {
		t.Fatalf("unexpected TargetFingerprint: %q", fp)
	}

	// Remote HTTPS endpoint succeeds.
	if _, err := (storage.S3Config{
		Endpoint: "https://s3.eu-central.example",
		Bucket:   "radix-prod",
	}).Normalized(); err != nil {
		t.Fatalf("valid HTTPS endpoint rejected: %v", err)
	}

	// Unchecked overwrite mode ("off") is forbidden.
	if _, err := (storage.S3Config{
		Endpoint:          "https://s3.eu-central.example",
		Bucket:            "radix-prod",
		ConditionalWrites: "off",
	}).Normalized(); !errors.Is(err, storage.ErrInvalidKey) {
		t.Fatalf("expected ConditionalWrites='off' to be rejected, got: %v", err)
	}

	// Incomplete static credentials rejected.
	if _, err := (storage.S3Config{
		Endpoint:    "https://s3.eu-central.example",
		Bucket:      "radix-prod",
		AccessKeyID: "only-key",
	}).Normalized(); !errors.Is(err, storage.ErrPermission) {
		t.Fatalf("expected incomplete credentials to fail with ErrPermission, got: %v", err)
	}

	// Invalid buckets rejected.
	for _, badBucket := range []string{"", "ab", "UPPER", "bad/bucket", "-leading", "dot..dot"} {
		if _, err := (storage.S3Config{Bucket: badBucket}).Normalized(); !errors.Is(err, storage.ErrInvalidKey) {
			t.Fatalf("bucket %q: expected ErrInvalidKey, got %v", badBucket, err)
		}
	}
}

func TestS3AdapterSimulatedFaultsAndHeadGuard(t *testing.T) {
	const key = "media/01939cc9-0800-7000-8000-0000000000a1/01939cc9-0800-7000-8000-0000000000f1"
	payload := []byte("Synthetische-S3-Testdatei")
	sum := sha256.Sum256(payload)
	sumHex := hex.EncodeToString(sum[:])

	var statusToReturn atomic.Int32
	var putCalls atomic.Int32
	var dropAfterAccept atomic.Bool

	mockTransport := roundTripFunc(func(r *http.Request) (*http.Response, error) {
		if r.Context().Err() != nil {
			return nil, r.Context().Err()
		}
		if r.Method == http.MethodPut {
			putCalls.Add(1)
			if r.Body != nil {
				if _, err := io.Copy(io.Discard, r.Body); err != nil {
					return nil, err
				}
				_ = r.Body.Close()
			}
			if dropAfterAccept.Load() {
				return nil, io.ErrUnexpectedEOF
			}
		}
		code := int(statusToReturn.Load())
		if code == 0 {
			code = http.StatusOK
		}
		return &http.Response{
			StatusCode: code,
			Status:     http.StatusText(code),
			Header:     make(http.Header),
			Body:       io.NopCloser(strings.NewReader("")),
			Request:    r,
		}, nil
	})

	adapter, err := storage.OpenS3(t.Context(), storage.S3Config{
		Endpoint:          "http://127.0.0.1:18333",
		Bucket:            "radix-test",
		AllowInsecureHTTP: true,
		AccessKeyID:       "ak",
		SecretAccessKey:   "sk",
		ConditionalWrites: storage.ConditionalWritesStrict,
		HTTPClient:        &http.Client{Transport: mockTransport},
	})
	if err != nil {
		t.Fatal(err)
	}
	defer adapter.Close()

	// Error status classification.
	statusToReturn.Store(http.StatusNotFound)
	if _, err := adapter.Stat(t.Context(), key); !errors.Is(err, storage.ErrNotFound) {
		t.Fatalf("404 -> expected ErrNotFound, got %v", err)
	}
	// Delete of missing key is idempotent (nil).
	if err := adapter.Delete(t.Context(), key); err != nil {
		t.Fatalf("Delete 404 -> expected nil, got %v", err)
	}

	statusToReturn.Store(http.StatusForbidden)
	if _, err := adapter.Stat(t.Context(), key); !errors.Is(err, storage.ErrPermission) {
		t.Fatalf("403 -> expected ErrPermission, got %v", err)
	}

	statusToReturn.Store(http.StatusPreconditionFailed)
	if _, err := adapter.Put(t.Context(), key, bytes.NewReader(payload), storage.PutOptions{
		Size: int64(len(payload)), ContentType: "text/plain", SHA256: sumHex, IfNotExists: true,
	}); !errors.Is(err, storage.ErrAlreadyExists) {
		t.Fatalf("412 -> expected ErrAlreadyExists, got %v", err)
	}

	statusToReturn.Store(http.StatusRequestedRangeNotSatisfiable)
	if _, err := adapter.OpenRange(t.Context(), key, storage.ByteRange{Start: 0, End: 10}); !errors.Is(err, storage.ErrInvalidRange) {
		t.Fatalf("416 -> expected ErrInvalidRange, got %v", err)
	}

	statusToReturn.Store(http.StatusServiceUnavailable)
	if _, err := adapter.Put(t.Context(), key, bytes.NewReader(payload), storage.PutOptions{
		Size: int64(len(payload)), ContentType: "text/plain", SHA256: sumHex, IfNotExists: true,
	}); !errors.Is(err, storage.ErrTransient) {
		t.Fatalf("503 -> expected ErrTransient, got %v", err)
	}

	// Simulated mid-response TCP drop after server read body -> ErrTransient.
	dropAfterAccept.Store(true)
	if _, err := adapter.Put(t.Context(), key, bytes.NewReader(payload), storage.PutOptions{
		Size: int64(len(payload)), ContentType: "text/plain", SHA256: sumHex, IfNotExists: true,
	}); !errors.Is(err, storage.ErrTransient) {
		t.Fatalf("TCP drop -> expected ErrTransient, got %v", err)
	}
	dropAfterAccept.Store(false)

	// Client-side checksum mismatch aborts Put BEFORE sending final byte.
	statusToReturn.Store(http.StatusOK)
	badSum := sha256.Sum256([]byte("anderer-inhalt"))
	if _, err := adapter.Put(t.Context(), key, bytes.NewReader(payload), storage.PutOptions{
		Size: int64(len(payload)), ContentType: "text/plain", SHA256: hex.EncodeToString(badSum[:]), IfNotExists: true,
	}); !errors.Is(err, storage.ErrChecksumMismatch) {
		t.Fatalf("bad checksum -> expected ErrChecksumMismatch, got %v", err)
	}

	// head_guard mode checks HeadObject before Put and refuses to overwrite when key exists (200).
	headGuardAdapter, err := storage.OpenS3(t.Context(), storage.S3Config{
		Endpoint:          "http://127.0.0.1:18333",
		Bucket:            "radix-test",
		AllowInsecureHTTP: true,
		AccessKeyID:       "ak",
		SecretAccessKey:   "sk",
		ConditionalWrites: storage.ConditionalWritesHeadGuard,
		HTTPClient:        &http.Client{Transport: mockTransport},
	})
	if err != nil {
		t.Fatal(err)
	}
	defer headGuardAdapter.Close()

	beforePuts := putCalls.Load()
	statusToReturn.Store(http.StatusOK) // HeadObject says key already exists!
	if _, err := headGuardAdapter.Put(t.Context(), key, bytes.NewReader(payload), storage.PutOptions{
		Size: int64(len(payload)), ContentType: "text/plain", SHA256: sumHex, IfNotExists: true,
	}); !errors.Is(err, storage.ErrAlreadyExists) {
		t.Fatalf("head_guard existing key -> expected ErrAlreadyExists, got %v", err)
	}
	if putCalls.Load() != beforePuts {
		t.Fatal("head_guard called PutObject despite existing object")
	}

	// Canceled caller context -> ErrCanceled.
	cCtx, cancel := context.WithCancel(t.Context())
	cancel()
	if _, err := adapter.Stat(cCtx, key); !errors.Is(err, storage.ErrCanceled) {
		t.Fatalf("canceled ctx -> expected ErrCanceled, got %v", err)
	}
}
