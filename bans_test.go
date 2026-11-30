package main

import (
	"reflect"
	"testing"
	"time"
)

func TestMissingBans(t *testing.T) {
	now := time.Unix(1_000_000, 0)
	have := []Ban{
		{IP: "192.0.2.1", Created: 1, Duration: 0},
	}
	want := []Ban{
		// On the server already, even with other details.
		{IP: "192.0.2.1", Reason: "spam", Created: 5},
		// Permanent, keeps duration 0.
		{UID: "abc=", Created: 10},
		// 400s of 1000 left.
		{MyTSID: "xyz", Created: now.Unix() - 600, Duration: 1000},
		// Expired.
		{Name: "old", Created: now.Unix() - 2000, Duration: 1000},
		// Same ban twice in the snapshot.
		{UID: "abc=", Created: 11},
	}
	got := missingBans(have, want, now)
	exp := []Ban{
		{UID: "abc=", Created: 10},
		{MyTSID: "xyz", Created: now.Unix() - 600, Duration: 400},
	}
	if !reflect.DeepEqual(got, exp) {
		t.Fatalf("missingBans:\ngot  %+v\nwant %+v", got, exp)
	}
}
