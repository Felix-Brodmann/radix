package storage_test

import (
	"bytes"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"net/url"
	"os"
	"strings"
	"sync/atomic"
	"testing"
	"time"

	"radix.local/api/internal/storage"
	"radix.local/api/internal/storage/contracttest"
)

func liveS3BaseConfig(t *testing.T) storage.S3Config {
	t.Helper()
	endpoint := strings.TrimSpace(os.Getenv("RADIX_S3_TEST_ENDPOINT"))
	if endpoint == "" {
		t.Skip("RADIX_S3_TEST_ENDPOINT not set (live SeaweedFS integration test)")
	}
	bucket := strings.TrimSpace(os.Getenv("RADIX_S3_TEST_BUCKET"))
	if bucket == "" {
		bucket = "radix-media-test"
	}
	region := strings.TrimSpace(os.Getenv("RADIX_S3_TEST_REGION"))
	if region == "" {
		region = storage.DefaultS3Region
	}
	return storage.S3Config{
		Endpoint:          endpoint,
		Region:            region,
		Bucket:            bucket,
		AllowInsecureHTTP: strings.HasPrefix(endpoint, "http://"),
		AccessKeyID:       strings.TrimSpace(os.Getenv("RADIX_S3_TEST_ACCESS_KEY_ID")),
		SecretAccessKey:   strings.TrimSpace(os.Getenv("RADIX_S3_TEST_SECRET_ACCESS_KEY")),
		ConditionalWrites: storage.ConditionalWritesStrict,
	}
}

func cleanupPrefix(t *testing.T, store storage.BlobStore, prefix string) {
	t.Helper()
	after := ""
	for {
		page, err := store.ListPrefix(t.Context(), storage.ListOptions{Prefix: prefix, AfterKey: after, MaxKeys: 200})
		if err != nil {
			return
		}
		for _, obj := range page.Objects {
			_ = store.Delete(t.Context(), obj.Key)
		}
		if !page.Truncated || page.NextCursor == "" {
			return
		}
		after = page.NextCursor
	}
}

// TestS3LiveContractSuite runs the exact same provider-neutral BlobStore compliance suite
// used for LocalFSAdapter against a real running SeaweedFS container.
func TestS3LiveContractSuite(t *testing.T) {
	base := liveS3BaseConfig(t)
	var seq atomic.Uint64
	runTag := fmt.Sprintf("run-%d", time.Now().UnixNano())

	contracttest.Run(t, func(t *testing.T) storage.BlobStore {
		t.Helper()
		cfg := base
		cfg.Prefix = fmt.Sprintf("contract/%s-%d/", runTag, seq.Add(1))
		adapter, err := storage.OpenS3(t.Context(), cfg)
		if err != nil {
			t.Fatal(err)
		}
		if err := adapter.CheckHealth(t.Context()); err != nil {
			_ = adapter.Close()
			t.Fatalf("SeaweedFS CheckHealth failed: %v", err)
		}
		t.Cleanup(func() {
			cleanupPrefix(t, adapter, "media/")
			_ = adapter.Close()
		})
		return adapter
	})
}

