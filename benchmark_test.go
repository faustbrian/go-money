package money

import (
	"context"
	"math/big"
	"testing"

	"github.com/faustbrian/go-international/v5/currency"
	gomath "github.com/faustbrian/go-math"
	"github.com/faustbrian/go-math/decimal"
	"github.com/faustbrian/go-math/integer"
)

// BenchmarkExactAdd measures EUR 123.45 + 67.89 with immutable exact arithmetic.
// Parsing and the 191.34 correctness preflight are excluded from timing. The
// govalues and Rhymond comparisons live in the benchmarks/comparison module.
func BenchmarkExactAdd(b *testing.B) {
	euro, _ := currency.Parse("EUR")
	monetaryContext, _ := DefaultContext(euro)
	left, _ := Parse("123.45", euro, monetaryContext)
	right, _ := Parse("67.89", euro, monetaryContext)
	assertLocalAddBenchmark(b, left, right)

	b.ReportAllocs()
	b.ResetTimer()
	for b.Loop() {
		_, _ = left.Add(right)
	}
}

// BenchmarkRejectOversizedTypedInputs measures rejection at three numeric input
// boundaries for an already-created 10,001-bit coefficient. Input construction
// is excluded; each iteration includes all three rejections, not one operation.
func BenchmarkRejectOversizedTypedInputs(b *testing.B) {
	limits := gomath.DefaultLimits()
	limits.MaxInputDigits = 10_000
	limits.MaxOutputDigits = 10_000
	limits.MaxIntermediateBits = 20_000
	hugeCoefficient := new(big.Int).Lsh(big.NewInt(1), 10_000)
	hugeInteger, err := integer.FromBig(hugeCoefficient, limits)
	if err != nil {
		b.Fatal(err)
	}
	hugeDecimal, err := decimal.FromBig(hugeCoefficient, -2, limits)
	if err != nil {
		b.Fatal(err)
	}
	euro, _ := currency.Parse("EUR")
	monetaryContext, _ := DefaultContext(euro)
	value, _ := Parse("1.00", euro, monetaryContext)

	b.ReportAllocs()
	b.ResetTimer()
	for b.Loop() {
		_, _ = AmountFromDecimal(hugeDecimal)
		_, _ = FromMinorUnits(hugeInteger, euro, monetaryContext)
		_, _ = value.Allocate(context.Background(), []integer.Integer{hugeInteger})
	}
}

func assertLocalAddBenchmark(b *testing.B, left, right Money) {
	b.Helper()
	result, err := left.Add(right)
	if err != nil || result.String() != "191.34 EUR" {
		b.Fatalf("correctness gate = %s, %v", result, err)
	}
}
