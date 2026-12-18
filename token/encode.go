package token

import (
	"fmt"
	"math"

	"github.com/EnAccess/OpenPAYGO-go/token/internal"
)

// Encode returns the next token of type t for the device, given the count of the
// last token generated for it (0 for the first token).
//
// For AddTime and SetTime, value is the amount of time. It is multiplied by
// cfg.ValueDivider and rounded to the nearest whole number, halves to even.
// DisablePAYG and CounterSync take no value, so it must be 0.
func Encode(cfg Config, lastCount int, t Type, value float64) (Token, error) {
	if lastCount < 0 {
		return Token{}, fmt.Errorf("token: negative count %d", lastCount)
	}
	payload, err := payloadFor(t, value, cfg.valueDivider(), cfg.Extended)
	if err != nil {
		return Token{}, err
	}
	count := nextCount(lastCount, t)
	f := internal.FormatFor(cfg.Extended)
	code := f.Encode(cfg.startingCode(), [16]byte(cfg.Key), payload, count, cfg.RestrictedDigitSet)
	return Token{Code: code, Count: count}, nil
}

// The payload of a token is its value, or for standard tokens one of the reserved
// values for DisablePAYG and CounterSync. A token has no type field: odd counts are
// for SetTime, DisablePAYG and CounterSync, even counts for AddTime.
const (
	maxActivationValue         = 995
	maxActivationValueExtended = 999_999
	paygDisableValue           = 998
	counterSyncValue           = 999
)

func payloadFor(t Type, value float64, divider int, extended bool) (uint64, error) {
	switch t {
	case AddTime, SetTime:
		p := math.RoundToEven(value * float64(divider))
		maxValue := float64(maxActivationValue)
		if extended {
			maxValue = maxActivationValueExtended
		}
		if p < 0 || p > maxValue {
			return 0, fmt.Errorf("token: value %v out of range [0, %v] with value divider %d", value, maxValue, divider)
		}
		return uint64(p), nil
	case DisablePAYG, CounterSync:
		if value != 0 {
			return 0, fmt.Errorf("token: %v takes no value", t)
		}
		if t == DisablePAYG {
			return paygDisableValue, nil
		}
		return counterSyncValue, nil
	}
	return 0, fmt.Errorf("token: unsupported token type %v", t)
}

// nextCount returns the first count after lastCount with the parity of t.
func nextCount(lastCount int, t Type) int {
	odd := lastCount%2 == 1
	if t == AddTime {
		if odd {
			return lastCount + 1
		}
		return lastCount + 2
	}
	if odd {
		return lastCount + 2
	}
	return lastCount + 1
}
