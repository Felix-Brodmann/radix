package database

import (
	"bufio"
	"context"
	"fmt"
	"os"
	"os/exec"
	"testing"
	"time"

	"radix.local/api/internal/database/schemagen"
)

func TestCrashRecoveryDuringMutation(t *testing.T) {
	root := testRoot(t)
	store, err := Open(t.Context(), root)
	if err != nil {
		t.Fatal(err)
	}
	project := projectFixture(t, store).ProjectID
	if err := store.Close(); err != nil {
		t.Fatal(err)
	}
	cmd := exec.Command(os.Args[0], "-test.run=^TestSQLiteCrashChild$")
	cmd.Env = append(os.Environ(), "RADIX_TEST_CRASH_DATABASE="+root.Name(), "RADIX_TEST_CRASH_PROJECT="+project)
	output, err := cmd.StdoutPipe()
	if err != nil {
		t.Fatal(err)
	}
	in, err := cmd.StdinPipe()
	if err != nil {
		t.Fatal(err)
	}
	defer in.Close()
	if err := cmd.Start(); err != nil {
		t.Fatal(err)
	}
	defer func() {
		if cmd.ProcessState == nil {
			_ = cmd.Process.Kill()
			_ = cmd.Wait()
		}
	}()
	wait := make(chan string, 1)
	go func() {
		line, _ := bufio.NewReader(output).ReadString('\n')
		wait <- line
	}()
	select {
	case line := <-wait:
		if line != "pending\n" {
			t.Fatalf("child did not reach an uncommitted mutation: %q", line)
		}
	case <-time.After(5 * time.Second):
		t.Fatal("SQLite crash fixture timed out")
	}
	if err := cmd.Process.Kill(); err != nil {
		t.Fatal(err)
	}
	if err := cmd.Wait(); err == nil {
		t.Fatal("fixture was not terminated")
	}
	recovered, err := Open(t.Context(), root)
	if err != nil {
		t.Fatal(err)
	}
	defer recovered.Close()
	assertState(t, recovered, project, 1, 1, 1)
	if _, err := recovered.WithProjectWrite(t.Context(), command(project, 101, 1), addTestOwner(testID(2))); err != nil {
		t.Fatalf("interrupted operation was consumed: %v", err)
	}
	assertState(t, recovered, project, 2, 2, 2)
	mustIntegrity(t, recovered)
}

func TestSQLiteCrashChild(t *testing.T) {
	dir := os.Getenv("RADIX_TEST_CRASH_DATABASE")
	if dir == "" {
		t.Skip("subprocess fixture")
	}
	root, err := os.OpenRoot(dir)
	if err != nil {
		t.Fatal(err)
	}
	defer root.Close()
	store, err := Open(t.Context(), root)
	if err != nil {
		t.Fatal(err)
	}
	defer store.Close()
	project := os.Getenv("RADIX_TEST_CRASH_PROJECT")
	_, err = store.WithProjectWrite(t.Context(), command(project, 101, 1),
		func(ctx context.Context, q *schemagen.Queries, snap Snapshot) (Change, error) {
			change, err := addTestOwner(testID(2))(ctx, q, snap)
			if err != nil {
				return Change{}, err
			}
			fmt.Fprintln(os.Stdout, "pending")
			_, err = bufio.NewReader(os.Stdin).ReadByte()
			return change, err
		})
	if err != nil {
		t.Fatal(err)
	}
}
