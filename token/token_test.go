package token

import (
	"encoding/json"
	"errors"
	"os"
	"slices"
	"testing"
)

func readJSON(t *testing.T, name string, v any) {
	t.Helper()
	data, err := os.ReadFile("testdata/" + name)
	if err != nil {
		t.Fatal(err)
	}
	if err := json.Unmarshal(data, v); err != nil {
		t.Fatal(err)
	}
}

func mustParseKey(t *testing.T, s string) Key {
	t.Helper()
	k, err := ParseKey(s)
	if err != nil {
		t.Fatal(err)
	}
	return k
}

const sampleKey = "bc41ec9530f6dac86b1a29ab82edc5fb"

// Encode takes the count of the LAST token. The previous implementation took the
// new token's count, which gave wrong tokens to callers passing the last count.
func TestEncodeFromLastCount(t *testing.T) {
	cfg := Config{Key: mustParseKey(t, sampleKey), StartingCode: 516959010}
	// From sample_tokens.json: count 1, AddTime 1 -> new count 2.
	got, err := Encode(cfg, 1, AddTime, 1)
	if err != nil {
		t.Fatal(err)
	}
	if want := (Token{Code: "588224011", Count: 2}); got != want {
		t.Errorf("Encode(1, AddTime, 1) = %+v, want %+v", got, want)
	}
}

// See testdata/README.md for the source of each test data file.

func TestEncodeSampleTokens(t *testing.T) {
	var samples []struct {
		StartingCode       uint32 `json:"starting_code"`
		Key                string `json:"key"`
		Count              int    `json:"count"`
		TokenType          string `json:"token_type"`
		ValueRaw           *int   `json:"value_raw"`
		RestrictedDigitSet bool   `json:"restricted_digit_set"`
		ExtendedToken      bool   `json:"extended_token"`
		NewCount           int    `json:"new_count"`
		Token              string `json:"token"`
	}
	readJSON(t, "sample_tokens.json", &samples)
	types := map[string]Type{"ADD_TIME": AddTime, "SET_TIME": SetTime, "DISABLE_PAYG": DisablePAYG, "COUNTER_SYNC": CounterSync}

	for i, s := range samples {
		cfg := Config{
			Key:                mustParseKey(t, s.Key),
			StartingCode:       s.StartingCode,
			RestrictedDigitSet: s.RestrictedDigitSet,
			Extended:           s.ExtendedToken,
		}
		var value float64
		if s.ValueRaw != nil {
			value = float64(*s.ValueRaw)
		}
		got, err := Encode(cfg, s.Count, types[s.TokenType], value)
		if err != nil {
			t.Errorf("sample %d: %v", i, err)
			continue
		}
		if want := (Token{Code: s.Token, Count: s.NewCount}); got != want {
			t.Errorf("sample %d (%+v): got %+v, want %+v", i, s, got, want)
		}
	}
}

type deviceJSON struct {
	Key                string `json:"key"`
	StartingCode       uint32 `json:"starting_code"`
	RestrictedDigitSet bool   `json:"restricted_digit_set"`
	ValueDivider       int    `json:"value_divider"`
	Extended           bool   `json:"extended"`
}

func (d deviceJSON) config(t *testing.T) Config {
	return Config{
		Key:                mustParseKey(t, d.Key),
		StartingCode:       d.StartingCode,
		ValueDivider:       d.ValueDivider,
		RestrictedDigitSet: d.RestrictedDigitSet,
		Extended:           d.Extended,
	}
}

func TestEncodeTokens(t *testing.T) {
	var vectors []struct {
		deviceJSON
		LastCount int     `json:"last_count"`
		TokenType Type    `json:"token_type"`
		Value     float64 `json:"value"`
		Token     string  `json:"token"`
		Count     int     `json:"count"`
	}
	readJSON(t, "token_encode_tokens.json", &vectors)

	for i, v := range vectors {
		got, err := Encode(v.config(t), v.LastCount, v.TokenType, v.Value)
		if err != nil {
			t.Errorf("vector %d: %v", i, err)
			continue
		}
		if want := (Token{Code: v.Token, Count: v.Count}); got != want {
			t.Errorf("vector %d (%+v): got %+v, want %+v", i, v, got, want)
		}
	}
}

