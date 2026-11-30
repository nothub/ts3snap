//go:build e2e

package e2e

import (
	"errors"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	tsraw "github.com/multiplay/go-ts3"
)

type ban struct {
	IP           string `ms:"ip"`
	Name         string `ms:"name"`
	UID          string `ms:"uid"`
	MyTSID       string `ms:"mytsid"`
	LastNickname string `ms:"lastnickname"`
	Reason       string `ms:"reason"`
	Duration     int    `ms:"duration"`
}

// wantBans covers each kind of ban target, a reason and a temporary ban.
var wantBans = []ban{
	{IP: "192.0.2.10", Reason: "e2e reason"},
	{UID: "abcdefghijklmnopqrstuvwxyz0="},
	{MyTSID: "AVMemafu4mfMsh4kbl8QCqfYCmgJ/7KWyZZ9bosm8rK5", LastNickname: "e2e nick"},
	{IP: "192.0.2.11", Duration: 3600},
	{Name: "e2e.*name"},
}

func (s *server) addBans(t *testing.T, bans []ban) {
	t.Helper()
	for _, b := range bans {
		var args []tsraw.CmdArg
		for _, a := range []struct{ k, v string }{
			{"ip", b.IP}, {"name", b.Name}, {"uid", b.UID}, {"mytsid", b.MyTSID},
			{"lastnickname", b.LastNickname}, {"banreason", b.Reason},
		} {
			if a.v != "" {
				args = append(args, tsraw.NewArg(a.k, a.v))
			}
		}
		if b.Duration > 0 {
			args = append(args, tsraw.NewArg("time", b.Duration))
		}
		s.mustQuery(t, tsraw.NewCmd("banadd").WithArgs(args...))
	}
}

func (s *server) bans(t *testing.T) []ban {
	t.Helper()
	var bans []ban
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
	return bans
}

// assertBans checks that the server has exactly want. A temporary ban
// counts with any time left up to its full duration.
func (s *server) assertBans(t *testing.T, want []ban) {
	t.Helper()
	got := s.bans(t)
	if len(got) != len(want) {
		t.Fatalf("got %d bans, want %d: %+v", len(got), len(want), got)
	}
	for _, w := range want {
		match := slices.ContainsFunc(got, func(g ban) bool {
			if w.Duration > 0 && (g.Duration <= 0 || g.Duration > w.Duration) {
				return false
			}
			if w.Duration == 0 && g.Duration != 0 {
				return false
			}
			g.Duration, w.Duration = 0, 0
			return g == w
		})
		if !match {
			t.Errorf("ban %+v missing, got %+v", w, got)
		}
	}
}

func TestBans(t *testing.T) {
	eachProto(t, func(t *testing.T, s *server, proto string) {
		file := filepath.Join(t.TempDir(), "snapshot.json")

		s.addBans(t, wantBans)
		s.mustRun(t, proto, "create", file)
		s.mustQuery(t, tsraw.NewCmd("bandelall"))
		s.mustRun(t, proto, "deploy", file)

		s.assertBans(t, wantBans)
	})
}

// TestBansFreshServer is a migration: the target has none of the bans.
func TestBansFreshServer(t *testing.T) {
	eachProtoIn(t, []string{"raw"}, func(t *testing.T, src *server, proto string) {
		dst := newServer(t)
		file := filepath.Join(t.TempDir(), "snapshot.json")

		src.addBans(t, wantBans)
		src.mustRun(t, proto, "create", file)
		dst.mustRun(t, proto, "deploy", file)

		dst.assertBans(t, wantBans)
	})
}

// A deploy keeps the server's bans, so restoring onto the same server must
// not add them twice.
func TestBansNoDuplicates(t *testing.T) {
	eachProtoIn(t, []string{"raw"}, func(t *testing.T, s *server, proto string) {
		file := filepath.Join(t.TempDir(), "snapshot.json")

		s.addBans(t, wantBans)
		s.mustRun(t, proto, "create", file)
		s.mustRun(t, proto, "deploy", file)

		s.assertBans(t, wantBans)
	})
}

func TestBansEncrypted(t *testing.T) {
	eachProtoIn(t, []string{"raw"}, func(t *testing.T, s *server, proto string) {
		file := filepath.Join(t.TempDir(), "snapshot.json")

		s.addBans(t, wantBans)
		s.mustRun(t, proto, "--secret=e2e-secret", "create", file)
		raw, err := os.ReadFile(file)
		if err != nil {
			t.Fatal(err)
		}
		if strings.Contains(string(raw), wantBans[0].IP) || !strings.Contains(string(raw), `"bans_sealed"`) {
			t.Fatal("bans stored in plain text despite --secret")
		}
		s.mustQuery(t, tsraw.NewCmd("bandelall"))
		s.mustRun(t, proto, "--secret=e2e-secret", "deploy", file)

		s.assertBans(t, wantBans)
	})
}
