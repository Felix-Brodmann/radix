package main

import (
	"bufio"
	"bytes"
	"errors"
	"net"
	"net/http"
	"net/url"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strings"
	"syscall"
	"testing"
	"time"
)

func TestMain(m *testing.M) {
	if len(os.Args) > 1 && os.Args[1] == "--radix-test-process" {
		os.Args = append(os.Args[:1], os.Args[2:]...)
		os.Exit(run())
	}
	os.Exit(m.Run())
}

func process(args ...string) *exec.Cmd {
	return exec.Command(os.Args[0], append([]string{"--radix-test-process"}, args...)...)
}

func TestLocalProcessLifecycle(t *testing.T) {
	if runtime.GOOS == "windows" {
		t.Skip("POSIX signal and crash lifecycle")
	}
	dir := filepath.Join(t.TempDir(), "data")
	first, launch, diagnostics := startProcess(t, dir)
	if launch.Hostname() != "127.0.0.1" || launch.Port() == "" || launch.Path != "/auth/local" {
		t.Fatal("expected a local launch URL on a bound port")
	}
	client := &http.Client{Timeout: 2 * time.Second, CheckRedirect: func(*http.Request, []*http.Request) error {
		return http.ErrUseLastResponse
	}}
	res, err := client.Get("http://" + launch.Host + "/healthz")
	if err != nil {
		t.Fatal(err)
	}
	res.Body.Close()
	if res.StatusCode != http.StatusNoContent {
		t.Fatalf("unexpected readiness: %s", res.Status)
	}

	exitMessage(t, 1, "verwendet dieses Datenverzeichnis bereits", "--data-dir", dir, "--no-browser")
	exitMessage(t, 1, "ist belegt", "--data-dir", filepath.Join(t.TempDir(), "data"), "--listen", launch.Host, "--no-browser")
	if res, err := client.Get(launch.String()); err != nil {
		t.Fatal("rejected second instance disrupted the first")
	} else {
		res.Body.Close()
		if res.StatusCode != http.StatusSeeOther {
			t.Fatalf("unexpected bootstrap status: %s", res.Status)
		}
	}

	stopProcess(t, first, syscall.SIGTERM)
	if !strings.Contains(diagnostics.String(), "Radix beendet") || strings.Contains(diagnostics.String(), launch.RawQuery) {
		t.Fatal("missing shutdown diagnostic or launch link disclosed")
	}
	if connection, err := net.DialTimeout("tcp", launch.Host, 500*time.Millisecond); err == nil {
		connection.Close()
		t.Fatal("the TCP listener survived shutdown")
	}
	if info, err := os.Stat(filepath.Join(dir, "genealogy.db")); err != nil || info.Size() == 0 {
		t.Fatal("SQLite schema was not initialized")
	}

	second, _, _ := startProcess(t, dir)
	stopProcess(t, second, os.Kill)
	if _, err := os.Stat(filepath.Join(dir, "radix.lock")); err != nil {
		t.Fatal("missing stable lock file after simulated crash")
	}
	third, _, _ := startProcess(t, dir)
	stopProcess(t, third, os.Interrupt)
}

func TestInvalidStartupConfiguration(t *testing.T) {
	exitMessage(t, 2, "127.0.0.1:<Port>", "--listen", "0.0.0.0:0", "--no-browser")
	exitMessage(t, 2, "HTTP-Standardport 80", "--listen", "127.0.0.1:80", "--no-browser")
	file := filepath.Join(t.TempDir(), "ordinary-file")
	if err := os.WriteFile(file, []byte("fixture"), 0600); err != nil {
		t.Fatal(err)
	}
	exitMessage(t, 1, "Datenverzeichnis vorbereiten", "--data-dir", file, "--no-browser")
	exitMessage(t, 1, "Git-Arbeitsverzeichnis", "--data-dir", "../..", "--no-browser")
	exitMessage(t, 1, "Installationsverzeichnis", "--data-dir", filepath.Dir(os.Args[0]), "--no-browser")

	if runtime.GOOS != "windows" {
		link := filepath.Join(t.TempDir(), "alias")
		if err := os.Symlink(t.TempDir(), link); err != nil {
			t.Fatal(err)
		}
		exitMessage(t, 1, "symbolischer Link", "--data-dir", link, "--no-browser")
		dir := t.TempDir()
		if err := os.Chmod(dir, 0755); err != nil {
			t.Fatal(err)
		}
		exitMessage(t, 1, "privat sein", "--data-dir", dir, "--no-browser")
		private := filepath.Join(t.TempDir(), "private")
		if err := os.Mkdir(private, 0700); err != nil {
			t.Fatal(err)
		}
		lock := filepath.Join(private, "radix.lock")
		if err := os.Symlink(file, lock); err != nil {
			t.Fatal(err)
		}
		exitMessage(t, 1, "unerwarteter Dateityp", "--data-dir", filepath.Dir(lock), "--no-browser")
	}
}

