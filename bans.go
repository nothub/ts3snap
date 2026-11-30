package main

import (
	"errors"
	"fmt"
	"log"
	"strings"
	"time"

	tsweb "github.com/jkoenig134/go-ts3"
	tsraw "github.com/multiplay/go-ts3"
)

// Ban is a server ban. TeamSpeak's own snapshot leaves bans out, and a
// deploy keeps the bans already on the server.
type Ban struct {
	IP           string `json:"ip,omitempty" ms:"ip"`
	Name         string `json:"name,omitempty" ms:"name"`
	UID          string `json:"uid,omitempty" ms:"uid"`
	MyTSID       string `json:"mytsid,omitempty" ms:"mytsid"`
	LastNickname string `json:"lastnickname,omitempty" ms:"lastnickname"`
	Reason       string `json:"reason,omitempty" ms:"reason"`
	// Created is a unix timestamp. Duration is in seconds, 0 is permanent.
	Created  int64 `json:"created" ms:"created"`
	Duration int64 `json:"duration" ms:"duration"`
}

type banKey struct{ ip, name, uid, mytsid string }

func (b Ban) key() banKey { return banKey{b.IP, b.Name, b.UID, b.MyTSID} }

// missingBans returns the bans of want that have does not match, with
// Duration set to the time left at now. Expired bans are dropped.
func missingBans(have, want []Ban, now time.Time) []Ban {
	present := map[banKey]bool{}
	for _, b := range have {
		present[b.key()] = true
	}
	var out []Ban
	for _, b := range want {
		if present[b.key()] {
			continue
		}
		if b.Duration > 0 {
			left := b.Created + b.Duration - now.Unix()
			if left <= 0 {
				continue
			}
			b.Duration = left
		}
		present[b.key()] = true
		out = append(out, b)
	}
	return out
}

func listBansRaw(c *tsraw.Client) ([]Ban, error) {
	var bans []Ban
	err := execRetry(c, tsraw.NewCmd("banlist").WithResponse(&bans))
	var qerr *tsraw.Error
	if errors.As(err, &qerr) && qerr.ID == errEmptyResult {
		return nil, nil
	}
	return bans, err
}

func restoreBansRaw(c *tsraw.Client, bans []Ban) error {
	have, err := listBansRaw(c)
	if err != nil {
		return fmt.Errorf("list bans: %w", err)
	}
	add := missingBans(have, bans, time.Now())
	for _, b := range add {
		args := []tsraw.CmdArg{}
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
		if err := execRetry(c, tsraw.NewCmd("banadd").WithArgs(args...)); err != nil {
			return fmt.Errorf("add ban: %w", err)
		}
	}
	logBansAdded(len(add))
	return nil
}

func listBansWeb(c *tsweb.TeamspeakHttpClient) ([]Ban, error) {
	list, err := c.BanList(tsweb.BanListRequest{})
	if err != nil {
		// An empty ban list is error 1281 to the server. The web client only
		// reports it in the error text.
		if strings.Contains(err.Error(), fmt.Sprint(errEmptyResult)) {
			return nil, nil
		}
		return nil, err
	}
	var bans []Ban
	for _, b := range *list {
		ban := Ban{IP: b.IP, Name: b.Name, UID: b.UID, MyTSID: b.Mytsid,
			LastNickname: b.LastNickname, Reason: b.Reason}
		if _, err := fmt.Sscan(b.Created, &ban.Created); err != nil {
			return nil, fmt.Errorf("ban created %q: %w", b.Created, err)
		}
		if _, err := fmt.Sscan(b.Duration, &ban.Duration); err != nil {
			return nil, fmt.Errorf("ban duration %q: %w", b.Duration, err)
		}
		bans = append(bans, ban)
	}
	return bans, nil
}

func restoreBansWeb(c *tsweb.TeamspeakHttpClient, bans []Ban) error {
	have, err := listBansWeb(c)
	if err != nil {
		return fmt.Errorf("list bans: %w", err)
	}
	add := missingBans(have, bans, time.Now())
	for _, b := range add {
		err := c.BanAdd(tsweb.BanAddRequest{IP: b.IP, Name: b.Name, UID: b.UID, MyTsID: b.MyTSID,
			Time: int(b.Duration), BanReason: b.Reason, LastNickname: b.LastNickname})
		if err != nil {
			return fmt.Errorf("add ban: %w", err)
		}
	}
	logBansAdded(len(add))
	return nil
}

func logBansAdded(n int) {
	if n > 0 {
		log.Printf("Added %d bans from the snapshot", n)
	}
}
