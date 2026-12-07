package main

import (
	"os"
	"path/filepath"
	"testing"
	"time"
)

// A ledger saved by one run and loaded by the next still rests, bans and
// counts losses: what -once needs to be safe under cron.
func TestLedgerSurvivesARestart(t *testing.T) {
	now := time.Date(2026, 12, 7, 12, 0, 0, 0, time.UTC)
	clock := func() time.Time { return now }
	path := filepath.Join(t.TempDir(), "state.json")

	first := newLedger(clock)
	if err := first.load(path); err != nil {
		t.Fatalf("a missing file must be an empty ledger: %v", err)
	}
	first.skipped("1") // rests a minute
	first.lostOn("2", 12000)
	for i := 0; i < maxLosses; i++ {
		first.lostOn("3", 11000)
	}
	first.skipped("4")
	first.paid("4") // a clean sheet is not written
	if err := first.save(path); err != nil {
		t.Fatal(err)
	}

	second := newLedger(clock)
	if err := second.load(path); err != nil {
		t.Fatal(err)
	}
	if second.lost != 12000+int64(maxLosses)*11000 {
		t.Fatalf("lost = %d", second.lost)
	}
	if !second.resting("1") || !second.resting("2") || !second.resting("3") || second.resting("4") {
		t.Fatalf("resting: 1 %v, 2 %v, 3 %v, 4 %v", second.resting("1"), second.resting("2"), second.resting("3"), second.resting("4"))
	}
	// Time passes: the skipped job is free again, the banned one never is, and
	// a job that lost once keeps its count for the next doubling.
	now = now.Add(24 * time.Hour)
	if second.resting("1") || second.resting("2") || !second.resting("3") {
		t.Fatal("after a day only the banned job should rest")
	}
	if wait, _ := second.lostOn("2", 1); wait != 2*lossFirst {
		t.Fatalf("second loss rests %s, want %s", wait, 2*lossFirst)
	}
}

func TestLedgerRefusesABrokenStateFile(t *testing.T) {
	path := filepath.Join(t.TempDir(), "state.json")
	if err := os.WriteFile(path, []byte("{not json"), 0o600); err != nil {
		t.Fatal(err)
	}
	if err := newLedger(time.Now).load(path); err == nil {
		t.Fatal("a broken state file must be an error")
	}
}
