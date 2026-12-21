// Package internal implements the OpenPAYGO Token hash chain and digit formats.
//
// A token is the code at position count of a hash chain (SipHash-2-4 keyed with the
// device's secret key) that starts at the device's starting code, with the payload
// in its last digits: 3 for standard tokens, 6 for extended ones. The other digits
// authenticate the token. Decoding finds the count by walking the chain.
package internal

import (
	"encoding/binary"
	"errors"
	"fmt"
	"strconv"

	"github.com/dchest/siphash"
)

// Format holds what differs between standard and extended tokens.
type Format struct {
	Extended bool
	// ValueOffset is 10^(number of payload digits).
	ValueOffset uint64
	// MaxPayload is the largest payload a token can carry.
	MaxPayload uint64
	// digits is the length of a token.
	digits int
	// bits is the size of a token in the restricted digit set, which writes 2 bits
	// per digit.
	bits int
}

var (
	Standard = Format{ValueOffset: 1000, MaxPayload: 999, digits: 9, bits: 30}
	Extended = Format{Extended: true, ValueOffset: 1_000_000, MaxPayload: 999_999, digits: 12, bits: 40}
)

// FormatFor returns the extended format if extended is true, else the standard one.
func FormatFor(extended bool) Format {
	if extended {
		return Extended
	}
	return Standard
}

func (f Format) restrictedDigits() int { return f.bits / 2 }

// putBase returns code with its payload digits replaced by base.
func (f Format) putBase(code, base uint64) uint64 {
	return code - code%f.ValueOffset + base
}

// next returns the code after code in the hash chain.
func (f Format) next(code uint64, key [16]byte) uint64 {
	var buf [8]byte
	if f.Extended {
		binary.BigEndian.PutUint64(buf[:], code)
		v := hash(key, buf[:]) >> 24 // 40 bits
		if v > 999_999_999_999 {
			v -= 99_511_627_777
		}
		return v
	}
	// The 4-byte code is doubled to 8 bytes before hashing.
	binary.BigEndian.PutUint32(buf[:4], uint32(code))
	copy(buf[4:], buf[:4])
	return hashToStandardCode(hash(key, buf[:]))
}

func hash(key [16]byte, msg []byte) uint64 {
	return siphash.Hash(binary.LittleEndian.Uint64(key[:8]), binary.LittleEndian.Uint64(key[8:]), msg)
}

// hashToStandardCode folds a hash into a code of at most 9 digits.
func hashToStandardCode(h uint64) uint64 {
	v := (uint32(h>>32) ^ uint32(h)) >> 2 // 30 bits
	if v > 999_999_999 {
		v -= 73_741_825
	}
	return uint64(v)
}

// StartingCode returns the starting code derived from a key.
func StartingCode(key [16]byte) uint32 {
	return uint32(hashToStandardCode(hash(key, key[:])))
}

// Encode returns the token carrying payload at position count of the chain that
// starts at start. payload must be at most f.MaxPayload.
func (f Format) Encode(start uint64, key [16]byte, payload uint64, count int, restricted bool) string {
	base := (start%f.ValueOffset + payload) % f.ValueOffset
	code := f.putBase(start, base)
	for range count {
		code = f.next(code, key)
	}
	return f.format(f.putBase(code, base), restricted)
}

// Payload returns the payload carried by code, which needs no key.
func (f Format) Payload(code, start uint64) uint64 {
	return (code%f.ValueOffset + f.ValueOffset - start%f.ValueOffset) % f.ValueOffset
}

// MatchingCounts returns, in increasing order, the counts from 0 to maxCount at
// which the chain that starts at start gives code. Usually there is at most one.
func (f Format) MatchingCounts(code, start uint64, key [16]byte, maxCount int) []int {
	var counts []int
	base := code % f.ValueOffset
	cur := f.putBase(start, base)
	for count := 0; count <= maxCount; count++ {
		if f.putBase(cur, base) == code {
			counts = append(counts, count)
		}
		cur = f.next(cur, key)
	}
	return counts
}

func (f Format) format(code uint64, restricted bool) string {
	if !restricted {
		return fmt.Sprintf("%0*d", f.digits, code)
	}
	s := make([]byte, f.restrictedDigits())
	for i := range s {
		shift := f.bits - 2*(i+1)
		s[i] = '1' + byte(code>>shift&3)
	}
	return string(s)
}

// ParseCode parses a token as the user entered it. Whether it is extended is told
// from its length.
func ParseCode(s string, restricted bool) (uint64, Format, error) {
	maxLen := func(f Format) int {
		if restricted {
			return f.restrictedDigits()
		}
		return f.digits
	}
	f := Standard
	switch {
	case len(s) == 0:
		return 0, f, errors.New("empty token")
	case len(s) > maxLen(Extended):
		return 0, f, errors.New("token is too long")
	case len(s) > maxLen(Standard):
		f = Extended
	}

	if restricted {
		var code uint64
		for _, c := range s {
			if c < '1' || c > '4' {
				return 0, f, errors.New("token must only have the digits 1 to 4")
			}
			code = code<<2 | uint64(c-'1')
		}
		return code, f, nil
	}
	for _, c := range s {
		if c < '0' || c > '9' {
			return 0, f, errors.New("token must only have digits")
		}
	}
	code, err := strconv.ParseUint(s, 10, 64)
	return code, f, err
}
