package esi_test

import (
	"encoding/json"
	"testing"

	"github.com/chof64/eve-wingman/shared/esi"
)

func TestOrderRangeAcceptsWordsAndJumpCounts(t *testing.T) {
	var word struct {
		Range esi.OrderRange `json:"range"`
	}
	if err := json.Unmarshal([]byte(`{"range":"region"}`), &word); err != nil {
		t.Fatal(err)
	}
	if word.Range != "region" {
		t.Errorf("range = %q, want region", word.Range)
	}

	var jumps struct {
		Range esi.OrderRange `json:"range"`
	}
	if err := json.Unmarshal([]byte(`{"range":5}`), &jumps); err != nil {
		t.Fatal(err)
	}
	if jumps.Range != "5" {
		t.Errorf("range = %q, want 5", jumps.Range)
	}
}
