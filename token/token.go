// Package token generates and decodes OpenPAYGO Tokens.
//
// A server generates tokens with [Encode], and a device checks them with [Decode].
// Both sides describe the device with the same [Config]: its secret key, starting
// code and token options.
//
// Every token has a count, which increases with each token issued for a device. The
// server stores the count of the last token it generated and passes it to the next
// Encode; the device stores the count of the last token it accepted and passes it
// to the next Decode.
//
// Tokens match those of the other OpenPAYGO libraries. See
// https://enaccess.github.io/OpenPAYGO-docs/ for the protocol.
package token

import (
	"encoding/hex"
	"errors"
	"fmt"

	"github.com/EnAccess/OpenPAYGO-go/token/internal"
)

// Type is the type of a token.
type Type uint8

const (
	// AddTime adds its value to the device's remaining time.
	AddTime Type = iota + 1
	// SetTime sets the device's remaining time to its value.
	SetTime
	// DisablePAYG unlocks the device permanently.
	DisablePAYG
	// CounterSync resynchronises the device's count without changing its time.
	CounterSync
)

func (t Type) String() string {
	switch t {
	case AddTime:
		return "AddTime"
	case SetTime:
		return "SetTime"
	case DisablePAYG:
		return "DisablePAYG"
	case CounterSync:
		return "CounterSync"
	}
	return fmt.Sprintf("Type(%d)", uint8(t))
}

// Key is a device's 128-bit secret key.
type Key [16]byte

// ParseKey parses a key from its 32 character hexadecimal form.
func ParseKey(s string) (Key, error) {
	var k Key
	if len(s) != hex.EncodedLen(len(k)) {
		return k, fmt.Errorf("token: key must be %d hexadecimal characters, got %d", hex.EncodedLen(len(k)), len(s))
	}
	if _, err := hex.Decode(k[:], []byte(s)); err != nil {
		return k, fmt.Errorf("token: parsing key: %w", err)
	}
	return k, nil
}

// DefaultStartingCode returns the starting code derived from a key, which is used
// when Config.StartingCode is zero.
func DefaultStartingCode(k Key) uint32 {
	return internal.StartingCode(k)
}

// Config is a device's token configuration. The server and the device must use the
// same values.
type Config struct {
	Key Key
	// StartingCode is the device's starting code. If zero, DefaultStartingCode(Key)
	// is used.
	StartingCode uint32
	// ValueDivider is the number of token value units per unit of time: values are
	// multiplied by it when encoded and divided by it when decoded. Zero means 1.
	ValueDivider int
	// RestrictedDigitSet writes tokens with the digits 1 to 4 only, for keypads with
	// 4 keys. Restricted tokens are 15 digits long, or 20 when extended.
	RestrictedDigitSet bool
	// Extended makes Encode issue extended tokens, which are 12 digits long and
	// carry values up to 999999 instead of 995. Decode accepts both kinds and tells
	// them apart by their length.
	Extended bool
}

func (c Config) startingCode() uint64 {
	if c.StartingCode == 0 {
		return uint64(DefaultStartingCode(c.Key))
	}
	return uint64(c.StartingCode)
}

func (c Config) valueDivider() int {
	if c.ValueDivider == 0 {
		return 1
	}
	return c.ValueDivider
}

// Token is an encoded token.
type Token struct {
	// Code is the token as the user enters it.
	Code string
	// Count is the count of this token. Store it as the lastCount for the next
	// Encode.
	Count int
}

// Errors returned by Decode.
var (
	// ErrInvalid means the token was not generated for this device, is too far ahead
	// of its count, or is malformed.
	ErrInvalid = errors.New("token: invalid token")
	// ErrAlreadyUsed means the token is valid for this device but cannot be used
	// again.
	ErrAlreadyUsed = errors.New("token: token already used")
)

// Decoded is a token accepted by Decode.
type Decoded struct {
	Type Type
	// Value is the token's value divided by cfg.ValueDivider. It is 0 for
	// DisablePAYG and CounterSync.
	Value float64
	// Count is the count of the token.
	Count int
	// UsedCounts are the counts of tokens that can no longer be used. Pass them to
	// the next Decode.
	UsedCounts []int
}
