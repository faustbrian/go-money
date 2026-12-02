package money

import (
	"context"
	"fmt"
	"sort"
	"strings"

	"github.com/faustbrian/go-math/integer"
)

// MaxAllocationParts bounds output and remainder-distribution work.
const MaxAllocationParts = 10_000

// MaxRatioDigits bounds each positive integer allocation weight.
const MaxRatioDigits = 64

// AllocationResult is an immutable ordered allocation conserving its source
// amount. EqualSplit assigns remainders by position; Allocate uses largest
// remainders with stable ties. The zero value has no parts and Sum fails.
type AllocationResult struct{ parts []Money }

// Parts returns an independent copy of the ordered allocation, or nil for the
// zero result. Mutating the returned slice cannot alter the result.
func (result AllocationResult) Parts() []Money {
	return append([]Money(nil), result.parts...)
}

// Sum returns the conserved total represented by all parts.
func (result AllocationResult) Sum() (Money, error) {
	if len(result.parts) == 0 {
		return Money{}, ErrInvalidAllocation
	}
	total := result.parts[0]
	for _, part := range result.parts[1:] {
		var err error
		total, err = total.Add(part)
		if err != nil {
			return Money{}, err
		}
	}

	return total, nil
}

// EqualSplit divides money into count fixed-context parts and distributes any
// positive or negative minor-unit remainder from the first part onward. Count
// must be in [1, MaxAllocationParts] and ctx must be non-nil, otherwise
// ErrInvalidAllocation is returned. Automatic contexts return ErrInvalidContext.
// Cash values split in scale-sized minor units, not cash-step multiples.
// Cancellation and arithmetic-limit failures return no partial allocation.
func (money Money) EqualSplit(ctx context.Context, count int) (AllocationResult, error) {
	if !money.Valid() {
		return AllocationResult{}, ErrInvalidMoney
	}
	if ctx == nil {
		return AllocationResult{}, ErrInvalidAllocation
	}
	if err := ctx.Err(); err != nil {
		return AllocationResult{}, err
	}
	if count <= 0 || count > MaxAllocationParts {
		return AllocationResult{}, ErrInvalidAllocation
	}

	total, err := money.MinorUnits()
	if err != nil {
		return AllocationResult{}, err
	}
	quotient, remainder, err := total.QuoRem(ctx, integer.New(int64(count)), arithmeticLimits())
	if err != nil {
		return AllocationResult{}, fmt.Errorf("money: split units: %w", err)
	}
	remainderCount := mustAllocationRemainder(remainder.Abs(), int64(count))
	delta := integer.New(int64(remainder.Sign()))
	parts := make([]Money, count)
	for index := range parts {
		units := quotient
		if int64(index) < remainderCount {
			units, err = units.Add(ctx, delta, arithmeticLimits())
			if err != nil {
				return AllocationResult{}, fmt.Errorf("money: distribute remainder: %w", err)
			}
		}
		parts[index], err = FromMinorUnits(units, money.currency, money.context) //nolint:contextcheck // this callee is bounded, context-free arithmetic whose public signature takes no context.
		if err != nil {
			return AllocationResult{}, err
		}
	}

	return AllocationResult{parts: parts}, nil
}

// Allocate apportions money by positive integer ratios using stable largest
// remainders. Equal remainders are resolved by original ratio order. There must
// be 1..MaxAllocationParts ratios, each positive with at most MaxRatioDigits
// digits; nil ctx or invalid ratios return ErrInvalidAllocation. Automatic
// contexts return ErrInvalidContext. Ratios are read without retaining the
// slice; callers must not modify it during the call. Cash values use minor
// units rather than cash-step multiples. Cancellation and arithmetic-limit
// failures return no partial allocation.
func (money Money) Allocate(ctx context.Context, ratios []integer.Integer) (AllocationResult, error) {
	if !money.Valid() {
		return AllocationResult{}, ErrInvalidMoney
	}
	if ctx == nil || len(ratios) == 0 || len(ratios) > MaxAllocationParts {
		return AllocationResult{}, ErrInvalidAllocation
	}
	if err := ctx.Err(); err != nil {
		return AllocationResult{}, err
	}

	sum := integer.Zero()
	for _, ratio := range ratios {
		if ratio.Sign() <= 0 {
			return AllocationResult{}, ErrInvalidAllocation
		}
		// Admit the typed magnitude before String can allocate proportional to a
		// caller-created coefficient; retain cancellation rather than masking it.
		if _, err := ratio.Add(ctx, integer.Zero(), arithmeticLimits()); err != nil {
			if cancellationErr := ctx.Err(); cancellationErr != nil {
				return AllocationResult{}, cancellationErr
			}
			return AllocationResult{}, ErrInvalidAllocation
		}
		if len(strings.TrimPrefix(ratio.String(), "-")) > MaxRatioDigits {
			return AllocationResult{}, ErrInvalidAllocation
		}
		var err error
		sum, err = sum.Add(ctx, ratio, arithmeticLimits())
		if err != nil {
			return AllocationResult{}, fmt.Errorf("money: sum ratios: %w", err)
		}
	}

	total, err := money.MinorUnits()
	if err != nil {
		return AllocationResult{}, err
	}
	// Largest remainders are ranked on magnitudes, then the original sign is
	// restored. Ranking signed remainders would bias negative allocations.
	absTotal := total.Abs()
	units := make([]integer.Integer, len(ratios))
	remainders := make([]integer.Integer, len(ratios))
	assigned := integer.Zero()
	for index, ratio := range ratios {
		product, multiplyErr := absTotal.Mul(ctx, ratio, arithmeticLimits())
		if multiplyErr != nil {
			return AllocationResult{}, fmt.Errorf("money: weight amount: %w", multiplyErr)
		}
		units[index], remainders[index], err = product.QuoRem(ctx, sum, arithmeticLimits())
		if err != nil {
			return AllocationResult{}, fmt.Errorf("money: apportion amount: %w", err)
		}
		assigned, err = assigned.Add(ctx, units[index], arithmeticLimits())
		if err != nil {
			return AllocationResult{}, fmt.Errorf("money: sum apportioned amount: %w", err)
		}
	}

	remaining, err := absTotal.Sub(ctx, assigned, arithmeticLimits())
	if err != nil {
		return AllocationResult{}, fmt.Errorf("money: allocation remainder: %w", err)
	}
	remainderCount := mustAllocationRemainder(remaining, int64(len(ratios)))
	order := make([]int, len(ratios))
	for index := range order {
		order[index] = index
	}
	sort.SliceStable(order, func(left, right int) bool {
		return remainders[order[left]].Cmp(remainders[order[right]]) > 0
	})
	for position := int64(0); position < remainderCount; position++ {
		index := order[position]
		units[index], err = units[index].Add(ctx, integer.New(1), arithmeticLimits())
		if err != nil {
			return AllocationResult{}, fmt.Errorf("money: distribute weighted remainder: %w", err)
		}
	}

	parts := make([]Money, len(ratios))
	for index, partUnits := range units {
		if total.Sign() == -1 {
			partUnits = partUnits.Neg()
		}
		parts[index], err = FromMinorUnits(partUnits, money.currency, money.context) //nolint:contextcheck // this callee is bounded, context-free arithmetic whose public signature takes no context.
		if err != nil {
			return AllocationResult{}, err
		}
	}

	return AllocationResult{parts: parts}, nil
}

func mustAllocationRemainder(remainder integer.Integer, maximum int64) int64 {
	value, err := remainder.Int64()
	if err != nil || value < 0 || value > maximum {
		panic(invariantViolation)
	}

	return value
}
