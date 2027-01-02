package media_test

import (
	"bufio"
	"bytes"
	"context"
	"database/sql"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"net/url"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strings"
	"sync"
	"sync/atomic"
	"testing"
	"time"

	_ "modernc.org/sqlite"

	"radix.local/api/internal/database"
	"radix.local/api/internal/media"
	"radix.local/api/internal/storage"
)

func liveS3MediaConfig(t *testing.T, prefix string) storage.S3Config {
	t.Helper()
	endpoint := strings.TrimSpace(os.Getenv("RADIX_S3_TEST_ENDPOINT"))
	if endpoint == "" {
		t.Skip("RADIX_S3_TEST_ENDPOINT not set (live SeaweedFS media integration test)")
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
		Prefix:            prefix,
		AllowInsecureHTTP: strings.HasPrefix(endpoint, "http://"),
		AccessKeyID:       strings.TrimSpace(os.Getenv("RADIX_S3_TEST_ACCESS_KEY_ID")),
		SecretAccessKey:   strings.TrimSpace(os.Getenv("RADIX_S3_TEST_SECRET_ACCESS_KEY")),
		ConditionalWrites: storage.ConditionalWritesStrict,
	}
}

func cleanupS3MediaPrefix(t *testing.T, store storage.BlobStore, prefix string) {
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

// TestMediaS3LiveJournalNetworkDropAndCrashRecovery verifies ADR 0014 two-stage media publish,
// real TCP drops AFTER SeaweedFS accepted PutObject, and genuine OS SIGKILL process crashes
// against a live SeaweedFS container.
func TestMediaS3LiveJournalNetworkDropAndCrashRecovery(t *testing.T) {
	if runtime.GOOS == "windows" {
		t.Skip("POSIX SIGKILL crash harness")
	}
	runPrefix := fmt.Sprintf("media-live-%d/", time.Now().UnixNano())
	baseCfg := liveS3MediaConfig(t, runPrefix)

	directBlobs, err := storage.OpenS3(t.Context(), baseCfg)
	if err != nil {
		t.Fatal(err)
	}
	defer func() {
		cleanupS3MediaPrefix(t, directBlobs, "media/")
		_ = directBlobs.Close()
	}()
	if err := directBlobs.CheckHealth(t.Context()); err != nil {
		t.Fatalf("SeaweedFS CheckHealth failed: %v", err)
	}

	pdfBytes := makeSyntheticPDF(4)
	wantSHA := sha256Of(pdfBytes)

	// 1. REAL NETWORK INTERRUPTION: SeaweedFS commits PutObject (200 OK), then TCP socket drops
	// BEFORE Radix receives the HTTP response. Verify journal cleans orphan & replay/retry succeeds!
	t.Run("RealNetworkDropAfterSeaweedFSPutCommit", func(t *testing.T) {
		targetURL, err := url.Parse(baseCfg.Endpoint)
		if err != nil {
			t.Fatal(err)
		}
		var dropNextPut atomic.Bool
		dropNextPut.Store(true)
		var committedOnS3 atomic.Bool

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
			body, _ := io.ReadAll(resp.Body)
			if r.Method == http.MethodPut && resp.StatusCode < 300 && dropNextPut.CompareAndSwap(true, false) {
				committedOnS3.Store(true)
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
			_, _ = w.Write(body)
		}))
		defer proxy.Close()

		root, err := os.OpenRoot(t.TempDir())
		if err != nil {
			t.Fatal(err)
		}
		defer root.Close()
		store, err := database.Open(t.Context(), root)
		if err != nil {
			t.Fatal(err)
		}
		defer store.Close()
		actor, _ := store.LocalActor(t.Context())
		proj, err := store.CreateProject(t.Context(), actor, "01939cc9-0800-7000-8000-000000048401", database.ProjectSeed{Name: "S3 NetDrop"})
		if err != nil {
			t.Fatal(err)
		}
		proxyCfg := baseCfg
		proxyCfg.Endpoint = proxy.URL
		proxyBlobs, err := storage.OpenS3(t.Context(), proxyCfg)
		if err != nil {
			t.Fatal(err)
		}
		defer proxyBlobs.Close()
		spool, err := media.OpenSpool(root, 4, 32<<20)
		if err != nil {
			t.Fatal(err)
		}
		defer spool.Close()
		svc := media.NewService(store, proxyBlobs, spool, nil)

		const opID = "01939cc9-0800-7000-8000-000000048402"
		publishOnce := func() (database.WriteResult, error) {
			sf, err := spool.Acquire(t.Context(), bytes.NewReader(pdfBytes), media.MaxFileBytes)
			if err != nil {
				return database.WriteResult{}, err
			}
			defer sf.Close()
			meta, err := media.InspectFile(sf.File, sf.Size, "application/pdf")
			if err != nil {
				return database.WriteResult{}, err
			}
			meta.SHA256 = sf.SHA256
			return svc.Publish(t.Context(), media.PublishInput{
				ProjectID: proj.ProjectID, ActorID: actor, OperationID: opID, ExpectedRevision: 1,
				Route: "/api/v1/trees/" + proj.ProjectID + "/media", OriginalFilename: "netdrop.pdf",
				Metadata: meta, Spool: sf,
			})
		}

		if _, err := publishOnce(); !errors.Is(err, storage.ErrTransient) {
			t.Fatalf("expected ErrTransient on real post-Put TCP drop, got %v", err)
		}
		if !committedOnS3.Load() {
			t.Fatal("proxy did not observe real SeaweedFS 200 OK before TCP drop")
		}
		// Journal cleanup must have removed the orphaned S3 object from SeaweedFS!
		if err := svc.Recover(t.Context(), true); err != nil {
			t.Fatal(err)
		}
		listed, err := directBlobs.ListPrefix(t.Context(), storage.ListOptions{Prefix: "media/" + proj.ProjectID + "/"})
		if err != nil || len(listed.Objects) != 0 {
			t.Fatalf("orphan object remained in SeaweedFS after post-Put TCP drop: %+v (%v)", listed.Objects, err)
		}

		// Client retries with the exact same Operation-Id & If-Project-Revision: 1 -> succeeds!
		res, err := publishOnce()
		if err != nil || res.Status != 201 || res.Receipt.Revision != 2 {
			t.Fatalf("retry after post-Put TCP drop failed: %+v (%v)", res, err)
		}
		listedAfter, err := directBlobs.ListPrefix(t.Context(), storage.ListOptions{Prefix: "media/" + proj.ProjectID + "/"})
		if err != nil || len(listedAfter.Objects) != 1 {
			t.Fatalf("expected 1 committed object in SeaweedFS, got %d (%v)", len(listedAfter.Objects), err)
		}
		st, err := directBlobs.Open(t.Context(), listedAfter.Objects[0].Key)
		if err != nil {
			t.Fatal(err)
		}
		gotBytes, _ := io.ReadAll(st.Body)
		_ = st.Body.Close()
		if sha256Of(gotBytes) != wantSHA {
			t.Fatal("checksum mismatch on SeaweedFS after retry")
		}
	})

	// 2. REAL SIGKILL SUBPROCESS CRASHES against live SeaweedFS!
	runS3CrashChild := func(t *testing.T, dataDir, projectID, actorID, stage, opID, prefix string) {
		t.Helper()
		cmd := exec.Command(os.Args[0], "-test.run=^TestMediaS3CrashChild$")
		cmd.Env = append(os.Environ(),
			"RADIX_S3_CRASH_DIR="+dataDir,
			"RADIX_S3_CRASH_PROJECT="+projectID,
			"RADIX_S3_CRASH_ACTOR="+actorID,
			"RADIX_S3_CRASH_STAGE="+stage,
			"RADIX_S3_CRASH_OP="+opID,
			"RADIX_S3_CRASH_PREFIX="+prefix,
		)
		stdout, err := cmd.StdoutPipe()
		if err != nil {
			t.Fatal(err)
		}
		stdin, err := cmd.StdinPipe()
		if err != nil {
			t.Fatal(err)
		}
		defer stdin.Close()
		if err := cmd.Start(); err != nil {
			t.Fatal(err)
		}
		defer func() {
			if cmd.ProcessState == nil {
				_ = cmd.Process.Kill()
				_ = cmd.Wait()
			}
		}()
		ready := make(chan string, 1)
		go func() {
			line, _ := bufio.NewReader(stdout).ReadString('\n')
			ready <- line
		}()
		select {
		case line := <-ready:
			if line != "S3_CRASH_READY\n" {
				t.Fatalf("stage %s: unexpected child handshake %q", stage, line)
			}
		case <-time.After(15 * time.Second):
			t.Fatalf("stage %s: S3 crash child timed out", stage)
		}
		if err := cmd.Process.Kill(); err != nil {
			t.Fatal(err)
		}
		if err := cmd.Wait(); err == nil {
			t.Fatalf("stage %s: child exited normally instead of SIGKILL", stage)
		}
	}

	verifySQLite := func(t *testing.T, dataDir string) {
		t.Helper()
		dsn := url.URL{Scheme: "file", Path: filepath.Join(dataDir, database.Filename), RawQuery: "mode=ro"}
		db, err := sql.Open("sqlite", dsn.String())
		if err != nil {
			t.Fatal(err)
		}
		defer db.Close()
		var ok string
		if err := db.QueryRowContext(t.Context(), "PRAGMA integrity_check").Scan(&ok); err != nil || ok != "ok" {
			t.Fatalf("integrity_check=%q (%v)", ok, err)
		}
		var fks int
		if err := db.QueryRowContext(t.Context(), "SELECT count(*) FROM pragma_foreign_key_check").Scan(&fks); err != nil || fks != 0 {
			t.Fatalf("foreign_key_check=%d (%v)", fks, err)
		}
	}

	t.Run("SIGKILL_AfterS3Put_BeforeDBCommit_RemovesOrphanFromSeaweedFS", func(t *testing.T) {
		dataDir := filepath.Join(t.TempDir(), "data")
		_ = os.MkdirAll(dataDir, 0o700)
		root, _ := os.OpenRoot(dataDir)
		store, _ := database.Open(t.Context(), root)
		actor, _ := store.LocalActor(t.Context())
		proj, _ := store.CreateProject(t.Context(), actor, "01939cc9-0800-7000-8000-000000048411", database.ProjectSeed{Name: "S3 Crash Put"})
		_ = store.Close()
		_ = root.Close()

		subPrefix := runPrefix + "crash-put/"
		const op = "01939cc9-0800-7000-8000-000000048412"
		runS3CrashChild(t, dataDir, proj.ProjectID, actor, "after_put", op, subPrefix)

		s3Check, _ := storage.OpenS3(t.Context(), liveS3MediaConfig(t, subPrefix))
		defer s3Check.Close()
		preList, _ := s3Check.ListPrefix(t.Context(), storage.ListOptions{Prefix: "media/" + proj.ProjectID + "/"})
		if len(preList.Objects) != 1 {
			t.Fatalf("expected 1 orphan object in SeaweedFS right after SIGKILL, got %d", len(preList.Objects))
		}

		// Restart & StartupRecover must delete orphan from SeaweedFS!
		root2, _ := os.OpenRoot(dataDir)
		defer root2.Close()
		store2, _ := database.Open(t.Context(), root2)
		defer store2.Close()
		spool2, _ := media.OpenSpool(root2, 4, 32<<20)
		defer spool2.Close()
		svc2 := media.NewService(store2, s3Check, spool2, nil)
		if err := svc2.StartupRecover(t.Context()); err != nil {
			t.Fatal(err)
		}
		postList, _ := s3Check.ListPrefix(t.Context(), storage.ListOptions{Prefix: "media/" + proj.ProjectID + "/"})
		if len(postList.Objects) != 0 {
			t.Fatalf("orphan object survived StartupRecover in SeaweedFS: %+v", postList.Objects)
		}
		verifySQLite(t, dataDir)
	})

	t.Run("SIGKILL_AfterDBCommit_PreservesSeaweedFSObjectAndReplays", func(t *testing.T) {
		dataDir := filepath.Join(t.TempDir(), "data")
		_ = os.MkdirAll(dataDir, 0o700)
		root, _ := os.OpenRoot(dataDir)
		store, _ := database.Open(t.Context(), root)
		actor, _ := store.LocalActor(t.Context())
		proj, _ := store.CreateProject(t.Context(), actor, "01939cc9-0800-7000-8000-000000048421", database.ProjectSeed{Name: "S3 Crash Commit"})
		_ = store.Close()
		_ = root.Close()

		subPrefix := runPrefix + "crash-commit/"
		const op = "01939cc9-0800-7000-8000-000000048422"
		runS3CrashChild(t, dataDir, proj.ProjectID, actor, "after_commit", op, subPrefix)

		s3Check, _ := storage.OpenS3(t.Context(), liveS3MediaConfig(t, subPrefix))
		defer s3Check.Close()
		root2, _ := os.OpenRoot(dataDir)
		defer root2.Close()
		store2, _ := database.Open(t.Context(), root2)
		defer store2.Close()
		spool2, _ := media.OpenSpool(root2, 4, 32<<20)
		defer spool2.Close()
		svc2 := media.NewService(store2, s3Check, spool2, nil)
		if err := svc2.StartupRecover(t.Context()); err != nil {
			t.Fatal(err)
		}
		listed, _ := s3Check.ListPrefix(t.Context(), storage.ListOptions{Prefix: "media/" + proj.ProjectID + "/"})
		if len(listed.Objects) != 1 {
			t.Fatalf("committed SeaweedFS object missing after recovery: %d", len(listed.Objects))
		}
		st, _ := s3Check.Open(t.Context(), listed.Objects[0].Key)
		got, _ := io.ReadAll(st.Body)
		_ = st.Body.Close()
		if sha256Of(got) != wantSHA {
			t.Fatal("SeaweedFS checksum mismatch after crash-after-commit")
		}
		// Replay returns 201 without creating a duplicate object!
		sf, _ := spool2.Acquire(t.Context(), bytes.NewReader(pdfBytes), media.MaxFileBytes)
		defer sf.Close()
		meta, _ := media.InspectFile(sf.File, sf.Size, "application/pdf")
		meta.SHA256 = sf.SHA256
		replayed, err := svc2.Publish(t.Context(), media.PublishInput{
			ProjectID: proj.ProjectID, ActorID: actor, OperationID: op, ExpectedRevision: 1,
			Route: "/api/v1/trees/" + proj.ProjectID + "/media", OriginalFilename: "s3crash.pdf",
			Metadata: meta, Spool: sf,
		})
		if err != nil || replayed.Status != 201 || replayed.Receipt.Revision != 2 {
			t.Fatalf("S3 replay failed: %+v (%v)", replayed, err)
		}
		listedAfter, _ := s3Check.ListPrefix(t.Context(), storage.ListOptions{Prefix: "media/" + proj.ProjectID + "/"})
		if len(listedAfter.Objects) != 1 {
			t.Fatalf("S3 replay created duplicate object: %d", len(listedAfter.Objects))
		}
		verifySQLite(t, dataDir)
	})

	t.Run("SIGKILL_AfterProjectDelete_CleansOnlyDeletedProjectInSeaweedFS", func(t *testing.T) {
		dataDir := filepath.Join(t.TempDir(), "data")
		_ = os.MkdirAll(dataDir, 0o700)
		subPrefix := runPrefix + "crash-projdel/"
		s3Store, _ := storage.OpenS3(t.Context(), liveS3MediaConfig(t, subPrefix))
		defer s3Store.Close()

		root, _ := os.OpenRoot(dataDir)
		store, _ := database.Open(t.Context(), root)
		actor, _ := store.LocalActor(t.Context())
		victim, _ := store.CreateProject(t.Context(), actor, "01939cc9-0800-7000-8000-000000048431", database.ProjectSeed{Name: "Victim S3"})
		safe, _ := store.CreateProject(t.Context(), actor, "01939cc9-0800-7000-8000-000000048432", database.ProjectSeed{Name: "Safe S3"})
		spool, _ := media.OpenSpool(root, 4, 32<<20)
		svc := media.NewService(store, s3Store, spool, nil)

		for idx, pid := range []string{victim.ProjectID, safe.ProjectID} {
			sf, _ := spool.Acquire(t.Context(), bytes.NewReader(pdfBytes), media.MaxFileBytes)
			meta, _ := media.InspectFile(sf.File, sf.Size, "application/pdf")
			meta.SHA256 = sf.SHA256
			if _, err := svc.Publish(t.Context(), media.PublishInput{
				ProjectID: pid, ActorID: actor, OperationID: fmt.Sprintf("01939cc9-0800-7000-8000-00000004844%d", idx),
				ExpectedRevision: 1, Route: "/api/v1/trees/" + pid + "/media", OriginalFilename: "doc.pdf", Metadata: meta, Spool: sf,
			}); err != nil {
				t.Fatal(err)
			}
			_ = sf.Close()
		}
		_ = spool.Close()
		_ = store.Close()
		_ = root.Close()

		runS3CrashChild(t, dataDir, victim.ProjectID, actor, "after_project_delete", "", subPrefix)

		root2, _ := os.OpenRoot(dataDir)
		defer root2.Close()
		store2, _ := database.Open(t.Context(), root2)
		defer store2.Close()
		spool2, _ := media.OpenSpool(root2, 4, 32<<20)
		defer spool2.Close()
		svc2 := media.NewService(store2, s3Store, spool2, nil)
		if err := svc2.StartupRecover(t.Context()); err != nil {
			t.Fatal(err)
		}
		vList, _ := s3Store.ListPrefix(t.Context(), storage.ListOptions{Prefix: "media/" + victim.ProjectID + "/"})
		if len(vList.Objects) != 0 {
			t.Fatalf("victim objects survived in SeaweedFS: %+v", vList.Objects)
		}
		sList, _ := s3Store.ListPrefix(t.Context(), storage.ListOptions{Prefix: "media/" + safe.ProjectID + "/"})
		if len(sList.Objects) != 1 {
			t.Fatalf("safe project objects affected in SeaweedFS: %d", len(sList.Objects))
		}
		st, _ := s3Store.Open(t.Context(), sList.Objects[0].Key)
		got, _ := io.ReadAll(st.Body)
		_ = st.Body.Close()
		if sha256Of(got) != wantSHA {
			t.Fatal("safe project SeaweedFS checksum corrupted")
		}
		verifySQLite(t, dataDir)
	})
}

