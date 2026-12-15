// Package comparison benchmarks go-money against govalues/money and
// Rhymond/go-money and checks fixed-scale arithmetic against both. It is a
// separate, non-releasable module so go-money consumers do not inherit these
// comparison dependencies.
package comparison_test

import (
	"testing"

	rhymond "github.com/Rhymond/go-money"
	"github.com/faustbrian/go-international/v5/currency"
	money "github.com/faustbrian/go-money/v3"
	govalues "github.com/govalues/money"
)

// BenchmarkExactAdd measures EUR 123.45 + 67.89 with immutable exact arithmetic.
// Parsing and the 191.34 correctness preflight are excluded from timing; the
// peer benchmarks use the same values, not the same numeric representation.
func BenchmarkExactAdd(b *testing.B) {
	euro, _ := currency.Parse("EUR")
	monetaryContext, _ := money.DefaultContext(euro)
	left, _ := money.Parse("123.45", euro, monetaryContext)
	right, _ := money.Parse("67.89", euro, monetaryContext)
	result, err := left.Add(right)
	if err != nil || result.String() != "191.34 EUR" {
		b.Fatalf("correctness gate = %s, %v", result, err)
	}

	b.ReportAllocs()
	b.ResetTimer()
	for b.Loop() {
		_, _ = left.Add(right)
	}
}

// BenchmarkGovaluesAdd measures the same EUR sum as BenchmarkExactAdd using
// govalues fixed-decimal amounts, excluding parsing and correctness preflight.
func BenchmarkGovaluesAdd(b *testing.B) {
	left, _ := govalues.ParseAmount("EUR", "123.45")
	right, _ := govalues.ParseAmount("EUR", "67.89")
	result, err := left.Add(right)
	if err != nil || result.String() != "EUR 191.34" {
		b.Fatalf("correctness gate = %s, %v", result, err)
	}

	b.ReportAllocs()
	b.ResetTimer()
	for b.Loop() {
		_, _ = left.Add(right)
	}
}

// BenchmarkRhymondAdd measures the same EUR sum as BenchmarkExactAdd using
// Rhymond int64 minor units, excluding construction and correctness preflight.
func BenchmarkRhymondAdd(b *testing.B) {
	left := rhymond.New(12_345, rhymond.EUR)
	right := rhymond.New(6_789, rhymond.EUR)
	result, err := left.Add(right)
	if err != nil || result.Amount() != 19_134 {
		b.Fatalf("correctness gate = %d, %v", result.Amount(), err)
	}

	b.ReportAllocs()
	b.ResetTimer()
	for b.Loop() {
		_, _ = left.Add(right)
	}
}