func TestDecodeTokens(t *testing.T) {
	var vectors []struct {
		deviceJSON
		LastCount      int      `json:"last_count"`
		UsedCounts     []int    `json:"used_counts"`
		Token          string   `json:"token"`
		WantTokenType  int      `json:"want_token_type"`
		WantValue      *float64 `json:"want_value"`
		WantCount      int      `json:"want_count"`
		WantUsedCounts []int    `json:"want_used_counts"`
	}
	readJSON(t, "token_decode_tokens.json", &vectors)

	// The test data marks rejected tokens with these codes; Decode returns errors.
	const wantInvalid, wantAlreadyUsed = 10, 11

	for i, v := range vectors {
		got, err := Decode(v.config(t), v.Token, v.LastCount, v.UsedCounts)
		switch v.WantTokenType {
		case wantInvalid:
			if !errors.Is(err, ErrInvalid) {
				t.Errorf("vector %d: got %+v, %v, want ErrInvalid", i, got, err)
			}
			continue
		case wantAlreadyUsed:
			if !errors.Is(err, ErrAlreadyUsed) {
				t.Errorf("vector %d: got %+v, %v, want ErrAlreadyUsed", i, got, err)
			}
			continue
		}
		if err != nil {
			t.Errorf("vector %d: %v", i, err)
			continue
		}
		var wantValue float64
		if v.WantValue != nil {
			wantValue = *v.WantValue
		}
		if got.Type != Type(v.WantTokenType) || got.Value != wantValue || got.Count != v.WantCount ||
			!slices.Equal(got.UsedCounts, v.WantUsedCounts) {
			t.Errorf("vector %d: got %+v, want type %d value %v count %d used %v",
				i, got, v.WantTokenType, wantValue, v.WantCount, v.WantUsedCounts)
		}
	}
}

func TestRoundTrip(t *testing.T) {
	key := mustParseKey(t, sampleKey)
	steps := []struct {
		t     Type
		value float64
	}{{AddTime, 7}, {AddTime, 30}, {SetTime, 0}, {SetTime, 14}, {CounterSync, 0}, {AddTime, 1}, {DisablePAYG, 0}}

	for _, cfg := range []Config{
		{Key: key},
		{Key: key, StartingCode: 516959010, RestrictedDigitSet: true},
		{Key: key, ValueDivider: 24, Extended: true},
		{Key: key, Extended: true, RestrictedDigitSet: true},
	} {
		serverCount, deviceCount := 0, 0
		var used []int
		for _, step := range steps {
			tok, err := Encode(cfg, serverCount, step.t, step.value)
			if err != nil {
				t.Fatalf("%+v: Encode(%v, %v): %v", cfg, step.t, step.value, err)
			}
			serverCount = tok.Count

			got, err := Decode(cfg, tok.Code, deviceCount, used)
			if err != nil {
				t.Fatalf("%+v: Decode(%s): %v", cfg, tok.Code, err)
			}
			wantType, wantValue := step.t, step.value
			switch {
			case !cfg.Extended && (step.t == DisablePAYG || step.t == CounterSync):
				wantValue = 0
			case cfg.Extended && step.t == DisablePAYG:
				// Extended tokens have no reserved payloads.
				wantType, wantValue = SetTime, paygDisableValue/float64(cfg.valueDivider())
			case cfg.Extended && step.t == CounterSync:
				wantType, wantValue = SetTime, counterSyncValue/float64(cfg.valueDivider())
			}
			if got.Type != wantType || got.Value != wantValue || got.Count != tok.Count {
				t.Errorf("%+v: decoding %v %v: got %+v", cfg, step.t, step.value, got)
			}
			deviceCount, used = got.Count, got.UsedCounts

			// A CounterSync payload can be entered again: it rewinds the count.
			if step.t == CounterSync {
				continue
			}
			if _, err := Decode(cfg, tok.Code, deviceCount, used); !errors.Is(err, ErrAlreadyUsed) {
				t.Errorf("%+v: decoding %s again: got %v, want ErrAlreadyUsed", cfg, tok.Code, err)
			}
		}
	}
}

// Extended tokens have no reserved payloads, so values that are reserved on
// standard tokens must not let an extended token be entered twice.
func TestDecodeExtendedReplay(t *testing.T) {
	cfg := Config{Key: mustParseKey(t, sampleKey), Extended: true}
	for _, typ := range []Type{AddTime, SetTime} {
		for _, value := range []float64{995, 998, 999, 1000} {
			tok, err := Encode(cfg, 0, typ, value)
			if err != nil {
				t.Fatal(err)
			}
			got, err := Decode(cfg, tok.Code, 0, nil)
			if err != nil {
				t.Fatalf("%v %v: %v", typ, value, err)
			}
			if _, err := Decode(cfg, tok.Code, got.Count, got.UsedCounts); !errors.Is(err, ErrAlreadyUsed) {
				t.Errorf("%v %v entered again: got %v, want ErrAlreadyUsed", typ, value, err)
			}
		}
	}
}

