package comparison_test

import (
	"bytes"
	"encoding/json"
	"flag"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"testing"

	rhymond "github.com/Rhymond/go-money"
	govalues "github.com/govalues/money"
)

var updatePeers = flag.Bool("update-peers", false,
	"rewrite testdata/maintained_peers.json from govalues/money and Rhymond/go-money")

// peersPath is the recorded peer results that the money module's
// differential tests compare go-money against.
var peersPath = filepath.Join("..", "..", "testdata", "maintained_peers.json")

// peerResult is one recorded govalues or Rhymond result in EUR minor units.
type peerResult struct {
	Peer      string  `json:"peer"`
	Operation string  `json:"operation"`
	Left      int64   `json:"left,omitempty"`
	Right     int64   `json:"right,omitempty"`
	Total     int64   `json:"total,omitempty"`
	Count     int     `json:"count,omitempty"`
	Units     []int64 `json:"units,omitempty"`
	Rejected  bool    `json:"rejected,omitempty"`
}

// TestMaintainedPeerResultsMatchGovaluesAndRhymond recomputes every recorded
// peer result with the live libraries, so the money module's differential
// tests keep comparing go-money with what the peers actually return. Run with
// -update-peers after a peer upgrade and review the change.
func TestMaintainedPeerResultsMatchGovaluesAndRhymond(t *testing.T) {
	results := computePeerResults(t)
	encoded, err := json.MarshalIndent(results, "", "  ")
	if err != nil {
		t.Fatal(err)
	}
	encoded = append(encoded, '\n')
	if *updatePeers {
		if err := os.WriteFile(peersPath, encoded, 0o600); err != nil {
			t.Fatal(err)
		}
		return
	}
	recorded, err := os.ReadFile(peersPath)
	if err != nil {
		t.Fatal(err)
	}
	if !bytes.Equal(recorded, encoded) {
		t.Fatalf("%s differs from live govalues/money and Rhymond/go-money results; review the change and rerun with -update-peers", peersPath)
	}
}

func computePeerResults(t *testing.T) []peerResult {
	t.Helper()
	var results []peerResult
	for left := int64(-200); left <= 200; left += 17 {
		for right := int64(-200); right <= 200; right += 19 {
			govaluesLeft := govaluesAmount(t, left)
			govaluesRight := govaluesAmount(t, right)
			sum, err := govaluesLeft.Add(govaluesRight)
			results = append(results, peerResult{
				Peer: "govalues", Operation: "add", Left: left, Right: right,
				Units: []int64{govaluesUnits(t, sum, err)},
			})
			difference, err := govaluesLeft.Sub(govaluesRight)
			results = append(results, peerResult{
				Peer: "govalues", Operation: "subtract", Left: left, Right: right,
				Units: []int64{govaluesUnits(t, difference, err)},
			})
			rhymondSum, err := rhymond.New(left, rhymond.EUR).Add(rhymond.New(right, rhymond.EUR))
			results = append(results, peerResult{
				Peer: "rhymond", Operation: "add", Left: left, Right: right,
				Units: []int64{rhymondUnits(t, rhymondSum, err)},
			})
			rhymondDifference, err := rhymond.New(left, rhymond.EUR).Subtract(rhymond.New(right, rhymond.EUR))
			results = append(results, peerResult{
				Peer: "rhymond", Operation: "subtract", Left: left, Right: right,
				Units: []int64{rhymondUnits(t, rhymondDifference, err)},
			})
		}
	}
	for total := int64(-40); total <= 40; total++ {
		for count := 1; count <= 9; count++ {
			govaluesParts, err := govaluesAmount(t, total).Split(count)
			if err != nil {
				t.Fatalf("govalues split(%d, %d): %v", total, count, err)
			}
			units := make([]int64, 0, count)
			for _, part := range govaluesParts {
				units = append(units, govaluesUnits(t, part, nil))
			}
			results = append(results, peerResult{
				Peer: "govalues", Operation: "split", Total: total, Count: count, Units: units,
			})
			rhymondParts, err := rhymond.New(total, rhymond.EUR).Split(count)
			if err != nil {
				t.Fatalf("rhymond split(%d, %d): %v", total, count, err)
			}
			units = make([]int64, 0, count)
			for _, part := range rhymondParts {
				units = append(units, part.Amount())
			}
			results = append(results, peerResult{
				Peer: "rhymond", Operation: "split", Total: total, Count: count, Units: units,
			})
		}
	}
	euro, _ := govalues.ParseAmount("EUR", "1.00")
	dollar, _ := govalues.ParseAmount("USD", "1.00")
	_, govaluesErr := euro.Add(dollar)
	_, rhymondErr := rhymond.New(100, rhymond.EUR).Add(rhymond.New(100, rhymond.USD))
	results = append(results,
		peerResult{Peer: "govalues", Operation: "add_mismatched_currency", Rejected: govaluesErr != nil},
		peerResult{Peer: "rhymond", Operation: "add_mismatched_currency", Rejected: rhymondErr != nil},
	)
	return results
}

func govaluesAmount(t *testing.T, units int64) govalues.Amount {
	t.Helper()
	amount, err := govalues.ParseAmount("EUR", decimalTextFromMinor(fmt.Sprint(units), 2))
	if err != nil {
		t.Fatalf("parse govalues amount %d: %v", units, err)
	}
	return amount
}

func govaluesUnits(t *testing.T, amount govalues.Amount, err error) int64 {
	t.Helper()
	if err != nil {
		t.Fatalf("govalues: %v", err)
	}
	units, ok := amount.MinorUnits()
	if !ok {
		t.Fatalf("govalues amount %s has no minor units", amount)
	}
	return units
}

func rhymondUnits(t *testing.T, amount *rhymond.Money, err error) int64 {
	t.Helper()
	if err != nil {
		t.Fatalf("rhymond: %v", err)
	}
	return amount.Amount()
}

// decimalTextFromMinor formats minor units as a decimal with scale places.
func decimalTextFromMinor(text string, scale uint8) string {
	sign := ""
	if strings.HasPrefix(text, "-") {
		sign = "-"
		text = strings.TrimPrefix(text, "-")
	}
	places := int(scale)
	if len(text) <= places {
		text = strings.Repeat("0", places-len(text)+1) + text
	}
	point := len(text) - places
	return sign + text[:point] + "." + text[point:]
}
