//go:build e2e

package e2e

import (
	"errors"
	"path/filepath"
	"slices"
	"testing"

	tsraw "github.com/multiplay/go-ts3"
)

// An avatar file name encodes the owner's uid. ServerQuery cannot upload
// avatars, so the test writes the file into the container.
const (
	avatarName = "avatar_npkofdhmopjeplbchiopnabaigbafpnpnobpfjii"
	avatarPath = "/data/files/virtualserver_1/internal/" + avatarName
	banIP      = "192.0.2.1"
)

// TestDeployOutsideSnapshot pins what a deploy does to server data the
// snapshot does not contain, as documented in USAGE.txt. The server decides
// this, so one protocol covers it.
func TestDeployOutsideSnapshot(t *testing.T) {
	eachProtoIn(t, []string{"raw"}, func(t *testing.T, s *server, proto string) {
		file := filepath.Join(t.TempDir(), "snapshot.json")

		if err := s.ctr.CopyToContainer(t.Context(), []byte("avatar"), avatarPath, 0o644); err != nil {
			t.Fatal(err)
		}
		s.mustQuery(t, tsraw.NewCmd("banadd").WithArgs(tsraw.NewArg("ip", banIP)))
		s.mustQuery(t, tsraw.NewCmd("tokenadd").WithArgs(
			tsraw.NewArg("tokentype", 0), tsraw.NewArg("tokenid1", 6), tsraw.NewArg("tokenid2", 0)))
		if !slices.Contains(s.files(t, 0), avatarName) {
			t.Fatal("avatar not visible to the server before deploy")
		}
		if s.tokens(t) == 0 {
			t.Fatal("privilege key missing before deploy")
		}

		s.mustRun(t, proto, "create", file)
		s.mustRun(t, proto, "--keepfiles", "deploy", file)

		if slices.Contains(s.files(t, 0), avatarName) {
			t.Error("avatar kept by deploy, USAGE.txt says it is deleted")
		}
		if n := s.tokens(t); n != 0 {
			t.Errorf("%d privilege keys kept by deploy, USAGE.txt says they are deleted", n)
		}
		if !slices.Contains(s.bans(t), banIP) {
			t.Error("ban deleted by deploy, USAGE.txt says bans are kept")
		}
	})
}

func (s *server) tokens(t *testing.T) int {
	t.Helper()
	var tokens []struct {
		Token string `ms:"token"`
	}
	err := s.read(func(c *tsraw.Client) error {
		tokens = nil
		_, err := c.ExecCmd(tsraw.NewCmd("tokenlist").WithResponse(&tokens))
		var qerr *tsraw.Error
		if errors.As(err, &qerr) && qerr.ID == 1281 {
			return nil
		}
		return err
	})
	if err != nil {
		t.Fatalf("tokenlist: %v", err)
	}
	return len(tokens)
}

func (s *server) bans(t *testing.T) []string {
	t.Helper()
	var bans []struct {
		IP string `ms:"ip"`
	}
	err := s.read(func(c *tsraw.Client) error {
		bans = nil
		_, err := c.ExecCmd(tsraw.NewCmd("banlist").WithResponse(&bans))
		var qerr *tsraw.Error
		if errors.As(err, &qerr) && qerr.ID == 1281 {
			return nil
		}
		return err
	})
	if err != nil {
		t.Fatalf("banlist: %v", err)
	}
	var ips []string
	for _, b := range bans {
		ips = append(ips, b.IP)
	}
	return ips
}