// TestS3LiveSecurityPaginationAndNetworkInterruption exercises live SeaweedFS auth enforcement,
// unreachable endpoints, multi-page ListPrefix pagination, project-isolated prefix deletion,
// head_guard mode, and a real TCP drop AFTER SeaweedFS commits PutObject.
func TestS3LiveSecurityPaginationAndNetworkInterruption(t *testing.T) {
	base := liveS3BaseConfig(t)
	runPrefix := fmt.Sprintf("live-%d/", time.Now().UnixNano())

	cfg := base
	cfg.Prefix = runPrefix
	adapter, err := storage.OpenS3(t.Context(), cfg)
	if err != nil {
		t.Fatal(err)
	}
	defer func() {
		cleanupPrefix(t, adapter, "media/")
		_ = adapter.Close()
	}()
	if err := adapter.CheckHealth(t.Context()); err != nil {
		t.Fatalf("CheckHealth failed: %v", err)
	}

	// 1. Unauthenticated raw HTTP request to private bucket must be rejected (403).
	rawResp, err := http.Get(strings.TrimRight(base.Endpoint, "/") + "/" + base.Bucket + "/")
	if err != nil {
		t.Fatal(err)
	}
	_ = rawResp.Body.Close()
	if rawResp.StatusCode != http.StatusForbidden && rawResp.StatusCode != http.StatusUnauthorized {
		t.Fatalf("unauthenticated bucket access returned HTTP %d, expected 401/403", rawResp.StatusCode)
	}

	// 2. Invalid credentials -> ErrPermission.
	badCredsCfg := cfg
	badCredsCfg.AccessKeyID = "invalid-access-key"
	badCredsCfg.SecretAccessKey = "invalid-secret-key"
	badAdapter, err := storage.OpenS3(t.Context(), badCredsCfg)
	if err != nil {
		t.Fatal(err)
	}
	defer badAdapter.Close()
	if err := badAdapter.CheckHealth(t.Context()); !errors.Is(err, storage.ErrPermission) {
		t.Fatalf("invalid credentials CheckHealth: expected ErrPermission, got %v", err)
	}

	// 3. Unreachable S3 endpoint -> ErrTransient.
	downCfg := cfg
	downCfg.Endpoint = "http://127.0.0.1:1"
	downCfg.RequestTimeout = 2 * time.Second
	downAdapter, err := storage.OpenS3(t.Context(), downCfg)
	if err != nil {
		t.Fatal(err)
	}
	defer downAdapter.Close()
	if err := downAdapter.CheckHealth(t.Context()); !errors.Is(err, storage.ErrTransient) {
		t.Fatalf("unreachable endpoint CheckHealth: expected ErrTransient, got %v", err)
	}

	// 4. Multi-page ListPrefix pagination & project-isolated prefix deletion (25 objects in projA, 5 in projB).
	const (
		projA = "01939cc9-0800-7000-8000-00000000484a"
		projB = "01939cc9-0800-7000-8000-00000000484b"
	)
	contentA := []byte("Synthetisches-Dokument-Projekt-A")
	sumA := sha256.Sum256(contentA)
	hexA := hex.EncodeToString(sumA[:])
	contentB := []byte("Synthetisches-Dokument-Projekt-B-Unangetastet")
	sumB := sha256.Sum256(contentB)
	hexB := hex.EncodeToString(sumB[:])

	for i := range 25 {
		k := fmt.Sprintf("media/%s/01939cc9-0800-7000-8000-%012x", projA, 100+i)
		if _, err := adapter.Put(t.Context(), k, bytes.NewReader(contentA), storage.PutOptions{
			Size: int64(len(contentA)), ContentType: "application/pdf", SHA256: hexA, IfNotExists: true,
		}); err != nil {
			t.Fatalf("Put %s failed: %v", k, err)
		}
	}
	for i := range 5 {
		k := fmt.Sprintf("media/%s/01939cc9-0800-7000-8000-%012x", projB, 200+i)
		if _, err := adapter.Put(t.Context(), k, bytes.NewReader(contentB), storage.PutOptions{
			Size: int64(len(contentB)), ContentType: "image/jpeg", SHA256: hexB, IfNotExists: true,
		}); err != nil {
			t.Fatalf("Put %s failed: %v", k, err)
		}
	}

	// Paginate projA with MaxKeys=7 -> must traverse 4 pages and return all 25 keys in strict order.
	var seenA []string
	pages := 0
	after := ""
	for {
		page, err := adapter.ListPrefix(t.Context(), storage.ListOptions{
			Prefix: "media/" + projA + "/", AfterKey: after, MaxKeys: 7,
		})
		if err != nil {
			t.Fatal(err)
		}
		pages++
		for _, obj := range page.Objects {
			if len(seenA) > 0 && obj.Key <= seenA[len(seenA)-1] {
				t.Fatalf("non-lexicographical order: %q after %q", obj.Key, seenA[len(seenA)-1])
			}
			seenA = append(seenA, obj.Key)
		}
		if !page.Truncated {
			break
		}
		after = page.NextCursor
	}
	if len(seenA) != 25 || pages < 4 {
		t.Fatalf("expected 25 keys across >=4 pages, got %d keys in %d pages", len(seenA), pages)
	}

	// Delete all projA objects across pages; verify projA empty and projB completely intact with SHA-256.
	for _, k := range seenA {
		if err := adapter.Delete(t.Context(), k); err != nil {
			t.Fatalf("Delete %s failed: %v", k, err)
		}
	}
	afterDelA, err := adapter.ListPrefix(t.Context(), storage.ListOptions{Prefix: "media/" + projA + "/"})
	if err != nil || len(afterDelA.Objects) != 0 {
		t.Fatalf("projA not empty after delete: %d (%v)", len(afterDelA.Objects), err)
	}
	afterDelB, err := adapter.ListPrefix(t.Context(), storage.ListOptions{Prefix: "media/" + projB + "/"})
	if err != nil || len(afterDelB.Objects) != 5 {
		t.Fatalf("projB affected by projA delete: %d (%v)", len(afterDelB.Objects), err)
	}
	stB, err := adapter.Open(t.Context(), afterDelB.Objects[0].Key)
	if err != nil {
		t.Fatal(err)
	}
	gotB, _ := io.ReadAll(stB.Body)
	_ = stB.Body.Close()
	gotSumB := sha256.Sum256(gotB)
	if hex.EncodeToString(gotSumB[:]) != hexB {
		t.Fatal("projB object checksum mismatch")
	}

	// 5. head_guard mode against live SeaweedFS refuses overwriting an existing object.
	guardCfg := cfg
	guardCfg.ConditionalWrites = storage.ConditionalWritesHeadGuard
	guardAdapter, err := storage.OpenS3(t.Context(), guardCfg)
	if err != nil {
		t.Fatal(err)
	}
	defer guardAdapter.Close()
	if _, err := guardAdapter.Put(t.Context(), afterDelB.Objects[0].Key, bytes.NewReader(contentA), storage.PutOptions{
		Size: int64(len(contentA)), ContentType: "text/plain", SHA256: hexA, IfNotExists: true,
	}); !errors.Is(err, storage.ErrAlreadyExists) {
		t.Fatalf("head_guard overwrite expected ErrAlreadyExists, got %v", err)
	}

	// 6. Real network interruption AFTER SeaweedFS commits PutObject and BEFORE returning HTTP response!
	targetURL, err := url.Parse(base.Endpoint)
	if err != nil {
		t.Fatal(err)
	}
	var dropNextPut atomic.Bool
	dropNextPut.Store(true)
	proxy := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		outReq := r.Clone(r.Context())
		outReq.URL.Scheme = targetURL.Scheme
		outReq.URL.Host = targetURL.Host
		outReq.RequestURI = ""
		resp, err := http.DefaultTransport.RoundTrip(outReq)
		if err != nil {
			w.WriteHeader(http.StatusBadGateway)
			return
		}
		defer resp.Body.Close()
		_, _ = io.Copy(io.Discard, resp.Body)
		// SeaweedFS has ALREADY committed the PutObject (200 OK). Now sever the TCP connection!
		if r.Method == http.MethodPut && resp.StatusCode < 300 && dropNextPut.CompareAndSwap(true, false) {
			if hj, ok := w.(http.Hijacker); ok {
				if conn, _, herr := hj.Hijack(); herr == nil {
					_ = conn.Close()
					return
				}
			}
		}
		for k, vals := range resp.Header {
			for _, v := range vals {
				w.Header().Add(k, v)
			}
		}
		w.WriteHeader(resp.StatusCode)
	}))
	defer proxy.Close()

	proxyCfg := cfg
	proxyCfg.Endpoint = proxy.URL
	proxyAdapter, err := storage.OpenS3(t.Context(), proxyCfg)
	if err != nil {
		t.Fatal(err)
	}
	defer proxyAdapter.Close()

	ambiguousKey := "media/" + projA + "/01939cc9-0800-7000-8000-00000000dead"
	if _, err := proxyAdapter.Put(t.Context(), ambiguousKey, bytes.NewReader(contentA), storage.PutOptions{
		Size: int64(len(contentA)), ContentType: "application/pdf", SHA256: hexA, IfNotExists: true,
	}); !errors.Is(err, storage.ErrTransient) {
		t.Fatalf("real post-commit TCP drop: expected ErrTransient, got %v", err)
	}
	// Confirm SeaweedFS actually HAS the object despite the client receiving a network error!
	if info, err := adapter.Stat(t.Context(), ambiguousKey); err != nil || info.Size != int64(len(contentA)) {
		t.Fatalf("expected committed object on SeaweedFS after post-commit TCP drop, got info=%+v err=%v", info, err)
	}
	// Idempotent Delete cleans it up cleanly.
	if err := adapter.Delete(t.Context(), ambiguousKey); err != nil {
		t.Fatalf("cleanup Delete after post-commit drop failed: %v", err)
	}
}
