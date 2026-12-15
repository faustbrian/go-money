package money

import (
	"context"
	"encoding/json"
	"os"
	"path/filepath"
	"testing"

	"github.com/faustbrian/go-international/v5/currency"
	"github.com/faustbrian/go-math/integer"
)

// maintainedPeerResult is one govalues/money or Rhymond/go-money result in
// EUR minor units, recorded in testdata/maintained_peers.json. The
// benchmarks/comparison module recomputes every row with the live libraries,
// so the money module itself does not depend on them.
type maintainedPeerResult struct {
	Peer      string  `json:"peer"`
	Operation string  `json:"operation"`
	Left      int64   `json:"left,omitempty"`
	Right     int64   `json:"right,omitempty"`
	Total     int64   `json:"total,omitempty"`
	Count     int     `json:"count,omitempty"`
	Units     []int64 `json:"units,omitempty"`
	Rejected  bool    `json:"rejected,omitempty"`
}

func maintainedPeerResults(t *testing.T, operations ...string) []maintainedPeerResult {
	t.Helper()
	encoded, err := os.ReadFile(filepath.Join("testdata", "maintained_peers.json"))
	if err != nil {
		t.Fatal(err)
	}
	var all []maintainedPeerResult
	if err := json.Unmarshal(encoded, &all); err != nil {
		t.Fatal(err)
	}
	wanted := map[string]bool{}
	for _, operation := range operations {
		wanted[operation] = true
	}
	var results []maintainedPeerResult
	peers := map[string]int{}
	for _, result := range all {
		if wanted[result.Operation] {
			results = append(results, result)
			peers[result.Peer]++
		}
	}
	if peers["govalues"] == 0 || peers["govalues"] != peers["rhymond"] {
		t.Fatalf("recorded %v results = %v, want equal non-zero govalues and rhymond counts", operations, peers)
	}
	return results
}

func TestFixedScaleArithmeticMatchesMatureImplementations(t *testing.T) {
	t.Parallel()

	euro, _ := currency.Parse("EUR")
	monetaryContext, _ := DefaultContext(euro)
	results := maintainedPeerResults(t, "add", "subtract")
	if len(results) != 4*24*22 {
		t.Fatalf("recorded arithmetic results = %d, want %d", len(results), 4*24*22)
	}
	for _, peer := range results {
		left, _ := FromMinorUnits(integer.New(peer.Left), euro, monetaryContext)
		right, _ := FromMinorUnits(integer.New(peer.Right), euro, monetaryContext)
		var local Money
		var err error
		want := peer.Left + peer.Right
		if peer.Operation == "subtract" {
			local, err = left.Sub(right)
			want = peer.Left - peer.Right
		} else {
			local, err = left.Add(right)
		}
		if err != nil {
			t.Fatalf("%s(%d, %d): %v", peer.Operation, peer.Left, peer.Right, err)
		}
		localUnits, err := local.MinorUnits()
		if err != nil {
			t.Fatal(err)
		}
		if len(peer.Units) != 1 || peer.Units[0] != want || localUnits.String() != integer.New(want).String() {
			t.Fatalf("%s(%d, %d) = %s, %s %v; want %d",
				peer.Operation, peer.Left, peer.Right, localUnits, peer.Peer, peer.Units, want)
		}
	}
}

func TestEqualSplitMatchesMatureImplementationsAcrossSigns(t *testing.T) {
	t.Parallel()

	euro, _ := currency.Parse("EUR")
	monetaryContext, _ := DefaultContext(euro)
	results := maintainedPeerResults(t, "split")
	if len(results) != 2*81*9 {
		t.Fatalf("recorded split results = %d, want %d", len(results), 2*81*9)
	}
	for _, peer := range results {
		total, _ := FromMinorUnits(integer.New(peer.Total), euro, monetaryContext)
		split, err := total.EqualSplit(context.Background(), peer.Count)
		if err != nil {
			t.Fatalf("split(%d, %d): %v", peer.Total, peer.Count, err)
		}
		parts := split.Parts()
		if len(parts) != len(peer.Units) {
			t.Fatalf("split(%d, %d) has %d parts, %s has %d", peer.Total, peer.Count, len(parts), peer.Peer, len(peer.Units))
		}
		for index, part := range parts {
			localUnits, _ := part.MinorUnits()
			if localUnits.String() != integer.New(peer.Units[index]).String() {
				t.Fatalf("split(%d, %d)[%d] = %s, %s %d",
					peer.Total, peer.Count, index, localUnits, peer.Peer, peer.Units[index])
			}
		}
	}
}

func TestCurrencyMismatchMatchesMatureImplementations(t *testing.T) {
	t.Parallel()

	euro, _ := currency.Parse("EUR")
	dollar, _ := currency.Parse("USD")
	euroContext, _ := DefaultContext(euro)
	dollarContext, _ := DefaultContext(dollar)
	euros, _ := Parse("1.00", euro, euroContext)
	dollars, _ := Parse("1.00", dollar, dollarContext)
	if _, err := euros.Add(dollars); err == nil {
		t.Fatal("money accepted cross-currency addition")
	}
	for _, peer := range maintainedPeerResults(t, "add_mismatched_currency") {
		if !peer.Rejected {
			t.Fatalf("%s accepted cross-currency addition", peer.Peer)
		}
	}
}
