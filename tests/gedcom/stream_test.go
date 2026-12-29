// This experiment measures a bounded line reader, without parsing GEDCOM records.
package gedcomprobe

import (
	"bufio"
	"bytes"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestBoundedScanWithFiftyThousandRecords(t *testing.T) {
	file, err := os.Create(filepath.Join(t.TempDir(), "synthetic.ged"))
	if err != nil {
		t.Fatal(err)
	}
	defer file.Close()

	output := bufio.NewWriter(file)
	fmt.Fprintln(output, "0 HEAD\n1 GEDC\n2 VERS 7.0")
	for person := 1; person <= 50_000; person++ {
		fmt.Fprintf(output, "0 @I%d@ INDI\n1 NAME Person%d /Scanprobe/\n", person, person)
	}
	fmt.Fprintln(output, "0 TRLR")
	if err := output.Flush(); err != nil {
		t.Fatal(err)
	}
	size, err := file.Seek(0, 1)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := file.Seek(0, 0); err != nil {
		t.Fatal(err)
	}

	scanner := bufio.NewScanner(file)
	scanner.Buffer(make([]byte, 4096), 64*1024)
	records := 0
	lines := 0
	for scanner.Scan() {
		lines++
		if bytes.HasPrefix(scanner.Bytes(), []byte("0 @I")) {
			records++
		}
	}
	if err := scanner.Err(); err != nil {
		t.Fatal(err)
	}
	if records != 50_000 || lines != 100_004 {
		t.Fatalf("got %d records and %d lines", records, lines)
	}
	t.Logf("%d bytes, %d lines, %d person markers", size, lines, records)
}

func TestLineReaderStopsAtLimit(t *testing.T) {
	scanner := bufio.NewScanner(strings.NewReader("0 HEAD\n1 NOTE " + strings.Repeat("X", 65*1024)))
	scanner.Buffer(make([]byte, 4096), 64*1024)
	if !scanner.Scan() || scanner.Scan() || !errors.Is(scanner.Err(), bufio.ErrTooLong) {
		t.Fatalf("overlong line was not rejected: %v", scanner.Err())
	}
}