func TestMediaS3CrashChild(t *testing.T) {
	dir := os.Getenv("RADIX_S3_CRASH_DIR")
	if dir == "" {
		t.Skip("subprocess S3 crash fixture")
	}
	projectID := os.Getenv("RADIX_S3_CRASH_PROJECT")
	actorID := os.Getenv("RADIX_S3_CRASH_ACTOR")
	stage := os.Getenv("RADIX_S3_CRASH_STAGE")
	opID := os.Getenv("RADIX_S3_CRASH_OP")
	prefix := os.Getenv("RADIX_S3_CRASH_PREFIX")

	root, err := os.OpenRoot(dir)
	if err != nil {
		t.Fatal(err)
	}
	defer root.Close()
	store, err := database.Open(t.Context(), root)
	if err != nil {
		t.Fatal(err)
	}
	defer store.Close()

	waitForKill := func() error {
		fmt.Fprintln(os.Stdout, "S3_CRASH_READY")
		_, err := bufio.NewReader(os.Stdin).ReadByte()
		return err
	}

	if stage == "after_project_delete" {
		rev := int64(2)
		if err := store.DeleteProject(t.Context(), projectID, actorID, &rev, "delete"); err != nil {
			t.Fatal(err)
		}
		_ = waitForKill()
		return
	}

	s3Store, err := storage.OpenS3(t.Context(), liveS3MediaConfig(t, prefix))
	if err != nil {
		t.Fatal(err)
	}
	defer s3Store.Close()
	spool, err := media.OpenSpool(root, 4, 32<<20)
	if err != nil {
		t.Fatal(err)
	}
	defer spool.Close()
	svc := media.NewService(store, s3Store, spool, nil)

	switch stage {
	case "after_put":
		svc.SetHooks(media.PublishHooks{
			AfterBlobPut: func(context.Context, string, string) error { return waitForKill() },
		})
	case "after_commit":
		svc.SetHooks(media.PublishHooks{
			AfterCommit: func(context.Context, string, string, database.WriteResult) error { return waitForKill() },
		})
	default:
		t.Fatalf("unknown stage %q", stage)
	}

	pdfBytes := makeSyntheticPDF(4)
	sf, err := spool.Acquire(t.Context(), bytes.NewReader(pdfBytes), media.MaxFileBytes)
	if err != nil {
		t.Fatal(err)
	}
	defer sf.Close()
	meta, err := media.InspectFile(sf.File, sf.Size, "application/pdf")
	if err != nil {
		t.Fatal(err)
	}
	meta.SHA256 = sf.SHA256
	_, _ = svc.Publish(t.Context(), media.PublishInput{
		ProjectID: projectID, ActorID: actorID, OperationID: opID, ExpectedRevision: 1,
		Route: "/api/v1/trees/" + projectID + "/media", OriginalFilename: "s3crash.pdf",
		Metadata: meta, Spool: sf,
	})
}

