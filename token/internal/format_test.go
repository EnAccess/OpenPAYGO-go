package internal

import (
	"encoding/hex"
	"encoding/json"
	"os"
	"testing"
)

func mustKey(t *testing.T, s string) [16]byte {
	t.Helper()
	var k [16]byte
	b, err := hex.DecodeString(s)
	if err != nil || len(b) != len(k) {
		t.Fatalf("bad key %q: %v", s, err)
	}
	copy(k[:], b)
	return k
}

// The sample tokens give each token's count and payload, for both formats.
func TestSampleTokens(t *testing.T) {
	data, err := os.ReadFile("../testdata/sample_tokens.json")
	if err != nil {
		t.Fatal(err)
	}
	var samples []struct {
		StartingCode       uint64 `json:"starting_code"`
		Key                string `json:"key"`
		NewCount           int    `json:"new_count"`
		TokenType          string `json:"token_type"`
		ValueRaw           uint64 `json:"value_raw"`
		RestrictedDigitSet bool   `json:"restricted_digit_set"`
		ExtendedToken      bool   `json:"extended_token"`
		Token              string `json:"token"`
	}
	if err := json.Unmarshal(data, &samples); err != nil {
		t.Fatal(err)
	}
	reserved := map[string]uint64{"DISABLE_PAYG": 998, "COUNTER_SYNC": 999}

	for i, s := range samples {
		payload, ok := reserved[s.TokenType]
		if !ok {
			payload = s.ValueRaw
		}
		f := FormatFor(s.ExtendedToken)
		got := f.Encode(s.StartingCode, mustKey(t, s.Key), payload, s.NewCount, s.RestrictedDigitSet)
		if got != s.Token {
			t.Errorf("sample %d: got %s, want %s", i, got, s.Token)
		}
		code, gotFormat, err := ParseCode(s.Token, s.RestrictedDigitSet)
		if err != nil || gotFormat != f || f.Payload(code, s.StartingCode) != payload {
			t.Errorf("sample %d: ParseCode and Payload(%s) disagree: %v", i, s.Token, err)
		}
	}
}

// Expected values from the tests of the former shared package.
func TestHash(t *testing.T) {
	if got, want := hash([16]byte([]byte("0123456789ABCDEF")), nil), uint64(3627314469837380007); got != want {
		t.Errorf("hash = %d, want %d", got, want)
	}
	key := mustKey(t, "bc41ec9530f6dac86b1a29ab82edc5fb")
	if got, want := hashToStandardCode(hash(key, []byte("hello world"))), uint64(184900559); got != want {
		t.Errorf("hashToStandardCode = %d, want %d", got, want)
	}
	if got, want := Standard.next(516959010, key), uint64(117642353); got != want {
		t.Errorf("next = %d, want %d", got, want)
	}
}

func TestPayloadAndMatchingCounts(t *testing.T) {
	key := mustKey(t, "bc41ec9530f6dac86b1a29ab82edc5fb")
	for _, f := range []Format{Standard, Extended} {
		for _, restricted := range []bool{false, true} {
			const start, payload, count = 516959010, 995, 7
			s := f.Encode(start, key, payload, count, restricted)
			code, gotFormat, err := ParseCode(s, restricted)
			if err != nil {
				t.Fatalf("ParseCode(%q): %v", s, err)
			}
			if gotFormat != f {
				t.Errorf("ParseCode(%q) format extended=%v, want %v", s, gotFormat.Extended, f.Extended)
			}
			if got := f.Payload(code, start); got != payload {
				t.Errorf("Payload(%q) = %d, want %d", s, got, payload)
			}
			counts := f.MatchingCounts(code, start, key, 20)
			if len(counts) == 0 || counts[0] != count {
				t.Errorf("MatchingCounts(%q) = %v, want [%d]", s, counts, count)
			}
		}
	}
}

func TestParseCodeErrors(t *testing.T) {
	for _, c := range []struct {
		s          string
		restricted bool
	}{
		{"", false},
		{"12345678a", false},
		{" 12345678", false},
		{"+12345678", false},
		{"1234567890123", false},
		{"123412341234120", true},
		{"123412341234123412341", true},
	} {
		if _, _, err := ParseCode(c.s, c.restricted); err == nil {
			t.Errorf("ParseCode(%q, %v) succeeded, want error", c.s, c.restricted)
		}
	}
}
