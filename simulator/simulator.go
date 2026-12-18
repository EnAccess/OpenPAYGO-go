// Package simulator simulates an OpenPAYGO device and the server issuing its
// tokens, for scenario tests. Token values are days.
package simulator

import (
	"math"
	"time"

	"github.com/EnAccess/OpenPAYGO-go/token"
)

const (
	maxValue         = 995
	maxValueExtended = 999_999
	paygDisableValue = 998
)

// Device is a simulated device.
type Device struct {
	Config     token.Config
	Count      int
	UsedCounts []int
	Expiry     time.Time
	PAYGOff    bool
	// Now defaults to time.Now.
	Now func() time.Time
}

// Enter enters a token. A rejected token leaves the device unchanged.
func (d *Device) Enter(code string) (token.Decoded, error) {
	dec, err := token.Decode(d.Config, code, d.Count, d.UsedCounts)
	if err != nil {
		return dec, err
	}
	if dec.Count > d.Count || dec.Type == token.CounterSync {
		d.Count = dec.Count
	}
	d.UsedCounts = dec.UsedCounts

	extended := isExtended(code, d.Config.RestrictedDigitSet)
	payload := math.Round(dec.Value * float64(divider(d.Config)))
	limit := float64(maxValue)
	if extended {
		limit = maxValueExtended
	}
	switch {
	// A standard AddTime token of 998 disables PAYG too.
	case dec.Type == token.DisablePAYG || !extended && payload == paygDisableValue:
		d.PAYGOff = true
	case dec.Type == token.CounterSync, payload > limit:
	case dec.Type == token.SetTime:
		d.PAYGOff = false
		d.Expiry = addDays(d.now(), dec.Value)
	case !d.PAYGOff:
		d.Expiry = addDays(later(d.Expiry, d.now()), dec.Value)
	}
	return dec, nil
}

// Active reports whether the device can be used.
func (d *Device) Active() bool {
	return d.PAYGOff || d.Expiry.After(d.now())
}

// DaysRemaining is +Inf when PAYG is off.
func (d *Device) DaysRemaining() float64 {
	if d.PAYGOff {
		return math.Inf(1)
	}
	return max(daysBetween(d.now(), d.Expiry), 0)
}

func (d *Device) now() time.Time {
	if d.Now == nil {
		return time.Now()
	}
	return d.Now()
}

// Server is a simulated server issuing the tokens of one device.
type Server struct {
	Config    token.Config
	LastCount int
}

// Issue returns the next token. On error the server is unchanged.
func (s *Server) Issue(t token.Type, days float64) (token.Token, error) {
	tok, err := token.Encode(s.Config, s.LastCount, t, days)
	if err == nil {
		s.LastCount = tok.Count
	}
	return tok, err
}

// isExtended tells extended tokens apart by length, as token.Decode does.
func isExtended(code string, restricted bool) bool {
	if restricted {
		return len(code) > 15
	}
	return len(code) > 9
}

func divider(cfg token.Config) int {
	if cfg.ValueDivider == 0 {
		return 1
	}
	return cfg.ValueDivider
}

func later(a, b time.Time) time.Time {
	if a.After(b) {
		return a
	}
	return b
}

const secondsPerDay = 24 * 60 * 60

// addDays works in seconds: 999999 days overflow a time.Duration.
func addDays(t time.Time, days float64) time.Time {
	whole := math.Floor(days)
	t = time.Unix(t.Unix()+int64(whole)*secondsPerDay, int64(t.Nanosecond())).In(t.Location())
	return t.Add(time.Duration((days - whole) * float64(24*time.Hour)))
}

func daysBetween(a, b time.Time) float64 {
	return (float64(b.Unix()-a.Unix()) + float64(b.Nanosecond()-a.Nanosecond())/1e9) / secondsPerDay
}
