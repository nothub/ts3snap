//go:build e2e

package e2e

import (
	"path/filepath"
	"testing"
)

func TestEnvCredentials(t *testing.T) {
	eachProtoIn(t, ftProtocols, func(t *testing.T, s *server, proto string) {
		file := filepath.Join(t.TempDir(), "snapshot.json")
		env := []string{"TS3SNAP_USER=" + adminUser, "TS3SNAP_PASS=" + adminPass}

		if _, err := s.ts3snapEnv(proto, env, "create", file); err != nil {
			t.Fatal(err)
		}
	})
}

func TestEnvCredentialsFlagWins(t *testing.T) {
	eachProtoIn(t, ftProtocols, func(t *testing.T, s *server, proto string) {
		file := filepath.Join(t.TempDir(), "snapshot.json")
		env := []string{"TS3SNAP_USER=nobody", "TS3SNAP_PASS=wrong"}

		_, err := s.ts3snapEnv(proto, env, "--user="+adminUser, "--pass="+adminPass, "create", file)
		if err != nil {
			t.Fatal(err)
		}
	})
}
