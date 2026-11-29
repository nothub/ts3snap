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

func TestEnvSecret(t *testing.T) {
	eachProtoIn(t, []string{"raw"}, func(t *testing.T, s *server, proto string) {
		file := filepath.Join(t.TempDir(), "snapshot.json")
		env := []string{"TS3SNAP_SECRET=e2e-secret"}

		s.createChannel(t, "e2e")
		if _, err := s.run(proto, env, "", append(s.creds(proto), "create", file)...); err != nil {
			t.Fatal(err)
		}
		s.deleteChannel(t, "e2e")

		// Fails only if create picked up the secret from the env.
		if _, err := s.ts3snap(proto, "deploy", file); err == nil {
			t.Fatal("deploy without secret succeeded, snapshot is not encrypted")
		}
		if _, err := s.run(proto, env, "", append(s.creds(proto), "deploy", file)...); err != nil {
			t.Fatal(err)
		}
		if !s.hasChannel(t, "e2e") {
			t.Fatal("channel missing after deploy")
		}
	})
}
