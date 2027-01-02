package media_test

import (
	"bufio"
	"bytes"
	"context"
	"database/sql"
	"fmt"
	"io"
	"net/url"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"testing"
	"time"

	_ "modernc.org/sqlite"

	"radix.local/api/internal/database"
	"radix.local/api/internal/database/schemagen"
	"radix.local/api/internal/media"
	"radix.local/api/internal/storage"
)

// TestRealProcessCrashRecovery exercises genuine OS process termination (SIGKILL) at every
// critical persistence boundary of the two-stage media publish and delete workflows (ADR 0014).
func TestRealProcessCrashRecovery(t *testing.T) {
	if runtime.GOOS == "windows" {
		t.Skip("POSIX SIGKILL crash harness")
	}

	pdfBytes := makeSyntheticPDF(3)
	wantSHA := sha256Of(pdfBytes)

	runCrashChild := func(t *testing.T, dataDir, projectID, actorID, stage, opID string) {
		t.Helper()
		cmd := exec.Command(os.Args[0], "-test.run=^TestMediaCrashChild$")
		cmd.Env = append(os.Environ(),
			"RADIX_MEDIA_CRASH_DIR="+dataDir,
			"RADIX_MEDIA_CRASH_PROJECT="+projectID,
			"RADIX_MEDIA_CRASH_ACTOR="+actorID,
			"RADIX_MEDIA_CRASH_STAGE="+stage,
			"RADIX_MEDIA_CRASH_OP="+opID,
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
			if line != "CRASH_READY\n" {
				t.Fatalf("stage %s: unexpected child handshake %q", stage, line)
			}
		case <-time.After(10 * time.Second):
			t.Fatalf("stage %s: crash child timed out", stage)
		}
		// Genuine hard process termination (SIGKILL) - no defers, no cleanup!
		if err := cmd.Process.Kill(); err != nil {
			t.Fatal(err)
		}
		if err := cmd.Wait(); err == nil {
			t.Fatalf("stage %s: child exited normally instead of SIGKILL", stage)
		}
	}

	verifySQLiteIntegrity := func(t *testing.T, dataDir string) {
		t.Helper()
		dsn := url.URL{Scheme: "file", Path: filepath.Join(dataDir, database.Filename), RawQuery: "mode=ro"}
		db, err := sql.Open("sqlite", dsn.String())
		if err != nil {
			t.Fatal(err)
		}
		defer db.Close()
		var ok string
		if err := db.QueryRowContext(t.Context(), "PRAGMA integrity_check").Scan(&ok); err != nil || ok != "ok" {
			t.Fatalf("integrity_check = %q (%v)", ok, err)
		}
		var fkCount int
		if err := db.QueryRowContext(t.Context(), "SELECT count(*) FROM pragma_foreign_key_check").Scan(&fkCount); err != nil || fkCount != 0 {
			t.Fatalf("foreign_key_check = %d (%v)", fkCount, err)
		}
	}

	// Stage 1: Real SIGKILL after Phase-1 journal reservation (before BlobStore.Put).
	t.Run("SIGKILL_AfterJournalReserve_BeforePut", func(t *testing.T) {
		dataDir := filepath.Join(t.TempDir(), "data")
		if err := os.MkdirAll(dataDir, 0o700); err != nil {
			t.Fatal(err)
		}
		root, _ := os.OpenRoot(dataDir)
		store, err := database.Open(t.Context(), root)
		if err != nil {
			t.Fatal(err)
		}
		actor, _ := store.LocalActor(t.Context())
		proj, err := store.CreateProject(t.Context(), actor, "01939cc9-0800-7000-8000-000000001001", database.ProjectSeed{Name: "Crash 1"})
		if err != nil {
			t.Fatal(err)
		}
		_ = store.Close()
		_ = root.Close()

		const op = "01939cc9-0800-7000-8000-000000001010"
		runCrashChild(t, dataDir, proj.ProjectID, actor, "after_reserve", op)

		// Restart and run StartupRecover.
		root2, _ := os.OpenRoot(dataDir)
		defer root2.Close()
		store2, err := database.Open(t.Context(), root2)
		if err != nil {
			t.Fatal(err)
		}
		defer store2.Close()
		blobs2, _ := storage.OpenLocalFS(root2, "blobs")
		defer blobs2.Close()
		spool2, _ := media.OpenSpool(root2, 4, 32<<20)
		defer spool2.Close()
		svc2 := media.NewService(store2, blobs2, spool2, nil)
		if err := svc2.StartupRecover(t.Context()); err != nil {
			t.Fatal(err)
		}
		listed, err := blobs2.ListPrefix(t.Context(), storage.ListOptions{Prefix: "media/" + proj.ProjectID + "/"})
		if err != nil || len(listed.Objects) != 0 {
			t.Fatalf("expected 0 blobs after crash-before-Put recovery, got %d (%v)", len(listed.Objects), err)
		}
		// Operation-Id must still be reusable for a clean retry!
		sf, _ := spool2.Acquire(t.Context(), bytes.NewReader(pdfBytes), media.MaxFileBytes)
		defer sf.Close()
		meta, _ := media.InspectFile(sf.File, sf.Size, "application/pdf")
		meta.SHA256 = sf.SHA256
		if _, err := svc2.Publish(t.Context(), media.PublishInput{
			ProjectID: proj.ProjectID, ActorID: actor, OperationID: op, ExpectedRevision: 1,
			Route: "/api/v1/trees/" + proj.ProjectID + "/media", OriginalFilename: "retry.pdf", Metadata: meta, Spool: sf,
		}); err != nil {
			t.Fatalf("retry after crash-before-Put failed: %v", err)
		}
		verifySQLiteIntegrity(t, dataDir)
	})

	// Stage 2: Real SIGKILL after Phase-2 BlobStore.Put succeeded, BEFORE Phase-3 DB commit!
	t.Run("SIGKILL_AfterBlobPut_BeforeDBCommit", func(t *testing.T) {
		dataDir := filepath.Join(t.TempDir(), "data")
		if err := os.MkdirAll(dataDir, 0o700); err != nil {
			t.Fatal(err)
		}
		root, _ := os.OpenRoot(dataDir)
		store, _ := database.Open(t.Context(), root)
		actor, _ := store.LocalActor(t.Context())
		proj, _ := store.CreateProject(t.Context(), actor, "01939cc9-0800-7000-8000-000000002001", database.ProjectSeed{Name: "Crash 2"})
		_ = store.Close()
		_ = root.Close()

		const op = "01939cc9-0800-7000-8000-000000002010"
		runCrashChild(t, dataDir, proj.ProjectID, actor, "after_put", op)

		// Before recovery, orphan blob IS physically present on disk!
		blobsPre, _ := storage.OpenLocalFSDir(filepath.Join(dataDir, "blobs"))
		preList, _ := blobsPre.ListPrefix(t.Context(), storage.ListOptions{Prefix: "media/" + proj.ProjectID + "/"})
		_ = blobsPre.Close()
		if len(preList.Objects) != 1 {
			t.Fatalf("expected 1 orphan blob on disk right after SIGKILL, got %d", len(preList.Objects))
		}

		// Restart & StartupRecover must delete the unreferenced orphan blob and clean tmp/uploads!
		root2, _ := os.OpenRoot(dataDir)
		defer root2.Close()
		store2, _ := database.Open(t.Context(), root2)
		defer store2.Close()
		blobs2, _ := storage.OpenLocalFS(root2, "blobs")
		defer blobs2.Close()
		spool2, _ := media.OpenSpool(root2, 4, 32<<20)
		defer spool2.Close()
		svc2 := media.NewService(store2, blobs2, spool2, nil)
		if err := svc2.StartupRecover(t.Context()); err != nil {
			t.Fatal(err)
		}
		postList, _ := blobs2.ListPrefix(t.Context(), storage.ListOptions{Prefix: "media/" + proj.ProjectID + "/"})
		if len(postList.Objects) != 0 {
			t.Fatalf("orphan blob survived StartupRecover: %+v", postList.Objects)
		}
		// Ensure DB has 0 media rows and revision is still 1.
		var mediaCount int
		_ = store2.WithProjectRead(t.Context(), proj.ProjectID, actor, database.Viewer, func(txCtx context.Context, q *schemagen.Queries, snap database.Snapshot) error {
			if snap.Revision != 1 {
				t.Fatalf("revision mutated to %d despite crash before commit", snap.Revision)
			}
			rows, err := q.PageMedia(txCtx, schemagen.PageMediaParams{ProjectID: proj.ProjectID, AfterID: "", PageSize: 10})
			mediaCount = len(rows)
			return err
		})
		if mediaCount != 0 {
			t.Fatalf("unexpected visible media after crash before commit: %d", mediaCount)
		}
		verifySQLiteIntegrity(t, dataDir)
	})

	// Stage 3: Real SIGKILL AFTER Phase-3 DB commit, BEFORE returning response to client!
	t.Run("SIGKILL_AfterDBCommit_PreservesBlobAndSupportsReplay", func(t *testing.T) {
		dataDir := filepath.Join(t.TempDir(), "data")
		if err := os.MkdirAll(dataDir, 0o700); err != nil {
			t.Fatal(err)
		}
		root, _ := os.OpenRoot(dataDir)
		store, _ := database.Open(t.Context(), root)
		actor, _ := store.LocalActor(t.Context())
		proj, _ := store.CreateProject(t.Context(), actor, "01939cc9-0800-7000-8000-000000003001", database.ProjectSeed{Name: "Crash 3"})
		_ = store.Close()
		_ = root.Close()

		const op = "01939cc9-0800-7000-8000-000000003010"
		runCrashChild(t, dataDir, proj.ProjectID, actor, "after_commit", op)

		root2, _ := os.OpenRoot(dataDir)
		defer root2.Close()
		store2, _ := database.Open(t.Context(), root2)
		defer store2.Close()
		blobs2, _ := storage.OpenLocalFS(root2, "blobs")
		defer blobs2.Close()
		spool2, _ := media.OpenSpool(root2, 4, 32<<20)
		defer spool2.Close()
		svc2 := media.NewService(store2, blobs2, spool2, nil)
		if err := svc2.StartupRecover(t.Context()); err != nil {
			t.Fatal(err)
		}

		// Blob MUST still exist with intact SHA-256!
		listed, _ := blobs2.ListPrefix(t.Context(), storage.ListOptions{Prefix: "media/" + proj.ProjectID + "/"})
		if len(listed.Objects) != 1 {
			t.Fatalf("committed blob missing after recovery: %d", len(listed.Objects))
		}
		stream, err := blobs2.Open(t.Context(), listed.Objects[0].Key)
		if err != nil {
			t.Fatal(err)
		}
		gotBytes, _ := io.ReadAll(stream.Body)
		_ = stream.Body.Close()
		if sha256Of(gotBytes) != wantSHA {
			t.Fatal("committed blob checksum mismatch after SIGKILL + restart")
		}

		// Client repeats the exact same upload with original Operation-Id & If-Project-Revision: 1 -> replay!
		sf, _ := spool2.Acquire(t.Context(), bytes.NewReader(pdfBytes), media.MaxFileBytes)
		defer sf.Close()
		meta, _ := media.InspectFile(sf.File, sf.Size, "application/pdf")
		meta.SHA256 = sf.SHA256
		replayed, err := svc2.Publish(t.Context(), media.PublishInput{
			ProjectID: proj.ProjectID, ActorID: actor, OperationID: op, ExpectedRevision: 1,
			Route: "/api/v1/trees/" + proj.ProjectID + "/media", OriginalFilename: "crash.pdf", Metadata: meta, Spool: sf,
		})
		if err != nil || replayed.Status != 201 || replayed.Receipt.Revision != 2 {
			t.Fatalf("replay after crash-after-commit failed: %+v (%v)", replayed, err)
		}
		// Must still have only 1 blob (no duplicate!).
		listedAfter, _ := blobs2.ListPrefix(t.Context(), storage.ListOptions{Prefix: "media/" + proj.ProjectID + "/"})
		if len(listedAfter.Objects) != 1 {
			t.Fatalf("replay created duplicate blob: %d", len(listedAfter.Objects))
		}
		verifySQLiteIntegrity(t, dataDir)
	})

	// Stage 4: Real SIGKILL after Project Delete DB commit (delete_prefix pending), before BlobStore cleanup!
	t.Run("SIGKILL_AfterProjectDeleteCommit_CleansOnlyDeletedProject", func(t *testing.T) {
		dataDir := filepath.Join(t.TempDir(), "data")
		if err := os.MkdirAll(dataDir, 0o700); err != nil {
			t.Fatal(err)
		}
		root, _ := os.OpenRoot(dataDir)
		store, _ := database.Open(t.Context(), root)
		actor, _ := store.LocalActor(t.Context())
		projVictim, _ := store.CreateProject(t.Context(), actor, "01939cc9-0800-7000-8000-000000004001", database.ProjectSeed{Name: "Victim"})
		projSafe, _ := store.CreateProject(t.Context(), actor, "01939cc9-0800-7000-8000-000000004002", database.ProjectSeed{Name: "Survivor"})
		blobs, _ := storage.OpenLocalFS(root, "blobs")
		spool, _ := media.OpenSpool(root, 4, 32<<20)
		svc := media.NewService(store, blobs, spool, nil)

		// Publish one PDF into each project.
		for idx, pid := range []string{projVictim.ProjectID, projSafe.ProjectID} {
			sf, _ := spool.Acquire(t.Context(), bytes.NewReader(pdfBytes), media.MaxFileBytes)
			meta, _ := media.InspectFile(sf.File, sf.Size, "application/pdf")
			meta.SHA256 = sf.SHA256
			if _, err := svc.Publish(t.Context(), media.PublishInput{
				ProjectID: pid, ActorID: actor, OperationID: fmt.Sprintf("01939cc9-0800-7000-8000-00000000401%d", idx),
				ExpectedRevision: 1, Route: "/api/v1/trees/" + pid + "/media", OriginalFilename: "doc.pdf", Metadata: meta, Spool: sf,
			}); err != nil {
				t.Fatal(err)
			}
			_ = sf.Close()
		}
		_ = spool.Close()
		_ = blobs.Close()
		_ = store.Close()
		_ = root.Close()

		// Child deletes projVictim in SQLite (recording delete_prefix) and gets SIGKILLed before touching blobs!
		runCrashChild(t, dataDir, projVictim.ProjectID, actor, "after_project_delete", "")

		// Restart & StartupRecover must wipe projVictim's blobs while preserving projSafe 100% intact!
		root2, _ := os.OpenRoot(dataDir)
		defer root2.Close()
		store2, _ := database.Open(t.Context(), root2)
		defer store2.Close()
		blobs2, _ := storage.OpenLocalFS(root2, "blobs")
		defer blobs2.Close()
		spool2, _ := media.OpenSpool(root2, 4, 32<<20)
		defer spool2.Close()
		svc2 := media.NewService(store2, blobs2, spool2, nil)
		if err := svc2.StartupRecover(t.Context()); err != nil {
			t.Fatal(err)
		}

		victimObjs, _ := blobs2.ListPrefix(t.Context(), storage.ListOptions{Prefix: "media/" + projVictim.ProjectID + "/"})
		if len(victimObjs.Objects) != 0 {
			t.Fatalf("deleted project blobs survived recovery: %+v", victimObjs.Objects)
		}
		safeObjs, _ := blobs2.ListPrefix(t.Context(), storage.ListOptions{Prefix: "media/" + projSafe.ProjectID + "/"})
		if len(safeObjs.Objects) != 1 {
			t.Fatalf("sibling project blobs affected: got %d", len(safeObjs.Objects))
		}
		stream, _ := blobs2.Open(t.Context(), safeObjs.Objects[0].Key)
		gotSafe, _ := io.ReadAll(stream.Body)
		_ = stream.Body.Close()
		if sha256Of(gotSafe) != wantSHA {
			t.Fatal("sibling project blob checksum corrupted")
		}
		verifySQLiteIntegrity(t, dataDir)
	})
}