// TestCompareLocalFSAndSeaweedFSPerformance measures identical workloads up to ~50 MiB
// on both LocalFSAdapter and live SeaweedFS when RADIX_MEDIA_BENCH=1 and RADIX_S3_TEST_ENDPOINT are set.
func TestCompareLocalFSAndSeaweedFSPerformance(t *testing.T) {
	if os.Getenv("RADIX_MEDIA_BENCH") != "1" {
		t.Skip("RADIX_MEDIA_BENCH != 1")
	}
	runPrefix := fmt.Sprintf("bench-%d/", time.Now().UnixNano())
	s3Cfg := liveS3MediaConfig(t, runPrefix)

	s3Adapter, err := storage.OpenS3(t.Context(), s3Cfg)
	if err != nil {
		t.Fatal(err)
	}
	defer func() {
		cleanupS3MediaPrefix(t, s3Adapter, "media/")
		_ = s3Adapter.Close()
	}()
	if err := s3Adapter.CheckHealth(t.Context()); err != nil {
		t.Fatal(err)
	}

	localAdapter, err := storage.OpenLocalFSDir(filepath.Join(t.TempDir(), "local-blobs"))
	if err != nil {
		t.Fatal(err)
	}
	defer localAdapter.Close()

	sizes := []struct {
		label string
		bytes int
	}{
		{"64KiB", 64 << 10},
		{"1MiB", 1 << 20},
		{"10MiB", 10 << 20},
		{"50MiB", 49<<20 + 512<<10},
	}

	// Pre-generate payloads once so both backends measure identical bytes.
	payloads := make([][]byte, len(sizes))
	for i, sz := range sizes {
		payloads[i] = makeSizedSyntheticPDF(sz.bytes)
	}

	runBackend := func(t *testing.T, name string, blobs storage.BlobStore) {
		t.Helper()
		root, _ := os.OpenRoot(t.TempDir())
		defer root.Close()
		store, _ := database.Open(t.Context(), root)
		defer store.Close()
		actor, _ := store.LocalActor(t.Context())
		proj, _ := store.CreateProject(t.Context(), actor, "01939cc9-0800-7000-8000-000000049001", database.ProjectSeed{Name: name})
		spool, _ := media.OpenSpool(root, 4, 256<<20)
		defer spool.Close()
		svc := media.NewService(store, blobs, spool, nil)

		var rev int64 = 1
		opNum := 9000
		for i, sz := range sizes {
			data := payloads[i]
			upStart := time.Now()
			sf, err := spool.Acquire(t.Context(), bytes.NewReader(data), media.MaxFileBytes)
			if err != nil {
				t.Fatal(err)
			}
			peakSpool := spool.ActiveBytes()
			meta, err := media.InspectFile(sf.File, sf.Size, "application/pdf")
			if err != nil {
				_ = sf.Close()
				t.Fatal(err)
			}
			meta.SHA256 = sf.SHA256
			opNum++
			res, err := svc.Publish(t.Context(), media.PublishInput{
				ProjectID: proj.ProjectID, ActorID: actor,
				OperationID: fmt.Sprintf("01939cc9-0800-7000-8000-%012x", opNum), ExpectedRevision: rev,
				Route: "/api/v1/trees/" + proj.ProjectID + "/media", OriginalFilename: sz.label + ".pdf",
				Metadata: meta, Spool: sf,
			})
			_ = sf.Close()
			upDur := time.Since(upStart)
			if err != nil {
				t.Fatalf("%s Publish(%s) failed: %v", name, sz.label, err)
			}
			rev++

			key := "media/" + proj.ProjectID + "/" + res.Receipt.Created[0].ID

			runtime.GC()
			var memBefore, memAfter runtime.MemStats
			runtime.ReadMemStats(&memBefore)
			dlStart := time.Now()
			st, err := blobs.Open(t.Context(), key)
			if err != nil {
				t.Fatal(err)
			}
			n, err := storage.CopyWithContext(t.Context(), io.Discard, st.Body)
			_ = st.Body.Close()
			dlDur := time.Since(dlStart)
			runtime.ReadMemStats(&memAfter)
			if err != nil || n != int64(len(data)) {
				t.Fatalf("%s Open(%s) failed: n=%d err=%v", name, sz.label, n, err)
			}

			rngStart := time.Now()
			off := max(int64(0), int64(len(data))-65536)
			rst, err := blobs.OpenRange(t.Context(), key, storage.ByteRange{Start: off, End: int64(len(data)) - 1})
			if err != nil {
				t.Fatal(err)
			}
			_, err = io.Copy(io.Discard, rst.Body)
			_ = rst.Body.Close()
			rngDur := time.Since(rngStart)
			if err != nil {
				t.Fatal(err)
			}

			t.Logf("BENCH backend=%s size=%s bytes=%d upload=%s download=%s range64k=%s dl_alloc=%dB peak_spool=%dB",
				name, sz.label, len(data), upDur.Round(time.Microsecond), dlDur.Round(time.Microsecond),
				rngDur.Round(time.Microsecond), memAfter.TotalAlloc-memBefore.TotalAlloc, peakSpool)
		}

		// Parallel 4x10MiB uploads + downloads.
		const workers = 4
		parData := payloads[2] // 10 MiB
		parProjs := make([]string, workers)
		for w := range workers {
			opNum++
			p, _ := store.CreateProject(t.Context(), actor, fmt.Sprintf("01939cc9-0800-7000-8000-%012x", opNum),
				database.ProjectSeed{Name: fmt.Sprintf("%s-par-%d", name, w)})
			parProjs[w] = p.ProjectID
		}
		var wg sync.WaitGroup
		keys := make([]string, workers)
		errs := make([]error, workers)
		parStart := time.Now()
		for w := range workers {
			opNum++
			op := fmt.Sprintf("01939cc9-0800-7000-8000-%012x", opNum)
			wg.Add(1)
			go func(idx int, opID string) {
				defer wg.Done()
				sf, err := spool.Acquire(t.Context(), bytes.NewReader(parData), media.MaxFileBytes)
				if err != nil {
					errs[idx] = err
					return
				}
				defer sf.Close()
				meta, err := media.InspectFile(sf.File, sf.Size, "application/pdf")
				if err != nil {
					errs[idx] = err
					return
				}
				meta.SHA256 = sf.SHA256
				res, err := svc.Publish(t.Context(), media.PublishInput{
					ProjectID: parProjs[idx], ActorID: actor, OperationID: opID, ExpectedRevision: 1,
					Route: "/api/v1/trees/" + parProjs[idx] + "/media", OriginalFilename: "par.pdf",
					Metadata: meta, Spool: sf,
				})
				if err != nil {
					errs[idx] = err
					return
				}
				keys[idx] = "media/" + parProjs[idx] + "/" + res.Receipt.Created[0].ID
			}(w, op)
		}
		wg.Wait()
		parUpDur := time.Since(parStart)
		for i, err := range errs {
			if err != nil {
				t.Fatalf("%s parallel upload %d failed: %v", name, i, err)
			}
		}
		parDLStart := time.Now()
		for w := range workers {
			wg.Add(1)
			go func(idx int) {
				defer wg.Done()
				st, err := blobs.Open(t.Context(), keys[idx])
				if err != nil {
					errs[idx] = err
					return
				}
				defer st.Body.Close()
				_, errs[idx] = io.Copy(io.Discard, st.Body)
			}(w)
		}
		wg.Wait()
		parDLDur := time.Since(parDLStart)
		for i, err := range errs {
			if err != nil {
				t.Fatalf("%s parallel download %d failed: %v", name, i, err)
			}
		}

		// Multi-page ListPrefix benchmark (60 objects, MaxKeys=15 -> 4 pages).
		const listProj = "01939cc9-0800-7000-8000-000000049999"
		tiny := []byte("list-bench")
		tinySHA := sha256Of(tiny)
		for k := range 60 {
			key := fmt.Sprintf("media/%s/01939cc9-0800-7000-8000-%012x", listProj, 1000+k)
			if _, err := blobs.Put(t.Context(), key, bytes.NewReader(tiny), storage.PutOptions{
				Size: int64(len(tiny)), ContentType: "text/plain", SHA256: tinySHA, IfNotExists: true,
			}); err != nil {
				t.Fatal(err)
			}
		}
		listStart := time.Now()
		after, pages, totalListed := "", 0, 0
		for {
			pg, err := blobs.ListPrefix(t.Context(), storage.ListOptions{Prefix: "media/" + listProj + "/", AfterKey: after, MaxKeys: 15})
			if err != nil {
				t.Fatal(err)
			}
			pages++
			totalListed += len(pg.Objects)
			if !pg.Truncated {
				break
			}
			after = pg.NextCursor
		}
		listDur := time.Since(listStart)
		if totalListed != 60 || pages != 4 {
			t.Fatalf("%s ListPrefix got %d objects in %d pages, want 60 in 4", name, totalListed, pages)
		}

		t.Logf("BENCH backend=%s parallel=4x10MiB upload=%s download=%s list60_4pages=%s",
			name, parUpDur.Round(time.Microsecond), parDLDur.Round(time.Microsecond), listDur.Round(time.Microsecond))
	}

	t.Run("LocalFS", func(t *testing.T) { runBackend(t, "localfs", localAdapter) })
	t.Run("SeaweedFS", func(t *testing.T) { runBackend(t, "seaweedfs", s3Adapter) })
}
