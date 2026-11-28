//go:build e2e

package e2e

import (
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"testing"
)

// The protocol does not affect file naming, so one is enough.
var nameProtocols = []string{"raw"}

func TestCreateDefaultName(t *testing.T) {
	eachProtoIn(t, nameProtocols, func(t *testing.T, s *server, proto string) {
		dir := t.TempDir()

		if _, err := s.ts3snapIn(dir, proto, "create"); err != nil {
			t.Fatal(err)
		}

		assertDatedSnapshot(t, dir, s.host)
	})
}

func TestCreateIntoDir(t *testing.T) {
	eachProtoIn(t, nameProtocols, func(t *testing.T, s *server, proto string) {
		dir := t.TempDir()

		s.mustRun(t, proto, "create", dir)

		assertDatedSnapshot(t, dir, s.host)
	})
}

func TestCreateKeepsDatedFile(t *testing.T) {
	eachProtoIn(t, nameProtocols, func(t *testing.T, s *server, proto string) {
		dir := t.TempDir()
		s.mustRun(t, proto, "create", dir)
		file := assertDatedSnapshot(t, dir, s.host)
		if err := os.WriteFile(file, []byte("keep"), 0o600); err != nil {
			t.Fatal(err)
		}

		out, err := s.ts3snap(proto, "create", dir)
		if err == nil {
			t.Fatal("second create into the same dir succeeded")
		}
		if !strings.Contains(out, "already exists") {
			t.Fatalf("no already exists error in output:\n%s", out)
		}
		if b, _ := os.ReadFile(file); string(b) != "keep" {
			t.Fatal("existing snapshot file was overwritten")
		}
	})
}

func TestCreateExplicitPathOverwrites(t *testing.T) {
	eachProtoIn(t, nameProtocols, func(t *testing.T, s *server, proto string) {
		file := filepath.Join(t.TempDir(), "snapshot.json")
		if err := os.WriteFile(file, []byte("old"), 0o600); err != nil {
			t.Fatal(err)
		}

		s.mustRun(t, proto, "create", file)

		if b, _ := os.ReadFile(file); string(b) == "old" {
			t.Fatal("explicit snapshot path was not overwritten")
		}
	})
}

// assertDatedSnapshot fails t unless dir holds exactly one file, named
// <host>-<YYYY-MM-DD>.json, and returns its path.
func assertDatedSnapshot(t *testing.T, dir, host string) string {
	t.Helper()
	entries, err := os.ReadDir(dir)
	if err != nil {
		t.Fatal(err)
	}
	if len(entries) != 1 {
		t.Fatalf("want one file in %s, got %d", dir, len(entries))
	}
	name := entries[0].Name()
	// A pattern instead of today's date, so a run across midnight passes.
	want := regexp.MustCompile(`^` + regexp.QuoteMeta(host) + `-\d{4}-\d{2}-\d{2}\.json$`)
	if !want.MatchString(name) {
		t.Fatalf("snapshot file name %q does not match %s", name, want)
	}
	return filepath.Join(dir, name)
}