func TestMediaCrashChild(t *testing.T) {
	dir := os.Getenv("RADIX_MEDIA_CRASH_DIR")
	if dir == "" {
		t.Skip("subprocess crash fixture")
	}
	projectID := os.Getenv("RADIX_MEDIA_CRASH_PROJECT")
	actorID := os.Getenv("RADIX_MEDIA_CRASH_ACTOR")
	stage := os.Getenv("RADIX_MEDIA_CRASH_STAGE")
	opID := os.Getenv("RADIX_MEDIA_CRASH_OP")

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
		fmt.Fprintln(os.Stdout, "CRASH_READY")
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

	blobs, err := storage.OpenLocalFS(root, "blobs")
	if err != nil {
		t.Fatal(err)
	}
	defer blobs.Close()
	spool, err := media.OpenSpool(root, 4, 32<<20)
	if err != nil {
		t.Fatal(err)
	}
	defer spool.Close()
	svc := media.NewService(store, blobs, spool, nil)

	switch stage {
	case "after_reserve":
		svc.SetHooks(media.PublishHooks{
			AfterJournalReserve: func(context.Context, string, string) error { return waitForKill() },
		})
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

	pdfBytes := makeSyntheticPDF(3)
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
		Route: "/api/v1/trees/" + projectID + "/media", OriginalFilename: "crash.pdf", Metadata: meta, Spool: sf,
	})
}
