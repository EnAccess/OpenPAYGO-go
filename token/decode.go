package token

import (
	"fmt"
	"slices"

	"github.com/EnAccess/OpenPAYGO-go/token/internal"
)

// Acceptance limits.
const (
	// maxTokenJump is how far ahead of the last count a token may be.
	maxTokenJump = 64
	// maxTokenJumpCounterSync is the same for a standard CounterSync token.
	maxTokenJumpCounterSync = 100
	// maxUnusedOlderTokens is how far behind the last count an unused AddTime token
	// may still be entered.
	maxUnusedOlderTokens = 16
)

// Decode checks a token entered on the device, given the count of the last token
// the device accepted and the UsedCounts the last Decode returned. Pass nil
// usedCounts when the device has none yet: every count up to lastCount then counts
// as used.
//
// A token is accepted if it is ahead of lastCount (by at most 64, or 100 for
// CounterSync), if it is an unused AddTime token less than 16 counts behind, or if
// it is a CounterSync token less than 64 counts behind, which lets an operator
// rewind the count. Otherwise Decode returns ErrAlreadyUsed if the token belongs to
// the device, and ErrInvalid if not.
//
// The device then stores the returned UsedCounts, and the returned Count as its
// last count when it is higher, or for CounterSync.
func Decode(cfg Config, code string, lastCount int, usedCounts []int) (Decoded, error) {
	n, f, err := internal.ParseCode(code, cfg.RestrictedDigitSet)
	if err != nil {
		return Decoded{}, fmt.Errorf("%w: %v", ErrInvalid, err)
	}
	start := cfg.startingCode()
	payload := f.Payload(n, start)

	maxCount := lastCount + maxTokenJump
	if !f.Extended && payload == counterSyncValue {
		maxCount = lastCount + maxTokenJumpCounterSync
	}
	if len(usedCounts) == 0 {
		usedCounts = countsUpTo(lastCount)
	}

	// An older match can be a collision at a used count, so later ones are tried.
	used := false
	for _, count := range f.MatchingCounts(n, start, [16]byte(cfg.Key), maxCount) {
		t, value := typeAndValue(payload, count, f.Extended, cfg.valueDivider())
		if !countIsValid(count, lastCount, payload, t, usedCounts) {
			used = true
			continue
		}
		return Decoded{
			Type:       t,
			Value:      value,
			Count:      count,
			UsedCounts: updateUsedCounts(usedCounts, payload, count, t),
		}, nil
	}
	if used {
		return Decoded{}, ErrAlreadyUsed
	}
	return Decoded{}, ErrInvalid
}

// countsUpTo returns the counts up to highest that can still matter: older ones
// cannot be entered anyway.
func countsUpTo(highest int) []int {
	counts := make([]int, 0, maxUnusedOlderTokens+1)
	for c := max(0, highest-maxUnusedOlderTokens); c <= highest; c++ {
		counts = append(counts, c)
	}
	return counts
}

// countIsValid reports whether a token at count is accepted. How far ahead it may
// be is checked by the caller.
//
// The CounterSync payload is checked on extended tokens too, although they have no
// reserved payloads: an extended SetTime or AddTime token carrying 999 is accepted
// within 64 counts behind, like a CounterSync token.
func countIsValid(count, lastCount int, payload uint64, t Type, usedCounts []int) bool {
	if payload == counterSyncValue {
		return count > lastCount-maxTokenJump
	}
	if count > lastCount {
		return true
	}
	return t == AddTime &&
		count > lastCount-maxUnusedOlderTokens &&
		!slices.Contains(usedCounts, count)
}

// updateUsedCounts returns the used counts after accepting a token at count. An
// AddTime token marks only its own count as used; any other token also marks every
// count before it, so older AddTime tokens cannot add time on top of it.
func updateUsedCounts(past []int, payload uint64, count int, t Type) []int {
	all := countsUpTo(max(count, slices.Max(past)))
	if t != AddTime || payload == counterSyncValue || payload == paygDisableValue {
		return all
	}
	return slices.DeleteFunc(all, func(c int) bool {
		return c != count && !slices.Contains(past, c)
	})
}

// typeAndValue returns the type and value a payload stands for, given the count of
// its token. Extended tokens have no reserved payloads.
func typeAndValue(payload uint64, count int, extended bool, divider int) (Type, float64) {
	value := float64(payload) / float64(divider)
	if count%2 == 0 {
		return AddTime, value
	}
	if !extended {
		switch payload {
		case counterSyncValue:
			return CounterSync, 0
		case paygDisableValue:
			return DisablePAYG, 0
		}
	}
	return SetTime, value
}