// An extended AddTime token of 998 or 999 days marks only its own count as used,
// so an older AddTime token can still be entered after it.
func TestDecodeOlderAddTimeAfterExtended(t *testing.T) {
	cfg := Config{Key: mustParseKey(t, sampleKey), Extended: true}
	for _, value := range []float64{998, 999} {
		older, err := Encode(cfg, 0, AddTime, 7)
		if err != nil {
			t.Fatal(err)
		}
		newer, err := Encode(cfg, older.Count, AddTime, value)
		if err != nil {
			t.Fatal(err)
		}
		got, err := Decode(cfg, newer.Code, 0, nil)
		if err != nil {
			t.Fatalf("%v: %v", value, err)
		}
		if _, err := Decode(cfg, older.Code, got.Count, got.UsedCounts); err != nil {
			t.Errorf("older AddTime after %v: %v", value, err)
		}
	}
}

func TestEncodeRounding(t *testing.T) {
	cfg := Config{Key: mustParseKey(t, sampleKey)}
	for _, c := range []struct{ value, want float64 }{{14.5, 14}, {15.5, 16}, {14.4, 14}, {14.6, 15}} {
		tok, err := Encode(cfg, 0, SetTime, c.value)
		if err != nil {
			t.Fatal(err)
		}
		got, err := Decode(cfg, tok.Code, 0, nil)
		if err != nil {
			t.Fatal(err)
		}
		if got.Value != c.want {
			t.Errorf("value %v decoded as %v, want %v", c.value, got.Value, c.want)
		}
	}
}

func TestEncodeErrors(t *testing.T) {
	cfg := Config{Key: mustParseKey(t, sampleKey)}
	divided, extended := cfg, cfg
	divided.ValueDivider = 10
	extended.Extended = true
	for _, c := range []struct {
		cfg   Config
		count int
		t     Type
		value float64
	}{
		{cfg, 0, AddTime, 996},
		{cfg, 0, AddTime, -1},
		{divided, 0, SetTime, 100},
		{extended, 0, AddTime, 1_000_000},
		{cfg, 0, DisablePAYG, 1},
		{cfg, 0, CounterSync, 1},
		{cfg, 0, Type(0), 0},
		{cfg, 0, Type(10), 0},
		{cfg, -1, AddTime, 1},
	} {
		if tok, err := Encode(c.cfg, c.count, c.t, c.value); err == nil {
			t.Errorf("Encode(%d, %v, %v) = %+v, want error", c.count, c.t, c.value, tok)
		}
	}
}

func TestDecodeMalformed(t *testing.T) {
	cfg := Config{Key: mustParseKey(t, sampleKey)}
	restricted := cfg
	restricted.RestrictedDigitSet = true
	for _, c := range []struct {
		cfg  Config
		code string
	}{
		{cfg, ""},
		{cfg, "12345678a"},
		{cfg, " 12345678"},
		{cfg, "1234567890123"},
		{restricted, "123412341234120"},
		{restricted, "123412341234123412341"},
	} {
		if _, err := Decode(c.cfg, c.code, 0, nil); !errors.Is(err, ErrInvalid) {
			t.Errorf("Decode(%q) = %v, want ErrInvalid", c.code, err)
		}
	}
}

func TestParseKey(t *testing.T) {
	for _, s := range []string{"", sampleKey[:30], sampleKey + "ff", "zz" + sampleKey[2:]} {
		if _, err := ParseKey(s); err == nil {
			t.Errorf("ParseKey(%q) succeeded, want error", s)
		}
	}
}

func TestDefaultStartingCode(t *testing.T) {
	if got, want := DefaultStartingCode(mustParseKey(t, sampleKey)), uint32(901467777); got != want {
		t.Errorf("DefaultStartingCode = %d, want %d", got, want)
	}
}

func TestTypeString(t *testing.T) {
	for typ, want := range map[Type]string{AddTime: "AddTime", SetTime: "SetTime", DisablePAYG: "DisablePAYG", CounterSync: "CounterSync", 9: "Type(9)"} {
		if got := typ.String(); got != want {
			t.Errorf("Type(%d).String() = %q, want %q", uint8(typ), got, want)
		}
	}
}