func startProcess(t *testing.T, dir string) (*exec.Cmd, *url.URL, *bytes.Buffer) {
	t.Helper()
	return awaitProcess(t, process("--data-dir", dir, "--listen", "127.0.0.1:0", "--no-browser"))
}

func awaitProcess(t *testing.T, cmd *exec.Cmd) (*exec.Cmd, *url.URL, *bytes.Buffer) {
	t.Helper()
	logs := new(bytes.Buffer)
	cmd.Stderr = logs
	pipe, err := cmd.StdoutPipe()
	if err != nil {
		t.Fatal(err)
	}
	if err := cmd.Start(); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() {
		if cmd.ProcessState == nil {
			_ = cmd.Process.Kill()
			_ = cmd.Wait()
		}
	})
	line := make(chan string, 1)
	go func() {
		text, _ := bufio.NewReader(pipe).ReadString('\n')
		line <- strings.TrimSpace(text)
	}()
	select {
	case value := <-line:
		parsed, err := url.Parse(value)
		if err != nil || parsed.Scheme != "http" {
			t.Fatal("missing launch URL")
		}
		return cmd, parsed, logs
	case <-time.After(5 * time.Second):
		t.Fatal("timeout waiting for local process")
		return nil, nil, nil
	}
}

func stopProcess(t *testing.T, cmd *exec.Cmd, signal os.Signal) {
	t.Helper()
	if err := cmd.Process.Signal(signal); err != nil {
		t.Fatal(err)
	}
	finished := make(chan error, 1)
	go func() { finished <- cmd.Wait() }()
	select {
	case err := <-finished:
		if signal != os.Kill && err != nil {
			t.Fatal(err)
		}
	case <-time.After(8 * time.Second):
		_ = cmd.Process.Kill()
		<-finished
		t.Fatal("timeout stopping local process")
	}
}

func exitMessage(t *testing.T, code int, message string, args ...string) {
	t.Helper()
	output, err := process(args...).CombinedOutput()
	var exit *exec.ExitError
	if !errors.As(err, &exit) || exit.ExitCode() != code || !strings.Contains(string(output), message) {
		t.Fatalf("expected exit %d and %q, got %v (%s)", code, message, err, output)
	}
}

func TestCorruptDatabasePreventsReadiness(t *testing.T) {
	if runtime.GOOS == "windows" {
		t.Skip("private fixture directory uses POSIX permissions")
	}
	dir := filepath.Join(t.TempDir(), "data")
	if err := os.Mkdir(dir, 0700); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(dir, "genealogy.db"), []byte(strings.Repeat("damaged fixture", 32)), 0600); err != nil {
		t.Fatal(err)
	}
	out, err := process("--data-dir", dir, "--no-browser").CombinedOutput()
	var exit *exec.ExitError
	if !errors.As(err, &exit) || exit.ExitCode() != 1 || !strings.Contains(string(out), "beschädigte SQLite-Datenbank") {
		t.Fatalf("expected corrupt database startup failure, got %v (%s)", err, out)
	}
	if strings.Contains(string(out), "Radix gestartet") || strings.Contains(string(out), "/auth/local") {
		t.Fatal("application announced readiness after database initialization failed")
	}
}
